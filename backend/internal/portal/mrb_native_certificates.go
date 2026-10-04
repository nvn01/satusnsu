package portal

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
)

const spartaSQLChecksum = "037F4B21152F31C39E8A2EB70FAB5A02548DFF29D4BDE201DE1463462BAE5BC4"

func mrbSourceCellLabel(o mrbObservation, column string) string {
	if o.Sheet == "tb_pendaftarankalibrasi" {
		// Native row identity is already retained separately. A source column
		// must not become a new spreadsheet column for each certificate.
		return "Kolom SPARTA · " + column
	}
	return "Sel " + column + strconv.Itoa(o.Row)
}

// Prefer the native SPARTA registration snapshot for calibration certificates.
// The supplementary biology report is retained explicitly: a UP registration
// is not evidence that an individual certificate was issued.
func (api *spartaAPI) fetchMrbPerformance(ctx context.Context) (mrbPerformanceData, error) {
	book, count, err := api.fetchMrbBook(ctx)
	if err != nil {
		return mrbPerformanceData{}, err
	}
	data := buildMrbPerformance(book, count)
	rows, err := api.db.Query(ctx, `SELECT r.id::text,r.nomor_baris_sumber,jsonb_build_object(
		'attr_noorder',r.data_mentah->'attr_noorder','attr_nosertifikat',r.data_mentah->'attr_nosertifikat',
		'attr_pengesahan',r.data_mentah->'attr_pengesahan','attr_tanggal_daftar',r.data_mentah->'attr_tanggal_daftar',
		'attr_tipe_lab',r.data_mentah->'attr_tipe_lab','attr_nama',r.data_mentah->'attr_nama',
		'attr_nama_alat_sertifikat',r.data_mentah->'attr_nama_alat_sertifikat','attr_merk',r.data_mentah->'attr_merk',
		'attr_model',r.data_mentah->'attr_model','attr_noseri',r.data_mentah->'attr_noseri',
		'attr_parameter',r.data_mentah->'attr_parameter','attr_status',r.data_mentah->'attr_status'),
		p.bidang_sumber,EXTRACT(year FROM p.tanggal_pengesahan_sumber)::int,p.nomor_sertifikat_sumber
		FROM permohonan_layanan p JOIN baris_impor r ON r.batch_impor_id=p.batch_impor_id
		AND r.lembar_sumber=p.tabel_sumber
		AND r.nomor_baris_sumber=CASE WHEN p.tabel_sumber='tb_pendaftarankalibrasi' THEN p.id_sumber::int END
		JOIN batch_impor b ON b.id=r.batch_impor_id
		WHERE b.checksum_berkas=$1 AND b.status='APPLIED' AND p.tabel_sumber='tb_pendaftarankalibrasi'
		AND NOT p.dihapus_di_sumber AND p.nomor_sertifikat_sumber IS NOT NULL
		AND p.tanggal_pengesahan_sumber >= DATE '2021-01-01' AND p.tanggal_pengesahan_sumber < DATE '2026-01-01'
		AND p.bidang_sumber IN ('massa','panjang','akustik','radiasipengion')
		ORDER BY CASE p.bidang_sumber WHEN 'massa' THEN 1 WHEN 'panjang' THEN 2 WHEN 'akustik' THEN 3 ELSE 4 END,
		p.tanggal_pengesahan_sumber,p.id_sumber`, spartaSQLChecksum)
	if err != nil {
		return mrbPerformanceData{}, err
	}
	defer rows.Close()
	observations := []mrbObservation{}
	for rows.Next() {
		var source mrbSourceRow
		var raw []byte
		var field, certificate string
		var year int
		if err = rows.Scan(&source.ID, &source.Row, &raw, &field, &year, &certificate); err != nil {
			return mrbPerformanceData{}, err
		}
		if err = json.Unmarshal(raw, &source.Cells); err != nil {
			return mrbPerformanceData{}, err
		}
		source.Sheet = "tb_pendaftarankalibrasi"
		code := map[string]string{"massa": "M", "panjang": "L", "akustik": "AV", "radiasipengion": "IR"}[field]
		observations = append(observations, mrbObservation{ID: source.ID + ":certificates", Sheet: source.Sheet, Row: source.Row,
			Cell: "attr_nosertifikat", Category: strconv.Itoa(year), Series: code, Year: strconv.Itoa(year), Lab: mrbLab(code),
			Value: mrbPointer(1), Unit: "sertifikat", Status: "Nomor sertifikat tercatat di SPARTA", Subject: certificate, Source: source})
	}
	if err = rows.Err(); err != nil {
		return mrbPerformanceData{}, err
	}
	if len(observations) == 0 {
		return mrbPerformanceData{}, errors.New("Snapshot sertifikat SQL SPARTA belum tersedia")
	}
	applyMrbNativeCertificates(&data, observations)
	return data, nil
}

func applyMrbNativeCertificates(data *mrbPerformanceData, native []mrbObservation) {
	for i := range data.Charts {
		p := &data.Charts[i]
		if p.ID != "certificates" {
			continue
		}
		biology := []mrbObservation{}
		for _, o := range p.Observations {
			if o.Series == "Biologi" {
				o.Status = "Rekap Excel; nomor sertifikat individual belum terverifikasi"
				biology = append(biology, o)
			}
		}
		p.Observations = append(append([]mrbObservation{}, native...), biology...)
		p.Title = "Sertifikat SPARTA dan rekap Biologi · 2021–2025"
		p.SourceLabel = "SQL SPARTA: M, L, AV, IR · rekap Excel: Biologi"
		p.GrainNote = "M, L, AV, IR: satu baris per nomor sertifikat. Biologi: satu baris rekap per tahun; pendaftaran UP tidak dianggap sebagai sertifikat terbit."
		p.Note = "Sertifikat kalibrasi dihitung langsung dari snapshot SQL SPARTA menurut tanggal pengesahan. Rekap Biologi memakai sumber tambahan Excel: 2025 dilaporkan 39, sedangkan SPARTA mencatat 40 pendaftaran UP tanpa berkas sertifikat. Definisi dan cutoff Biologi perlu dikonfirmasi."
		mrbFinishPlot(p)
		// An empty calibration cell in the complete audited snapshot means zero;
		// a missing supplementary report remains missing.
		for s := range p.Series {
			if p.Series[s].Label != "Biologi" {
				for c := range p.Series[s].Values {
					if p.Series[s].Values[c] == nil {
						p.Series[s].Values[c] = mrbPointer(0)
					}
				}
			}
		}
		data.Checks["nativeCertificateRows"] = len(native)
	}
}

func mrbObservationMetrics(rows []tableRow, unit string, observed int) []tableMetric {
	metrics := []tableMetric{{Label: "Baris pembentuk", Value: float64(len(rows))}, {Label: "Nilai tersedia", Value: float64(observed)}, {Label: "Nilai belum diisi", Value: float64(len(rows) - observed)}}
	if unit == "orang" {
		var total float64
		for _, row := range rows {
			if row.Cells[4] != nil {
				total += tableNumber(row.Cells[4])
			}
		}
		metrics = append([]tableMetric{{Label: "Jumlah dilaporkan", Value: total, Unit: "orang"}}, metrics...)
	}
	return metrics
}

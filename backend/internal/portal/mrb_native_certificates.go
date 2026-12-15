package portal

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
)

func mrbSourceCellLabel(o mrbObservation, column string) string {
	if o.Sheet == "tb_pendaftarankalibrasi" {
		// Native row identity is already retained separately. A source column
		// must not become a new spreadsheet column for each certificate.
		return "Kolom SPARTA · " + column
	}
	return "Sel " + column + strconv.Itoa(o.Row)
}

// Both overview and evidence use the same join, date cutoff and membership.
// Only the evidence path needs the original source cells and row identities.
const mrbCertificateSource = `FROM sparta_permohonan_aktif p JOIN baris_impor r ON r.batch_impor_id=p.batch_impor_id
		AND r.lembar_sumber=p.tabel_sumber
		AND r.nomor_baris_sumber=CASE WHEN p.tabel_sumber='tb_pendaftarankalibrasi' THEN p.id_sumber::int END
		JOIN batch_impor b ON b.id=r.batch_impor_id`
const mrbCertificateFilter = `WHERE b.id=(SELECT admin_sparta_active_batch()) AND b.status='APPLIED' AND p.tabel_sumber='tb_pendaftarankalibrasi'
		AND NOT p.dihapus_di_sumber AND p.nomor_sertifikat_sumber IS NOT NULL
		AND p.tanggal_pengesahan_sumber >= DATE '2021-01-01' AND p.tanggal_pengesahan_sumber < DATE '2026-01-01'
		AND p.bidang_sumber IN ('massa','panjang','akustik','radiasipengion')`
const mrbCertificateOrder = `CASE p.bidang_sumber WHEN 'massa' THEN 1 WHEN 'panjang' THEN 2 WHEN 'akustik' THEN 3 ELSE 4 END`

var mrbCertificateSeries = map[string]string{"massa": "M", "panjang": "L", "akustik": "AV", "radiasipengion": "IR"}

const mrbCertificateTotals = `SELECT p.bidang_sumber, EXTRACT(year FROM p.tanggal_pengesahan_sumber)::int, count(*)
		` + mrbCertificateSource + `
		` + mrbCertificateFilter + `
		GROUP BY 1, 2 ORDER BY ` + mrbCertificateOrder + `, 2`

func (api *spartaAPI) fetchMrbOverview(ctx context.Context) (mrbPerformanceData, error) {
	book, count, err := api.fetchMrbBook(ctx)
	if err != nil {
		return mrbPerformanceData{}, err
	}
	rows, err := api.db.Query(ctx, mrbCertificateTotals)
	if err != nil {
		return mrbPerformanceData{}, err
	}
	defer rows.Close()
	var grouped []mrbObservation
	total := 0
	for rows.Next() {
		var field string
		var year, n int
		if err := rows.Scan(&field, &year, &n); err != nil {
			return mrbPerformanceData{}, err
		}
		total += n
		grouped = append(grouped, mrbObservation{Category: strconv.Itoa(year), Series: mrbCertificateSeries[field], Value: mrbPointer(float64(n))})
	}
	if err := rows.Err(); err != nil {
		return mrbPerformanceData{}, err
	}
	if total == 0 {
		return mrbPerformanceData{}, errors.New("Snapshot sertifikat SQL SPARTA belum tersedia")
	}
	data := buildMrbPerformance(book, count)
	applyMrbCertificatePlot(&data, grouped, total)
	return data, nil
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
	rows, err := api.db.Query(ctx, `SELECT r.id::text,r.nomor_baris_sumber,to_jsonb(cells),
		p.bidang_sumber,EXTRACT(year FROM p.tanggal_pengesahan_sumber)::int,p.nomor_sertifikat_sumber
		`+mrbCertificateSource+`
		CROSS JOIN LATERAL jsonb_to_record(r.data_mentah) AS cells(
		  attr_noorder jsonb, attr_nosertifikat jsonb, attr_pengesahan jsonb, attr_tanggal_daftar jsonb,
		  attr_tipe_lab jsonb, attr_nama jsonb, attr_nama_alat_sertifikat jsonb, attr_merk jsonb,
		  attr_model jsonb, attr_noseri jsonb, attr_parameter jsonb, attr_status jsonb
		)
		`+mrbCertificateFilter+`
		ORDER BY `+mrbCertificateOrder+`,
		p.tanggal_pengesahan_sumber,p.id_sumber`)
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
		code := mrbCertificateSeries[field]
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
	applyMrbCertificatePlot(data, native, len(native))
}

func applyMrbCertificatePlot(data *mrbPerformanceData, native []mrbObservation, sourceRows int) {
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
		data.Checks["nativeCertificateRows"] = sourceRows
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

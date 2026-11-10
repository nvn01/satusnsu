package portal

import (
	"errors"
	"net/http"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

type lateServiceRequest struct {
	ID, SourceTable, SourceID, Order, Field, Catalogue, Instrument, Customer string
	Target, Authorized, Certificates                                         string
	MeasurementStart, MeasurementEnd                                         string
}

// One row per instrument request. Aggregate certificates before joining so a
// request with several certificates or target-change events is counted once.
func (api *spartaAPI) delayedServiceTable(r *http.Request) (*tableData, int, error) {
	year, field, err := explorationFilter(r.URL.Query(), 2017, true)
	if err != nil {
		return nil, 400, err
	}
	resolver, err := api.serviceSubscopeResolver(r, field)
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, 400, err
		}
		return nil, 503, errors.New("Pemetaan sublingkup layanan belum dapat dimuat")
	}
	rows, err := api.db.Query(r.Context(), `WITH certificates AS (
		SELECT permohonan_id,max(tanggal_pengesahan) authorized,
		string_agg(DISTINCT nomor_sertifikat,', ' ORDER BY nomor_sertifikat) numbers
		FROM fakta_sertifikat GROUP BY permohonan_id
	) SELECT p.id::text,COALESCE(p.tabel_sumber,''),p.id_sumber,COALESCE(p.nomor_pesanan,''),
		COALESCE(p.bidang_sumber,''),COALESCE(k.nama,''),COALESCE(p.nama_alat,''),COALESCE(p.nama_pemilik,''),
		p.target_selesai::text,c.authorized::text,c.numbers,
		COALESCE(p.tanggal_mulai_pengukuran::text,''),COALESCE(p.tanggal_selesai_pengukuran::text,'')
		FROM sparta_permohonan_aktif p JOIN laboratorium l ON l.id=p.laboratorium_id
		JOIN certificates c ON c.permohonan_id=p.id
		LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id AND k.laboratorium_id=p.laboratorium_id
		WHERE NOT p.dihapus_di_sumber AND p.jenis_layanan='kalibrasi'
		AND c.authorized>p.target_selesai AND ($1='' OR l.kode_direktorat::text=$1)
		AND ($2=0 OR EXTRACT(year FROM c.authorized)::int=$2)
		ORDER BY c.authorized,p.id`, directorateScope(r.Context()), year)
	if err != nil {
		return nil, 503, errors.New("Data layanan terlambat belum dapat dimuat")
	}
	defer rows.Close()
	items := []lateServiceRequest{}
	for rows.Next() {
		var item lateServiceRequest
		if err := rows.Scan(&item.ID, &item.SourceTable, &item.SourceID, &item.Order, &item.Field, &item.Catalogue, &item.Instrument, &item.Customer, &item.Target, &item.Authorized, &item.Certificates, &item.MeasurementStart, &item.MeasurementEnd); err != nil {
			return nil, 503, errors.New("Data layanan terlambat belum dapat dibaca")
		}
		item.Field = sourceField(item.Field)
		if (field == "" || item.Field == field) && resolver.Match("REQUEST", item.ID) {
			items = append(items, item)
		}
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Data layanan terlambat belum dapat dibaca")
	}
	return buildDelayedServiceTable(items), 200, nil
}

func buildDelayedServiceTable(items []lateServiceRequest) *tableData {
	data := newExplorationTable("Alat dengan sertifikat melewati target selesai", "Tanggal pengesahan terakhir", []tableColumn{
		{"No. Order", "text"}, {"Bidang", "text"},
		{"Alat", "text"}, {"Pelanggan", "text"}, {"Target Selesai", "date"}, {"Tanggal Pengesahan Terakhir", "date"},
		{"Keterlambatan (hari)", "number"}, {"Lama Keterlambatan", "text"}, {"No. Sertifikat", "text"}, {"Layanan Katalog", "text"},
		{"Mulai Pengukuran (snapshot)", "date"}, {"Selesai Pengukuran (snapshot)", "date"}, {"Pola tanggal snapshot", "text"}, {"Selesai ukur ke pengesahan (hari kalender)", "number"},
	}, []string{"Bidang", "Lama Keterlambatan", "Bulan", "Pola tanggal snapshot"})
	data.DateCol = 5
	data.SourceLabel = "SPARTA · permohonan kalibrasi dan sertifikat terhubung"
	data.GrainNote = "Satu baris adalah satu alat yang sertifikat terakhirnya disahkan setelah target selesai terakhir yang tersimpan di SPARTA. Satu order bisa berisi beberapa alat. Filter sublingkup dan detail pengukuran mengikuti pemetaan katalog kanonis pada permohonan yang sama. Perubahan target sebelumnya dapat dilihat pada Tracking perubahan tenggat order."
	data.GrainNote += " Alat berarti entri alat pada satu permohonan, bukan alat fisik unik lintas pendaftaran. Tahun mengikuti pengesahan terakhir, berbeda dari tahun kejadian perubahan target. Selisih adalah hari kalender, bukan hari kerja/SLA resmi. Pola tanggal pengukuran memakai snapshot, bukan riwayat tahap atau bukti sebab/PIC keterlambatan. Selisih selesai ukur ke pengesahan hanya tersedia bila urutan tanggal valid, bukan durasi tahap pengesahan resmi. Permohonan tanpa sertifikat tidak otomatis sedang terbuka/terlambat dan tidak masuk kohort ini. Cutoff resmi snapshot belum tersedia; bukan pembaruan langsung atau cakupan tahun penuh."
	data.GrainNote += " Target selesai SPARTA adalah batas pengesahan sertifikat."
	for _, item := range items {
		difference, _ := targetDifference(item.Target, item.Authorized)
		if difference == nil || difference.(float64) <= 0 {
			continue
		}
		days := difference.(float64)
		bucket := ">90 hari"
		switch {
		case days <= 7:
			bucket = "1–7 hari"
		case days <= 30:
			bucket = "8–30 hari"
		case days <= 90:
			bucket = "31–90 hari"
		}
		pattern, afterMeasurement := delayedMeasurementPattern(item)
		addExplorationRow(data, "delayed-request:"+item.ID, item.SourceTable, item.SourceID, item.Authorized, []any{
			item.Order, explorationLabName(item.Field), item.Instrument, item.Customer,
			item.Target, item.Authorized, days, bucket, item.Certificates, item.Catalogue, item.MeasurementStart, item.MeasurementEnd, pattern, afterMeasurement,
		}, map[string]string{"ID Permohonan": item.ID, "Aktor penyebab keterlambatan": "Belum dapat dibuktikan dari tanggal snapshot", "Tahap saat target terlewati": "Riwayat tahap dan target per tahap tidak tersedia", "Cakupan sumber": "Snapshot SPARTA tersimpan; cutoff resmi belum tersedia, bukan data live atau tahun penuh", "Satuan selisih": "Hari kalender, bukan hari kerja atau SLA resmi"})
	}
	return data
}

func delayedMeasurementPattern(item lateServiceRequest) (string, any) {
	if item.MeasurementStart == "" || item.MeasurementEnd == "" {
		return "Tanggal pengukuran belum lengkap", nil
	}
	start, startOK := reviewTargetDay(item.MeasurementStart)
	end, endOK := reviewTargetDay(item.MeasurementEnd)
	target, targetOK := reviewTargetDay(item.Target)
	authorized, authorizedOK := reviewTargetDay(item.Authorized)
	if !startOK || !endOK || !targetOK || !authorizedOK || end.Before(start) || authorized.Before(end) {
		return "Urutan / tanggal pengukuran perlu diperiksa", nil
	}
	days := authorized.Sub(end).Hours() / 24
	if start.After(target) {
		return "Pengukuran mulai setelah target terakhir", days
	}
	if end.After(target) {
		return "Pengukuran selesai setelah target terakhir", days
	}
	return "Pengukuran selesai paling lambat target; pengesahan sesudah target", days
}

package portal

import (
	"errors"
	"net/http"
	"strings"
)

type lateServiceRequest struct {
	ID, SourceTable, SourceID, Order, Field, Catalogue, Instrument, Customer string
	Target, Authorized, Certificates                                         string
}

// One row per instrument request. Aggregate certificates before joining so a
// request with several certificates or target-change events is counted once.
func (api *spartaAPI) delayedServiceTable(r *http.Request) (*tableData, int, error) {
	year, field, err := explorationFilter(r.URL.Query(), 2017, true)
	if err != nil {
		return nil, 400, err
	}
	rows, err := api.db.Query(r.Context(), `WITH certificates AS (
		SELECT permohonan_id,max(tanggal_pengesahan) authorized,
		string_agg(DISTINCT nomor_sertifikat,', ' ORDER BY nomor_sertifikat) numbers
		FROM fakta_sertifikat GROUP BY permohonan_id
	) SELECT p.id::text,COALESCE(p.tabel_sumber,''),p.id_sumber,COALESCE(p.nomor_pesanan,''),
		COALESCE(p.bidang_sumber,''),COALESCE(k.nama,''),COALESCE(p.nama_alat,''),COALESCE(p.nama_pemilik,''),
		p.target_selesai::text,c.authorized::text,c.numbers
		FROM permohonan_layanan p JOIN laboratorium l ON l.id=p.laboratorium_id
		JOIN certificates c ON c.permohonan_id=p.id
		LEFT JOIN katalog_layanan k ON k.id=p.katalog_layanan_id AND k.laboratorium_id=p.laboratorium_id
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
		if err := rows.Scan(&item.ID, &item.SourceTable, &item.SourceID, &item.Order, &item.Field, &item.Catalogue, &item.Instrument, &item.Customer, &item.Target, &item.Authorized, &item.Certificates); err != nil {
			return nil, 503, errors.New("Data layanan terlambat belum dapat dibaca")
		}
		item.Field = sourceField(item.Field)
		if field == "" || item.Field == field {
			items = append(items, item)
		}
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Data layanan terlambat belum dapat dibaca")
	}
	return buildDelayedServiceTable(items), 200, nil
}

func lateServiceScope(item lateServiceRequest) string {
	lab := explorationLabName(item.Field)
	// The existing validated catalogue mapping covers Massa. Do not infer a
	// sub-scope from a free-text instrument name or apply Massa rules to other labs.
	if item.Field == "massa" && strings.TrimSpace(item.Catalogue) != "" {
		if scope := mrqScope(item.Catalogue); scope != "Lainnya" {
			return lab + " · " + scope
		}
	}
	return lab + " · Belum dirinci"
}

func buildDelayedServiceTable(items []lateServiceRequest) *tableData {
	data := newExplorationTable("Alat dengan sertifikat melewati target selesai", "Tanggal pengesahan terakhir", []tableColumn{
		{"No. Order", "text"}, {"Bidang", "text"}, {"Sublingkup / laboratorium", "text"},
		{"Alat", "text"}, {"Pelanggan", "text"}, {"Target Selesai", "date"}, {"Tanggal Pengesahan Terakhir", "date"},
		{"Keterlambatan (hari)", "number"}, {"Lama Keterlambatan", "text"}, {"No. Sertifikat", "text"}, {"Layanan Katalog", "text"},
	}, []string{"Bidang", "Sublingkup / laboratorium", "Lama Keterlambatan", "Bulan"})
	data.DateCol = 6
	data.SourceLabel = "SPARTA · permohonan kalibrasi dan sertifikat terhubung"
	data.GrainNote = "Satu baris adalah satu alat yang sertifikat terakhirnya disahkan setelah target selesai terakhir yang tersimpan di SPARTA. Satu order bisa berisi beberapa alat. Massa dirinci memakai katalog layanan yang sudah dipetakan; lab lain tetap ditampilkan walaupun sublingkupnya belum tersedia. Perubahan target sebelumnya dapat dilihat pada Tracking perubahan tenggat order."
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
		addExplorationRow(data, "delayed-request:"+item.ID, item.SourceTable, item.SourceID, item.Authorized, []any{
			item.Order, explorationLabName(item.Field), lateServiceScope(item), item.Instrument, item.Customer,
			item.Target, item.Authorized, days, bucket, item.Certificates, item.Catalogue,
		}, map[string]string{"ID Permohonan": item.ID})
	}
	return data
}

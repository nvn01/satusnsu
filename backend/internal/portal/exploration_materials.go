package portal

import (
	"context"
	"fmt"
)

func (api *spartaAPI) materialTable(ctx context.Context, year int, field string) (*tableData, error) {
	data := newExplorationTable("Rincian pesanan bahan acuan SPARTA", "Tanggal daftar", []tableColumn{{"No. Order", "text"}, {"Produk BA", "text"}, {"Bidang", "text"}, {"Nama Pemilik", "text"}, {"Tanggal Daftar", "date"}, {"Jumlah Satuan Sumber", "number"}, {"Nilai Tagihan", "currency"}, {"Status SPARTA", "text"}}, []string{"Produk BA", "Bidang", "Status SPARTA", "Bulan"})
	data.DateCol = 4
	rows, err := api.db.Query(ctx, `SELECT d.id::text,d.id_sumber,d.tabel_sumber,COALESCE(p.nomor_pesanan,''),
        COALESCE(k.nama,d.nama,'Produk belum diisi'),COALESCE(p.bidang_sumber,''),COALESCE(p.nama_pemilik,''),
        COALESCE(p.tanggal_daftar::text,''),d.jumlah::double precision,d.subtotal_rupiah::double precision,
        COALESCE(p.status_sumber,''),d.status_kaitan,COALESCE(k.id_sumber,''),COALESCE(d.id_induk_sumber,'')
        FROM sparta_rincian_aktif d JOIN sparta_permohonan_aktif p ON p.id=d.permohonan_id
        LEFT JOIN sparta_katalog_aktif k ON k.id=d.katalog_layanan_id
        LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
        WHERE d.jenis='bahan_acuan' AND d.status_kaitan='matched' AND NOT p.dihapus_di_sumber
        AND ($1::int=0 OR EXTRACT(year FROM p.tanggal_daftar)::int=$1)
        AND ($2::text='' OR CASE p.bidang_sumber WHEN 'kimia' THEN 'metkim' ELSE p.bidang_sumber END=$2)
        AND ($3::text='' OR l.kode_direktorat::text=$3)
        ORDER BY d.id`, year, field, directorateScope(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, sourceID, sourceTable, order, product, lab, customer, day, status, match, catalogue, parent string
		var quantity, amount *float64
		if err := rows.Scan(&id, &sourceID, &sourceTable, &order, &product, &lab, &customer, &day, &quantity, &amount, &status, &match, &catalogue, &parent); err != nil {
			return nil, err
		}
		var q, a any
		if quantity != nil {
			q = *quantity
		}
		if amount != nil {
			a = *amount
		}
		addExplorationRow(data, "material:"+id, sourceTable, sourceID, day, []any{order, product, explorationLabName(sourceField(lab)), customer, day, q, a, status}, map[string]string{"Status Kaitan": match, "ID Katalog Sumber": catalogue, "ID Pesanan Sumber": parent})
	}
	return data, rows.Err()
}

func materialPoints(data *tableData) []recapBin {
	groups := map[string]*recapBin{}
	for _, r := range data.Records {
		label := fmt.Sprint(r.Cells[1])
		g := groups[label]
		if g == nil {
			g = &recapBin{Label: label}
			groups[label] = g
		}
		g.Count++
		if r.Cells[6] != nil {
			g.Amount += tableNumber(r.Cells[6])
		}
	}
	points := []recapBin{}
	for _, g := range groups {
		points = append(points, *g)
	}
	return points
}

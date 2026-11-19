package portal

import (
	"errors"
	"net/http"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

func (api *spartaAPI) serviceParameterTable(r *http.Request, year int, field string) (*tableData, int, error) {
	if directorateScope(r.Context()) == "SNSU_TK" {
		return nil, 403, errors.New("Parameter Massa berada di luar cakupan TK")
	}
	if field != "massa" || r.URL.Query().Get("value") == "amount" || r.URL.Query().Get("kind") != "" && r.URL.Query().Get("kind") != "kalibrasi" {
		return nil, 400, errors.New("Pilih order kalibrasi Massa untuk rincian parameter")
	}
	resolver, err := api.serviceSubscopeResolver(r, field)
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, 400, err
		}
		return nil, 503, errors.New("Pemetaan sublingkup belum dapat dimuat")
	}
	data := newExplorationTable("Parameter kalibrasi Massa", "Tanggal daftar order", []tableColumn{
		{"No. Order", "text"}, {"Alat / Skema", "text"}, {"Parameter sumber", "text"}, {"Satuan", "text"},
		{"Jumlah", "number"}, {"Harga Sumber", "currency"}, {"Subtotal Sumber", "currency"},
		{"Kaitan tarif", "text"}, {"Sublingkup", "text"}, {"Tanggal Daftar", "date"},
	}, []string{"Kaitan tarif", "Sublingkup", "Alat / Skema", "Satuan", "Bulan"})
	data.DateCol = 9
	data.SourceLabel = "SPARTA · parameter order Massa"
	data.GrainNote = "Satu baris adalah satu parameter sumber, bukan satu order. Tahun mengikuti tanggal daftar order. Harga, jumlah, satuan dan subtotal disimpan literal; nilai kosong tetap kosong. Konflik referensi tarif tidak dipakai untuk mengubah klasifikasi katalog alat. Order tanpa baris parameter tidak dianggap mempunyai nol parameter pengukuran."
	rows, err := api.db.Query(r.Context(), `SELECT d.id::text,d.id_sumber,p.id::text,COALESCE(p.nomor_pesanan,''),
 COALESCE(p.nama_alat,k.nama,''),COALESCE(d.parameter,''),COALESCE(raw.data_mentah->>'satuan',''),
 d.jumlah::float8,d.harga_rupiah::float8,d.subtotal_rupiah::float8,d.status_kaitan,COALESCE(sc.nama,''),
 COALESCE(p.tanggal_daftar::text,''),COALESCE(raw.data_mentah->>'tarif_v4_id',''),
 COALESCE(p.relasi_pelanggan_terpadu,''),COALESCE(p.nama_pemilik,''),d.batch_impor_id::text,
 COALESCE(measurement.nama,'')
 FROM sparta_rincian_aktif d JOIN sparta_pelanggan_aktif p ON p.id=d.permohonan_id
 JOIN laboratorium l ON l.id=p.laboratorium_id AND l.kode='SNSU-MASSA' AND l.kode_direktorat='SNSU_MRB'
 JOIN baris_impor raw ON raw.id=d.baris_impor_id
 LEFT JOIN sparta_katalog_aktif k ON k.id=d.katalog_layanan_id
 LEFT JOIN pemetaan_katalog_sublingkup mapping ON mapping.katalog_id=k.id AND mapping.status='MAPPED'
 LEFT JOIN sub_lingkup_laboratorium sc ON sc.id=mapping.sub_lingkup_id
 LEFT JOIN jenis_pengukuran_sublingkup measurement ON measurement.id=mapping.jenis_pengukuran_id
 WHERE d.sumber='SPARTA' AND d.tabel_sumber='kalibrasi_parameter' AND NOT p.dihapus_di_sumber
  AND ($1=0 OR extract(year FROM p.tanggal_daftar)::int=$1) ORDER BY p.tanggal_daftar DESC,d.id_sumber`, year)
	if err != nil {
		return nil, 503, errors.New("Parameter Massa belum dapat dimuat")
	}
	defer rows.Close()
	for rows.Next() {
		var id, key, requestID, order, instrument, parameter, unit, state, group, day, tariff, relation, owner, batch, measurement string
		var qty, price, total *float64
		if err = rows.Scan(&id, &key, &requestID, &order, &instrument, &parameter, &unit, &qty, &price, &total, &state, &group, &day, &tariff, &relation, &owner, &batch, &measurement); err != nil {
			return nil, 503, errors.New("Nilai parameter Massa belum dapat dibaca")
		}
		if resolver != nil && !resolver.Match("REQUEST", requestID) {
			continue
		}
		status := parameterLinkLabel(state)
		if group == "" {
			group = "Belum terpetakan"
		}
		value := func(n *float64) any {
			if n == nil {
				return nil
			}
			return *n
		}
		addExplorationRow(data, "parameter:"+id, "kalibrasi_parameter", key, day,
			[]any{order, instrument, parameter, unit, value(qty), value(price), value(total), status, group, day},
			map[string]string{"ID Permohonan": requestID, "ID Tarif Sumber": tariff, "Jenis Pengukuran": measurement, "Batch Sumber": batch,
				"Kode Relasi Pelanggan": relation, "Jenis Pelanggan": customerRelation(relation), "Nama pada permohonan (sumber)": owner})
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Parameter Massa belum dapat dimuat")
	}
	return data, 200, nil
}

func parameterLinkLabel(state string) string {
	switch state {
	case "MATCHED":
		return "Sesuai katalog"
	case "TARIFF_CONFLICT":
		return "Tarif tidak sesuai katalog alat"
	case "TARIFF_MISSING":
		return "Referensi tarif belum tersedia"
	default:
		return "Katalog belum terpetakan"
	}
}

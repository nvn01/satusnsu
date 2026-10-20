package sistu

import (
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

// This is an index of existing evidence, not a bundle of private file bytes or
// a new record. Pinned versions stay pinned even after their catalogue changes.
func (api *API) exportReport(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	for key := range r.URL.Query() {
		if key != "lab" {
			respondError(w, fail(400, "Indeks bukti mencakup seluruh tahun sumber; pilih laboratorium saja"))
			return
		}
	}
	tx, err := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	objects, err := loadRows[overviewObject](r.Context(), tx, objectsCTE+`SELECT `+objectJSON+` FROM objects WHERE lab=ANY($1::uuid[]) AND state<>'ARCHIVED' ORDER BY kind,title,id`, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	data := [][]string{}
	for _, o := range objects {
		year := ""
		if o.Year != 0 {
			year = strconv.Itoa(o.Year)
		}
		data = append(data, []string{o.Lab, o.Kind, o.ID, o.Title, o.State, strconv.Itoa(o.Revision), o.Version, year, o.Date, o.Source, objectHref(o)})
	}
	// CMC retains its original identity/status history, including cases without
	// a Sistu evidence container. It is never counted again as a method.
	cmc, err := loadRows[[]string](r.Context(), tx, `SELECT jsonb_build_array(laboratorium_id::text,'CMC',id::text,judul,COALESCE(status_pengakuan::text,''),revisi_catatan::text,'',COALESCE(tahun_pengajuan::text,''),COALESCE(diajukan_pada::text,''),COALESCE(referensi_sumber,''),'/sistu/capabilities?lab='||laboratorium_id||'&view=cmc&cmc='||id) FROM kemampuan_cmc WHERE laboratorium_id=ANY($1::uuid[]) AND trim(judul)<>'' ORDER BY id`, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	data = append(data, cmc...)
	type sheetQuery struct {
		name    string
		headers []string
		sql     string
	}
	queries := []sheetQuery{
		{"Versi dokumen", []string{"Laboratorium ID", "Dokumen ID", "Judul", "Jenis", "Status katalog saat ekspor", "Versi ID", "Urutan penyimpanan", "Label sumber", "Tanggal sumber", "Tahun sumber", "SHA256", "Nama berkas", "Tautan sumber", "Referensi sumber", "Berkas tersimpan", "Dicatat pada", "Rincian katalog"}, `SELECT jsonb_build_array(d.laboratorium_id::text,d.id::text,d.judul,d.jenis,d.status_rekaman,v.id::text,v.urutan::text,COALESCE(v.label_versi,''),COALESCE(v.tanggal_dokumen::text,''),COALESCE(v.tahun_dokumen::text,''),COALESCE(v.checksum_sha256,''),COALESCE(v.nama_berkas,''),COALESCE(v.url_sumber,''),v.referensi_sumber,(v.lampiran_id IS NOT NULL)::text,v.dibuat_pada::text,'/sistu/documents?lab='||d.laboratorium_id||'&document='||d.id) FROM dokumen_laboratorium d JOIN versi_dokumen_laboratorium v ON v.dokumen_id=d.id WHERE d.laboratorium_id=ANY($1::uuid[]) ORDER BY d.judul,d.id,v.urutan`},
		{"Relasi bukti", []string{"Laboratorium ID", "Jenis pemilik", "Pemilik ID Sistu", "Pemilik ID CMC", "Versi pemilik ID", "Target jenis", "Target ID", "Target induk ID", "Label versi target", "SHA256 target", "Tautan sumber target", "Kegunaan", "Bagian sumber", "Dibatalkan pada", "Alasan pembatalan", "Cuplikan sumber tersimpan"}, `SELECT jsonb_build_array(r.laboratorium_id::text,r.jenis,r.id::text,COALESCE(r.cmc_id::text,''),COALESCE(b.versi_pemilik_id::text,''),COALESCE(b.cuplikan->>'kind',''),COALESCE(b.cuplikan->>'id',''),COALESCE(b.cuplikan->>'parentId',''),COALESCE(b.cuplikan->>'label',''),COALESCE(b.cuplikan->>'checksum',''),COALESCE(b.cuplikan->>'sourceUrl',''),b.tujuan,COALESCE(b.referensi_bagian,''),COALESCE(x.dicatat_pada::text,''),COALESCE(x.alasan,''),b.cuplikan::text) FROM bukti_kapabilitas b JOIN rekaman_kapabilitas r ON r.id=b.rekaman_id LEFT JOIN pembatalan_bukti_kapabilitas x ON x.bukti_id=b.id WHERE r.laboratorium_id=ANY($1::uuid[]) UNION ALL SELECT jsonb_build_array(w.laboratorium_id::text,w.jenis,w.id::text,'',v.id::text,'DOCUMENT',b.versi_dokumen_id::text,COALESCE(b.cuplikan_sumber->>'parentId',''),COALESCE(b.cuplikan_sumber->>'label',''),COALESCE(b.cuplikan_sumber->>'checksum',''),COALESCE(b.cuplikan_sumber->>'sourceUrl',''),b.kegunaan,b.referensi_bagian,'','',b.cuplikan_sumber::text) FROM pekerjaan_sistu w JOIN versi_pekerjaan_sistu v ON v.pekerjaan_id=w.id JOIN bukti_pekerjaan_sistu b ON b.versi_id=v.id WHERE w.laboratorium_id=ANY($1::uuid[]) ORDER BY 1`},
		{"Sumber objek", []string{"Laboratorium ID", "Jenis pemilik", "Pemilik ID", "Versi atau rekaman anak ID", "Jenis target", "Target ID", "Keterikatan"}, `SELECT jsonb_build_array(a.laboratorium_id::text,'ASSET',a.id::text,'','DOCUMENT',d.dokumen_id::text,'Identitas dokumen; tidak mematok versi') FROM dokumen_alat d JOIN alat_laboratorium a ON a.id=d.alat_id WHERE a.laboratorium_id=ANY($1::uuid[])
 UNION ALL SELECT jsonb_build_array(p.laboratorium_id::text,'PERSONNEL',p.id::text,'','DOCUMENT',p.dokumen_id::text,'Identitas dokumen; tidak mematok versi') FROM personel_laboratorium p WHERE p.laboratorium_id=ANY($1::uuid[]) AND p.dokumen_id IS NOT NULL
 UNION ALL SELECT jsonb_build_array(p.laboratorium_id::text,'PERSONNEL',p.id::text,k.id::text,'DOCUMENT',k.dokumen_id::text,'Bukti kompetensi; tidak mematok versi dokumen') FROM kompetensi_personel k JOIN personel_laboratorium p ON p.id=k.personel_id WHERE p.laboratorium_id=ANY($1::uuid[]) AND k.dokumen_id IS NOT NULL
 UNION ALL SELECT jsonb_build_array(s.laboratorium_id::text,'ENVIRONMENT',s.id::text,'','DOCUMENT',s.dokumen_id::text,'Identitas dokumen sumber; tidak mematok versi') FROM seri_lingkungan s WHERE s.laboratorium_id=ANY($1::uuid[]) AND s.dokumen_id IS NOT NULL
 UNION ALL SELECT jsonb_build_array(s.laboratorium_id::text,'ENVIRONMENT',s.id::text,'','ASSET',s.alat_id::text,'Identitas alat pengamatan') FROM seri_lingkungan s WHERE s.laboratorium_id=ANY($1::uuid[]) AND s.alat_id IS NOT NULL
 UNION ALL SELECT jsonb_build_array(w.laboratorium_id::text,w.jenis,w.id::text,v.id::text,CASE WHEN v.asal_alat_id IS NOT NULL THEN 'ASSET' WHEN v.asal_lingkungan_id IS NOT NULL THEN 'ENVIRONMENT' WHEN v.asal_versi_kapabilitas_id IS NOT NULL THEN 'CAPABILITY_VERSION' ELSE 'FEEDBACK_P04' END,COALESCE(v.asal_alat_id,v.asal_lingkungan_id,v.asal_versi_kapabilitas_id,v.asal_masukan_id)::text,'Asal tindakan pada versi ini') FROM pekerjaan_sistu w JOIN versi_pekerjaan_sistu v ON v.pekerjaan_id=w.id WHERE w.laboratorium_id=ANY($1::uuid[]) AND COALESCE(v.asal_alat_id,v.asal_lingkungan_id,v.asal_versi_kapabilitas_id,v.asal_masukan_id) IS NOT NULL
 UNION ALL SELECT jsonb_build_array(w.laboratorium_id::text,w.jenis,w.id::text,e.versi_id::text,'ASSET',e.alat_id::text,'Alat induk pada baris pergerakan '||e.urutan) FROM pekerjaan_sistu w JOIN versi_pekerjaan_sistu v ON v.pekerjaan_id=w.id JOIN peralatan_pekerjaan_sistu e ON e.versi_id=v.id WHERE w.laboratorium_id=ANY($1::uuid[]) AND e.alat_id IS NOT NULL ORDER BY 1`},
		{"Order SPARTA", []string{"Laboratorium ID", "Kegiatan ID", "Versi kegiatan ID", "Permohonan ID", "Nomor pesanan sumber", "ID sumber SPARTA", "Cuplikan sumber tersimpan"}, `SELECT jsonb_build_array(w.laboratorium_id::text,w.id::text,v.id::text,o.permohonan_id::text,COALESCE(o.cuplikan_sumber->>'order',''),COALESCE(o.cuplikan_sumber->>'sourceId',''),o.cuplikan_sumber::text) FROM pekerjaan_sistu w JOIN versi_pekerjaan_sistu v ON v.pekerjaan_id=w.id JOIN order_pekerjaan_sistu o ON o.versi_id=v.id WHERE w.laboratorium_id=ANY($1::uuid[]) ORDER BY w.id,v.urutan,o.permohonan_id`},
	}
	extras := []exportSheet{}
	for _, q := range queries {
		rows, e := loadRows[[]string](r.Context(), tx, q.sql, ids)
		if e != nil {
			respondError(w, e)
			return
		}
		extras = append(extras, exportSheet{name: q.name, headers: q.headers, rows: rows})
	}
	coverage, err := recordCoverage(r.Context(), tx, ids)
	if err != nil {
		respondError(w, err)
		return
	}
	coverageRows := [][]string{}
	for _, c := range coverage {
		coverageRows = append(coverageRows, []string{c["kind"].(string), c["state"].(string), strconv.Itoa(int(c["count"].(float64)))})
	}
	extras = append(extras, exportSheet{name: "Cakupan", headers: []string{"Jenis identitas", "Status rekaman", "Jumlah identitas"}, rows: coverageRows})
	definitions := [][]string{{"Dibuat pada UTC", time.Now().UTC().Format(time.RFC3339)}, {"Cakupan", "Seluruh tahun sumber; laboratorium yang dipilih dan diizinkan untuk PIC. Bukan cutoff pengamatan."}, {"Data", "Satu baris per identitas aktif versi terkini; CMC memakai ID pengajuan existing. Tahun/tanggal kosong tidak ditebak dari unggahan."}, {"Versi dokumen", "Seluruh versi katalog, termasuk arsip. Urutan penyimpanan bukan nomor revisi teknis. Berkas asli tetap pada sumber/unduhan terotorisasi."}, {"Relasi bukti", "Seluruh tautan berbukti dan versi historis, termasuk pembatalan. Target ID versi dipertahankan; tidak diganti versi katalog terbaru."}, {"Sumber objek", "Relasi yang hanya menunjuk identitas dokumen tidak menjamin versi yang dipakai; keterikatan dijelaskan per baris."}, {"Order SPARTA", "Relasi permohonan dan cuplikan sumber pada versi kegiatan; tidak membuat order atau menulis balik SPARTA."}, {"Cakupan", "Jumlah identitas aktif per jenis/status, seluruh tahun; bukan jumlah bukti, jumlah versi atau penetapan kompeten/layak."}, {"Batas laporan", "Indeks penelusuran, bukan salinan lengkap seluruh isi teknis. Rekaman/koreksi/historinya dibuka melalui rincian dan ekspor modul terkait."}}
	for _, l := range a.labs {
		for _, id := range ids {
			if l.ID == id {
				definitions = append(definitions, []string{"Laboratorium", l.ID + " · " + l.Name})
			}
		}
	}
	extras = append(extras, exportSheet{name: "Definisi", headers: []string{"Bagian", "Keterangan"}, rows: definitions})
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	if err = exportBook(w, "Indeks bukti Sistu · seluruh tahun sumber", "indeks-bukti-sistu.xlsx", []string{"Laboratorium ID", "Jenis", "Objek ID", "Nama / judul", "Status sumber", "Revisi pencatatan", "Versi terkini ID", "Tahun sumber", "Tanggal sumber", "Referensi sumber", "Rincian aplikasi"}, data, extras...); err != nil {
		respondError(w, err)
	}
}

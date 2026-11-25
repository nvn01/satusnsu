package sistu

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

func (api *API) guard(w http.ResponseWriter, r *http.Request) bool {
	a, err := api.authorize(r.Context(), r, api.db)
	if err == nil {
		err = fail(403, "Akun ini hanya dapat membaca Sistu")
		for _, l := range a.labs {
			if l.CanEdit {
				err = a.writing(r, l.ID)
				break
			}
		}
	}
	if err != nil {
		respondError(w, err)
		return false
	}
	return true
}
func (api *API) begin(w http.ResponseWriter, r *http.Request, common Common, hash string) (pgx.Tx, access, bool) {
	tx, a, err := api.writeTransaction(r, common.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return nil, a, false
	}
	previous, err := replay(r, tx, a, common, hash)
	if err != nil {
		_ = tx.Rollback(r.Context())
		respondError(w, err)
		return nil, a, false
	}
	if previous != nil {
		_ = tx.Rollback(r.Context())
		respond(w, 200, previous)
		return nil, a, false
	}
	return tx, a, true
}
func complete(w http.ResponseWriter, r *http.Request, tx pgx.Tx, id string, revision int, status int) {
	if err := tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, status, Mutation{ID: id, Revision: revision})
}
func locked(r *http.Request, tx pgx.Tx, common Common, id string, document bool) error {
	table := "alat_laboratorium"
	if document {
		table = "dokumen_laboratorium"
	}
	var revision int
	err := tx.QueryRow(r.Context(), `SELECT revisi FROM `+table+` WHERE id=$1::uuid AND laboratorium_id=$2::uuid FOR UPDATE`, id, common.LaboratoryID).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return fail(404, "Rekaman tidak ditemukan dalam lab Anda")
	}
	if err != nil {
		return err
	}
	if revision != common.Revision {
		return fail(409, "Rekaman sudah berubah. Muat ulang rincian sebelum menyimpan.")
	}
	return nil
}
func duplicateAsset(r *http.Request, tx pgx.Tx, v AssetInput, id string) error {
	serial := strings.TrimSpace(v.Serial)
	if serial == "" || serial == "-" || strings.EqualFold(serial, "n/a") {
		return nil
	}
	var found string
	err := tx.QueryRow(r.Context(), `SELECT id::text FROM alat_laboratorium WHERE laboratorium_id=$1::uuid AND lower(trim(nomor_seri))=lower($2) AND (lower(trim(COALESCE(pabrikan,'')))=lower(trim($3)) OR COALESCE(pabrikan,'')='' OR $3='') AND id<>COALESCE(NULLIF($4,'')::uuid,'00000000-0000-0000-0000-000000000000'::uuid) LIMIT 1`, v.LaboratoryID, serial, v.Manufacturer, id).Scan(&found)
	if err == nil {
		return problem{status: 409, message: "Alat dengan serial ini sudah ada. Tinjau rincian sebelum membuat salinan.", existingID: found}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}
func (api *API) createAsset(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v AssetInput
	if err := decode(w, r, &v); err != nil {
		respondError(w, err)
		return
	}
	if err := v.validate(); err != nil {
		respondError(w, err)
		return
	}
	if v.Revision != 0 {
		respondError(w, fail(409, "Rekaman baru harus dimulai dari revisi nol"))
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,9))`, v.LaboratoryID+":"+strings.ToLower(strings.TrimSpace(v.Serial))); err != nil {
		respondError(w, err)
		return
	}
	if err := duplicateAsset(r, tx, v, ""); err != nil {
		respondError(w, err)
		return
	}
	var id string
	err := tx.QueryRow(r.Context(), `INSERT INTO alat_laboratorium(laboratorium_id,kode_alat,nama,pabrikan,model,nomor_seri,kategori,rentang_pengukuran,satuan,lokasi,status,status_rekaman,revisi,lingkup_penggunaan,referensi_sumber,catatan) VALUES($1::uuid,COALESCE(NULLIF($2,''),'ASSET-'||substr(replace(gen_random_uuid()::text,'-',''),1,12)),$3,$4,$5,$6,$7,$8,$9,$10,$11::"AssetStatus",$12,1,COALESCE($13::text[],ARRAY[]::text[]),$14,$15) RETURNING id::text`, v.LaboratoryID, v.AssetCode, v.Name, nullable(v.Manufacturer), nullable(v.Model), nullable(v.Serial), nullable(v.Category), nullable(v.Range), nullable(v.Unit), nullable(v.Location), nullable(v.Condition), v.State, v.Fields, nullable(v.Source), nullable(v.Notes)).Scan(&id)
	if err == nil {
		err = appendEvent(r, tx, a, v.Common, id, "ASSET_CREATED", false, hash, v)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, 1, 201)
}
func (api *API) updateAsset(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	var v AssetInput
	if err = decode(w, r, &v); err == nil {
		err = v.validate()
	}
	if err != nil {
		respondError(w, err)
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	if err = locked(r, tx, v.Common, id, false); err != nil {
		respondError(w, err)
		return
	}
	if _, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,9))`, v.LaboratoryID+":"+strings.ToLower(strings.TrimSpace(v.Serial))); err == nil {
		err = duplicateAsset(r, tx, v, id)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `UPDATE alat_laboratorium SET kode_alat=COALESCE(NULLIF($2,''),kode_alat),nama=$3,pabrikan=$4,model=$5,nomor_seri=$6,kategori=$7,rentang_pengukuran=$8,satuan=$9,lokasi=$10,status=$11::"AssetStatus",status_rekaman=$12,revisi=revisi+1,lingkup_penggunaan=COALESCE($13::text[],ARRAY[]::text[]),referensi_sumber=$14,catatan=$15,diperbarui_pada=now() WHERE id=$1::uuid`, id, v.AssetCode, v.Name, nullable(v.Manufacturer), nullable(v.Model), nullable(v.Serial), nullable(v.Category), nullable(v.Range), nullable(v.Unit), nullable(v.Location), nullable(v.Condition), v.State, v.Fields, nullable(v.Source), nullable(v.Notes))
	if err == nil {
		err = appendEvent(r, tx, a, v.Common, id, "ASSET_UPDATED", false, hash, v)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, 200)
}
func (api *API) addCalibration(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	var v CalibrationInput
	if err = decode(w, r, &v); err == nil {
		err = v.validate()
	}
	if err != nil {
		respondError(w, err)
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	if err = locked(r, tx, v.Common, id, false); err != nil {
		respondError(w, err)
		return
	}
	var state string
	if err = tx.QueryRow(r.Context(), `SELECT status_rekaman FROM alat_laboratorium WHERE id=$1::uuid`, id).Scan(&state); err != nil {
		respondError(w, err)
		return
	}
	if state == "ARCHIVED" {
		respondError(w, fail(409, "Buka kembali rekaman alat sebelum menambah kalibrasi"))
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO kalibrasi_alat(alat_laboratorium_id,dikalibrasi_pada,tahun_kalibrasi,jatuh_tempo_berikutnya,tahun_jatuh_tempo,teks_jadwal_sumber,nomor_sertifikat,penyedia,ringkasan_hasil,referensi_sumber,catatan,fungsi_pengukuran,jenis_kalibrasi) VALUES($1::uuid,$2::date,$3,$4::date,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, id, nullable(v.CalibratedAt), yearValue(v.CalibratedYear), nullable(v.DueAt), yearValue(v.DueYear), nullable(v.DueText), nullable(v.Certificate), nullable(v.Provider), nullable(v.Result), v.Source, nullable(v.Notes), nullable(v.Function), nullable(v.CalibrationType))
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE alat_laboratorium SET revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, id)
	}
	if err == nil {
		err = appendEvent(r, tx, a, v.Common, id, "CALIBRATION_RECORDED", false, hash, v)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, 201)
}

func duplicateDocument(r *http.Request, tx pgx.Tx, v DocumentInput) error {
	if len(v.Content) == 0 {
		if v.SourceURL != "" {
			if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,10))`, v.LaboratoryID+":"+v.SourceURL+":"+v.VersionLabel); err != nil {
				return err
			}
			var id string
			err := tx.QueryRow(r.Context(), `SELECT d.id::text FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id WHERE d.laboratorium_id=$1::uuid AND v.url_sumber=$2 AND COALESCE(v.label_versi,'')=$3 LIMIT 1`, v.LaboratoryID, v.SourceURL, v.VersionLabel).Scan(&id)
			if err == nil {
				return problem{status: 409, message: "Sumber dan versi ini sudah tersedia. Buka dokumen yang sama atau cantumkan versi sumber yang baru.", existingID: id}
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
		}
		return nil
	}
	sum := checksum(v.Content)
	if _, err := tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,10))`, v.LaboratoryID+":"+sum); err != nil {
		return err
	}
	var id string
	err := tx.QueryRow(r.Context(), `SELECT d.id::text FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id WHERE d.laboratorium_id=$1::uuid AND v.checksum_sha256=$2 LIMIT 1`, v.LaboratoryID, sum).Scan(&id)
	if err == nil {
		return problem{status: 409, message: "Berkas identik sudah tersedia. Gunakan dokumen yang sama dan tautkan ke alat.", existingID: id}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}
func insertVersion(r *http.Request, tx pgx.Tx, id string, v DocumentInput) error {
	var attachment any
	var sum any
	if len(v.Content) > 0 {
		media, err := fileType(v.FileName, v.Content)
		if err != nil {
			return err
		}
		var attachmentID string
		sum = checksum(v.Content)
		err = tx.QueryRow(r.Context(), `INSERT INTO lampiran(nama_berkas,jenis_media,kunci_penyimpanan,checksum_sha256,ukuran_bita) VALUES($1,$2,'db:sistu:'||gen_random_uuid()::text,$3,$4) RETURNING id::text`, v.FileName, media, sum, len(v.Content)).Scan(&attachmentID)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(r.Context(), `INSERT INTO isi_berkas_sistu(lampiran_id,isi) VALUES($1::uuid,$2)`, attachmentID, v.Content); err != nil {
			return err
		}
		attachment = attachmentID
	}
	_, err := tx.Exec(r.Context(), `INSERT INTO versi_dokumen_laboratorium(dokumen_id,urutan,label_versi,tanggal_dokumen,tahun_dokumen,url_sumber,referensi_sumber,checksum_sha256,nama_berkas,lampiran_id) SELECT $1::uuid,COALESCE(max(urutan),0)+1,$2,$3::date,$4,$5,$6,$7,$8,$9::uuid FROM versi_dokumen_laboratorium WHERE dokumen_id=$1::uuid`, id, nullable(v.VersionLabel), nullable(v.IssuedAt), yearValue(v.IssuedYear), nullable(v.SourceURL), v.Source, sum, nullable(v.FileName), attachment)
	return err
}
func documentSnapshot(v DocumentInput) any {
	sum := ""
	if len(v.Content) > 0 {
		sum = checksum(v.Content)
	}
	v.Content = nil
	return map[string]any{"document": v, "checksum": sum}
}
func (api *API) createDocument(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v DocumentInput
	err := decode(w, r, &v)
	if err == nil {
		err = v.validate(true)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if v.Revision != 0 {
		respondError(w, fail(409, "Dokumen baru harus dimulai dari revisi nol"))
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	if err = duplicateDocument(r, tx, v); err != nil {
		respondError(w, err)
		return
	}
	var id string
	err = tx.QueryRow(r.Context(), `INSERT INTO dokumen_laboratorium(laboratorium_id,judul,kode_dokumen,jenis,status_rekaman,revisi,lingkup_penggunaan,catatan) VALUES($1::uuid,$2,$3,$4,$5,1,COALESCE($6::text[],ARRAY[]::text[]),$7) RETURNING id::text`, v.LaboratoryID, v.Title, nullable(v.Code), v.Kind, v.State, v.Fields, nullable(v.Notes)).Scan(&id)
	if err == nil {
		err = insertVersion(r, tx, id, v)
	}
	if err == nil && v.AssetID != "" {
		err = linkNewDocument(r, tx, a, v, id, hash)
	}
	if err == nil {
		err = appendEvent(r, tx, a, v.Common, id, "DOCUMENT_CREATED", true, hash, documentSnapshot(v))
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, 1, 201)
}
func linkNewDocument(r *http.Request, tx pgx.Tx, a access, v DocumentInput, documentID, hash string) error {
	var revision int
	err := tx.QueryRow(r.Context(), `SELECT revisi FROM alat_laboratorium WHERE id=$1::uuid AND laboratorium_id=$2::uuid AND status_rekaman<>'ARCHIVED' FOR UPDATE`, v.AssetID, v.LaboratoryID).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return fail(404, "Alat tidak tersedia dalam lab ini")
	}
	if err != nil {
		return err
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO dokumen_alat(alat_id,dokumen_id) VALUES($1::uuid,$2::uuid)`, v.AssetID, documentID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(r.Context(), `UPDATE alat_laboratorium SET revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, v.AssetID)
	if err != nil {
		return err
	}
	var internalRequest string
	if err = tx.QueryRow(r.Context(), `SELECT gen_random_uuid()::text`).Scan(&internalRequest); err != nil {
		return err
	}
	return appendEvent(r, tx, a, Common{LaboratoryID: v.LaboratoryID, Revision: revision, RequestID: internalRequest}, v.AssetID, "DOCUMENT_LINKED", false, requestHash(hash, documentID), map[string]string{"documentId": documentID, "requestId": v.RequestID})
}
func (api *API) updateDocument(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	var v DocumentInput
	if err = decode(w, r, &v); err == nil {
		err = v.validate(false)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if len(v.Content) > 0 || v.SourceURL != "" || v.Source != "" || v.VersionLabel != "" || v.IssuedAt != "" || v.IssuedYear != 0 || v.AssetID != "" {
		respondError(w, fail(400, "Bukti atau berkas baru dicatat melalui Tambah versi"))
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	if err = locked(r, tx, v.Common, id, true); err != nil {
		respondError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `UPDATE dokumen_laboratorium SET judul=$2,kode_dokumen=$3,jenis=$4,status_rekaman=$5,lingkup_penggunaan=COALESCE($6::text[],ARRAY[]::text[]),catatan=$7,revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, id, v.Title, nullable(v.Code), v.Kind, v.State, v.Fields, nullable(v.Notes))
	if err == nil {
		err = appendEvent(r, tx, a, v.Common, id, "DOCUMENT_UPDATED", true, hash, documentSnapshot(v))
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, 200)
}
func (api *API) addVersion(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	var v DocumentInput
	if err = decode(w, r, &v); err == nil {
		err = v.validate(true)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if v.AssetID != "" {
		respondError(w, fail(400, "Tautan alat mengikuti dokumen yang sama"))
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	if err = locked(r, tx, v.Common, id, true); err != nil {
		respondError(w, err)
		return
	}
	var state string
	err = tx.QueryRow(r.Context(), `SELECT status_rekaman FROM dokumen_laboratorium WHERE id=$1::uuid`, id).Scan(&state)
	if err != nil {
		respondError(w, err)
		return
	}
	if state == "ARCHIVED" {
		respondError(w, fail(409, "Buka kembali dokumen sebelum menambahkan versi"))
		return
	}
	if err = duplicateDocument(r, tx, v); err != nil {
		respondError(w, err)
		return
	}
	if err = insertVersion(r, tx, id, v); err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE dokumen_laboratorium SET revisi=revisi+1,status_rekaman='DRAFT',diperbarui_pada=now() WHERE id=$1::uuid`, id)
	}
	v.State = "DRAFT"
	if err == nil {
		err = appendEvent(r, tx, a, v.Common, id, "VERSION_ADDED", true, hash, documentSnapshot(v))
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, 201)
}
func (api *API) linkDocument(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	var v LinkInput
	if err = decode(w, r, &v); err == nil {
		err = v.Common.validate()
	}
	if err != nil {
		respondError(w, err)
		return
	}
	if !uuidPattern.MatchString(v.DocumentID) {
		respondError(w, fail(400, "Pilih dokumen yang tersedia"))
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	if err = locked(r, tx, v.Common, id, false); err != nil {
		respondError(w, err)
		return
	}
	var documentID string
	err = tx.QueryRow(r.Context(), `SELECT d.id::text FROM dokumen_laboratorium d JOIN alat_laboratorium a ON a.laboratorium_id=d.laboratorium_id WHERE d.id=$1::uuid AND a.id=$2::uuid AND d.laboratorium_id=$3::uuid AND d.status_rekaman<>'ARCHIVED' AND a.status_rekaman<>'ARCHIVED' FOR SHARE OF d`, v.DocumentID, id, v.LaboratoryID).Scan(&documentID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = fail(404, "Dokumen tidak tersedia dalam lab alat ini")
	}
	if err != nil {
		respondError(w, err)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO dokumen_alat(alat_id,dokumen_id) VALUES($1::uuid,$2::uuid)`, id, v.DocumentID)
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE alat_laboratorium SET revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, id)
	}
	if err == nil {
		err = appendEvent(r, tx, a, v.Common, id, "DOCUMENT_LINKED", false, hash, v)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, 201)
}

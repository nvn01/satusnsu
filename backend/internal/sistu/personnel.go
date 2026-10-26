package sistu

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

type Personnel struct {
	ID              string   `json:"id"`
	LaboratoryID    string   `json:"laboratoryId"`
	Name            string   `json:"name"`
	Role            string   `json:"role"`
	Fields          []string `json:"fields"`
	State           string   `json:"state"`
	Revision        int      `json:"revision"`
	Year            int      `json:"year"`
	Source          string   `json:"source"`
	DocumentID      string   `json:"documentId"`
	Notes           string   `json:"notes"`
	UpdatedAt       string   `json:"updatedAt"`
	CompetenceCount int      `json:"competenceCount"`
}
type PersonnelInput struct {
	Common
	Name       string   `json:"name"`
	Role       string   `json:"role"`
	Fields     []string `json:"fields"`
	State      string   `json:"state"`
	Year       int      `json:"year"`
	Source     string   `json:"source"`
	DocumentID string   `json:"documentId"`
	Notes      string   `json:"notes"`
}
type CompetenceInput struct {
	Common
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Field      string `json:"field"`
	Period     string `json:"period"`
	Date       string `json:"date"`
	Year       int    `json:"year"`
	ValidUntil string `json:"validUntil"`
	Result     string `json:"result"`
	Evaluator  string `json:"evaluator"`
	State      string `json:"state"`
	Source     string `json:"source"`
	DocumentID string `json:"documentId"`
}

var competenceKinds = []string{"EVALUATION", "TRAINING", "GAP", "DEVELOPMENT", "AUTHORIZATION"}

const personnelQuery = `SELECT jsonb_build_object('id',p.id,'laboratoryId',p.laboratorium_id,'name',p.nama,'role',COALESCE(p.peran_operasional,''),'fields',p.lingkup,'state',p.status_rekaman,'revision',p.revisi,'year',COALESCE(p.tahun_sumber,0),'source',p.referensi_sumber,'documentId',COALESCE(p.dokumen_id::text,''),'notes',COALESCE(p.catatan,''),'updatedAt',p.diperbarui_pada,'competenceCount',(SELECT count(*) FROM kompetensi_personel k WHERE k.personel_id=p.id)) FROM personel_laboratorium p WHERE p.laboratorium_id=ANY($1::uuid[]) ORDER BY p.nama,p.id`

func validDocumentID(id string) bool { return id == "" || uuidPattern.MatchString(id) }
func (v *PersonnelInput) validate() error {
	v.Name = strings.TrimSpace(v.Name)
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !text(v.Name, 240, true) || !text(v.Role, 240, false) || !fieldsValid(v.Fields) || !slices.Contains(states, v.State) || !dateValid("", v.Year) || !text(v.Source, 2000, true) || !validDocumentID(v.DocumentID) || !text(v.Notes, 4000, v.State == "ARCHIVED") {
		return fail(400, "Nama, sumber, lingkup atau status personel belum sesuai")
	}
	return nil
}
func (v CompetenceInput) validate() error {
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !slices.Contains(competenceKinds, v.Kind) || !text(v.Title, 240, true) || !text(v.Field, 240, true) || !text(v.Period, 120, false) || !dateValid(v.Date, v.Year) || !dateValid(v.ValidUntil, 0) || !slices.Contains([]string{"DRAFT", "RECORDED"}, v.State) || !text(v.Source, 2000, true) || !validDocumentID(v.DocumentID) || !text(v.Result, 4000, v.State == "RECORDED") || !text(v.Evaluator, 240, false) {
		return fail(400, "Lengkapi jenis, lingkup, hasil dilaporkan dan sumber sesuai bukti")
	}
	if v.Date != "" && v.ValidUntil != "" && v.ValidUntil < v.Date {
		return fail(400, "Batas berlaku mendahului tanggal rekaman")
	}
	return nil
}
func relatedDocument(ctx context.Context, db querier, lab, id string) error {
	if id == "" {
		return nil
	}
	var found bool
	if err := db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM dokumen_laboratorium WHERE id=$1::uuid AND laboratorium_id=$2::uuid)`, id, lab).Scan(&found); err != nil {
		return err
	}
	if !found {
		return fail(400, "Bukti harus berasal dari laboratorium yang sama")
	}
	return nil
}
func lockedM2(r *http.Request, tx pgx.Tx, c Common, id, table string) error {
	if table != "personel_laboratorium" && table != "seri_lingkungan" {
		return fail(400, "Jenis rekaman tidak valid")
	}
	var revision int
	err := tx.QueryRow(r.Context(), `SELECT revisi FROM `+table+` WHERE id=$1::uuid AND laboratorium_id=$2::uuid FOR UPDATE`, id, c.LaboratoryID).Scan(&revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return fail(404, "Rekaman tidak ditemukan dalam lab Anda")
	}
	if err == nil && revision != c.Revision {
		return fail(409, "Rekaman sudah berubah. Muat ulang sebelum menyimpan.")
	}
	return err
}
func eventM2(r *http.Request, tx pgx.Tx, a access, c Common, id, kind, column, hash string, input any) error {
	if column != "personel_id" && column != "seri_lingkungan_id" {
		return fail(400, "Objek riwayat tidak valid")
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return err
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO riwayat_sistu(laboratorium_id,`+column+`,revisi,jenis,aktor_id,id_permintaan,hash_permintaan,rekaman) VALUES($1::uuid,$2::uuid,$3,$4,$5::uuid,$6::uuid,$7,$8::jsonb)`, c.LaboratoryID, id, c.Revision+1, kind, a.userID, c.RequestID, hash, raw)
	return err
}
func historyM2(ctx context.Context, db querier, id, column string) ([]Event, error) {
	if column != "personel_id" && column != "seri_lingkungan_id" {
		return nil, fail(400, "Objek riwayat tidak valid")
	}
	return loadRows[Event](ctx, db, `SELECT jsonb_build_object('id',e.id,'revision',e.revisi,'kind',e.jenis,'actor',COALESCE(u.nama_tampilan,'Impor sumber'),'recordedAt',e.dicatat_pada,'snapshot',e.rekaman) FROM riwayat_sistu e LEFT JOIN pengguna u ON u.id=e.aktor_id WHERE e.`+column+`=$1::uuid ORDER BY e.revisi DESC`, id)
}
func (api *API) personnel(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[Personnel](r.Context(), api.db, personnelQuery, ids)
	if err == nil {
		items, err = filterCanonical(api, r, ids, items, "PERSONNEL", func(p Personnel) string { return p.ID })
	}
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"laboratories": a.labs, "items": items})
}
func (api *API) personnelDetail(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[Personnel](r.Context(), api.db, strings.Replace(personnelQuery, "WHERE p.laboratorium_id=ANY($1::uuid[])", "WHERE p.laboratorium_id=ANY($1::uuid[]) AND p.id=$2::uuid", 1), ids, id)
	if err != nil {
		respondError(w, err)
		return
	}
	if len(items) != 1 {
		respondError(w, fail(404, "Personel tidak ditemukan dalam akses akun"))
		return
	}
	records, err := loadRows[map[string]any](r.Context(), api.db, `SELECT jsonb_build_object('id',k.id,'sequence',k.urutan,'kind',k.jenis,'title',k.judul,'field',k.lingkup,'period',COALESCE(k.periode,''),'date',COALESCE(k.tanggal::text,''),'year',COALESCE(k.tahun,0),'validUntil',COALESCE(k.berlaku_sampai::text,''),'result',COALESCE(k.hasil_dilaporkan,''),'evaluator',COALESCE(k.penilai,''),'state',k.status_rekaman,'source',k.referensi_sumber,'documentId',COALESCE(k.dokumen_id::text,''),'recordedAt',k.dicatat_pada) FROM kompetensi_personel k WHERE k.personel_id=$1::uuid ORDER BY k.urutan DESC`, id)
	if err != nil {
		respondError(w, err)
		return
	}
	history, err := historyM2(r.Context(), api.db, id, "personel_id")
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"item": items[0], "competence": records, "history": history})
}
func (api *API) savePersonnel(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v PersonnelInput
	if err := decode(w, r, &v); err != nil {
		respondError(w, err)
		return
	}
	if err := v.validate(); err != nil {
		respondError(w, err)
		return
	}
	id := ""
	var err error
	if r.Method == "PUT" {
		id, err = idValue(r)
	} else if v.Revision != 0 {
		err = fail(409, "Rekaman baru dimulai dari revisi nol")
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
	if id != "" {
		err = lockedM2(r, tx, v.Common, id, "personel_laboratorium")
	}
	if err == nil {
		err = relatedDocument(r.Context(), tx, v.LaboratoryID, v.DocumentID)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	status, kind := 201, "PERSONNEL_CREATED"
	if id == "" {
		err = tx.QueryRow(r.Context(), `INSERT INTO personel_laboratorium(laboratorium_id,nama,peran_operasional,lingkup,status_rekaman,revisi,tahun_sumber,referensi_sumber,dokumen_id,catatan) VALUES($1::uuid,$2,$3,COALESCE($4::text[],ARRAY[]::text[]),$5,1,$6,$7,$8::uuid,$9) RETURNING id::text`, v.LaboratoryID, v.Name, nullable(v.Role), v.Fields, v.State, yearValue(v.Year), v.Source, nullable(v.DocumentID), nullable(v.Notes)).Scan(&id)
	} else {
		status, kind = 200, "PERSONNEL_UPDATED"
		_, err = tx.Exec(r.Context(), `UPDATE personel_laboratorium SET nama=$3,peran_operasional=$4,lingkup=COALESCE($5::text[],ARRAY[]::text[]),status_rekaman=$6,revisi=revisi+1,tahun_sumber=$7,referensi_sumber=$8,dokumen_id=$9::uuid,catatan=$10,diperbarui_pada=now() WHERE id=$1::uuid AND laboratorium_id=$2::uuid`, id, v.LaboratoryID, v.Name, nullable(v.Role), v.Fields, v.State, yearValue(v.Year), v.Source, nullable(v.DocumentID), nullable(v.Notes))
	}
	if err == nil {
		err = eventM2(r, tx, a, v.Common, id, kind, "personel_id", hash, v)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, status)
}
func (api *API) addCompetence(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	var v CompetenceInput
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
	if err = lockedM2(r, tx, v.Common, id, "personel_laboratorium"); err == nil {
		err = relatedDocument(r.Context(), tx, v.LaboratoryID, v.DocumentID)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO kompetensi_personel(personel_id,urutan,jenis,judul,lingkup,periode,tanggal,tahun,berlaku_sampai,hasil_dilaporkan,penilai,status_rekaman,referensi_sumber,dokumen_id) SELECT $1::uuid,COALESCE(max(urutan),0)+1,$2,$3,$4,$5,$6::date,$7,$8::date,$9,$10,$11,$12,$13::uuid FROM kompetensi_personel WHERE personel_id=$1::uuid`, id, v.Kind, v.Title, v.Field, nullable(v.Period), nullable(v.Date), yearValue(v.Year), nullable(v.ValidUntil), nullable(v.Result), nullable(v.Evaluator), v.State, v.Source, nullable(v.DocumentID))
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE personel_laboratorium SET revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, id)
	}
	if err == nil {
		err = eventM2(r, tx, a, v.Common, id, "COMPETENCE_RECORDED", "personel_id", hash, v)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, 201)
}
func (api *API) exportPersonnel(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[Personnel](r.Context(), api.db, personnelQuery, ids)
	if err == nil {
		items, err = filterCanonical(api, r, ids, items, "PERSONNEL", func(p Personnel) string { return p.ID })
	}
	if err != nil {
		respondError(w, err)
		return
	}
	q, state, field := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q"))), r.URL.Query().Get("state"), r.URL.Query().Get("field")
	if len(q) > 200 || len(field) > 80 || state != "" && !slices.Contains(states, state) {
		respondError(w, fail(400, "Filter tidak valid"))
		return
	}
	rows := [][]string{}
	for _, p := range items {
		if state == "" && p.State == "ARCHIVED" || state != "" && p.State != state || field != "" && !slices.Contains(p.Fields, field) || q != "" && !strings.Contains(strings.ToLower(p.Name+" "+p.Role), q) {
			continue
		}
		rows = append(rows, []string{p.Name, p.Role, strings.Join(p.Fields, "; "), p.State, describeDate("", p.Year), p.Source, p.Notes})
	}
	if err = exportBook(w, "Personel: rekaman sumber, bukan penetapan pegawai aktif atau kompetensi.", "personel-sistu.xlsx", []string{"Nama", "Peran tercatat", "Lingkup", "Status rekaman", "Tahun sumber", "Sumber", "Catatan"}, rows); err != nil {
		respondError(w, err)
	}
}

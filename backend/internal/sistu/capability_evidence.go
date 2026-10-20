package sistu

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

type EvidenceOption struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Label     string `json:"label"`
	ParentID  string `json:"parentId"`
	Source    string `json:"source"`
	State     string `json:"state"`
	Revision  int    `json:"revision"`
	Checksum  string `json:"checksum"`
	SourceURL string `json:"sourceUrl"`
	HasFile   bool   `json:"hasFile"`
	Year      int    `json:"year"`
	Month     int    `json:"month"`
	Parameter string `json:"parameter"`
	Room      string `json:"room"`
}
type CapabilityEvidence struct {
	ID             string         `json:"id"`
	OwnerVersionID string         `json:"ownerVersionId"`
	Purpose        string         `json:"purpose"`
	Section        string         `json:"section"`
	Target         EvidenceOption `json:"target"`
	RecordedAt     string         `json:"recordedAt"`
	CancelledAt    string         `json:"cancelledAt"`
	Reason         string         `json:"reason"`
}
type EvidenceInput struct {
	Common
	OwnerVersionID string `json:"ownerVersionId"`
	TargetKind     string `json:"targetKind"`
	TargetID       string `json:"targetId"`
	Purpose        string `json:"purpose"`
	Section        string `json:"section"`
}

// The table/column expressions are fixed here, never supplied by the caller.
func evidenceTargetQuery(kind string) (string, string, error) {
	var from, id, title, label, parent, source, state, revision, sha, column string
	switch kind {
	case "DOCUMENT":
		from = `versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id`
		id = "v.id"
		title = "d.judul"
		label = `COALESCE(v.label_versi,v.nama_berkas,'')||' · urutan '||v.urutan`
		parent = "d.id"
		source = "v.referensi_sumber"
		state = "d.status_rekaman"
		revision = "d.revisi"
		sha = "v.checksum_sha256"
		column = "versi_dokumen_id"
	case "METHOD", "ASSURANCE", "SCOPE":
		from = `versi_kapabilitas v JOIN rekaman_kapabilitas d ON d.id=v.rekaman_id AND d.jenis='` + kind + `'`
		id = "v.id"
		title = "d.kode||' · '||v.judul"
		label = `COALESCE(v.label_versi,'')||' · urutan '||v.urutan`
		parent = "d.id"
		source = "v.referensi_sumber"
		state = "v.status_rekaman"
		revision = "d.revisi"
		sha = "NULL::text"
		column = "versi_kapabilitas_id"
	case "ASSET":
		from = "alat_laboratorium d"
		id = "d.id"
		title = "d.nama||' · '||COALESCE(d.nomor_seri,d.kode_alat)"
		label = "COALESCE(d.kategori,'')"
		parent = "d.id"
		source = "d.referensi_sumber"
		state = "d.status_rekaman"
		revision = "d.revisi"
		sha = "NULL::text"
		column = "alat_id"
	case "CALIBRATION":
		from = "kalibrasi_alat v JOIN alat_laboratorium d ON d.id=v.alat_laboratorium_id"
		id = "v.id"
		title = "d.nama||' · '||COALESCE(v.fungsi_pengukuran,'Kalibrasi')"
		label = "COALESCE(v.nomor_sertifikat,v.dikalibrasi_pada::text,v.tahun_kalibrasi::text,'Tanggal belum tercantum')"
		parent = "d.id"
		source = "v.referensi_sumber"
		state = "d.status_rekaman"
		revision = "d.revisi"
		sha = "NULL::text"
		column = "kalibrasi_id"
	case "COMPETENCE":
		from = "kompetensi_personel v JOIN personel_laboratorium d ON d.id=v.personel_id"
		id = "v.id"
		title = "d.nama||' · '||v.judul"
		label = "v.jenis||' · '||COALESCE(v.tanggal::text,v.tahun::text,v.periode,'Periode belum tercantum')"
		parent = "d.id"
		source = "v.referensi_sumber"
		state = "v.status_rekaman"
		revision = "d.revisi"
		sha = "NULL::text"
		column = "kompetensi_id"
	case "ENVIRONMENT":
		from = "seri_lingkungan d"
		id = "d.id"
		title = "d.ruang||' · '||d.parameter||' ('||d.satuan||')'"
		label = "d.tahun::text||' · bulan '||COALESCE(d.bulan::text,'belum tercantum')"
		parent = "d.id"
		source = "d.referensi_sumber"
		state = "d.status_rekaman"
		revision = "d.revisi"
		sha = "NULL::text"
		column = "lingkungan_id"
	default:
		return "", "", fail(400, "Jenis bukti belum didukung")
	}
	extra := `,'sourceUrl','','hasFile',false`
	if kind == "DOCUMENT" {
		extra = `,'sourceUrl',COALESCE(v.url_sumber,''),'hasFile',v.lampiran_id IS NOT NULL`
	}
	if kind == "ENVIRONMENT" {
		extra += `,'year',d.tahun,'month',COALESCE(d.bulan,0),'parameter',d.parameter,'room',d.ruang`
	}
	query := `SELECT jsonb_build_object('id',` + id + `,'kind','` + kind + `','title',` + title + `,'label',` + label + `,'parentId',` + parent + `,'source',COALESCE(` + source + `,''),'state',` + state + `,'revision',` + revision + `,'checksum',COALESCE(` + sha + `,'')` + extra + `) FROM ` + from + ` WHERE d.laboratorium_id=ANY($1::uuid[])`
	return query, column, nil
}
func (api *API) evidenceOptions(w http.ResponseWriter, r *http.Request) {
	_, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	kind, q := r.URL.Query().Get("kind"), strings.TrimSpace(r.URL.Query().Get("q"))
	if !text(q, 200, false) {
		respondError(w, fail(400, "Pencarian terlalu panjang"))
		return
	}
	query, _, err := evidenceTargetQuery(kind)
	if err != nil {
		respondError(w, err)
		return
	}
	// Filter the projected title, label and source before the bounded result set.
	options, err := loadRows[EvidenceOption](r.Context(), api.db, `SELECT x.item FROM (`+query+` ) AS x(item) WHERE strpos(lower((x.item->>'title')||' '||(x.item->>'label')||' '||(x.item->>'source')),lower($2))>0 ORDER BY x.item->>'title',x.item->>'label',x.item->>'id' LIMIT 101`, ids, q)
	if err != nil {
		respondError(w, err)
		return
	}
	more := len(options) > 100
	if more {
		options = options[:100]
	}
	respond(w, 200, map[string]any{"items": options, "more": more})
}
func readCapabilityEvidence(ctx context.Context, db querier, id string) ([]CapabilityEvidence, error) {
	return loadRows[CapabilityEvidence](ctx, db, `SELECT jsonb_build_object('id',b.id,'ownerVersionId',COALESCE(b.versi_pemilik_id::text,''),'purpose',b.tujuan,'section',COALESCE(b.referensi_bagian,''),'target',b.cuplikan,'recordedAt',b.dicatat_pada,'cancelledAt',COALESCE(x.dicatat_pada::text,''),'reason',COALESCE(x.alasan,'')) FROM bukti_kapabilitas b LEFT JOIN pembatalan_bukti_kapabilitas x ON x.bukti_id=b.id WHERE rekaman_id=$1::uuid ORDER BY b.dicatat_pada DESC,b.id`, id)
}
func (api *API) cmcEvidence(w http.ResponseWriter, r *http.Request) {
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
	var lab, record string
	err = api.db.QueryRow(r.Context(), `SELECT c.laboratorium_id::text,COALESCE(r.id::text,'') FROM kemampuan_cmc c LEFT JOIN rekaman_kapabilitas r ON r.cmc_id=c.id WHERE c.id=$1::uuid AND c.laboratorium_id=ANY($2::uuid[])`, id, ids).Scan(&lab, &record)
	if errors.Is(err, pgx.ErrNoRows) {
		err = fail(404, "CMC tidak ditemukan dalam lab Anda")
	}
	if err != nil {
		respondError(w, err)
		return
	}
	c := Capability{LaboratoryID: lab, Kind: "CMC", Code: id, CmcID: id}
	evidence := []CapabilityEvidence{}
	history := []Event{}
	if record != "" {
		c, err = readCapability(r.Context(), api.db, ids, record)
		if err == nil {
			evidence, err = readCapabilityEvidence(r.Context(), api.db, record)
		}
		if err == nil {
			history, err = capabilityHistory(r.Context(), api.db, record)
		}
	}
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"item": c, "evidence": evidence, "history": history})
}
func (v EvidenceInput) validate() error {
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !validDocumentID(v.OwnerVersionID) || !uuidPattern.MatchString(v.TargetID) || !text(v.Purpose, 240, true) || !text(v.Section, 2000, false) {
		return fail(400, "Pilih bukti dan jelaskan kegunaannya")
	}
	_, _, err := evidenceTargetQuery(v.TargetKind)
	return err
}
func (api *API) addCapabilityEvidence(w http.ResponseWriter, r *http.Request) {
	api.addEvidence(w, r, false)
}
func (api *API) addCmcEvidence(w http.ResponseWriter, r *http.Request) { api.addEvidence(w, r, true) }
func (api *API) addEvidence(w http.ResponseWriter, r *http.Request, cmc bool) {
	if !api.guard(w, r) {
		return
	}
	id, err := idValue(r)
	var v EvidenceInput
	if err == nil {
		err = decode(w, r, &v)
	}
	if err == nil {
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
	if cmc {
		var found bool
		err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM kemampuan_cmc WHERE id=$1::uuid AND laboratorium_id=$2::uuid)`, id, v.LaboratoryID).Scan(&found)
		if err == nil && !found {
			err = fail(404, "CMC tidak ditemukan dalam lab Anda")
		}
		if err == nil {
			_, err = tx.Exec(r.Context(), `INSERT INTO rekaman_kapabilitas(laboratorium_id,jenis,kode,cmc_id) VALUES($1::uuid,'CMC',$2::text,$2::uuid) ON CONFLICT(cmc_id) DO NOTHING`, v.LaboratoryID, id)
		}
		if err == nil {
			err = tx.QueryRow(r.Context(), `SELECT id::text FROM rekaman_kapabilitas WHERE cmc_id=$1::uuid`, id).Scan(&id)
		}
	}
	var c Capability
	if err == nil {
		c, err = lockCapability(r, tx, v.Common, id)
	}
	if err == nil && ((c.Kind == "CMC") != cmc) {
		err = fail(400, "Gunakan paket bukti pada jenis rekaman yang sesuai")
	}
	if err == nil && c.Latest != nil && c.Latest.State == "ARCHIVED" {
		err = fail(409, "Rekaman diarsipkan. Catat versi baru sebelum menautkan bukti.")
	}
	if err == nil {
		if cmc && v.OwnerVersionID != "" || !cmc && v.OwnerVersionID == "" {
			err = fail(400, "Pilih versi rekaman pemilik bukti")
		}
		if !cmc && err == nil {
			var found bool
			err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM versi_kapabilitas WHERE id=$1::uuid AND rekaman_id=$2::uuid)`, v.OwnerVersionID, id).Scan(&found)
			if err == nil && !found {
				err = fail(400, "Versi pemilik tidak sesuai rekaman")
			}
		}
	}
	query, column, _ := evidenceTargetQuery(v.TargetKind)
	var target EvidenceOption
	if err == nil {
		options, e := loadRows[EvidenceOption](r.Context(), tx, `SELECT x.item FROM (`+query+`) AS x(item) WHERE x.item->>'id'=$2`, []string{v.LaboratoryID}, v.TargetID)
		err = e
		if err == nil && len(options) != 1 {
			err = fail(400, "Bukti tidak ditemukan dalam lab yang sama")
		}
		if err == nil {
			target = options[0]
			if (v.TargetKind == "METHOD" || v.TargetKind == "ASSURANCE" || v.TargetKind == "SCOPE") && target.ParentID == id {
				err = fail(400, "Bukti tidak dapat merujuk rekaman itu sendiri")
			}
		}
	}
	if err == nil {
		var duplicate bool
		err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM bukti_kapabilitas b WHERE rekaman_id=$1::uuid AND versi_pemilik_id IS NOT DISTINCT FROM $2::uuid AND `+column+`=$3::uuid AND NOT EXISTS(SELECT 1 FROM pembatalan_bukti_kapabilitas x WHERE x.bukti_id=b.id))`, id, nullable(v.OwnerVersionID), v.TargetID).Scan(&duplicate)
		if err == nil && duplicate {
			err = fail(409, "Bukti ini sudah ditautkan ke versi yang dipilih")
		}
	}
	if err == nil {
		raw, _ := json.Marshal(target)
		_, err = tx.Exec(r.Context(), `INSERT INTO bukti_kapabilitas(rekaman_id,versi_pemilik_id,`+column+`,tujuan,referensi_bagian,cuplikan) VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6::jsonb)`, id, nullable(v.OwnerVersionID), v.TargetID, v.Purpose, nullable(v.Section), raw)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE rekaman_kapabilitas SET revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, id)
	}
	if err == nil {
		err = capabilityEvent(r, tx, a, v.Common, id, "CAPABILITY_EVIDENCE_LINKED", hash, map[string]any{"evidence": v, "target": target})
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, 201)
}
func (api *API) cancelCapabilityEvidence(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	id, err := idValue(r)
	evidence := r.PathValue("evidence")
	var v struct {
		Common
		Reason string `json:"reason"`
	}
	if err == nil {
		err = decode(w, r, &v)
	}
	if err == nil {
		err = v.Common.validate()
	}
	if err == nil && (!uuidPattern.MatchString(evidence) || !text(v.Reason, 2000, true)) {
		err = fail(400, "Sertakan alasan pembatalan tautan bukti")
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
	_, err = lockCapability(r, tx, v.Common, id)
	if err == nil {
		var found bool
		err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM bukti_kapabilitas WHERE id=$1::uuid AND rekaman_id=$2::uuid)`, evidence, id).Scan(&found)
		if err == nil && !found {
			err = fail(404, "Tautan bukti tidak ditemukan pada rekaman")
		}
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO pembatalan_bukti_kapabilitas(bukti_id,alasan) VALUES($1::uuid,$2)`, evidence, v.Reason)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE rekaman_kapabilitas SET revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, id)
	}
	if err == nil {
		err = capabilityEvent(r, tx, a, v.Common, id, "CAPABILITY_EVIDENCE_CANCELLED", hash, map[string]any{"evidenceId": evidence, "reason": v.Reason})
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, 200)
}

package sistu

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Completion is a separate immutable receipt over an already persisted plan
// version. It does not rewrite the plan's source, process, amount or revision.
type recalibrationCompletionInput struct {
	Common
	Confirmed bool                             `json:"confirmed"`
	Reason    string                           `json:"reason"`
	Records   []recalibrationCompletionRowInput `json:"records"`
}

type recalibrationCompletionRowInput struct {
	AssetID           string `json:"assetId"`
	AssetRevision     int    `json:"assetRevision"`
	Function          string `json:"function"`
	CalibratedAt      string `json:"calibratedAt"`
	DueAt             string `json:"dueAt"`
	Certificate       string `json:"certificate"`
	DocumentVersionID string `json:"documentVersionId"`
	Provider          string `json:"provider"`
	Result            string `json:"result"`
	Notes             string `json:"notes"`
}

type recalibrationCompletionRow struct {
	recalibrationCompletionRowInput
	CalibrationID string         `json:"calibrationId"`
	Source        string         `json:"source"`
	Proof         EvidenceOption `json:"proof"`
}

type recalibrationCompletion struct {
	ID            string                        `json:"id"`
	PlanID        string                        `json:"planId"`
	PlanVersionID string                        `json:"planVersionId"`
	PlanRevision  int                           `json:"planRevision"`
	ReceivedLab   string                        `json:"receivedLab"`
	RecordedAt    string                        `json:"recordedAt"`
	Actor         completionActor               `json:"actor"`
	Reason        string                        `json:"reason"`
	Records       []recalibrationCompletionRow   `json:"records"`
}

type completionActor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (v *recalibrationCompletionInput) validate() error {
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !v.Confirmed || v.Revision < 1 || !text(v.Reason, 2000, true) || len(v.Records) == 0 || len(v.Records) > 200 {
		return fail(400, "Konfirmasi PIC, alasan, dan 1–200 hasil kalibrasi wajib diisi")
	}
	seen := map[string]bool{}
	revisions, counts := map[string]int{}, map[string]int{}
	for i := range v.Records {
		row := &v.Records[i]
		row.AssetID, row.DocumentVersionID = strings.ToLower(row.AssetID), strings.ToLower(row.DocumentVersionID)
		row.Function = strings.TrimSpace(row.Function)
		key := row.AssetID + ":" + strings.ToLower(row.Function)
		if !uuidPattern.MatchString(row.AssetID) || !uuidPattern.MatchString(row.DocumentVersionID) || row.AssetRevision < 1 ||
			!text(row.Function, 240, false) || row.CalibratedAt == "" || !dateValid(row.CalibratedAt, 0) || !dateValid(row.DueAt, 0) || row.DueAt != "" && row.DueAt < row.CalibratedAt ||
			!text(row.Certificate, 240, true) || !text(row.Provider, 240, false) || !text(row.Result, 4000, false) || !text(row.Notes, 4000, false) || seen[key] {
			return fail(400, "Setiap hasil memerlukan alat, fungsi unik, tanggal kalibrasi lengkap, nomor sertifikat, dan versi bukti. Jatuh tempo manual tidak boleh mendahului kalibrasi.")
		}
		if revision, ok := revisions[row.AssetID]; ok && revision != row.AssetRevision {
			return fail(400, "Semua fungsi pada alat yang sama harus memakai revisi alat yang sama")
		}
		seen[key], revisions[row.AssetID] = true, row.AssetRevision
		counts[row.AssetID]++
	}
	for _, row := range v.Records {
		if counts[row.AssetID] > 1 && row.Function == "" {
			return fail(400, "Beberapa hasil untuk satu alat memerlukan nama fungsi yang berbeda")
		}
	}
	return nil
}

// A member is a literal source row, not a physical identity. Repeated UUIDs
// collapse for coverage; every literal row still needs an explicit asset link.
func completionAssets(data maintenanceData) ([]string, error) {
	unique := map[string]bool{}
	if data.Recalibration != nil && len(data.Recalibration.Members) > 0 {
		if data.AssetID != "" {
			return nil, fail(400, "Rencana kelompok tidak boleh memakai tautan alat tunggal")
		}
		for _, member := range data.Recalibration.Members {
			if member.AssetID == "" {
				return nil, fail(400, "Tautkan seluruh anggota ke inventaris sebelum menyelesaikan rencana")
			}
			unique[strings.ToLower(member.AssetID)] = true
		}
	} else if data.AssetID != "" {
		unique[strings.ToLower(data.AssetID)] = true
	} else {
		return nil, fail(400, "Tautkan alat inventaris sebelum menyelesaikan rencana")
	}
	ids := make([]string, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, nil
}

const recalibrationCompletionJSON = `(SELECT jsonb_build_object('id',x.id,'planId',x.rencana_id,'planVersionId',x.versi_rencana_id,'planRevision',x.revisi_rencana,'receivedLab',x.diterima_lab,'recordedAt',x.dicatat_pada,'actor',jsonb_build_object('id',x.aktor_id,'name',x.nama_aktor),'reason',x.alasan,'records',COALESCE((SELECT jsonb_agg(jsonb_build_object('assetId',y.alat_id,'assetRevision',y.revisi_alat,'calibrationId',c.id,'function',COALESCE(c.fungsi_pengukuran,''),'calibratedAt',COALESCE(c.dikalibrasi_pada::text,''),'dueAt',COALESCE(c.jatuh_tempo_berikutnya::text,''),'certificate',COALESCE(c.nomor_sertifikat,''),'documentVersionId',y.versi_dokumen_id,'provider',COALESCE(c.penyedia,''),'result',COALESCE(c.ringkasan_hasil,''),'notes',COALESCE(c.catatan,''),'source',COALESCE(c.referensi_sumber,''),'proof',y.cuplikan_bukti) ORDER BY y.urutan) FROM hasil_penyelesaian_rekalibrasi y JOIN kalibrasi_alat c ON c.id=y.kalibrasi_id WHERE y.penyelesaian_id=x.id),'[]'::jsonb)) FROM penyelesaian_rekalibrasi x WHERE x.rencana_id=r.id)`

func readRecalibrationCompletion(r *http.Request, db querier, planID string) (*recalibrationCompletion, error) {
	var raw []byte
	err := db.QueryRow(r.Context(), `SELECT `+recalibrationCompletionJSON+` FROM rencana_pemeliharaan_lab r WHERE r.id=$1::uuid`, planID).Scan(&raw)
	if err != nil || len(raw) == 0 {
		return nil, err
	}
	var value recalibrationCompletion
	if err = json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	return &value, nil
}

func (api *API) completeRecalibration(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	id, err := idValue(r)
	var input recalibrationCompletionInput
	if err == nil {
		err = decode(w, r, &input)
	}
	if err == nil {
		err = input.validate()
	}
	if err != nil {
		respondError(w, err)
		return
	}
	tx, a, err := api.writeTransaction(r, input.LaboratoryID)
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	lab, _ := a.lab(input.LaboratoryID)
	if lab.Code != "SNSU-MASSA" {
		respondError(w, fail(403, "Penyelesaian rekalibrasi tersedia untuk PIC Lab Massa"))
		return
	}
	// Same laboratory lock and order as plan edits/imports. A completion cannot
	// race a membership change or leave results on an obsolete plan version.
	_, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,75)),pg_advisory_xact_lock(hashtextextended($2,76))`, input.LaboratoryID, input.RequestID)
	if err != nil {
		respondError(w, err)
		return
	}
	hash := requestHash("recalibration-completion:"+strings.ToLower(id), input)
	var priorPlan, priorActor, priorHash, priorLab string
	err = tx.QueryRow(r.Context(), `SELECT rencana_id::text,aktor_id::text,hash_permintaan,laboratorium_id::text FROM penyelesaian_rekalibrasi WHERE id_permintaan=$1::uuid`, input.RequestID).Scan(&priorPlan, &priorActor, &priorHash, &priorLab)
	if err == nil {
		if priorPlan != strings.ToLower(id) || priorActor != a.userID || priorHash != hash || priorLab != input.LaboratoryID {
			respondError(w, fail(409, "Kunci permintaan telah digunakan untuk penyelesaian lain"))
			return
		}
		value, readErr := readRecalibrationCompletion(r, tx, priorPlan)
		if readErr != nil {
			respondError(w, readErr)
			return
		}
		if err = tx.Commit(r.Context()); err != nil {
			respondError(w, err)
			return
		}
		respond(w, 200, map[string]any{"id": priorPlan, "revision": value.PlanRevision, "replayed": true, "completion": value})
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		respondError(w, err)
		return
	}
	value, err := storeRecalibrationCompletion(r, tx, a, id, input, hash)
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 201, map[string]any{"id": id, "revision": value.PlanRevision, "replayed": false, "completion": value})
}

func storeRecalibrationCompletion(r *http.Request, tx pgx.Tx, a access, id string, input recalibrationCompletionInput, hash string) (*recalibrationCompletion, error) {
	var labID, kind string
	var revision int
	err := tx.QueryRow(r.Context(), `SELECT laboratorium_id::text,jenis,revisi FROM rencana_pemeliharaan_lab WHERE id=$1::uuid FOR UPDATE`, id).Scan(&labID, &kind, &revision)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && labID != input.LaboratoryID {
		return nil, fail(404, "Rencana tidak tersedia pada laboratorium ini")
	}
	if err != nil {
		return nil, err
	}
	if kind != "RECALIBRATION_PLAN" || revision != input.Revision {
		return nil, fail(409, "Revisi rencana telah berubah atau jenis rekaman tidak sesuai")
	}
	var completed bool
	if err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM penyelesaian_rekalibrasi WHERE rencana_id=$1::uuid)`, id).Scan(&completed); err != nil {
		return nil, err
	}
	if completed {
		return nil, fail(409, "Rencana ini telah diselesaikan; riwayat penyelesaian tidak dapat ditimpa")
	}
	var versionID string
	var data maintenanceData
	err = tx.QueryRow(r.Context(), `SELECT id::text,data FROM versi_rencana_pemeliharaan_lab WHERE rekaman_id=$1::uuid AND urutan=$2`, id, revision).Scan(&versionID, &data)
	if err != nil {
		return nil, err
	}
	workflow := data.ExternalCalibration
	if data.State == "ARCHIVED" || data.State == "CANCELLED" || workflow == nil || workflow.Stage != "RECEIVED_LAB" || workflow.Dates.ReceivedLab == "" {
		return nil, fail(400, "Simpan tahap Diterima lab dan tanggal penerimaan sebelum menyelesaikan rencana")
	}
	ids, err := completionAssets(data)
	if err != nil {
		return nil, err
	}
	rowsByAsset := map[string][]recalibrationCompletionRowInput{}
	usedProofs := map[string]bool{}
	for _, row := range input.Records {
		if row.CalibratedAt > workflow.Dates.ReceivedLab || workflow.Dates.CertificateIssued != "" && row.CalibratedAt > workflow.Dates.CertificateIssued {
			return nil, fail(400, "Tanggal kalibrasi tidak boleh sesudah penerimaan lab atau tanggal sertifikat yang telah dicatat")
		}
		rowsByAsset[row.AssetID] = append(rowsByAsset[row.AssetID], row)
		usedProofs[row.DocumentVersionID] = true
	}
	if len(rowsByAsset) != len(ids) {
		return nil, fail(400, "Hasil kalibrasi harus mencakup tepat seluruh alat yang ditautkan pada rencana")
	}
	for _, assetID := range ids {
		rows := rowsByAsset[assetID]
		if len(rows) == 0 {
			return nil, fail(400, "Setiap alat tertaut memerlukan hasil kalibrasi")
		}
		var current int
		var state string
		err = tx.QueryRow(r.Context(), `SELECT revisi,status_rekaman FROM alat_laboratorium WHERE id=$1::uuid AND laboratorium_id=$2::uuid FOR UPDATE`, assetID, labID).Scan(&current, &state)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fail(400, "Alat tertaut tidak tersedia pada laboratorium yang sama")
		}
		if err != nil {
			return nil, err
		}
		if state == "ARCHIVED" || current != rows[0].AssetRevision {
			return nil, fail(409, "Alat telah berubah atau diarsipkan. Muat ulang sebelum meninjau hasil.")
		}
		if rows[0].Function == "" {
			var hasFunctions bool
			if err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM kalibrasi_alat WHERE alat_laboratorium_id=$1::uuid AND btrim(COALESCE(fungsi_pengukuran,''))<>'')`, assetID).Scan(&hasFunctions); err != nil {
				return nil, err
			}
			if hasFunctions {
				return nil, fail(400, "Pilih atau isi fungsi untuk alat yang memiliki riwayat fungsi berbeda")
			}
		}
	}
	proofWorkflow := &externalCalibration{}
	for _, proof := range workflow.Proofs {
		if proof.Purpose == "CERTIFICATE" && usedProofs[strings.ToLower(proof.DocumentVersionID)] {
			proofWorkflow.Proofs = append(proofWorkflow.Proofs, proof)
		}
	}
	if len(proofWorkflow.Proofs) != len(usedProofs) {
		return nil, fail(400, "Setiap hasil harus memakai versi sertifikat yang sudah disimpan sebagai bukti rencana")
	}
	sort.Slice(proofWorkflow.Proofs, func(i, j int) bool { return proofWorkflow.Proofs[i].DocumentVersionID < proofWorkflow.Proofs[j].DocumentVersionID })
	for _, proof := range proofWorkflow.Proofs {
		// Source disabling and document archival serialize with this new
		// binding, rather than racing its access check. Archived snapshots
		// remain readable in old history but cannot create a new actual row.
		if _, err = tx.Exec(r.Context(), `SELECT s.id FROM versi_berkas_sumber_sistu v JOIN berkas_sumber_sistu f ON f.id=v.berkas_id JOIN sumber_dokumen_sistu s ON s.id=f.sumber_id WHERE v.versi_dokumen_id=$1::uuid ORDER BY s.id,f.id FOR SHARE OF s,f`, proof.DocumentVersionID); err != nil {
			return nil, err
		}
		var documentID string
		err = tx.QueryRow(r.Context(), `SELECT d.id::text FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id WHERE v.id=$1::uuid AND d.laboratorium_id=$2::uuid AND d.status_rekaman<>'ARCHIVED' FOR SHARE OF d`, proof.DocumentVersionID, labID).Scan(&documentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fail(400, "Sertifikat untuk hasil baru tidak tersedia atau telah diarsipkan")
		}
		if err != nil {
			return nil, err
		}
	}
	evidence, err := resolveExternalCalibrationEvidence(r, tx, labID, id, revision, proofWorkflow)
	if err != nil {
		return nil, err
	}
	proofs := map[string]EvidenceOption{}
	for _, proof := range evidence {
		proofs[strings.ToLower(proof.DocumentVersionID)] = proof.Target
	}
	var completionID string
	err = tx.QueryRow(r.Context(), `INSERT INTO penyelesaian_rekalibrasi(rencana_id,versi_rencana_id,laboratorium_id,revisi_rencana,diterima_lab,aktor_id,nama_aktor,alasan,id_permintaan,hash_permintaan) SELECT $1::uuid,$2::uuid,$3::uuid,$4,$5::date,u.id,u.nama_tampilan,$6,$7::uuid,$8 FROM pengguna u WHERE u.id=$9::uuid RETURNING id::text`, id, versionID, labID, revision, workflow.Dates.ReceivedLab, input.Reason, input.RequestID, hash, a.userID).Scan(&completionID)
	if err != nil {
		return nil, err
	}
	nextRevision := map[string]int{}
	for i, row := range input.Records {
		if nextRevision[row.AssetID] == 0 {
			nextRevision[row.AssetID] = row.AssetRevision
		}
		source := fmt.Sprintf("Penyelesaian rekalibrasi %s; versi rencana %s; sertifikat %s", completionID, versionID, row.DocumentVersionID)
		var calibrationID string
		err = tx.QueryRow(r.Context(), `INSERT INTO kalibrasi_alat(alat_laboratorium_id,fungsi_pengukuran,jenis_kalibrasi,dikalibrasi_pada,jatuh_tempo_berikutnya,nomor_sertifikat,penyedia,ringkasan_hasil,referensi_sumber,catatan) VALUES($1::uuid,$2,'EXTERNAL',$3::date,$4::date,$5,$6,$7,$8,$9) RETURNING id::text`, row.AssetID, nullable(row.Function), row.CalibratedAt, nullable(row.DueAt), row.Certificate, nullable(row.Provider), nullable(row.Result), source, nullable(row.Notes)).Scan(&calibrationID)
		if err != nil {
			return nil, err
		}
		raw, err := json.Marshal(proofs[row.DocumentVersionID])
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO hasil_penyelesaian_rekalibrasi(penyelesaian_id,urutan,alat_id,revisi_alat,kalibrasi_id,versi_dokumen_id,cuplikan_bukti) VALUES($1::uuid,$2,$3::uuid,$4,$5::uuid,$6::uuid,$7::jsonb)`, completionID, i+1, row.AssetID, row.AssetRevision, calibrationID, row.DocumentVersionID, raw)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO dokumen_alat(alat_id,dokumen_id) SELECT $1::uuid,dokumen_id FROM versi_dokumen_laboratorium WHERE id=$2::uuid ON CONFLICT DO NOTHING`, row.AssetID, row.DocumentVersionID)
		if err == nil {
			_, err = tx.Exec(r.Context(), `UPDATE alat_laboratorium SET revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, row.AssetID)
		}
		if err != nil {
			return nil, err
		}
		var eventID string
		if err = tx.QueryRow(r.Context(), `SELECT gen_random_uuid()::text`).Scan(&eventID); err != nil {
			return nil, err
		}
		snapshot := map[string]any{"completionId": completionID, "planId": id, "planVersionId": versionID, "reason": input.Reason, "record": recalibrationCompletionRow{recalibrationCompletionRowInput: row, CalibrationID: calibrationID, Source: source, Proof: proofs[row.DocumentVersionID]}}
		err = appendEvent(r, tx, a, Common{LaboratoryID: labID, Revision: nextRevision[row.AssetID], RequestID: eventID}, row.AssetID, "CALIBRATION_RECORDED", false, hash, snapshot)
		if err != nil {
			return nil, err
		}
		nextRevision[row.AssetID]++
	}
	return readRecalibrationCompletion(r, tx, id)
}

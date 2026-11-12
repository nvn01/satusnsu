package adminops

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const previewWideKey = "18446744073709551615"

func reconciliationFixture(contracts []sourceContract, records map[string][]map[string]string) string {
	var out strings.Builder
	out.WriteString("-- MariaDB HeidiSQL\nCREATE DATABASE IF NOT EXISTS `db_sparta` /*!40100 DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci */;\n")
	for _, table := range contracts {
		columns := make([]string, 0, len(table.Columns))
		structure := make([]string, 0, len(table.Columns))
		for _, col := range table.Columns {
			name := "`" + col.Name + "`"
			columns = append(columns, name)
			structure = append(structure, name+" "+col.Type)
		}
		out.WriteString("CREATE TABLE `" + table.Table + "` (" + strings.Join(structure, ",") + ");\n")
		for _, record := range records[table.Table] {
			values := make([]string, 0, len(table.Columns))
			for _, col := range table.Columns {
				value, ok := record[col.Name]
				if !ok {
					value = "NULL"
				}
				values = append(values, value)
			}
			out.WriteString("INSERT INTO `" + table.Table + "` (" + strings.Join(columns, ",") + ") VALUES (" + strings.Join(values, ",") + ");\n")
		}
	}
	return out.String()
}

func previewFixturePair(t *testing.T) (string, string) {
	t.Helper()
	v1, err := reconciliationV1Catalog(96)
	if err != nil {
		t.Fatal(err)
	}
	v2, err := reconciliationV2Catalog()
	if err != nil {
		t.Fatal(err)
	}
	before := map[string][]map[string]string{v1RequestTable: {
		{"id_pendaftarankalibrasi": "23", "attr_noorder": "'E-OLD'", "attr_urut": "'REG-OLD'", "attr_nosertifikat": "'TEST-CERT-OLD'", "attr_pengesahan": "'2026-10-10'", "attr_tipe_lab": "'massa'"},
		{"id_pendaftarankalibrasi": "34", "attr_noorder": "'E-MATCH'", "attr_nosertifikat": "'TEST-CERT-PAIR'", "attr_tanggal_daftar": "'2026-10-04'", "attr_tipe_lab": "'panjang'"},
	}}
	after := map[string][]map[string]string{
		"kalibrasi": {
			{"id": "34", "no_order": "'E-MATCH'", "tgl_pendaftaran": "'2026-10-05'", "alat_id": "1", "status_tracking_id": "13"},
			{"id": previewWideKey, "no_order": "'E-NEW'", "tgl_pendaftaran": "'2026-11-06'", "alat_id": "1", "status_tracking_id": "3"},
			{"id": "99", "no_order": "'E-LAB'", "tgl_pendaftaran": "'2026-11-02'", "status_tracking_id": "3"},
		},
		"kalibrasi_sertifikat":          {{"kalibrasi_id": "34", "no_sertifikat": "'TEST-CERT-PAIR'"}},
		"kalibrasi_pelaksanaan":         {{"kalibrasi_id": "34", "tgl_penyeliaan": "'2026-10-06'", "tgl_persetujuan": "'2026-10-06'", "tgl_pengesahan": "'2026-10-06'", "tgl_target_selesai": "'2026-10-07'"}},
		"kalibrasi_riwayat_ubah_target": {{"id": "90", "kalibrasi_id": "34", "tgl_lama": "'2026-10-07'", "tgl_baru": "'2026-10-09'"}},
		"alat":                          {{"id": "1", "jenis_layanan_id": "1"}},
		"jenis_layanan":                 {{"id": "1", "slug": "'metrologi-massa'", "direktorat_id": "1"}},
		"direktorat":                    {{"id": "1", "alias": "'MRB'"}},
		"status_tracking":               {{"id": "13", "status_kalab": "'Disahkan'"}, {"id": "3", "status_kalab": "'Pendaftaran diterima'"}},
		"kalibrasi_monitoring": {
			{"id": "1", "kalibrasi_id": "34", "standar_layanan_id": "1", "target": "2", "realisasi": "0", "status": "'Lebih Cepat'"},
			{"id": "2", "kalibrasi_id": "34", "standar_layanan_id": "3", "target": "2", "realisasi": "3", "status": "'Terlambat'"},
			{"id": "3", "kalibrasi_id": "34", "standar_layanan_id": "4", "target": "1", "realisasi": "1", "status": "'Tepat Waktu'"},
			{"id": "4", "kalibrasi_id": "34", "standar_layanan_id": "5", "target": "1", "realisasi": "1", "status": "'Tepat Waktu'"},
		},
	}
	for stage := 1; stage <= 5; stage++ {
		after["standar_layanan"] = append(after["standar_layanan"], map[string]string{"id": strconv.Itoa(stage), "standar_layanan": fmt.Sprintf("'Tahap %d'", stage)})
	}
	return reconciliationFixture(v1, before), reconciliationFixture(v2, after)
}

func TestReconciliationV2ContractPreservesUnsignedSourceKeys(t *testing.T) {
	_, backup := previewFixturePair(t)
	contracts, err := reconciliationV2Catalog()
	if err != nil {
		t.Fatal(err)
	}
	var sourceIDs []string
	report, err := extractWithCatalog(context.Background(), strings.NewReader(backup), reconciliationVersion, contracts, func(row extractedRow) error {
		if row.Table == "kalibrasi" {
			var fields sourceValues
			if err := json.Unmarshal(row.Data, &fields); err != nil {
				return err
			}
			if len(fields) != len(v2PreviewTables["kalibrasi"].columns) || fields["user_id"] != nil {
				t.Fatal("unexpected column retained")
			}
			sourceIDs = append(sourceIDs, fields.key("id"))
		}
		return nil
	}, nil)
	if err != nil || len(report.Tables) != 128 || !slices.Equal(sourceIDs, []string{"34", previewWideKey, "99"}) {
		t.Fatalf("V2 extraction: %v, keys=%v", err, sourceIDs)
	}
}

func TestReconciliationKeepsAmbiguousCertificatesVisible(t *testing.T) {
	v1 := []previewOrder{{SourceID: "1", Certificate: "TEST-SHARED"}, {SourceID: "2", Certificate: "TEST-SHARED"}}
	v2 := []previewOrder{{SourceID: "1", Certificate: "TEST-SHARED"}}
	var summary reconciliationSummary
	rows := comparePreviewOrders(v1, v2, nil, &summary)
	if len(rows) != 3 || summary.CertificatePairs != 0 {
		t.Fatalf("ambiguous certificate paired: %+v", summary)
	}
	for _, row := range rows {
		if row.Kind != matchUnclear || (row.V1 == nil) == (row.V2 == nil) {
			t.Fatalf("ambiguous source row was not preserved: %+v", row)
		}
	}
}

func TestReconciliationLabDifferenceUsesResolvedScope(t *testing.T) {
	lab := &previewLab{Slug: "lab-massa"}
	old := previewOrder{SourceID: "1", Lab: "massa", ResolvedLab: lab}
	new := previewOrder{SourceID: "1", Lab: "metrologi-massa", ResolvedLab: lab}
	if result := reconcilePair(&old, &new, "certificate", ""); result.Kind != matchIdentical {
		t.Fatalf("same lab resolved from different source labels: %+v", result.Changes)
	}
	new.ResolvedLab = nil
	if result := reconcilePair(&old, &new, "certificate", ""); result.Kind != matchIdentical {
		t.Fatalf("missing lab reference reported as a known conflict: %+v", result.Changes)
	}
}

func TestCISpartaReconciliationPreview(t *testing.T) {
	ctx, db, actor := integrationDB(t)
	if _, err := db.Exec(ctx, `INSERT INTO hak_akses(pengguna_id,aplikasi_id,peran_id) SELECT $1::uuid,a.id,p.id FROM aplikasi a CROSS JOIN peran p WHERE a.kode='main-portal' AND p.kode='admin_sparta_publish'`, actor.ID); err != nil {
		t.Fatal(err)
	}
	var canonical string
	if err := db.QueryRow(ctx, `WITH batch AS (INSERT INTO batch_impor(sistem_sumber) VALUES('SPARTA') RETURNING id)
 INSERT INTO permohonan_layanan(sumber,id_sumber,jenis_layanan,tabel_sumber,batch_impor_id) SELECT 'SPARTA','23','kalibrasi',$1,id FROM batch RETURNING id::text`, v1RequestTable).Scan(&canonical); err != nil {
		t.Fatal(err)
	}
	var initialBatch string
	if err := db.QueryRow(ctx, `SELECT COALESCE(admin_sparta_active_batch()::text,'')`).Scan(&initialBatch); err != nil {
		t.Fatal(err)
	}
	h := New(db, Config{PublicOrigin: "https://data.satusnsu.site", StorageDir: t.TempDir(), Authorize: func(http.ResponseWriter, *http.Request) (Actor, bool) { return actor, true }})
	h.cfg.AdmitHeavy = func(context.Context, int64) (func(), error) { return func() {}, nil }
	owner := newID()
	inspect := func(name, source string) string {
		t.Helper()
		response := uploadRequest(t, h, name, source)
		var uploaded struct{ Job Job }
		if response.Code != 202 || json.Unmarshal(response.Body.Bytes(), &uploaded) != nil || uploaded.Job.ID == "" {
			t.Fatalf("upload %s: %d %s", name, response.Code, response.Body.String())
		}
		id, key, err := h.claim(ctx, owner)
		if err != nil || id != uploaded.Job.ID {
			t.Fatalf("claim %s: %v", name, err)
		}
		h.inspectJob(ctx, id, key, owner)
		return id
	}
	v1, v2 := previewFixturePair(t)
	leftID, rightID := inspect("v1.sql", v1), inspect("v2.sql", v2)
	path := "/api/admin-data/imports/" + rightID + "/preview"
	request := map[string]string{"requestId": newID(), "v1UploadId": leftID}
	response := candidateRequest(t, h, path, request)
	var pending struct{ Candidate Candidate }
	if response.Code != 202 || json.Unmarshal(response.Body.Bytes(), &pending) != nil || pending.Candidate.Adapter != reconciliationVersion {
		t.Fatalf("queue preview: %d %s", response.Code, response.Body.String())
	}
	if reuse := candidateRequest(t, h, path, request); reuse.Code != 200 {
		t.Fatalf("request replay: %d", reuse.Code)
	}
	cid, err := h.claimCandidate(ctx, owner)
	if err != nil || cid != pending.Candidate.ID {
		t.Fatalf("claim preview: %v", err)
	}
	h.buildCandidate(ctx, cid, owner)
	candidate, err := h.readCandidate(ctx, cid)
	var comparison reconciliationComparison
	if err != nil || candidate.State != "READY" || json.Unmarshal(candidate.Comparison, &comparison) != nil {
		t.Fatalf("candidate state=%s err=%v", candidate.State, err)
	}
	summary := comparison.Summary
	if summary.CertificatePairs != 1 || summary.RegistrationDateDiffs != 1 || summary.Counts[matchV1Only] != 1 || summary.UnmappedV2Lab != 1 || summary.Pilot.Orders != 2 || summary.Pilot.CompleteReview != 1 || len(summary.Pilot.Stages) != 5 || summary.Pilot.Stages[2].Late != 1 {
		t.Fatalf("unexpected reconciliation summary: %+v", summary)
	}
	mux := http.NewServeMux()
	h.Register(mux)
	get := func(query string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest("GET", "/api/admin-data/candidates/"+cid+"/reconciliation?"+query, nil))
		return response
	}
	readItems := func(response *httptest.ResponseRecorder) []reconciliationRow {
		t.Helper()
		var result struct{ Items []reconciliationRow }
		if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &result) != nil {
			t.Fatalf("preview response: %d %s", response.Code, response.Body.String())
		}
		return result.Items
	}
	left := get("q=REG-OLD&kind=v1-only")
	items := readItems(left)
	if len(items) != 1 || items[0].V2 != nil || items[0].ApplicationID != canonical {
		t.Fatalf("retained V1 order: %d %s", left.Code, left.Body.String())
	}
	conflict := get("field=lab&kind=conflict")
	items = readItems(conflict)
	if len(items) != 1 {
		t.Fatalf("lab conflict: %d %s", conflict.Code, conflict.Body.String())
	}
	pair := items[0]
	if pair.V1 == nil || pair.V2 == nil || pair.V1.ResolvedLab == nil || pair.V2.ResolvedLab == nil || pair.V1.ResolvedLab.Slug != "lab-panjang" || pair.V2.ResolvedLab.Slug != "lab-massa" || !slices.Contains(pair.Changes, "lab") {
		t.Fatalf("lab scope comparison: %s", conflict.Body.String())
	}
	unmapped := get("kind=v2-lab-unmapped")
	items = readItems(unmapped)
	if len(items) != 1 || items[0].V2 == nil || items[0].V2.SourceID != "99" || items[0].V2.ResolvedLab != nil {
		t.Fatalf("unmapped lab filter: %d %s", unmapped.Code, unmapped.Body.String())
	}
	if items = readItems(get("field=order")); len(items) != 0 {
		t.Fatalf("order-number filter included a different field: %+v", items)
	}
	export := get("view=monitoring&format=csv")
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(export.Body.String(), "\ufeff"))).ReadAll()
	if export.Code != 200 || err != nil || len(rows) != 3 || rows[1][15] != "0" || rows[2][0] != previewWideKey || rows[2][15] != "" {
		t.Fatalf("pilot export: %d %v", export.Code, err)
	}
	publish := candidateRequest(t, h, "/api/admin-data/source/publish", map[string]any{"requestId": newID(), "candidateId": cid, "expectedRevision": candidate.BaselineRevision, "reason": "Validate preview-only adapter", "acknowledgeUnknownCutoff": true})
	if publish.Code != 409 || !strings.Contains(publish.Body.String(), "PREVIEW_NOT_READY") {
		t.Fatalf("publish gate: %d %s", publish.Code, publish.Body.String())
	}
	var activeBatch string
	if err := db.QueryRow(ctx, `SELECT COALESCE(admin_sparta_active_batch()::text,'')`).Scan(&activeBatch); err != nil || activeBatch != initialBatch {
		t.Fatalf("active publication changed: %v", err)
	}
}

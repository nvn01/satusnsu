package akip

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestAttachmentContentsAndWorkValidation(t *testing.T) {
	if typ, e := attachmentType("bukti.pdf", []byte("%PDF-1.7\nsource proof")); e != nil || typ != "application/pdf" {
		t.Fatal(typ, e)
	}
	for _, name := range []string{"proof.html", "proof.pdf.exe", "../proof.pdf", "proof\n.pdf"} {
		if _, e := attachmentType(name, []byte("%PDF-1.7")); e == nil {
			t.Fatal("unsafe attachment admitted", name)
		}
	}
	if _, e := attachmentType("proof.xlsx", []byte("not a workbook")); e == nil {
		t.Fatal("disguised workbook admitted")
	}
	if _, e := attachmentType("proof.pdf", append([]byte("%PDF-"), make([]byte, attachmentLimit)...)); e == nil {
		t.Fatal("oversize attachment admitted")
	}
	d := Data{Title: "Event", Work: map[string]string{"owner": "Source owner", "quarter1": "0"}}
	if e := d.validate("EVENT", false); e != nil {
		t.Fatal(e)
	}
	for key, value := range map[string]string{"bad-key": "x", "owner": strings.Repeat("x", 4001), "output": "bad\x00value"} {
		x := Data{Title: "Event", Work: map[string]string{key: value}}
		if e := x.validate("EVENT", false); e == nil {
			t.Fatal("invalid native field admitted", key)
		}
	}
	d.Evidence = []Evidence{{Label: "Proof", Reference: "report", AttachmentID: "../private"}}
	if e := d.validate("EVENT", false); e == nil {
		t.Fatal("invalid evidence identity admitted")
	}
}

func TestNewSourcePreservesNativeWorkAndProof(t *testing.T) {
	baseline := Data{Title: "Activity", Status: "planned", Fields: []Field{{Name: "PIC", Value: "original", Cell: "F2"}}}
	current := baseline
	current.Work = map[string]string{"owner": "Native update", "quarter1": "0"}
	current.Evidence = []Evidence{{Label: "Uploaded proof", Reference: "proof.pdf", AttachmentID: "10000000-0000-4000-8000-000000000001"}}
	after := baseline
	after.Status = "ongoing"
	row := compareCandidate(ImportRow{Kind: "EVENT", After: &after, Status: "NEW"}, Record{Data: current, SourceBaseline: &baseline})
	if row.Status != "CHANGED" || row.After.Work["owner"] != "Native update" || len(row.After.Evidence) != 1 || row.After.Fields[0].Value != "original" {
		t.Fatalf("native work or raw cells lost: %+v", row)
	}
	same := baseline
	if got := compareCandidate(ImportRow{Kind: "EVENT", After: &same, Status: "NEW"}, Record{Data: current, SourceBaseline: &baseline}); got.Status != "SAME" {
		t.Fatal("native additions misclassified as source changes", got.Status)
	}
}

func (f *fixture) attachmentUpload(scope, requestID, name string, content []byte) (int, map[string]any) {
	f.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, e := w.CreateFormFile("file", name)
	if e != nil {
		f.t.Fatal(e)
	}
	part.Write(content)
	for key, value := range map[string]string{"scope": scope, "year": "2026", "title": "Isolated proof", "requestId": requestID} {
		w.WriteField(key, value)
	}
	w.Close()
	status, raw := f.callRaw("operator", "POST", "/api/akip/attachments", body.Bytes(), w.FormDataContentType())
	var result map[string]any
	if e = json.Unmarshal(raw, &result); e != nil {
		f.t.Fatal(e)
	}
	return status, result
}

func TestIsolatedNativeFilesSubmissionAndExport(t *testing.T) {
	f := newFixture(t)
	content := []byte("%PDF-1.7\nIsolated native evidence " + f.uuid())
	requestID := f.uuid()
	status, uploaded := f.attachmentUpload("MRB", requestID, "bukti.pdf", content)
	requireStatus(t, status, 200, uploaded)
	fileID := uploaded["id"].(string)
	status, retried := f.attachmentUpload("MRB", requestID, "bukti.pdf", content)
	requireStatus(t, status, 200, retried)
	if retried["id"] != fileID || retried["replayed"] != true {
		t.Fatal("upload retry duplicated evidence", retried)
	}
	status, duplicate := f.attachmentUpload("MRB", f.uuid(), "renamed.pdf", content)
	requireStatus(t, status, 200, duplicate)
	if duplicate["id"] != fileID || duplicate["duplicate"] != true {
		t.Fatal("identical scoped content was duplicated", duplicate)
	}
	status, _ = f.attachmentUpload("MRB", requestID, "bukti.pdf", append(content, 'x'))
	requireStatus(t, status, 409, nil)
	status, raw := f.callRaw("operator", "GET", "/api/akip/attachments/"+fileID+"/file", nil, "")
	requireStatus(t, status, 200, nil)
	if !bytes.Equal(content, raw) {
		t.Fatal("download changed original bytes")
	}
	for _, actor := range []string{"mrb", "tk", "other"} {
		status, _ = f.callRaw(actor, "GET", "/api/akip/attachments/"+fileID+"/file", nil, "")
		requireStatus(t, status, 403, actor)
		status, _ = f.callRaw(actor, "GET", "/api/akip/attachments?year=2026", nil, "")
		requireStatus(t, status, 403, actor)
	}
	if _, e := f.db.Exec(context.Background(), `UPDATE akip_berkas SET judul='changed' WHERE id=$1::uuid`, fileID); e == nil {
		t.Fatal("immutable file metadata changed")
	}
	d := Data{Title: "Isolated daily activity " + f.uuid(), SourceReference: "Direct source entry", Planned: ptr(0), Work: map[string]string{"owner": "PRIVATE-OWNER-" + f.uuid(), "participants": "fixture"}, Evidence: []Evidence{{Label: "Proof", Reference: "bukti.pdf", AttachmentID: fileID}}}
	status, body := f.call("operator", "POST", "/api/akip/records", Input{RequestID: f.uuid(), Kind: "EVENT", Scope: "TK", Year: 2026, Data: d})
	requireStatus(t, status, 400, body)
	in := Input{RequestID: f.uuid(), Kind: "EVENT", Scope: "MRB", Year: 2026, Period: "2026-10", SourceKey: "native:" + f.uuid(), Data: d}
	status, created := f.call("operator", "POST", "/api/akip/records", in)
	requireStatus(t, status, 200, created)
	id, vid := created["id"].(string), created["versionId"].(string)
	status, body = f.call("operator", "POST", "/api/akip/versions/"+vid+"/submit", reviewInput{RequestID: f.uuid(), Revision: 1})
	requireStatus(t, status, 400, body)
	d.SourceCutoff = "2026-10-31"
	in.Data = d
	in.RequestID = f.uuid()
	in.Revision = 1
	status, updated := f.call("operator", "POST", "/api/akip/records/"+id+"/versions", in)
	requireStatus(t, status, 200, updated)
	status, body = f.call("operator", "POST", "/api/akip/versions/"+vid+"/submit", reviewInput{RequestID: f.uuid(), Revision: 1})
	requireStatus(t, status, 409, body)
	vid = updated["versionId"].(string)
	submit := reviewInput{RequestID: f.uuid(), Revision: 2, Note: "Ready for source review"}
	status, body = f.call("operator", "POST", "/api/akip/versions/"+vid+"/submit", submit)
	requireStatus(t, status, 200, body)
	status, body = f.call("operator", "POST", "/api/akip/versions/"+vid+"/submit", submit)
	requireStatus(t, status, 200, body)
	if body["replayed"] != true {
		t.Fatal("submission retry was not idempotent")
	}
	status, body = f.call("operator", "GET", "/api/akip/records/"+id, nil)
	requireStatus(t, status, 200, body)
	if body["record"].(map[string]any)["state"] != "PENDING" {
		t.Fatal("submitted version missing pending state", body)
	}
	status, body = f.call("operator", "GET", "/api/akip/workbench?year=2026&state=PENDING", nil)
	requireStatus(t, status, 200, body)
	if body["counts"].(map[string]any)["PENDING"].(float64) < 1 {
		t.Fatal("pending work not counted")
	}
	q := "year=2026&kind=EVENT&state=PENDING&q=" + d.Work["owner"]
	status, body = f.call("operator", "GET", "/api/akip/records?"+q, nil)
	requireStatus(t, status, 200, body)
	if body["total"] != float64(1) {
		t.Fatal("native field search/state filter lost record", body)
	}
	status, raw = f.callRaw("operator", "GET", "/api/akip/export?"+q, nil, "")
	requireStatus(t, status, 200, nil)
	xlsx, e := excelize.OpenReader(bytes.NewReader(raw))
	if e != nil {
		t.Fatal(e)
	}
	defer xlsx.Close()
	zero, e := xlsx.GetCellValue("AKIP", "U2")
	if e != nil || zero != "0" {
		t.Fatal("explicit zero lost from operational export", zero, e)
	}
	workRows, e := xlsx.GetRows("Isian pekerjaan")
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(strings.Join(workRows[1], "|"), d.Work["owner"]) {
		t.Fatal("native fields missing from export", workRows)
	}
	proofRows, e := xlsx.GetRows("Bukti")
	if e != nil || len(proofRows) != 2 || proofRows[1][4] != fileID {
		t.Fatal("file lineage missing from export", proofRows, e)
	}
	status, body = f.call("reviewer", "POST", "/api/akip/versions/"+vid+"/review", reviewInput{RequestID: f.uuid(), Revision: 2, Decision: "VERIFIED", Note: "Isolated source checked"})
	requireStatus(t, status, 200, body)
	status, body = f.call("reviewer", "POST", "/api/akip/versions/"+vid+"/publish", reviewInput{RequestID: f.uuid(), Revision: 2, Note: "Isolated publication"})
	requireStatus(t, status, 200, body)
	status, body = f.call("operator", "POST", "/api/akip/versions/"+vid+"/submit", reviewInput{RequestID: f.uuid(), Revision: 2})
	requireStatus(t, status, 409, body)
	status, body = f.call("mrb", "GET", "/api/akip/summary?year=2026", nil)
	requireStatus(t, status, 200, body)
	encoded, _ := json.Marshal(body)
	if bytes.Contains(encoded, []byte(d.Work["owner"])) || bytes.Contains(encoded, []byte(fileID)) {
		t.Fatal("operational work or evidence leaked into executive summary")
	}
}

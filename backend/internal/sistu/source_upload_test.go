package sistu

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sourceUploadTestFile struct {
	name string
	data []byte
}

func sourceUploadTestRequest(t *testing.T, fields [][2]string, files ...sourceUploadTestFile) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, field := range fields {
		if err := writer.WriteField(field[0], field[1]); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range files {
		part, err := writer.CreateFormFile("file", file.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write(file.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPost, "/api/sistu/document-sources/source/upload", &body)
	r.Pattern = "POST /api/sistu/document-sources/{source}/upload"
	r.Header.Set("Content-Type", writer.FormDataContentType())
	r.Header.Set("Origin", "https://portal.example")
	r.Header.Set("X-SatuSNSU-Request", "sistu")
	return r
}

func TestSourceMultipartBoundaryAndSize(t *testing.T) {
	fields := [][2]string{{"laboratoryId", "owned-lab"}, {"requestId", "request"}, {"revision", "7"}, {"archiveMode", "ORIGINAL"}, {"fileName", "drive-id/large.pdf"}}
	data := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte(" "), 15*1024*1024)...)
	r := sourceUploadTestRequest(t, fields, sourceUploadTestFile{"large.pdf", data})
	var v sourceUploadInput
	if err := decodeSourceUpload(httptest.NewRecorder(), r, &v); err != nil || v.LaboratoryID != "owned-lab" || v.Revision != 7 || v.FileName != "drive-id/large.pdf" || v.ArchiveMode != "ORIGINAL" || !bytes.Equal(v.Content, data) {
		t.Fatalf("multipart source payload changed: lab=%q revision=%d file=%q bytes=%d err=%v", v.LaboratoryID, v.Revision, v.FileName, len(v.Content), err)
	}
	if media, err := sourceFileType("large.pdf", v.Content); err != nil || media != "application/pdf" {
		t.Fatalf("15MiB source PDF rejected: %q %v", media, err)
	}
	if _, err := fileType("large.pdf", v.Content); err == nil {
		t.Fatal("ordinary evidence limit was widened by source uploads")
	}
	tooLarge := sourceUploadTestRequest(t, fields, sourceUploadTestFile{"large.pdf", bytes.Repeat([]byte("x"), sourceFileLimit+1)})
	if err := decodeSourceUpload(httptest.NewRecorder(), tooLarge, &v); err == nil {
		t.Fatal("source file over16MiB accepted")
	}
	legacy, _ := json.Marshal(sourceUploadInput{FileName: "large.pdf", Content: bytes.Repeat([]byte("x"), 8*1024*1024+1)})
	legacyRequest := httptest.NewRequest(http.MethodPost, "/api/sistu/document-sources/source/upload", bytes.NewReader(legacy))
	legacyRequest.Header.Set("Content-Type", "application/json")
	if err := decodeSourceUpload(httptest.NewRecorder(), legacyRequest, &v); err == nil {
		t.Fatal("legacy base64 JSON limit was widened")
	}
}

func TestSourceMultipartKeepsMutationAuthorizationScoped(t *testing.T) {
	fields := [][2]string{{"laboratoryId", "owned-lab"}, {"requestId", "request"}, {"revision", "1"}}
	r := sourceUploadTestRequest(t, fields, sourceUploadTestFile{"file.pdf", []byte("%PDF-1.4\n")})
	a := access{origin: "https://portal.example", labs: []Lab{{ID: "owned-lab", CanEdit: true}}}
	if err := a.writing(r, "owned-lab"); err != nil {
		t.Fatal("authorized multipart source upload rejected", err)
	}
	r.Pattern = "POST /api/sistu/document-ingestion/preview"
	if err := a.writing(r, "owned-lab"); err == nil {
		t.Fatal("multipart admitted on another mutation")
	}
	r.Pattern = "POST /api/sistu/document-sources/{source}/upload"
	r.Header.Set("Origin", "https://other.example")
	if err := a.writing(r, "owned-lab"); err == nil {
		t.Fatal("cross-origin multipart mutation accepted")
	}
	r.Header.Set("Origin", "https://portal.example")
	r.Header.Del("X-SatuSNSU-Request")
	if err := a.writing(r, "owned-lab"); err == nil {
		t.Fatal("multipart accepted without the application header")
	}
}

func TestSourceMultipartRejectsAmbiguousFieldsAndFiles(t *testing.T) {
	fields := [][2]string{{"laboratoryId", "owned-lab"}, {"requestId", "request"}, {"revision", "1"}}
	file := sourceUploadTestFile{"file.pdf", []byte("%PDF-1.4\n")}
	for _, r := range []*http.Request{
		sourceUploadTestRequest(t, append(fields, [2]string{"revision", "2"}), file),
		sourceUploadTestRequest(t, append(fields, [2]string{"unknown", "value"}), file),
		sourceUploadTestRequest(t, fields, file, file),
		sourceUploadTestRequest(t, fields),
	} {
		var v sourceUploadInput
		if err := decodeSourceUpload(httptest.NewRecorder(), r, &v); err == nil {
			t.Fatal("ambiguous multipart upload accepted")
		}
	}
}

func TestSourceOriginalEvidenceFormatsAreNotExecutedOrExpanded(t *testing.T) {
	var workbook bytes.Buffer
	z := zip.NewWriter(&workbook)
	for _, name := range []string{"[Content_Types].xml", "xl/workbook.xml", "xl/vbaProject.bin"} {
		part, _ := z.Create(name)
		_, _ = part.Write([]byte("not executed"))
	}
	_ = z.Close()
	if media, err := sourceFileType("original.xlsm", workbook.Bytes()); err != nil || media != "application/vnd.ms-excel.sheet.macroEnabled.12" {
		t.Fatalf("original XLSM evidence rejected: %q %v", media, err)
	}
	if _, err := fileType("original.xlsm", workbook.Bytes()); err == nil {
		t.Fatal("ordinary attachments admitted a new active format")
	}
	if media, err := sourceFileType("slides.ppt", []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}); err != nil || media != "application/vnd.ms-powerpoint" {
		t.Fatalf("original PPT evidence rejected: %q %v", media, err)
	}
	var archive bytes.Buffer
	z = zip.NewWriter(&archive)
	part, _ := z.Create("instrument/base.ini")
	_, _ = part.Write([]byte("instrument setting"))
	_ = z.Close()
	files, err := manualSourceFilesMode("archive.zip", archive.Bytes(), "ORIGINAL")
	if err != nil || len(files) != 1 || files[0].Name != "archive.zip" || !bytes.Equal(files[0].Content, archive.Bytes()) {
		t.Fatalf("original ZIP was expanded/changed: %#v %v", files, err)
	}
	if _, err := manualSourceFiles("archive.zip", archive.Bytes()); err == nil {
		t.Fatal("unsupported technical archive member entered the document catalogue")
	}
	for _, name := range []string{"base.ini", "program.exe", "page.html"} {
		if _, err := sourceFileType(name, []byte("not executed")); err == nil {
			t.Fatalf("unsupported source format admitted: %s", name)
		}
	}
	if _, err := sourceFileType("fake.xlsm", []byte("not a workbook")); err == nil {
		t.Fatal("fake Office evidence accepted")
	}
	if _, err := manualSourceFilesMode("archive.zip", archive.Bytes(), "UNKNOWN"); err == nil {
		t.Fatal("invalid archive mode accepted")
	}
	if strings.HasPrefix(files[0].ID, "manual:") == false {
		t.Fatal("original archive lost manual source identity")
	}
}

func TestEncryptedOfficeSourceStaysDownloadOnly(t *testing.T) {
	// An encrypted OOXML source uses an OLE container despite its .xlsx name.
	// Preserve its literal bytes without treating it as a readable workbook.
	data := make([]byte, 512)
	copy(data, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1})
	for _, marker := range []string{"EncryptionInfo", "EncryptedPackage"} {
		for _, c := range marker {
			data = append(data, byte(c), 0)
		}
		data = append(data, 0, 0)
	}
	files, err := manualSourceFilesMode("archive/protected.xlsx", data, "ORIGINAL")
	if err != nil || len(files) != 1 || files[0].MimeType != "application/octet-stream" || !bytes.Equal(files[0].Content, data) {
		t.Fatalf("encrypted original was rejected or changed: %#v %v", files, err)
	}
	if _, err := fileType("protected.xlsx", data); err == nil {
		t.Fatal("ordinary attachment validation accepted encrypted workbook")
	}
	if _, err := sourceFileType("fake.xlsx", data[:512]); err == nil {
		t.Fatal("arbitrary OLE content accepted as encrypted OOXML")
	}
	text, warnings, err := extractSourceText(context.Background(), "protected.xlsx", data)
	if err != nil || text != "" || len(warnings) != 1 || !strings.Contains(warnings[0], "terenkripsi") {
		t.Fatalf("encrypted source did not explain its extraction limit: %q %#v %v", text, warnings, err)
	}
	if _, _, err := workbookRows(data, ""); err == nil {
		t.Fatal("encrypted source entered structured import")
	}
}

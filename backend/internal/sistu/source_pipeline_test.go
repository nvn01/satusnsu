package sistu

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

func TestDocumentSourceIDsAndArchives(t *testing.T) {
	for _, value := range []string{"https://evil.example/a", "../secret", "file?alt=media", "", "a/b"} {
		if driveIDValid(value) {
			t.Errorf("accepted unsafe Drive ID %q", value)
		}
	}
	if !driveIDValid("1uBHv4iwKjX8BRJHymsk1Ojmh1pTzZ5nT") {
		t.Fatal("normal ID rejected")
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, _ := z.Create("../../leak.pdf")
	_, _ = f.Write([]byte("%PDF-1.7\n"))
	_ = z.Close()
	if _, err := manualSourceFiles("bundle.zip", b.Bytes()); err == nil {
		t.Fatal("zip traversal accepted")
	}
}

func TestDriveSourceAllowlistAndStableIDs(t *testing.T) {
	root := "1uBHv4iwKjX8BRJHymsk1Ojmh1pTzZ5nT"
	t.Setenv("SISTU_DRIVE_ALLOWED_ROOTS", `{"lab-a":["`+root+`"]}`)
	if !driveRootAllowed("lab-a", root) || driveRootAllowed("lab-b", root) || driveRootAllowed("lab-a", "1some_other_unauthorized_root") {
		t.Fatal("server lab/root boundary failed")
	}
	if driveURLID("https://drive.google.com/file/d/"+root+"/view") != root {
		t.Fatal("Drive file ID not recovered")
	}
	for _, url := range []string{"http://drive.google.com/file/d/" + root + "/view", "https://drive.google.com.evil.example/file/d/" + root + "/view", "https://user@drive.google.com/file/d/" + root + "/view"} {
		if driveURLID(url) != "" {
			t.Fatalf("unsafe source URL accepted: %s", url)
		}
	}
}

func TestEnvironmentPreviewKeepsBlankAndZeroDistinct(t *testing.T) {
	rows := [][]string{{"Label", "Nilai"}, {"pagi", "0"}, {"siang", ""}, {"", ""}, {"sore", "1,25"}}
	got, err := environmentCandidate(IngestionConfig{HeaderRow: 1, Room: "R.051", Parameter: "TEMPERATURE", Unit: "°C", Year: 2026, Month: 1, ValueColumn: "B"}, "Januari", rows, "00000000-0000-0000-0000-000000000001", "00000000-0000-0000-0000-000000000002", "source")
	if err != nil || len(got.Points) != 3 {
		t.Fatalf("environment preview: %#v %v", got, err)
	}
	if got.Points[0].Value == nil || *got.Points[0].Value != 0 || got.Points[1].Value != nil || got.Points[2].Value == nil || *got.Points[2].Value != 1.25 {
		t.Fatal("blank, zero or decimal semantics changed")
	}
	if got.TimePrecision != "ORDER" || got.Points[0].At != "" {
		t.Fatal("timestamp was invented")
	}
}

func TestInventoryPreviewPreservesMissingDates(t *testing.T) {
	rows := [][]string{{"Nama Alat", "Nomor Seri", "Merek", "Jadwal Rekalibrasi"}, {"Load cell", "S-1", "GTM", "2027"}, {"Comparator", "S-2", "", "-"}}
	got, err := inventoryCandidates("Data", rows, 1)
	if err != nil || len(got) != 2 {
		t.Fatalf("preview: %v %#v", err, got)
	}
	if got[0].DueYear != 2027 || got[0].DueAt != "" {
		t.Fatal("year-only due date gained false precision")
	}
	if got[1].DueYear != 0 || got[1].DueAt != "" || got[1].DueText != "-" {
		t.Fatal("missing due date changed")
	}
	if got[0].Cell != "Data!A2" {
		t.Fatal("source cell missing")
	}
}

func TestDOCXExtraction(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, _ := z.Create("word/document.xml")
	_, _ = f.Write([]byte(`<w:document xmlns:w="urn:test"><w:body><w:p><w:r><w:t>PR01/6.4</w:t></w:r></w:p><w:p><w:r><w:t>Jadwal kalibrasi</w:t></w:r></w:p></w:body></w:document>`))
	_ = z.Close()
	text, err := extractDOCXText(b.Bytes())
	if err != nil || !strings.Contains(text, "Jadwal kalibrasi") {
		t.Fatalf("extract: %q %v", text, err)
	}
}

func TestPDFWithoutExtractorRemainsEvidenceOnly(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	text, warnings, err := extractSourceText(context.Background(), "scan.pdf", []byte("%PDF-1.7\n"))
	if err != nil || text != "" || len(warnings) == 0 || !strings.Contains(warnings[0], "belum tersedia") {
		t.Fatalf("unsupported PDF claimed as parsed: %q %#v %v", text, warnings, err)
	}
}

func sourceTestPDF(content string) []byte {
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content),
	}
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	offsets := []int{0}
	for i, object := range objects {
		offsets = append(offsets, pdf.Len())
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, offset := range offsets[1:] {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return pdf.Bytes()
}

func TestPDFTextExtractionWithRuntimeTool(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("runtime PDF extraction requires poppler-utils")
	}
	text, warnings, err := extractSourceText(context.Background(), "rekalibrasi.pdf", sourceTestPDF("BT /F1 12 Tf 50 750 Td (Jadwal rekalibrasi 2026) Tj ET\n"))
	if err != nil || !strings.Contains(text, "Jadwal rekalibrasi 2026") || len(warnings) == 0 {
		t.Fatalf("valid PDF text was not extracted: text=%q warnings=%#v err=%v", text, warnings, err)
	}
	text, warnings, err = extractSourceText(context.Background(), "blank.pdf", sourceTestPDF(""))
	if err != nil || text != "" || len(warnings) == 0 || !strings.Contains(warnings[0], "tidak memiliki teks") {
		t.Fatalf("blank PDF was not distinguished: text=%q warnings=%#v err=%v", text, warnings, err)
	}
}

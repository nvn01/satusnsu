package subscope

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestWorkbookPresentationSeparatesManagementAndServicesWithoutChangingDefault(t *testing.T) {
	s := Empty()
	s.Rows = []Row{{LaboratoryID: "lab-a", LaboratoryName: "Massa", Code: "gaya-torsi", Name: "Gaya dan Torsi", Support: Support{Documents: 7}, Services: Services{Requests: 19, Certificates: 11}}}
	s.Coverage = []Coverage{{Kind: "DOCUMENT", Total: 7}, {Kind: "REQUEST", Total: 19}}
	for _, mode := range []string{"combined", "management", "services"} {
		data, err := WorkbookPresentation(s, mode)
		if err != nil {
			t.Fatal(err)
		}
		w, err := excelize.OpenReader(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		rows, err := w.GetRows("Ringkasan Sublingkup")
		if err != nil {
			t.Fatal(err)
		}
		headers := strings.Join(rows[2], "|")
		if strings.Contains(headers, "Permohonan masuk") != (mode != "management") || strings.Contains(headers, "Dokumen terpetakan") != (mode != "services") {
			t.Fatalf("%s contains wrong columns: %s", mode, headers)
		}
		coverage, _ := w.GetRows("Cakupan Data")
		all := ""
		for _, row := range coverage[3:] {
			all += strings.Join(row, "|") + "\n"
		}
		if strings.Contains(all, "REQUEST") != (mode != "management") || strings.Contains(all, "DOCUMENT") != (mode != "services") {
			t.Fatalf("%s contains wrong coverage: %s", mode, all)
		}
		if mode == "services" && (rows[3][3] != "19" || rows[3][4] != "11") {
			t.Fatal("services values shifted during projection")
		}
		w.Close()
	}
	if _, err := WorkbookPresentation(s, "unrecognized"); err == nil {
		t.Fatal("unrecognized presentation was accepted")
	}
}

package portal

import (
	"encoding/json"
	"net/url"
	"testing"
)

const outputRawFixture = `{"Rincian Output":"RO 3 – Prasarana Penunjang Lab SNSU (genset dan UPS)","Pagu (Rp)":"4.700.000.000","Blokir (Rp)":"–","Target Output":"1 set","Serapan":"0%","Realisasi Output":"0%"}`
const outputNormalizedFixture = `{"schemaVersion":1,"kind":"budget-output","directorate":"SNSU_MRB","year":2026,"officialCode":null,"roNumber":3,"label":"Prasarana Penunjang Lab SNSU (genset dan UPS)","pagu":4700000000,"blocked":null,"targetCount":1,"outputUnit":"set","absorptionPercent":0,"actualCount":null,"outputPercent":0,"cutoff":null,"absorptionDenominator":null,"yearBasis":"Tahun 2026 dikonfirmasi langsung oleh pengguna; tidak tercetak pada gambar.","sourceKind":"user-supplied-image","sourceLabel":"Tabel dari Bu Dyah melalui Pak Ian, pesan 15 Oktober 2026","forwardedMessageDate":"2026-10-15","imageSha256":"2adec5e929e8452b1a6b67280f9a407aa2400445d437b3e94f6dae8236921a4a"}`

func TestBudgetOutputPreservesUnknownCountsAndReportedRoundedRates(t *testing.T) {
	row, err := parseBudgetOutput([]byte(outputRawFixture), []byte(outputNormalizedFixture))
	if err != nil {
		t.Fatal(err)
	}
	if row.Blocked != nil || row.ActualCount != nil || row.Cutoff != nil || row.OfficialCode != nil || row.AbsorptionBase != nil {
		t.Fatal("unknown observations were filled")
	}
	if *row.AbsorptionPercent != 0 || *row.OutputPercent != 0 || *row.TargetCount != 1 || row.Raw["Blokir (Rp)"] != "–" || row.Raw["Realisasi Output"] != "0%" {
		t.Fatalf("source observations lost: %+v", row)
	}
	raw := []byte(`{"Rincian Output":"RO 2 – Penyidikan dan Pengujian SNSU MRB","Pagu (Rp)":"1.377.689.000","Blokir (Rp)":"125.895.000","Target Output":"1.090 sertifikat","Serapan":"72,65%","Realisasi Output":"1.042 sertifikat (96%)"}`)
	normalized := []byte(`{"schemaVersion":1,"kind":"budget-output","directorate":"SNSU_MRB","year":2026,"officialCode":null,"roNumber":2,"label":"Penyidikan dan Pengujian SNSU MRB","pagu":1377689000,"blocked":125895000,"targetCount":1090,"outputUnit":"sertifikat","absorptionPercent":72.65,"actualCount":1042,"outputPercent":96,"cutoff":null,"absorptionDenominator":null,"yearBasis":"Tahun 2026 dikonfirmasi langsung oleh pengguna; tidak tercetak pada gambar.","sourceKind":"user-supplied-image","sourceLabel":"Tabel dari Bu Dyah melalui Pak Ian, pesan 15 Oktober 2026","forwardedMessageDate":"2026-10-15","imageSha256":"2adec5e929e8452b1a6b67280f9a407aa2400445d437b3e94f6dae8236921a4a"}`)
	row, err = parseBudgetOutput(raw, normalized)
	if err != nil {
		t.Fatal(err)
	}
	if row.Label != "Penyidikan dan Pengujian SNSU MRB" || *row.TargetCount != 1090 || *row.ActualCount != 1042 || *row.OutputPercent != 96 || *row.AbsorptionPercent != 72.65 {
		t.Fatal("source wording or rounded percentages were changed")
	}
}

func TestBudgetOutputRejectsForeignIncompleteAndUnknownSource(t *testing.T) {
	for _, update := range []map[string]any{{"schemaVersion": 2}, {"directorate": "SNSU_TK"}, {"imageSha256": "other"}, {"targetCount": nil}, {"absorptionPercent": nil}, {"sourceKind": "derived"}} {
		var normalized map[string]any
		if err := json.Unmarshal([]byte(outputNormalizedFixture), &normalized); err != nil {
			t.Fatal(err)
		}
		for key, value := range update {
			normalized[key] = value
		}
		body, err := json.Marshal(normalized)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parseBudgetOutput([]byte(outputRawFixture), body); err == nil {
			t.Fatalf("accepted %v", update)
		}
	}
	if _, err := parseBudgetOutput([]byte("{}"), []byte(outputNormalizedFixture)); err == nil {
		t.Fatal("accepted missing source literals")
	}
	for _, path := range []string{"/api/analytics/budget-outputs", "/api/analytics/budget-outputs/export"} {
		if !restrictedMRBSource(path, url.Values{}) {
			t.Fatalf("TK restriction missing: %s", path)
		}
	}
}

func TestBudgetOutputWorkbookSeparatesUnknownNumbersFromLiteralZero(t *testing.T) {
	row, err := parseBudgetOutput([]byte(outputRawFixture), []byte(outputNormalizedFixture))
	if err != nil {
		t.Fatal(err)
	}
	row.ID, row.BatchID, row.Row = "source-3", "batch-1", 3
	book, err := budgetOutputWorkbook(budgetOutputs{Rows: []budgetOutputRow{row}})
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	for cell, expected := range map[string]string{"A2": "2026", "D2": "4700000000", "E2": "", "F2": "1", "H2": "0", "I2": "", "J2": "0", "L2": "0%", "M2": "–", "O2": "source-3", "R2": "3", "S2": budgetOutputChecksum, "V2": "", "W2": "", "X2": ""} {
		got, err := book.GetCellValue("Serapan dan Output RO", cell)
		if err != nil || got != expected {
			t.Fatalf("%s = %q, want %q (%v)", cell, got, expected, err)
		}
	}
	if got, _ := book.GetCellValue("Keterangan", "B2"); got == "" {
		t.Fatal("missing year provenance")
	}
}

package portal

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nvn01/satusnsu/backend/internal/cmc"
)

func directorPtr[T any](value T) *T { return &value }

func TestCmcTableKeepsFullVersionIdentityAndEveryEvidenceEvent(t *testing.T) {
	record := cmc.Record{ID: "submission", LaboratoryID: "mass", Title: "Force", Identifier: directorPtr("APMP-M-ID-00000LU4-2"), SubmissionYear: directorPtr(2025), SubmissionDateText: directorPtr("2025"), SubmissionKind: "REVISION", Events: []cmc.Event{{ID: "observation", Status: "UNDER_REVIEW", SetsCurrent: false, RecordedAt: "2026-01-01", SourceChecksum: directorPtr("sha")}, {ID: "publication", Status: "PUBLISHED", SetsCurrent: true, OccurredAt: directorPtr("2025-07-29"), Actor: directorPtr("Source validator"), Verification: directorPtr("KCDB")}}}
	projection := cmc.Projection{Laboratories: []cmc.Lab{{ID: "mass", Name: "Laboratorium SNSU Massa"}}, Records: []cmc.Record{record}, Inventory: []cmc.PublishedCMC{{Identifier: "APMP-M-ID-00000LU4-1", LaboratoryID: "mass"}, {Identifier: "APMP-M-ID-00000LU4-2", LaboratoryID: "other"}, {Identifier: "APMP-M-ID-00000LU4-2", LaboratoryID: "mass", PublishedOn: directorPtr("2025-07-29")}}}
	published := cmcSourceTable(projection, "inventory")
	for _, row := range published.Records[:2] {
		if row.Groups["ID pengajuan terkait"] != "" {
			t.Fatal("cross-version/lab history linked")
		}
	}
	linked := published.Records[2]
	if linked.ID != *record.Identifier || linked.Groups["ID pengajuan terkait"] != record.ID {
		t.Fatal(linked)
	}
	var events []cmc.Event
	if err := json.Unmarshal([]byte(linked.Groups["Riwayat lengkap (JSON)"]), &events); err != nil || len(events) != 2 || *events[0].SourceChecksum != "sha" {
		t.Fatal("history evidence lost", err)
	}
	submissions := cmcSourceTable(projection, "submissions")
	if len(submissions.Records) != 1 || submissions.Records[0].Date != "" || submissions.Records[0].Groups["Status"] != "Published" || submissions.Records[0].Groups["Jenis pengajuan"] != "REVISION" {
		t.Fatal("publication date or revision kind became a submission", submissions.Records)
	}
	r := httptest.NewRequest("GET", "/api/table-view?view=cmc&metric=submissions&group=Status&q=submission", nil)
	result, status, err := finishDirectorSourceTable(submissions, r)
	if err != nil || status != 200 || len(result.Records) != 1 || !strings.Contains(strings.Join(result.Period.Years, ","), "2025") {
		t.Fatal(result, status, err)
	}
}

func TestBudgetTableKeepsUnknownBlockAndActualCountSeparateFromReportedZero(t *testing.T) {
	source := budgetOutputRow{budgetOutputValues: budgetOutputValues{Year: 2026, RONumber: 3, Label: "Genset dan UPS", Pagu: directorPtr(int64(4700000000)), Blocked: nil, AbsorptionPercent: directorPtr(0.0), OutputPercent: directorPtr(0.0), ActualCount: nil}, ID: "ro3", Raw: map[string]string{"Blokir (Rp)": "–", "Realisasi Output": "0%"}}
	data := budgetSourceTable(budgetOutputs{Rows: []budgetOutputRow{source}})
	row := data.Records[0]
	if row.Cells[3] != nil || row.Cells[5] != 0.0 || row.Cells[6] != "0%" || row.Groups["Blokir literal sumber"] != "–" {
		t.Fatal(row)
	}
	var recovered budgetOutputRow
	if err := json.Unmarshal([]byte(row.Groups["Data sumber lengkap (JSON)"]), &recovered); err != nil || recovered.ActualCount != nil || recovered.OutputPercent == nil || *recovered.OutputPercent != 0 {
		t.Fatal("source null/zero lost", err)
	}
	result, status, err := finishDirectorSourceTable(data, httptest.NewRequest("GET", "/api/table-view?view=budget-outputs&year=2026&group=Rincian+Output", nil))
	if err != nil || status != 200 || result.Chart.ValueLabel != "Pagu (Rp)" || result.Metrics[0].Label != "Rincian Output" {
		t.Fatal("RO budget mislabeled as billed revenue", err)
	}
}

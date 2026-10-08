package portal

import (
	"net/url"
	"slices"
	"testing"
)

func TestHistoryExecutiveGroupsRetainSourceRows(t *testing.T) {
	source := tableSourceResponse{Total: 4, Records: []map[string]any{
		{"certificate": "S-25-M", "directorate": "SNSU_MRB", "authorized": "2025-07-01"},
		{"certificate": "S-26-M", "directorate": "SNSU_MRB", "authorized": "2026-07-01"},
		{"certificate": "S-26-T", "directorate": "SNSU_TK", "authorized": "2026-07-02"},
		{"certificate": "S-UNKNOWN", "directorate": nil, "authorized": nil},
	}}
	data := normalizeTable("history", url.Values{"year": {"0"}}, source)
	if !slices.Contains(data.Groups, "Tahun") || !slices.Contains(data.Groups, "Direktorat") {
		t.Fatalf("executive history groups are unavailable: %v", data.Groups)
	}
	for group, expected := range map[string]map[string]float64{
		"Tahun":      {"2025": 1, "2026": 2, "Tanpa tanggal": 1},
		"Direktorat": {"SNSU_MRB": 2, "SNSU_TK": 1, "Tidak tercatat": 1},
	} {
		chart := buildTableChart(data, group)
		if len(chart.Points) != len(expected) {
			t.Fatalf("%s chart lost categories: %v", group, chart.Points)
		}
		for _, point := range chart.Points {
			if point.Value != expected[point.Label] {
				t.Fatalf("%s category %q: got %v, want %v", group, point.Label, point.Value, expected[point.Label])
			}
		}
	}
	if data.Records[2].Cells[3] != "SNSU_TK" || data.Records[3].Cells[3] != nil {
		t.Fatal("grouping must preserve the raw directorate cells for source exports")
	}
	before := data.Records[1].ID
	filterTable(data, "", "2026-01-01", "2026-12-31")
	if data.Total != 2 || data.Records[0].ID != before {
		t.Fatal("year filtering must retain exactly the dated forming rows and their IDs")
	}
	other := normalizeTable("sparta", url.Values{}, tableSourceResponse{})
	if slices.Contains(other.Groups, "Tahun") || slices.Contains(other.Groups, "Direktorat") {
		t.Fatal("history-specific groups must not appear on unrelated source views")
	}
}

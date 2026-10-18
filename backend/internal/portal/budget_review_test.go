package portal

import (
	"encoding/json"
	"math"
	"net/url"
	"strconv"
	"testing"
)

func budgetFixture() *tableData {
	data := newExplorationTable("Budget", "Tahun", []tableColumn{{"Kategori", "text"}, {"Seri", "text"}, {"Tahun Sumber", "text"}, {"Laboratorium", "text"}, {"Nilai", "currency"}, {"Satuan", "text"}, {"Status / Keterangan", "text"}, {"Judul / Subjek", "text"}}, []string{"Kategori"})
	for i, values := range [][2]any{{1771121856.0, nil}, {nil, nil}, {1695526915.2640002, nil}, {1879209000.0, 1851379475.0}, {1968127000.0, nil}} {
		year, row, sourceID := strconv.Itoa(2022+i), strconv.Itoa(7+i), strconv.Itoa(21587+i)
		for j, series := range []string{"Pagu", "Penggunaan"} {
			cell := []string{"E", "F"}[j] + row
			addExplorationRow(data, sourceID+":"+cell, "baris_impor · Rekap PNBP", sourceID, "", []any{year, series, year, "MRB", values[j], "IDR", "", "Anggaran bersumber PNBP"}, map[string]string{"Lembar sumber": "Rekap PNBP", "Baris sumber": row, "Sel sumber": cell})
		}
	}
	return data
}

func TestBudgetReviewAnnualCellsPairingPrecisionAndChanges(t *testing.T) {
	r := summarizeBudget(budgetFixture())
	if r.Observations != 10 || len(r.Years) != 5 || r.KnownPagu != 4 || r.KnownUsage != 1 || r.CompletePairs != 1 {
		t.Fatal("annual cell coverage changed", r)
	}
	y := r.Years[3]
	if y.Year != "2025" || y.PairState != "complete" || *y.Remainder != 27829525 || math.Abs(*y.UsagePercent-98.51908302908) > 1e-9 {
		t.Fatal("2025 same-row pair miscalculated", y)
	}
	if y.PaguSources[0].SourceID != y.UsageSources[0].SourceID || y.PaguSources[0].Cell != "E10" || y.UsageSources[0].Cell != "F10" || y.PaguSources[0].ID == y.UsageSources[0].ID {
		t.Fatal("two cells in one row were deduplicated", y)
	}
	if *r.Years[2].Pagu != 1695526915.2640002 || r.Years[2].PaguChange != nil || r.Years[1].Pagu != nil || r.Years[1].Usage != nil {
		t.Fatal("precision, nulls or missing previous calendar year lost", r)
	}
	if *r.Years[4].PaguChange != 88918000 || math.Abs(*r.Years[4].PaguChangePercent-4.731671676753) > 1e-9 || r.Years[4].UsagePercent != nil || r.Years[4].Remainder != nil {
		t.Fatal("2026 pagu change or missing usage changed", r.Years[4])
	}
	encoded, err := json.Marshal(r)
	if err != nil || !json.Valid(encoded) {
		t.Fatal("review cannot be delivered", err)
	}
}

func TestBudgetReviewZeroOverPaguAndIncompatiblePairs(t *testing.T) {
	for _, spec := range []struct {
		name, state string
		pagu, usage any
		mutate      func(*tableData)
		percent     *float64
	}{
		{name: "zero usage is observed", state: "complete", pagu: 100.0, usage: 0.0, percent: budgetTestPointer(0)},
		{name: "zero denominator", state: "invalid-pagu", pagu: 0.0, usage: 0.0},
		{name: "negative denominator", state: "invalid-pagu", pagu: -1.0, usage: 1.0},
		{name: "usage exceeds pagu", state: "complete", pagu: 100.0, usage: 110.0, percent: budgetTestPointer(110)},
		{name: "missing usage", state: "missing", pagu: 100.0},
		{name: "different source row", state: "ambiguous", pagu: 100.0, usage: 90.0, mutate: func(d *tableData) { d.Records[1].SourceID = "other" }},
		{name: "same id different sheet", state: "ambiguous", pagu: 100.0, usage: 90.0, mutate: func(d *tableData) { d.Records[1].Groups["Lembar sumber"] = "Other" }},
		{name: "same cell is not two measures", state: "ambiguous", pagu: 100.0, usage: 90.0, mutate: func(d *tableData) { d.Records[1].Groups["Sel sumber"] = "E10" }},
		{name: "multiple annual snapshots", state: "ambiguous", pagu: 100.0, usage: 90.0, mutate: func(d *tableData) { d.Records = append(d.Records, d.Records[0]) }},
	} {
		t.Run(spec.name, func(t *testing.T) {
			data := budgetFixture()
			data.Records = data.Records[6:8]
			data.Records[0].Cells[4], data.Records[1].Cells[4] = spec.pagu, spec.usage
			if spec.mutate != nil {
				spec.mutate(data)
			}
			y := summarizeBudget(data).Years[0]
			if y.PairState != spec.state {
				t.Fatal("unexpected pairing state", y)
			}
			if spec.percent == nil {
				if y.Remainder != nil || y.UsagePercent != nil {
					t.Fatal("unsupported pair produced a derived amount", y)
				}
			} else if y.UsagePercent == nil || math.Abs(*y.UsagePercent-*spec.percent) > 1e-9 || *y.Remainder != spec.pagu.(float64)-spec.usage.(float64) {
				t.Fatal("observed zero or over-pagu was clamped", y)
			}
		})
	}
}

func budgetTestPointer(value float64) *float64 { return &value }

func TestBudgetReviewFilteredCohortBeforePagination(t *testing.T) {
	data := budgetFixture()
	r := summarizeBudget(data)
	data.Records = data.Records[:5]
	if r.Observations != 10 || r.CompletePairs != 1 || r.Years[4].UsageSources[0].Cell != "F11" {
		t.Fatal("summary depended on first page", r)
	}
	data = budgetFixture()
	q := url.Values{"view": {"mrb"}, "metric": {"budget"}, "group": {"Kategori"}, "filters": {`{"Seri":["Pagu"]}`}}
	configureTableFilters(data, q)
	buildTableFilterOptions(data)
	if err := filterTableFacets(data, q); err != nil {
		t.Fatal(err)
	}
	r = summarizeBudget(data)
	if r.Observations != 5 || r.KnownUsage != 0 || r.CompletePairs != 0 || r.Years[3].Remainder != nil {
		t.Fatal("hidden usage leaked through a source filter", r)
	}
	filterTable(data, "no matching source", "", "")
	r = summarizeBudget(data)
	if r.Observations != 0 || len(r.Years) != 0 || r.CompletePairs != 0 {
		t.Fatal("empty filter retained stale values", r)
	}
}

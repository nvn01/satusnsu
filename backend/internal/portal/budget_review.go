package portal

import (
	"sort"
	"strconv"
)

// Budget observations are two cells in an annual recap, not transactions.
// Keep both cell identities even when their physical source row is the same.
type budgetCell struct {
	ID          string   `json:"id"`
	SourceID    string   `json:"sourceId"`
	SourceTable string   `json:"sourceTable"`
	Sheet       string   `json:"sheet"`
	Row         string   `json:"row"`
	Cell        string   `json:"cell"`
	Value       *float64 `json:"value"`
}

type budgetYear struct {
	Year              string       `json:"year"`
	Pagu              *float64     `json:"pagu"`
	Usage             *float64     `json:"usage"`
	Remainder         *float64     `json:"remainder"`
	UsagePercent      *float64     `json:"usagePercent"`
	PairState         string       `json:"pairState"`
	PreviousYear      string       `json:"previousYear"`
	PaguChange        *float64     `json:"paguChange"`
	PaguChangePercent *float64     `json:"paguChangePercent"`
	PaguSources       []budgetCell `json:"paguSources"`
	UsageSources      []budgetCell `json:"usageSources"`
}

type budgetReview struct {
	Years         []budgetYear `json:"years"`
	Observations  int          `json:"observations"`
	KnownPagu     int          `json:"knownPagu"`
	KnownUsage    int          `json:"knownUsage"`
	CompletePairs int          `json:"completePairs"`
}

func budgetCompatible(a, b budgetCell) bool {
	return a.SourceID != "" && a.SourceID == b.SourceID && a.SourceTable == b.SourceTable && a.Sheet != "" && a.Sheet == b.Sheet && a.Row != "" && a.Row == b.Row && a.Cell == "E"+a.Row && b.Cell == "F"+b.Row
}

// Called after the source/year/facet/search/selection filters and before paging.
// Never add annual snapshots, fill a blank with zero, or pair separate rows.
func summarizeBudget(data *tableData) *budgetReview {
	review := &budgetReview{Years: []budgetYear{}, Observations: len(data.Records)}
	years := map[string]*budgetYear{}
	for _, row := range data.Records {
		year, series := row.Groups["Tahun Sumber"], row.Groups["Seri"]
		if series != "Pagu" && series != "Penggunaan" {
			continue
		}
		if years[year] == nil {
			years[year] = &budgetYear{Year: year, PairState: "missing", PaguSources: []budgetCell{}, UsageSources: []budgetCell{}}
		}
		cell := budgetCell{ID: row.ID, SourceID: row.SourceID, SourceTable: row.SourceTable, Sheet: row.Groups["Lembar sumber"], Row: row.Groups["Baris sumber"], Cell: row.Groups["Sel sumber"]}
		if n, valid := parseTableNumber(row.Cells[4]); valid {
			cell.Value = &n
		}
		if series == "Pagu" {
			years[year].PaguSources = append(years[year].PaguSources, cell)
		} else {
			years[year].UsageSources = append(years[year].UsageSources, cell)
		}
	}
	for _, year := range years {
		if len(year.PaguSources) == 1 {
			year.Pagu = year.PaguSources[0].Value
		}
		if len(year.UsageSources) == 1 {
			year.Usage = year.UsageSources[0].Value
		}
		if year.Pagu != nil {
			review.KnownPagu++
		}
		if year.Usage != nil {
			review.KnownUsage++
		}
		switch {
		case len(year.PaguSources) > 1 || len(year.UsageSources) > 1:
			year.PairState = "ambiguous"
		case year.Pagu == nil || year.Usage == nil:
			// An unselected measure and an empty source cell both preclude a rate.
		case !budgetCompatible(year.PaguSources[0], year.UsageSources[0]):
			year.PairState = "ambiguous"
		case *year.Pagu <= 0:
			year.PairState = "invalid-pagu"
		default:
			year.PairState = "complete"
			remainder, percent := *year.Pagu-*year.Usage, *year.Usage / *year.Pagu * 100
			year.Remainder, year.UsagePercent = &remainder, &percent
			review.CompletePairs++
		}
	}
	for _, year := range years {
		if n, err := strconv.Atoi(year.Year); err == nil {
			year.PreviousYear = strconv.Itoa(n - 1)
			prior := years[year.PreviousYear]
			if prior != nil && year.Pagu != nil && prior.Pagu != nil && *prior.Pagu > 0 && year.PaguSources[0].SourceTable == prior.PaguSources[0].SourceTable && year.PaguSources[0].Sheet == prior.PaguSources[0].Sheet {
				delta, percent := *year.Pagu-*prior.Pagu, (*year.Pagu-*prior.Pagu) / *prior.Pagu * 100
				year.PaguChange, year.PaguChangePercent = &delta, &percent
			}
		}
		review.Years = append(review.Years, *year)
	}
	sort.Slice(review.Years, func(i, j int) bool { return review.Years[i].Year < review.Years[j].Year })
	return review
}

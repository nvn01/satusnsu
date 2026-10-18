package portal

import "sort"

const maintenanceStatusGroup = "Status pemeliharaan"
const maintenanceEstimateGroup = "Kelengkapan estimasi"

type maintenanceBucket struct {
	Label     string   `json:"label"`
	Records   int      `json:"records"`
	Known     int      `json:"known"`
	Missing   int      `json:"missing"`
	Zero      int      `json:"zero"`
	Completed int      `json:"completed"`
	Estimate  *float64 `json:"estimate"`
}

type maintenanceContributor struct {
	ID       string  `json:"id"`
	Category string  `json:"category"`
	Subject  string  `json:"subject"`
	Lab      string  `json:"lab"`
	Year     string  `json:"year"`
	Status   string  `json:"status"`
	Estimate float64 `json:"estimate"`
	SourceID string  `json:"sourceId"`
	Cell     string  `json:"cell"`
}

type maintenanceReview struct {
	maintenanceBucket
	Statuses     []maintenanceBucket      `json:"statuses"`
	Groups       []maintenanceBucket      `json:"groups"`
	Years        []maintenanceBucket      `json:"years"`
	Contributors []maintenanceContributor `json:"contributors"`
	Positive     int                      `json:"positive"`
}

func maintenanceEstimateState(value any) string {
	n, valid := parseTableNumber(value)
	if !valid {
		return "Belum diisi"
	}
	if n == 0 {
		return "Nol tercatat"
	}
	return "Nominal terisi"
}

func (b *maintenanceBucket) add(value any, status string) {
	b.Records++
	if status == "Selesai tercatat" {
		b.Completed++
	}
	n, valid := parseTableNumber(value)
	if !valid {
		b.Missing++
		return
	}
	b.Known++
	if n == 0 {
		b.Zero++
	}
	if b.Estimate == nil {
		b.Estimate = new(float64)
	}
	*b.Estimate += n
}

// Summarize the filtered source rows, before tableView slices a page. Nil means
// no known estimate; an explicit source zero contributes to Known and Zero.
func summarizeMaintenance(data *tableData) *maintenanceReview {
	review := &maintenanceReview{Statuses: []maintenanceBucket{}, Groups: []maintenanceBucket{}, Years: []maintenanceBucket{}, Contributors: []maintenanceContributor{}}
	statuses, groups, years := map[string]*maintenanceBucket{}, map[string]*maintenanceBucket{}, map[string]*maintenanceBucket{}
	for _, label := range []string{"Selesai tercatat", "Proses / rencana lainnya", "Status belum diisi"} {
		statuses[label] = &maintenanceBucket{Label: label}
	}
	for _, row := range data.Records {
		value := row.Cells[4]
		status := mrbStage(row.Groups["Status / Keterangan"], "Pemeliharaan")
		review.add(value, status)
		statuses[status].add(value, status)
		for _, dimension := range []struct {
			label string
			items map[string]*maintenanceBucket
		}{{row.Groups["Laboratorium"], groups}, {row.Groups["Tahun Sumber"], years}} {
			if dimension.items[dimension.label] == nil {
				dimension.items[dimension.label] = &maintenanceBucket{Label: dimension.label}
			}
			dimension.items[dimension.label].add(value, status)
		}
		if n, valid := parseTableNumber(value); valid && n > 0 {
			review.Positive++
			review.Contributors = append(review.Contributors, maintenanceContributor{ID: row.ID, Category: row.Groups["Kategori"], Subject: row.Groups["Judul / Subjek"], Lab: row.Groups["Laboratorium"], Year: row.Groups["Tahun Sumber"], Status: status, Estimate: n, SourceID: row.SourceID, Cell: row.Groups["Sel sumber"]})
		}
	}
	for _, label := range []string{"Selesai tercatat", "Proses / rencana lainnya", "Status belum diisi"} {
		review.Statuses = append(review.Statuses, *statuses[label])
	}
	for _, bucket := range groups {
		review.Groups = append(review.Groups, *bucket)
	}
	sort.Slice(review.Groups, func(i, j int) bool {
		a, b := review.Groups[i], review.Groups[j]
		if a.Estimate == nil || b.Estimate == nil {
			if (a.Estimate == nil) != (b.Estimate == nil) {
				return a.Estimate != nil
			}
		} else if *a.Estimate != *b.Estimate {
			return *a.Estimate > *b.Estimate
		}
		return a.Label < b.Label
	})
	for _, bucket := range years {
		review.Years = append(review.Years, *bucket)
	}
	sort.Slice(review.Years, func(i, j int) bool { return review.Years[i].Label < review.Years[j].Label })
	sort.Slice(review.Contributors, func(i, j int) bool {
		a, b := review.Contributors[i], review.Contributors[j]
		if a.Estimate != b.Estimate {
			return a.Estimate > b.Estimate
		}
		return a.ID < b.ID
	})
	if len(review.Contributors) > 5 {
		review.Contributors = review.Contributors[:5]
	}
	return review
}

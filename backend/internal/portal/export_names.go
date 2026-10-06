package portal

import (
	"strings"
	"time"
)

var exportTimezone = time.FixedZone("WIB", 7*60*60)

func exportSlug(value string, limit int) string {
	var name strings.Builder
	separator := false
	for _, ch := range strings.ToLower(value) {
		if ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' {
			if separator && name.Len() > 0 {
				name.WriteByte('-')
			}
			name.WriteRune(ch)
			separator = false
		} else {
			separator = true
		}
	}
	result := name.String()
	if len(result) > limit {
		result = strings.TrimRight(result[:limit], "-")
	}
	return result
}

func datedExportFilename(title string, context []string, extension string, now time.Time) string {
	name := exportSlug(title, 100)
	if name == "" {
		name = "data"
	}
	parts := []string{"satu-snsu", name}
	for _, value := range context {
		if part := exportSlug(value, 32); part != "" {
			parts = append(parts, part)
		}
	}
	stem := strings.Join(parts, "-")
	if len(stem) > 175 {
		stem = strings.TrimRight(stem[:175], "-")
	}
	return stem + "-" + now.In(exportTimezone).Format("2006-01-02") + "." + extension
}

func tableExportFilename(data *tableData, extension string, now time.Time) string {
	title := data.Chart.Title
	if title == "" {
		title = data.Title
	}
	q := data.Query
	context := []string{}
	if year := q.Get("year"); len(year) == 4 && !strings.Contains(title, year) {
		context = append(context, year)
	}
	if field := q.Get("field"); field != "" {
		context = append(context, "lab-"+field)
	}
	if snapshot := q.Get("snapshot"); snapshot != "" {
		context = append(context, recapSnapshotFilename(snapshot))
	}
	scope := "hasil-filter"
	switch q.Get("exportScope") {
	case "all":
		scope = "seluruh-data"
	case "selected":
		scope = "baris-terpilih"
	}
	context = append(context, scope)
	return datedExportFilename(title, context, extension, now)
}

func recapSnapshotFilename(mode string) string {
	if mode == "july" {
		return "snapshot-juli-2026"
	}
	return "snapshot-terbaru"
}

func reportExportNames(now time.Time) map[string]string {
	return map[string]string{
		"mrb":          datedExportFilename("Rekap capaian SNSU MRB", []string{"database-lengkap"}, "xlsx", now),
		"certificates": datedExportFilename("Analisis rekap sertifikat 2020-2026", []string{"database-lengkap"}, "xlsx", now),
		"all":          datedExportFilename("Rekap capaian MRB dan analisis sertifikat", []string{"database-lengkap"}, "zip", now),
	}
}

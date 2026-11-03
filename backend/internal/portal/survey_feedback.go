package portal

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

// SPARTA comments do not contain a source topic category. Do not infer one.

func normalizedSurveyComment(comment string) string {
	return strings.ToLower(strings.Join(strings.Fields(comment), " "))
}

func surveyCommentTopics(_ string) []string {
	return []string{"Belum dikelompokkan"}
}

func usableSurveyComment(comment string) bool {
	switch normalizedSurveyComment(comment) {
	case "", "null", "-", "n/a", "na":
		return false
	default:
		return true
	}
}

func surveyFeedbackID(item surveyResponse) string {
	// Repeated text on different orders is kept distinct. Repeated identical
	// text on tools in the same order/lab/year is one feedback item; forming
	// survey rows remain available for inspection and export.
	key := strings.Join([]string{item.Directorate, item.Field, item.Order, item.Year, normalizedSurveyComment(item.Comment)}, "\x00")
	return fmt.Sprintf("%x", sha256.Sum256([]byte(key)))
}

func buildSurveyFeedbackTable(items []surveyResponse, metric, scope string) *tableData {
	columns := []tableColumn{{"Tanggal Survei", "date"}, {"Bidang", "text"}, {"No. Order", "text"}, {"Masukan Pelanggan", "text"}, {"Topik", "text"}}
	groups := []string{"Bidang", "Jenis Order", "Tahun Survei", "Bulan"}
	title := "Masukan pelanggan · " + scope
	if metric == "topics" {
		title = "Masukan tanpa kategori topik sumber · " + scope
		groups = append([]string{"Topik"}, groups...)
	}
	data := newExplorationTable(title, "Tanggal pengisian survei", columns, groups)
	data.DateCol = 0
	data.SourceLabel = "SPARTA · tb_umpanbalik · kritik dan saran asli"
	data.GrainNote = "Komentar berasal dari kolom kritik dan saran pada isian survei yang terhubung ke order dan laboratorium. Ini masukan pelanggan, bukan skor kepuasan. Komentar yang sama pada order, lab, dan tahun yang sama dihitung sekali di grafik; seluruh isian sumber tetap tersedia di tabel."
	if metric == "topics" {
		data.GrainNote += " Sumber tidak memiliki kategori topik; seluruh komentar tetap belum dikelompokkan. Tidak ada kategori sebab/topik yang ditentukan dari teks oleh dashboard."
	} else {
		data.GrainNote += " Daftar diurutkan dari tanggal survei terbaru. Kategori topik tidak tersedia di sumber."
	}
	ordered := append([]surveyResponse(nil), items...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Date == ordered[j].Date {
			return ordered[i].SourceID > ordered[j].SourceID
		}
		return ordered[i].Date > ordered[j].Date
	})
	for _, item := range ordered {
		if !usableSurveyComment(item.Comment) {
			continue
		}
		topics := surveyCommentTopics(item.Comment)
		rowTopics := []string{strings.Join(topics, "; ")}
		if metric == "topics" {
			rowTopics = topics
		}
		extras := map[string]string{
			"ID Survei":      item.SourceID,
			"ID Masukan":     surveyFeedbackID(item),
			"No. Registrasi": item.Registration,
			"Tahun Survei":   item.Year,
			"Direktorat":     item.Directorate,
			"Topik lengkap":  strings.Join(topics, "; "),
			"Asal topik":     "Olahan teks yang ditinjau untuk dashboard",
		}
		if topics[0] == "Belum dikelompokkan" {
			extras["Asal topik"] = "Teks belum ditinjau untuk pengelompokan"
		}
		for i, topic := range rowTopics {
			cells := []any{item.Date, explorationLabName(item.Field), item.Order, strings.TrimSpace(item.Comment), topic}
			addExplorationRow(data, fmt.Sprintf("survey-comment:%s:%d", item.ID, i), "tb_umpanbalik", item.SourceID, item.Date, cells, extras)
		}
	}
	return data
}

func configureSurveyFeedbackChart(data *tableData) {
	feedback := map[string]map[string]bool{}
	all := map[string]bool{}
	for _, row := range data.Records {
		label := row.Groups[data.Chart.Group]
		if strings.TrimSpace(label) == "" {
			label = "Tidak tercatat"
		}
		if feedback[label] == nil {
			feedback[label] = map[string]bool{}
		}
		id := row.Groups["ID Masukan"]
		feedback[label][id], all[id] = true, true
	}
	points := []tablePoint{}
	for label, ids := range feedback {
		points = append(points, tablePoint{Label: label, Value: float64(len(ids)), Color: "056992"})
	}
	sort.Slice(points, func(i, j int) bool {
		if points[i].Value == points[j].Value {
			return points[i].Label < points[j].Label
		}
		return points[i].Value > points[j].Value
	})
	data.Chart.Points = points
	data.Chart.RecordCount = len(all)
	data.Chart.ValueLabel = "Jumlah masukan berbeda"
}

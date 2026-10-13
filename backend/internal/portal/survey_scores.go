package portal

import (
	"sort"
	"strconv"
	"strings"
)

type surveyQuestionScore struct {
	Question string   `json:"question"`
	Counts   [4]int   `json:"counts"`
	Valid    int      `json:"valid"`
	Missing  int      `json:"missing"`
	Invalid  int      `json:"invalid"`
	Mean     *float64 `json:"mean"`
}

// Form, year, laboratory, date and table filters have already selected the
// forming answers. Never average a page of rows or mix form versions here.
func configureSurveyScores(data *tableData) {
	questions := map[string]*surveyQuestionScore{}
	for _, row := range data.Records {
		question := row.Groups["Pertanyaan"]
		item := questions[question]
		if item == nil {
			item = &surveyQuestionScore{Question: question}
			questions[question] = item
		}
		answer := strings.TrimSpace(row.Groups["Nilai Jawaban"])
		switch answer {
		case "1", "2", "3", "4":
			value, _ := strconv.Atoi(answer)
			item.Counts[value-1]++
			item.Valid++
		case "", "Belum diisi":
			item.Missing++
		default:
			item.Invalid++
		}
	}
	ordered := []string{}
	for question := range questions {
		ordered = append(ordered, question)
	}
	sort.Slice(ordered, func(i, j int) bool {
		a, _ := strconv.Atoi(strings.TrimPrefix(ordered[i], "P"))
		b, _ := strconv.Atoi(strings.TrimPrefix(ordered[j], "P"))
		return a < b
	})
	data.Chart.Points = []tablePoint{}
	data.Chart.Scores = []surveyQuestionScore{}
	data.Chart.ValueLabel = "Rata-rata skor (1–4)"
	data.Chart.Type = "likert"
	for _, question := range ordered {
		item := questions[question]
		point := tablePoint{Label: question, Missing: item.Valid == 0}
		if item.Valid > 0 {
			sum := 0
			for i, count := range item.Counts {
				sum += (i + 1) * count
			}
			mean := float64(sum) / float64(item.Valid)
			item.Mean, point.Value = &mean, mean
		}
		data.Chart.Scores = append(data.Chart.Scores, *item)
		data.Chart.Points = append(data.Chart.Points, point)
	}
}

package portal

import "net/url"

func configurePostponementChart(data *tableData, q url.Values) {
	if q.Get("view") != "deadlines" || q.Get("direction") != "postponed" || q.Get("kind") == "target_terima_alat" {
		return
	}
	group := data.Chart.Group
	if group != postponementPersonGroup && group != postponementStageGroup {
		return
	}
	review := summarizePostponements(data)
	data.Chart.Type, data.Chart.Currency = "bar", false
	data.Chart.ValueLabel = "Kejadian pengunduran target"
	data.Chart.RecordCount = len(data.Records)
	data.Chart.Points = []tablePoint{}
	if group == postponementPersonGroup {
		data.Chart.Title = "Kejadian pengunduran target per pelaksana individu"
		data.Chart.Overlapping = true
		for _, person := range review.Executors {
			data.Chart.Points = append(data.Chart.Points, tablePoint{Label: personMembership(deadlinePerson{person.ID, person.Name}), Value: float64(person.Events), Color: "056992"})
		}
		if review.UnidentifiedEvents > 0 {
			data.Chart.Points = append(data.Chart.Points, tablePoint{Label: "Identitas pelaksana belum tersedia", Value: float64(review.UnidentifiedEvents), Color: "64748B"})
		}
	} else {
		data.Chart.Title = "Indikasi tahap saat target dimundurkan"
		for _, stage := range review.Stages {
			color := "056992"
			if !stage.Certain {
				color = "64748B"
			}
			data.Chart.Points = append(data.Chart.Points, tablePoint{Label: stage.Label, Value: float64(stage.Events), Color: color})
		}
	}
}

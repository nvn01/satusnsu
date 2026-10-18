package portal

import (
	"errors"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

var postponementPersonID = regexp.MustCompile(`^[0-9]{1,40}$`)

// Individual selection uses source IDs; legacy name/group links remain valid.
// Sort and filter the complete event set before pagination/export.
func selectPostponementEvents(data *tableData, q url.Values) error {
	name, order := strings.TrimSpace(q.Get("executorName")), q.Get("eventSort")
	personID, stage := q.Get("executorId"), q.Get("stage")
	if name == "" && order == "" && personID == "" && stage == "" {
		return nil
	}
	if personID != "" && personID != "__unrecorded__" && !postponementPersonID.MatchString(personID) {
		return errors.New("ID pelaksana tidak valid")
	}
	if stage != "" && stageIndication(stage, "").Code == "" {
		return errors.New("Indikasi tahap tidak valid")
	}
	if q.Get("view") != "deadlines" || q.Get("direction") != "postponed" || len(name) > 120 {
		return errors.New("Pilihan kejadian pengunduran tidak valid")
	}
	switch order {
	case "", "newest", "oldest", "days-desc", "days-asc", "name-asc", "name-desc":
	default:
		return errors.New("Urutan kejadian tidak valid")
	}
	if personID != "" || stage != "" {
		selected := []tableRow{}
		for _, row := range data.Records {
			context := row.Postponement
			if context == nil {
				continue
			}
			matches := personID == "" || personID == "__unrecorded__" && len(context.Executors) == 0
			for _, person := range context.Executors {
				matches = matches || person.ID == personID
			}
			if matches && (stage == "" || context.Stage.Code == stage) {
				selected = append(selected, row)
			}
		}
		data.Records = selected
	}
	words := strings.Fields(strings.ToLower(name))
	if len(words) > 0 {
		rows := make([]tableRow, 0, len(data.Records))
		for _, row := range data.Records {
			value := strings.ToLower(tableFacetValue(data, row, "Pelaksana tercatat pada alat"))
			matches := true
			for _, word := range words {
				matches = matches && strings.Contains(value, word)
			}
			if matches {
				rows = append(rows, row)
			}
		}
		data.Records = rows
	}
	if order == "" {
		return nil
	}
	daysColumn := -1
	for i, col := range data.Columns {
		if col.Label == "Selisih Target (hari)" {
			daysColumn = i
		}
	}
	days := func(row tableRow) (float64, bool) {
		if daysColumn < 0 || daysColumn >= len(row.Cells) {
			return 0, false
		}
		return parseTableNumber(row.Cells[daysColumn])
	}
	sort.SliceStable(data.Records, func(i, j int) bool {
		a, b := data.Records[i], data.Records[j]
		if order == "days-desc" || order == "days-asc" {
			x, knownX := days(a)
			y, knownY := days(b)
			if knownX != knownY {
				return knownX // Missing values remain last in both directions.
			}
			if x != y {
				if order == "days-desc" {
					return x > y
				}
				return x < y
			}
		} else {
			x, y := a.Date, b.Date
			if order == "name-asc" || order == "name-desc" {
				x = strings.ToLower(tableFacetValue(data, a, "Pelaksana tercatat pada alat"))
				y = strings.ToLower(tableFacetValue(data, b, "Pelaksana tercatat pada alat"))
			}
			if (x == "") != (y == "") {
				return x != ""
			}
			if x != y {
				if order == "newest" || order == "name-desc" {
					return x > y
				}
				return x < y
			}
		}
		return a.ID < b.ID // Deterministic across queries and page boundaries.
	})
	return nil
}

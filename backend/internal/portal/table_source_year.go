package portal

import (
	"errors"
	"net/url"
	"strconv"
)

// These source handlers select a fixed imported cohort. A year on its table
// selects recorded event/authorization dates within that cohort; it never
// substitutes a different cohort or assigns a year to an undated source row.
func filterTableSourceYear(data *tableData, query url.Values) error {
	switch query.Get("view") {
	case "sparta", "validated", "activities", "mrq":
	default:
		return nil
	}
	year := query.Get("year")
	if year == "" || year == "0" {
		return nil
	}
	n, err := strconv.Atoi(year)
	if err != nil || len(year) != 4 || n < 1900 || n > 2200 {
		return errors.New("Tahun sumber tidak valid")
	}
	rows := make([]tableRow, 0, len(data.Records))
	for _, row := range data.Records {
		if day := tableDay(row.Date); day != "" && day[:4] == year {
			rows = append(rows, row)
		}
	}
	data.Records = rows
	return nil
}

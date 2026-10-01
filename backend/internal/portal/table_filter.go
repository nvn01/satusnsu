package portal

import (
	"errors"
	"sort"
	"strings"
)

type tableCategoryFilter struct {
	Label   string   `json:"label"`
	Options []string `json:"options"`
}

// Category options come from the complete authorized source, before search,
// dates, selection or pagination. Match the column value, never a tool name.
func filterTableCategory(data *tableData, category string) error {
	column := -1
	for i, candidate := range data.Columns {
		if candidate.Label == "Bidang" || candidate.Label == "Sublingkup" {
			column = i
			break
		}
	}
	if column < 0 {
		if category != "" {
			return errors.New("Tabel ini tidak memiliki filter bidang atau sublingkup")
		}
		return nil
	}
	options := map[string]bool{}
	for _, row := range data.Records {
		if column < len(row.Cells) {
			if value := strings.TrimSpace(textValue(row.Cells[column])); value != "" {
				options[value] = true
			}
		}
	}
	data.CategoryFilter = &tableCategoryFilter{Label: data.Columns[column].Label, Options: []string{}}
	for value := range options {
		data.CategoryFilter.Options = append(data.CategoryFilter.Options, value)
	}
	sort.Strings(data.CategoryFilter.Options)
	if category == "" {
		return nil
	}
	if !options[category] {
		return errors.New("Pilihan bidang atau sublingkup tidak valid")
	}
	filtered := make([]tableRow, 0, len(data.Records))
	for _, row := range data.Records {
		if column < len(row.Cells) && strings.TrimSpace(textValue(row.Cells[column])) == category {
			filtered = append(filtered, row)
		}
	}
	data.Records = filtered
	return nil
}

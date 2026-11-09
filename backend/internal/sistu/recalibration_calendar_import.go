package sistu

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/xuri/excelize/v2"
)

const recalibrationCalendarSheet = "Kalender Rekal (Tahun)"

type calendarLegend struct {
	label string
	state string
}

func calendarFill(book *excelize.File, cell string) (string, error) {
	id, err := book.GetCellStyle(recalibrationCalendarSheet, cell)
	if err != nil {
		return "", err
	}
	style, err := book.GetStyle(id)
	if err != nil {
		return "", err
	}
	if style.Fill.Type == "pattern" && style.Fill.Pattern == 1 && len(style.Fill.Color) == 1 {
		return strings.ToUpper(strings.TrimPrefix(style.Fill.Color[0], "#")), nil
	}
	return "", nil
}

func calendarInteger(raw string, max int64) *int64 {
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(n) || n < 0 || n > float64(max) || math.Trunc(n) != n {
		return nil
	}
	v := int64(n)
	return &v
}

func readCalendarYears(rows [][]string) ([]int, error) {
	if len(rows) < 5 || !strings.EqualFold(maintenanceCell(rows[2], 0), "Laboratorium") ||
		!strings.Contains(strings.ToLower(maintenanceCell(rows[2], 1)), "standar") ||
		!strings.Contains(strings.ToLower(maintenanceCell(rows[2], 4)), "seri") {
		return nil, fail(400, "Header Kalender Rekal (Tahun) belum sesuai template")
	}
	years := []int{}
	for i := 7; i < len(rows[2]) && maintenanceCell(rows[2], i) != ""; i++ {
		y := calendarInteger(maintenanceCell(rows[2], i), 2200)
		if y == nil || *y < 1900 || len(years) == 30 || (len(years) > 0 && int(*y) <= years[len(years)-1]) {
			return nil, fail(400, "Kolom tahun jadwal harus unik dan berurutan")
		}
		years = append(years, int(*y))
	}
	if len(years) == 0 {
		return nil, fail(400, "Tahun jadwal belum tersedia pada header")
	}
	return years, nil
}

func readCalendarLegend(book *excelize.File, rows [][]string, footer int) (map[string]calendarLegend, error) {
	states := map[string]string{"rencana": "PLANNED", "proses": "IN_PROGRESS", "realisasi": "REPORTED"}
	legend := map[string]calendarLegend{}
	seen := map[string]bool{}
	for i := footer; i < len(rows); i++ {
		label := maintenanceCell(rows[i], 10)
		state := states[strings.ToLower(label)]
		if state == "" {
			continue
		}
		fill, err := calendarFill(book, "J"+strconv.Itoa(i+1))
		if err != nil {
			return nil, err
		}
		if fill == "" || legend[fill].state != "" || seen[state] {
			return nil, fail(400, "Warna pada legenda Rencana, Proses, dan Realisasi harus berbeda")
		}
		legend[fill] = calendarLegend{label, state}
		seen[state] = true
	}
	if len(legend) != len(states) {
		return nil, fail(400, "Legenda Rencana, Proses, dan Realisasi belum lengkap")
	}
	return legend, nil
}

type calendarMerge struct {
	first, last int
	ref         string
}

func readCalendarMerges(book *excelize.File, lastRow, lastColumn int) (map[int]int, map[string]calendarMerge, error) {
	labRows, groups := map[int]int{}, map[string]calendarMerge{}
	merges, err := book.GetMergeCells(recalibrationCalendarSheet, true)
	if err != nil {
		return nil, nil, err
	}
	for _, merge := range merges {
		start, end := merge.GetStartAxis(), merge.GetEndAxis()
		c1, r1, err1 := excelize.CellNameToCoordinates(start)
		c2, r2, err2 := excelize.CellNameToCoordinates(end)
		if err1 != nil || err2 != nil {
			return nil, nil, fail(400, "Rentang sel gabungan tidak valid")
		}
		if r2 < 5 || r1 > lastRow || c1 > lastColumn {
			continue
		}
		if c1 == 1 && c2 == 1 && r1 >= 5 && r2 <= lastRow {
			for row := r1; row <= r2; row++ {
				labRows[row] = r1
			}
		}
		if c2 < 8 {
			continue
		}
		if c1 != c2 || r1 < 5 || r2 > lastRow {
			return nil, nil, fail(400, "Gabungan jadwal harus berada dalam satu kolom tahun dan di dalam daftar alat")
		}
		for row := r1; row <= r2; row++ {
			cell, _ := excelize.CoordinatesToCellName(c1, row)
			groups[cell] = calendarMerge{r1, r2, start + ":" + end}
		}
	}
	return labRows, groups, nil
}

func calendarMember(row []string) recalibrationMember {
	interval := 0
	if n := calendarInteger(maintenanceCell(row, 5), 100); n != nil {
		interval = int(*n)
	}
	return recalibrationMember{
		Name: maintenanceCell(row, 1), Specification: maintenanceCell(row, 2), Manufacturer: maintenanceCell(row, 3),
		Serial: maintenanceCell(row, 4), IntervalYears: interval, Provider: maintenanceCell(row, 6),
	}
}

func parseRecalibrationCalendar(book *excelize.File, filename, checksum string, labs []Lab) ([]maintenanceCandidate, int, error) {
	const kind = "RECALIBRATION_PLAN"
	visible, err := book.GetSheetVisible(recalibrationCalendarSheet)
	if err != nil || !visible {
		return nil, 0, fail(400, "Tab Kalender Rekal (Tahun) harus terlihat pada workbook")
	}
	rows, err := book.GetRows(recalibrationCalendarSheet)
	if err != nil || len(rows) > 2000 {
		return nil, 0, fail(400, "Tab Kalender Rekal (Tahun) tidak dapat dibaca atau melebihi 2000 baris")
	}
	years, err := readCalendarYears(rows)
	if err != nil {
		return nil, 0, err
	}
	footer := 0
	for i := 4; i < len(rows); i++ {
		if strings.EqualFold(maintenanceCell(rows[i], 0), "Estimasi Biaya per Tahun*") || strings.EqualFold(maintenanceCell(rows[i], 0), "Estimasi Biaya per Tahun") {
			footer = i + 1
			break
		}
	}
	if footer < 6 {
		return nil, 0, fail(400, "Akhir daftar Estimasi Biaya per Tahun belum ditemukan")
	}
	legend, err := readCalendarLegend(book, rows, footer)
	if err != nil {
		return nil, 0, err
	}
	labRows, groups, err := readCalendarMerges(book, footer-1, len(years)+7)
	if err != nil {
		return nil, 0, err
	}
	labLabel := func(row int) string {
		if anchor := labRows[row]; anchor > 0 {
			row = anchor
		}
		return maintenanceCell(rows[row-1], 0)
	}
	scope := map[string]Lab{}
	for _, lab := range labs {
		if lab.CanEdit && lab.Directorate == "SNSU_MRB" {
			scope[lab.Code] = lab
		}
	}
	comments := map[string]string{}
	cellComments, err := book.GetComments(recalibrationCalendarSheet)
	if err != nil {
		return nil, 0, err
	}
	for _, comment := range cellComments {
		comments[comment.Cell] = comment.Text
	}

	candidates, excluded := []maintenanceCandidate{}, 0
	for row := 5; row < footer; row++ {
		member := calendarMember(rows[row-1])
		if member.Name == "" {
			continue
		}
		label := labLabel(row)
		labCode := maintenanceLabKey(label)
		lab := scope[labCode]
		for i, year := range years {
			cell, _ := excelize.CoordinatesToCellName(i+8, row)
			group := groups[cell]
			if group.first != 0 && group.first != row {
				continue
			}
			source, err := readCalendarCell(book, cell, filename, group.ref, comments[cell], legend)
			if err != nil {
				return nil, 0, err
			}
			if source.Value == "" && source.Formula == "" && source.Status == "" {
				continue
			}
			if labCode == "" {
				return nil, 0, fail(400, "Laboratorium pada salah satu jadwal belum dapat dipetakan")
			}
			if lab.ID == "" {
				excluded++
				continue
			}
			var members []recalibrationMember
			if group.last > row {
				for j := row; j <= group.last; j++ {
					m := calendarMember(rows[j-1])
					if m.Name == "" || maintenanceLabKey(labLabel(j)) != labCode {
						return nil, 0, fail(400, "Satu slot gabungan harus memuat alat dari satu lab")
					}
					members = append(members, m)
				}
			}
			data, issues, err := calendarCandidateData(book, row, year, member, members, source, checksum, legend[source.Fill].state)
			if err != nil {
				return nil, 0, err
			}
			status := "NEW"
			if data.validate(kind) != nil {
				status = "INVALID"
				issues = append(issues, "Rincian jadwal melebihi batas atau format register.")
			}
			candidates = append(candidates, maintenanceCandidate{
				SourceKey: "calendar:" + checksum + ":" + cell, Sheet: recalibrationCalendarSheet, Row: row, Kind: kind,
				LaboratoryID: lab.ID, LabName: lab.Name, Data: data, Status: status, Issues: issues,
			})
		}
	}
	return candidates, excluded, nil
}

func readCalendarCell(book *excelize.File, cell, filename, group, note string, legend map[string]calendarLegend) (recalibrationSource, error) {
	fill, err := calendarFill(book, cell)
	if err != nil {
		return recalibrationSource{}, err
	}
	value, err := book.GetCellValue(recalibrationCalendarSheet, cell, excelize.Options{RawCellValue: true})
	if err != nil {
		return recalibrationSource{}, err
	}
	formula, err := book.GetCellFormula(recalibrationCalendarSheet, cell)
	if err != nil {
		return recalibrationSource{}, err
	}
	return recalibrationSource{
		Workbook: filename, Cell: cell, Range: group, Status: legend[fill].label,
		Fill: fill, Value: value, Formula: formula, Note: note,
	}, nil
}

func calendarCandidateData(book *excelize.File, row, year int, member recalibrationMember, members []recalibrationMember, source recalibrationSource, checksum, state string) (maintenanceData, []string, error) {
	issues := []string{}
	cellType, err := book.GetCellType(recalibrationCalendarSheet, source.Cell)
	if err != nil {
		return maintenanceData{}, nil, err
	}
	var amount *int64
	raw := strings.TrimSpace(source.Value)
	if source.Formula != "" || cellType == excelize.CellTypeNumber || cellType == excelize.CellTypeUnset {
		amount = calendarInteger(raw, 1000000000000000)
	} else {
		amount = maintenanceRupiah(raw)
	}
	if source.Formula != "" {
		issues = append(issues, "Periksa nilai tersimpan dari rumus Excel pada sumber.")
	}
	if amount == nil && raw != "" {
		issues = append(issues, "Nilai sumber belum dapat dicatat sebagai rupiah bulat.")
	}
	if state == "" {
		state = "REPORTED"
		issues = append(issues, "Status belum ditandai pada legenda sumber.")
	}
	if len(members) > 0 {
		issues = append(issues, fmt.Sprintf("Satu jadwal dan nominal mencakup %d baris alat.", len(members)))
	}
	return maintenanceData{
		Name: member.Name, Manufacturer: member.Manufacturer, Specification: member.Specification, Provider: member.Provider,
		Year: year, DueYear: year, State: state, CostKind: "ESTIMATE", CostRupiah: amount,
		Source:         fmt.Sprintf("%s / %s!%s", source.Workbook, recalibrationCalendarSheet, source.Cell),
		SourceChecksum: checksum, SourceSheet: recalibrationCalendarSheet, SourceRow: row,
		Recalibration: &recalibrationDetails{Serial: member.Serial, IntervalYears: member.IntervalYears, Members: members, Source: &source},
	}, issues, nil
}

func scheduleYear(data maintenanceData) int {
	if len(data.DueAt) >= 4 {
		year, _ := strconv.Atoi(data.DueAt[:4])
		return year
	}
	return data.DueYear
}

func calendarOverlap(candidate, prior maintenanceData) bool {
	if details := prior.Recalibration; details != nil && details.Source != nil {
		source := candidate.Recalibration.Source
		if candidate.SourceChecksum != "" && candidate.SourceChecksum == prior.SourceChecksum && candidate.SourceSheet == prior.SourceSheet {
			return details.Source.Cell == source.Cell
		}
		if strings.EqualFold(details.Source.Workbook, source.Workbook) && details.Source.Cell == source.Cell {
			return true
		}
	}
	year := scheduleYear(prior)
	if year != 0 && year != scheduleYear(candidate) {
		return false
	}
	identity := func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, s)
	}
	identities := func(data maintenanceData) []recalibrationMember {
		member := recalibrationMember{Name: data.Name, Manufacturer: data.Manufacturer}
		if d := data.Recalibration; d != nil {
			if len(d.Members) > 0 {
				return d.Members
			}
			member.Serial = d.Serial
		}
		return []recalibrationMember{member}
	}
	priorIdentities := identities(prior)
	for _, incoming := range identities(candidate) {
		serial := identity(incoming.Serial)
		for _, saved := range priorIdentities {
			savedSerial := identity(saved.Serial)
			if serial != "" && savedSerial != "" {
				if serial == savedSerial {
					return true
				}
				continue
			}
			// Legacy workbooks often store model and serial together in the
			// manufacturer field. Treat a possible match as review work.
			if (len(serial) >= 5 && strings.Contains(identity(saved.Manufacturer), serial)) || identity(incoming.Name) == identity(saved.Name) {
				return true
			}
		}
	}
	return false
}

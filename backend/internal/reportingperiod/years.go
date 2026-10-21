package reportingperiod

import (
	"errors"
	"sort"
	"strconv"
	"strings"
)

// An empty selection means all recorded years. Years must be explicit: a
// non-consecutive selection never silently includes the intervening years.
func Parse(raw string) ([]int, error) {
	if raw == "" || raw == "0" {
		return []int{}, nil
	}
	parts := strings.Split(raw, ",")
	if len(parts) > 30 {
		return nil, errors.New("Pilihan tahun terlalu banyak")
	}
	years, seen := []int{}, map[int]bool{}
	for _, part := range parts {
		y, err := strconv.Atoi(part)
		if err != nil || len(part) != 4 || y < 1900 || y > 2200 || seen[y] {
			return nil, errors.New("Pilihan tahun tidak valid")
		}
		seen[y] = true
		years = append(years, y)
	}
	sort.Ints(years)
	return years, nil
}

func Contains(years []int, year int) bool {
	if len(years) == 0 {
		return true
	}
	for _, selected := range years {
		if year == selected {
			return true
		}
	}
	return false
}

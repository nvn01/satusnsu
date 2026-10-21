package reportingperiod

import "testing"

func TestSpecificYearsRemainNonConsecutive(t *testing.T) {
	years, err := Parse("2026,2023")
	if err != nil || len(years) != 2 || years[0] != 2023 || !Contains(years, 2026) || Contains(years, 2025) || Contains(years, 0) {
		t.Fatal(years, err)
	}
	for _, raw := range []string{"", "0"} {
		years, err = Parse(raw)
		if err != nil || !Contains(years, 2025) {
			t.Fatal(raw, years, err)
		}
	}
	for _, raw := range []string{"2026,0", "2026,2026", "2026,", "2025-2026", "202x", "20261", "1899", "2201"} {
		if _, err := Parse(raw); err == nil {
			t.Fatal("accepted invalid selection", raw)
		}
	}
}

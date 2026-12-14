package sistu

import "testing"

func TestSchedulePreviewPreservesTotalsAndDistinguishesDeferredFromEmpty(t *testing.T) {
	for _, n := range []int{0, 20, 21, 1001} {
		result := recalibrationOverview{Items: make([]recalibrationOverviewItem, min(n, 1000)), ItemsTruncated: n > 1000}
		result.Schedules.Total = n
		result.preview()
		if result.Schedules.Total != n || result.ItemsDeferred != (n > 20) || result.ItemsTruncated != (n > 1000) ||
			result.Items == nil || n <= 20 && len(result.Items) != n || n > 20 && len(result.Items) != 0 {
			t.Fatalf("incorrect schedule preview for %d records", n)
		}
	}
}

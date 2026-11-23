package portal

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type serviceStandardTargetChange struct {
	SourceID      string `json:"sourceId"`
	ChangedOn     string `json:"changedOn"`
	OldTarget     string `json:"oldTarget"`
	NewTarget     string `json:"newTarget"`
	Reason        string `json:"reason"`
	Approval      string `json:"approval"`
	ProcessedAt   string `json:"processedAt"`
	TimingContext string `json:"timingContext"`
}

type serviceStandardDelaySummary struct {
	LateOrders          int `json:"lateOrders"`
	LateObservations    int `json:"lateObservations"`
	FinalLateOrders     int `json:"finalLateOrders"`
	FinalWithinOrders   int `json:"finalWithinOrders"`
	FinalUnknownOrders  int `json:"finalUnknownOrders"`
	FinalInvalidOrders  int `json:"finalInvalidOrders"`
	TargetChangedOrders int `json:"targetChangedOrders"`
}

const finalLate = "Setelah target akhir"
const finalWithin = "Sesuai target akhir"
const finalUnknown = "Belum dapat dinilai"
const finalInvalid = "Tanggal perlu diperiksa"

func (s *serviceStandardDelaySummary) add(order serviceStandardOrder) {
	late := 0
	for _, observation := range order.Monitoring {
		if observation.Status == "Terlambat" {
			late++
		}
	}
	if late > 0 {
		s.LateOrders++
	}
	s.LateObservations += late
	if len(order.TargetChanges) > 0 {
		s.TargetChangedOrders++
	}
	switch serviceStandardFinalResult(order) {
	case finalLate:
		s.FinalLateOrders++
	case finalWithin:
		s.FinalWithinOrders++
	case finalInvalid:
		s.FinalInvalidOrders++
	default:
		s.FinalUnknownOrders++
	}
}

// Compare literal, valid calendar dates only. Never repair V2 against V1 or
// treat missing authorization as a still-running late order.
func serviceStandardFinalResult(order serviceStandardOrder) string {
	read := func(value string) (string, bool) {
		if value == "" || strings.HasPrefix(value, "0000-00-00") {
			return "", false
		}
		if len(value) != 10 {
			return "", true
		}
		_, err := time.Parse(time.DateOnly, value)
		return value, err != nil
	}
	authorized, badAuth := read(order.Milestones["tgl_pengesahan"])
	target, badTarget := read(order.Milestones["tgl_target_selesai"])
	if badAuth || badTarget || order.Registered != "" && (authorized != "" && authorized < order.Registered || target != "" && target < order.Registered) {
		return finalInvalid
	}
	if authorized == "" || target == "" {
		return finalUnknown
	}
	if authorized > target {
		return finalLate
	}
	return finalWithin
}

func serviceStandardLateLabels(order serviceStandardOrder) string {
	labels := []string{}
	for i, label := range serviceStandardLabels {
		for _, observation := range order.Monitoring {
			if observation.Stage == strconv.Itoa(i+1) && observation.Status == "Terlambat" {
				labels = append(labels, label)
			}
		}
	}
	return strings.Join(labels, "; ")
}

func serviceStandardTargetHistory(order serviceStandardOrder) string {
	lines := make([]string, 0, len(order.TargetChanges))
	for _, change := range order.TargetChanges {
		// Export the literal source values, including empty dates and free text.
		lines = append(lines, fmt.Sprintf("ID %s | %s | %s → %s | %s | %s | %s | %s | %s", change.SourceID, change.ChangedOn,
			change.OldTarget, change.NewTarget, change.Approval, change.ProcessedAt, change.Reason, serviceStandardChangeContext(order, change.ChangedOn), "Tahap pemicu tidak tercatat"))
	}
	return strings.Join(lines, "\n")
}

// Locate a source date strictly between adjacent, valid process milestones.
// Same-day transitions, reversed chronology and overlapping intervals cannot
// identify a stage. This is temporal context, never causal or actor attribution.
func serviceStandardChangeContext(order serviceStandardOrder, changed string) string {
	valid := func(value string) bool { _, err := time.Parse(time.DateOnly, value); return err == nil }
	if !valid(changed) {
		return "Tanggal perubahan belum dapat ditempatkan"
	}
	markers := []struct{ label, value string }{{"pendaftaran", order.Registered}}
	for _, milestone := range serviceStandardDates {
		if milestone.Field != "tgl_target_selesai" {
			markers = append(markers, struct{ label, value string }{milestone.Label, order.Milestones[milestone.Field]})
		}
	}
	for _, marker := range markers {
		if valid(marker.value) && marker.value == changed {
			return "Bertepatan dengan tanggal proses; urutan dalam hari belum diketahui"
		}
	}
	context := ""
	for i := 1; i < len(markers); i++ {
		left, right := markers[i-1], markers[i]
		if !valid(left.value) || !valid(right.value) || left.value >= right.value || !(left.value < changed && changed < right.value) {
			continue
		}
		if context != "" {
			return "Urutan tanggal proses bertentangan; posisi belum dapat dipastikan"
		}
		context = "Setelah " + left.label + "; sebelum " + right.label
	}
	if context == "" {
		return "Posisi proses belum dapat dipastikan dari tanggal yang tersedia"
	}
	return context
}

// The inline widget and its exports share the existing scoped table pipeline.
// Counts and pagination therefore describe the same filtered order population.
func filterServiceStandardDelays(data *tableData, q url.Values) error {
	view, stage := q.Get("delayView"), q.Get("lateStage")
	if view != "" && view != "late" && view != "all" && view != "missing" && view != "final-late" {
		return errors.New("Filter keterlambatan tidak valid")
	}
	if stage != "" && (len(stage) != 1 || stage < "1" || stage > "5") {
		return errors.New("Tahap keterlambatan tidak valid")
	}
	if view == "" && stage == "" {
		return nil
	}
	rows := make([]tableRow, 0, len(data.Records))
	for _, row := range data.Records {
		order := row.ServiceStandards
		if order == nil {
			continue
		}
		late, matchingStage := false, stage == ""
		for _, observation := range order.Monitoring {
			if observation.Status == "Terlambat" {
				late = true
				matchingStage = matchingStage || observation.Stage == stage
			}
		}
		if !matchingStage || view == "late" && !late || view == "missing" && len(order.Monitoring) == 5 || view == "final-late" && serviceStandardFinalResult(*order) != finalLate {
			continue
		}
		rows = append(rows, row)
	}
	data.Records = rows
	return nil
}

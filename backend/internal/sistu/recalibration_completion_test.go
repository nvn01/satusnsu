package sistu

import (
	"testing"
	"time"
)

func TestRecalibrationCompletionValidation(t *testing.T) {
	valid := func() recalibrationCompletionInput {
		return recalibrationCompletionInput{Common: Common{LaboratoryID: testID(), Revision: 1, RequestID: testID()}, Confirmed: true, Reason: "PIC reviewed certificate", Records: []recalibrationCompletionRowInput{{AssetID: testID(), AssetRevision: 1, Function: "Mass", CalibratedAt: "2026-11-20", Certificate: "CERT-001", DocumentVersionID: testID()}}}
	}
	for _, tc := range []struct {
		name string
		edit func(*recalibrationCompletionInput)
	}{
		{"unconfirmed", func(v *recalibrationCompletionInput) { v.Confirmed = false }},
		{"no reason", func(v *recalibrationCompletionInput) { v.Reason = " " }},
		{"no records", func(v *recalibrationCompletionInput) { v.Records = nil }},
		{"no exact date", func(v *recalibrationCompletionInput) { v.Records[0].CalibratedAt = "" }},
		{"year is not date", func(v *recalibrationCompletionInput) { v.Records[0].CalibratedAt = "2026" }},
		{"impossible date", func(v *recalibrationCompletionInput) { v.Records[0].CalibratedAt = "2026-02-30" }},
		{"due before actual", func(v *recalibrationCompletionInput) { v.Records[0].DueAt = "2026-11-19" }},
		{"no certificate", func(v *recalibrationCompletionInput) { v.Records[0].Certificate = "" }},
		{"duplicate function", func(v *recalibrationCompletionInput) {
			next := v.Records[0]
			next.Function = " MASS "
			v.Records = append(v.Records, next)
		}},
		{"two general rows", func(v *recalibrationCompletionInput) {
			v.Records[0].Function = ""
			next := v.Records[0]
			next.Function = "Pressure"
			v.Records = append(v.Records, next)
		}},
		{"different revision on same asset", func(v *recalibrationCompletionInput) {
			next := v.Records[0]
			next.Function, next.AssetRevision = "Pressure", 2
			v.Records = append(v.Records, next)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := valid()
			tc.edit(&v)
			if v.validate() == nil {
				t.Fatal("invalid completion accepted")
			}
		})
	}
	v := valid()
	if err := v.validate(); err != nil || v.Records[0].DueAt != "" || v.Records[0].Provider != "" || v.Records[0].Result != "" {
		t.Fatal("manual blank fields were rejected or filled", err, v)
	}
	v.Records[0].DueAt = v.Records[0].CalibratedAt
	if err := v.validate(); err != nil {
		t.Fatal("same-day manual due date is allowed", err)
	}
	data := maintenanceData{Recalibration: &recalibrationDetails{Members: []recalibrationMember{{AssetID: v.Records[0].AssetID}, {AssetID: v.Records[0].AssetID}}}}
	ids, err := completionAssets(data)
	if err != nil || len(ids) != 1 {
		t.Fatal("source member repetition was treated as two physical assets", ids, err)
	}
	data.Recalibration.Members[1].AssetID = ""
	if _, err = completionAssets(data); err == nil {
		t.Fatal("unlinked literal member accepted")
	}
}

func TestRecalibrationOverviewPrecisionAndGrain(t *testing.T) {
	today := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	assets := []Asset{
		{ID: "a", State: "RECORDED", Schedules: []Calibration{{ID: "a1", Function: "Mass", DueAt: "2026-11-25", CalibrationType: "INTERNAL"}, {ID: "a2", Function: "Pressure", DueAt: "2026-11-26", CalibrationType: "EXTERNAL"}}},
		{ID: "b", State: "DRAFT", Schedules: []Calibration{{ID: "b1", DueAt: today.AddDate(0, 0, 90).Format("2006-01-02")}}},
		{ID: "c", State: "RECORDED", Schedules: []Calibration{{ID: "c1", DueAt: today.AddDate(0, 0, 91).Format("2006-01-02"), CalibrationType: "UNKNOWN"}}},
		{ID: "d", State: "RECORDED", Schedules: []Calibration{{ID: "d1", DueYear: 2025, DueText: "2025"}}},
		{ID: "e", State: "DRAFT", SourceScheduleText: "Every 4 years; date unknown"},
		{ID: "f", State: "ARCHIVED", Schedules: []Calibration{{ID: "f1", DueAt: "2020-01-01"}}},
	}
	plans := []maintenanceRecord{
		{ID: "p1", Kind: "RECALIBRATION_PLAN", Data: maintenanceData{AssetID: "a", ExternalCalibration: &externalCalibration{Stage: "RECEIVED_LAB", Dates: externalCalibrationDates{ReceivedLab: "2026-11-26"}}}, Completion: &recalibrationCompletion{}},
		{ID: "p2", Kind: "RECALIBRATION_PLAN", Data: maintenanceData{Recalibration: &recalibrationDetails{Members: []recalibrationMember{{AssetID: "a"}, {AssetID: "a"}, {}}}}},
		{ID: "p3", Kind: "RECALIBRATION_PLAN", Data: maintenanceData{State: "ARCHIVED"}},
		{ID: "p4", Kind: "MAINTENANCE", Data: maintenanceData{AssetID: "b"}},
	}
	v := buildRecalibrationOverview("lab", today, assets, plans)
	if v.Assets.Active != 5 || v.Assets.Draft != 2 || v.Assets.WithoutCalibration != 1 || v.Schedules.Total != 6 || v.Schedules.UniqueAssets != 5 {
		t.Fatal("physical assets and function slots mixed", v)
	}
	if v.Schedules.Overdue != (recalibrationCount{1, 1}) || v.Schedules.Due90 != (recalibrationCount{2, 2}) || v.Schedules.Later.Records != 1 || v.Schedules.YearOnly.Records != 1 || v.Schedules.Unknown.Records != 1 {
		t.Fatal("date precision or inclusive 90-day boundary lost", v.Schedules)
	}
	if v.CalibrationTypes.Total != 5 || v.CalibrationTypes.UniqueAssets != 4 || v.CalibrationTypes.Unknown.Records != 3 || v.CalibrationTypes.Internal.Assets != 1 || v.CalibrationTypes.External.Assets != 1 {
		t.Fatal("no-history slot became an UNKNOWN actual calibration", v.CalibrationTypes)
	}
	if v.Plans.Total != 2 || v.Plans.Grouped != 1 || v.Plans.Completed != 1 || v.Plans.TotalSourceMembers != 4 || v.Plans.LinkedSourceMembers != 3 || v.Plans.UnresolvedSourceMembers != 1 || v.Plans.DistinctLinkedAssets != 1 || v.Plans.UnresolvedPlans != 1 {
		t.Fatal("source member and unique physical asset coverage mixed", v.Plans)
	}
	if len(v.Plans.Stages) != 9 || v.Plans.Stages[0].Stage != "UNKNOWN" || v.Plans.Stages[0].Count != 1 || v.Plans.Stages[8].Count != 1 {
		t.Fatal("unknown and eight explicit stages were not retained", v.Plans.Stages)
	}
	if v.Items[0].Category != "overdue" || v.Items[4].Category != "unknown" || v.Items[4].HasCalibration || v.Items[4].Source != "" || v.Items[4].DueText != assets[4].SourceScheduleText {
		t.Fatal("ordered item evidence or missing-history distinction lost", v.Items)
	}
}

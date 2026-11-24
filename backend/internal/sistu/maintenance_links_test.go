package sistu

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRecalibrationMemberAssetLinksKeepSourceAndHashSemantics(t *testing.T) {
	asset := "11111111-1111-4111-8111-111111111111"
	v := maintenanceData{Name: "Two source functions", Year: 2026, DueYear: 2026, State: "PLANNED", CostKind: "UNKNOWN", Source: "Literal workbook row", Recalibration: &recalibrationDetails{Members: []recalibrationMember{{Name: "Source function A", Serial: "Same physical device", AssetID: asset}, {Name: "Source function B", Serial: "Same physical device", AssetID: asset}}}}
	if err := v.validate("RECALIBRATION_PLAN"); err != nil {
		t.Fatal("one physical asset may serve several literal member functions", err)
	}
	before := maintenanceBusinessHash(v)
	copy := v
	details := *v.Recalibration
	details.Members = append([]recalibrationMember(nil), details.Members...)
	details.Members[1].AssetID = ""
	copy.Recalibration = &details
	if maintenanceBusinessHash(copy) == before {
		t.Fatal("a reviewed mapping change must change the version content hash")
	}
	v.AssetID = asset
	if err := v.validate("RECALIBRATION_PLAN"); err == nil {
		t.Fatal("group plan cannot also claim one top-level asset")
	}
	v.AssetID = ""
	v.Recalibration.Members[0].AssetID = "not-a-uuid"
	if err := v.validate("RECALIBRATION_PLAN"); err == nil {
		t.Fatal("invalid member asset identity accepted")
	}
}

func TestOmittedMemberLinksPreserveOnlyUnchangedLiteralRows(t *testing.T) {
	asset := "11111111-1111-4111-8111-111111111111"
	old := maintenanceData{Recalibration: &recalibrationDetails{Members: []recalibrationMember{{Name: "Function A", Serial: "01", AssetID: asset}, {Name: "Function B", Serial: "02", AssetID: asset}}}}
	decode := func(members string) maintenanceData {
		t.Helper()
		var next maintenanceData
		if err := json.Unmarshal([]byte(`{"recalibration":{"members":`+members+`}}`), &next); err != nil {
			t.Fatal(err)
		}
		return next
	}
	next, err := preserveOmittedMemberLinks(old, decode(`[{"name":"Function A","serial":"01"},{"name":"Function B","serial":"02"}]`))
	if err != nil || next.Recalibration.Members[0].AssetID != asset || next.Recalibration.Members[1].AssetID != asset {
		t.Fatal("same literal source lost existing manual mappings", next, err)
	}
	if old.Recalibration.Members[0].AssetID != asset {
		t.Fatal("preservation mutated immutable prior evidence")
	}
	for _, rows := range []string{
		`[{"name":"Function B","serial":"02"},{"name":"Function A","serial":"01"}]`,
		`[{"name":"Different source row","serial":"01"},{"name":"Function B","serial":"02"}]`,
		`[{"name":"Function A","serial":"01"}]`,
	} {
		if _, err := preserveOmittedMemberLinks(old, decode(rows)); err == nil {
			t.Fatal("changed/reordered rows silently inherited or dropped mappings", rows)
		}
	}
	cleared, err := preserveOmittedMemberLinks(old, decode(`[{"name":"Function A","serial":"01","assetId":""},{"name":"Function B","serial":"02"}]`))
	if err != nil || cleared.Recalibration.Members[0].AssetID != "" || cleared.Recalibration.Members[1].AssetID != asset {
		t.Fatal("explicit unlink was ignored or affected another member", cleared, err)
	}
	if err := json.Unmarshal([]byte(`{"name":"A","assetId":"","invented":true}`), new(recalibrationMember)); err == nil {
		t.Fatal("member decoding weakened the existing strict API contract")
	}
	encoded, _ := json.Marshal(cleared)
	if strings.Contains(string(encoded), "assetIDSpecified") {
		t.Fatal("request parsing metadata leaked into stored source JSON")
	}
	omitted := decode(`[{"name":"Function A","serial":"01"},{"name":"Function B","serial":"02"}]`)
	explicit := decode(`[{"name":"Function A","serial":"01","assetId":""},{"name":"Function B","serial":"02"}]`)
	if requestHash("same-request", omitted) == requestHash("same-request", explicit) {
		t.Fatal("idempotency cannot treat preserve and explicit unlink as the same request")
	}
}

func TestCalendarSourceAppendRetainsOnlyIdenticalLiteralSlot(t *testing.T) {
	original := maintenanceData{Name: "Function A", Year: 2026, DueYear: 2026, State: "PLANNED", CostKind: "UNKNOWN", SourceChecksum: strings.Repeat("a", 64), SourceSheet: recalibrationCalendarSheet, SourceRow: 5,
		Recalibration: &recalibrationDetails{Members: []recalibrationMember{{Name: "Function A", Serial: "01"}, {Name: "Function B", Serial: "02"}}, Source: &recalibrationSource{Workbook: "source.xlsx", Cell: "H5", Range: "H5:H6", Status: "Rencana", Fill: "FF0000"}}}
	copy := func() maintenanceData {
		raw, _ := json.Marshal(original)
		var value maintenanceData
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		value.SourceChecksum = strings.Repeat("b", 64)
		return value
	}
	if !unchangedCalendarSource(copy(), original) {
		t.Fatal("an unchanged literal slot must survive a different whole-file checksum")
	}
	for _, change := range []func(*maintenanceData){
		func(v *maintenanceData) {
			v.Recalibration.Members[0], v.Recalibration.Members[1] = v.Recalibration.Members[1], v.Recalibration.Members[0]
		},
		func(v *maintenanceData) { v.Recalibration.Members[1].Serial = "Changed source" },
		func(v *maintenanceData) { v.Recalibration.Source.Range = "H5:H7" },
		func(v *maintenanceData) { v.Recalibration.Source.Cell = "H7"; v.SourceRow = 7 },
		func(v *maintenanceData) { v.Recalibration.Source.Value = "0" },
		func(v *maintenanceData) { v.DueYear, v.Year = 2027, 2027 },
	} {
		changed := copy()
		change(&changed)
		if unchangedCalendarSource(changed, original) {
			t.Fatal("changed or reordered literal source was treated as an append", changed)
		}
	}
}

package sistu

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExternalCalibrationUnknownChronologyAndStages(t *testing.T) {
	for _, stage := range externalCalibrationStages {
		workflow := externalCalibration{Stage: stage}
		if err := workflow.validate(); err != nil {
			t.Fatal(stage, err)
		}
		if workflow.Dates != (externalCalibrationDates{}) {
			t.Fatal("stage selection invented dates")
		}
	}
	for _, stage := range []string{"IN_PROGRESS", "COMPLETED", "EXTERNAL", "RECEIVED", "planning"} {
		if err := (&externalCalibration{Stage: stage}).validate(); err == nil {
			t.Fatal("invented process stage accepted", stage)
		}
	}
	reset := externalCalibration{}
	if err := reset.validate(); err != nil || reset.Stage != "UNKNOWN" {
		t.Fatal("explicit reset did not remain unknown", reset, err)
	}
	for _, dates := range []externalCalibrationDates{
		{Planning: "2026-02-30"}, {Quotation: "2026-2-01"}, {ReceivedLab: "1899-12-31"},
		{Planning: "2026-11-25", ReceivedLab: "2026-11-24"},
		{CalibrationComplete: "2026-11-25", CertificateIssued: "2026-11-24"},
	} {
		if err := (&externalCalibration{Stage: "UNKNOWN", Dates: dates}).validate(); err == nil {
			t.Fatal("invalid/reversed known dates accepted", dates)
		}
	}
	sparse := externalCalibration{Stage: "UNKNOWN", Dates: externalCalibrationDates{Quotation: "2026-11-24", ReceivedLab: "2026-11-25"}}
	if err := sparse.validate(); err != nil || sparse.Stage != "UNKNOWN" || sparse.Dates.Calibration != "" {
		t.Fatal("sparse known dates inferred missing stage/date", sparse, err)
	}
	sameDay := externalCalibration{Stage: "RECEIVED_LAB", Dates: externalCalibrationDates{Planning: "2026-11-25", Quotation: "2026-11-25", OutboundShipping: "2026-11-25", Calibration: "2026-11-25", CalibrationComplete: "2026-11-25", CertificateIssued: "2026-11-25", ReturnShipping: "2026-11-25", ReceivedLab: "2026-11-25"}}
	if err := sameDay.validate(); err != nil {
		t.Fatal("same calendar day must be allowed", err)
	}
}

func TestExternalCalibrationCostsNeverMixEstimatesOrUnknowns(t *testing.T) {
	zero, max, tooMuch, negative := int64(0), int64(1000000000000000), int64(1000000000000001), int64(-1)
	for _, invalid := range []*int64{&tooMuch, &negative} {
		if err := (&externalCalibration{Costs: externalCalibrationCosts{Quotation: invalid}}).validate(); err == nil {
			t.Fatal("invalid integer cost accepted")
		}
	}
	unknown := externalCalibrationCosts{Estimate: &max, Quotation: &max}
	if totals := unknown.totals(); totals.Shipping != nil || totals.Actual != nil {
		t.Fatal("estimate/quotation became actual cost", totals)
	}
	shippingKnown := externalCalibrationCosts{OutboundShipping: &zero, ReturnShipping: &max}
	if totals := shippingKnown.totals(); totals.Shipping == nil || *totals.Shipping != max || totals.Actual != nil {
		t.Fatal("partial cost total semantics lost", totals)
	}
	allKnown := externalCalibrationCosts{Estimate: &max, Quotation: &max, Calibration: &max, OutboundShipping: &max, ReturnShipping: &max}
	if err := (&externalCalibration{Costs: allKnown}).validate(); err != nil {
		t.Fatal(err)
	}
	if totals := allKnown.totals(); totals.Actual == nil || *totals.Actual != 3*max || *totals.Shipping != 2*max {
		t.Fatal("actual totals included estimate/quote or overflowed safe integer", totals)
	}
	if totals := (externalCalibrationCosts{Calibration: &zero, OutboundShipping: &zero, ReturnShipping: &zero}).totals(); totals.Actual == nil || *totals.Actual != 0 {
		t.Fatal("explicit zeros became unknown", totals)
	}
	for _, raw := range []string{`{"costs":{"calibration":1.5}}`, `{"costs":{"estimate":9223372036854775808}}`, `{"costs":{"quotation":"100"}}`} {
		if err := json.Unmarshal([]byte(raw), new(externalCalibration)); err == nil {
			t.Fatal("noninteger/overflow cost decoded", raw)
		}
	}
}

func TestOptionalExternalWorkflowPreservesLegacyHashAndSourceValues(t *testing.T) {
	amount := int64(100958000)
	legacy := maintenanceData{Name: "Molbloc source", Year: 2026, State: "REPORTED", CostKind: "UNKNOWN", CostRupiah: &amount, Provider: "KRISS KOREA", Source: "Literal workbook source"}
	originalHash := maintenanceBusinessHash(legacy)
	raw, _ := json.Marshal(legacy)
	if strings.Contains(string(raw), "externalCalibration") {
		t.Fatal("legacy JSON acquired a process envelope")
	}
	var roundTrip maintenanceData
	if err := json.Unmarshal(raw, &roundTrip); err != nil || maintenanceBusinessHash(roundTrip) != originalHash {
		t.Fatal("legacy hash/shape drift", err)
	}
	legacy.ExternalCalibration = &externalCalibration{Stage: "PLANNING"}
	if err := legacy.validate("RECALIBRATION_PLAN"); err != nil {
		t.Fatal(err)
	}
	if legacy.State != "REPORTED" || legacy.CostKind != "UNKNOWN" || *legacy.CostRupiah != amount || legacy.At != "" {
		t.Fatal("process changed historical source facts", legacy)
	}
	if maintenanceBusinessHash(legacy) == originalHash {
		t.Fatal("explicit process update missing from audited content hash")
	}
	if err := legacy.validate("MAINTENANCE"); err == nil {
		t.Fatal("process accepted on unrelated maintenance kind")
	}
	legacy.ExternalCalibration = nil
	if maintenanceBusinessHash(legacy) != originalHash {
		t.Fatal("unset optional envelope changed legacy business hash")
	}
	input := CalibrationInput{}
	encoded, _ := json.Marshal(input)
	if strings.Contains(string(encoded), "calibrationType") {
		t.Fatal("omitted type changed legacy calibration request hash shape")
	}
}

func TestExternalCalibrationProofsAndExportSemantics(t *testing.T) {
	id := "11111111-1111-4111-8111-111111111111"
	proof := externalCalibrationProof{Purpose: "CERTIFICATE", DocumentVersionID: id}
	for _, invalid := range []externalCalibration{
		{Proofs: []externalCalibrationProof{proof, proof}},
		{Proofs: []externalCalibrationProof{{Purpose: "APPROVED", DocumentVersionID: id}}},
		{Proofs: []externalCalibrationProof{{Purpose: "QUOTATION", DocumentVersionID: "invented"}}},
	} {
		if err := invalid.validate(); err == nil {
			t.Fatal("invalid/duplicate proof accepted", invalid)
		}
	}
	valid := externalCalibration{Proofs: []externalCalibrationProof{proof, {Purpose: "QUOTATION", DocumentVersionID: id}}}
	if err := valid.validate(); err != nil {
		t.Fatal("a document may have separately explicit purposes", err)
	}
	zero := int64(0)
	row := externalCalibrationExport(maintenanceData{ExternalCalibration: &externalCalibration{Stage: "UNKNOWN", Costs: externalCalibrationCosts{Estimate: &zero, OutboundShipping: &zero, ReturnShipping: &zero}}})
	if len(row) != len(externalCalibrationExportHeaders) || row[0] != "UNKNOWN" || row[9] != "0" || row[10] != "" || row[14] != "0" || row[15] != "" {
		t.Fatal("export collapsed zero/unknown or used incomplete actual total", row)
	}
	unknown := externalCalibrationExport(maintenanceData{})
	if unknown[0] != "UNKNOWN" || strings.Join(unknown[1:], "") != "" {
		t.Fatal("historical export inferred process data", unknown)
	}
}

func TestActualCalibrationTypesAreExplicit(t *testing.T) {
	for _, kind := range []string{"", "UNKNOWN", "INTERNAL", "EXTERNAL"} {
		input := CalibrationInput{Common: Common{LaboratoryID: "11111111-1111-4111-8111-111111111111", RequestID: "22222222-2222-4222-8222-222222222222"}, CalibrationType: kind, CalibratedYear: 2026, Source: "Explicit PIC source"}
		if err := input.validate(); err != nil {
			t.Fatal(kind, err)
		}
	}
	if err := (CalibrationInput{CalibrationType: "SPARTA"}).validate(); err == nil {
		t.Fatal("source text inferred an unsupported calibration type")
	}
}

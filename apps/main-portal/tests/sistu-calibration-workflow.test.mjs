import test from "node:test";
import assert from "node:assert/strict";
import { calibrationTypes, emptyExternalCalibration, externalCalibrationStageLabel, externalCalibrationStages, externalCalibrationTotals, externalCalibrationValue } from "../src/lib/sistu-calibration-workflow.ts";

test("actual calibration types distinguish explicit internal/external from historical unknown", () => {
  assert.deepEqual(Object.keys(calibrationTypes), ["UNKNOWN", "INTERNAL", "EXTERNAL"]);
  assert.equal(calibrationTypes.UNKNOWN, "Belum diketahui");
});

test("external recalibration retains eight distinct stages and does not infer progress from dates", () => {
  assert.deepEqual(externalCalibrationStages.map(stage => stage.code), ["PLANNING", "QUOTATION", "OUTBOUND_SHIPPING", "CALIBRATION", "CALIBRATION_COMPLETE", "CERTIFICATE_ISSUED", "RETURN_SHIPPING", "RECEIVED_LAB"]);
  const unknown = externalCalibrationValue();
  assert.equal(unknown.stage, "UNKNOWN");
  assert.ok(Object.values(unknown.dates).every(value => value === ""));
  assert.ok(Object.values(unknown.costs).every(value => value === null));
  const historical = { ...emptyExternalCalibration(), dates: { ...unknown.dates, receivedLab: "2026-11-25" } };
  assert.equal(externalCalibrationValue(historical).stage, "UNKNOWN");
  assert.equal(externalCalibrationStageLabel(undefined), "Tahap belum diketahui");
  assert.equal(externalCalibrationStageLabel("RETURN_SHIPPING"), "Pengiriman kembali");
});

test("actual totals require every actual operand and never add estimate or quotation", () => {
  assert.deepEqual(externalCalibrationTotals({}), { shipping: null, actual: null });
  assert.deepEqual(externalCalibrationTotals({ calibration: 5000000, outboundShipping: 0, returnShipping: null }), { shipping: null, actual: null });
  assert.deepEqual(externalCalibrationTotals({ estimate: 999999999, quotation: 888888888, calibration: 5000000, outboundShipping: 250000, returnShipping: 0 }), { shipping: 250000, actual: 5250000 });
  assert.deepEqual(externalCalibrationTotals({ estimate: 100, quotation: 100, calibration: null, outboundShipping: 0, returnShipping: 0 }), { shipping: 0, actual: null });
  assert.deepEqual(externalCalibrationTotals({ calibration: 0, outboundShipping: 0, returnShipping: 0 }), { shipping: 0, actual: 0 });
});

test("new workflow defaults cannot mutate the source data or a prior workflow value", () => {
  const source = { name: "Molbloc-L literal", state: "REPORTED", costKind: "UNKNOWN", costRupiah: 100958000,
    recalibration: { source: { cell: "G23", status: "Realisasi", formula: "=SUM(G23:H23)" }, members: [{ name: "Fungsi 1", assetId: "asset-a", serial: "SOURCE-001" }] } };
  const before = JSON.stringify(source);
  const initial = emptyExternalCalibration();
  const next = externalCalibrationValue(initial);
  next.costs.calibration = 0; next.dates.planning = "2026-11-25";
  assert.equal(initial.costs.calibration, null);
  assert.equal(initial.dates.planning, "");
  assert.equal(JSON.stringify(source), before);
  assert.equal(Object.hasOwn(source, "externalCalibration"), false);
});

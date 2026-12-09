import assert from "node:assert/strict";
import test from "node:test";
import { annualRecalibrationCosts, recalibrationBarWidth, recalibrationCostLabel } from "../src/lib/recalibration-costs.ts";

const plan = (id, patch = {}) => ({ id, laboratoryId: "mass", labName: "Massa", name: "Standar", specification: "", provider: "", actualAt: "", state: "REPORTED", costKind: "ESTIMATE", costRupiah: null, dueAt: "", dueYear: 2026, members: [], ...patch });

test("source realization survives partially populated process costs without cross-basis addition", () => {
  const items = [plan("shared", { costKind: "REALIZATION", costRupiah: 50_000_000, actualCosts: { calibration: null, outboundShipping: 1_000_000, returnShipping: null } })];
  const source = annualRecalibrationCosts(items, 2026, "REALIZATION")[0];
  const process = annualRecalibrationCosts(items, 2026, "PROCESS")[0];
  assert.equal(source.amount, 50_000_000n);
  assert.equal(process.amount, 1_000_000n);
  assert.equal(process.partial, 1);
  assert.equal(process.complete, 0);
  assert.equal(annualRecalibrationCosts(items, 2026, "ESTIMATE")[0].amount, null);
});

test("a multi-equipment plan contributes once and remains in its schedule year", () => {
  const items = [plan("group", { costRupiah: 42_000, members: [{ name: "A" }, { name: "B" }, { name: "C" }] }), plan("next", { dueAt: "2027-01-02", dueYear: 2026, costRupiah: 99_000 }), plan("unknown", { dueYear: 0, costRupiah: 8_000 })];
  assert.equal(annualRecalibrationCosts(items, 2026, "ESTIMATE")[0].amount, 42_000n);
  assert.equal(annualRecalibrationCosts(items, 2026, "ESTIMATE")[0].count, 1);
  assert.equal(annualRecalibrationCosts(items, 2027, "ESTIMATE")[0].amount, 99_000n);
  assert.equal(annualRecalibrationCosts(items, 0, "ESTIMATE")[0].amount, 8_000n);
});

test("explicit zero, absent values, complete actuals and partial actuals remain distinct", () => {
  const items = [plan("zero", { actualCosts: { calibration: 0, outboundShipping: 0, returnShipping: 0 } }), plan("none"), plan("partial", { actualCosts: { calibration: 12, outboundShipping: null, returnShipping: null } })];
  const group = annualRecalibrationCosts(items, 2026, "PROCESS")[0];
  assert.deepEqual([group.amount, group.known, group.count, group.complete, group.partial], [12n, 2, 3, 1, 1]);
  assert.equal(annualRecalibrationCosts([items[0]], 2026, "PROCESS")[0].amount, 0n);
  assert.equal(annualRecalibrationCosts([items[1]], 2026, "PROCESS")[0].amount, null);
  assert.equal(recalibrationCostLabel(null), "Belum tercatat");
  assert.match(recalibrationCostLabel(0n), /Rp\s*0/);
  assert.equal(recalibrationBarWidth(0n, 0n), 0);
});

test("labels and comparisons keep exact rupiah totals beyond Number safe sum", () => {
  const items = Array.from({ length: 10 }, (_, index) => plan("high-" + index, { costRupiah: 1_000_000_000_000_000 }));
  const total = annualRecalibrationCosts(items, 2026, "ESTIMATE")[0].amount;
  assert.equal(total, 10_000_000_000_000_000n);
  assert.match(recalibrationCostLabel(total), /10\.000\.000\.000\.000\.000/);
  assert.equal(recalibrationBarWidth(total, total), 100);
});

test("unknown cost classification is never promoted from a legacy realization status", () => {
  const items = [plan("legacy", { state: "REALIZATION_REPORTED", costKind: "UNKNOWN", costRupiah: 17_000 })];
  for (const basis of ["REALIZATION", "ESTIMATE", "PROCESS"]) assert.equal(annualRecalibrationCosts(items, 2026, basis)[0].amount, null);
  assert.deepEqual(annualRecalibrationCosts([], 2026, "REALIZATION"), []);
});

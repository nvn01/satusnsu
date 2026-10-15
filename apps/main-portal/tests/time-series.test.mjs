import test from "node:test";
import assert from "node:assert/strict";
import { coveredMonthlyValues, lineAxis, lineSegments, lineValueLabelIndices } from "../src/lib/time-series.ts";

test("annual lines retain real gaps and two-period comparisons do not invent observations", () => {
  const axis = lineAxis(["2020", "2022", "2026"], 360, 13);
  assert.deepEqual(axis.positions, [0, 1 / 3, 1]);
  assert.deepEqual(axis.ticks.map(tick => tick.label), ["2020", "2022", "2026"]);
  assert.deepEqual(lineAxis(["2025", "2026"], 300, 13).positions, [0, 1]);
  assert.deepEqual(lineAxis(["2026"], 300, 13).positions, [.5]);
});

test("dense monthly histories retain years and both endpoints without label collisions", () => {
  const dates = Array.from({ length: 81 }, (_, i) => `${2020 + Math.floor(i / 12)}-${String(i % 12 + 1).padStart(2, "0")}`);
  const axis = lineAxis(dates, 300, 13);
  assert.equal(axis.ticks[0].label, "Jan\n2020");
  assert.equal(axis.ticks.at(-1).label, "Sep\n2026");
  assert.equal(axis.ticks.at(-1).index, 80);
  assert.ok(axis.ticks.length <= 7);
  for (let i = 1; i < axis.ticks.length; i++) {
    const previous = axis.positions[axis.ticks[i - 1].index] * 300;
    const current = axis.positions[axis.ticks[i].index] * 300;
    assert.ok(current - previous >= 4 * 13 * .58 + 14);
  }
});

test("calendar months and numeric/Roman quarters keep their original period identity", () => {
  const axis = lineAxis(["JANUARI", "FEBRUARI", "MARET", "APRIL", "MEI", "JUNI", "JULI", "AGUSTUS", "SEPTEMBER", "OKTOBER", "NOVEMBER", "DESEMBER"], 260, 13);
  assert.equal(axis.ticks[0].label, "Jan");
  assert.equal(axis.ticks.at(-1).label, "Des");
  assert.ok(axis.ticks.length < 12);
  assert.deepEqual(lineAxis(["TW I", "TW II", "TW III", "TW IV"], 400, 13).positions, [0, 1 / 3, 2 / 3, 1]);
  assert.deepEqual(lineAxis(["TW 1", "TW 4"], 400, 13).positions, [0, 1]);
});

test("missing data breaks the line and observed zero remains a plotted point", () => {
  const values = [8, 0, null, 4, 5, null, 1];
  assert.deepEqual(lineSegments(values), [[0, 1], [3, 4], [6]]);
  assert.deepEqual(values, [8, 0, null, 4, 5, null, 1]);
  assert.deepEqual(lineSegments([null, null]), []);
});

test("monthly source cutoff preserves quiet months and never hides a positive observation", () => {
  const values = [8, 0, 4, 0, 0, 2, 0, 0, 0, 0, 1, 0];
  const visible = coveredMonthlyValues(values, "2026-09-18T08:59:43Z", 2026);
  assert.deepEqual(visible, [8, 0, 4, 0, 0, 2, 0, 0, 0, null, 1, null]);
  assert.equal(visible.reduce((sum, value) => sum + (value ?? 0), 0), values.reduce((sum, value) => sum + value, 0));
  assert.equal(values[9], 0);
  assert.deepEqual(coveredMonthlyValues([0, 0, 1, 0], "2025-09-18", 2026), [null, null, 1, null]);
  assert.deepEqual(coveredMonthlyValues([0, 0, 1, 0], "2027-01-05", 2026), [0, 0, 1, 0]);
});

test("unknown cutoff falls back to the last observed month without inventing later zeros", () => {
  assert.deepEqual(coveredMonthlyValues([0, 2, 0, 0], null, 2026), [0, 2, null, null]);
  assert.deepEqual(coveredMonthlyValues([0, 0], null, 2026), [null, null]);
});

test("compact annual charts keep legible value labels while desktop and two-point charts retain direct values", () => {
  const labels = ["52", "749", "969", "1.183", "1.286", "1.306", "971"];
  const positions = lineAxis(["2020", "2021", "2022", "2023", "2024", "2025", "2026"], 600, 13).positions;
  assert.deepEqual(lineValueLabelIndices(labels, positions, 188, 13), [6]);
  assert.deepEqual(lineValueLabelIndices(labels, positions, 480, 13), [0, 1, 2, 3, 4, 5, 6]);
  assert.deepEqual(lineValueLabelIndices(["8", "4"], [0, 1], 118, 13), [0, 1]);
  assert.deepEqual(lineValueLabelIndices(["0", null, "4", null], [0, 1 / 3, 2 / 3, 1], 220, 13), [0, 2]);
  assert.deepEqual(lineValueLabelIndices([null, null], [0, 1], 220, 13), []);
  assert.deepEqual(labels, ["52", "749", "969", "1.183", "1.286", "1.306", "971"]);
});

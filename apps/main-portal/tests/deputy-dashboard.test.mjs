import test from "node:test";
import assert from "node:assert/strict";
import { deputySingleYear, deputyMonthlySeries } from "../src/lib/deputy-dashboard.ts";

test("Deputy dashboard accepts one year and resets obsolete multiple-year bookmarks", () => {
  assert.equal(deputySingleYear(), "2026");
  assert.equal(deputySingleYear("2025"), "2025");
  assert.equal(deputySingleYear("0"), "0");
  assert.equal(deputySingleYear("2023,2026"), "2026");
  assert.equal(deputySingleYear("invalid"), "2026");
});

test("restored monthly directorate lines retain scope and partial-source gaps", () => {
  const rows = Array.from({length: 12}, (_, i) => ({year: i + 1, mrb: i, tk: i * 2, unmapped: 0, total: i * 3}));
  const current = deputyMonthlySeries(rows, "2026-09-18", "2026", "");
  assert.deepEqual(current.map(row => row.label), ["MRB", "TK"]);
  assert.equal(current[0].values[0], 0);
  assert.equal(current[0].values[8], 8);
  assert.equal(current[0].values[9], null);
  assert.deepEqual(deputyMonthlySeries(rows, "2026-09-18", "2025", "tk").map(row => row.label), ["TK"]);
  assert.equal(deputyMonthlySeries(rows, "2026-09-18", "2025", "mrb")[0].values[11], 11);
  assert.equal(deputyMonthlySeries(rows, "2026-09-18", "0", "mrb")[0].values[11], 11);
  assert.ok(deputyMonthlySeries(rows, "", "2026", "mrb")[0].values.every(value => value === null));
});

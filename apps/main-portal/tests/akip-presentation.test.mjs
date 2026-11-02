import test from "node:test";
import assert from "node:assert/strict";
import { akipIndicatorCoverage, akipPeriodLabel } from "../src/lib/akip-presentation.ts";

test("monthly observations do not multiply indicator definitions or merge directorates", () => {
  const rows = [];
  for (const [scope, count] of [["MRB", 6], ["TK", 6], ["SNSU", 5]]) {
    for (const period of ["2026-09", "2026-10"]) {
      for (let index = 1; index <= count; index += 1) rows.push(Object.freeze({ scope, year: 2026, period, code: `IKU-${index}`, validationState: "DRAFT" }));
    }
  }
  assert.deepEqual(akipIndicatorCoverage(Object.freeze(rows)), { indicators: 17, records: 34, periods: ["2026-09", "2026-10"], unpublished: 34, uncodedRecords: 0 });
  assert.deepEqual(akipIndicatorCoverage(rows.filter(row => row.scope === "MRB")), { indicators: 6, records: 12, periods: ["2026-09", "2026-10"], unpublished: 12, uncodedRecords: 0 });
});

test("uncoded records stay explicit instead of fabricating or merging definitions", () => {
  const rows = [
    { scope: "MRB", year: 2026, period: "", code: "", validationState: "DRAFT" },
    { scope: "MRB", year: 2026, period: "2026-09", code: " ", validationState: "VERIFIED" },
    { scope: "MRB", year: 2026, period: "2026-09", code: "IKU-1", validationState: "PUBLISHED" },
    { scope: "MRB", year: 2027, period: "2027-09", code: "IKU-1", validationState: "DRAFT" },
  ];
  assert.deepEqual(akipIndicatorCoverage(rows), { indicators: 2, records: 4, periods: ["2026", "2026-09", "2027-09"], unpublished: 3, uncodedRecords: 2 });
  assert.deepEqual(akipIndicatorCoverage([]), { indicators: 0, records: 0, periods: [], unpublished: 0, uncodedRecords: 0 });
});

test("source periods have readable labels while annual and invalid periods stay distinct", () => {
  assert.equal(akipPeriodLabel("2026-10", 2026), "Oktober 2026");
  assert.equal(akipPeriodLabel("", 2026), "Tahunan 2026");
  assert.equal(akipPeriodLabel("2026", 2026), "Tahunan 2026");
  assert.equal(akipPeriodLabel("2026-00", 2026), "2026-00");
  assert.equal(akipPeriodLabel("2026-13", 2026), "2026-13");
  assert.equal(akipPeriodLabel("belum diketahui", 2026), "belum diketahui");
});

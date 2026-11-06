import test from "node:test";
import assert from "node:assert/strict";
import { akipIndicatorCoverage, akipPeriodLabel } from "../src/lib/akip-presentation.ts";
import { akipHasPublishedValue, akipPublicationInsight } from "../src/lib/akip-overview.ts";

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

test("publication insight preserves official zero and prior publication beneath a newer draft", () => {
  const row = { id: "published-zero", code: "IKU-1", scope: "MRB", year: 2026, period: "2026-10", unit: "%", value: 0, target: 90, textValue: "", achievement: 0, validationState: "DRAFT", sourceCutoff: "2026-10-31", reportedValue: 99 };
  const draft = { ...row, id: "draft-only", code: "IKU-2", value: null, achievement: null, sourceCutoff: null };
  const text = { ...row, id: "published-text", code: "IKU-3", value: null, textValue: "A", target: null, achievement: null, sourceCutoff: "invalid" };
  const insight = akipPublicationInsight(Object.freeze([Object.freeze(row), Object.freeze(draft), Object.freeze(text)]));
  assert.equal(akipHasPublishedValue(row), true);
  assert.equal(akipHasPublishedValue(draft), false);
  assert.equal(insight.records, 3);
  assert.equal(insight.withValue, 2);
  assert.equal(insight.withoutValue, 1);
  assert.equal(insight.withCutoff, 1);
  assert.equal(insight.withAchievement, 1);
  assert.equal(insight.preview[0].value, 0);
  assert.equal(insight.preview[0].validationState, "DRAFT");
});

test("publication preview keeps each organization, period and unit independent", () => {
  const rows = [
    { id: "mrb-sep", code: "IKU-1", scope: "MRB", year: 2026, period: "2026-09", unit: "%", value: 80, achievement: 80, sourceCutoff: null },
    { id: "mrb-oct", code: "IKU-1", scope: "MRB", year: 2026, period: "2026-10", unit: "%", value: 90, achievement: 90, sourceCutoff: "2026-10-31" },
    { id: "tk-oct", code: "IKU-1", scope: "TK", year: 2026, period: "2026-10", unit: "dokumen", value: 7, achievement: null, sourceCutoff: null },
  ];
  const insight = akipPublicationInsight(rows);
  assert.deepEqual(insight.preview.map(row => [row.id, row.value, row.unit]), [["mrb-oct", 90, "%"], ["mrb-sep", 80, "%"], ["tk-oct", 7, "dokumen"]]);
  assert.equal(insight.withValue, 3);
  assert.equal(insight.withCutoff, 1);
  assert.deepEqual(akipPublicationInsight([]).preview, []);
  assert.equal(akipHasPublishedValue({ value: NaN, textValue: " " }), false);
});

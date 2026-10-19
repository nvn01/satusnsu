import assert from "node:assert/strict";
import { test } from "node:test";
import { budgetAxis, budgetDetailHref, budgetFocus, budgetMoney, budgetOutputFocus, budgetOutputSummary, budgetPercent, budgetReportedPercent, budgetRoUsageEstimate, budgetSignedMoney, budgetVisibleYears, readBudgetFilters } from "../src/lib/budget-insights.ts";

test("PNBP chart follows the selected year, while all-years preserves the source rows", () => {
  const years = [{ year: "2025", usage: 1851379475 }, { year: "2026", usage: null }];
  assert.deepEqual(budgetVisibleYears(years, "2026"), [years[1]]);
  assert.deepEqual(budgetVisibleYears(years, "2023"), []);
  assert.deepEqual(budgetVisibleYears(years, "0"), years);
  assert.notEqual(budgetVisibleYears(years, "0"), years);
});

test("PNBP estimate uses only matching 2026 RO1/RO2 and never replaces reported usage", () => {
  // Actual API keeps cell lineage even when the imported value is NULL.
  const annual = { year: "2026", pagu: 1968127000, usage: null, pairState: "missing", paguSources: [{ id: "21591:budget:E", sourceId: "21591", sheet: "Rekap PNBP", row: "11", cell: "E11", value: 1968127000 }], usageSources: [{ id: "21591:budget:F", sourceId: "21591", sheet: "Rekap PNBP", row: "11", cell: "F11", value: null }] };
  const rows = [
    { id: "335088", batchId: "snapshot", year: 2026, roNumber: 3, pagu: 4700000000, absorptionPercent: 100 },
    { id: "335087", batchId: "snapshot", year: 2026, roNumber: 2, pagu: 1377689000, absorptionPercent: 72.65 },
    { id: "335086", batchId: "snapshot", year: 2026, roNumber: 1, pagu: 590438000, absorptionPercent: 44.34 },
  ];
  const original = structuredClone({ annual, rows });
  const estimate = budgetRoUsageEstimate(annual, rows);
  assert.equal(Math.round(estimate.usage), 1262691268);
  assert.equal(budgetPercent(estimate.usagePercent), "64,16%");
  assert.deepEqual(estimate.items.map(item => item.sourceId), ["335086", "335087"]);
  assert.deepEqual({ annual, rows }, original);
  assert.equal(budgetRoUsageEstimate({ ...annual, usage: 0, usageSources: [{ id: "known-zero" }] }, rows), null);
  assert.equal(budgetRoUsageEstimate({ ...annual, usageSources: [{ ...annual.usageSources[0], value: 0 }] }, rows), null);
  assert.equal(budgetRoUsageEstimate({ ...annual, usageSources: [annual.usageSources[0], annual.usageSources[0]] }, rows), null);
  assert.equal(budgetRoUsageEstimate({ ...annual, year: "2025" }, rows), null);
  assert.equal(budgetRoUsageEstimate({ ...annual, pagu: annual.pagu + 1 }, rows), null);
  assert.equal(budgetRoUsageEstimate({ ...annual, paguSources: [{}, {}] }, rows), null);
  assert.equal(budgetRoUsageEstimate(annual, rows.slice(0, 2)), null);
  assert.equal(budgetRoUsageEstimate(annual, [...rows, rows[1]]), null);
  for (const value of [null, -1, 101, NaN]) assert.equal(budgetRoUsageEstimate(annual, rows.map(row => row.roNumber === 1 ? { ...row, absorptionPercent: value } : row)), null);
  assert.equal(budgetRoUsageEstimate(annual, rows.map(row => row.roNumber === 1 ? { ...row, year: 2025 } : row)), null);
  assert.equal(budgetRoUsageEstimate(annual, rows.map(row => row.roNumber === 1 ? { ...row, batchId: "other" } : row)), null);
  const zero = budgetRoUsageEstimate(annual, rows.map(row => ({ ...row, absorptionPercent: 0 })));
  assert.equal(zero.usage, 0);
  assert.equal(zero.usagePercent, 0);
});

test("Budget labels preserve unknown, measured zero, precision and negative differences", () => {
  assert.equal(budgetMoney(null), "Belum diisi");
  assert.equal(budgetMoney(0), "Rp 0");
  assert.equal(budgetMoney(1695526915.2640002), "Rp 1.695.526.915");
  assert.equal(budgetSignedMoney(-100), "−Rp 100");
  assert.equal(budgetPercent(98.51908302908), "98,52%");
  assert.equal(budgetPercent(110), "110,00%");
  for (const max of [0, 1, 1968127000, 2500000000]) {
    const ticks = budgetAxis(max);
    assert.equal(ticks[0], 0);
    assert.ok(ticks.at(-1) >= max);
    assert.ok(ticks.length >= 2 && ticks.length <= 6);
  }
});

test("RO snapshot selection never adds different years and does not mutate response ordering", () => {
  const rows = [{ year: 2025, roNumber: 1, pagu: 100 }, { year: 2026, roNumber: 3, pagu: 4700000000 }, { year: 2026, roNumber: 1, pagu: 590438000 }, { year: 2026, roNumber: 2, pagu: 1377689000 }];
  assert.deepEqual(budgetOutputFocus(rows, "0").map(row => row.roNumber), [1, 2, 3]);
  assert.deepEqual(budgetOutputFocus(rows, "2025"), [rows[0]]);
  assert.deepEqual(budgetOutputFocus(rows, "2023"), []);
  assert.deepEqual(rows.map(row => row.roNumber), [1, 3, 1, 2]);
  assert.equal(budgetOutputSummary(rows).total, null);
});

test("RO shares use only the complete same-year pagu, preserve unknown block amounts and ties", () => {
  const rows = [{ year: 2026, roNumber: 1, pagu: 590438000, blocked: 162903000 }, { year: 2026, roNumber: 2, pagu: 1377689000, blocked: 125895000 }, { year: 2026, roNumber: 3, pagu: 4700000000, blocked: null }];
  const summary = budgetOutputSummary(rows);
  assert.equal(summary.total, 6668127000);
  assert.equal(summary.knownBlocked, 2);
  assert.equal(summary.leaders[0].roNumber, 3);
  assert.ok(Math.abs(summary.leaderShare - 70.4845609554) < .00001);
  assert.equal(budgetOutputSummary([{ year: 2026, pagu: null, blocked: 0 }]).total, null);
  assert.equal(budgetOutputSummary([{ year: 2026, pagu: 0, blocked: 0 }]).total, 0);
  assert.equal(budgetOutputSummary([{ year: 2026, pagu: 1 }, { year: 2026, pagu: 1 }]).leaderShare, null);
  assert.equal(budgetOutputSummary([]).total, null);
});

test("reported percentages stay observations, preserving zero versus unknown and source precision", () => {
  assert.equal(budgetReportedPercent(null), "Belum diisi");
  assert.equal(budgetReportedPercent(0), "0%");
  assert.equal(budgetReportedPercent(44.34), "44,34%");
  assert.equal(budgetReportedPercent(67), "67%");
  assert.equal(budgetReportedPercent(96), "96%");
});

test("all-years selects an explicitly dated complete pair without summing budgets", () => {
  const years = [{year:"2023", pairState:"missing", pagu:null}, {year:"2025", pairState:"complete", pagu:1879209000}, {year:"2026", pairState:"missing", pagu:1968127000}];
  assert.equal(budgetFocus({years}, "0"), years[1]);
  assert.equal(budgetFocus({years}, "2026"), years[2]);
  assert.equal(budgetFocus({years}, "2023"), years[0]);
  assert.equal(budgetFocus({years:[]}, "0"), undefined);
  assert.equal(budgetFocus({years:years.filter(row => row.pairState === "missing")}, "0"), undefined);
});

test("Budget mark links preserve cell-series and year while legacy detail links remain valid", () => {
  const page = {section:"financial", slug:"budget", charts:[]};
  const url = new URL(budgetDetailHref(page, "2025", "Penggunaan"), "https://portal.test");
  assert.equal(url.searchParams.get("chart"), "mrb-budget");
  assert.equal(url.searchParams.get("year"), "2025");
  assert.deepEqual(readBudgetFilters(url.searchParams.get("explore")), {Seri:["Penggunaan"]});
  assert.equal(new URL(budgetDetailHref(page,"0"), "https://portal.test").searchParams.has("explore"), false);
  for (const raw of ['null', '[]', '{bad', '{"Seri":["other"]}', '{"Seri":[1]}', '{}'.repeat(5000)]) assert.deepEqual(readBudgetFilters(raw), {});
  assert.deepEqual(readBudgetFilters('{"Seri":["Pagu"],"hidden":["bad"]}'), {Seri:["Pagu"]});
});

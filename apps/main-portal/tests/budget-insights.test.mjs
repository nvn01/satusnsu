import assert from "node:assert/strict";
import { test } from "node:test";
import { budgetAxis, budgetDetailHref, budgetFocus, budgetMoney, budgetPercent, budgetSignedMoney, readBudgetFilters } from "../src/lib/budget-insights.ts";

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

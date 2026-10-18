import assert from "node:assert/strict";
import { test } from "node:test";
import { maintenanceAxis, maintenanceDetailHref, maintenanceMoney, readMaintenanceFilters } from "../src/lib/maintenance-insights.ts";

test("maintenance unknown, explicit zero and exact rupiah stay distinct", () => {
  assert.equal(maintenanceMoney(null), "Belum diisi");
  assert.equal(maintenanceMoney(0), "Rp 0");
  assert.equal(maintenanceMoney(1282499976), "Rp 1.282.499.976");
  for (const max of [0, 1, 10, 573137000, 1282499976]) {
    const ticks = maintenanceAxis(max);
    assert.equal(ticks[0], 0);
    assert.ok(ticks.at(-1) >= max);
    assert.ok(ticks.length >= 2 && ticks.length <= 5);
  }
});

test("investigation links preserve year and source category without accepting arbitrary state", () => {
  const filters = { "Kategori": ["2026 · 9 · GB Comparator 2"], "Status pemeliharaan": ["Status belum diisi"] };
  const href = maintenanceDetailHref({section:"financial",slug:"maintenance",charts:[]}, "2026", filters);
  const query = new URL(href,"https://example.test").searchParams;
  assert.equal(query.get("year"), "2026");
  assert.equal(query.get("chart"), "mrb-maintenance-estimates");
  assert.deepEqual(readMaintenanceFilters(query.get("explore")), filters);
  assert.deepEqual(readMaintenanceFilters('{"q":"hidden","Laboratorium":["Massa, Serpong"]}'), {"Laboratorium":["Massa, Serpong"]});
  for (const bad of ["null", "[]", "{broken", "{}".repeat(5000)]) assert.deepEqual(readMaintenanceFilters(bad), {});
  assert.deepEqual(readMaintenanceFilters('{"Kategori":[1]}'), {});
});

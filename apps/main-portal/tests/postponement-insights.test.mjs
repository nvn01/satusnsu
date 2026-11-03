import assert from "node:assert/strict";
import { test } from "node:test";
import { axisTicks, medianInsight, monthlyInsight, monthTickIndices, personInsight, stageInsight, wrapInsightLabel } from "../src/lib/postponement-insights.ts";

test("findings follow the current cohort and do not invent a unique leader on ties", () => {
  assert.equal(stageInsight({ events: 2, stages: [{ label: "Verifikasi", certain: true, events: 2 }, { label: "Pengukuran", certain: true, events: 0 }] }), "Penanggung jawab tidak diatribusikan");
  assert.equal(stageInsight({ events: 2, stages: [{ label: "A", certain: true, events: 1 }, { label: "B", certain: true, events: 1 }] }), "Penanggung jawab tidak diatribusikan");
  assert.equal(monthlyInsight({ monthly: [{ month: "2026-03", events: 3 }, { month: "2026-04", events: 3 }] }), "2 bulan mencatat puncak 3 pengunduran");
});

test("executor findings remain neutral for one leader and tied counts", () => {
  for (const people of [[{ name: "Ahmad Badrus Soleh", events: 78 }], [{ name: "A", events: 2 }, { name: "B", events: 2 }]]) {
    assert.equal(personInsight(people), "Perubahan target pada penugasan tercatat");
  }
});

test("a year of monthly labels is complete while long timelines retain bounded ticks and endpoints", () => {
  for (const length of [0, 1, 9, 12]) {
    assert.deepEqual(monthTickIndices(length, 240), Array.from({ length }, (_, i) => i));
  }
  for (const width of [240, 600, 1200]) {
    const indices = monthTickIndices(73, width);
    assert.equal(indices[0], 0);
    assert.equal(indices.at(-1), 72);
    assert.ok(indices.length <= 6);
    assert.equal(new Set(indices).size, indices.length);
  }
});

test("monthly findings distinguish years and describe observed counts, never a partial-month decline", () => {
  const monthly = [{ month: "2025-04", events: 9 }, { month: "2026-04", events: 87 }, { month: "2026-09", events: 12 }];
  assert.equal(monthlyInsight({ monthly, lastMonthPartial: true }), "Puncak catatan pada April 2026: 87 pengunduran");
  assert.equal(monthlyInsight({ monthly: monthly.slice(1), lastMonthPartial: true }), "Puncak catatan pada April: 87 pengunduran");
});

test("empty and unidentifiable cohorts have no stale median or stage finding", () => {
  assert.equal(stageInsight({ events: 0, stages: [] }), "Belum ada kejadian pengunduran");
  assert.equal(stageInsight({ events: 3, stages: [{ certain: false, events: 3 }] }), "Penanggung jawab tidak diatribusikan");
  assert.equal(personInsight([]), "Belum ada pelaksana teridentifikasi");
  assert.equal(monthlyInsight({ monthly: [] }), "Belum ada catatan bulanan");
  assert.equal(medianInsight({ medianExtensionDays: null }), "Belum ada selisih target valid");
  assert.equal(medianInsight({ medianExtensionDays: 11.5 }), "Median target mundur 11,5 hari per kejadian");
});

test("count axes start at zero, cover outliers and use integer ticks; wrapping preserves full names", () => {
  for (const maximum of [0, 1, 6, 78, 112, 185, 10000]) {
    const ticks = axisTicks(maximum);
    assert.equal(ticks[0], 0);
    assert.ok(ticks.at(-1) >= maximum);
    assert.ok(ticks.every(Number.isInteger));
  }
  const name = "Hamidatul Husna Matondang";
  assert.equal(wrapInsightLabel(name, 17).join(" "), name);
});

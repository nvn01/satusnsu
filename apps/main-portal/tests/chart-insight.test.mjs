import assert from "node:assert/strict";
import { test } from "node:test";
import { chartInsight, insightFromPlot } from "../src/lib/chart-insight.ts";
const chart = (extra = {}) => ({ title: "Sebaran kegiatan", type: "bar", valueLabel: "kejadian", points: [{ label: "Massa", value: 30 }, { label: "Panjang", value: 10 }], ...extra });

test("share describes the supplied cohort and recomputes for a filtered cohort", () => {
  assert.match(chartInsight(chart()).headline, /Massa.*75%/);
  assert.match(chartInsight(chart({ points: [{ label: "Panjang", value: 10 }] })).headline, /Panjang.*100%/);
});
test("null and empty data never become zero or invented findings", () => {
  assert.equal(chartInsight(chart({ points: [] })), undefined);
  assert.equal(chartInsight(chart({ points: [{ label: "2026", value: 0, missing: true }] })), undefined);
  const result = chartInsight(chart({ points: [{ label: "Massa", value: 0 }, { label: "Bio", value: 0, missing: true }] }));
  assert.match(result.headline, /masih 0/);
  assert.doesNotMatch(result.headline, /NaN|Infinity/);
});
test("ties and a combined remainder do not become a false leader", () => {
  assert.match(chartInsight(chart({ points: [{ label: "Massa", value: 5 }, { label: "Panjang", value: 5 }] })).headline, /sama-sama/);
  const result = chartInsight(chart({ points: [{ label: "Massa", value: 5 }, { label: "Kelompok lain", value: 95, remainder: true }] }));
  assert.match(result.headline, /^Massa.*5%.*ditampilkan/);
});
test("annual series use the latest available year without summing CMC stocks", () => {
  const result = insightFromPlot({ title: "Profil CMC", type: "grouped-column", unit: "CMC", categories: ["Massa", "Panjang"], series: [{ label: "2025", values: [99, 1] }, { label: "2026", values: [8, 2] }] });
  assert.match(result.headline, /80%.*2026/);
  assert.match(result.detail, /total 10 CMC/);
});
test("targets compare paired values and preserve zero realization", () => {
  const result = chartInsight(chart({ currency: true, points: [{ label: "2025", value: 100 }, { label: "2026", value: 200 }], series: [{ label: "Target", values: [100, 200] }, { label: "Capaian", values: [95, 0] }] }));
  assert.match(result.headline, /2026.*0%/);
  assert.match(result.detail, /Rp 0/);
  assert.doesNotMatch(result.headline, /pertumbuhan|penurunan|growth/i);
});
test("IKU counts met targets independently and never averages unlike indicators", () => {
  const result = insightFromPlot({ title: "IKU", type: "bullet", unit: "% target", categories: ["A", "B", "C"], series: [{ label: "2025", values: [100, 75, null] }, { label: "2026", values: [null, null, null] }] });
  assert.match(result.headline, /1 dari 2.*2025/);
  assert.match(result.detail, /1 indikator belum/);
  assert.match(result.action, /2026/);
});
test("percentages are values, never shares of the sum of percentages", () => {
  const result = chartInsight(chart({ percentage: true, points: [{ label: "Massa", value: 99 }, { label: "Panjang", value: 98 }] }));
  assert.match(result.headline, /99%/);
  assert.doesNotMatch(result.headline, /50,3%/);
});
test("deadline findings cannot assert a cause of certificate delay", () => {
  const result = chartInsight(chart({ title: "Tracking perubahan tenggat · Alasan", points: [{ label: "Alasan belum diisi", value: 20 }] }));
  assert.match(result.action, /Tinjau alasan/);
  assert.doesNotMatch(result.headline + result.detail, /menyebabkan|force majeure|Gaya|Torsi/);
});
test("medians cannot be turned into shares of a sum of unrelated durations", () => {
  const result = chartInsight(chart({ valueLabel: "median hari", points: [{ label: "Massa", value: 18 }, { label: "Panjang", value: 12 }] }));
  assert.match(result.headline, /18 median hari/);
  assert.doesNotMatch(result.headline, /60%/);
});
test("partial-year coverage is read from the supplied source note", () => {
  const result = insightFromPlot({ title: "PNBP", type: "grouped-column", unit: "IDR", note: "MRB. Capaian 2026 parsial per 6 Agustus; rumus diperiksa.", categories: ["2026"], series: [{ label: "Target", values: [200] }, { label: "Capaian", values: [100] }] });
  assert.match(result.detail, /Capaian 2026 parsial per 6 Agustus/);
});
test("gender composition uses both series instead of a misleading single-series total", () => {
  const result = chartInsight(chart({ title: "Gender per tim", series: [{ label: "Laki-laki", values: [10, 10] }, { label: "Perempuan", values: [5, 15] }] }));
  assert.match(result.headline, /seimbang/);
  assert.match(result.detail, /40 personel/);
});

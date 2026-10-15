import test from "node:test";
import assert from "node:assert/strict";
import { chartPointSelection } from "../src/lib/chart-selection.ts";

test("single-measure points filter the period without inventing a series from the unit", () => {
  for (const unit of ["program", "entri SNI", "sertifikat", "Jumlah baris"]) {
    assert.deepEqual(chartPointSelection({ seriesGroup: "Seri" }, "2025", unit), { category: "2025" });
    assert.deepEqual(chartPointSelection({}, "2025", unit), { category: "2025" });
  }
});

test("actual budget series retain both year and source series for drill-down", () => {
  const chart = { seriesGroup: "Seri", series: [{ label: "Pagu" }, { label: "Penggunaan" }] };
  assert.deepEqual(chartPointSelection(chart, "2025", "Penggunaan"), { category: "2025", series: "Penggunaan" });
  assert.deepEqual(chartPointSelection(chart, "2026", "Pagu"), { category: "2026", series: "Pagu" });
  assert.deepEqual(chartPointSelection(chart, "2025", "IDR"), { category: "2025" });
  assert.deepEqual(chart.series.map(series => series.label), ["Pagu", "Penggunaan"]);
});

test("display labels without a source series dimension never become facet filters", () => {
  assert.deepEqual(chartPointSelection({ series: [{ label: "Total" }] }, "Jan", "Total"), { category: "Jan" });
  assert.deepEqual(chartPointSelection({ seriesGroup: "Seri", series: [] }, "2025"), { category: "2025" });
});

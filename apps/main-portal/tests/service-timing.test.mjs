import test from "node:test";
import assert from "node:assert/strict";
import { findAnalysisPage, analysisDetailPath, analysisSource, dashboardDestination } from "../src/lib/analysis-pages.ts";
import { directorAnalysisSource, directorDetailPath } from "../src/lib/director-period.ts";
import { analysisCohortContext, customerTypeSupported } from "../src/lib/customer-type.ts";
import { withServiceContext } from "../src/lib/service-subscopes.ts";
import { serviceTimingOptions } from "../src/lib/service-timing.ts";

test("restored TAT duration, target and measurement cards use one canonical order source", () => {
  const page = findAnalysisPage("services", "turnaround-time");
  const options = page.charts.filter(chart => chart.source.metric === "service-timing");
  assert.deepEqual(options.map(chart => chart.id), ["timing-duration", "timing-target", "timing-measurement"]);
  assert.deepEqual(options, serviceTimingOptions);
  assert.deepEqual(options.map(chart => [chart.source.timing, chart.group, chart.source.chartType]), [
    ["duration", "Rentang durasi", "bar"], ["target", "Bidang", "target"], ["measurement", "Bidang", "bar"],
  ]);
  assert.ok(options.every(chart => chart.source.view === "services" && chart.labs && chart.years && !chart.fixedLab));
  assert.equal(page.charts.filter(chart => chart.preview === "postponement-register").length, 1);
  assert.equal(page.charts.filter(chart => chart.id === "standards-delays").length, 1);
});

test("shared dashboard links distinguish target and measurement with the same Bidang grouping", () => {
  for (const option of serviceTimingOptions) {
    const href = new URL(dashboardDestination(option.source, option.group), "https://portal.test");
    assert.equal(href.pathname, "/services/turnaround-time");
    assert.equal(href.searchParams.get("chart"), option.id);
  }
});

test("timing overview and detail requests preserve selected years and supported service scope", () => {
  const page = findAnalysisPage("services", "turnaround-time");
  const context = { subscope: "gaya-torsi", measurement: "torsi", customerType: "internal", executorId: "8", explore: "person-selection", document: "private" };
  for (const option of serviceTimingOptions) for (const lab of ["massa", "panjang"]) for (const year of ["2026", "2025", "0", "2025,2026"]) {
    const source = { ...directorAnalysisSource(option, lab, year), ...analysisCohortContext(option.source, context) };
    assert.equal(source.view, "services");
    assert.equal(source.metric, "service-timing");
    assert.equal(source.timing, option.source.timing);
    assert.equal(source.field, lab);
    assert.equal(customerTypeSupported(option.source), false, "Timing has no verified customer-origin attribution reader");
    assert.equal(source.year, year.includes(",") ? "0" : year);
    if (year.includes(",")) {
      assert.equal(source.years, year);
      assert.equal(source.compareYears, "1");
    }
    for (const key of ["subscope", "measurement"]) assert.equal(source[key], context[key]);
    for (const key of ["customerType", "executorId", "explore", "document"]) assert.equal(source[key], undefined);
    const href = new URL(withServiceContext(directorDetailPath(page, option, lab, year), analysisCohortContext(option.source, context)), "https://portal.test");
    assert.equal(href.searchParams.get("chart"), option.id);
    assert.equal(href.searchParams.get("year"), year);
    assert.equal(href.searchParams.get("lab"), lab);
    for (const key of ["subscope", "measurement"]) assert.equal(href.searchParams.get(key), context[key]);
    for (const key of ["customerType", "executorId", "explore", "document"]) assert.equal(href.searchParams.has(key), false);
    if (!year.includes(",")) {
      assert.equal(analysisSource(option, lab, year).year, year);
      assert.equal(new URL(analysisDetailPath(page, option, lab, year), "https://portal.test").searchParams.get("year"), year);
    }
  }
});

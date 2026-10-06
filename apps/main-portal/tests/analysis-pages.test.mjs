import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import { analysisPages, analysisGroups, analysisSource, analysisDetailPath, dashboardDestination, findAnalysisPage, mrbLaboratories } from "../src/lib/analysis-pages.ts";

test("every existing named root chart has a dedicated MRB destination", async () => {
  const contracts = await readFile(new URL("../../../backend/internal/portal/table_chart_contracts.go", import.meta.url), "utf8");
  for (const [, chartId, view] of contracts.matchAll(/"([\w-]+)":\s*\{View: "(\w+)"/g)) {
    const destination = dashboardDestination({ view, chartId });
    assert.ok(destination, chartId);
    const url = new URL(destination, "https://portal.test");
    const [section, slug] = url.pathname.slice(1).split("/");
    const page = findAnalysisPage(section, slug);
    assert.ok(page?.charts.some(chart => chart.id === url.searchParams.get("chart")), chartId);
  }
  const mrb = await readFile(new URL("../../../backend/internal/portal/mrb_performance.go", import.meta.url), "utf8");
  for (const [, metric] of mrb.matchAll(/mrbNewPlot\("([\w-]+)"/g)) {
    assert.ok(dashboardDestination({ view: "mrb", metric }), metric);
  }
});

test("a root point opens general details with table filters available for every year", () => {
  const destination = new URL(dashboardDestination({ view: "recap", metric: "price", year: 2025, field: "panjang", snapshot: "latest", value: "amount", filters: '{"Bidang":["PR"]}', category: "Panjang", q: "client" }, "Rentang Tagihan"), "https://portal.test");
  assert.equal(destination.pathname, "/services/crm");
  assert.deepEqual([...destination.searchParams.keys()].sort(), ["chart", "lab", "snapshot"]);
  assert.equal(destination.searchParams.get("lab"), "panjang");
  assert.equal(destination.searchParams.has("year"), false);
  assert.equal(destination.searchParams.get("snapshot"), "latest");
  const history = new URL(dashboardDestination({ view: "history", chartId: "history-year" }), "https://portal.test");
  assert.equal(history.pathname, "/services/certificate-issued");
});

test("lab entry and navigation expose MRB only and unknown sources remain unmapped", () => {
  assert.deepEqual(mrbLaboratories.map(lab => lab.field), ["massa", "panjang", "akustik", "radiasipengion", "biologi"]);
  for (const page of analysisPages) {
    assert.equal(new Set(page.charts.map(chart => chart.id)).size, page.charts.length, page.slug);
    assert.ok(!page.charts.length === !!page.pending, page.slug);
  }
  const unknown = dashboardDestination({ view: "mrb", metric: "not-imported" });
  assert.equal(unknown, undefined);
  const tk = new URL(dashboardDestination({ view: "sparta", chartId: "sparta-divisions", field: "pr" }), "https://portal.test");
  assert.equal(tk.searchParams.has("lab"), false);
  const fixed = new URL(dashboardDestination({ view: "mrq", chartId: "mrq-comparison", field: "panjang" }), "https://portal.test");
  assert.equal(fixed.searchParams.get("lab"), "massa");
});

test("exploration root cohorts include calibration-only status and UP charts", () => {
  for (const [metric, group, kind] of [["requests", "Status Analitik", "kalibrasi"], ["requests", "Alat / Skema", "uji_profisiensi"], ["queue", "Bidang", ""], ["up", "Tahun Sumber", ""]]) {
    assert.ok(dashboardDestination({ view: "services", metric, kind, value: "count", year: 2026 }, group), [metric,group,kind].join(" / "));
  }
});

test("PNBP overview contains MRB reports and laboratory overview contains distinct Massa billing", () => {
  const pnbp = analysisGroups(findAnalysisPage("financial", "pnbp"));
  assert.equal(pnbp.length, 1);
  assert.equal(pnbp[0].charts.length, 2);
  assert.ok(pnbp[0].charts.every(chart => chart.source.view === "mrb"));
  const labPage = findAnalysisPage("services", "laboratories");
  const billing = analysisGroups(labPage, "massa").find(group => group.label === "Tagihan layanan Massa");
  assert.deepEqual(billing.charts.map(chart => chart.id), ["mrq-grand-total", "mrq-paid-customers"]);
  assert.ok(!analysisGroups(labPage, "panjang").some(group => group.label === "Tagihan layanan Massa"));
  assert.equal(new URL(dashboardDestination({ view: "mrq", chartId: "mrq-grand-total" }), "https://portal.test").pathname, "/services/laboratories");
  // Legacy detail links stay valid even though redundant previews are hidden.
  assert.ok(findAnalysisPage("financial", "pnbp").charts.some(chart => chart.id === "mrq-pnbp-scope"));
  const hr = analysisGroups(findAnalysisPage("qms", "human-resources"));
  assert.equal(hr[0].charts.length, 4);
  assert.deepEqual(hr[1].charts.map(chart => chart.source.metric), ["training"]);
  for (const page of analysisPages) {
    assert.deepEqual(analysisGroups(page).flatMap(group => group.charts.map(chart => chart.id)).sort(), page.charts.filter(chart => chart.overview !== false).map(chart => chart.id).sort());
  }
});

test("laboratory overview and detail retain cohort without adding point filters", () => {
  const page = findAnalysisPage("services", "laboratories");
  const groups = analysisGroups(page, "panjang");
  assert.ok(groups.flatMap(group => group.charts).every(chart => !chart.fixedLab || chart.fixedLab === "panjang"));
  const chart = groups[0].charts[0];
  const href = new URL(analysisDetailPath(page, chart, "panjang"), "https://portal.test");
  assert.equal(href.searchParams.get("lab"), "panjang");
  assert.deepEqual([...href.searchParams.keys()].sort(), ["chart", "lab"]);
  const source = analysisSource(chart, "panjang");
  assert.equal(source.field, "panjang");
  assert.equal(source.directorate, "mrb");
  assert.equal(source.year, "0");
});

test("all dated detail sources default to every source year without a hidden year restriction", () => {
  const seen = new Set();
  for (const page of analysisPages) for (const chart of page.charts) {
    if (!chart.years) continue;
    const source = analysisSource(chart);
    assert.equal(source.year, "0", chart.id);
    assert.equal(source.filters, undefined, chart.id);
    seen.add(source.view);
  }
  assert.deepEqual([...seen].sort(), ["history", "mrb", "recap", "services"]);
});

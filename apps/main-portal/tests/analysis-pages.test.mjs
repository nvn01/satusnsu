import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import { analysisPages, analysisGroups, analysisOverviewGroups, analysisSource, analysisDetailPath, analysisYears, dashboardDestination, findAnalysisPage, analysisRoutePage, mrbLaboratories } from "../src/lib/analysis-pages.ts";

test("survey detail links retain the selected answer pattern for return navigation", () => {
  const page = findAnalysisPage("services", "satisfaction-score");
  for (const form of ["p19", "p10", "p9"]) for (const year of ["2025", "0"]) {
    const chart = page.charts.find(item => item.source.metric === "scores" && item.source.form === form);
    const url = new URL(analysisDetailPath(page, chart, "massa", year), "https://portal.test");
    assert.equal(url.searchParams.get("form"), form);
    assert.equal(url.searchParams.get("year"), year);
    assert.equal(url.searchParams.get("lab"), "massa");
    assert.equal(analysisSource(chart, "massa", year).form, form);
  }
  const responses = page.charts.find(item => item.source.metric === "responses");
  const url = new URL(analysisDetailPath(page, responses, "massa", "0", "p9"), "https://portal.test");
  assert.equal(url.searchParams.get("form"), "p9", "response detail returns to the chosen overview pattern");
  assert.equal(analysisSource(responses, "massa", "0").form, undefined, "return context does not filter the response ledger");
});

test("ILC overview compares participation cells and source statuses without a duplicate lab total", () => {
  const page = findAnalysisPage("scientific", "key-comparison");
  const visible = analysisGroups(page).flatMap(group => group.charts);
  assert.deepEqual(visible.map(chart => chart.id), ["mrb-ilc", "mrb-ilc-status"]);
  assert.equal(visible[0].source.chartType, "heatmap");
  assert.equal(visible[0].group, "Kategori");
  assert.equal(visible[1].preview, "comparison-register");
  assert.equal(visible[1].group, "Status / Keterangan");
  assert.ok(page.charts.some(chart => chart.id === "mrb-ilc-lab" && chart.overview === false));
  assert.ok(visible.every(chart => chart.source.metric === "ilc" && !chart.years));
});

test("every existing named root chart has a dedicated MRB destination", async () => {
  const contracts = await readFile(new URL("../../../backend/internal/portal/table_chart_contracts.go", import.meta.url), "utf8");
  for (const [, chartId, view] of contracts.matchAll(/"([\w-]+)":\s*\{View: "(\w+)"/g)) {
    if (chartId === "sparta-target") { assert.equal(dashboardDestination({ view, chartId }), undefined); continue; }
    const destination = dashboardDestination({ view, chartId });
    assert.ok(destination, chartId);
    const url = new URL(destination, "https://portal.test");
    const [section, slug] = url.pathname.slice(1).split("/");
    const page = findAnalysisPage(section, slug);
    assert.ok(page?.charts.some(chart => chart.id === url.searchParams.get("chart")), chartId);
  }
  const mrb = await readFile(new URL("../../../backend/internal/portal/mrb_performance.go", import.meta.url), "utf8");
  for (const [, metric] of mrb.matchAll(/mrbNewPlot\("([\w-]+)"/g)) {
    if (metric === "cmc-profile") { assert.equal(dashboardDestination({ view: "mrb", metric }), undefined); continue; }
    assert.ok(dashboardDestination({ view: "mrb", metric }), metric);
  }
});

test("a root point opens general details with table filters available for every year", () => {
  const destination = new URL(dashboardDestination({ view: "recap", metric: "price", year: 2025, field: "panjang", snapshot: "latest", value: "amount", filters: '{"Bidang":["PR"]}', category: "Panjang", q: "client" }, "Rentang Tagihan"), "https://portal.test");
  assert.equal(destination.pathname, "/services/customers");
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
    if (page.section === "cooperation") {
      assert.equal(page.pending, undefined, "cooperation now uses its dedicated insight API");
      assert.equal(page.charts.length, 0);
    } else assert.ok(!page.charts.length === !!page.pending, page.slug);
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

test("PNBP keeps official reports and legacy Massa billing links remain scoped", () => {
  const pnbp = analysisOverviewGroups(findAnalysisPage("financial", "pnbp"));
  assert.equal(pnbp.length, 1);
  assert.equal(pnbp[0].year, "2026");
  assert.equal(pnbp[0].charts.length, 3);
  assert.equal(pnbp[0].charts[0].source.metric, "pnbp-quarterly");
  assert.ok(pnbp[0].charts.every(chart => chart.source.view === "mrb"));
  const labPage = findAnalysisPage("services", "laboratories");
  assert.ok(analysisGroups(labPage).flatMap(group => group.charts).every(chart => chart.source.view !== "mrq"));
  const billing = labPage.charts.find(chart => chart.id === "mrq-grand-total");
  assert.equal(billing.overview, false);
  assert.equal(new URL(analysisDetailPath(labPage, billing, "panjang"), "https://portal.test").searchParams.get("lab"), "massa");
  assert.equal(new URL(dashboardDestination({ view: "mrq", chartId: "mrq-grand-total" }), "https://portal.test").pathname, "/services/laboratories");
  assert.ok(!findAnalysisPage("financial", "pnbp").charts.some(chart => chart.source.view === "mrq"));
  const hr = analysisGroups(findAnalysisPage("qms", "human-resources"));
  assert.equal(hr[0].charts.length, 4);
  assert.deepEqual(hr[1].charts.map(chart => chart.source.metric), ["training"]);
  for (const page of analysisPages) {
    assert.deepEqual(analysisGroups(page).flatMap(group => group.charts.map(chart => chart.id)).sort(), page.charts.filter(chart => chart.overview !== false).map(chart => chart.id).sort());
  }
});

test("MRB CRM remains empty and Massa-only details belong exclusively to its laboratory", () => {
  const crm = findAnalysisPage("services", "crm");
  assert.equal(crm.charts.length, 0);
  assert.match(crm.pending, /Certified Reference Material/);
  for (const page of analysisPages.filter(page => !page.labEntry)) {
    for (const chart of page.charts) {
      if (chart.id === "standards-delays") {
        assert.equal(page.slug, "turnaround-time");
        assert.equal(chart.source.metric, "service-standards");
        assert.equal(chart.source.directorate, "mrb");
        assert.equal(chart.fixedLab, undefined);
        assert.equal(chart.labs, true);
        assert.equal(chart.overview, false);
      } else if (["service-standards", "backlog-v2", "operations", "service-parameters"].includes(chart.source.metric)) {
        assert.equal(page.slug, ["operations","service-parameters"].includes(chart.source.metric) ? "operations" : chart.source.metric === "backlog-v2" ? "backlog-rate" : "turnaround-time");
        assert.equal(chart.fixedLab, "massa");
        assert.equal(chart.source.field, "massa");
        assert.equal(chart.overview, false);
      } else if (chart.source.metric === "customer-orders") {
        assert.equal(page.slug, "customers");
        assert.equal(chart.fixedLab, "massa");
        assert.equal(chart.source.field, "massa");
        assert.equal(chart.overview, false);
        for (const lab of ["", "panjang"]) assert.ok(!analysisGroups(page, lab).some(group => group.charts.includes(chart)));
        assert.ok(analysisGroups(page, "massa").some(group => group.charts.includes(chart)));
      } else assert.ok(chart.source.view !== "mrq" && !chart.fixedLab, page.slug);
    }
  }
  for (const id of ["mrq-certificates", "mrq-executor", "mrq-order-customers"]) {
    assert.match(dashboardDestination({ view: "mrq", chartId: id }), /^\/services\/laboratories\?/);
  }
});

test("deadline tracking and revisions can be scoped per laboratory without hiding unfinished orders", () => {
  const tat = findAnalysisPage("services", "turnaround-time");
  assert.equal(tat.labFilter, true);
  const deadline = tat.charts.find(chart => chart.source.view === "deadlines");
  assert.equal(analysisSource(deadline, "panjang").field, "panjang");
  assert.equal(deadline.source.kind, "target_selesai");
  const accuracy = findAnalysisPage("services", "certificate-accuracy");
  const labCharts = analysisGroups(accuracy, "biologi").flatMap(group => group.charts);
  assert.ok(labCharts.some(chart => chart.group === "Bidang"));
  assert.ok(labCharts.every(chart => chart.labs && chart.source.view === "validated"));
});

test("every laboratory has the same shared indicators and combined view compares MRB labs", () => {
  const page = findAnalysisPage("services", "laboratories");
  const expected = analysisGroups(page, "massa").flatMap(group => group.charts.map(chart => chart.id));
  assert.ok(expected.length >= 10);
  for (const lab of mrbLaboratories) {
    const charts = analysisGroups(page, lab.field).flatMap(group => group.charts);
    assert.deepEqual(charts.map(chart => chart.id), expected, lab.field);
    for (const chart of charts) {
      const source = analysisSource(chart, lab.field);
      assert.equal(source.field, lab.field, chart.id);
      assert.equal(source.directorate, "mrb");
      assert.equal(chart.fixedLab, undefined);
    }
  }
  const combined = analysisGroups(page).flatMap(group => group.charts);
  assert.equal(combined.length, expected.length + 1);
  assert.ok(combined.some(chart => chart.combinedOnly && chart.group === "Bidang"));
  assert.ok(combined.filter(chart => chart.source.metric === "locations").some(chart => chart.group === "Penanda Insitu"));
  assert.ok(combined.every(chart => analysisSource(chart).field === undefined));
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
  assert.deepEqual([...seen].sort(), ["budget-outputs", "cmc", "deadlines", "delays", "history", "mrb", "recap", "services", "survey"]);
});

test("TAT keeps source-backed lateness and omits inferred sub-scopes", () => {
  const page = analysisPages.find(page => page.slug === "turnaround-time");
  assert.equal(page.charts.filter(chart => chart.overview !== false).length, 1);
  assert.ok(!page.charts.some(chart => ["sparta-target", "deadlines-Arah Perubahan", "postponed-Pengukuran vs Target Lama"].includes(chart.id)));
  assert.ok(["Bidang", "Lama Keterlambatan", "Bulan"].every(group => page.charts.some(chart => chart.source.view === "delays" && chart.group === group && chart.labs && chart.years)));
  assert.ok(!findAnalysisPage("scientific","cmc").charts.some(chart=>chart.id === "mrb-cmc-profile"));
  assert.ok(!findAnalysisPage("services","laboratories").charts.some(chart=>chart.id === "sparta-target"));
  assert.ok(!findAnalysisPage("services","laboratories").charts.some(chart=>chart.id === "sparta-duration"));
  assert.ok(!page.charts.some(chart => chart.source.metric === "measurement"));
  assert.ok(!page.charts.some(chart => ["delays-Sublingkup / laboratorium", "deadlines-Status Sertifikat", "deadlines-Ketepatan Target"].includes(chart.id)));
});

test("2026 sources and links retain period without mixing survey patterns or postponed cohorts", () => {
  for (const page of analysisPages) for (const chart of page.charts.filter(chart => chart.years)) {
    assert.equal(analysisSource(chart,"massa","2026").year,"2026",chart.id);
    assert.equal(new URL(analysisDetailPath(page,chart,"massa","2026"),"https://portal.test").searchParams.get("year"),"2026",chart.id);
  }
  const survey = findAnalysisPage("services","satisfaction-score");
  assert.deepEqual(survey.charts.filter(chart => chart.overview !== false && chart.source.metric === "answers"), []);
  assert.deepEqual(survey.charts.filter(chart => chart.source.metric === "scores").map(chart => chart.source.form), ["p19", "p10", "p9"]);
  const postponed = findAnalysisPage("services","turnaround-time").charts.filter(chart => chart.source.direction === "postponed");
  assert.deepEqual(postponed.map(chart => chart.group),["Pelaksana individu","Bidang","Pelaksana tercatat pada alat","Alasan","Bulan","Kelompok tambahan target"]);
  for (const chart of [...postponed, ...survey.charts.filter(chart => chart.source.form)]) {
    assert.equal(new URL(dashboardDestination(chart.source,chart.group),"https://portal.test").searchParams.get("chart"),chart.id);
  }
  assert.equal(new URL(dashboardDestination({view:"deadlines",kind:"target_selesai"},"Bidang"),"https://portal.test").searchParams.get("chart"),"deadlines-Bidang");
  assert.equal(analysisYears(survey.charts[0]).at(-1),"2021");
  assert.equal(analysisYears(findAnalysisPage("services","customers").charts.find(chart => chart.source.view === "recap")).at(-1),"2021");
  assert.equal(analysisYears(findAnalysisPage("financial","pnbp").charts[0]).at(-1),"2020");
});

test("overview recaps open the 2026 cohort while retaining every historical indicator", () => {
  for (const page of analysisPages) {
    const groups = analysisOverviewGroups(page);
    const visible = analysisGroups(page).flatMap(group => group.charts);
    assert.deepEqual([...new Set(groups.flatMap(group => group.charts.map(chart => chart.id)))].sort(), visible.map(chart => chart.id).sort(), page.slug);
    if (visible.some(chart => chart.years)) assert.equal(groups[0].year, "2026", page.slug);
    for (const group of groups) for (const chart of group.charts) {
      const source = analysisSource(chart, "panjang", group.year);
      const href = new URL(analysisDetailPath(page, chart, "panjang", group.year), "https://portal.test");
      if (chart.years) {
        assert.equal(source.year, group.year, chart.id);
        assert.equal(href.searchParams.get("year"), group.year, chart.id);
      }
      if (chart.labs) assert.equal(source.field, "panjang", chart.id);
      assert.equal(source.directorate, "mrb", chart.id);
    }
    for (const chart of visible.filter(chart => ["sparta", "validated"].includes(chart.source.view) || chart.source.metric === "cmc-count")) {
      const placements = groups.filter(group => group.charts.includes(chart));
      assert.equal(placements.length, 1, chart.id);
      assert.equal(placements[0].year, "2026", chart.id);
    }
  }
});

test("P09 period selection reaches historical data and keeps fixed exports separate", () => {
  for (const [section, slug] of [["financial", "maintenance"], ["financial", "budget"], ["services", "certificate-issued"]]) {
    const page = findAnalysisPage(section, slug);
    assert.ok(page.periodYears.includes("2025"));
    const groups = analysisOverviewGroups(page, "massa", "2025");
    assert.equal(groups[0].year, "2025");
    for (const chart of groups[0].charts) {
      assert.equal(analysisSource(chart, "massa", groups[0].year).year, "2025");
      assert.equal(new URL(analysisDetailPath(page, chart, "massa", groups[0].year), "https://portal.test").searchParams.get("year"), "2025");
    }
    assert.equal(new Set(groups.flatMap(group => group.charts.map(chart => chart.id))).size, groups.flatMap(group => group.charts).length);
  }
  const certificates = findAnalysisPage("services", "certificate-issued");
  const groups = analysisOverviewGroups(certificates, "panjang", "2025");
  assert.equal(groups[1].year, "0");
  assert.deepEqual(groups[0].charts.map(chart => chart.group), ["Triwulan", "Bulan", "Bidang"]);
  assert.ok(certificates.charts.filter(chart => chart.source.view === "sparta").every(chart => chart.overview === false && !chart.years));
  assert.deepEqual(analysisYears(findAnalysisPage("financial", "maintenance").charts[1]), ["2026", "2025"]);
  assert.equal(analysisYears(findAnalysisPage("financial", "budget").charts[0]).at(-1), "2022");
});

test("certificate URL alias resolves the same MRB page with a primary quarterly insight", () => {
  const old = analysisRoutePage(analysisPages, "services", "certificate-issued");
  assert.equal(analysisRoutePage(analysisPages, "services", "certificates"), old);
  assert.equal(old.charts[0].source.view, "history");
  assert.equal(old.charts[0].source.chartId, "history-quarters");
  assert.equal(old.charts[0].group, "Triwulan");
  assert.equal(old.charts[0].overview, undefined);
});

test("automatic recap preserves survey versions, postponed events and undated sources", () => {
  const survey = analysisOverviewGroups(findAnalysisPage("services", "satisfaction-score"));
  assert.deepEqual(survey[0].charts.map(chart => chart.id), ["survey-scores-p19"]);
  assert.equal(survey.length,1);
  const selectedForm=analysisOverviewGroups(findAnalysisPage("services", "satisfaction-score"), "massa", "2022", "p10");
  assert.equal(selectedForm[0].year,"2022");
  assert.deepEqual(selectedForm[0].charts.map(chart=>chart.id),["survey-scores-p10"]);
  const surveyPage = findAnalysisPage("services", "satisfaction-score");
  for (const id of ["survey-answers-p10", "survey-answers-p9", "survey-answers-p19", "survey-answers", "sparta-survey"]) {
    const detail = surveyPage.charts.find(chart => chart.id === id);
    assert.equal(detail.overview, false);
    assert.equal(new URL(analysisDetailPath(surveyPage, detail), "https://portal.test").searchParams.get("chart"), id);
  }
  const tat = analysisOverviewGroups(findAnalysisPage("services", "turnaround-time"))[0];
  assert.deepEqual(tat.charts.map(chart => chart.source.metric), ["service-stages"]);
  assert.ok(tat.charts.every(chart=>chart.source.phase === "lab-total"));
  for (const slug of ["key-comparison", "snsu-guideline"]) {
    assert.ok(analysisOverviewGroups(findAnalysisPage("scientific", slug)).every(group => group.year === "0"), slug);
  }
  for (const page of analysisPages.filter(page => page.pending)) assert.deepEqual(analysisOverviewGroups(page), []);
  const labPage = findAnalysisPage("services", "laboratories");
  const current = analysisOverviewGroups(labPage, "massa")[0].charts.map(chart => chart.id);
  for (const lab of mrbLaboratories) {
    assert.deepEqual(analysisOverviewGroups(labPage, lab.field)[0].charts.map(chart => chart.id), current, lab.field);
  }
});

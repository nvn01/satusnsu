import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { cpSync, existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";
import { productionServiceTimingResult, serviceTimingResult, timingOverview } from "./fixtures/service-timing.mjs";
import { assertTimingCards } from "./service-timing.browser-helpers.mjs";

import { assertBrowserTestEnvironment } from "./browser-test-environment.mjs";
const appURL = "http://127.0.0.1:3402", apiURL = "http://127.0.0.1:8080", evidence = "service-standards-browser-evidence";
assertBrowserTestEnvironment([appURL, apiURL]);
const fixture = JSON.parse(readFileSync("../../backend/internal/portal/testdata/service-standards-massa-pilot.json", "utf8"));
const history = JSON.parse(readFileSync("../../backend/internal/portal/testdata/service-standard-target-history-pilot.json", "utf8"));
const productionFixture = JSON.parse(readFileSync("tests/fixtures/tat-production-presentation.json", "utf8"));
const overviewFixture = JSON.parse(readFileSync("tests/fixtures/tat-production-overview.json", "utf8"));
const timingProductionFixture = JSON.parse(readFileSync("tests/fixtures/tat-production-timing.json", "utf8"));
for (const order of fixture.orders) {
  order.order = "CI-" + order.sourceId;
  order.sourceStatus = "Status sumber uji";
  order.laboratory = "Massa";
  order.targetChanges = (history[order.sourceId] || []).map(change => ({ ...change, reason: "Alasan sumber uji <script> tidak dijalankan" }));
}
const labels = ["Respons pendaftaran", "Pelaksanaan kalibrasi", "Penyeliaan", "Kalab", "Direktur"];
const labs = [{ id: "10000000-0000-4000-8000-000000000002", code: "SNSU-MASSA", field: "massa", name: "Laboratorium SNSU Massa" }, { id: "10000000-0000-4000-8000-000000000003", code: "SNSU-PANJANG", field: "panjang", name: "Laboratorium SNSU Panjang" }];
const calls = [], errors = [];
let failStandards = false, unpublished = false, longSubscope = false, productionSnapshot = false, overviewSnapshot = false, zeroLate = false, missingMonitoring = false;
function result(q) {
  if (overviewSnapshot && q.get("metric") === "service-standards") return structuredClone(overviewFixture.scopes[q.get("field") || "mrb"]);
  if (productionSnapshot) {
    const data = structuredClone(productionFixture.response);
    data.chart.type = q.get("presentation") || data.nativeChartType;
    return data;
  }
  const final = order => !order.milestones.tgl_pengesahan || !order.milestones.tgl_target_selesai ? "Belum dapat dinilai" : order.milestones.tgl_pengesahan > order.milestones.tgl_target_selesai ? "Setelah target akhir" : "Sesuai target akhir";
  const panjang = { ...fixture.orders.find(order => order.sourceId === "24270"), sourceId: "990001", laboratory: "Panjang" };
  const pool = q.get("field") === "biologi" ? [] : q.get("field") === "panjang" ? [panjang] : q.get("metric") === "service-standards" && !q.get("field") ? [...fixture.orders, panjang] : fixture.orders;
  const selected = pool.filter(order => (!q.get("year") || q.get("year") === "0" || order.registered.startsWith(q.get("year"))) && (!q.get("q") || JSON.stringify(order).includes(q.get("q"))))
    .filter(order => {
      const late = order.monitoring.filter(item => item.status === "Terlambat");
      return (!q.get("lateStage") || late.some(item => item.stage === q.get("lateStage"))) &&
        (q.get("delayView") !== "late" || late.length > 0) && (q.get("delayView") !== "missing" || order.monitoring.length < 5) &&
        (q.get("delayView") !== "final-late" || final(order) === "Setelah target akhir");
    });
  const stages = fixture.standards.map((stage, index) => {
    const records = selected.flatMap(order => order.monitoring.filter(item => item.stage === stage.id));
    return { id: stage.id, label: labels[index], masterLabel: stage.label, days: stage.days, covered: missingMonitoring ? 0 : records.length,
      within: records.filter(item => ["Lebih Cepat", "Tepat Waktu"].includes(item.status)).length,
      late: zeroLate || missingMonitoring ? 0 : records.filter(item => item.status === "Terlambat").length, missing: missingMonitoring ? selected.length : selected.length - records.length, other: 0 };
  });
  const columns = ["No. Order", "ID kalibrasi sumber", "Tanggal Daftar", ...labels.map(label => "Status " + label), "Hasil target akhir", "Bidang", "Tahap terlambat", "Jumlah perubahan target"].map(label => ({ label, type: label === "Tanggal Daftar" ? "date" : label === "Jumlah perubahan target" ? "number" : "text" }));
  const records = selected.map(order => {
    const byStage = Object.fromEntries(order.monitoring.map(item => [item.stage, item]));
    const cells = ["CI-" + order.sourceId, order.sourceId, order.registered, ...stages.map(stage => byStage[stage.id]?.status || "Monitoring belum tercatat"), final(order), order.laboratory, labels.filter((label, i) => byStage[String(i + 1)]?.status === "Terlambat").join("; "), order.targetChanges.length];
    const details = [...columns.map((column, index) => ({ label: column.label, value: cells[index] })),
      ...order.monitoring.flatMap(item => [
        { label: labels[Number(item.stage) - 1] + " · target", value: String(item.target) },
        { label: labels[Number(item.stage) - 1] + " · realisasi", value: String(item.realization) },
        { label: labels[Number(item.stage) - 1] + " · ID monitoring", value: item.sourceId },
      ])];
    return { id: "v2:" + order.sourceId, sourceTable: "kalibrasi", sourceId: order.sourceId, cells, details, serviceStandards: order };
  });
  const size = Number(q.get("pageSize") || 10), page = Number(q.get("page") || 1), group = q.get("group") || "Kelengkapan monitoring review";
  return { title: "Standar Layanan · Massa · SPARTA", sourceLabel: "Sumber pilot tanpa identitas pribadi", dateLabel: "Tanggal Daftar",
    columns, records: records.slice((page - 1) * size, page * size), total: records.length, sourceTotal: records.length, page, pageSize: size,
    groups: ["Bidang", "Kelengkapan monitoring review", ...labels.map(label => "Status " + label)], facets: [], numericFilters: [],
    metrics: [{ label: "Order sesuai filter", value: selected.length }, { label: "Memiliki tahap terlambat", value: selected.filter(order => order.monitoring.some(item => item.status === "Terlambat")).length }, { label: "Memiliki perubahan target", value: selected.filter(order => order.targetChanges.length > 0).length }],
    nativeChartType: "bar", presentations: productionFixture.response.presentations,
    period: { label: "Tahun pendaftaran " + (q.get("year") || "2026"), basis: "Tanggal daftar V2", years: ["2025", "2026"] },
    chart: { title: "Monitoring review", group, groupLabel: group, type: q.get("presentation") || "bar", currency: false, valueLabel: "Order V2", points: records.length ? [{ label: "Monitoring", value: records.length }] : [] },
    serviceStandardReview: { source: unpublished ? null : { ...fixture.source, publicationId: "ci-published-v2", revision: 1, declaredSourceDate: "" },
      cohort: q.get("cohort") || "pilot", orders: records.length,
      completeReview: selected.filter(order => ["3", "4", "5"].every(id => order.monitoring.some(item => item.stage === id))).length,
      noMonitoring: missingMonitoring ? selected.length : selected.filter(order => !order.monitoring.length).length, stages,
      delay: { lateOrders: zeroLate || missingMonitoring ? 0 : selected.filter(order => order.monitoring.some(item => item.status === "Terlambat")).length,
        lateObservations: selected.flatMap(order => order.monitoring.filter(item => item.status === "Terlambat")).length,
        finalLateOrders: selected.filter(order => final(order) === "Setelah target akhir").length,
        finalWithinOrders: selected.filter(order => final(order) === "Sesuai target akhir").length,
        finalUnknownOrders: selected.filter(order => final(order) === "Belum dapat dinilai").length,
        finalInvalidOrders: 0, targetChangedOrders: selected.filter(order => order.targetChanges.length > 0).length } } };
}
function backlogResult(q) {
  const source = { ...fixture.source, publicationId: "ci-published-v2", revision: 1, declaredCutoff: "",
    observedLatest: fixture.source.pilotThrough, ageReference: fixture.source.pilotThrough,
    lastMassaRegistration: fixture.orders.at(-1).registered, massaAllYears: fixture.orders.length, undatedMassa: 0 };
  const groupFor = code => ["3", "5", "6", "7", "8", "9", "10", "11", "12"].includes(code) ? "Dalam proses"
    : code === "13" ? "Disahkan" : ["15", "16"].includes(code) ? "Serah terima" : ["2", "4", "14"].includes(code) ? "Batal / ditolak" : "Status belum terpetakan";
  const inScope = (order, scope) => !scope || (scope === "process" || scope === "process-signed") && groupFor(order.statusCode) === "Dalam proses"
    || (scope === "signed" || scope === "process-signed") && groupFor(order.statusCode) === "Disahkan";
  const ageLabels = ["0–30 hari", "31–60 hari", "61–90 hari", "91–180 hari", ">180 hari"];
  const age = order => (Date.parse(source.ageReference) - Date.parse(order.registered)) / 86400000;
  const ageLabel = order => ageLabels[[30, 60, 90, 180, Infinity].findIndex(limit => age(order) <= limit)];
  const cohort = fixture.orders.filter(order => (!q.get("year") || q.get("year") === "0" || order.registered.startsWith(q.get("year")))
    && inScope(order, q.get("backlogScope")));
  const selected = cohort.filter(order => !q.get("q") || order.sourceId.includes(q.get("q")));
  const groups = {};
  for (const order of selected) groups[groupFor(order.statusCode)] = (groups[groupFor(order.statusCode)] || 0) + 1;
  const columns = ["No. Order", "ID Pendaftaran", "Kode Status", "Status SPARTA", "Kelompok Status", "Tanggal Daftar",
    "Umur sejak daftar (hari)", "Tanggal Pengesahan", "Tanggal Serah Alat"].map(label => ({
      label, type: label.startsWith("Tanggal") ? "date" : label.startsWith("Umur") ? "number" : "text",
    }));
  const records = selected.map(order => {
    const cells = [order.order, order.sourceId, order.statusCode, order.sourceStatus, groupFor(order.statusCode), order.registered,
      inScope(order, "process-signed") ? age(order) : null, order.milestones.tgl_pengesahan, order.milestones.tgl_serah_alat];
    return { id: "backlog-v2:" + source.publicationId + ":" + order.sourceId, sourceTable: "kalibrasi", sourceId: order.sourceId, cells,
      details: [...columns.map((column, i) => ({ label: column.label, value: cells[i] == null ? "" : String(cells[i]) })),
        { label: "Publikasi sumber", value: source.publicationId }, { label: "Acuan umur", value: source.ageReference }] };
  });
  const group = q.get("group") || "Kelompok Status";
  const points = group === "Kelompok Umur" ? ageLabels.map(label => ({ label, value: selected.filter(order => ageLabel(order) === label).length }))
    : Object.entries(groups).map(([label, value]) => ({ label, value }));
  const pageSize = Number(q.get("pageSize") || 5), page = Number(q.get("page") || 1);
  return { title: "Backlog Massa · SPARTA", columns, records: records.slice((page - 1) * pageSize, page * pageSize),
    total: records.length, sourceTotal: cohort.length, page, pageSize, metrics: [], facets: [], numericFilters: [],
    dateLabel: "Tanggal daftar", groups: ["Kelompok Status", "Status SPARTA", "Kode Status", "Kelompok Umur"],
    period: { label: "Pendaftaran SPARTA", basis: "Tanggal daftar", years: ["2026"] },
    chart: { title: "Backlog Massa · SPARTA", group, groupLabel: group, type: "bar", currency: false, valueLabel: "Pendaftaran V2", points },
    serviceBacklogReview: { source, orders: selected.length, groups,
      age: Object.fromEntries(["process", "signed", "process-signed"].map(scope => [scope, [...ageLabels.map(label => ({
        label, count: selected.filter(order => inScope(order, scope) && ageLabel(order) === label).length,
      })), { label: "Tanggal tidak valid / belum diisi", count: 0 }]])),
      withoutOrderNumber: 0, withoutProcess: 0, delivered: groups["Serah terima"] || 0, withoutDeliveryDate: groups["Serah terima"] || 0, withoutSignatureDate: 0 } };
}
const mock = createServer((request, response) => {
  const url = new URL(request.url, apiURL), path = url.pathname.replace(/^\/main-portal/, ""), q = url.searchParams;
  function send(body, status = 200) { response.writeHead(status, { "Content-Type": "application/json", "Cache-Control": "no-store" }); response.end(JSON.stringify(body)); }
  if (path === "/api/auth/me") return send({ username: "ci-standards", displayName: "Akun uji Standar Layanan", role: "snsu_mrb_director", profile: "mrb", sessionExpiresAt: "2099-12-31T00:00:00Z" });
  if (path === "/api/sistu/summary") return send({ laboratories: labs, years: [2025, 2026], subscopes: { options: [{ laboratoryId: labs[0].id, code: "gaya-torsi", name: longSubscope ? "Sublingkup panjang untuk verifikasi tampilan" : "Gaya dan Torsi", measurements: [{ code: "torsi", name: "Torsi" }] }] } });
  if (path === "/api/table-view" || path === "/api/table-view/export") {
    calls.push(Object.fromEntries(q));
    if (q.get("metric") === "service-timing") {
      assert.equal(q.get("view"), "services");
      if (q.get("projection") === "timing-overview") {
        for (const key of ["timing", "group", "executorId", "customerType"]) assert.equal(q.has(key), false);
        return send(timingOverview(q, overviewSnapshot ? timingProductionFixture : undefined));
      }
      assert.equal(q.get("group"), q.get("timing") === "duration" ? "Rentang durasi" : "Bidang");
      assert.equal(q.has("executorId"), false, "Timing observations are not executor assignments");
      assert.equal(q.has("customerType"), false, "Unsupported origins cannot become timing totals");
      return send(overviewSnapshot ? productionServiceTimingResult(q, timingProductionFixture) : serviceTimingResult(q));
    }
    if (q.get("metric") === "backlog-v2") {
      assert.equal(q.get("field"), "massa");
      if (q.has("subscope")) assert.equal(q.get("subscope"), "gaya-torsi");
      if (q.get("backlogPublication") && q.get("backlogPublication") !== "ci-published-v2") return send({ error: "Publikasi Backlog Massa berubah." }, 409);
      if (path.endsWith("/export")) {
        const all = new URLSearchParams(q); all.set("pageSize", "100"); all.set("page", "1");
        const data = backlogResult(all);
        const csv = ["ID Pendaftaran,Publikasi sumber,Acuan umur", ...data.records.map(row =>
          [row.sourceId, data.serviceBacklogReview.source.publicationId, data.serviceBacklogReview.source.ageReference].join(","))].join("\r\n");
        response.writeHead(200, { "Content-Type": "text/csv", "Content-Disposition": "attachment; filename=backlog-massa.csv" });
        return response.end(csv);
      }
      return send(backlogResult(q));
    }
    if (q.get("metric") === "service-standards") {
      if (failStandards) return send({ error: "Monitoring layanan belum dapat dimuat." }, 503);
      assert.ok(["", "massa", "panjang", "biologi"].includes(q.get("field") || ""));
      if (q.has("subscope")) assert.equal(q.get("subscope"), "gaya-torsi");
      const data = result(q);
      if (path.endsWith("/export")) {
        const all = new URLSearchParams(q); all.set("pageSize", "100"); all.set("page", "1");
        const orders = result(all).records.map(row => row.serviceStandards);
        const csv = ["ID kalibrasi sumber,Penyeliaan target,Penyeliaan realisasi,Penyeliaan status", ...orders.map(order => {
          const item = order.monitoring.find(item => item.stage === "3");
          return [order.sourceId, item?.target ?? "", item?.realization ?? "", item?.status ?? ""].join(",");
        })].join("\r\n");
        response.writeHead(200, { "Content-Type": "text/csv", "Content-Disposition": "attachment; filename=standar-layanan-massa.csv" });
        return response.end(csv);
      }
      return send(data);
    }
    const data = result(q);
    if (overviewSnapshot && q.get("view") === "deadlines") return send(structuredClone(overviewFixture.scopes[q.get("field") || "mrb"]));
    const people = [{ id: "900101", name: "Pelaksana A", events: 3, instruments: 2 }, { id: "900102", name: "Pelaksana B", events: 1, instruments: 1 }];
    return send({ ...data, serviceStandardReview: undefined, postponementExecutors: people,
      postponementReview: { events: 4, instruments: 3, repeatedInstruments: 1, executors: people,
        monthly: [{ month: "2026-01", events: 1 }, { month: "2026-02", events: 2 }, { month: "2026-03", events: 1 }],
        extensionBins: [{ label: "1–7", events: 1 }, { label: "8–14", events: 2 }, { label: ">14", events: 1 }], extensionEvents: 4, medianExtensionDays: 12,
        firstDate: "2026-01-02", lastDate: "2026-03-05", lastMonthPartial: true } });
  }
  return send({});
});
let server, browser;
try {
  mkdirSync(evidence, { recursive: true });
  cpSync(".next/static", ".next/standalone/.next/static", { recursive: true });
  if (existsSync("public")) cpSync("public", ".next/standalone/public", { recursive: true });
  await new Promise((resolve, reject) => { mock.once("error", reject); mock.listen(8080, "127.0.0.1", resolve); });
  server = spawn(process.execPath, [".next/standalone/server.js"], { env: { ...process.env, PORT: "3402", HOSTNAME: "127.0.0.1", API_INTERNAL_URL: apiURL }, stdio: "inherit" });
  for (let i = 0; i < 100; i++) {
    if (await fetch(appURL).then(() => true, () => false)) break;
    if (i === 99) throw new Error("Compiled portal did not start.");
    await pause(200);
  }
  browser = await chromium.launch({ headless: true });
  async function open(width, suffix = "", route = "/services/turnaround-time?year=2026&lab=massa&cohort=pilot") {
    const context = await browser.newContext({ viewport: { width, height: 1000 }, locale: "id-ID", acceptDownloads: true, isMobile: width < 500 });
    await context.addCookies([{ name: "satusnsu_main_session", value: "ci-fixture", url: appURL }]);
    const page = await context.newPage();
    page.on("pageerror", error => errors.push(error.message));
    await page.goto(appURL + route + suffix);
    return page;
  }
  async function loaded(page) {
    await page.waitForFunction(() => document.querySelector('[data-stage-delay-summary]')?.getAttribute('data-stage-delay-summary') === "27");
    await page.waitForFunction(() => document.querySelector('[aria-label="Sublingkup layanan"]')?.disabled === false);
    await page.evaluate(() => document.fonts.ready);
    await page.waitForFunction(() => document.querySelector('[data-target-history-summary]')?.getAttribute('data-target-history-summary') === "4");
    await page.locator('[data-chart="v2-stage-delays"] [data-chart-category]').last().waitFor();
  }
  const desktop = await open(1440);
  await loaded(desktop);
  const card = desktop.locator('[data-chart="v2-stage-delays"]');
  assert.equal(await desktop.getByRole("navigation", { name: "Tampilan Turnaround Time", exact: true }).count(), 0);
  assert.equal(await desktop.locator("[data-insight-widget]").count(), 2);
  await assertTimingCards(desktop, { field: "massa" });
  assert.equal(await desktop.getByText(/Median tambahan target|Median target mundur|Puncak catatan/).count(), 0);
  assert.equal(await desktop.locator("[data-order-delays]").count(), 0);
  assert.equal(await card.locator("[data-chart-category]").count(), 5);
  const controls = await Promise.all(["Laboratorium layanan", "Sublingkup layanan", "Pelaksana individu"].map(name => desktop.getByRole("combobox", { name, exact: true }).boundingBox()));
  assert.ok(controls.every(box => box && Math.abs(box.y - controls[0].y) < 2), "Lab, sublingkup and pelaksana must share one desktop row");
  await desktop.screenshot({ path: evidence + "/massa-standards-desktop.png", fullPage: true, animations: "disabled" });
  await card.screenshot({ path: evidence + "/massa-stage-widget-desktop.png", animations: "disabled" });
  async function inspectDetail(page, width) {
    await page.locator('[data-chart="v2-stage-delays"] [data-chart-category="Penyeliaan"]').focus(); await page.keyboard.press("Enter");
    await page.waitForURL(/chart=standards-delays/);
    assert.equal(await page.getByRole("heading", { level: 1, name: "Tahap yang melewati target", exact: true }).count(), 1);
    assert.equal(new URL(page.url()).searchParams.get("lateStage"), "3");
    await page.getByRole("table").waitFor();
    await page.getByRole("table").locator("tbody tr").first().waitFor();
    if (width === 390) {
      const rowHeights = await page.getByRole("table").locator("tbody tr").evaluateAll(rows => rows.map(row => row.getBoundingClientRect().height));
      assert.ok(rowHeights.every(height => height < 240), "Mobile TAT records must stay compact without hiding values");
    }
    await page.screenshot({ path: evidence + `/tat-table-${width}.png`, fullPage: true, animations: "disabled" });
    await page.getByRole("searchbox", { name: "Cari di semua kolom dan rincian", exact: true }).fill("24270");
    const openRow = page.getByRole("button", { name: /Rincian CI-24270/ });
    await openRow.waitFor(); await openRow.click();
    const drawer = page.getByRole("dialog", { name: "CI-24270", exact: true });
    const supervision = drawer.locator('[data-record-stage="3"]');
    assert.equal(await supervision.locator('[aria-label="Target 2 hari"]').textContent(), "2");
    assert.equal(await supervision.locator('[aria-label="Realisasi 6 hari"]').textContent(), "6");
    await drawer.getByText("Target mundur", { exact: true }).waitFor();
    await drawer.getByText("Alasan sumber uji <script> tidak dijalankan", { exact: true }).waitFor();
    await page.screenshot({ path: evidence + `/tat-record-${width}.png`, animations: "disabled" });
    await drawer.evaluate(node => { const heading = [...node.querySelectorAll("h3")].find(item => item.textContent === "Perubahan target dan alasan"); node.scrollTop += heading.getBoundingClientRect().top - node.getBoundingClientRect().top - 110; });
    await page.screenshot({ path: evidence + `/tat-history-${width}.png`, animations: "disabled" });
    await drawer.getByRole("button", { name: "Tutup rincian baris", exact: true }).focus();
    await page.keyboard.press("Tab");
    assert.equal(await drawer.locator('summary').first().evaluate(node => document.activeElement === node), true);
    await page.keyboard.press("Enter");
    assert.equal(await drawer.locator('details').first().getAttribute('open'), "");
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    assert.ok(await drawer.evaluate(node => node.scrollWidth <= node.clientWidth));
    await page.screenshot({ path: evidence + `/massa-order-delays-${width}.png`, animations: "disabled" });
    await page.keyboard.press("Escape"); await drawer.waitFor({ state: "detached" });
    await page.getByRole("button", { name: "Export data", exact: true }).click();
    const download = page.waitForEvent("download");
    await page.getByRole("menuitem", { name: "CSV (.csv)", exact: true }).click();
    const file = await download;
    assert.ok(readFileSync(await file.path(), "utf8").includes("24270,2,6,Terlambat"));
    await page.getByRole("link", { name: "Ringkasan Turnaround Time", exact: true }).click();
    await loaded(page);
  }
  await inspectDetail(desktop, 1440);
  const mobile = await open(390);
  await loaded(mobile);
  await assertTimingCards(mobile, { field: "massa" });
  assert.ok(await mobile.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  await mobile.screenshot({ path: evidence + "/massa-standards-mobile.png", fullPage: true, animations: "disabled" });
  await inspectDetail(mobile, 390);
  const scoped = await open(390, "&subscope=gaya-torsi&measurement=torsi");
  await loaded(scoped);
  await scoped.locator('[data-chart="v2-stage-delays"] [data-chart-category="Penyeliaan"]').click();
  await scoped.getByRole("table").waitFor();
  const scopedBack = scoped.getByRole("link", { name: "Ringkasan Turnaround Time", exact: true });
  const backURL = new URL(await scopedBack.getAttribute("href"), appURL);
  for (const [key, value] of Object.entries({ year: "2026", lab: "massa", cohort: "pilot", subscope: "gaya-torsi", measurement: "torsi" })) assert.equal(backURL.searchParams.get(key), value);
  for (const name of ["Laboratorium layanan", "Sublingkup layanan", "Tampilkan"]) {
    const fits = await scoped.getByRole("combobox", { name, exact: true }).evaluate(node => { const style = getComputedStyle(node); const context = document.createElement("canvas").getContext("2d"); context.font = style.font; return context.measureText(node.options[node.selectedIndex].text).width <= node.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight); });
    assert.equal(fits, true, `${name} must show its complete selected text`);
  }
  await scopedBack.click();
  await loaded(scoped);
  for (const key of ["subscope", "measurement"]) assert.equal(new URL(scoped.url()).searchParams.get(key), key === "subscope" ? "gaya-torsi" : "torsi");
  longSubscope = true;
  const longScope = await open(390, "", "/services/turnaround-time?year=2026&lab=massa&cohort=pilot&subscope=gaya-torsi&chart=standards-delays&delayView=late&lateStage=3");
  await longScope.locator('[data-wide-selection="true"]').waitFor();
  const longLabBox = await longScope.getByRole("combobox", { name: "Laboratorium layanan", exact: true }).boundingBox();
  const longScopeBox = await longScope.getByRole("combobox", { name: "Sublingkup layanan", exact: true }).boundingBox();
  assert.ok(longScopeBox.y > longLabBox.y + longLabBox.height, "Long scope labels use the stacked fallback");
  assert.ok(await longScope.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  await longScope.screenshot({ path: evidence + "/tat-long-scope-390.png", fullPage: true, animations: "disabled" });
  longSubscope = false;
  productionSnapshot = true;
  const productionRoute = productionFixture.route;
  for (const width of [1440, 390]) {
    const production = await open(width, "", productionRoute);
    const summary = production.locator('[aria-label="Ringkasan hasil filter"]');
    await production.waitForFunction(() => document.querySelector('[aria-label="Ringkasan hasil filter"] strong')?.textContent === "80");
    assert.deepEqual(await summary.locator('article').allTextContents(), ["Order sesuai filter80", "Memiliki tahap terlambat80", "Memiliki perubahan target28"]);
    assert.equal(await production.getByRole("table").locator("tbody tr").count(), 10);
    if (width === 390) {
      const boxes = await summary.locator('article').evaluateAll(nodes => nodes.map(node => { const rect = node.getBoundingClientRect(); return { x: rect.x, y: rect.y, width: rect.width }; }));
      assert.ok(boxes.every(box => Math.abs(box.x - boxes[0].x) < 1 && Math.abs(box.width - boxes[0].width) < 1));
      assert.ok(boxes[1].y > boxes[0].y && boxes[2].y > boxes[1].y, "All three production metrics must form complete rows, not a 2+1 grid");
    }
    assert.ok(await production.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    await production.screenshot({ path: evidence + `/tat-production-default-${width}.png`, fullPage: true, animations: "disabled" });
    if (width === 390) {
      const shapes = production.getByRole("button", { name: /^Bentuk grafik / });
      for (const option of productionFixture.response.presentations) {
        await shapes.click();
        const requested = production.waitForResponse(response => response.url().includes('/api/table-view?') && new URL(response.url()).searchParams.get('presentation') === option.value && response.status() === 200);
        await production.getByRole("option", { name: option.label, exact: true }).click();
        await requested;
        await production.waitForFunction(() => !document.querySelector('[aria-label="Ringkasan hasil filter"]')?.closest('[aria-busy="true"]') && document.querySelector('[role="table"]')?.closest('[aria-busy]')?.getAttribute('aria-busy') === 'false');
        await production.getByRole("button", { name: "Bentuk grafik " + option.label, exact: true }).waitFor();
        assert.deepEqual(await summary.locator('strong').allTextContents(), ["80", "80", "28"]);
        assert.ok(await production.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
        if (option.value !== "bar") {
          const clipped = await production.locator('[class*="chartContent"]').evaluateAll(nodes => nodes.some(node => node.scrollHeight > node.clientHeight + 1));
          assert.equal(clipped, false, `${option.label} must render fully without a clipped chart viewport`);
        }
        if (["column", "doughnut"].includes(option.value)) {
          const readable = await production.locator('[data-responsive-standard-chart] svg text').evaluateAll(nodes => nodes.every(node => parseFloat(getComputedStyle(node).fontSize) * Math.abs(node.getScreenCTM().a) >= 11.9));
          assert.equal(readable, true, `${option.label} labels must retain native readable sizing`);
        }
        if (option.value === "bar") await production.locator('[data-chart-category="Massa"]').waitFor();
        await production.screenshot({ path: evidence + `/tat-production-${option.value}-390.png`, fullPage: true, animations: "disabled" });
      }
      await shapes.focus();
      await production.keyboard.press("ArrowDown");
      await production.getByRole("listbox", { name: "Bentuk grafik", exact: true }).waitFor();
      await production.keyboard.press("Escape");
      assert.equal(await shapes.evaluate(node => node === document.activeElement), true);
    }
  }
  productionSnapshot = false;
  for (const [field, total] of [["", "28"], ["panjang", "1"]]) {
    const other = await open(1440, "", "/services/turnaround-time?year=2026&cohort=year" + (field ? "&lab=" + field : ""));
    await other.waitForFunction(total => document.querySelector('[data-stage-delay-summary]')?.getAttribute('data-stage-delay-summary') === total, total);
    await other.locator('[data-chart="v2-stage-delays"]').getByRole("link", { name: /^Lihat data/ }).click();
    await other.getByRole("table").waitFor();
    assert.equal(new URL(other.url()).searchParams.get("lab"), field || null);
  }
  const filtered = await open(1440, "&tat=standards&subscope=gaya-torsi");
  await loaded(filtered);
  assert.equal(await filtered.locator('[data-chart="v2-stage-delays"] [data-chart-category]').count(), 5);
  assert.ok(calls.some(call => call.metric === "service-standards" && call.subscope === "gaya-torsi"));
  await filtered.getByRole("combobox", { name: "Sublingkup layanan", exact: true }).selectOption("");
  await loaded(filtered);
  await filtered.getByRole("combobox", { name: "Pelaksana individu", exact: true }).selectOption("900101");
  await filtered.getByText("Monitoring belum mendukung pilihan pengunduran atau pelaksana ini.", { exact: false }).waitFor();
  const empty = await open(390, "&cohort=year");
  await loaded(empty);
  await empty.goto(appURL + "/services/turnaround-time?year=2025&lab=massa&tat=standards&cohort=year");
  await empty.getByText("Belum tersedia monitoring untuk lab dan periode ini.", { exact: true }).waitFor();
  await empty.screenshot({ path: evidence + "/massa-standards-empty.png", fullPage: true });
  failStandards = true;
  const failure = await open(390);
  await failure.locator('[data-chart="v2-stage-delays"]').getByRole("alert").waitFor();
  failStandards = false;
  await failure.getByRole("button", { name: "Muat ulang monitoring", exact: true }).click();
  await loaded(failure);
  unpublished = true;
  const absent = await open(390);
  await absent.getByText("Belum ada monitoring yang dipublikasikan.", { exact: true }).waitFor();
  unpublished = false;

  // Same shared card structure as the other Services pages, with real production aggregates.
  overviewSnapshot = true;
  for (const field of ["", "massa"]) for (const width of [1440, 768, 390]) {
    const overview = await open(width, "", "/services/turnaround-time?year=2026" + (field ? "&lab=" + field : ""));
    const expected = overviewFixture.scopes[field || "mrb"];
    await overview.waitForFunction(orders => document.querySelector('[data-stage-delay-summary]')?.getAttribute('data-stage-delay-summary') === String(orders), expected.serviceStandardReview.orders);
    await overview.waitForFunction(events => document.querySelector('[data-target-history-summary]')?.getAttribute('data-target-history-summary') === String(events), expected.postponementReview.events);
    await overview.evaluate(() => document.fonts.ready);
    const cards = overview.locator("[data-insight-widget]");
    assert.equal(await cards.count(), 2);
    assert.equal(await cards.locator("dl").count(), 0, "Overview uses simple charts and notes, without KPI panels");
    assert.equal(await cards.locator('[data-chart-category]').count(), 13);
    await assertTimingCards(overview, { field }, query => productionServiceTimingResult(query, timingProductionFixture));
    const geometry = await cards.evaluateAll(nodes => nodes.map(node => {const r=node.getBoundingClientRect(), heading=node.querySelector("h3"), footer=node.lastElementChild;return {x:r.x,y:r.y,width:r.width,height:r.height,heading:getComputedStyle(heading).fontSize,footer:getComputedStyle(footer).justifyContent,icons:footer.querySelectorAll("svg").length};}));
    assert.ok(geometry.every(card => card.heading === "16px" && card.footer === "center" && card.icons === 2));
    if (width === 1440) assert.ok(Math.abs(geometry[0].width - geometry[1].width) < 1 && Math.abs(geometry[0].height - geometry[1].height) < 1);
    else assert.ok(geometry[1].y > geometry[0].y);
    assert.ok(await overview.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    const namesFit = await overview.locator('[data-chart="postponed-executors"] [data-chart-category]>span').evaluateAll(nodes => nodes.every(node => node.scrollHeight <= node.clientHeight + 1 && getComputedStyle(node).webkitLineClamp === "none"));
    assert.equal(namesFit, true, "Long executor names wrap without being clipped");
    await overview.screenshot({path:evidence + `/tat-reference-${field || "mrb"}-${width}.png`,fullPage:true,animations:"disabled"});
    if (field === "massa" && width === 390) {
      await overview.getByText("Cakupan monitoring", {exact:true}).click();
      await overview.locator('[data-chart="v2-stage-delays"] details').getByText(/Tahun pendaftaran 2026.*Snapshot SPARTA/).waitFor();
      assert.equal(await overview.locator('[data-chart="v2-stage-delays"] details li').count(), 5);
      await overview.screenshot({path:evidence + "/tat-reference-coverage-390.png",fullPage:true,animations:"disabled"});
      const executor = overview.locator('[data-chart="postponed-executors"] [data-chart-category]').first();
      assert.equal(await executor.getAttribute("aria-pressed"), "false");
      await executor.click();
      await overview.getByText("Monitoring belum mendukung pilihan pengunduran atau pelaksana ini.",{exact:false}).waitFor();
      await overview.waitForURL(url => JSON.parse(url.searchParams.get("explore") || "{}").person === expected.postponementExecutors[0].id);
      assert.equal(JSON.parse(new URL(overview.url()).searchParams.get("explore")).person, expected.postponementExecutors[0].id);
      await overview.waitForFunction(id => document.querySelector('[data-chart="postponed-executors"] [data-chart-id="' + id + '"]')?.getAttribute('aria-pressed') === 'true', expected.postponementExecutors[0].id);
      await assertTimingCards(overview, { field }, query => productionServiceTimingResult(query, timingProductionFixture));
      assert.ok(calls.filter(call => call.metric === "service-timing").every(call => !call.executorId && !call.explore));
    }
  }
  overviewSnapshot = false;
  // Timing cards use their own current canonical cohorts, not legacy certificate counts.
  for (const year of ["2025", "0", "2025,2026"]) {
    const timingPage = await open(390, "", "/services/turnaround-time?lab=massa&year=" + encodeURIComponent(year));
    const query = year.includes(",") ? { field: "massa", year: "0", years: year, compareYears: "1" } : { field: "massa", year };
    await assertTimingCards(timingPage, query);
    if (year !== "0") for (const timing of ["duration", "target", "measurement"]) {
      assert.ok((await timingPage.locator(`[data-chart="timing-${timing}"] h3`).innerText()).includes(year.replaceAll(",", ", ")));
    }
    await timingPage.screenshot({ path: evidence + "/tat-timing-" + year.replaceAll(",", "-") + "-390.png", fullPage: true, animations: "disabled" });
    await timingPage.context().close();
  }
  zeroLate = true;
  const zero = await open(390);
  await loaded(zero);
  assert.equal(await zero.locator('[data-chart="v2-stage-delays"] [data-chart-category]>strong').count(), 5);
  assert.ok((await zero.locator('[data-chart="v2-stage-delays"] [data-chart-category]>strong').allTextContents()).every(value => value === "0"));
  zeroLate = false;
  missingMonitoring = true;
  const missing = await open(390);
  await loaded(missing);
  assert.equal(await missing.locator('[data-chart="v2-stage-delays"] [data-chart-category]>strong').count(), 5);
  assert.ok((await missing.locator('[data-chart="v2-stage-delays"] [data-chart-category]>strong').allTextContents()).every(value => value === "–"));
  assert.equal(await missing.locator('[data-chart="v2-stage-delays"] button[data-chart-category]').count(),0);
  missingMonitoring = false;

  const backlogRoute = "/services/backlog-rate?year=2026&lab=massa";
  for (const width of [1440, 390]) {
    const backlog = await open(width, "", backlogRoute);
    const statusCard = backlog.locator('[data-chart="backlog-massa-v2-status"]');
    const ageCard = backlog.locator('[data-chart="backlog-massa-v2-age"]');
    await backlog.waitForFunction(() => document.querySelector('[data-chart="backlog-massa-v2-status"] dd')?.textContent === "27");
    assert.deepEqual(await statusCard.locator("dd").allTextContents(), ["27", "9", "6", "4"]);
    await backlog.getByRole("heading", { name: "Antrean layanan tersimpan", exact: true }).waitFor();
    const scope = ageCard.getByRole("combobox", { name: "Cakupan umur", exact: true });
    await scope.focus(); await backlog.keyboard.press("ArrowDown");
    assert.equal(await scope.inputValue(), "signed");
    await scope.selectOption("process-signed");
    assert.equal((await ageCard.locator("strong").allTextContents()).reduce((sum, value) => sum + Number(value), 0), 15);
    assert.ok(await backlog.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    await backlog.screenshot({ path: evidence + "/massa-backlog-" + width + ".png", fullPage: true, animations: "disabled" });
    await ageCard.getByRole("link", { name: "Lihat data Umur sejak daftar", exact: true }).click();
    await backlog.getByRole("table", { name: "Backlog Massa · SPARTA", exact: true }).waitFor();
    await backlog.getByRole("columnheader", { name: "ID sumber", exact: true }).waitFor();
    const selectedURL = new URL(backlog.url());
    assert.equal(selectedURL.searchParams.get("backlogScope"), "process-signed");
    assert.equal(selectedURL.searchParams.get("backlogPublication"), "ci-published-v2");
    await backlog.getByRole("button", { name: /^Rincian / }).first().click();
    const record = backlog.getByRole("dialog");
    await record.getByText("ci-published-v2", { exact: true }).waitFor();
    await backlog.keyboard.press("Escape");
    await record.waitFor({ state: "detached" });
    await backlog.getByRole("button", { name: "Export data", exact: true }).click();
    const download = backlog.waitForEvent("download");
    await backlog.getByRole("menuitem", { name: "CSV (.csv)", exact: true }).click();
    const file = await download;
    const exported = readFileSync(await file.path(), "utf8").trim().split(/\r?\n/);
    assert.equal(exported.length, 16);
    assert.ok(exported.slice(1).every(line => line.endsWith(",ci-published-v2,2026-11-06")));
    await backlog.screenshot({ path: evidence + "/massa-backlog-detail-" + width + ".png", fullPage: true, animations: "disabled" });
  }
  const backlogFiltered = await open(390, "&subscope=gaya-torsi", backlogRoute);
  await backlogFiltered.locator('[data-chart="backlog-massa-v2-status"]').waitFor();
  assert.ok(calls.some(call => call.metric === "backlog-v2" && call.subscope === "gaya-torsi"));
  const scopedDetail = await backlogFiltered.locator('[data-chart="backlog-massa-v2-status"] a').last().getAttribute("href");
  assert.equal(new URL(scopedDetail,appURL).searchParams.get("subscope"),"gaya-torsi");
  assert.deepEqual(errors, []);
  writeFileSync(evidence + "/verification.json", JSON.stringify({ source: fixture.source, pilot: fixture.expected, calls, errors, passed: true }, null, 2));
  console.log("Massa V2 standards and backlog: TAT grid, modal, registration cohort, age scope, detail provenance, CSV, keyboard, desktop/mobile and unavailable-scope states passed.");
} finally {
  await browser?.close();
  server?.kill();
  mock.close();
}

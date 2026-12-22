import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { cpSync, existsSync, mkdirSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";
import { serviceTimingResult, timingKinds, timingOverview } from "./fixtures/service-timing.mjs";
import { assertTimingCards } from "./service-timing.browser-helpers.mjs";

import { assertBrowserTestEnvironment } from "./browser-test-environment.mjs";
const appURL = "http://127.0.0.1:3401", apiURL = "http://127.0.0.1:8080";
assertBrowserTestEnvironment([appURL, apiURL]);
const evidence = "service-subscope-browser-evidence";
const labs = [
  { id: "10000000-0000-4000-8000-000000000002", code: "SNSU-MASSA", name: "Laboratorium SNSU Massa", field: "massa" },
  { id: "10000000-0000-4000-8000-000000000003", code: "SNSU-PANJANG", name: "Laboratorium SNSU Panjang", field: "panjang" },
  { id: "10000000-0000-4000-8000-000000000004", code: "SNSU-KELISTRIKAN", name: "Laboratorium SNSU Kelistrikan", field: "kelistrikan" },
];
const options = [
  { laboratoryId: labs[0].id, code: "gaya-torsi", name: "Gaya dan Torsi", measurements: [{ code: "gaya", name: "Gaya" }, { code: "torsi", name: "Torsi" }] },
  { laboratoryId: labs[0].id, code: "tekanan", name: "Tekanan", measurements: [] },
  { laboratoryId: labs[1].id, code: "dimensi", name: "Dimensi", measurements: [] },
  { laboratoryId: labs[2].id, code: "kelistrikan", name: "Kelistrikan", measurements: [] },
];
const fixtures = [
  { id: "force", field: "massa", subscope: "gaya-torsi", measurement: "gaya", person: "7", year: "2026" },
  { id: "torque", field: "massa", subscope: "gaya-torsi", measurement: "torsi", person: "8", year: "2026" },
  { id: "pressure", field: "massa", subscope: "tekanan", measurement: "", person: "7", year: "2026" },
  { id: "unknown", field: "massa", subscope: "unmapped", measurement: "", person: "7", year: "2026" },
  { id: "length", field: "panjang", subscope: "dimensi", measurement: "", person: "9", year: "2026" },
  { id: "electric", field: "kelistrikan", subscope: "kelistrikan", measurement: "", person: "10", year: "2026" },
];
const calls = [], errors = [];
let failOptions = false;
function people(rows) {
  return [...new Set(rows.map(row => row.person))].map(id => ({ id, name: "Pelaksana uji " + id, events: rows.filter(row => row.person === id).length, instruments: rows.filter(row => row.person === id).length }));
}
const mock = createServer((request, response) => {
  const url = new URL(request.url, apiURL), path = url.pathname.replace(/^\/main-portal/, "");
  const profile = request.headers.cookie?.includes("filter_profile=tk") ? "tk" : "mrb";
  function send(body, status = 200) {
    response.writeHead(status, { "Content-Type": "application/json", "Cache-Control": "no-store" });
    response.end(JSON.stringify(body));
  }
  if (path === "/api/auth/me") return send({ username: "ci-filter", dashboard: {revision: 0, panels: {}}, displayName: "Akun uji filter", role: profile === "tk" ? "snsu_tk_director" : "snsu_mrb_director", profile, sessionExpiresAt: "2099-12-31T00:00:00Z" });
  if (path === "/api/sistu/summary") {
    if (url.searchParams.get("projection") !== "options" || ["subscope", "measurement", "year"].some(key => url.searchParams.has(key))) {
      return send({ error: "Filter harus meminta pilihan tanpa memuat ringkasan" }, 400);
    }
    if (failOptions) return send({ error: "Pilihan sublingkup belum dapat dimuat" }, 503);
    const laboratories = labs.filter(lab => profile === "tk" ? lab.field === "kelistrikan" : lab.field !== "kelistrikan");
    return send({ laboratories, years: [2025, 2026], subscopes: { options: options.filter(option => laboratories.some(lab => lab.id === option.laboratoryId)) } });
  }
  const q = url.searchParams;
  if (path === "/api/cmc/insights") {
    const cmcLab = { ...labs[0], directorate: "SNSU_MRB" };
    const scoped = fixtures.filter(row => ["force", "torque", "pressure"].includes(row.id) && (!q.get("subscope") || q.get("subscope") === row.subscope) && (!q.get("measurement") || q.get("measurement") === row.measurement));
    return send({
      laboratories: [cmcLab], years: [2026], stock: q.has("subscope") ? [] : [{ laboratoryId: cmcLab.id, year: 2026, value: 3 }],
      records: scoped.map(row => ({ id: row.id, laboratoryId: cmcLab.id, submissionYear: 2026, events: [{ setsCurrent: true, status: "PUBLISHED" }] })),
      inventory: scoped.map(row => ({ identifier: "CI-" + row.id })), inventoryAsOf: "2026-09-23",
    });
  }
  if (path !== "/api/table-view") return send({});
  calls.push(Object.fromEntries(q));
  if (q.get("view") === "services" && q.get("metric") === "service-timing") {
    if (q.get("projection") === "timing-overview") {
      for (const key of ["timing", "group", "executorId", "customerType"]) assert.equal(q.has(key), false);
      return send(timingOverview(q));
    }
    assert.equal(q.get("group"), q.get("timing") === "duration" ? "Rentang durasi" : "Bidang");
    assert.equal(q.has("executorId"), false, "Timing observations do not inherit the executor selection");
    assert.equal(q.has("customerType"), false, "Unsupported origins cannot become timing totals");
    return send(serviceTimingResult(q));
  }
  if (q.get("view") === "validated" && q.get("metric") === "service-revisions") {
    const selected = Array.from({ length: 132 }, (_, index) => {
      const year = index < 20 ? "2026" : index < 37 ? "2025" : "2021";
      const month = index < 6 ? "02" : index < 10 ? "05" : index < 16 ? "08" : "11";
      const requestId = String(index === 1 ? 0 : index);
      return { id: "revision-" + index, requestId, certificate: "CI-REVISION-CERT-" + requestId,
        eventDate: year + "-" + (year === "2026" ? month : "07") + "-05",
        authorized: index === 19 ? "" : year + "-01-02",
        subscope: index === 19 ? "unmapped" : "gaya-torsi", measurement: index === 19 ? "" : "gaya" };
    }).filter(row => (!q.get("year") || q.get("year") === "0" || row.eventDate.startsWith(q.get("year") + "-"))
      && (!q.get("subscope") || row.subscope === q.get("subscope"))
      && (!q.get("measurement") || row.measurement === q.get("measurement")));
    const group = q.get("group") || "Triwulan";
    const buckets = new Map();
    for (const row of selected) {
      const label = group === "Triwulan" ? "TW " + Math.ceil(Number(row.eventDate.slice(5, 7)) / 3) : "Massa";
      buckets.set(label, (buckets.get(label) || 0) + 1);
    }
    const dates = selected.map(row => row.eventDate).sort();
    const columns = ["No. Sertifikat", "No. Order", "Bidang", "Tanggal Kejadian", "Tanggal Pengesahan", "ID Revisi", "ID Permohonan"];
    return send({ title: "Revisi sertifikat", sourceLabel: "SPARTA · riwayat revisi terpadu", dateLabel: "Tanggal kejadian",
      columns: columns.map(label => ({ label, type: label.startsWith("Tanggal") ? "date" : "text" })),
      records: selected.map(row => {
        const cells = [row.certificate, "CI-REVISION-ORDER", "Massa", row.eventDate, row.authorized, row.id, row.requestId];
        return { id: "revision:" + row.id, cells, details: columns.map((label, i) => ({ label, value: cells[i] })),
          sourceTable: "aktivitas_layanan", sourceId: row.id };
      }),
      total: selected.length, sourceTotal: selected.length, page: 1, pageSize: 100, undated: 0,
      groups: ["Triwulan", "Bidang"], facets: [], numericFilters: [], metrics: [],
      period: { label: q.get("year") === "0" ? "Riwayat revisi · 2021–2026" : "Revisi " + q.get("year"),
        years: [...new Set(selected.map(row => row.eventDate.slice(0, 4)))], firstDate: dates[0], lastDate: dates.at(-1), basis: "Tanggal revisi" },
      chart: { title: "Revisi sertifikat", group, groupLabel: group, valueLabel: "Jumlah kejadian revisi",
        type: group === "Triwulan" ? "column" : "bar", currency: false,
        points: [...buckets].map(([label, value]) => ({ label, value })) },
    });
  }
  const base = fixtures.filter(row => (!q.get("field") || row.field === q.get("field")) && (!q.get("subscope") || row.subscope === q.get("subscope")) && (!q.get("measurement") || row.measurement === q.get("measurement")) && (q.get("year") === "0" || !q.get("year") || row.year === q.get("year")));
  const rows = base.filter(row => !q.get("executorId") || row.person === q.get("executorId"));
  const group = q.get("group") || "Bidang", count = rows.length;
  if (q.get("view") === "services" && q.get("metric")?.startsWith("customer-")) {
    const origin = row => row.id === "force" || row.id === "pressure" ? "external" : row.id === "torque" ? "internal" : "unknown";
    const selected = rows.filter(row => !q.get("customerType") || q.get("customerType") === origin(row));
    const metric=q.get("metric"), orders=["customer-orders","customer-locations"].includes(metric);
    const aggregate=["customer-frequency","customer-contribution","customer-billing"].includes(metric);
    const amount=row=>row.id==="force"?1250000:row.id==="torque"?0:null;
    const relation=row=>({external:"Eksternal",internal:"Internal/antar lab",unknown:"Tidak diketahui"})[origin(row)];
    const owner=row=>"Pemilik order "+row.id;
    const columns=orders?["No. Order","Nama Pemilik","Alamat Pemilik","Jenis Pelanggan","Provinsi","Tanggal Daftar","No. Sertifikat","Tanggal Pengesahan"]
      :aggregate?["Nama Pemilik","Tahun","Jumlah Sertifikat","Nilai Tagihan","Kelompok Pelanggan","Tagihan Terisi","Tagihan Belum Tercatat","Jenis Pelanggan"]
      :["No. Sertifikat","No. Order","Nama Pemilik","Alamat Pemilik","Jenis Pelanggan","Instansi","Kategori Instansi","Tanggal Pengesahan","Nilai Tagihan","Rentang Tagihan","Provinsi","Tanggal Daftar"];
    const records=selected.map(row=>{
      const value=amount(row), tier=value===null?"Tagihan belum lengkap":"1–5";
      const cells=orders?[row.id==="unknown"?"":"CI-"+row.id,owner(row),"Alamat order Jakarta",relation(row),"DKI Jakarta","2026-10-30","CI-CERT-"+row.id,"2026-11-06"]
        :aggregate?[owner(row),"2026",1,value,tier,value===null?0:1,value===null?1:0,relation(row)]
        :["CI-CERT-"+row.id,"CI-"+row.id,owner(row),"Alamat order Jakarta",relation(row),"Instansi uji","Swasta","2026-11-06",value,value===null?"Belum tercatat":"<5 juta","DKI Jakarta","2026-10-30"];
      return {id:(orders?"request:":aggregate?"service-customer:":"certificate:")+row.id,cells,
        details:[...columns.map((label,i)=>({label,value:cells[i]===null?"":String(cells[i])})),{label:"Nama pada Master Pemilik",value:"Master berbeda"},{label:"ID Master Pemilik (sumber)",value:"18446744073709551615"}],sourceTable:"permohonan_layanan",sourceId:row.id};
    });
    const buckets=new Map();
    for(const row of selected){const label=group==="Provinsi"?"DKI Jakarta":group==="Jenis Pelanggan"?relation(row):group==="Kelompok Pelanggan"?"1–5":group==="Rentang Tagihan"?"Belum tercatat":group==="Instansi"?"Instansi uji":owner(row);buckets.set(label,(buckets.get(label)||0)+(q.get("value")==="amount"?(amount(row)||0):1));}
    return send({title:"Pelanggan layanan Massa",sourceLabel:"SPARTA · pelanggan layanan terpadu",dateLabel:orders?"Tanggal daftar":"Tanggal pengesahan",columns:columns.map(label=>({label,type:label.includes("Tanggal")?"date":label==="Nilai Tagihan"?"currency":/Jumlah|Terisi|Tercatat/.test(label)?"number":"text"})),records,
      total:selected.length,sourceTotal:selected.length,page:1,pageSize:100,undated:0,groups:[...new Set([group,"Nama Pemilik","Jenis Pelanggan"])],facets:[],numericFilters:[],metrics:[],
      customerReview:{records:selected.length,namesPerYear:selected.length,priceKnown:selected.filter(row=>amount(row)!==null).length,priceMissing:selected.filter(row=>amount(row)===null).length,ownerMissing:0,addressMissing:0,unmappedProvince:0},
      period:{label:"Data 2026",years:["2026"],basis:orders?"Tanggal daftar":"Tanggal pengesahan",lastDate:orders?"2026-10-30":"2026-11-06"},
      chart:{title:"Pelanggan layanan Massa",group,groupLabel:group,valueLabel:orders?"Jumlah permohonan":"Jumlah sertifikat",type:q.get("chartType")||"bar",currency:q.get("value")==="amount",points:[...buckets].map(([label,value])=>({label,value}))}});
  }
  if (q.get("view") === "history" && q.get("metric") === "service-certificates") {
    const dates = { force: "2026-02-05", torque: "2026-10-23", pressure: "2026-11-03" };
    const selected = rows.filter(row => dates[row.id] && (!q.get("customerType") || q.get("customerType") === (row.id === "force" ? "external" : "unknown")));
    const recorded = selected.map(row => dates[row.id]).sort();
    const columns = ["No. Sertifikat", "No. Order", "Bidang", "Jenis Pelanggan", "Tanggal Pengesahan"];
    const buckets = new Map();
    for (const day of recorded) {
      const label = group === "Triwulan" ? "TW " + Math.ceil(Number(day.slice(5, 7)) / 3)
        : group === "Bulan" ? day.slice(0, 7) : group === "Tahun" ? day.slice(0, 4) : "Massa";
      buckets.set(label, (buckets.get(label) || 0) + 1);
    }
    const labels = group === "Triwulan" ? ["TW 1", "TW 2", "TW 3", "TW 4"] : [...buckets.keys()];
    return send({ title: "Sertifikat Massa", sourceLabel: "SPARTA · data layanan terpadu", dateLabel: "Tanggal pengesahan",
      columns: columns.map(label => ({ label, type: label.startsWith("Tanggal") ? "date" : "text" })),
      records: selected.map(row => ({ id: "certificate:" + row.id,
        cells: ["CI-CERT-" + row.id, "CI-" + row.id, "Massa", row.id === "force" ? "Eksternal" : "Tidak diketahui", dates[row.id]],
        details: [{ label: "ID Permohonan", value: row.id }, { label: "Tanggal Pengesahan", value: dates[row.id] }], sourceTable: "permohonan_layanan", sourceId: row.id })),
      total: selected.length, sourceTotal: selected.length, page: 1, pageSize: 25, undated: 0, groups: [group], facets: [], numericFilters: [], metrics: [],
      period: { label: "Pengesahan 2026", years: ["2026"], basis: "Tanggal pengesahan", lastDate: recorded.at(-1) },
      chart: { title: "Sertifikat Massa", group, groupLabel: group, valueLabel: "Jumlah sertifikat", type: q.get("chartType") || "bar", currency: false,
        points: labels.map(label => ({ label, value: buckets.get(label) || 0, missing: !buckets.has(label) })) },
    });
  }
  if (q.get("view") === "services" && q.get("metric") === "operations") {
    const labels = { "measurement-start": "Mulai pengukuran", "measurement-finish": "Selesai pengukuran", report: "Selesai laporan", supervision: "Penyeliaan", authorization: "Pengesahan", handover: "Serah alat" };
    const phase = q.get("phase"), label = labels[phase];
    const dates = { force: "2026-01-05", torque: "2026-02-06", pressure: "2026-02-09", unknown: "2026-03-04" };
    const selected = rows.filter(row => dates[row.id] && !(phase === "handover" && row.id === "unknown"));
    const months = {};
    for (const row of selected) { const month = dates[row.id].slice(0,7); months[month] = (months[month] || 0) + 1; }
    return send({title: label+" per bulan · Massa", sourceLabel: "Fixture tanggal tahap", dateLabel: "Tanggal "+label,
      columns: ["No. Order","Alat / Skema","Bidang","Status SPARTA","Tanggal Daftar","Tanggal Tahap"].map(label=>({label,type:label.startsWith("Tanggal")?"date":"text"})),
      records: selected.map(row=>({id:"operation:"+phase+":"+row.id,cells:["CI-"+row.id,"Alat uji","Massa","Status uji","2025-12-01",dates[row.id]],details:[{label:"ID Permohonan",value:row.id}],sourceTable:"ci_fixture",sourceId:row.id})),
      total:selected.length,sourceTotal:selected.length,page:1,pageSize:25,undated:0,metrics:[],groups:["Bulan"],facets:[],numericFilters:[],
      period:{label:"Tanggal tahap 2026",years:["2026"],basis:"Tanggal tahap; pendaftaran dapat berbeda tahun"},
      chart:{title:label,group:"Bulan",groupLabel:"Bulan",valueLabel:"order",type:"bar",currency:false,points:Object.entries(months).map(([label,value])=>({label,value}))}});
  }
  const review = { events: count, instruments: count, repeatedInstruments: 0, frequency: count ? [{ events: 1, instruments: count }] : [], executors: people(rows), stages: [], personEventPairs: count, sharedEvents: 0, unidentifiedEvents: 0, boundedStageEvents: 0,
    monthly: count ? [{ month: "2026-04", events: count }] : [], extensionBins: [{ label: "8–14", events: count }], medianExtensionDays: count ? 13 : null, extensionEvents: count, undatedEvents: 0, firstDate: count ? "2026-04-01" : "", lastDate: count ? "2026-04-01" : "", lastMonthPartial: false };
  return send({ title: "Data uji filter", sourceLabel: "Fixture CI", dateLabel: "Tanggal kejadian", columns: [{ label: "No. Order", type: "text" }, { label: "Bidang", type: "text" }],
    records: rows.map(row => ({ id: row.id, cells: ["CI-" + row.id, row.field], details: [{ label: "ID Permohonan", value: row.id },
      ...(q.get("view") === "services" && q.get("metric") === "requests" && row.id === "unknown" ? [
        { label: "No. Sertifikat Sumber", value: "CI-CERT-unknown" }, { label: "Tanggal Pengesahan Sumber", value: "" },
      ] : [])], sourceTable: "ci_fixture", sourceId: row.id })),
    total: count, sourceTotal: count, page: 1, pageSize: 25, undated: 0, metrics: [], groups: [group], facets: [], numericFilters: [],
    period: { label: q.get("year") === "0" ? "Semua tahun" : q.get("year") || "2026", years: ["2025", "2026"], basis: "Data uji",
      ...(count && q.get("view") === "history" ? { lastDate: "2026-09-18" } : {}),
      ...(count && q.get("view") === "sparta" ? { lastDate: "2026-07-31" } : {}) },
    chart: { title: "Data uji filter", group, groupLabel: group, valueLabel: "catatan", type: "bar", currency: false, points: count ? [{ label: "Fixture terpilih", value: count }] : [] },
    ...(q.get("view") === "deadlines" ? { postponementReview: review, postponementExecutors: people(base) } : {}),
    ...(q.get("metric") === "request-outcomes" ? { outcomeContext: { population: base.length, years: [2025, 2026], labs: ["massa"] } } : {}),
    ...(q.get("view") === "services" && q.get("metric") === "requests" && q.get("field") === "massa" ? { serviceOperationsReview: { orders: rows.length, currentSnapshot: rows.filter(row => row.id !== "unknown").length, historicalOnly: rows.filter(row => row.id === "unknown").length, withoutOrderNumber: 0 } } : {}),
  });
});

let server, browser;
try {
  mkdirSync(evidence, { recursive: true });
  cpSync(".next/static", ".next/standalone/.next/static", { recursive: true });
  if (existsSync("public")) cpSync("public", ".next/standalone/public", { recursive: true });
  await new Promise((resolve, reject) => { mock.once("error", reject); mock.listen(8080, "127.0.0.1", resolve); });
  server = spawn(process.execPath, [".next/standalone/server.js"], { env: { ...process.env, PORT: "3401", HOSTNAME: "127.0.0.1", API_INTERNAL_URL: apiURL }, stdio: "inherit" });
  for (let i = 0; i < 100; i++) {
    if (await fetch(appURL + "/login").then(response => response.ok).catch(() => false)) break;
    if (i === 99 || server.exitCode !== null) throw new Error("Compiled portal did not start.");
    await pause(200);
  }
  browser = await chromium.launch({ headless: true });
  async function open(width, profile = "mrb", path = "/services/turnaround-time?year=2026&lab=massa&tat=targets", scopeControl = "Sublingkup layanan") {
    const context = await browser.newContext({ viewport: { width, height: 1000 }, locale: "id-ID", isMobile: width < 500 });
    await context.addCookies([{ name: "satusnsu_main_session", value: "ci-fixture", url: appURL }, { name: "filter_profile", value: profile, url: appURL }]);
    const page = await context.newPage();
    page.on("pageerror", error => errors.push(error.message));
    await page.goto(appURL + path);
    const featurePath = new URL(path, appURL).pathname;
    assert.equal(new URL(page.url()).pathname, `/dashboard/${profile}${featurePath}`);
    await page.waitForFunction(name => document.querySelector('[aria-label="' + CSS.escape(name) + '"]')?.disabled === false, scopeControl);
    return page;
  }
  const apiResponse = (page, expected, action, path = "/api/table-view") => {
    const waiting = page.waitForResponse(response => {
      const url = new URL(response.url());
      return url.pathname === path && Object.entries(expected).every(([key, value]) => url.searchParams.get(key) === value);
    });
    return Promise.all([waiting, action()]).then(([response]) => { assert.equal(response.status(), 200); return response.json(); });
  };
  const control = (page, name) => page.getByRole("combobox", { name, exact: true });
  async function assertOneRow(page, names) {
    // Measure one animation frame. Separate protocol reads can sample different
    // points of the shared 160ms entry animation and falsely split one row.
    const boxes = await page.evaluate(names => names.map(name => {
      const element = document.querySelector('select[aria-label="' + CSS.escape(name) + '"]');
      if (!element) return null;
      const { x, y, width, height } = element.getBoundingClientRect();
      return { x, y, width, height };
    }), names);
    assert.ok(boxes.every((box, i) => box && Math.abs(box.y - boxes[0].y) <= 1 && (i === 0 || box.x > boxes[i - 1].x)), JSON.stringify(boxes));
  }
  async function expectEvents(page, count) {
    await page.waitForFunction(expected => document.querySelector('[data-target-history-summary]')?.getAttribute('data-target-history-summary') === String(expected), count);
  }
  async function settled(page) {
    await page.waitForFunction(() => !document.querySelector('[aria-label="Pilihan layanan laboratorium"][aria-busy="true"]') && !document.querySelector('[data-director-analysis] [inert]'));
    await page.evaluate(() => document.fonts.ready);
  }
  async function readyCards(page, count) {
    const cards = page.locator("article[data-chart]");
    await page.waitForFunction(count => document.querySelectorAll("article[data-chart]").length === count, count);
    for(const card of await cards.all()) {
      await card.scrollIntoViewIfNeeded();
      const id = await card.getAttribute("data-chart");
      await page.waitForFunction(id=>document.querySelector('article[data-chart="'+CSS.escape(id)+'"]')?.getAttribute("aria-busy")==="false",id);
      assert.equal(await card.getByRole("alert").count(),0,id);
    }
    await settled(page);
    assert.equal(await page.getByText("Memuat diagram…",{exact:true}).count(),0);
    await page.evaluate(()=>window.scrollTo(0,0));
  }
  const desktop = await open(1440);
  await expectEvents(desktop, 4);
  await assertTimingCards(desktop, { field: "massa" });
  assert.equal(await desktop.getByRole("combobox", { name: /Laboratorium/ }).count(), 1);
  await assertOneRow(desktop, ["Laboratorium layanan", "Sublingkup layanan", "Pelaksana individu"]);
  await apiResponse(desktop, { view: "deadlines", field: "massa", subscope: "gaya-torsi" }, () => control(desktop, "Sublingkup layanan").selectOption("gaya-torsi"));
  await expectEvents(desktop, 2);
  await apiResponse(desktop, { view: "deadlines", subscope: "gaya-torsi", measurement: "torsi" }, () => control(desktop, "Detail pengukuran layanan").selectOption("torsi"));
  await desktop.waitForURL(url => url.searchParams.get("measurement") === "torsi");
  await expectEvents(desktop, 1);
  await settled(desktop);
  await assertOneRow(desktop, ["Laboratorium layanan", "Sublingkup layanan", "Detail pengukuran layanan", "Pelaksana individu"]);
  await control(desktop, "Sublingkup layanan").focus();
  await desktop.keyboard.press("Tab");
  assert.equal(await desktop.evaluate(() => document.activeElement.getAttribute("aria-label")), "Detail pengukuran layanan");
  await desktop.keyboard.press("Tab");
  assert.equal(await desktop.evaluate(() => document.activeElement.getAttribute("aria-label")), "Pelaksana individu");
  await desktop.screenshot({ path: evidence + "/tat-desktop.png", fullPage: true, animations: "disabled" });
  await apiResponse(desktop, { view: "deadlines", measurement: "torsi", executorId: "8" }, () => control(desktop, "Pelaksana individu").selectOption("8"));
  await desktop.waitForURL(url => JSON.parse(url.searchParams.get("explore") || "{}").person === "8");
  assert.equal(new URL(desktop.url()).searchParams.get("subscope"), "gaya-torsi");
  await apiResponse(desktop, { view: "deadlines", measurement: "torsi", executorId: "8" }, () => desktop.locator('[data-chart="postponed-executors"]').getByRole("link", { name: /Lihat data/ }).click());
  await desktop.waitForURL(url => /^postponed-/.test(url.searchParams.get("chart") || ""));
  await desktop.getByRole("link", { name: "Ringkasan Turnaround Time", exact: true }).click();
  await desktop.waitForURL(url => !url.searchParams.has("chart"));
  await expectEvents(desktop, 1);
  assert.equal(await control(desktop, "Detail pengukuran layanan").inputValue(), "torsi");
  await apiResponse(desktop, { view: "deadlines", measurement: "torsi", year: "2025" }, () => control(desktop, "Tahun ringkasan").selectOption("2025"));
  await desktop.waitForURL(url => url.searchParams.get("year") === "2025");
  await expectEvents(desktop, 0);
  await desktop.getByText("Tidak ada kejadian sesuai filter.").first().waitFor();
  await apiResponse(desktop, { view: "deadlines", measurement: "torsi", year: "2026" }, () => control(desktop, "Tahun ringkasan").selectOption("2026"));
  await desktop.waitForURL(url => url.searchParams.get("year") === "2026");
  await expectEvents(desktop, 1);
  await apiResponse(desktop, { view: "deadlines", field: "panjang" }, () => control(desktop, "Laboratorium layanan").selectOption("SNSU-PANJANG"));
  await desktop.waitForURL(url => url.searchParams.get("lab") === "SNSU-PANJANG");
  await expectEvents(desktop, 1);
  for (const key of ["subscope", "measurement", "explore"]) assert.equal(new URL(desktop.url()).searchParams.has(key), false);
  assert.equal(await control(desktop, "Detail pengukuran layanan").count(), 0);

  const mobile = await open(390, "mrb", "/services/turnaround-time?year=2026&lab=massa&subscope=gaya-torsi&measurement=torsi");
  await expectEvents(mobile, 1);
  await assertTimingCards(mobile, { field: "massa", subscope: "gaya-torsi", measurement: "torsi" });
  await settled(mobile);
  assert.equal(await mobile.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), true);
  await mobile.screenshot({ path: evidence + "/tat-mobile.png", fullPage: true, animations: "disabled" });
  await apiResponse(mobile, { view: "deadlines", subscope: "unmapped" }, () => control(mobile, "Sublingkup layanan").selectOption("unmapped"));
  await mobile.waitForURL(url => url.searchParams.get("subscope") === "unmapped");
  await expectEvents(mobile, 1);
  await assertTimingCards(mobile, { field: "massa", subscope: "unmapped" });
  assert.equal(new URL(mobile.url()).searchParams.has("measurement"), false);
  const tk = await open(1280, "tk", "/services/turnaround-time?year=2026&lab=kelistrikan");
  await expectEvents(tk, 1);
  await assertTimingCards(tk, { field: "kelistrikan", directorate: "tk" }, serviceTimingResult, 1);
  assert.equal(await control(tk, "Laboratorium layanan").locator("option").count(), 2);
  await apiResponse(tk, { view: "deadlines", field: "kelistrikan", subscope: "kelistrikan" }, () => control(tk, "Sublingkup layanan").selectOption("kelistrikan"));
  await tk.waitForURL(url => url.searchParams.get("subscope") === "kelistrikan");
  await expectEvents(tk, 1);
  await assertTimingCards(tk, { field: "kelistrikan", directorate: "tk", subscope: "kelistrikan" }, serviceTimingResult, 1);

  for (const width of [1440, 390]) {
    const startOfVisit = calls.length;
    const timingPage = await open(width, "mrb", "/services/turnaround-time?year=2026&lab=massa&subscope=gaya-torsi&measurement=torsi");
    const query = { field: "massa", subscope: "gaya-torsi", measurement: "torsi" };
    await expectEvents(timingPage, 1);
    await assertTimingCards(timingPage, query);
    const timingReads = calls.slice(startOfVisit).filter(call => call.metric === "service-timing" && call.projection !== "years");
    assert.deepEqual(timingReads.map(call => call.projection), ["timing-overview"], "Three cards share a single scoped request");
    // A person can filter target-change history without narrowing the timing cohort.
    await apiResponse(timingPage, { view: "deadlines", executorId: "8" }, () => control(timingPage, "Pelaksana individu").selectOption("8"));
    await timingPage.waitForURL(url => JSON.parse(url.searchParams.get("explore") || "{}").person === "8");
    await assertTimingCards(timingPage, query);
    for (const timing of timingKinds) {
      const card = timingPage.locator(`[data-chart="timing-${timing}"]`);
      const footer = card.getByRole("link", { name: /^Lihat data/ });
      const destination = new URL(await footer.getAttribute("href"), appURL);
      for (const [key, value] of Object.entries({ year: "2026", lab: "massa", subscope: "gaya-torsi", measurement: "torsi", chart: "timing-" + timing })) assert.equal(destination.searchParams.get(key), value);
      assert.equal(destination.searchParams.has("explore"), false);
      const data = await apiResponse(timingPage, { view: "services", metric: "service-timing", timing, ...query }, async () => {
        await footer.focus();
        await timingPage.keyboard.press("Enter");
      });
      assert.equal(data.serviceTimingReview.unit, "order");
      await timingPage.waitForURL(url => url.searchParams.get("chart") === "timing-" + timing);
      await timingPage.getByRole("columnheader", { name: "Order", exact: true, includeHidden: true }).waitFor({ state: "attached" });
      await timingPage.getByRole("table").locator("tbody tr").first().waitFor();
      assert.equal(await timingPage.locator('article[data-chart="postponed-executors"]').count(), 0);
      await timingPage.getByRole("link", { name: "Ringkasan Turnaround Time", exact: true }).click();
      await timingPage.waitForURL(url => !url.searchParams.has("chart") && url.searchParams.get("subscope") === "gaya-torsi" && url.searchParams.get("measurement") === "torsi");
      await assertTimingCards(timingPage, query);
    }
    const preview = timingPage.locator('[data-chart="timing-duration"] [data-dashboard-chart-preview]');
    await apiResponse(timingPage, { view: "services", metric: "service-timing", timing: "duration", ...query }, async () => {
      await preview.focus();
      await timingPage.keyboard.press("Enter");
    });
    await timingPage.getByRole("link", { name: "Ringkasan Turnaround Time", exact: true }).click();
    await assertTimingCards(timingPage, query);
    await timingPage.screenshot({ path: evidence + "/tat-timing-scoped-" + width + ".png", fullPage: true, animations: "disabled" });
    await timingPage.context().close();
  }
  const invalidTiming = await open(390, "mrb", "/services/turnaround-time?year=2026&lab=massa&subscope=tekanan");
  await assertTimingCards(invalidTiming, { field: "massa", subscope: "tekanan" });
  assert.equal(await invalidTiming.locator('[data-service-timing-review][data-timing-valid="0"][data-timing-invalid="1"]').count(), 3);
  await invalidTiming.screenshot({ path: evidence + "/tat-timing-invalid-390.png", fullPage: true, animations: "disabled" });
  await invalidTiming.context().close();
  const beforeUnsupportedTiming = calls.length;
  const unsupportedTiming = await open(390, "mrb", "/services/turnaround-time?year=2026&lab=massa&subscope=gaya-torsi&customerType=external");
  for (const timing of timingKinds) {
    const card = unsupportedTiming.locator(`[data-chart="timing-${timing}"]`);
    await card.getByText("Analisis durasi belum mendukung filter asal pelanggan ini.", { exact: true }).waitFor();
    assert.equal(await card.locator("[data-service-timing-review]").count(), 0, "Unsupported context never shows unfiltered timing coverage");
    const href = new URL(await card.getByRole("link", { name: /^Lihat data/ }).getAttribute("href"), appURL);
    assert.equal(href.searchParams.get("customerType"), "external", "Navigation must preserve the blocked context instead of silently removing it");
  }
  assert.equal(calls.slice(beforeUnsupportedTiming).filter(call => call.metric === "service-timing" && call.year === "2026").length, 0);
  await unsupportedTiming.screenshot({ path: evidence + "/tat-timing-unsupported-origin-390.png", fullPage: true, animations: "disabled" });
  await unsupportedTiming.context().close();

  for (const slug of ["backlog-rate", "operations", "certificate-accuracy"]) {
    const page = await open(1440, "mrb", "/services/" + slug + "?year=2026&lab=massa&subscope=gaya-torsi&measurement=torsi");
    if (slug === "certificate-accuracy") {
      await readyCards(page, 2);
      assert.equal(await page.locator('[data-chart][data-visual-type="empty"]').count(), 2);
    } else {
      await page.waitForFunction(() => !!document.querySelector('[data-chart][data-visual-type="metric"]'));
    }
    assert.equal(await control(page, "Detail pengukuran layanan").inputValue(), "torsi");
    await settled(page);
    await page.screenshot({ path: evidence + "/" + slug + "-desktop.png", fullPage: true, animations: "disabled" });
    const view = slug === "certificate-accuracy" ? "validated" : "services";
    await apiResponse(page, { field: "massa", subscope: "gaya-torsi", measurement: "torsi", view }, () => page.getByRole("link", { name: /Lihat data/ }).first().click());
    await page.waitForURL(url => !!url.searchParams.get("chart"));
    assert.equal(new URL(page.url()).searchParams.get("measurement"), "torsi");
    await page.getByRole("link", { name: /Ringkasan / }).first().click();
    await page.waitForURL(url => !url.searchParams.has("chart"));
    assert.equal(new URL(page.url()).searchParams.get("subscope"), "gaya-torsi");
  }
  for (const width of [1440, 390]) {
    const certificates = await open(width, "mrb", "/services/certificate-issued?year=2026&lab=massa");
    const note = certificates.getByRole("complementary", { name: "Sumber data sertifikat Massa" });
    await note.waitFor();
    await readyCards(certificates, 4);
    const quarter = certificates.locator('[data-chart="history-quarter-issued"]');
    assert.equal(await quarter.locator("time").getAttribute("datetime"), "2026-11-03");
    await certificates.screenshot({ path: evidence + "/certificates-massa-" + width + ".png", fullPage: true, animations: "disabled" });
    await apiResponse(certificates, { view: "history", metric: "service-certificates", field: "massa", subscope: "gaya-torsi" },
      () => control(certificates, "Sublingkup layanan").selectOption("gaya-torsi"));
    await apiResponse(certificates, { metric: "service-certificates", measurement: "torsi" },
      () => control(certificates, "Detail pengukuran layanan").selectOption("torsi"));
    await apiResponse(certificates, { metric: "service-certificates", customerType: "unknown", measurement: "torsi" },
      () => control(certificates, "Asal pelanggan").selectOption("unknown"));
    await readyCards(certificates, 4);
    assert.equal(await quarter.locator("time").getAttribute("datetime"), "2026-10-23");
    assert.equal(await certificates.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), true);
    await certificates.screenshot({ path: evidence + "/certificates-massa-filtered-" + width + ".png", fullPage: true, animations: "disabled" });
    const detail = await apiResponse(certificates, { metric: "service-certificates", year: "2026", subscope: "gaya-torsi", measurement: "torsi", customerType: "unknown" },
      () => quarter.getByRole("link", { name: /Lihat data/ }).click());
    assert.equal(detail.total, 1);
    await certificates.waitForURL(url => url.searchParams.get("chart") === "history-quarter-issued" && url.searchParams.get("measurement") === "torsi" && url.searchParams.get("customerType") === "unknown");
    await certificates.getByRole("button", { name: /Rincian CI-CERT-torque/ }).click();
    const drawer = certificates.getByRole("dialog", { name: "CI-CERT-torque" });
    await drawer.getByText("ID Permohonan", { exact: true }).waitFor();
    await certificates.keyboard.press("Escape");
    await drawer.waitFor({ state: "hidden" });
    await certificates.getByRole("link", { name: "Ringkasan Sertifikat & penyelesaian", exact: true }).click();
    await certificates.waitForURL(url => !url.searchParams.has("chart") && url.searchParams.get("measurement") === "torsi" && url.searchParams.get("customerType") === "unknown");
    await certificates.context().close();
  }
  const missingDate = await open(390, "mrb", "/services/operations?year=2026&lab=massa&subscope=unmapped&chart=services-requests-Bidang-count-");
  await missingDate.getByRole("button", { name: /Rincian CI-unknown/ }).click();
  const missingDateDrawer = missingDate.getByRole("dialog", { name: "CI-unknown" });
  await missingDateDrawer.getByText("Belum tercatat", { exact: true }).waitFor();
  await missingDate.context().close();
  for (const width of [1440, 390]) {
    const revisions = await open(width, "mrb", "/services/certificate-accuracy?year=2026&lab=massa");
    await readyCards(revisions, 2);
    await revisions.getByRole("complementary", { name: "Sumber data revisi Massa" }).waitFor();
    const total = revisions.locator('[data-chart="validated-revisi-lab"]');
    const quarter = revisions.locator('[data-chart="validated-revisi"]');
    await total.getByText("20", { exact: true }).waitFor();
    assert.equal(await quarter.locator("time").getAttribute("datetime"), "2026-11-05");
    await revisions.screenshot({ path: evidence + "/revisions-massa-2026-" + width + ".png", fullPage: true, animations: "disabled" });
    await apiResponse(revisions, { metric: "service-revisions", field: "massa", year: "0", group: "Triwulan" },
      () => control(revisions, "Tahun ringkasan").selectOption("0"));
    await readyCards(revisions, 2);
    await total.getByText("132", { exact: true }).waitFor();
    await revisions.screenshot({ path: evidence + "/revisions-massa-all-years-" + width + ".png", fullPage: true, animations: "disabled" });
    const all = await apiResponse(revisions, { metric: "service-revisions", year: "0", group: "Triwulan" },
      () => quarter.getByRole("link", { name: /Lihat data/ }).click());
    assert.equal(all.total, 132);
    await revisions.getByRole("link", { name: "Ringkasan Certificate Accuracy", exact: true }).click();
    await revisions.waitForURL(url => !url.searchParams.has("chart"));
    await apiResponse(revisions, { metric: "service-revisions", year: "2025" },
      () => control(revisions, "Tahun ringkasan").selectOption("2025"));
    await readyCards(revisions, 2);
    await total.getByText("17", { exact: true }).waitFor();
    await apiResponse(revisions, { metric: "service-revisions", year: "2026" },
      () => control(revisions, "Tahun ringkasan").selectOption("2026"));
    await apiResponse(revisions, { metric: "service-revisions", year: "2026", subscope: "gaya-torsi" },
      () => control(revisions, "Sublingkup layanan").selectOption("gaya-torsi"));
    await readyCards(revisions, 2);
    await total.getByText("19", { exact: true }).waitFor();
    const detail = await apiResponse(revisions, { metric: "service-revisions", year: "2026", subscope: "gaya-torsi" },
      () => quarter.getByRole("link", { name: /Lihat data/ }).click());
    assert.equal(detail.total, 19);
    await revisions.getByRole("button", { name: /Rincian CI-REVISION-CERT-/ }).first().click();
    const drawer = revisions.getByRole("dialog");
    await drawer.getByText("ID Revisi", { exact: true }).waitFor();
    await drawer.getByText("ID Permohonan", { exact: true }).waitFor();
    await revisions.keyboard.press("Escape");
    await drawer.waitFor({ state: "hidden" });
    await revisions.getByRole("link", { name: "Ringkasan Certificate Accuracy", exact: true }).click();
    await revisions.waitForURL(url => !url.searchParams.has("chart") && url.searchParams.get("subscope") === "gaya-torsi");
    assert.equal(await revisions.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), true);
    await revisions.context().close();
  }
  for (const width of [1440, 390]) {
    const started = calls.length;
    const customers = await open(width, "mrb", "/services/customers?year=2026&lab=massa", "Laboratorium SNSU MRB");
    await readyCards(customers, 12);
    assert.equal(await control(customers, "Laboratorium SNSU MRB").inputValue(), "massa");
    await customers.getByRole("complementary", { name: "Sumber data pelanggan Massa" }).waitFor();
    assert.equal(await customers.getByText("Rekap Juli 2026 · sertifikat eksternal", { exact: true }).count(), 0);
    assert.equal(await customers.locator('[data-chart="history-customer-relations"] time').getAttribute("datetime"), "2026-11-06");
    assert.equal(await customers.locator('[data-chart="sparta-customers"] time').getAttribute("datetime"), "2026-11-06");
    assert.equal(await customers.locator('[data-chart="customer-orders"] time').getAttribute("datetime"), "2026-10-30");
    const annual = calls.slice(started).filter(call => call.year === "2026");
    assert.ok(annual.length >= 12);
    assert.ok(annual.every(call => call.field === "massa"), JSON.stringify(annual));
    assert.ok(annual.every(call => call.view === "services" && call.metric.startsWith("customer-")), JSON.stringify(annual));
    for (const link of await customers.locator("article[data-chart]").getByRole("link", { name: /Lihat data/ }).all()) {
      const query = new URL(await link.getAttribute("href"), appURL).searchParams;
      assert.equal(query.get("lab"), "massa");
      assert.equal(query.get("year"), "2026");
    }
    assert.equal(await customers.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), true);
    await customers.screenshot({ path: evidence + "/customers-massa-" + width + ".png", fullPage: true, animations: "disabled" });
    const detail = await apiResponse(customers, { view: "services", metric: "customer-frequency", field: "massa", year: "2026" },
      () => customers.locator('[data-chart="recap-frequency-count"]').getByRole("link", { name: /Lihat data/ }).click());
    assert.equal(detail.total, 4);
    assert.equal(await control(customers,"Snapshot data").count(),0);
    await customers.waitForURL(url => url.searchParams.get("lab") === "massa" && url.searchParams.get("chart") === "recap-frequency-count");
    await customers.getByRole("link", { name: "Ringkasan Pelanggan & instansi", exact: true }).click();
    await readyCards(customers, 12);
    // After filters remount a long overview, the certificate card can be below
    // the initial viewport. Bring this specific card into the loading margin.
    async function changeCustomerType(value) {
      await control(customers, "Asal pelanggan").selectOption(value);
      await customers.waitForURL(url => (url.searchParams.get("customerType") || "") === value);
      await customers.locator('[data-chart="history-customer-relations"]').scrollIntoViewIfNeeded();
    }
    await apiResponse(customers,{metric:"customer-certificates",customerType:"internal"},()=>changeCustomerType("internal"));
    await readyCards(customers,12);
    for(const link of await customers.locator("article[data-chart]").getByRole("link",{name:/Lihat data/}).all()) assert.equal(new URL(await link.getAttribute("href"),appURL).searchParams.get("customerType"),"internal");
    await apiResponse(customers,{metric:"customer-orders",customerType:"internal"},()=>customers.locator('[data-chart="customer-orders"]').getByRole("link",{name:/Lihat data/}).click());
    await customers.getByRole("columnheader",{name:"Alamat pemilik",exact:true}).waitFor();
    assert.ok(await customers.getByText("Alamat order Jakarta",{exact:true}).count()>0);
    await customers.getByRole("link",{name:"Ringkasan Pelanggan & instansi",exact:true}).click();
    await readyCards(customers,12);
    await apiResponse(customers,{metric:"customer-certificates"},()=>changeCustomerType(""));
    await readyCards(customers,12);
    await customers.getByText("Arsip rekap pelanggan dan ekspor sertifikat",{exact:true}).click();
    const archive=customers.locator('details a[href*="customerArchive=1"]').first();
    assert.equal(new URL(await archive.getAttribute("href"),appURL).searchParams.get("lab"),"massa");
    await Promise.all([
      customers.waitForURL(url => url.searchParams.get("lab") === "panjang" && !url.searchParams.has("chart")),
      control(customers, "Laboratorium SNSU MRB").selectOption("panjang"),
    ]);
    await readyCards(customers, 10);
    assert.equal(await customers.getByRole("complementary", { name: "Sumber data pelanggan Massa" }).count(), 0);
    const lengthDetail = await apiResponse(customers, { view: "recap", metric: "frequency", field: "panjang", year: "2026" },
      () => customers.locator('[data-chart="recap-frequency-count"]').getByRole("link", { name: /Lihat data/ }).click());
    assert.equal(lengthDetail.total, 1);
    await customers.context().close();
  }
  for (const width of [1440, 390]) {
    const operations = await open(width, "mrb", "/services/operations?year=2026&lab=massa&subscope=gaya-torsi&measurement=torsi");
    const source = operations.getByRole("complementary", { name: "Sumber data Operasional Massa", exact: true });
    await source.waitFor();
    await source.getByText(/4 order unik; 3 tercakup backup terbaru dan 1 hanya pada riwayat sebelumnya/).waitFor();
    assert.ok((await source.textContent()).includes("satu data layanan"));
    assert.equal(/SPARTA V[12]/.test(await source.textContent()), false);
    assert.ok((await source.textContent()).includes("grafik tahapan mengikuti tanggal kejadian"));
    assert.equal(await operations.getByRole("heading", { name: "Catatan ekspor kegiatan", exact: true }).count(), 0);
    assert.equal(await operations.locator('[data-chart^="operations-massa-"]').count(), 6);
    await source.getByText("Tautan membuka tahun yang sama untuk seluruh sublingkup, pengukuran, dan jenis pelanggan.", { exact: true }).waitFor();
    for (const [name, path] of [["Backlog Massa", "/dashboard/mrb/services/backlog-rate"], ["TAT Massa", "/dashboard/mrb/services/turnaround-time"]]) {
      const href = new URL(await source.getByRole("link", { name, exact: true }).getAttribute("href"), appURL);
      assert.equal(href.pathname, path);
      assert.deepEqual(Object.fromEntries(href.searchParams), { year: "2026", lab: "massa" });
    }
    await readyCards(operations, 11);
    assert.ok(await operations.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    await operations.screenshot({ path: evidence + "/operations-source-" + width + ".png", fullPage: true, animations: "disabled" });
    const supervision = operations.locator('[data-chart="operations-massa-supervision"]');
    await apiResponse(operations,{view:"services",metric:"operations",phase:"supervision",field:"massa",subscope:"gaya-torsi",measurement:"torsi"},()=>supervision.getByRole("link",{name:/Lihat data/}).click());
    await operations.waitForURL(url=>url.searchParams.get("chart")==="operations-massa-supervision");
    await operations.getByRole("columnheader",{name:"Tanggal Tahap",exact:true}).waitFor();
    await operations.getByRole("link",{name:/Ringkasan Operasional layanan/}).click();
    await operations.waitForURL(url=>!url.searchParams.has("chart") && url.searchParams.get("measurement")==="torsi");
    await source.getByRole("link", { name: "TAT Massa", exact: true }).click();
    await operations.waitForURL(url => url.pathname === "/dashboard/mrb/services/turnaround-time" && url.searchParams.get("year") === "2026" && url.searchParams.get("lab") === "massa" && !url.searchParams.has("subscope") && !url.searchParams.has("measurement"));
    await expectEvents(operations, 4);
    assert.equal(await operations.getByRole("complementary", { name: "Sumber data Operasional Massa", exact: true }).count(), 0);
    const allOperations = await open(width,"mrb","/services/operations?year=2026&lab=massa");
    await readyCards(allOperations, 11);
    assert.ok(await allOperations.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
    assert.equal(await allOperations.locator('[data-chart^="operations-massa-"] [role="status"]').count(),0);
    await allOperations.screenshot({path:evidence+"/operations-all-"+width+".png",fullPage:true,animations:"disabled"});
  }
  const multipleYears = await open(1440, "mrb", "/services/operations?year=2025%2C2026&lab=massa");
  const sourceNote = multipleYears.getByRole("complementary", { name: "Sumber data Operasional Massa", exact: true });
  await sourceNote.waitFor();
  const multipleHref = new URL(await sourceNote.getByRole("link", { name: "Backlog Massa", exact: true }).getAttribute("href"), appURL);
  assert.equal(multipleHref.searchParams.get("year"), "2025,2026");
  for (const [profile, field] of [["mrb", "panjang"], ["tk", "kelistrikan"]]) {
    const other = await open(1440, profile, "/services/operations?year=2026&lab=" + field);
    await settled(other);
    assert.equal(await other.getByRole("complementary", { name: "Sumber data Operasional Massa", exact: true }).count(), 0);
  }
  const cmc = await open(1440, "mrb", "/scientific/cmc?year=2026&lab=massa");
  await cmc.getByRole("heading", { name: "Jumlah CMC per tahun", exact: true }).waitFor();
  await cmc.locator('[data-chart="mrb-cmc-count"] svg[data-visual-type="column"]').waitFor();
  const singleYearBar = cmc.locator('[data-chart="mrb-cmc-count"] svg g[data-chart-category="2026"] rect');
  const width = Number(await singleYearBar.getAttribute("width"));
  assert.ok(width > 0 && width <= 86, "One selected year has a bounded bar width");
  await cmc.locator('[data-chart="cmc-submissions"] svg[data-visual-type="bar"]').waitFor();
  assert.equal(await cmc.locator('[data-director-cmc] article :is(table,dl,strong)').count(), 0);
  await cmc.screenshot({ path: evidence + "/cmc-charts.png", animations: "disabled" });
  await apiResponse(cmc, { lab: "massa", subscope: "gaya-torsi" }, () => control(cmc, "Sublingkup layanan").selectOption("gaya-torsi"), "/api/cmc/insights");
  await apiResponse(cmc, { lab: "massa", measurement: "torsi" }, () => control(cmc, "Detail pengukuran layanan").selectOption("torsi"), "/api/cmc/insights");
  const statusBars = cmc.locator('[data-chart="cmc-submissions"] svg[data-visual-type="bar"]');
  await statusBars.waitFor();
  assert.equal(await statusBars.locator('[data-chart-category="Published"] text').last().textContent(), "1");
  assert.equal(await cmc.locator('[data-chart="cmc-submissions"] table').count(), 0);
  assert.equal(await cmc.getByRole("heading", { name: "Jumlah CMC per tahun", exact: true }).count(), 0);
  await settled(cmc);
  await cmc.screenshot({ path: evidence + "/cmc-desktop.png", fullPage: true, animations: "disabled" });
  await apiResponse(cmc, { view: "cmc", metric: "inventory", measurement: "torsi" }, () => cmc.getByRole("link", { name: /1 ID terbit/ }).click());
  const cmcNav = cmc.getByRole("navigation", { name: "Jenis data CMC" });
  assert.equal(await cmcNav.getByRole("link", { name: "Jumlah CMC", exact: true }).count(), 0);
  await apiResponse(cmc, { view: "cmc", metric: "submissions", measurement: "torsi" }, () => cmcNav.getByRole("link", { name: "Pengajuan", exact: true }).click());
  await cmc.getByRole("link", { name: "Ringkasan CMC", exact: true }).click();
  await cmc.waitForURL(url => !url.searchParams.has("chart") && url.searchParams.get("measurement") === "torsi");

  const rejections = await open(1440, "mrb", "/services/rejections?year=2026&lab=massa");
  await apiResponse(rejections, { metric: "request-outcomes", group: "Alasan sumber" }, () => control(rejections, "Ringkas penolakan dan pembatalan menurut").selectOption("Alasan sumber"));
  await apiResponse(rejections, { metric: "request-outcomes", group: "Alasan sumber", subscope: "gaya-torsi" }, () => control(rejections, "Sublingkup layanan").selectOption("gaya-torsi"));
  await settled(rejections);
  await rejections.screenshot({ path: evidence + "/rejections-desktop.png", fullPage: true, animations: "disabled" });
  await apiResponse(rejections, { metric: "request-outcomes", subscope: "gaya-torsi", group: "Alasan sumber" }, () => rejections.getByRole("link", { name: "Lihat data", exact: true }).click());
  await rejections.getByRole("link", { name: "Ringkasan penolakan & pembatalan", exact: true }).click();
  await rejections.waitForURL(url => !url.searchParams.has("chart") && url.searchParams.get("subscope") === "gaya-torsi" && url.searchParams.get("form") === "reasons");
  for (const width of [1440, 390]) {
    await rejections.setViewportSize({ width, height: 1000 });
    await apiResponse(rejections, { metric: "request-outcomes", group: "Alasan sumber", customerType: "external", subscope: "gaya-torsi" }, () => control(rejections, "Asal pelanggan").selectOption("external"));
    const detailsHref = new URL(await rejections.getByRole("link", { name: "Lihat data", exact: true }).getAttribute("href"), appURL);
    assert.equal(detailsHref.searchParams.get("customerType"), "external");
    assert.equal(detailsHref.searchParams.get("lab"), "massa");
    assert.equal(detailsHref.searchParams.get("year"), "2026");
    await rejections.getByText("Mengikuti tahun pendaftaran. Alasan dan catatan sumber ditampilkan terpisah; tanggal konfirmasi bukan tanggal keputusan.", { exact: true }).waitFor();
    await settled(rejections);
    await rejections.screenshot({ path: evidence + `/rejections-origin-${width}.png`, fullPage: true, animations: "disabled" });
    assert.equal(await rejections.evaluate(() => document.documentElement.scrollWidth > innerWidth + 1), false);
    await apiResponse(rejections, { metric: "request-outcomes", group: "Alasan sumber" }, () => control(rejections, "Asal pelanggan").selectOption(""));
  }
  // Metadata failures remain visible and never masquerade as an empty scope.
  failOptions = true;
  const failed = await browser.newContext({ viewport: { width: 390, height: 900 } });
  await failed.addCookies([{ name: "satusnsu_main_session", value: "ci-fixture", url: appURL }]);
  const failure = await failed.newPage();
  await failure.goto(appURL + "/services/turnaround-time?lab=massa&year=2026&subscope=gaya-torsi");
  assert.equal(new URL(failure.url()).pathname, "/dashboard/mrb/services/turnaround-time");
  await failure.getByRole("alert").filter({ hasText: "Pilihan sublingkup belum dapat dimuat" }).waitFor();
  assert.equal(await control(failure, "Sublingkup layanan").isDisabled(), true);
  await failure.screenshot({ path: evidence + "/metadata-error-mobile.png", fullPage: true, animations: "disabled" });
  assert.deepEqual(errors, []);
  writeFileSync(evidence + "/requests.json", JSON.stringify(calls, null, 2));
  console.log("Compiled portal: scope/detail/person/year navigation, all 11 Operations widgets and six dated-stage drilldowns, source context, lab reset, unmapped/empty/error states, MRB/TK, keyboard and mobile checks passed.");
} finally {
  await browser?.close();
  server?.kill();
  mock.close();
}

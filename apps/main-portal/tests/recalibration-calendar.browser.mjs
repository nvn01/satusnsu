import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { cpSync, existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";

if (process.env.GITHUB_ACTIONS !== "true") throw new Error("This check uses the build produced by GitHub Actions.");

const appURL = "http://127.0.0.1:3400";
const apiURL = "http://127.0.0.1:8080";
const screenshotDir = "calendar-browser-evidence";
// Public fields from the 70-slot calendar snapshot; account and IDs are fixtures.
const productionFixture = JSON.parse(readFileSync(new URL("./fixtures/recalibration-calendar.json", import.meta.url), "utf8"));
const labs = [
  { id: "mass", name: "Massa" }, { id: "length", name: "Panjang" },
  { id: "av", name: "Akustik dan Vibrasi" }, { id: "radiation", name: "Radiasi Pengion" },
];
const schedule = (id, name, laboratoryId, fields = {}) => ({
  id, name, laboratoryId, labName: labs.find(lab => lab.id === laboratoryId).name, dueAt: "", dueYear: 0,
  month: 0, actualAt: "", state: "PLANNED", stage: "UNKNOWN", provider: "", specification: "", costKind: "ESTIMATE", costRupiah: null, members: [],
  actualCosts: { calibration: null, outboundShipping: null, returnShipping: null }, ...fields,
});
// Synthetic precision cases stay separate from the unchanged source snapshot.
// In 2026: realization 100M; estimate 62M; known actual components 48M.
// Five plans have actual components: three complete and two partial.
const items = [
  schedule("a", "Standar massa E0", "mass", { dueAt: "2026-11-18", stage: "PLANNING", costRupiah: 0, provider: "NMI tujuan contoh", actualCosts: { calibration: 0, outboundShipping: 0, returnShipping: 0 } }),
  schedule("b", "Interferometer laser", "length", { dueAt: "2026-11-18", state: "IN_PROGRESS", stage: "OUTBOUND_SHIPPING", costRupiah: 20_000_000, actualCosts: { calibration: 12_000_000, outboundShipping: 0, returnShipping: null } }),
  schedule("c", "Set sensor gaya", "mass", { dueYear: 2026, month: 11, stage: "QUOTATION", costRupiah: 42_000_000, members: [{ name: "Sensor gaya", specification: "1 kN" }, { name: "Sensor pembanding", specification: "2 kN" }], actualCosts: { calibration: 30_000_000, outboundShipping: 2_000_000, returnShipping: 3_000_000 } }),
  schedule("d", "Pembanding akustik", "av", { dueYear: 2026, state: "REALIZATION_REPORTED", costKind: "REALIZATION", costRupiah: 50_000_000 }),
  schedule("e", "Piston gauge", "mass", { dueAt: "2026-11-25", stage: "CALIBRATION", costKind: "REALIZATION", costRupiah: 50_000_000, actualCosts: { calibration: null, outboundShipping: 1_000_000, returnShipping: null } }),
  schedule("f", "Standar dosis radiasi", "radiation", { dueYear: 2026, costKind: "UNKNOWN", costRupiah: 17_000_000 }),
  schedule("g", "Meter panjang", "length", { dueAt: "2026-12-03", stage: "RECEIVED_LAB", costKind: "REALIZATION", costRupiah: 0, actualCosts: { calibration: 0, outboundShipping: 0, returnShipping: 0 } }),
  schedule("h", "Kalibrator mikrofon", "av", { dueAt: "2027-01-14", stage: "PLANNING", costRupiah: 9_000_000 }),
  schedule("j", "Referensi tanpa periode", "mass", { stage: "PLANNING", costKind: "REALIZATION", costRupiah: 8_000_000 }),
];
let errorAttempts = 0;
const errors = [], completed = [], costCaptures = [];
const costModes = [
  { value: "REALIZATION", label: "Realisasi sumber", amount: 100_000_000, known: 3 },
  { value: "ESTIMATE", label: "Estimasi sumber", amount: 62_000_000, known: 3 },
  { value: "PROCESS", label: "Subtotal aktual proses", amount: 48_000_000, known: 5 },
];
const expectedStages = ["Semua tahap", "Tahap belum diketahui", "Perencanaan", "Penawaran", "Pengiriman keluar", "Proses kalibrasi", "Kalibrasi selesai", "Sertifikat terbit", "Pengiriman kembali", "Diterima lab", "Dibatalkan"];
// Capture-only paint suppression: native geometry/overflow assertions run before
// this temporary screenshot style. Product CSS and full-page captures stay native.
const costCaptureStyle = ".skip-link, .topbar { visibility: hidden !important; }";
const money = amount => amount === null ? "Belum tercatat" : new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 }).format(amount);
const normalized = value => value.replace(/\s+/g, " ").trim();
let server, browser, activePage, scenario = "startup", step = "prepare standalone build";

function checkpoint(label) {
  step = label;
  writeFileSync(screenshotDir + "/progress.json", JSON.stringify({ scenario, step, url: activePage?.url(), completed, errors }, null, 2));
  console.log(`[calendar: ${scenario}] ${step}`);
}
async function bounded(label, action, milliseconds) {
  let timer;
  try {
    const timeout = new Promise((_, reject) => {
      timer = setTimeout(() => reject(new Error(`${label} timed out after ${milliseconds / 1000}s at ${scenario} / ${step}`)), milliseconds);
    });
    return await Promise.race([timeout, Promise.resolve().then(action)]);
  } finally {
    clearTimeout(timer);
  }
}
async function check(name, action, milliseconds = 35000) {
  scenario = name;
  activePage = undefined;
  checkpoint("start");
  await bounded(name, async () => {
    await action();
    checkpoint("close browser context");
    await activePage?.context().close();
  }, milliseconds);
  completed.push(name);
  checkpoint("passed");
}

const mock = createServer((request, response) => {
  const url = new URL(request.url, apiURL);
  const pathname = url.pathname.replace(/^\/main-portal/, "");
  function send(body) {
    response.writeHead(200, { "Content-Type": "application/json", "Cache-Control": "no-store" });
    response.end(JSON.stringify(body));
  }
  if (pathname === "/api/auth/me") {
    send({ username: "review-mrb", displayName: "Akun uji MRB", jobTitle: "Direktur MRB", role: "snsu_mrb_director", profile: "mrb", sessionExpiresAt: "2026-12-31T00:00:00Z" });
  } else if (pathname === "/api/analytics/recalibration-calendar") {
    const cookie = request.headers.cookie || "";
    if (cookie.includes("calendar_case=error") && errorAttempts++ === 0) {
      response.writeHead(503, { "Content-Type": "application/json" });
      response.end(JSON.stringify({ error: "Jadwal rekalibrasi belum dapat dimuat" }));
    } else if (cookie.includes("calendar_case=precision")) send({ labs, items });
    else if (cookie.includes("calendar_case=empty")) send({ labs, items: [] });
    else send(productionFixture);
  } else if (pathname === "/api/table-view") {
    const group = url.searchParams.get("group") ?? "Kategori";
    const year = url.searchParams.get("year") || "2026";
    const laboratory = group === "Laboratorium";
    const points = laboratory
      ? [{ label: "Massa", value: 4 }, { label: "Panjang", value: 3 }, { label: "Akustik Vibrasi", value: 2 }, { label: "Radiasi", value: 2 }]
      : [{ label: "Proses / rencana lainnya", value: 4, color: "056992" }, { label: "Alat diterima", value: 2, color: "7273A5" }, { label: "Pengiriman", value: 2, color: "B77916" }, { label: "Selesai tercatat", value: 2, color: "547D70" }, { label: "Status belum diisi", value: 1, color: "80919F" }];
    send({
      title: "Rekalibrasi", dateLabel: "Tahun", columns: [], records: [], total: 11, sourceTotal: 11, page: 1, pageSize: 5,
      undated: 0, metrics: [], facets: [], numericFilters: [],
      period: { label: year === "0" ? "2025–2026" : year, years: ["2025", "2026"], basis: "Data uji" },
      chart: { title: "Rekalibrasi", group, groupLabel: group, valueLabel: "catatan alat", type: laboratory ? "column" : "pie", currency: false, points },
    });
  } else {
    send({});
  }
});

async function expectReady(page) {
  checkpoint("wait for the annual register");
  await page.getByRole("heading", { name: "Jadwal 2026", exact: true }).waitFor();
  for (const id of ["mrb-recalibration", "mrb-recalibration-lab"]) {
    checkpoint("load chart " + id);
    const chart = page.locator('[data-chart="' + id + '"]');
    await chart.scrollIntoViewIfNeeded();
    await chart.locator("svg").first().waitFor();
    await page.waitForFunction(chartID => ["pie", "column"].includes(document.querySelector('[data-chart="' + chartID + '"]')?.getAttribute("data-visual-type")), id, { timeout: 10000 });
  }
  checkpoint("settle fonts and return to page heading");
  await page.waitForFunction(() => document.fonts.status === "loaded", undefined, { timeout: 5000 });
  await bounded("Scroll calendar to page heading", () => page.evaluate(() => window.scrollTo(0, 0)), 5000);
}

async function capture(page, name) {
  checkpoint("capture " + name);
  await bounded("Screenshot " + name, () => page.screenshot({ path: `${screenshotDir}/${name}.png`, fullPage: true, timeout: 10000 }), 12000);
}

async function open(width, height, fixture = "production") {
  checkpoint("open " + fixture + " fixture at " + width + "px");
  const context = await browser.newContext({ viewport: { width, height }, locale: "id-ID", timezoneId: "Asia/Jakarta", isMobile: width < 500 });
  await context.addCookies([{ name: "satusnsu_main_session", value: "ci-mrb-fixture", url: appURL },
    { name: "calendar_case", value: fixture, url: appURL }]);
  const page = activePage = await context.newPage();
  page.setDefaultTimeout(10000);
  page.setDefaultNavigationTimeout(15000);
  page.on("pageerror", error => errors.push(`${page.url()}\n${error.stack || error.message}`));
  await page.clock.setFixedTime(new Date("2026-11-10T03:00:00Z"));
  await page.goto(appURL + "/scientific/recalibration?year=2026", { waitUntil: "domcontentloaded" });
  if (fixture !== "error") await expectReady(page);
  return page;
}

const records = page => page.getByRole("region", { name: "Jadwal Rekalibrasi", exact: true }).locator('ul[aria-label^="Jadwal "] > li');
const costSummary = page => page.locator("[data-recalibration-cost-summary]");

async function noHorizontalOverflow(page) {
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1), "page has horizontal overflow");
  assert.ok(await costSummary(page).evaluate(element => element.scrollWidth <= element.clientWidth + 1), "cost summary has horizontal overflow");
}

async function expectCosts(page, basis, { amount, count, known, rows, complete, partial }) {
  const summary = costSummary(page), mode = costModes.find(item => item.value === basis);
  await summary.getByRole("combobox", { name: "Dasar biaya", exact: true }).selectOption(basis);
  const list = summary.getByRole("list", { name: mode.label + " per laboratorium", exact: true });
  await list.waitFor();
  await page.waitForFunction(({ amount, known, count }) => {
    const metrics = [...document.querySelectorAll("[data-recalibration-cost-summary] dl > div dd")].map(item => item.textContent.replace(/\s+/g, " ").trim());
    return metrics[0] === amount && metrics[1] === `${known} dari ${count} rencana`;
  }, { amount: normalized(money(amount)), known, count }, { timeout: 5000 });
  const metrics = summary.locator("dl > div");
  assert.equal(normalized(await metrics.nth(0).locator("dd").innerText()), normalized(money(amount)));
  assert.equal(normalized(await metrics.nth(1).locator("dd").innerText()), `${known} dari ${count} rencana`);
  assert.equal(normalized(await metrics.nth(2).locator("dd").innerText()), `${count - known} rencana`);
  if (rows) {
    assert.equal(await list.getByRole("listitem").count(), rows.length);
    for (const expected of rows) {
      const row = list.getByRole("listitem").filter({ has: page.getByText(expected.lab, { exact: true }) });
      assert.equal(await row.count(), 1, `missing cost row for ${expected.lab}`);
      assert.equal(normalized(await row.locator(":scope > strong").innerText()), normalized(money(expected.amount)));
      assert.equal(await row.locator("[data-missing]").count(), expected.amount === null ? 1 : 0);
      if (expected.coverage) assert.ok(normalized(await row.innerText()).includes(expected.coverage));
    }
  }
  if (basis === "PROCESS" && complete !== undefined) {
    await summary.getByText(`${complete} rencana memiliki ketiga biaya aktual; ${partial} rencana masih parsial. Subtotal belum menjadi total biaya lengkap untuk rencana yang parsial.`, { exact: true }).waitFor();
  }
  await noHorizontalOverflow(page);
}

async function captureCosts(page, width, basis) {
  const name = `cost-summary-${width}-${basis.toLowerCase()}`;
  checkpoint("capture cropped " + name);
  await bounded("Screenshot " + name, () => costSummary(page).screenshot({ path: `${screenshotDir}/${name}.png`, animations: "disabled", style: costCaptureStyle, timeout: 7000 }), 9000);
  costCaptures.push({ file: name + ".png", viewport: page.viewportSize(), basis, fixture: "precision", cropped: true, screenshotOnlyStyle: costCaptureStyle });
}

try {
  mkdirSync(screenshotDir, { recursive: true });
  checkpoint("prepare standalone build");
  cpSync(".next/static", ".next/standalone/.next/static", { recursive: true });
  if (existsSync("public")) cpSync("public", ".next/standalone/public", { recursive: true });
  checkpoint("start fixture API");
  await bounded("Start fixture API", () => new Promise((resolve, reject) => {
    mock.once("error", reject);
    mock.listen(8080, "127.0.0.1", resolve);
  }), 5000);
  checkpoint("start compiled portal");
  server = spawn(process.execPath, [".next/standalone/server.js"], {
    env: { ...process.env, PORT: "3400", HOSTNAME: "127.0.0.1", API_INTERNAL_URL: apiURL }, stdio: "inherit",
  });
  await bounded("Start compiled portal", async () => {
    while (server.exitCode === null && server.signalCode === null) {
      if (await fetch(appURL + "/healthz", { signal: AbortSignal.timeout(1000) }).then(response => response.ok).catch(() => false)) return;
      await pause(200);
    }
    throw new Error("The compiled portal exited before becoming ready.");
  }, 25000);
  checkpoint("launch Chromium");
  browser = await chromium.launch({ headless: true, timeout: 15000 });
  await bounded("Calendar browser suite", async () => {
    await check("desktop register", async () => {
      const desktop = await open(1440, 1080);
      await capture(desktop, "desktop");
      const calendar = desktop.getByRole("region", { name: "Jadwal Rekalibrasi", exact: true });
      assert.equal(await calendar.getByRole("grid").count(), 0);
      assert.equal(await records(desktop).count(), 11);
      assert.equal(await calendar.getByRole("group", { name: "Tahun jadwal", exact: true }).getByRole("button").count(), 8);
      checkpoint("read single and grouped plans and verify keyboard focus restoration");
      await calendar.getByRole("button", { name: /Vacuum Gauge.*100 Torr/ }).click();
      await desktop.getByRole("dialog").getByText("100 Torr", { exact: true }).waitFor();
      await desktop.keyboard.press("Escape");
      await desktop.getByRole("dialog").waitFor({ state: "hidden" });
      await desktop.waitForFunction(() => document.activeElement instanceof HTMLButtonElement && document.activeElement.textContent?.includes("100 Torr"));
      await calendar.getByRole("button", { name: /Molbloc-L.*4 baris alat/ }).click();
      assert.equal(await desktop.getByRole("dialog").getByRole("listitem").count(), 4);
      await desktop.keyboard.press("Escape");
      // Closing the dialog restores focus on the next animation frame.
      await desktop.getByRole("dialog").waitFor({ state: "hidden" });
      await bounded("Paint after closing grouped plan", () => desktop.evaluate(() => new Promise(resolve => requestAnimationFrame(resolve))), 5000);
      await desktop.waitForFunction(() => document.activeElement instanceof HTMLButtonElement && document.activeElement.textContent?.includes("Molbloc-L"));
      checkpoint("change schedule year and search exact source precision");
      const nextYear = calendar.getByRole("button", { name: "2027, 5 jadwal", exact: true });
      await nextYear.press("Enter");
      await desktop.getByRole("heading", { name: "Jadwal 2027", exact: true }).waitFor();
      assert.equal(await nextYear.getAttribute("aria-pressed"), "true");
      assert.equal(await records(desktop).count(), 5);
      await calendar.getByRole("button", { name: "2026, 11 jadwal", exact: true }).click();
      await calendar.getByLabel("Cari alat", { exact: true }).fill("100 Torr");
      await desktop.waitForFunction(() => document.querySelectorAll('ul[aria-label^="Jadwal "] > li').length === 1);
      await calendar.getByRole("button", { name: "Hapus filter", exact: true }).click();
      await desktop.waitForFunction(() => document.querySelectorAll('ul[aria-label^="Jadwal "] > li').length === 11);
      checkpoint("change analysis history year without changing the schedule");
      await desktop.getByRole("combobox", { name: "Tahun riwayat" }).selectOption("2025");
      await desktop.waitForURL(url => url.pathname === "/dashboard/mrb/scientific/recalibration" && url.searchParams.get("year") === "2025", { waitUntil: "domcontentloaded" });
      await calendar.waitFor();
      await calendar.getByRole("heading", { name: "Jadwal 2026", exact: true }).waitFor();
      for (const chart of ["mrb-recalibration", "mrb-recalibration-lab"]) {
        checkpoint("open and return from " + chart + " source chart");
        await desktop.locator('[data-chart="' + chart + '"]').getByRole("link", { name: /Lihat data/ }).click();
        await desktop.waitForURL(new RegExp("[?&]chart=" + chart + "(&|$)"), { waitUntil: "domcontentloaded" });
        await calendar.waitFor({ state: "hidden" });
        await desktop.goBack({ waitUntil: "domcontentloaded" });
        await calendar.waitFor();
      }
    }, 60000);
    await check("mobile register", async () => {
      const mobile = await open(390, 900);
      await capture(mobile, "mobile");
      assert.ok(await mobile.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth));
      assert.equal(await records(mobile).count(), 11);
      await mobile.getByRole("button", { name: "2025, 14 jadwal", exact: true }).click();
      await mobile.getByRole("heading", { name: "Jadwal 2025", exact: true }).waitFor();
      assert.equal(await records(mobile).count(), 14);
    });
    await check("tablet register", async () => {
      const tablet = await open(768, 1080);
      await capture(tablet, "tablet");
      assert.ok(await tablet.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    });
    for (const [width, height] of [[1440, 1080], [768, 1080], [390, 900]]) {
      await check("cost modes at " + width + "px", async () => {
        const page = await open(width, height, "precision");
        const calendar = page.getByRole("region", { name: "Jadwal Rekalibrasi", exact: true });
        const stage = calendar.getByRole("combobox", { name: "Status jadwal", exact: true });
        checkpoint("verify canonical stages and the initial source-realization mode");
        assert.deepEqual(await stage.locator("option").allTextContents(), expectedStages);
        assert.equal(await costSummary(page).getByRole("combobox", { name: "Dasar biaya", exact: true }).inputValue(), "REALIZATION");
        for (const mode of costModes) {
          checkpoint("verify and capture " + mode.label);
          const rows = mode.value === "REALIZATION"
            ? [{ lab: "Akustik dan Vibrasi", amount: 50_000_000 }, { lab: "Massa", amount: 50_000_000 }, { lab: "Panjang", amount: 0 }, { lab: "Radiasi Pengion", amount: null }]
            : mode.value === "ESTIMATE"
              ? [{ lab: "Akustik dan Vibrasi", amount: null }, { lab: "Massa", amount: 42_000_000 }, { lab: "Panjang", amount: 20_000_000 }, { lab: "Radiasi Pengion", amount: null }]
              : [{ lab: "Akustik dan Vibrasi", amount: null }, { lab: "Massa", amount: 36_000_000, coverage: "3/3 rencana memiliki nominal · 2 lengkap, 1 parsial" }, { lab: "Panjang", amount: 12_000_000, coverage: "2/2 rencana memiliki nominal · 1 lengkap, 1 parsial" }, { lab: "Radiasi Pengion", amount: null }];
          await expectCosts(page, mode.value, { amount: mode.amount, known: mode.known, count: 7, rows, ...(mode.value === "PROCESS" ? { complete: 3, partial: 2 } : {}) });
          await captureCosts(page, width, mode.value);
        }
        await capture(page, "costs-full-" + width);
        if (width !== 1440) return;

        checkpoint("year and undated filters keep cost bases separate");
        await calendar.getByRole("button", { name: "2027, 1 jadwal", exact: true }).click();
        await calendar.getByRole("heading", { name: "Jadwal 2027", exact: true }).waitFor();
        await expectCosts(page, "REALIZATION", { amount: null, count: 1, known: 0 });
        await expectCosts(page, "ESTIMATE", { amount: 9_000_000, count: 1, known: 1 });
        await expectCosts(page, "PROCESS", { amount: null, count: 1, known: 0, complete: 0, partial: 0 });
        await calendar.getByRole("button", { name: /^Periode belum tercatat/ }).click();
        await expectCosts(page, "REALIZATION", { amount: 8_000_000, count: 1, known: 1 });
        await calendar.getByRole("button", { name: "2026, 7 jadwal", exact: true }).click();

        checkpoint("combine lab, canonical stage and member-specification search");
        await calendar.getByRole("combobox", { name: "Laboratorium", exact: true }).selectOption("mass");
        await expectCosts(page, "PROCESS", { amount: 36_000_000, count: 3, known: 3, complete: 2, partial: 1, rows: [{ lab: "Massa", amount: 36_000_000 }] });
        await stage.selectOption("CALIBRATION");
        await expectCosts(page, "REALIZATION", { amount: 50_000_000, count: 1, known: 1 });
        await expectCosts(page, "PROCESS", { amount: 1_000_000, count: 1, known: 1, complete: 0, partial: 1 });
        await calendar.getByLabel("Cari alat", { exact: true }).fill("2 kN");
        await costSummary(page).getByText("Belum ada rencana pada tahun dan filter yang dipilih.", { exact: true }).waitFor();
        assert.equal(await records(page).count(), 0);
        await noHorizontalOverflow(page);
        await stage.selectOption("QUOTATION");
        await expectCosts(page, "ESTIMATE", { amount: 42_000_000, count: 1, known: 1 });
        await expectCosts(page, "PROCESS", { amount: 35_000_000, count: 1, known: 1, complete: 1, partial: 0 });
        assert.equal(await records(page).count(), 1, "the two-member plan must stay one plan");
        await calendar.getByRole("button", { name: "Hapus filter", exact: true }).click();
        await expectCosts(page, "REALIZATION", { amount: 100_000_000, count: 7, known: 3 });

        checkpoint("legacy realization status never fabricates a workflow stage or unknown cost kind");
        await stage.selectOption("UNKNOWN");
        await expectCosts(page, "REALIZATION", { amount: 50_000_000, count: 2, known: 1 });
        await expectCosts(page, "ESTIMATE", { amount: null, count: 2, known: 0 });
        await calendar.getByLabel("Cari alat", { exact: true }).fill("radiasi");
        await expectCosts(page, "REALIZATION", { amount: null, count: 1, known: 0 });
        await expectCosts(page, "PROCESS", { amount: null, count: 1, known: 0, complete: 0, partial: 0 });
        await calendar.getByRole("button", { name: "Hapus filter", exact: true }).click();
        await calendar.getByLabel("Cari alat", { exact: true }).fill("Standar massa E0");
        await expectCosts(page, "ESTIMATE", { amount: 0, count: 1, known: 1, rows: [{ lab: "Massa", amount: 0 }] });
        await expectCosts(page, "PROCESS", { amount: 0, count: 1, known: 1, complete: 1, partial: 0, rows: [{ lab: "Massa", amount: 0 }] });
        await expectCosts(page, "REALIZATION", { amount: null, count: 1, known: 0, rows: [{ lab: "Massa", amount: null }] });
      }, width === 1440 ? 45000 : 25000);
    }
    await check("source precision", async () => {
      const fine = await open(1440, 1080, "precision");
      checkpoint("inspect exact, month-only, and absent schedule periods");
      await fine.getByRole("button", { name: /Standar massa E0.*18 Nov 2026/ }).waitFor();
      await fine.getByRole("button", { name: /Set sensor gaya.*November 2026/ }).waitFor();
      await fine.getByRole("button", { name: /^Periode belum tercatat/ }).click();
      await fine.getByRole("heading", { name: "Periode belum tercatat", exact: true }).waitFor();
      assert.equal(await fine.getByText("Belum dijadwalkan", { exact: true }).count(), 0);
      assert.equal(await records(fine).count(), 1);
      await fine.getByRole("button", { name: /Referensi tanpa periode/ }).waitFor();
      await capture(fine, "unscheduled");
    });
    await check("empty calendar", async () => {
      const empty = await open(390, 900, "empty");
      await empty.getByText("Belum ada jadwal tercatat untuk 2026.", { exact: true }).waitFor();
      await empty.getByText("Jadwal akan tampil setelah rencana dicatat melalui register lab.", { exact: true }).waitFor();
      assert.equal(await empty.getByText("Pilih tahun lain untuk melihat rencana yang sudah tercatat.", { exact: true }).count(), 0);
      await capture(empty, "empty");
    });
    await check("error recovery", async () => {
      const failure = await open(390, 900, "error");
      const calendar = failure.getByRole("region", { name: "Jadwal Rekalibrasi", exact: true });
      const alert = calendar.getByRole("alert").filter({ hasText: "Jadwal rekalibrasi belum dapat dimuat" });
      checkpoint("wait for the calendar's API error alert");
      await alert.waitFor();
      checkpoint("retry the intentional first calendar API failure");
      await alert.getByRole("button", { name: "Muat ulang", exact: true }).click();
      await calendar.getByRole("heading", { name: "Jadwal 2026", exact: true }).waitFor();
      await alert.waitFor({ state: "hidden" });
      assert.equal(await records(failure).count(), 11);
    });
    scenario = "final-validation";
    checkpoint("verify runtime errors and completed scenarios");
    assert.deepEqual(errors, []);
    assert.equal(costCaptures.length, 9);
    writeFileSync(screenshotDir + "/result.json", JSON.stringify({ completed, errors, costCaptures, precisionPlans: items.length, sourceSnapshotPlans: productionFixture.items.length }, null, 2));
  }, 180000);
  console.log("Annual register, unchanged source snapshot, canonical stages, three independent cost bases, combined filters, precision/zero/partial cases, cropped desktop/tablet/mobile evidence, keyboard, empty/error states and history links passed in the compiled Next.js application.");
} catch (error) {
  writeFileSync(screenshotDir + "/failure.json", JSON.stringify({ scenario, step, url: activePage?.url(), error: error.stack || String(error), completed, errors }, null, 2));
  if (activePage && !activePage.isClosed()) {
    await bounded("Failure screenshot", () => activePage.screenshot({ path: screenshotDir + "/failure.png", animations: "disabled", timeout: 4500 }), 5000)
      .catch(cause => console.error(cause.message));
  }
  throw error;
} finally {
  server?.kill();
  mock.close();
  mock.closeAllConnections();
  if (browser) {
    if (!existsSync(screenshotDir + "/failure.json")) checkpoint("close Chromium");
    await bounded("Browser cleanup", () => browser.close(), 5000).catch(cause => {
      console.error(cause.message);
      process.exit(1);
    });
  }
}

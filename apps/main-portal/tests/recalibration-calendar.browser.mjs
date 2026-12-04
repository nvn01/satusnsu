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
  month: 0, actualAt: "", state: "PLANNED", provider: "", specification: "", costKind: "ESTIMATE", costRupiah: null, members: [], ...fields,
});
const items = [
  schedule("a", "Standar massa E0", "mass", { dueAt: "2026-11-18", costRupiah: 0, provider: "NMI tujuan contoh" }),
  schedule("b", "Interferometer laser", "length", { dueAt: "2026-11-18", state: "IN_PROGRESS" }),
  schedule("c", "Set sensor gaya", "mass", { dueYear: 2026, month: 11, members: [{ name: "Sensor gaya", specification: "1 kN" }, { name: "Sensor pembanding", specification: "2 kN" }] }),
  schedule("d", "Pembanding akustik", "av", { dueYear: 2026, state: "REALIZATION_REPORTED" }),
  schedule("e", "Piston gauge", "mass", { dueAt: "2026-11-25" }),
  schedule("f", "Standar dosis radiasi", "radiation", { dueYear: 2026 }),
  schedule("g", "Meter panjang", "length", { dueAt: "2026-12-03" }),
  schedule("h", "Kalibrator mikrofon", "av", { dueAt: "2027-01-14" }),
  schedule("j", "Referensi tanpa periode", "mass"),
];
let errorAttempts = 0;
const errors = [], completed = [];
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
  page.on("pageerror", error => errors.push(`${page.url()}\n${error.stack || error.message}`));
  await page.clock.setFixedTime(new Date("2026-11-10T03:00:00Z"));
  await page.goto(appURL + "/scientific/recalibration?year=2026", { waitUntil: "domcontentloaded" });
  if (fixture !== "error") await expectReady(page);
  return page;
}

const records = page => page.getByRole("region", { name: "Jadwal Rekalibrasi", exact: true }).locator('ul[aria-label^="Jadwal "] > li');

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
  }, 180000);
  console.log("Annual register, 70-slot fixture, source precision, keyboard, empty/error states and unchanged history links passed in the compiled Next.js application.");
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

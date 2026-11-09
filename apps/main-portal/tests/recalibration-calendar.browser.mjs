import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { cpSync, existsSync, mkdirSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";

if (process.env.GITHUB_ACTIONS !== "true") throw new Error("This check uses the build produced by GitHub Actions.");

const appURL = "http://127.0.0.1:3400";
const apiURL = "http://127.0.0.1:8080";
const screenshotDir = "calendar-browser-evidence";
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
const yearOnly = Array.from({ length: 11 }, (_, index) => schedule("year-" + index, "Standar contoh " + (index + 1),
  labs[index % labs.length].id, { dueYear: 2026, state: index % 4 === 0 ? "REALIZATION_REPORTED" : "PLANNED" }));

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
    send({ labs, items: request.headers.cookie?.includes("calendar_year_only=1") ? yearOnly : items });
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
  await page.getByRole("grid", { name: "Kalender November 2026" }).waitFor();
  for (const id of ["mrb-recalibration", "mrb-recalibration-lab"]) {
    const chart = page.locator('[data-chart="' + id + '"]');
    await chart.scrollIntoViewIfNeeded();
    await chart.locator("svg").first().waitFor();
    await page.waitForFunction(chartID => ["pie", "column"].includes(document.querySelector('[data-chart="' + chartID + '"]')?.getAttribute("data-visual-type")), id);
  }
  await page.evaluate(async () => { await document.fonts.ready; window.scrollTo(0, 0); });
}

let server, browser;
try {
  mkdirSync(screenshotDir, { recursive: true });
  cpSync(".next/static", ".next/standalone/.next/static", { recursive: true });
  if (existsSync("public")) cpSync("public", ".next/standalone/public", { recursive: true });
  await new Promise((resolve, reject) => {
    mock.once("error", reject);
    mock.listen(8080, "127.0.0.1", resolve);
  });
  server = spawn(process.execPath, [".next/standalone/server.js"], {
    env: { ...process.env, PORT: "3400", HOSTNAME: "127.0.0.1", API_INTERNAL_URL: apiURL }, stdio: "inherit",
  });
  for (let i = 0; i < 100; i++) {
    if (await fetch(appURL + "/login").then(response => response.ok).catch(() => false)) break;
    if (i === 99 || server.exitCode !== null) throw new Error("The compiled portal did not start.");
    await pause(200);
  }
  browser = await chromium.launch({ headless: true });
  const errors = [];
  async function open(width, height, onlyYears = false) {
    const context = await browser.newContext({ viewport: { width, height }, locale: "id-ID", timezoneId: "Asia/Jakarta", isMobile: width < 500 });
    await context.addCookies([{ name: "satusnsu_main_session", value: "ci-mrb-fixture", url: appURL },
      ...(onlyYears ? [{ name: "calendar_year_only", value: "1", url: appURL }] : [])]);
    const page = await context.newPage();
    page.on("pageerror", error => errors.push(error.message));
    await page.clock.setFixedTime(new Date("2026-11-09T03:00:00Z"));
    await page.goto(appURL + "/scientific/recalibration?year=2026");
    await expectReady(page);
    return page;
  }
  const desktop = await open(1440, 1080);
  await desktop.screenshot({ path: screenshotDir + "/desktop.png", fullPage: true });
  const calendar = desktop.getByRole("grid", { name: "Kalender November 2026" });
  assert.equal(await calendar.getByRole("columnheader").count(), 7);
  await calendar.getByRole("button", { name: "18 Nov 2026, 2 jadwal" }).click();
  await desktop.getByRole("region", { name: "Agenda 18 Nov 2026" }).getByRole("button", { name: /Interferometer laser.*Proses/ }).waitFor();
  await desktop.getByRole("combobox", { name: "Tahun riwayat" }).selectOption("2025");
  await desktop.waitForURL(url => url.pathname === "/scientific/recalibration" && url.searchParams.get("year") === "2025");
  await calendar.waitFor();
  for (const chart of ["mrb-recalibration", "mrb-recalibration-lab"]) {
    await desktop.locator('[data-chart="' + chart + '"]').getByRole("link", { name: /Lihat data/ }).click();
    await desktop.waitForURL(new RegExp("[?&]chart=" + chart + "(&|$)"));
    await calendar.waitFor({ state: "hidden" });
    await desktop.goBack();
    await calendar.waitFor();
  }
  const mobile = await open(390, 900);
  await mobile.screenshot({ path: screenshotDir + "/mobile.png", fullPage: true });
  assert.ok(await mobile.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth));
  await mobile.getByRole("button", { name: "5 jadwal terdekat" }).click();
  assert.equal(await mobile.evaluate(() => document.activeElement.textContent), "Jadwal terdekat");
  const sparse = await open(1440, 1080, true);
  await sparse.screenshot({ path: screenshotDir + "/year-only.png", fullPage: true });
  await sparse.getByRole("button", { name: "Lihat semua 11 jadwal" }).click();
  await sparse.getByRole("dialog").waitFor();
  assert.equal(await sparse.getByRole("dialog").getByRole("listitem").count(), 11);
  assert.deepEqual(errors, []);
  console.log("Calendar and history navigation passed in the compiled Next.js application.");
} finally {
  await browser?.close();
  server?.kill();
  mock.close();
}

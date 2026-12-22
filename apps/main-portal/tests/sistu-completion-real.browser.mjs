import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, writeFileSync, cpSync } from "node:fs";
import { join } from "node:path";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";
import { verifyRegisterPages } from "./sistu-register-real.mjs";

if (process.env.GITHUB_ACTIONS !== "true" || !process.env.SISTU_BROWSER_FIXTURE || !process.env.SISTU_API_BINARY ||
    new URL(process.env.DATABASE_URL || "").pathname !== "/p02_test_completion_browser") throw new Error("Only the disposable Actions real-stack database is allowed");
const fixture = JSON.parse(readFileSync(process.env.SISTU_BROWSER_FIXTURE, "utf8"));
const origin = "http://127.0.0.1:3405", folder = "sistu-completion-real-browser-evidence";
mkdirSync(folder, { recursive: true });
const evidence = { passed: false, stack: "compiled Next → compiled Go API → disposable PostgreSQL", checks: [], screenshots: [], consoleErrors: [], businessWritesInProduction: 0 };
const logs = [];
const api = spawn(process.env.SISTU_API_BINARY, [], { env: process.env, stdio: ["ignore", "pipe", "pipe"] });
api.stdout.on("data", chunk => logs.push(chunk.toString())); api.stderr.on("data", chunk => logs.push(chunk.toString()));
const standalone = ".next/standalone";
assert.ok(existsSync(join(standalone, "server.js")));
cpSync(".next/static", join(standalone, ".next/static"), { recursive: true });
if (existsSync("public")) cpSync("public", join(standalone, "public"), { recursive: true });
const portal = spawn(process.execPath, [join(standalone, "server.js")], { env: { ...process.env, PORT: "3405", HOSTNAME: "127.0.0.1" }, stdio: ["ignore", "pipe", "pipe"] });
portal.stdout.on("data", chunk => logs.push(chunk.toString())); portal.stderr.on("data", chunk => logs.push(chunk.toString()));
let browser, page;
try {
  let ready = false;
  for (let count = 0; count < 90; count++) {
    if (api.exitCode !== null || portal.exitCode !== null) throw new Error("Real-stack process exited before readiness");
    try { if ((await fetch("http://127.0.0.1:8080/readyz")).ok && (await fetch(origin + "/login")).ok) { ready = true; break; } } catch {}
    await pause(1000);
  }
  assert.ok(ready, "real API and portal became ready");
  browser = await chromium.launch({ headless: true });
  const context = await browser.newContext({ viewport: { width: 1440, height: 1050 }, deviceScaleFactor: 1 });
  await context.addCookies([{ name: "satusnsu_main_session", value: fixture.cookies.pic, url: origin, httpOnly: true, sameSite: "Lax" }]);
  page = await context.newPage(); page.setDefaultTimeout(20000);
  page.on("pageerror", error => evidence.consoleErrors.push(error.message));
  const equipment = patch => origin + "/sistu/equipment?" + new URLSearchParams({ lab: fixture.laboratoryId, ...patch });
  async function goto(url) { await page.goto(url, { waitUntil: "domcontentloaded" }); assert.ok(!page.url().includes("/login")); }
  async function get(path) { const response = await context.request.get(origin + path); assert.equal(response.status(), 200, path); return response.json(); }
  async function shot(name, fullPage = false) { await page.screenshot({ path: join(folder, name), fullPage, animations: "disabled" }); evidence.screenshots.push(name); }
  async function contained() {
    await page.waitForFunction(() => document.documentElement.scrollWidth <= innerWidth + 1);
    if (page.viewportSize().width < 768) await page.waitForFunction(() => document.querySelector("#dashboard-navigation")?.getBoundingClientRect().right <= 1);
  }

  // Record both first visible schedule data and a real, successful action.
  // Use a fresh context per sample so assets and the session check start cold.
  evidence.scheduleLoads = [];
  for (let i = 0; i < 3; i++) {
    const sample = await browser.newContext({ viewport: { width: 1440, height: 900 }, reducedMotion: "reduce" });
    try {
      await sample.addCookies(await context.cookies());
      const view = await sample.newPage();
      view.on("pageerror", error => evidence.consoleErrors.push(error.message));
      const network = await sample.newCDPSession(view);
      await network.send("Network.enable");
      await network.send("Network.emulateNetworkConditions", { offline: false, latency: 40, downloadThroughput: 1250000, uploadThroughput: 625000 });
      await view.addInitScript(() => {
        function observe() {
          const section = document.querySelector("[data-calibration-overview]");
          if (section?.checkVisibility() && section.innerText.includes("Lihat data jadwal")) {
            performance.mark("schedule-visible");
          } else requestAnimationFrame(observe);
        }
        requestAnimationFrame(observe);
        document.addEventListener("click", () => performance.mark("schedule-activated"), { once: true, capture: true });
      });
      const response = await view.goto(origin + "/labs/snsu-massa", { waitUntil: "domcontentloaded" });
      assert.match(response.headers()["cache-control"], /no-store/);
      await view.waitForFunction(() => performance.getEntriesByName("schedule-visible").length);
      await view.getByRole("button", { name: "Lihat data jadwal", exact: true }).click({ timeout: 10000 });
      await view.getByRole("heading", { name: "Data jadwal per lingkup", exact: true }).waitFor();
      evidence.scheduleLoads.push(await view.evaluate(() => ({
        visibleMs: Math.round(performance.getEntriesByName("schedule-visible")[0].startTime),
        activatedMs: Math.round(performance.getEntriesByName("schedule-activated")[0].startTime),
        openedMs: Math.round(performance.now()),
        browserReads: performance.getEntriesByType("resource").filter(e => new URL(e.name).pathname.startsWith("/api/sistu/")).length,
      })));
    } finally { await sample.close(); }
  }
  console.log("Cold lab schedule loads", JSON.stringify(evidence.scheduleLoads));
  evidence.registerLoads = await verifyRegisterPages(browser, origin, await context.cookies(), evidence.consoleErrors);
  evidence.checks.push("Real equipment and document registers, page two and last-record search at 1440/390");
  await goto(origin + "/sistu/overview?" + new URLSearchParams({ lab: fixture.laboratoryId }));
  await page.waitForURL(url => url.pathname === "/labs/snsu-massa" && !url.searchParams.has("lab"));
  await page.locator("[data-calibration-overview]").getByRole("heading", { name: "Jadwal alat per lingkup", exact: true }).waitFor();
  await page.locator("[data-calibration-overview]").getByRole("button", { name: "Lihat data jadwal", exact: true }).click();
  await page.getByRole("heading", { name: "Data jadwal per lingkup", exact: true }).waitFor();
  await page.getByLabel("Cari alat atau lingkup", { exact: true }).fill("CI-TWO-FUNCTION");
  assert.equal(await page.locator("[data-calibration-overview] tbody tr").count(), 2);
  await contained(); await page.evaluate(() => window.scrollTo(0, 0)); await shot("real-dashboard-1440.png");
  await page.setViewportSize({ width: 390, height: 844 }); await contained(); await page.evaluate(() => window.scrollTo(0, 0)); await shot("real-dashboard-390.png");
  evidence.checks.push("Live overview, search and two function schedules at1440/390");
  await page.setViewportSize({ width: 1440, height: 1050 });

  // Create, update and reload before any evidence exists. Exercise Go's actual
  // empty-slice serialization, rather than a fixture that always supplies [].
  await goto(origin + "/labs/snsu-massa/recalibration");
  await page.getByRole("button", { name: "Buat rencana", exact: true }).click();
  const newPlan = page.getByRole("dialog");
  await newPlan.getByRole("textbox", { name: "Nama alat / standar", exact: true }).fill("CI recalibration before certificate exists");
  await newPlan.getByRole("combobox", { name: /^Jadwal yang diketahui/ }).selectOption("year");
  await newPlan.getByLabel("Tahun rencana", { exact: true }).fill("2027");
  await newPlan.getByRole("textbox", { name: "Dokumen acuan jadwal", exact: true }).fill("Synthetic CI empty-proof regression");
  await newPlan.getByRole("textbox", { name: "Alasan pencatatan", exact: true }).fill("Synthetic CI plan before external process starts");
  await newPlan.getByRole("button", { name: "Simpan rencana", exact: true }).click();
  await page.waitForURL(url => /^\/labs\/snsu-massa\/recalibration\/[0-9a-f-]{36}$/.test(url.pathname));
  await page.getByRole("button", { name: "Edit rekalibrasi", exact: true }).waitFor();
  const prooflessId = new URL(page.url()).pathname.split("/").at(-1);
  const prooflessBefore = await get("/api/sistu/maintenance/" + prooflessId + "?lab=" + fixture.laboratoryId);
  await page.getByRole("button", { name: "Edit rekalibrasi", exact: true }).click();
  const processEditor = page.getByRole("dialog");
  await processEditor.locator("[data-process-stage]").selectOption("CALIBRATION");
  await processEditor.getByRole("textbox", { name: "Alasan perubahan", exact: true }).fill("Synthetic CI starts calibration with no certificate yet");
  await processEditor.getByRole("button", { name: "Simpan rekalibrasi", exact: true }).click();
  await processEditor.waitFor({ state: "hidden" });
  await page.getByText("Proses kalibrasi", { exact: true }).waitFor();
  const prooflessSaved = await get("/api/sistu/maintenance/" + prooflessId + "?lab=" + fixture.laboratoryId);
  assert.equal(prooflessSaved.item.revision, prooflessBefore.item.revision + 1);
  assert.equal(prooflessSaved.item.data.externalCalibration.stage, "CALIBRATION");
  assert.equal(prooflessSaved.item.data.externalCalibration.proofs, undefined, "Real Go response omits empty proofs");
  for (const field of ["name", "source", "dueYear", "costKind", "costRupiah", "assetId"]) assert.deepEqual(prooflessSaved.item.data[field], prooflessBefore.item.data[field], field + " survives a process-only update");
  for (const width of [1440, 390]) {
    await page.setViewportSize({ width, height: width === 1440 ? 1050 : 844 });
    await page.reload({ waitUntil: "domcontentloaded" });
    await page.getByText("Proses kalibrasi", { exact: true }).waitFor();
    assert.equal(await page.getByRole("button", { name: "Selesaikan & catat kalibrasi", exact: true }).count(), 0, "Missing certificate still blocks completion");
    await contained(); await shot("real-empty-proofs-detail-" + width + ".png");
    await page.getByRole("button", { name: "Edit rekalibrasi", exact: true }).click();
    const reopened = page.getByRole("dialog");
    assert.equal(await reopened.locator("[data-process-stage]").inputValue(), "CALIBRATION");
    await reopened.locator("[data-process-proofs] > summary").scrollIntoViewIfNeeded();
    await reopened.getByText("Bukti penawaran dan sertifikat (0)", { exact: true }).waitFor();
    await shot("real-empty-proofs-editor-" + width + ".png");
    await reopened.getByRole("button", { name: "Batal", exact: true }).click();
    await reopened.waitFor({ state: "hidden" });
  }
  evidence.checks.push("Real create/update/reload/reopen with Go-omitted empty proofs preserves source and blocks certificate-free completion at1440/390");
  await page.setViewportSize({ width: 1440, height: 1050 });

  // A real staff entry through the existing internal calibration form.
  await goto(equipment({ asset: fixture.internalAssetId, tab: "calibration" }));
  await page.waitForURL(url => url.pathname === "/labs/snsu-massa/equipment/" + fixture.internalAssetId + "/calibration" && !url.searchParams.has("lab") && !url.searchParams.has("asset") && !url.searchParams.has("tab"));
  await page.getByRole("button", { name: "Catat kalibrasi", exact: true }).click();
  let dialog = page.getByRole("dialog");
  await dialog.getByRole("combobox", { name: "Jenis pelaksanaan kalibrasi", exact: true }).selectOption("INTERNAL");
  await dialog.getByLabel("Fungsi / parameter yang dikalibrasi", { exact: true }).fill("Massa");
  await dialog.getByRole("combobox", { name: "Tanggal kalibrasi yang diketahui", exact: true }).selectOption("year");
  await dialog.locator('[name="calibratedYear"]').fill("2026");
  await dialog.getByLabel("Referensi bukti", { exact: true }).fill("Synthetic CI internal reference");
  await dialog.getByRole("button", { name: "Simpan catatan kalibrasi", exact: true }).click();
  await dialog.waitFor({ state: "hidden" });
  let details = await get("/api/sistu/assets/" + fixture.internalAssetId + "?lab=" + fixture.laboratoryId);
  assert.equal(details.calibrations.length, 1); assert.equal(details.calibrations[0].calibrationType, "INTERNAL");
  assert.equal(details.calibrations[0].calibratedAt, ""); assert.equal(details.calibrations[0].calibratedYear, 2026);
  assert.equal(details.calibrations[0].dueAt, ""); assert.equal(details.calibrations[0].dueYear, 0);
  evidence.checks.push("Internal form persists year-only date and unknown manual due");

  async function completion(planId) {
    await goto(equipment({ view: "maintenance", kind: "RECALIBRATION_PLAN", plan: planId }));
    await page.waitForURL(url => url.pathname === "/labs/snsu-massa/recalibration/" + planId && !url.searchParams.has("lab") && !url.searchParams.has("plan"));
    await page.getByRole("heading", { level: 1, name: "Rekalibrasi", exact: true }).waitFor();
    await page.getByRole("button", { name: "Selesaikan & catat kalibrasi", exact: true }).waitFor();
    assert.equal(await page.getByRole("dialog").count(), 0, "The real plan opens read-first before explicit completion");
    await page.getByRole("button", { name: "Selesaikan & catat kalibrasi", exact: true }).click();
    await page.locator("[data-completion-form]").waitFor();
    return page.locator("[data-completion-form]");
  }
  let form = await completion(fixture.singlePlanId);
  assert.equal(await form.getByLabel("Tanggal kalibrasi", { exact: true }).inputValue(), "");
  await form.getByLabel("Tanggal kalibrasi", { exact: true }).fill("2026-11-20");
  await form.getByRole("combobox", { name: "Fungsi yang dikalibrasi", exact: true }).selectOption("known:Tekanan");
  await form.getByLabel("Nomor sertifikat", { exact: true }).fill("CI-EXTERNAL-PRESSURE");
  await form.getByRole("combobox", { name: "Versi bukti sertifikat", exact: true }).selectOption(fixture.certificateVersionId);
  assert.equal(await form.getByLabel("Jadwal berikutnya · opsional", { exact: true }).inputValue(), "");
  await form.getByRole("button", { name: "Tambah fungsi untuk alat ini", exact: true }).click();
  await form.getByRole("combobox", { name: "Fungsi yang dikalibrasi", exact: true }).nth(1).selectOption("known:Massa");
  await form.getByLabel("Tanggal kalibrasi", { exact: true }).nth(1).fill("2026-11-20");
  await form.getByLabel("Nomor sertifikat", { exact: true }).nth(1).fill("CI-EXTERNAL-MASS");
  await form.getByRole("combobox", { name: "Versi bukti sertifikat", exact: true }).nth(1).selectOption(fixture.certificateVersionId);
  await form.getByLabel("Jadwal berikutnya · opsional", { exact: true }).nth(1).fill("2028-11-20");
  await form.getByLabel("Alasan penyelesaian", { exact: true }).fill("Synthetic CI PIC review of two distinct functions");
  await form.getByRole("checkbox").check(); await contained();
  await page.getByRole("dialog").evaluate(node => { node.scrollTop = 0; });
  await shot("real-completion-entry-1440.png");
  await form.locator("[data-completion-record]").nth(1).evaluate(node => node.scrollIntoView({ block: "start" }));
  await shot("real-completion-two-functions-1440.png");
  let submitted;
  page.on("request", request => { if (request.method() === "POST" && request.url().endsWith("/" + fixture.singlePlanId + "/complete")) submitted = request.postDataJSON(); });
  await form.getByRole("button", { name: "Selesaikan dan catat kalibrasi", exact: true }).click();
  await page.locator("[data-completion-receipt]").waitFor();
  details = await get("/api/sistu/assets/" + fixture.singleAssetId + "?lab=" + fixture.laboratoryId);
  assert.equal(details.calibrations.length, 4);
  const actual = details.calibrations.filter(row => row.calibrationType === "EXTERNAL");
  assert.equal(actual.length, 2); assert.equal(actual.find(row => row.function === "Tekanan").dueAt, "");
  assert.equal(actual.find(row => row.function === "Massa").dueAt, "2028-11-20");
  const retry = await context.request.post(origin + "/api/sistu/maintenance/" + fixture.singlePlanId + "/complete", {
    headers: { Origin: origin, "X-SatuSNSU-Request": "sistu" }, data: submitted });
  assert.equal(retry.status(), 200); assert.equal((await retry.json()).replayed, true);
  details = await get("/api/sistu/assets/" + fixture.singleAssetId + "?lab=" + fixture.laboratoryId);
  assert.equal(details.calibrations.length, 4);
  await page.reload({ waitUntil: "domcontentloaded" });
  await page.getByRole("button", { name: "Bukti penyelesaian", exact: true }).waitFor();
  assert.equal(await page.getByRole("dialog").count(), 0, "Reload preserves the read-first completed plan");
  assert.equal(await page.getByRole("button", { name: "Selesaikan & catat kalibrasi", exact: true }).count(), 0, "A completed real plan cannot start another completion");
  await page.getByRole("button", { name: "Bukti penyelesaian", exact: true }).click();
  await page.locator("[data-completion-receipt]").waitFor();
  await page.getByRole("dialog").evaluate(node => { node.scrollTop = 0; });
  await shot("real-completion-receipt-1440.png");
  await page.setViewportSize({ width: 390, height: 844 }); await contained();
  await page.getByRole("dialog").evaluate(node => { node.scrollTop = 0; });
  await shot("real-completion-receipt-390.png");
  evidence.checks.push("Two actual function records persist, manual due values preserved, replay adds zero duplicates, receipt survives reload");

  form = await completion(fixture.groupPlanId);
  assert.equal(await form.getByRole("combobox", { name: "Fungsi yang dikalibrasi", exact: true }).count(), 4);
  for (let index = 0; index < 4; index++) {
    await form.getByRole("combobox", { name: "Fungsi yang dikalibrasi", exact: true }).nth(index).selectOption("general");
    await form.getByLabel("Tanggal kalibrasi", { exact: true }).nth(index).fill("2026-11-20");
    await form.getByLabel("Nomor sertifikat", { exact: true }).nth(index).fill("CI-GROUP-" + index);
    await form.getByRole("combobox", { name: "Versi bukti sertifikat", exact: true }).nth(index).selectOption(fixture.certificateVersionId);
    assert.equal(await form.getByLabel("Jadwal berikutnya · opsional", { exact: true }).nth(index).inputValue(), "");
  }
  await page.setViewportSize({ width: 390, height: 844 }); await contained();
  await page.getByRole("dialog").evaluate(node => { node.scrollTop = 0; });
  await shot("real-group-completion-390.png");
  await form.getByLabel("Alasan penyelesaian", { exact: true }).fill("Synthetic CI grouped PIC review");
  await form.getByRole("checkbox").check();
  await form.getByRole("button", { name: "Selesaikan dan catat kalibrasi", exact: true }).click();
  await page.locator("[data-completion-receipt]").waitFor();
  for (const id of fixture.groupAssetIds) {
    const body = await get("/api/sistu/assets/" + id + "?lab=" + fixture.laboratoryId);
    assert.equal(body.calibrations.length, 1); assert.equal(body.calibrations[0].calibrationType, "EXTERNAL"); assert.equal(body.calibrations[0].dueAt, "");
  }
  evidence.checks.push("Four grouped assets each get exactly one actual record; manual due stays unknown");
  const overview = await get("/api/sistu/recalibration/overview?lab=" + fixture.laboratoryId);
  assert.equal(overview.plans.completed, 2);
  assert.ok(overview.calibrationTypes.internal.records >= 1); assert.ok(overview.calibrationTypes.external.records >= 6);
  const exportResponse = await context.request.get(origin + "/api/sistu/maintenance/export?" + new URLSearchParams({ lab: fixture.laboratoryId, kind: "RECALIBRATION_PLAN", year: "0" }));
  assert.equal(exportResponse.status(), 200); const workbook = await exportResponse.body(); assert.equal(workbook.subarray(0, 2).toString(), "PK");
  writeFileSync(join(folder, "real-plan-export.xlsx"), workbook);
  evidence.checks.push("Real overview reflects both completions and real XLSX export returns");
  for (const profile of ["foreign", "director"]) {
    const restricted = await browser.newContext();
    await restricted.addCookies([{ name: "satusnsu_main_session", value: fixture.cookies[profile], url: origin, httpOnly: true, sameSite: "Lax" }]);
    assert.equal((await restricted.request.get(origin + "/api/sistu/assets/" + fixture.singleAssetId + "?lab=" + fixture.laboratoryId)).status(), 403);
    await restricted.close();
  }
  evidence.checks.push("Real foreign-lab and director operational boundaries deny access");
  const director = await browser.newContext();
  await director.addCookies([{ name: "satusnsu_main_session", value: fixture.cookies.director, url: origin, httpOnly: true, sameSite: "Lax" }]);
  const me = async ctx => (await ctx.request.get(origin + "/api/auth/me")).json();
  const { username, role, dashboard } = await me(director);
  assert.deepEqual(dashboard, { revision: 0, panels: {} });
  const prefs = { username, role, revision: 0, panels: { home: { order: ["volume", "people"], hidden: ["history"] } } };
  const savePrefs = (ctx, data, from = origin) => ctx.request.post(origin + "/api/auth/dashboard", {
    data, headers: { Origin: from, "X-SatuSNSU-Request": "portal" },
  });
  assert.equal((await savePrefs(context, prefs)).status(), 403);
  assert.equal((await savePrefs(director, prefs, "https://example.invalid")).status(), 403);
  assert.equal((await savePrefs(director, { ...prefs, username: "different-account" })).status(), 409);
  assert.equal((await savePrefs(director, { ...prefs, panels: { access: {} } })).status(), 400);
  assert.equal((await savePrefs(director, prefs)).status(), 200);
  assert.equal((await savePrefs(director, prefs)).status(), 409);
  assert.deepEqual((await me(director)).dashboard, { revision: 1, panels: prefs.panels });
  assert.equal((await me(context)).dashboard, undefined);
  assert.equal((await savePrefs(director, { ...prefs, revision: 1, panels: {} })).status(), 200);
  assert.deepEqual((await me(director)).dashboard, { revision: 2, panels: {} });
  await director.close();
  evidence.checks.push("Director preference round trip, reset, stale session, origin, revision and PIC isolation");
  assert.deepEqual(evidence.consoleErrors, []); evidence.passed = true;
  await context.close();
} catch (error) {
  if (page && !page.isClosed()) {
    await page.screenshot({ path: join(folder, "failure.png"), animations: "disabled" }).catch(() => {});
    const forms = await page.locator("dialog").evaluateAll(nodes => nodes.map(node => ({
      open: node.open, title: node.querySelector("h2")?.textContent,
      labels: Array.from(node.querySelectorAll("label")).map(label => ({
        text: label.textContent, control: label.control?.outerHTML,
      })),
    }))).catch(() => []);
    writeFileSync(join(folder, "failure-form.json"), JSON.stringify({ url: page.url(), forms }, null, 2));
  }
  throw error;
} finally {
  await browser?.close(); portal.kill("SIGTERM"); api.kill("SIGTERM");
  writeFileSync(join(folder, "verification.json"), JSON.stringify(evidence, null, 2));
  // The fixture session manifest is deliberately not copied into artifacts.
  writeFileSync(join(folder, "runtime.log"), logs.join(""));
}
console.log(JSON.stringify({ passed: evidence.passed, checks: evidence.checks.length, screenshots: evidence.screenshots.length, stack: evidence.stack }));

import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { cpSync, existsSync, mkdirSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";
import { accountFor, adminJob, akipRecord, contextCookie, cooperationRecord, environmentSeries, feedback, inventoryAssets, kimia, massaLab, missingEnvironmentID, originalPlans, respondToFixture, sessionCookie, singlePlanId, upRecord } from "./fixtures/portal-routing.mjs";

import { assertBrowserTestEnvironment } from "./browser-test-environment.mjs";

const app = "http://127.0.0.1:3418", api = "http://127.0.0.1:8080", evidence = "portal-routing-browser-evidence";
assertBrowserTestEnvironment([app, api]);
const requests = [], unexpected = [], writes = [], errors = [], completed = [];
const labPath = "/labs/snsu-massa";
const homes = [
  ["mrb", "/dashboard/mrb", "Riwayat sertifikat"],
  ["tk", "/dashboard/tk", "Ringkasan SNSU TK"],
  ["deputy", "/dashboard/deputy", "Perbandingan MRB dan TK"],
  ["lab", labPath, "Mulai kerja"],
  ["service", "/service-desk", "Daftar kerja Tim Layanan"],
  ["cooperation", "/cooperation", "Rekaman dan bukti"],
  ["admin", "/admin-data", "Sumber SPARTA aktif"],
  ["akip", "/akip", "Capaian belum dipublikasikan"],
  ["up", "/up", "UP manual · Kimia"],
];

async function input(request) {
  let result = "";
  for await (const chunk of request) result += chunk;
  return JSON.parse(result);
}
let sessionOutage = false;
const dashboards = new Map();
const mock = createServer(async (request, response) => {
  const url = new URL(request.url, api), path = url.pathname.replace(/^\/main-portal/, "");
  const cookies = Object.fromEntries((request.headers.cookie || "").split(/;\s*/).filter(Boolean).map(part => part.split("=")));
  const owner = cookies[sessionCookie]?.replace(/^fixture-/, "");
  const account = accountFor(owner, cookies[contextCookie]);
  const send = (body, status = 200) => {
    response.writeHead(status, { "Content-Type": "application/json", "Cache-Control": "no-store" });
    response.end(JSON.stringify(body));
    return true;
  };
  requests.push({ owner, profile: account?.profile, method: request.method, path, query: Object.fromEntries(url.searchParams) });
  try {
    if (path === "/api/auth/login" && request.method === "POST") {
      const body = await input(request), signedIn = accountFor(body.username);
      if (!signedIn || body.password !== "fixture-password") return send({ error: "Fixture login gagal" }, 401);
      response.setHeader("Set-Cookie", [`${sessionCookie}=fixture-${body.username}; Path=/; HttpOnly; SameSite=Lax`, `${contextCookie}=; Path=/; Max-Age=0`]);
      return send(signedIn);
    }
    if (path === "/api/telemetry/frontend" && request.method === "POST") return send({}, 202);
    if (!account) return send({ error: "Sesi fixture diperlukan" }, 401);
    if (account.profile === "mrb" || account.profile === "tk") {
      account.dashboard = dashboards.get(owner) ?? { revision: 0, panels: {} };
      if (path === "/api/auth/dashboard" && request.method === "POST") {
        const { username, role, panels, revision } = await input(request);
        assert.equal(username, account.username);
        assert.equal(role, account.role);
        assert.equal(revision, account.dashboard.revision);
        dashboards.set(owner, { panels, revision: revision + 1 });
        return send(dashboards.get(owner));
      }
    }
    if (path === "/api/auth/me") return sessionOutage ? send({ error: "fixture outage" }, 503) : send(account);
    if (path === "/api/auth/context" && request.method === "POST") {
      const body = await input(request), selected = account.roles.find(item => item.role === body.role);
      if (!selected || request.headers["x-satusnsu-request"] !== "portal") return send({ error: "Konteks fixture ditolak" }, 403);
      response.setHeader("Set-Cookie", `${contextCookie}=${selected.role}; Path=/; HttpOnly; SameSite=Lax`);
      return send(selected);
    }
    if (path === "/api/auth/logout" && request.method === "POST") {
      response.setHeader("Set-Cookie", [`${sessionCookie}=; Path=/; Max-Age=0`, `${contextCookie}=; Path=/; Max-Age=0`]);
      return send({});
    }
    if (request.method !== "GET") {
      writes.push(path);
      return send({ error: "Fixture ini hanya menguji pembacaan." }, 405);
    }
    if (!respondToFixture({ path, query: url.searchParams, account }, send)) {
      unexpected.push(path + url.search);
      return send({ error: "Endpoint fixture belum terdaftar" }, 500);
    }
  } catch (error) {
    errors.push(error.message);
    if (!response.headersSent) send({ error: "Fixture gagal diproses" }, 500);
  }
});

let server, browser, failurePage, failureStep = "startup", substep = "prepare standalone build";
function checkpoint(step) {
  substep = step;
  const snapshot = { scenario: failureStep, substep, url: failurePage?.url(), completed, requests: requests.length, errors: errors.length };
  writeFileSync(evidence + "/progress.json", JSON.stringify(snapshot, null, 2));
  console.log(`[${snapshot.scenario}] ${step}`);
}
async function bounded(label, action, limit) {
  let timer;
  try {
    const timeout = new Promise((_, reject) => {
      timer = setTimeout(() => reject(new Error(`${label} exceeded ${limit / 1000}s at ${failureStep} / ${substep}`)), limit);
    });
    return await Promise.race([timeout, Promise.resolve().then(action)]);
  } finally {
    clearTimeout(timer);
  }
}
async function scenario(name, action) {
  failurePage = undefined;
  failureStep = name;
  checkpoint("start");
  await bounded("Scenario " + name, action, 75000);
  completed.push(name);
  checkpoint("passed");
}
async function newPage(profile, width = 1440, expectedMissingPath) {
  checkpoint(`open browser context for ${profile || "signed-out visitor"} at ${width}px`);
  const context = await browser.newContext({ viewport: { width, height: width === 390 ? 844 : 1050 }, locale: "id-ID", isMobile: width === 390, hasTouch: width === 390, reducedMotion: "reduce" });
  if (profile) await context.addCookies([{ name: sessionCookie, value: "fixture-" + profile, url: app }]);
  const page = await context.newPage();
  failurePage = page;
  page.on("pageerror", error => errors.push(`${page.url()}\n${error.stack || error.message}`));
  page.on("response", response => {
    const path = new URL(response.url()).pathname;
    if (response.status() >= 400 && path.startsWith("/api/") && !(response.status() === 404 && path === expectedMissingPath)) errors.push(`HTTP ${response.status()} ${response.url()}`);
  });
  return { context, page };
}
async function view(page, path, marker) {
  checkpoint("open " + path);
  await page.goto(app + path, { waitUntil: "domcontentloaded" });
  if (marker) await page.getByRole("heading", { name: marker, exact: true }).first().waitFor();
}
async function reload(page) {
  checkpoint("reload " + new URL(page.url()).pathname);
  await page.reload({ waitUntil: "domcontentloaded" });
}
async function back(page) {
  checkpoint("go back from " + new URL(page.url()).pathname);
  await page.goBack({ waitUntil: "domcontentloaded" });
}
function pathIs(page, path, query = {}) {
  checkpoint("verify URL " + path);
  const current = new URL(page.url());
  assert.equal(current.pathname, path);
  assert.deepEqual(Object.fromEntries(current.searchParams), query);
}
async function capture(page, name, homeMarker) {
  checkpoint("capture " + name);
  assert.deepEqual(errors, [], "Errors before capturing " + name);
  const content = page.locator("#page-content");
  await content.waitFor();
  const surfaces = page.locator("#page-content, dialog[open]");
  await surfaces.locator('[aria-busy="true"]:visible').first().waitFor({ state: "hidden" });
  await surfaces.getByRole("status").filter({ hasText: /^\s*Memuat\b/i }).first().waitFor({ state: "hidden" });
  if (homeMarker) await content.getByRole("heading", { name: homeMarker, exact: true }).first().waitFor();
  await page.waitForFunction(() => document.fonts.status === "loaded", undefined, { timeout: 5000 });
  assert.deepEqual(errors, [], "Errors after settling " + name);
  assert.equal(await page.getByRole("heading", { name: /This page couldn.t load|Application error/i }).count(), 0);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), true, "No page overflow in " + name);
  const screenshot = await page.screenshot({ animations: "disabled" });
  assert.deepEqual(errors, [], "Errors while capturing " + name);
  writeFileSync(`${evidence}/${name}.png`, screenshot);
  checkpoint("captured " + name);
}
async function verifyMaintenanceFooter(page, dialog, saveLabel, reasonLabel) {
  checkpoint("check footer and reason geometry for " + saveLabel);
  const scrollArea = dialog.locator("[data-maintenance-scroll]");
  const footer = dialog.locator("[data-maintenance-footer]");
  const save = footer.getByRole("button", { name: saveLabel, exact: true });
  const cancel = footer.getByRole("button", { name: "Batal", exact: true });
  const reason = scrollArea.getByRole("textbox", { name: reasonLabel, exact: true });
  await save.waitFor();
  await cancel.waitFor();
  await reason.waitFor();
  assert.equal(await reason.evaluate(input => input.required), true, reasonLabel + " is required");
  assert.equal(await footer.getByRole("textbox").count(), 0, "The fixed footer contains actions and save status, not draft fields");
  const bounds = () => save.evaluate((button, label) => {
    const panel = button.closest("dialog");
    const footer = button.closest("[data-maintenance-footer]");
    const scroll = button.form.querySelector("[data-maintenance-scroll]");
    const input = Array.from(scroll.querySelectorAll("input")).find(input => input.labels && Array.from(input.labels).some(node => node.textContent.includes(label)));
    const rect = element => element.getBoundingClientRect().toJSON();
    return {
      dialog: rect(panel),
      dialogMaxHeight: getComputedStyle(panel).maxHeight,
      footer: rect(footer),
      reason: rect(input),
      reasonInsideScroll: scroll.contains(input),
      controls: Array.from(footer.querySelectorAll("button"), action => ({ label: action.textContent.trim(), rect: rect(action) })),
      scroll: rect(scroll),
      footerOutsideScroll: !scroll.contains(footer),
      visualViewportHeight: visualViewport?.height,
      viewport: { top: 0, left: 0, right: innerWidth, bottom: innerHeight },
    };
  }, reasonLabel);
  const inside = (rect, area) => rect.width > 0 && rect.height > 0 &&
    rect.top >= area.top - 1 && rect.left >= area.left - 1 && rect.bottom <= area.bottom + 1 && rect.right <= area.right + 1;
  async function checkScrollBounds(reducedViewport) {
    const initialTop = await scrollArea.evaluate(body => body.scrollTop);
    try {
      for (const edge of ["top", "bottom"]) {
        checkpoint(`check ${saveLabel} and reason with fields at ${edge}${reducedViewport ? " in reduced viewport 390×500" : ""}`);
        await bounded("Maintenance footer geometry", async () => {
          const scrolled = await scrollArea.evaluate((body, edge) => {
            const bottom = body.scrollHeight - body.clientHeight;
            body.scrollTo({ top: edge === "top" ? 0 : bottom, behavior: "instant" });
            return { top: body.scrollTop, bottom };
          }, edge);
          if (reducedViewport) assert.ok(scrolled.bottom > 1, "The fields can scroll at viewport 390×500");
          assert.ok(Math.abs(scrolled.top - (edge === "top" ? 0 : scrolled.bottom)) <= 1, "The fields reached " + edge);
          const geometry = await bounds();
          if (reducedViewport) assert.equal(geometry.viewport.bottom, 500);
          assert.equal(geometry.footerOutsideScroll, true, "The footer is outside the scrollable fields");
          assert.ok(geometry.scroll.bottom <= geometry.footer.top + 1, "The footer does not overlap the scrolling fields");
          const { reason, controls, viewport } = geometry;
          assert.deepEqual(controls.map(control => control.label), ["Batal", saveLabel]);
          assert.equal(geometry.reasonInsideScroll, true, "The required reason belongs to the scrolling draft");
          for (const { label, rect } of controls) {
            assert.ok([geometry.footer, geometry.dialog, viewport].every(area => inside(rect, area)),
              `${label} is fully inside the footer, dialog and viewport: ${JSON.stringify(geometry)}`);
          }
        }, 5000);
      }
    } finally {
      await bounded("Restore maintenance field scroll", () => scrollArea.evaluate((body, top) => body.scrollTo({ top, behavior: "instant" }), initialTop), 5000);
    }
  }
  await checkScrollBounds(false);
  await reason.scrollIntoViewIfNeeded();
  const reasonBounds = await bounds();
  assert.ok([reasonBounds.scroll, reasonBounds.dialog, reasonBounds.viewport].every(area => inside(reasonBounds.reason, area)),
    reasonLabel + " can be fully revealed inside the scrolling form");
  assert.ok(reasonBounds.reason.bottom <= reasonBounds.footer.top + 1, "The reason does not overlap fixed save actions");
  const viewport = page.viewportSize();
  if (viewport?.width === 390) {
    await page.setViewportSize({ width: 390, height: 500 });
    try {
      checkpoint("settle the resized maintenance dialog");
      await bounded("Reduced viewport paint",
        () => page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))), 5000);
      await page.waitForFunction(() => {
        const panel = document.querySelector("dialog[open]");
        if (!panel) return false;
        const bounds = panel.getBoundingClientRect();
        return bounds.top >= 0 && bounds.bottom <= innerHeight + 1;
      }, undefined, { timeout: 5000 });
      if (saveLabel === "Simpan rekalibrasi") {
        const stageLabel = "Tahap rekalibrasi eksternal";
        const stage = scrollArea.getByRole("combobox", { name: stageLabel, exact: true });
        async function verifyOpeningField(field, label) {
          checkpoint(`reveal ${label} in the unified form at 390×500`);
          await bounded("Opening process field geometry", async () => {
            await field.scrollIntoViewIfNeeded();
            const geometry = await field.evaluate(input => {
              const body = input.closest("[data-maintenance-scroll]");
              return { field: input.getBoundingClientRect().toJSON(), body: body.getBoundingClientRect().toJSON(), scrollTop: body.scrollTop };
            });
            assert.ok(inside(geometry.field, geometry.body), `${label} is fully visible in the scrolling draft: ${JSON.stringify(geometry)}`);
          }, 5000);
        }
        await verifyOpeningField(stage, stageLabel);
        const originalStage = await stage.inputValue();
        try {
          await stage.selectOption("PLANNING");
          const dateLabel = "Perencanaan · tanggal";
          await verifyOpeningField(stage, stageLabel);
          await verifyOpeningField(scrollArea.getByLabel(dateLabel, { exact: true }), dateLabel);
          await checkScrollBounds(true);
        } finally {
          await stage.selectOption(originalStage);
        }
        assert.equal(await stage.inputValue(), originalStage);
      } else {
        await checkScrollBounds(true);
      }
    } catch (error) {
      await bounded("Reduced viewport failure screenshot",
        () => page.screenshot({ path: evidence + "/reduced-viewport-failure.png", animations: "disabled", timeout: 4500 }), 5000)
        .catch(cause => console.error(cause.message));
      throw error;
    } finally {
      await page.setViewportSize(viewport);
    }
  }
}
async function settlePaint(page) {
  // The access marker confirms the branch rendered. Flush its paint and any
  // effects while leaving unrelated authenticated link prefetches alone.
  checkpoint("settle mounted route before scoped assertions");
  await bounded("Browser paint", () => page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))), 5000);
}
async function deny(page, path, marker, prohibited) {
  const offset = requests.length;
  await view(page, path, marker);
  await settlePaint(page);
  assert.deepEqual(requests.slice(offset).filter(request => request.method === "GET" && prohibited.test(request.path)), [], `Denied route attempted scoped reads: ${path}`);
}
async function signIn(page, profile) {
  checkpoint("submit fixture login");
  await page.getByLabel("Username", { exact: true }).fill(profile);
  await page.getByLabel("Kata sandi", { exact: true }).fill("fixture-password");
  await page.getByRole("button", { name: "Masuk", exact: true }).click();
}
async function waitForLoginForm(page) {
  checkpoint("wait for the visible sign-in form");
  await page.getByRole("textbox", { name: "Username", exact: true }).waitFor();
  await page.getByLabel("Kata sandi", { exact: true }).waitFor();
  await page.getByRole("button", { name: "Masuk", exact: true }).waitFor();
}
async function switchTaskContext(page, button, role) {
  checkpoint("switch task context to " + role);
  // The action reloads the same URL. Verify its API response and destination
  // content explicitly, without coupling the click to a generic load event.
  const [response] = await Promise.all([
    page.waitForResponse(response => new URL(response.url()).pathname === "/api/auth/context", { timeout: 15000 }),
    page.getByRole("button", { name: button, exact: true }).click({ noWaitAfter: true, timeout: 15000 }),
  ]);
  checkpoint("verify selected task context " + role);
  assert.equal(response.status(), 200);
  // Reload can abort the original fetch body after its Set-Cookie was applied.
  // The context request shares browser cookies and verifies the active session.
  const session = await page.context().request.get(app + "/api/auth/me", { timeout: 10000 });
  assert.equal(session.status(), 200);
  assert.equal((await session.json()).role, role);
  await session.dispose();
}

try {
  mkdirSync(evidence, { recursive: true });
  checkpoint("prepare standalone build");
  cpSync(".next/static", ".next/standalone/.next/static", { recursive: true });
  if (existsSync("public")) cpSync("public", ".next/standalone/public", { recursive: true });
  await new Promise((resolve, reject) => { mock.once("error", reject); mock.listen(8080, "127.0.0.1", resolve); });
  server = spawn(process.execPath, [".next/standalone/server.js"], { env: { ...process.env, PORT: "3418", HOSTNAME: "127.0.0.1", API_INTERNAL_URL: api }, stdio: "inherit" });
  for (let attempt = 0; attempt < 100; attempt++) {
    if (await fetch(app + "/healthz", { signal: AbortSignal.timeout(1000) }).then(response => response.ok).catch(() => false)) break;
    if (attempt === 99 || server.exitCode !== null) throw new Error("Compiled portal did not start.");
    await pause(200);
  }
  browser = await chromium.launch({ headless: true, timeout: 15000 });

  for (const width of [1440, 390]) await scenario("early-navigation-" + width, async () => {
    const { page, context } = await newPage("mrb", width);
    const diagnostics = [];
    page.on("console", message => { if (message.type() === "error") diagnostics.push(message.text()); });
    let release;
    const blocked = new Promise(resolve => { release = resolve; });
    await page.route(url => url.pathname.startsWith("/_next/static/") && url.pathname.endsWith(".js"), async route => {
      await blocked;
      await route.continue();
    });
    try {
      await page.goto(app + "/dashboard/mrb/reports", { waitUntil: "commit" });
      await page.waitForFunction(() => Boolean(window.snsuNavigation));
      const button = page.locator(".menu-button");
      const group = page.locator("button.nav-parent[aria-controls]").first();
      const download = page.locator('#page-content button[aria-label^="Unduh "]').first();
      assert.equal(await download.isDisabled(), true);
      await button.click();
      assert.equal(await button.getAttribute("aria-expanded"), String(width === 390));
      if (width === 1440) await button.click();
      const expanded = await group.getAttribute("aria-expanded");
      await group.click();
      assert.notEqual(await group.getAttribute("aria-expanded"), expanded);
      release();
      await page.waitForFunction(() => !window.snsuNavigation && document.querySelector(".app-shell")?.dataset.interactive === "true");
      await page.waitForLoadState("load");
      await settlePaint(page);
      assert.equal(await button.getAttribute("aria-expanded"), "true");
      assert.notEqual(await group.getAttribute("aria-expanded"), expanded);
      assert.equal(await download.isEnabled(), true);
      if (width === 390) await page.keyboard.press("Escape");
      else await button.click();
      await page.locator('.menu-button[aria-expanded="false"]').waitFor();
      assert.deepEqual(diagnostics, []);
    } finally {
      release();
      await context.close();
    }
  });

  await scenario("lab-index-documents", async () => {
    const { context } = await newPage("lab", 390);
    try {
      for (const task of ["recalibration", "maintenance", "movements", "documents/folders", "personnel", "quality", "capabilities", "recap", "environment", "customer-coverage"]) {
        const start = requests.length;
        const response = await context.request.get(app + labPath + "/" + task, { maxRedirects: 0 });
        assert.equal(response.status(), 200, task);
        assert.match(await response.text(), /id="dashboard-navigation"/, task);
        const reads = requests.slice(start);
        assert.equal(reads.filter(r => r.path === "/api/auth/me").length, 1, task);
        assert.ok(reads.every(r => r.path === "/api/auth/me" ||
          r.path === "/api/sistu" && r.query.catalog === "access" && r.query.lab === massaLab.id), task);
      }
    } finally { await context.close(); }
  });

  await scenario("session-outage", async () => {
    const { page, context } = await newPage("tk");
    try {
      sessionOutage = true;
      const start = requests.length;
      await view(page, "/dashboard/tk");
      await page.getByRole("button", { name: "Coba lagi" }).waitFor();
      pathIs(page, "/dashboard/tk");
      assert.equal(await page.locator("a.brand-home").count(), 0);
      assert.ok(!requests.slice(start).some(r => r.path.startsWith("/api/analytics/")));
      const filtered = await context.request.get(app + "/dashboard/tk?year=2025");
      assert.equal(filtered.status(), 503);
      assert.equal(filtered.headers()["cache-control"], "no-store");
      assert.match(await filtered.text(), /Coba lagi/);
      sessionOutage = false;
      await page.getByRole("button", { name: "Coba lagi" }).click();
      await page.locator("a.brand-home").waitFor();
      pathIs(page, "/dashboard/tk");
    } finally {
      sessionOutage = false;
      await context.close();
    }
  });

  for (const [profile, home, marker] of homes) await scenario("home-" + profile, async () => {
    const { page, context } = await newPage(profile);
    const start = requests.length;
    await view(page, "/", marker);
    pathIs(page, home);
    assert.equal(await page.locator("a.brand-home").getAttribute("href"), home);
    if (profile === "lab") await page.locator("[data-calibration-overview]").getByRole("button", { name: "Lihat data jadwal", exact: true }).waitFor();
    if (profile === "up") await page.getByText("Belum ada transaksi yang sesuai filter ini.", { exact: true }).waitFor();
    await capture(page, failureStep + "-1440", marker);
    const reads = requests.slice(start).filter(r => r.method === "GET");
    if (profile === "mrb") {
      const focus = page.locator('article[data-chart="postponed-Bidang"]');
      assert.equal(await focus.getAttribute("data-deferred"), "true");
      assert.equal(reads.some(r => r.path === "/api/table-view"), false, "Do not request off-screen analysis");
      await focus.scrollIntoViewIfNeeded();
      await page.locator('article[data-chart="postponed-Bidang"][aria-busy="false"]').waitFor();
      assert.ok(requests.slice(start).some(r => r.path === "/api/table-view"));
    }
    assert.equal(reads.filter(r => r.path === "/api/auth/me").length, 2, "One session check for the alias and one for the document");
    assert.deepEqual(await page.evaluate(() => performance.getEntriesByType("resource")
      .filter(e => new URL(e.name).pathname === "/api/auth/me").map(e => e.name)), [], "Hydration must not check the session again");
    for (const path of ["/api/analytics/mrb-performance", "/api/certificates/history", "/api/sparta/insights", "/api/analytics/executive",
      "/api/sistu/workspaces", "/api/sistu/recalibration/overview", "/api/feedback-followup", "/api/cooperation/records", "/api/akip/access", "/api/manual-up/access"]) {
      assert.ok(reads.filter(r => r.path === path).length <= 1, "Duplicate initial read " + path);
    }
    checkpoint("close browser context");
    await context.close();
  });

  await scenario("director-preferences", async () => {
    const { context, page } = await newPage("mrb", 1440);
    await view(page, "/dashboard/mrb", "Riwayat sertifikat");
    const button = name => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    await page.locator('[data-chart="personnel"]').waitFor();
    await page.locator('[data-chart="history-year"] svg[role="img"][data-visual-type="line"]').waitFor();
    assert.equal(await page.locator('[data-chart="history-year"] dl, [data-chart="history-customers"] svg:not([aria-hidden="true"])').count(), 0);
    assert.equal(await page.locator('[data-chart="history-customers"] dd').last().textContent(), "7");
    await capture(page, "mrb-inline-1440");
    await page.locator('[data-chart="history-year"]').evaluate(node => node.scrollIntoView({ block: "center" }));
    await capture(page, "mrb-history-1440");
    await button("Pindahkan Jumlah personel per tim").dragTo(page.locator('[data-chart="gender"]'));
    await page.waitForFunction(() => document.querySelector('[data-layout="people"] [data-chart]')?.dataset.chart === "gender");
    await button("Urungkan").click();
    await page.waitForFunction(() => document.querySelector('[data-layout="people"] [data-chart]')?.dataset.chart === "personnel");
    await button("Susunan widget").click();
    await dialog.getByText("Volume layanan", { exact: true }).locator("..").locator("[draggable]").dragTo(dialog.getByText("Sumber daya manusia", { exact: true }));
    await button("Sembunyikan Riwayat sertifikat").click();
    await capture(page, "atur-tampilan-1440");
    await button("Simpan").click();
    await dialog.waitFor({ state: "hidden" });
    await button("Kelola halaman").click();
    const option = name => dialog.getByRole("checkbox", { name, exact: true });
    assert.equal(await option("CMC").isChecked(), true);
    assert.equal(await dialog.getByRole("checkbox").count(), 35);
    assert.equal(await dialog.locator("[draggable]").count(), 0);
    await capture(page, "pilih-halaman-mrb-1440");
    await dialog.getByRole("searchbox", { name: "Cari halaman" }).fill("peer");
    await option("Peer Review").uncheck();
    await dialog.getByRole("searchbox", { name: "Cari halaman" }).fill("CMC");
    await option("CMC").uncheck();
    await capture(page, "kelola-halaman-1440");
    await button("Simpan").click();
    await dialog.waitFor({ state: "hidden" });
    const start = requests.length;
    await reload(page);
    await page.getByRole("heading", { name: "Volume layanan" }).waitFor();
    assert.equal(requests.slice(start).some(req => req.path === "/api/certificates/history"), false);
    assert.equal(await page.locator('a[href*="/peer-review"]').count(), 0);
    assert.equal(await page.locator('nav a[href*="/scientific/cmc"]').count(), 0);
    await page.locator('.app-shell[data-interactive="true"]').waitFor();
    await button("Cari insight").click();
    await dialog.getByRole("searchbox", { name: "Cari insight" }).fill("CMC");
    assert.equal(await dialog.locator('a[href*="/scientific/cmc"]').count(), 0);
    await button("Tutup pencarian insight").click();
    await dialog.waitFor({ state: "hidden" });
    assert.equal(dashboards.get("mrb").panels.home.order[0], "volume");
    await page.setViewportSize({ width: 390, height: 780 });
    await button("2 widget disembunyikan").click();
    await button("Turunkan Volume layanan").click();
    await capture(page, "atur-tampilan-390");
    await button("Batal").click();
    await button("2 widget disembunyikan").click();
    await button("Atur ulang").click();
    await button("Simpan").click();
    await dialog.waitFor({ state: "hidden" });
    await page.getByRole("heading", { name: "Riwayat sertifikat" }).waitFor();
    assert.deepEqual(dashboards.get("mrb").panels["menu.scientific"].hidden, ["peer-review", "cmc"]);
    await button("Buka navigasi").click();
    await button("Kelola halaman").click();
    assert.equal(await option("Peer Review").isChecked(), false);
    await capture(page, "kelola-halaman-390");
    await dialog.getByRole("combobox", { name: "Bagian menu" }).selectOption("hidden");
    assert.equal(await dialog.getByRole("checkbox").count(), 2);
    await capture(page, "halaman-tersembunyi-390");
    await option("CMC").press("Space");
    assert.equal(await dialog.getByRole("checkbox").count(), 1);
    assert.ok(await option("Peer Review").evaluate(node => node === document.activeElement));
    await button("Batal").click();
    await dialog.waitFor({ state: "hidden" });
    assert.deepEqual(dashboards.get("mrb").panels["menu.scientific"].hidden, ["peer-review", "cmc"]);
    await button("Kelola halaman").click();
    await button("Atur ulang").click();
    await button("Simpan").click();
    await dialog.waitFor({ state: "hidden" });
    assert.deepEqual(dashboards.get("mrb").panels, {});
    await page.locator('nav a[href*="/scientific/cmc"]').first().waitFor({ state: "attached" });
    await context.close();
  });

  await scenario("director-page-picker", async () => {
    const { context, page } = await newPage("tk", 1440);
    await view(page, "/dashboard/tk", "Ringkasan SNSU TK");
    const dialog = page.getByRole("dialog", { name: "Kelola halaman" });
    const button = name => dialog.getByRole("button", { name, exact: true });
    const checkbox = name => dialog.getByRole("checkbox", { name, exact: true });
    const open = page.getByRole("button", { name: "Kelola halaman", exact: true });
    await page.locator('.app-shell[data-interactive="true"]').waitFor();
    await open.click();
    await checkbox("Human Resources").waitFor();
    assert.equal(await dialog.getByRole("checkbox").count(), 20);
    assert.equal(await dialog.getByText("Sumber belum tersedia").count(), 1);
    await capture(page, "pilih-halaman-tk-1440");
    await dialog.getByRole("button", { name: /^Layanan/ }).click();
    await button("Sembunyikan semua").click();
    assert.equal(await dialog.getByRole("checkbox", { checked: true }).count(), 0);
    await button("Simpan").click();
    await dialog.waitFor({ state: "hidden" });
    assert.deepEqual(dashboards.get("tk").panels.menu.hidden, ["services"]);
    await open.click();
    const find = dialog.getByRole("searchbox");
    await find.fill("no such menu item");
    await dialog.getByText("Halaman tidak ditemukan").waitFor();
    await find.fill("sertifikat");
    await checkbox("Sertifikat & penyelesaian").press("Space");
    await button("Hapus pencarian").click();
    await dialog.getByRole("button", { name: /^Layanan/ }).click();
    assert.equal(await dialog.getByRole("checkbox", { checked: true }).count(), 1);
    await capture(page, "halaman-tk-sebagian");
    await button("Atur urutan").click();
    await button("Naikkan Layanan").click();
    await dialog.getByRole("button", { name: "Layanan", exact: true }).click();
    await button("Naikkan Sertifikat & penyelesaian").click();
    await capture(page, "urutan-halaman-tk");
    await button("Pilih halaman").click();
    assert.equal(await dialog.getByRole("checkbox").first().getAttribute("aria-label"), "Sertifikat & penyelesaian");
    await button("Simpan").click();
    await dialog.waitFor({ state: "hidden" });
    assert.equal(dashboards.get("tk").panels.menu.order[0], "services");
    await reload(page);
    await page.locator('.app-shell[data-interactive="true"]').waitFor();
    assert.equal(await page.locator("#nav-services a").count(), 1);
    await open.click();
    for (const [width, height] of [[768, 900], [390, 844], [320, 500]]) {
      await page.setViewportSize({ width, height });
      await settlePaint(page);
      assert.ok(await dialog.evaluate(el => el.scrollWidth <= el.clientWidth + 1 &&
        [...el.querySelectorAll("footer button")].every(button => button.getBoundingClientRect().bottom <= innerHeight + 1)));
      await capture(page, "pilih-halaman-tk-" + width);
    }
    await dialog.getByRole("combobox", { name: "Bagian menu" }).selectOption("services");
    await button("Tampilkan semua").click();
    assert.equal(await dialog.getByRole("checkbox", { checked: false }).count(), 0);
    await button("Atur ulang").click();
    await button("Simpan").click();
    await dialog.waitFor({ state: "hidden" });
    assert.deepEqual(dashboards.get("tk").panels, {});
    await context.close();
  });

  await scenario("director-cmc-widgets", async () => {
    const { context, page } = await newPage("mrb", 390);
    const cmc = page.locator("[data-director-cmc]");
    const annual = cmc.locator('[data-chart="mrb-cmc-count"]');
    const stages = cmc.locator('[data-chart="cmc-submissions"]');
    const order = first => page.waitForFunction(id => document.querySelector("[data-director-cmc] [data-chart]")?.dataset.chart === id, first);
    const button = name => page.getByRole("button", { name, exact: true });
    await view(page, "/dashboard/mrb/scientific/cmc?year=2026", "Status pengajuan CMC");
    await annual.locator('svg[data-visual-type="column"]').waitFor();
    assert.equal(await annual.locator("g[data-missing]").count(), 1);
    assert.equal(await annual.locator('[data-chart-category="Radiasi Pengion"] text').textContent(), "0");
    assert.equal(await stages.locator('svg[data-visual-type="bar"] rect').count(), 10);
    assert.equal(await cmc.locator("article :is(table, strong, dl)").count(), 0);
    for (const width of [1440, 768, 390]) {
      await page.setViewportSize({ width, height: 940 });
      await capture(page, "cmc-widgets-" + width);
      const tick = annual.locator('svg[data-visual-type="column"] text').first();
      assert.ok((await tick.boundingBox()).height >= 10, "Readable annual chart labels at " + width);
      assert.equal((await annual.locator("svg text").allTextContents()).some(s => /^\d+,\d+$/.test(s)), false);
    }
    checkpoint("touch moves the chart without opening its data");
    await cmc.evaluate(el => window.scrollBy(0, el.getBoundingClientRect().top - 110));
    const grip = await button("Pindahkan Jumlah CMC per tahun").boundingBox();
    const dest = await stages.boundingBox();
    assert.ok(grip.y > 60 && dest.y + 44 < 940, "Both widgets are within the touch viewport");
    const touch = await context.newCDPSession(page);
    const send = (type, y) => touch.send("Input.dispatchTouchEvent", { type, touchPoints: y ? [{ x: grip.x + grip.width / 2, y }] : [] });
    const startY = grip.y + grip.height / 2;
    await send("touchStart", startY);
    for (let n = 1; n <= 10; n++) await send("touchMove", startY + (dest.y + 44 - startY) * n / 10);
    await send("touchEnd");
    await order("cmc-submissions");
    await reload(page);
    await order("cmc-submissions");
    await button("Sembunyikan widget Status pengajuan CMC").click();
    await stages.waitFor({ state: "detached" });
    await capture(page, "cmc-hidden-390");
    await button("1 widget disembunyikan").click();
    await button("Atur ulang").click();
    await button("Simpan").click();
    await order("mrb-cmc-count");
    await view(page, "/dashboard/mrb/scientific/cmc?year=0", "Status pengajuan CMC");
    await annual.locator('svg[data-visual-type="grouped-column"]').waitFor();
    await page.setViewportSize({ width: 1440, height: 900 });
    await capture(page, "cmc-all-years");
    assert.equal(new URL(await annual.getByRole("link", { name: /Lihat data/ }).getAttribute("href"), app).searchParams.get("year"), "0");
    assert.deepEqual(dashboards.get("mrb").panels, {});
    await context.close();
  });

  await scenario("sistu-feature-vs-records", async () => {
    const { context, page } = await newPage("lab", 390);
    await view(page, labPath, "Mulai kerja");
    const search = page.getByRole("search", { name: "Cari rekaman lab" });
    const input = search.getByRole("searchbox");
    await input.fill("alat");
    await search.getByRole("region", { name: "Fitur lab" }).waitFor();
    await input.press("Enter");
    const results = page.getByRole("heading", { name: "Hasil pencarian “alat”", exact: true });
    await results.waitFor();
    assert.equal(await search.getByRole("region", { name: "Fitur lab" }).count(), 0);
    assert.equal(await results.evaluate(node => node.getBoundingClientRect().bottom <= innerHeight), true);
    await search.getByRole("button", { name: "Semua fitur lab" }).click();
    await search.getByRole("link", { name: /Inventaris alat/ }).waitFor();
    await context.close();
  });

  await scenario("sistu-kimia-capabilities", async () => {
    const { context, page } = await newPage("kimia", 390);
    const start = requests.length;
    await view(page, "/labs/snsu-kimia", "Mulai kerja");
    await page.getByRole("button", { name: "Semua fitur lab" }).click();
    const directory = page.getByRole("region", { name: "Fitur lab" });
    assert.equal(await directory.getByRole("link").count(), 13);
    const up = new URL(await directory.getByRole("link", { name: /^UP manual/ }).getAttribute("href"), app);
    assert.equal(up.pathname, "/up");
    assert.equal(up.searchParams.get("lab"), kimia.id);
    await directory.getByRole("link", { name: /Metode & kapabilitas/ }).click();
    await page.getByRole("button", { name: "Tambah metode" }).click();
    const form = page.getByRole("dialog", { name: "Tambah metode" });
    await form.getByRole("checkbox", { name: "Gas uji", exact: true }).waitFor();
    assert.equal(await form.locator('input[name="fields"]').count(), 1);
    const calls = requests.slice(start).filter(r => r.path.startsWith("/api/sistu/"));
    assert.ok(calls.every(r => !r.query.lab || r.query.lab === kimia.id));
    assert.equal(calls.filter(r => r.path === "/api/sistu/summary" && r.query.projection === "options").length, 1,
      "the filter and the active lab form share a single catalogue read");
    assert.equal(calls.some(r => r.path === "/api/sistu/recalibration/overview"), false);
    await capture(page, "sistu-kimia-method-390");
    await context.close();
  });

  await scenario("director-page-widgets", async () => {
    const { context, page } = await newPage("mrb", 1440);
    await view(page, "/dashboard/mrb/cooperation/national-cooperation", "Mitra dan kelengkapan dokumen");
    const button = name => page.getByRole("button", { name, exact: true });
    const partner = page.locator('[data-widget-id="partners"]');
    const activities = page.locator('[data-widget-id="activities"]');
    await partner.getByRole("button", { name: /Pindahkan/ }).dragTo(activities);
    await page.waitForFunction(() => document.querySelector("[data-widget-id]")?.dataset.widgetId === "activities");
    await capture(page, "widget-cooperation-drag");
    checkpoint("keep a widget visible when saving is not acknowledged");
    await page.route("**/api/auth/dashboard", route => route.fulfill({ json: { error: "Tampilan belum tersimpan." } }), { times: 1 });
    await button("Sembunyikan widget Mitra dan kelengkapan dokumen").click();
    await page.getByRole("alert").filter({ hasText: "Tampilan belum tersimpan." }).waitFor();
    assert.equal(await partner.isVisible(), true);
    await button("Tutup pesan").click();
    await button("Sembunyikan widget Mitra dan kelengkapan dokumen").click();
    await partner.waitFor({ state: "detached" });
    await button("Urungkan").click();
    await partner.waitFor();
    await button("Sembunyikan widget Mitra dan kelengkapan dokumen").click();
    await partner.waitFor({ state: "detached" });
    await reload(page);
    await page.getByRole("heading", { name: "Kegiatan yang dilaporkan" }).waitFor();
    assert.equal(await page.getByRole("heading", { name: "Mitra dan kelengkapan dokumen" }).count(), 0);
    await page.getByText("Sumber dan cara membaca", { exact: true }).waitFor();
    await button("1 widget disembunyikan").click();
    await button("Atur ulang").click();
    await button("Simpan").click();
    await page.getByRole("heading", { name: "Mitra dan kelengkapan dokumen" }).waitFor();
    await context.close();
  });

  await scenario("director-calendar-widgets", async () => {
    const { context, page } = await newPage("mrb", 390);
    const button = name => page.getByRole("button", { name, exact: true });
    const settings = page.getByRole("dialog", { name: "Susunan widget" });
    const schedule = page.getByRole("region", { name: "Jadwal Rekalibrasi", exact: true });
    const history = page.getByRole("combobox", { name: "Tahun riwayat" });
    const costs = page.locator("[data-recalibration-cost-summary]");
    const save = async () => {
      await button("Simpan").click();
      await settings.waitFor({ state: "hidden" });
    };
    await view(page, "/dashboard/mrb/scientific/recalibration", "Biaya rekalibrasi per lab");
    await history.waitFor();
    await button("Susunan widget").click();
    await settings.getByText("Jadwal Rekalibrasi", { exact: true }).locator("../..").locator("summary").click();
    await button("Sembunyikan Daftar jadwal per lab").click();
    await button("Naikkan Riwayat pelaksanaan").click();
    await capture(page, "atur-rekalibrasi-390");
    await save();
    await reload(page);
    await costs.waitFor();
    await history.waitFor();
    assert.equal(await schedule.getByRole("heading", { name: /^Jadwal [0-9]+$/ }).count(), 0);
    assert.ok((await history.boundingBox()).y < (await schedule.boundingBox()).y);
    await button("1 widget disembunyikan").click();
    await button("Sembunyikan Jadwal Rekalibrasi").click();
    await button("Sembunyikan Riwayat pelaksanaan").click();
    await save();
    const start = requests.length;
    await reload(page);
    await page.getByText("Semua widget disembunyikan", { exact: true }).waitFor();
    assert.equal(await schedule.count(), 0);
    assert.equal(await history.count(), 0);
    assert.equal(requests.slice(start).some(r => ["/api/analytics/recalibration-calendar", "/api/table-view"].includes(r.path)), false);
    await button("Semua widget disembunyikan").click();
    await button("Atur ulang").click();
    await save();
    await costs.waitFor();
    await schedule.getByRole("heading", { name: /^Jadwal [0-9]+$/ }).waitFor();
    await history.waitFor();
    assert.ok((await history.boundingBox()).y > (await schedule.boundingBox()).y);
    await context.close();
  });

  await scenario("director-tk-widgets", async () => {
    const { context, page } = await newPage("tk", 390);
    await view(page, "/dashboard/tk", "Ringkasan SNSU TK");
    const button = name => page.getByRole("button", { name, exact: true });
    await page.locator('[data-chart="tk-personnel"]').waitFor();
    checkpoint("move TK personnel with arrow key once the interactive handle is mounted");
    const movePersonnel = button("Pindahkan Jumlah personel per tim");
    await movePersonnel.scrollIntoViewIfNeeded();
    await movePersonnel.press("ArrowRight");
    await page.waitForFunction(() => document.querySelector('[data-widget-id="gender"]')?.nextElementSibling?.dataset.widgetId === "personnel");
    await button("Sembunyikan widget Kualifikasi pendidikan").click();
    await page.locator('[data-chart="tk-education"]').waitFor({ state: "detached" });
    await reload(page);
    await page.locator('[data-chart="tk-personnel"]').waitFor();
    assert.equal(await page.locator('[data-chart="tk-education"]').count(), 0);
    assert.equal(await page.locator('[data-chart="tk-personnel"]').getByText("Data TK belum tersedia").count(), 1);
    await button("1 widget disembunyikan").click();
    for (const label of ["Angka utama", "Perkembangan sertifikat", "Komposisi layanan", "Sumber daya manusia"]) await button("Sembunyikan " + label).click();
    await button("Simpan").click();
    await page.getByRole("dialog").waitFor({ state: "hidden" });
    const start = requests.length;
    await reload(page);
    await page.getByText(/Tidak ada widget yang ditampilkan/).waitFor();
    assert.equal(requests.slice(start).some(r => r.path === "/api/analytics/executive"), false);
    assert.deepEqual(dashboards.get("mrb").panels, {});
    await button("Semua widget disembunyikan").click();
    await button("Atur ulang").click();
    await button("Simpan").click();
    await page.getByRole("heading", { name: "Perkembangan sertifikat", exact: true }).waitFor();
    const hrStart = requests.length;
    await view(page, "/dashboard/tk/qms/human-resources", "Komposisi SDM");
    await page.locator('[data-chart="tk-personnel"]').waitFor();
    await capture(page, "tk-people-390");
    assert.equal(await page.locator('[data-visual-type="empty"]').count(), 4);
    assert.equal(requests.slice(hrStart).some(r => ["/api/analytics/mrb-performance", "/api/table-view"].includes(r.path)), false);
    await page.setViewportSize({width: 1440, height: 900});
    await capture(page, "tk-people-1440");
    await context.close();
  });

  for (const width of [1440, 390]) await scenario("sistu-" + width, async () => {
    const { page, context } = await newPage("lab", width);
    await view(page, labPath, "Mulai kerja");
    await page.locator("[data-calibration-overview]").getByRole("button", { name: "Lihat data jadwal", exact: true }).waitFor();
    await capture(page, "home-lab-" + width, "Mulai kerja");
    const finder = page.getByRole("search", { name: "Cari rekaman lab" });
    const input = finder.getByRole("searchbox"), matches = finder.getByRole("region", { name: "Fitur lab" });
    const beforeSearch = requests.length;
    await input.fill("pinjam alat");
    const movement = matches.getByRole("link", { name: /Alat keluar/ });
    await movement.waitFor();
    assert.equal(new URL(await movement.getAttribute("href"), app).pathname, labPath + "/movements");
    await input.fill("suhu");
    await matches.getByRole("link", { name: /Pengamatan ruangan/ }).waitFor();
    await finder.getByRole("button", { name: "Semua fitur lab" }).click();
    assert.equal(await matches.getByRole("link").count(), 12);
    assert.equal(await matches.getByRole("link", { name: /^UP manual/ }).count(), 0);
    for (const [label, path] of [[/^Tindak lanjut masukan/, "feedback"], [/^Cakupan pelanggan/, "customer-coverage"]]) {
      assert.equal(new URL(await matches.getByRole("link", { name: label }).getAttribute("href"), app).pathname, labPath + "/" + path);
    }
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), true);
    await capture(page, "sistu-tasks-" + width);
    assert.equal(requests.slice(beforeSearch).some(r => r.path.startsWith("/api/sistu/")), false, "Finding a task does not fetch records");
    const inventoryStart = requests.length;
    await matches.getByRole("link", { name: /Inventaris alat/ }).click();
    await page.getByRole("heading", { name: "Inventaris alat", exact: true }).first().waitFor();
    pathIs(page, labPath + "/equipment");
    // The heading can paint before the authorized Massa scope options arrive.
    // Finish that read before opening a forbidden lab, then forbid *all* Sistu reads.
    await page.getByRole("group", { name: "Cakupan sublingkup" }).locator("select:enabled").first().waitFor();
    const options = requests.slice(inventoryStart).filter(r => r.path === "/api/sistu/summary" && r.query.projection === "options");
    assert.deepEqual(options.map(r => r.query.lab), [massaLab.id]);
    if (width === 390) {
      // Arriving via the lab home can load the general dialog CSS last.
      const viewport = page.viewportSize();
      await page.locator("main tbody tr").filter({ hasText: inventoryAssets[0].name })
        .getByRole("link", { name: "Rincian", exact: true }).click();
      await page.getByRole("button", { name: "Catat kalibrasi", exact: true }).click();
      const dialog = page.getByRole("dialog", { name: "Catat kalibrasi" });
      const guide = dialog.getByRole("combobox", { name: "Lompat ke bagian formulir" });
      await guide.waitFor();
      await page.setViewportSize({ width, height: 500 });
      await page.evaluate(() => document.fonts.ready);
      assert.ok((await guide.boundingBox()).height <= 30, "Compact form guide survives navigation from the lab home");
      await capture(page, "sistu-calibration-from-home-390x500");
      await page.keyboard.press("Escape");
      await dialog.waitFor({ state: "hidden" });
      await page.setViewportSize(viewport);
    }
    await deny(page, "/labs/snsu-panjang/equipment", "Laboratorium tidak tersedia untuk akun ini", /^\/api\/sistu(?:\/|$)/);
    await deny(page, "/sistu/equipment?lab=SNSU-PANJANG", "Laboratorium tidak tersedia untuk akun ini", /^\/api\/sistu(?:\/|$)/);
    const asset = inventoryAssets[0], plan = originalPlans[0];
    await view(page, "/sistu/equipment?" + new URLSearchParams({ lab: massaLab.id, asset: asset.id, tab: "calibration" }), asset.name);
    pathIs(page, `${labPath}/equipment/${asset.id}/calibration`);
    assert.equal(await page.getByRole("tab", { name: "Kalibrasi", exact: true }).getAttribute("aria-selected"), "true");
    assert.equal(await page.getByRole("navigation", { name: "Bagian Peralatan" }).count(), 0, "Asset detail keeps its own tabs without a second task menu");
    const listParams = { year: "2026", q: "Vacuum" };
    const register = `${labPath}/recalibration`;
    await view(page, register + "?" + new URLSearchParams(listParams));
    await page.getByText(plan.data.name, { exact: true }).waitFor();
    const equipment = page.getByRole("navigation", { name: "Bagian Peralatan" });
    const taskPaths = ["/equipment", "/recalibration", "/movements", "/maintenance"].map(path => labPath + path);
    assert.equal(await equipment.count(), 0, "The shared sidebar or drawer is the only menu for equipment destinations");
    if (width === 390) await page.getByRole("button", { name: "Buka navigasi", exact: true }).click();
    const navigation = page.getByRole("navigation", { name: "Navigasi utama" });
    for (const [index, label] of ["Inventaris alat", "Rekalibrasi", "Alat keluar & kembali", "Pemeliharaan"].entries()) {
      const link = navigation.getByRole("link", { name: label, exact: true });
      await link.waitFor();
      assert.equal(new URL(await link.getAttribute("href"), app).pathname, taskPaths[index]);
    }
    assert.equal(await navigation.getByRole("link", { name: "Rekalibrasi", exact: true }).getAttribute("aria-current"), "page");
    if (width === 390) {
      await capture(page, "sistu-equipment-navigation-390");
      await navigation.getByRole("link", { name: "Inventaris alat", exact: true }).click();
      await page.getByRole("heading", { name: "Inventaris alat", exact: true }).first().waitFor();
      assert.equal(await page.getByRole("button", { name: "Buka navigasi", exact: true }).count(), 1);
      await back(page);
      await page.getByText(plan.data.name, { exact: true }).waitFor();
      pathIs(page, register, listParams);
      assert.equal(await page.locator(".navigation-feedback").count(), 0, "Back must not revive the previous navigation spinner");
    }
    await capture(page, "sistu-recalibration-register-" + width);
    const legacy = "/sistu/equipment?" + new URLSearchParams({ lab: massaLab.id, view: "maintenance", kind: "RECALIBRATION_PLAN", plan: singlePlanId, ...listParams });
    await view(page, legacy, plan.data.name);
    pathIs(page, `${labPath}/recalibration/${singlePlanId}`, listParams);
    await page.getByText("SN sumber " + plan.data.recalibration.serial, { exact: false }).waitFor();
    await page.waitForFunction(() => window.scrollY === 0);
    assert.equal(await equipment.count(), 0, "Plan detail retains its return link without a second task menu");
    await page.getByText("Sumber dan riwayat pencatatan", { exact: true }).click();
    await page.getByText("Kalender Rekal · baris 23", { exact: true }).waitFor();
    await capture(page, "sistu-plan-read-" + width);
    assert.equal(await page.getByRole("button", { name: /^(Perbarui proses|Edit rencana)$/ }).count(), 0, "Recalibration has one editing entry");
    const originalPlan = structuredClone(plan.data), startWrites = writes.length;
    const detailReadCount = requests.length;
    await page.getByRole("button", { name: "Edit rekalibrasi", exact: true }).click();
    const editor = page.getByRole("dialog", { name: "Edit rekalibrasi", exact: true });
    const form = editor.locator('[data-editor-intent="recalibration"]');
    await form.waitFor();
    const name = editor.getByRole("textbox", { name: "Nama alat / standar", exact: true });
    const stage = editor.locator("[data-process-stage]");
    assert.equal(await name.inputValue(), plan.data.name);
    await name.locator("..").getByText("SN sumber " + plan.data.recalibration.serial, { exact: true }).waitFor();
    assert.equal(await stage.count(), 1, "Identity, schedule and stage share one editor");
    assert.equal(await editor.getByText("Sel sumber Excel", { exact: true }).count(), 1);
    const historical = editor.locator("[data-historical-plan-fields]");
    assert.equal(await historical.locator("input,select,textarea").count(), 0, "Historical source values are visible without duplicating operational controls");
    await historical.locator("summary").click();
    await historical.getByText(/1\.234\.567/).waitFor();
    await historical.locator("summary").click();
    await editor.getByText(/sumber dan inventaris berbeda/i).first().waitFor();
    const linkedAsset = editor.getByRole("region", { name: "Alat inventaris terkait", exact: true });
    const picker = linkedAsset.locator("[data-asset-link-editor]");
    assert.equal(await picker.evaluate(details => details.open), false, "The established link is summarized before opening the picker");
    assert.equal(await editor.locator("[data-completion-action]").count(), 0, "Completion remains an explicit action from saved read details");
    assert.equal(await editor.getByRole("button", { name: /Selesaikan.*catat kalibrasi/ }).count(), 0);
    assert.deepEqual(await form.evaluate(form => Array.from(form.elements)
      .filter(control => control instanceof HTMLButtonElement && control.type === "submit")
      .map(button => button.textContent.trim())), ["Simpan rekalibrasi"]);
    await capture(page, "sistu-plan-editor-" + width);
    assert.equal(requests.slice(detailReadCount).some(r => r.path === "/api/sistu/maintenance/" + plan.id), false, "Opening the editor reuses the authorized detail's version history");
    const jump = editor.getByRole("combobox", { name: "Lompat ke bagian formulir" });
    await jump.selectOption({ label: await jump.locator("option").filter({ hasText: /\. Rincian biaya$/ }).innerText() });
    const costHeading = form.locator('[data-form-section="Rincian biaya"]');
    assert.equal(await costHeading.evaluate(summary => summary.parentElement.open && document.activeElement === summary), true);
    await capture(page, "sistu-plan-costs-" + width);
    await editor.getByRole("button", { name: /Ke isian wajib yang kosong/ }).click();
    assert.equal(await page.evaluate(() => document.activeElement?.getAttribute("aria-label")), "Alasan perubahan");
    const atSection = label => page.waitForFunction(name => document.querySelector('dialog[open] [aria-label="Lompat ke bagian formulir"] option:checked')
      ?.textContent?.endsWith(name), label, { timeout: 5000 });
    await atSection("Sebelum menyimpan");
    assert.equal(await jump.evaluate(select => {
      const style = getComputedStyle(select);
      const context = document.createElement("canvas").getContext("2d");
      context.font = style.font;
      const width = context.measureText(select.selectedOptions[0].textContent).width;
      return width <= select.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
    }), true, "The current section label fits alongside the required field shortcut");
    await capture(page, "sistu-plan-required-" + width);
    assert.equal(writes.length, startWrites, "Moving between sections never saves a plan");
    await verifyMaintenanceFooter(page, editor, "Simpan rekalibrasi", "Alasan perubahan");
    await picker.locator("summary", { hasText: "Ubah tautan inventaris" }).click();
    const selected = picker.locator("[data-selected-identity]");
    await selected.getByText(asset.name, { exact: true }).waitFor();
    await selected.getByText(new RegExp(asset.serial)).waitFor();
    assert.equal(await picker.getByRole("combobox").count(), 0, "Equipment search uses result buttons instead of a second dropdown");
    await picker.getByRole("button", { name: "Ganti alat", exact: true }).click();
    const search = picker.getByRole("searchbox", { name: "Cari alat inventaris untuk jadwal", exact: true });
    await search.fill("tidak-ada-alat-fixture");
    await picker.getByText(/Alat tidak ditemukan/).waitFor();
    await selected.getByText(asset.name, { exact: true }).waitFor();
    assert.equal(await picker.locator("button[data-asset-id]").count(), 0, "An empty search does not replace the selected equipment");
    const replacement = inventoryAssets[1];
    await search.fill(replacement.serial);
    assert.equal(await picker.locator("button[data-asset-id]").count(), 1);
    await capture(page, "sistu-plan-asset-picker-" + width);
    await search.press("ArrowDown");
    assert.equal(await page.evaluate(() => document.activeElement?.getAttribute("data-asset-id")), replacement.id, "ArrowDown reaches the visible equipment result");
    await page.keyboard.press("Enter");
    await selected.getByText(replacement.name, { exact: true }).waitFor();
    assert.equal(await name.inputValue(), originalPlan.name, "Choosing equipment preserves the literal schedule name");
    await picker.getByRole("button", { name: "Ganti alat", exact: true }).click();
    await search.fill(asset.serial);
    await picker.locator(`button[data-asset-id="${asset.id}"]`).click();
    await selected.getByText(asset.name, { exact: true }).waitFor();
    await stage.selectOption("CALIBRATION");
    await editor.getByRole("textbox", { name: "Alasan perubahan", exact: true }).fill("Draf pemeriksaan satu editor; tidak disimpan");
    assert.equal(await name.inputValue(), originalPlan.name);
    assert.equal(await editor.getByLabel("Dokumen acuan jadwal", { exact: true }).inputValue(), originalPlan.source);
    await form.locator('[data-form-section="Proses rekalibrasi"]').evaluate(title => title.scrollIntoView({ block: "start" }));
    await atSection("Proses rekalibrasi");
    await capture(page, "sistu-plan-process-" + width);
    assert.equal(writes.length, startWrites, "Equipment selection and stage changes do not auto-save a plan");
    checkpoint("discard one recalibration draft and return to filtered register");
    const discard = confirmation => confirmation.accept();
    page.on("dialog", discard);
    try { await editor.getByRole("button", { name: "Tutup formulir" }).click(); }
    finally { page.off("dialog", discard); }
    await editor.waitFor({ state: "hidden" });
    assert.deepEqual(plan.data, originalPlan, "Discard preserves persisted identity, schedule, source, costs and evidence");
    await page.getByRole("button", { name: "Edit rekalibrasi", exact: true }).click();
    await form.waitFor();
    assert.equal(await name.inputValue(), originalPlan.name);
    assert.equal(await stage.inputValue(), originalPlan.externalCalibration?.stage || "UNKNOWN", "Reopening the single editor reloads the saved stage");
    await editor.getByRole("button", { name: "Tutup formulir" }).click();
    await page.getByRole("link", { name: /Kembali ke daftar rekalibrasi/ }).click();
    await page.waitForURL(url => url.pathname === register);
    pathIs(page, register, listParams);
    await page.getByText(plan.data.name, { exact: true }).waitFor();
    assert.ok(requests.some(request => request.path === "/api/sistu/maintenance" && request.query.lab === massaLab.id && request.query.q === "Vacuum"));
    checkpoint("close browser context");
    await context.close();
  });

  await scenario("feedback-field", async () => {
    const { context, page } = await newPage("lab");
    const offset = requests.length;
    const filters = { year: "2026" }, feedbackPath = labPath + "/feedback";
    await view(page, `${feedbackPath}?${new URLSearchParams(filters)}`, "Apa tindak lanjut masukan layanan?");
    pathIs(page, feedbackPath, filters);
    const openRegister = page.getByRole("button", { name: "Buka daftar masukan (1)", exact: true });
    await openRegister.click();
    await page.getByText(feedback.comment, { exact: true }).waitFor();
    pathIs(page, feedbackPath, { ...filters, explore: "register" });
    await reload(page);
    await page.getByText(feedback.comment, { exact: true }).waitFor();
    pathIs(page, feedbackPath, { ...filters, explore: "register" });
    await back(page);
    await openRegister.waitFor();
    pathIs(page, feedbackPath, filters);
    assert.equal(await page.getByText(feedback.comment, { exact: true }).count(), 0);
    assert.equal(await page.getByRole("combobox", { name: "Laboratorium", exact: true }).count(), 0, "Lab feedback keeps its laboratory in the path");
    const labReads = requests.slice(offset).filter(request => request.path === "/api/feedback-followup");
    assert.ok(labReads.length > 0);
    assert.ok(labReads.every(request => request.query.field === "massa" && !Object.hasOwn(request.query, "lab")), "The Go feedback API receives its canonical field, never the lab UUID or an unscoped query");
    await context.close();
    const service = await newPage("service");
    const serviceOffset = requests.length;
    await view(service.page, "/service-desk?lab=massa", "Daftar kerja Tim Layanan");
    assert.equal(await service.page.getByRole("combobox", { name: "Laboratorium", exact: true }).inputValue(), "massa");
    assert.ok(requests.slice(serviceOffset).some(request => request.path === "/api/feedback-followup" && request.query.field === "massa"), "The service workspace still sends its own selectable field");
    await service.context.close();
  });

  await scenario("missing-environment-series", async () => {
    const missingPath = "/api/sistu/environment/" + missingEnvironmentID;
    const { context, page } = await newPage("lab", 1440, missingPath);
    const offset = requests.length;
    const filters = { year: "2026", parameter: "TEMPERATURE" };
    const environment = `${labPath}/environment`;
    const unavailable = page.waitForResponse(response => new URL(response.url()).pathname === missingPath);
    await view(page, `${environment}/${missingEnvironmentID}?${new URLSearchParams(filters)}`, "Pengamatan ruangan");
    assert.equal((await unavailable).status(), 404);
    await page.getByRole("alert").filter({ hasText: "Rincian seri tidak dapat dibuka: Seri tidak ditemukan dalam akses akun" }).waitFor();
    await settlePaint(page);
    pathIs(page, environment + "/" + missingEnvironmentID, filters);
    assert.equal(await page.getByRole("region", { name: "Grafik pengamatan", exact: true }).count(), 0, "A missing explicit series cannot display the other series");
    const reads = requests.slice(offset);
    assert.ok(reads.some(request => request.path === "/api/sistu/environment" && request.query.lab === massaLab.id));
    assert.ok(reads.some(request => request.path === missingPath && request.query.lab === massaLab.id), "An explicit series is checked independently in the current laboratory");
    assert.ok(!reads.some(request => request.path.startsWith("/api/sistu/environment/") && request.path !== missingPath), "A missing series never triggers a fallback detail read");
    await page.getByRole("link", { name: "Kembali ke daftar pengamatan", exact: true }).click();
    await page.waitForURL(url => url.pathname === environment);
    pathIs(page, environment, filters);
    const series = page.getByRole("combobox", { name: "Seri pada grafik", exact: true });
    await series.waitFor();
    assert.equal(await series.inputValue(), environmentSeries.id);
    await page.getByRole("img", { name: /Pengamatan Suhu/ }).waitFor();
    const outsideFilters = { ...filters, subscope: "gaya-torsi" };
    const explicit = environment + "/" + environmentSeries.id;
    await view(page, `${explicit}?${new URLSearchParams(outsideFilters)}`, "Pengamatan ruangan");
    await page.getByText("Seri dari tautan · di luar filter daftar", { exact: true }).waitFor();
    await page.getByRole("button", { name: "Tabel nilai", exact: true }).click();
    const values = page.getByRole("region", { name: "Nilai pengamatan", exact: true });
    await values.getByText("B2", { exact: true }).waitFor();
    pathIs(page, explicit, { ...outsideFilters, display: "values" });
    await reload(page);
    await values.getByText("Pengamatan fixture", { exact: true }).waitFor();
    await back(page);
    await page.getByRole("img", { name: /Pengamatan Suhu/ }).waitFor();
    pathIs(page, explicit, outsideFilters);
    await context.close();
  });

  await scenario("wrong-profile", async () => {
    const { context, page } = await newPage("lab");
    await deny(page, "/admin-data/imports", "Halaman berada di konteks tugas lain", /^\/api\/admin-data/);
    await deny(page, "/service-desk", "Halaman berada di konteks tugas lain", /^\/api\/feedback-followup/);
    await page.getByRole("button", { name: "Buka sebagai Tim Layanan MRB", exact: true }).click();
    await page.getByRole("heading", { name: "Daftar kerja Tim Layanan", exact: true }).waitFor();
    pathIs(page, "/service-desk");
    await page.locator("summary.header-profile").click();
    await page.getByRole("combobox", { name: "Konteks tugas" }).selectOption("lab_staff");
    await page.getByRole("heading", { name: "Mulai kerja", exact: true }).waitFor();
    pathIs(page, labPath);
    await page.locator("summary.header-profile").click();
    await page.getByRole("button", { name: "Keluar", exact: true }).click();
    await page.getByLabel("Username", { exact: true }).waitFor();
    pathIs(page, "/login");
    await context.close();
  });

  await scenario("cooperation-history", async () => {
    const { context, page } = await newPage("cooperation");
    const filters = { kind: "ACTIVITY", scope: "SNSU_MRB", state: "RECORDED", q: "fixture", p: "2" };
    await view(page, "/cooperation/manage?" + new URLSearchParams(filters), "Rekaman dan bukti");
    pathIs(page, "/cooperation", filters);
    await page.getByRole("link", { name: "Rincian " + cooperationRecord.current.data.title, exact: true }).click();
    const detail = page.getByRole("dialog", { name: cooperationRecord.current.data.title, exact: true });
    await detail.waitFor();
    pathIs(page, "/cooperation/" + cooperationRecord.id, filters);
    await reload(page);
    await detail.getByText("Referensi kerja sama CI", { exact: true }).waitFor();
    await back(page);
    await page.getByRole("link", { name: "Rincian " + cooperationRecord.current.data.title, exact: true }).waitFor();
    pathIs(page, "/cooperation", filters);
    assert.equal(await page.getByLabel("Cari rekaman").inputValue(), "fixture");
    await page.getByLabel("Pencatatan").selectOption("ARCHIVED");
    await page.waitForURL(url => url.searchParams.get("state") === "ARCHIVED");
    const rest = Object.fromEntries(Object.entries(filters).filter(([key]) => key !== "p"));
    pathIs(page, "/cooperation", { ...rest, state: "ARCHIVED" });
    const start = requests.length;
    await view(page, "/cooperation/" + cooperationRecord.id + "?scope=INVALID", "Register kerja sama");
    await page.getByRole("alert").filter({ hasText: "Cakupan pada tautan ini tidak tersedia" }).waitFor();
    await settlePaint(page);
    assert.equal(requests.slice(start).some(request => request.path.startsWith("/api/cooperation/records")), false);
    await context.close();
  });

  await scenario("manual-up-history", async () => {
    const { context, page } = await newPage("up");
    const filters = { lab: "snsu-kimia", year: "0", q: "Skema fixture", state: "DRAFT", p: "2" };
    await view(page, "/up?" + new URLSearchParams(filters), "UP manual · Kimia");
    const link = page.getByRole("link", { name: "Rincian " + upRecord.data.orderNumber, exact: true });
    await link.click();
    const detail = page.getByRole("dialog", { name: "Rincian UP manual", exact: true });
    await detail.getByRole("heading", { name: upRecord.data.scheme, exact: true }).waitFor();
    pathIs(page, "/up/records/" + upRecord.id, filters);
    await reload(page);
    await detail.getByText("Referensi UP CI", { exact: true }).waitFor();
    await back(page);
    await link.waitFor();
    pathIs(page, "/up", filters);
    const sourceYear = page.getByRole("combobox", { name: /^Tahun pencatatan\b/ });
    assert.equal(await sourceYear.inputValue(), "0");
    assert.equal(await sourceYear.locator("option:checked").textContent(), "Semua tahun");
    assert.ok(requests.some(request => request.path === "/api/manual-up/records" && request.query.lab === kimia.id && request.query.page === "2" && request.query.search === filters.q));
    await page.getByRole("button", { name: "Ringkasan ditinjau", exact: true }).click();
    await page.getByText("Transaksi ditinjau", { exact: true }).waitFor();
    pathIs(page, "/up/summary", { lab: "snsu-kimia", year: "0" });
    await back(page);
    await link.waitFor();
    pathIs(page, "/up", filters);
    const start = requests.length;
    await view(page, `/up/records/${upRecord.id}?lab=snsu-massa`);
    await page.getByRole("alert").filter({ hasText: "Laboratorium pada tautan ini tidak tersedia" }).waitFor();
    await settlePaint(page);
    assert.equal(requests.slice(start).some(request => request.path.startsWith("/api/manual-up/records")), false);
    await context.close();
  });

  await scenario("akip-record-history", async () => {
    const { context, page } = await newPage("akip");
    const filters = { year: "2026", scope: "SNSU", kind: "RO_ACTIVITY", state: "DRAFT", q: "foo", page: "2" };
    const register = "/akip/ro?" + new URLSearchParams(filters);
    const detailFilters = { ...filters, record: akipRecord.id };
    await view(page, register, "Rencana & Realisasi");
    const openRecord = page.getByRole("button", { name: "Lihat rincian " + akipRecord.title, exact: true });
    await openRecord.click();
    const detail = page.getByRole("dialog", { name: "Rincian data AKIP", exact: true });
    await detail.getByText("Sumber: " + akipRecord.source, { exact: true }).waitFor();
    pathIs(page, "/akip/ro", detailFilters);
    await reload(page);
    await detail.getByText(akipRecord.title, { exact: true }).waitFor();
    pathIs(page, "/akip/ro", detailFilters);
    await back(page);
    await openRecord.waitFor();
    pathIs(page, "/akip/ro", filters);
    assert.equal(await page.getByLabel("Cari pekerjaan", { exact: true }).inputValue(), "foo");
    assert.ok(requests.some(request => request.path === "/api/akip/records" && Object.entries(filters).every(([key, value]) => request.query[key] === value)));
    const openEdit = page.getByRole("button", { name: "Edit " + akipRecord.title, exact: true });
    await openEdit.click();
    const editor = page.getByRole("dialog", { name: "Perbarui kegiatan ro", exact: true });
    const title = editor.getByRole("textbox", { name: "Judul rekaman", exact: true });
    await title.waitFor();
    assert.equal(await title.inputValue(), akipRecord.title);
    pathIs(page, "/akip/ro", { ...detailFilters, edit: "1" });
    await reload(page);
    await title.waitFor();
    assert.equal(await title.inputValue(), akipRecord.title);
    pathIs(page, "/akip/ro", { ...detailFilters, edit: "1" });
    await back(page);
    await openEdit.waitFor();
    await editor.waitFor({ state: "hidden" });
    assert.equal(await page.getByRole("dialog").count(), 0);
    pathIs(page, "/akip/ro", filters);
    await context.close();

    const executive = await newPage("mrb");
    const offset = requests.length;
    await view(executive.page, "/dashboard/mrb/akip/ro?" + new URLSearchParams({ ...filters, scope: "MRB", record: akipRecord.id }), "Belum ada data yang dipublikasikan");
    await settlePaint(executive.page);
    assert.equal(await executive.page.getByRole("dialog").count(), 0);
    assert.equal(requests.slice(offset).some(request => request.path.startsWith("/api/akip/records")), false, "Executive AKIP uses publication summary only");
    await executive.context.close();
  });

  await scenario("admin-job-history", async () => {
    const { context, page } = await newPage("admin");
    const filters = { importPage: "2" };
    await view(page, "/admin-data/imports?importPage=2", "Riwayat pemeriksaan");
    const openJob = page.getByRole("button", { name: "Rincian " + adminJob.fileName, exact: true });
    await openJob.click();
    const detail = page.getByRole("dialog", { name: adminJob.fileName, exact: true });
    const evidenceTab = detail.getByRole("button", { name: "Hasil pemeriksaan", exact: true });
    const detailFilters = { ...filters, job: adminJob.id };
    await evidenceTab.waitFor();
    pathIs(page, "/admin-data/imports", detailFilters);
    await evidenceTab.click();
    await detail.getByText("tabel_sumber_fixture", { exact: true }).waitFor();
    pathIs(page, "/admin-data/imports", { ...detailFilters, jobTab: "evidence" });
    await reload(page);
    await detail.getByText("tabel_sumber_fixture", { exact: true }).waitFor();
    pathIs(page, "/admin-data/imports", { ...detailFilters, jobTab: "evidence" });
    await back(page);
    await detail.getByText("SHA-256", { exact: true }).waitFor();
    pathIs(page, "/admin-data/imports", detailFilters);
    await back(page);
    await openJob.waitFor();
    pathIs(page, "/admin-data/imports", filters);
    await openJob.click();
    await detail.getByRole("button", { name: "Tutup rincian", exact: true }).click();
    await page.waitForURL(url => !url.searchParams.has("job"));
    await openJob.waitFor();
    pathIs(page, "/admin-data/imports", filters);
    await page.getByRole("button", { name: "Versi sumber & pemulihan", exact: true }).click();
    await page.getByRole("heading", { name: "Versi sumber SPARTA", exact: true }).waitFor();
    pathIs(page, "/admin-data/imports", { ...filters, importTab: "history" });
    await reload(page);
    await page.getByText(/Belum ada versi yang diterapkan melalui Admin Data/).waitFor();
    pathIs(page, "/admin-data/imports", { ...filters, importTab: "history" });

    const monitoring = { range: "7d", monitor: "events", q: "foo", page: "2" };
    const offset = requests.length;
    await view(page, "/admin-data/issues?" + new URLSearchParams(monitoring), "Log aktivitas admin");
    await page.getByText("Belum ada event pada pilihan ini.", { exact: true }).waitFor();
    assert.ok(requests.slice(offset).some(request => request.path === "/api/admin-data/events" && ["range", "q", "page"].every(key => request.query[key] === monitoring[key])));
    assert.equal(await page.getByRole("searchbox", { name: "Cari referensi", exact: true }).inputValue(), "foo");
    await context.close();
  });

  await scenario("login-return", async () => {
    const { context, page } = await newPage(null);
    const deepLink = `${labPath}/recalibration/${singlePlanId}?year=2026&q=Vacuum`;
    await view(page, deepLink);
    await waitForLoginForm(page);
    pathIs(page, "/login", { next: deepLink });
    await signIn(page, "lab");
    await page.getByRole("heading", { name: originalPlans[0].data.name, exact: true }).waitFor();
    pathIs(page, `${labPath}/recalibration/${singlePlanId}`, { year: "2026", q: "Vacuum" });
    checkpoint("clear cookies before testing an untrusted return URL");
    await context.clearCookies();
    const untrustedNext = "//example.invalid/elsewhere";
    await view(page, "/login?" + new URLSearchParams({ next: untrustedNext }));
    await waitForLoginForm(page);
    pathIs(page, "/login", { next: untrustedNext });
    await signIn(page, "lab");
    await page.getByRole("heading", { name: "Mulai kerja", exact: true }).waitFor();
    assert.equal(new URL(page.url()).origin, app);
    pathIs(page, labPath);
    await context.close();
  });

  await scenario("context-return-link", async () => {
    const mrb = await newPage("mrb");
    const cooperationPath = "/cooperation/" + cooperationRecord.id;
    const parameters = { kind: "ACTIVITY", p: "2" };
    const next = cooperationPath + "?" + new URLSearchParams(parameters);
    const before = requests.length;
    await view(mrb.page, "/login?" + new URLSearchParams({ next }), "Halaman berada di konteks tugas lain");
    pathIs(mrb.page, cooperationPath, parameters);
    await settlePaint(mrb.page);
    assert.ok(!requests.slice(before).some(request => request.path === "/api/auth/context" || request.path.startsWith("/api/cooperation/records")));
    await switchTaskContext(mrb.page, "Buka sebagai Tim Kerja Sama MRB", "cooperation_mrb");
    checkpoint("read the cooperation record after the context reload");
    await mrb.page.getByRole("dialog", { name: cooperationRecord.current.data.title, exact: true }).waitFor({ timeout: 15000 });
    pathIs(mrb.page, cooperationPath, parameters);
    await mrb.context.close();

    const admin = await newPage("admin");
    const upPath = "/up/records/" + upRecord.id;
    const fromAdmin = requests.length;
    await view(admin.page, upPath + "?p=2", "Halaman berada di konteks tugas lain");
    await settlePaint(admin.page);
    assert.ok(!requests.slice(fromAdmin).some(request => request.path === "/api/auth/context" || request.path.startsWith("/api/manual-up/")));
    assert.equal(await admin.page.getByRole("button", { name: "Buka sebagai Tim AKIP", exact: true }).count(), 0);
    await switchTaskContext(admin.page, "Buka sebagai PIC UP", "up_pic");
    checkpoint("read the UP record after the context reload");
    await admin.page.getByRole("dialog", { name: "Rincian UP manual", exact: true }).getByText("Referensi UP CI", { exact: true }).waitFor({ timeout: 15000 });
    pathIs(admin.page, upPath, { p: "2" });
    await admin.context.close();
  });

  failureStep = "final-validation";
  checkpoint("verify all runtime/API and write ledgers");
  assert.deepEqual(unexpected, []);
  assert.deepEqual(writes, []);
  assert.deepEqual(errors, []);
  writeFileSync(evidence + "/journey-summary.json", JSON.stringify({ completed, requests, unexpected, writes, errors }, null, 2));
  console.log("Compiled routing: nine profile homes, authenticated boundaries, alias deep links, register history and login return passed.");
} catch (error) {
  writeFileSync(evidence + "/failure.json", JSON.stringify({ step: failureStep, substep, url: failurePage?.url(), error: error.stack || String(error), requests, unexpected, writes, errors }, null, 2));
  if (failurePage && !failurePage.isClosed()) {
    const [picture, html] = await Promise.allSettled([
      bounded("Failure screenshot", () => failurePage.screenshot({ animations: "disabled", timeout: 4500 }), 5000),
      bounded("Failure HTML", () => failurePage.content(), 5000),
    ]);
    if (picture.status === "fulfilled") writeFileSync(evidence + "/failure.png", picture.value);
    else console.error(picture.reason.message);
    if (html.status === "fulfilled") writeFileSync(evidence + "/failure.html", html.value);
    else console.error(html.reason.message);
  }
  throw error;
} finally {
  server?.kill();
  mock.close();
  mock.closeAllConnections();
  if (browser) await bounded("Browser cleanup", () => browser.close(), 5000).catch(error => { console.error(error.message); process.exitCode = 1; });
}

import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { cpSync, existsSync, mkdirSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";
import { massaLab, inventoryAssets, originalPlans } from "./fixtures/sistu-recalibration-links.mjs";

import { assertBrowserTestEnvironment } from "./browser-test-environment.mjs";
const origin = "http://127.0.0.1:3413", api = "http://127.0.0.1:8080", evidence = "sistu-register-browser-evidence";
assertBrowserTestEnvironment([origin, api]);
const errors = [], writes = [], reads = [];
const assets = Array.from({ length: 41 }, (_, index) => ({ ...inventoryAssets[0], id: "20000000-0000-4000-8000-" + String(index + 1).padStart(12, "0"), name: "Alat fixture " + String(index + 1).padStart(2, "0"), serial: "CI-REGISTER-" + (index + 1), fields: ["Tekanan"], state: "DRAFT", source: "Fixture navigasi; bukan data produksi" }));
const proof = (id, title) => ({ documentVersionId: id, purpose: "SOURCE", section: "Baris pada inventaris", target: { id, kind: "DOCUMENT", title, label: "Sumber " + "a".repeat(64), parentId: id.replace(/^5/, "4"), state: "DRAFT", source: "Fixture sumber; bukan produksi", revision: 1, checksum: "a".repeat(64), sourceUrl: "", hasFile: true } });
const oldProof = proof("50000000-0000-4000-8000-000000000001", "Inventaris awal.xlsx");
const newProof = proof("50000000-0000-4000-8000-000000000002", "Daftar Tekanan terbaru.docx");
const original = { id: "70000000-0000-4000-8000-000000000001", sequence: 1, recordedAt: "2026-11-21T00:00:00Z", title: "Pemeriksaan identitas Tekanan fixture", fields: ["Tekanan"], state: "DRAFT", phase: "WAITING", date: "", year: 2026, source: "Fixture sumber awal", notes: "tabel 1 baris 18 | DHI resolved fixture | serial: 1072 | Belum dipastikan pada sumber awal", verification: "", verifiedOn: "", verifier: "", insitu: null, quality: null, origin: null, equipment: [], orders: [], proofs: [oldProof] };
const current = { ...original, id: "70000000-0000-4000-8000-000000000002", sequence: 2, source: "Fixture hasil tinjauan terbaru", notes: "tabel 1 baris 19 | RUSKA belum pasti fixture | serial: J361 | Identitas menunggu PIC", proofs: [oldProof, newProof] };
const work = { id: "80000000-0000-4000-8000-000000000001", laboratoryId: massaLab.id, kind: "CORRECTION", code: "MIG-ID-TEKANAN", revision: 2, versionCount: 2, latest: current };
const works = Array.from({ length: 41 }, (_, index) => ({ ...work, id: "80000000-0000-4000-8000-" + String(index + 2).padStart(12, "0"), code: "CI-TINDAKAN-" + (index + 1), latest: { ...current, title: "Tindakan fixture " + String(index + 1).padStart(2, "0") } }));
const mappings = assets.map((asset, index) => ({ id: asset.id, laboratoryId: massaLab.id, kind: "CATALOG", title: "Pemetaan fixture " + String(index + 1).padStart(2, "0"), fields: ["Tekanan"], revision: 1, state: "UNMAPPED", subscopes: [], measurements: [], basis: "", source: "Fixture pemetaan; bukan produksi" }));
const subscopes = { options: [], selected: { subscope: "", measurement: "" }, mappingVersion: "ci", rows: [], coverage: [], monthly: [], periods: { serviceBasis: "", recordBasis: "", requestThrough: "", certificateThrough: "", sourceCutoff: "", observedAt: "" }, notes: [] };
const summary = { laboratories: [massaLab], labs: [{ ...massaLab, equipment: 41, equipmentDrafts: 41, unknownCondition: 0, personnel: 0, personnelDrafts: 0, personnelRecorded: 0, withEvaluation: 0, withTraining: 0, documents: 0, series: 0, updatedAt: null }], environment: [], schedule: [], years: [2026], year: 2026, coverage: [], subscopes, capabilities: { groups: [], results: [], scopes: [], cmc: [] }, works: { phases: [], returnCoverage: [] } };
const registerReads = [];
let releaseWorkPage;
const plans = Array.from({ length: 36 }, (_, index) => ({ ...structuredClone(originalPlans[0]), id: "30000000-0000-4000-8000-" + String(index + 1).padStart(12, "0"), data: { ...structuredClone(originalPlans[0].data), name: "Rencana fixture " + String(index + 1).padStart(2, "0") } }));
const mock = createServer((request, response) => {
  const url = new URL(request.url, api), path = url.pathname.replace(/^\/main-portal/, "");
  const send = (body, status = 200) => { response.writeHead(status, { "Content-Type": "application/json", "Cache-Control": "no-store" }); response.end(JSON.stringify(body)); };
  if (request.method !== "GET" && /^\/api\/sistu(?:\/|$)/.test(path)) { writes.push(path); return send({ error: "Fixture ini hanya menguji pembacaan." }, 405); }
  if (path === "/api/auth/me") return send({ username: "ci-register", displayName: "Fixture PIC daftar", profile: "lab", role: "laboratory_manager", laboratories: [massaLab], sessionExpiresAt: "2099-12-31T00:00:00Z" });
  if (path === "/api/sistu") {
    const page = Number(url.searchParams.get("firstPage") || url.searchParams.get("registerPage"));
    const q = url.searchParams.get("q") || "";
    const filtered = assets.filter(a => a.name.includes(q));
    registerReads.push({ page, q });
    if (url.searchParams.get("state") === "INVALID") return send({ error: "Filter tidak valid" }, 400);
    if (page) return send({
      laboratories: [massaLab], assets: filtered.slice((page - 1) * 20, page * 20),
      documents: [], registerTotal: filtered.length, registerPage: page,
    });
    return send({ laboratories: [massaLab], assets, documents: [] });
  }
  if (path === "/api/sistu/workspaces") return send({ laboratories: [massaLab] });
  if (path === "/api/sistu/summary") return send(summary);
  if (path === "/api/sistu/subscopes") return send(subscopes);
  if (path === "/api/sistu/subscopes/mappings") return send({ items: mappings, total: mappings.length, options: [] });
  if (path === "/api/sistu/works/" + work.id) return send({ item: work, versions: [current, original], history: [] });
  if (path === "/api/sistu/works") {
    const page = Math.max(1, Math.min(3, Number(url.searchParams.get("p")) || 1));
    const result = { items: works.slice((page - 1) * 20, page * 20), total: 41, page, pages: 3, fields: ["Tekanan"], years: [2026] };
    if (page === 2) { releaseWorkPage = () => { releaseWorkPage = undefined; send(result); }; return; }
    return send(result);
  }
  if (path === "/api/sistu/maintenance") {
    reads.push(Object.fromEntries(url.searchParams));
    const items = url.searchParams.get("kind") === "RECALIBRATION_PLAN" ? plans.filter(plan => !url.searchParams.get("q") || plan.data.name.includes(url.searchParams.get("q"))) : [];
    return send({ items, assets, notes: ["Fixture daftar; bukan data produksi."] });
  }
  if (path.startsWith("/api/sistu/maintenance/")) { const item = plans.find(plan => plan.id === path.split("/")[4]); return item ? send({ item, history: [] }) : send({ error: "Tidak ada rencana." }, 404); }
  return send({});
});
let server, browser, failurePage, failureWidth;
try {
  mkdirSync(evidence, { recursive: true }); cpSync(".next/static", ".next/standalone/.next/static", { recursive: true });
  if (existsSync("public")) cpSync("public", ".next/standalone/public", { recursive: true });
  await new Promise((resolve, reject) => { mock.once("error", reject); mock.listen(8080, "127.0.0.1", resolve); });
  server = spawn(process.execPath, [".next/standalone/server.js"], { env: { ...process.env, PORT: "3413", HOSTNAME: "127.0.0.1", API_INTERNAL_URL: api }, stdio: "inherit" });
  for (let index = 0; index < 100; index++) { if (await fetch(origin + "/login").then(response => response.ok).catch(() => false)) break; if (index === 99 || server.exitCode !== null) throw new Error("Compiled portal did not start"); await pause(200); }
  browser = await chromium.launch({ headless: true });
  for (const width of [1440, 390]) {
    const context = await browser.newContext({ viewport: { width, height: width === 390 ? 844 : 1050 }, locale: "id-ID", isMobile: width === 390 });
    await context.addCookies([{ name: "satusnsu_main_session", value: "ci-register-fixture", url: origin }]);
    const page = await context.newPage(); failurePage = page; failureWidth = width;
    page.on("pageerror", error => errors.push(error.message));
    const equipment = patch => origin + "/sistu/equipment?" + new URLSearchParams({ lab: massaLab.id, ...patch });
    await page.goto(equipment({}));
    await page.waitForURL(url => url.pathname === "/labs/snsu-massa/equipment" && !url.searchParams.has("lab"));
    await page.getByRole("heading", { level: 1, name: "Inventaris alat", exact: true }).waitFor();
    const register = page.getByRole("region", { name: "Inventaris alat", exact: true });
    await register.getByText("Alat fixture 01", { exact: true }).waitFor();
    const inventorySearch = register.getByRole("searchbox", { name: "Cari alat" });
    const add = register.getByRole("button", { name: "Tambah alat" });
    await inventorySearch.waitFor();
    const searchBox = await inventorySearch.boundingBox();
    assert.ok(searchBox.width >= 150, "Inventory actions leave enough space for a name or serial");
    if (width === 1440) {
      assert.ok(Math.abs(searchBox.y - (await add.boundingBox()).y) < 3, "Desktop inventory actions align with search");
    }
    const filter = register.locator("summary").filter({ hasText: /^Filter$/ });
    const trigger = await filter.boundingBox();
    await filter.click();
    await register.getByRole("combobox", { name: "Ketelitian jadwal" }).waitFor();
    const expanded = await filter.boundingBox();
    assert.ok(Math.abs(trigger.x - expanded.x) < 3 && Math.abs(trigger.y - expanded.y) < 3, "Opening filters keeps the toggle in place");
    await filter.click();
    if (width === 390) {
      await page.emulateMedia({ reducedMotion: "reduce" });
      await page.getByRole("button", { name: "Buka navigasi", exact: true }).click();
      await page.waitForFunction(() => document.querySelector("aside")?.contains(document.activeElement));
      await pause(100);
      assert.equal(await page.evaluate(() => document.querySelector("aside")?.contains(document.activeElement)), true, "Reduced-motion drawer focus stays in visible navigation after opening");
      for (let step = 0; step < 14; step++) {
        await page.keyboard.press("Tab");
        assert.equal(await page.evaluate(() => document.querySelector("aside")?.contains(document.activeElement)), true, "The mobile drawer keeps keyboard focus inside navigation");
      }
      for (let step = 0; step < 14; step++) {
        await page.keyboard.press("Shift+Tab");
        assert.equal(await page.evaluate(() => document.querySelector("aside")?.contains(document.activeElement)), true, "Reverse Tab also stays inside the mobile drawer");
      }
      await page.keyboard.press("Escape");
      await page.waitForFunction(() => document.activeElement?.matches(".menu-button") && !document.querySelector(".sidebar-mobile-open"));
    }
    assert.equal(await register.locator("tbody tr").count(), 20);
    assert.equal(await register.getByText("1–20 dari 41", { exact: true }).count(), 2);
    assert.equal(await register.getByRole("button", { name: "Ke halaman berikutnya", exact: true }).count(), 1);
    await register.getByRole("navigation", { name: "Halaman daftar Sistu", exact: true }).getByRole("button", { name: "Berikutnya", exact: true }).click();
    await page.waitForURL(url => url.searchParams.get("p") === "2");
    await register.getByText("Alat fixture 21", { exact: true }).waitFor();
    await page.waitForFunction(() => { const active = document.activeElement, rect = active?.getBoundingClientRect(); return active?.tagName === "H1" && active.textContent === "Inventaris alat" && rect.width > 0 && rect.height > 0 && rect.top >= 64 && rect.bottom < innerHeight; });
    assert.equal(await register.getByText("21–40 dari 41", { exact: true }).count(), 2);
    assert.equal(registerReads.at(-1).page, 2, "Page two must not download the full list");
    assert.equal(await register.locator("tbody tr").count(), 20);
    await page.screenshot({ path: evidence + "/register-page2-" + width + ".png", animations: "disabled" });
    await page.reload(); await register.getByText("Alat fixture 21", { exact: true }).waitFor();
    assert.equal(await page.evaluate(() => document.activeElement?.tagName === "H1"), false, "A direct/reloaded page cannot request pager focus");

    await register.getByRole("button", { name: "Ke halaman berikutnya", exact: true }).click();
    await register.getByText("41–41 dari 41", { exact: true }).first().waitFor();
    assert.equal(registerReads.at(-1).page, 3);
    assert.equal(await register.locator("tbody tr").count(), 1);
    const registerSearch = register.getByRole("searchbox").first();
    await registerSearch.fill("Alat fixture 02");
    await registerSearch.press("Enter");
    await register.getByText("Alat fixture 02", { exact: true }).waitFor();
    assert.deepEqual(registerReads.at(-1), { page: 1, q: "Alat fixture 02" }, "Search covers earlier pages without downloading the entire list");
    assert.equal(await register.locator("tbody tr").count(), 1);

    await page.goto(equipment({ state: "INVALID", p: "2" }));
    await page.getByRole("alert").getByRole("button", { name: "Reset filter" }).click();
    await register.getByText("Alat fixture 01", { exact: true }).waitFor();
    await page.waitForURL(url => url.pathname === "/labs/snsu-massa/equipment" && !url.searchParams.has("state") && !url.searchParams.has("p"));
    assert.deepEqual(registerReads.at(-1), { page: 1, q: "" });

    await page.goto(origin + "/sistu/overview?" + new URLSearchParams({ lab: massaLab.id, recap: "mappings" }));
    const mappingRegister = page.getByRole("region", { name: "Kelola pemetaan sublingkup", exact: true });
    await mappingRegister.getByRole("rowheader", { name: /^Pemetaan fixture 01/ }).waitFor();
    await mappingRegister.getByRole("navigation", { name: "Halaman pemetaan sumber", exact: true }).getByRole("button", { name: "Berikutnya", exact: true }).click();
    await mappingRegister.getByRole("rowheader", { name: /^Pemetaan fixture 21/ }).waitFor();
    await page.waitForFunction(() => { const active = document.activeElement, rect = active?.getBoundingClientRect(); return active?.tagName === "H3" && active.textContent === "Kelola pemetaan sublingkup" && rect.top >= 64 && rect.bottom < innerHeight; });
    await page.screenshot({ path: evidence + "/mapping-h3-page2-" + width + ".png", animations: "disabled" });

    const quality = patch => origin + "/sistu/quality?" + new URLSearchParams({ lab: massaLab.id, ...patch });
    async function waitForHeldWorkPage() { for (let index = 0; index < 100 && !releaseWorkPage; index++) await pause(20); assert.equal(typeof releaseWorkPage, "function", "Server page response is controlled by this test"); }
    await page.goto(quality({}));
    const qualityRegister = page.getByRole("region", { name: "Daftar tindakan mutu", exact: true });
    await qualityRegister.getByText("Tindakan fixture 01", { exact: true }).waitFor();
    await qualityRegister.getByRole("navigation", { name: "Halaman kegiatan dan tindakan", exact: true }).getByRole("button", { name: "Berikutnya", exact: true }).click();
    await waitForHeldWorkPage();
    await qualityRegister.getByText("Memuat rekaman…", { exact: true }).waitFor();
    assert.equal(await page.evaluate(() => document.activeElement?.tagName === "H2"), false, "A pending server page must not focus its heading before rows load");
    releaseWorkPage();
    await qualityRegister.getByText("Tindakan fixture 21", { exact: true }).waitFor();
    await page.waitForFunction(() => { const active = document.activeElement, rect = active?.getBoundingClientRect(); return active?.tagName === "H2" && active.textContent.startsWith("Daftar tindakan mutu") && rect.top >= 64 && rect.bottom < innerHeight; });
    await page.goto(quality({ p: "2" })); await waitForHeldWorkPage();
    assert.equal(await page.evaluate(() => scrollY), 0);
    releaseWorkPage(); await qualityRegister.getByText("Tindakan fixture 21", { exact: true }).waitFor();
    assert.equal(await page.evaluate(() => scrollY), 0, "A delayed initial page cannot scroll to its register heading");
    assert.equal(await page.evaluate(() => document.activeElement?.tagName === "H2"), false);

    await page.goto(equipment({ view: "maintenance", kind: "RECALIBRATION_PLAN", year: "2026", q: "Rencana fixture", p: "2" }));
    await page.waitForURL(url => url.pathname === "/labs/snsu-massa/recalibration" && !url.searchParams.has("lab") && !url.searchParams.has("view") && !url.searchParams.has("kind"));
    await page.getByRole("heading", { level: 1, name: "Rekalibrasi", exact: true }).waitFor();
    const maintenance = page.getByRole("region", { name: "Rencana rekalibrasi", exact: true });
    await maintenance.getByText("Rencana fixture 21", { exact: true }).waitFor();
    const planSearch = maintenance.getByRole("searchbox", { name: "Cari rekaman" });
    if (width === 1440) {
      const create = maintenance.getByRole("button", { name: "Buat rencana" });
      assert.ok(Math.abs((await planSearch.boundingBox()).y - (await create.boundingBox()).y) < 3, "Desktop plan actions align with search");
      const gutter = await maintenance.locator("tbody tr").first().evaluate(row =>
        row.getBoundingClientRect().right - row.querySelector("td:last-child a").getBoundingClientRect().right);
      assert.ok(gutter >= 12, "Plan actions have space at the edge of the register");
    }
    assert.equal(await maintenance.locator("tbody tr").count(), 16);
    assert.equal(await maintenance.getByText(/SN sumber SOURCE-SERIAL-001$/).count(), 16, "Single plans expose their literal source serial before opening details");
    assert.equal(await maintenance.getByText("21–36 dari 36", { exact: true }).count(), 2);
    assert.ok(reads.some(read => read.kind === "RECALIBRATION_PLAN" && read.year === "2026" && read.q === "Rencana fixture"));
    await maintenance.getByRole("link", { name: "Rincian", exact: true }).first().click();
    await page.waitForURL(url => url.pathname === "/labs/snsu-massa/recalibration/" + plans[20].id && !url.searchParams.has("plan"));
    await page.getByRole("heading", { level: 2, name: "Rencana fixture 21", exact: true }).waitFor();
    assert.equal(await page.getByRole("dialog").count(), 0, "Opening a record starts with read-first details");
    assert.equal(await page.getByRole("button", { name: /^(Perbarui proses|Edit rencana)$/ }).count(), 0, "A plan exposes one editing action");
    await page.getByRole("button", { name: "Edit rekalibrasi", exact: true }).click();
    const planEditor = page.getByRole("dialog", { name: "Edit rekalibrasi", exact: true });
    await planEditor.locator('[data-editor-intent="recalibration"]').waitFor();
    assert.equal(await planEditor.getByRole("textbox", { name: "Nama alat / standar", exact: true }).inputValue(), plans[20].data.name);
    assert.equal(await planEditor.locator("[data-process-stage]").count(), 1);
    assert.equal(await planEditor.getByRole("button", { name: "Simpan rekalibrasi", exact: true }).count(), 1);
    assert.equal(await planEditor.getByLabel("Alasan perubahan", { exact: true }).evaluate(input => input.required && !!input.closest("[data-maintenance-scroll]")), true);
    assert.equal(await planEditor.locator("[data-maintenance-footer]").getByRole("textbox").count(), 0);
    const picker = planEditor.locator("[data-maintenance-asset-picker]");
    const search = picker.getByRole("searchbox", { name: "Cari alat inventaris untuk jadwal", exact: true });
    await search.fill(assets[20].serial);
    assert.equal(await picker.getByRole("combobox").count(), 0);
    assert.equal(await picker.locator(`button[data-asset-id="${assets[20].id}"]`).count(), 1, "Equipment can be located directly by serial from a later register page");
    assert.equal(await picker.locator("[data-selected-identity]").count(), 0, "Searching does not choose or persist a link");
    await search.fill("");
    const discard = confirmation => confirmation.accept();
    page.on("dialog", discard);
    try {
      await planEditor.getByRole("button", { name: "Tutup formulir", exact: true }).click();
    } finally { page.off("dialog", discard); }
    await page.getByRole("link", { name: "← Kembali ke daftar rekalibrasi", exact: true }).click();
    await maintenance.getByText("Rencana fixture 21", { exact: true }).waitFor();
    assert.equal(new URL(page.url()).pathname, "/labs/snsu-massa/recalibration");
    assert.equal(new URL(page.url()).searchParams.get("p"), "2");
    assert.equal(new URL(page.url()).searchParams.get("q"), "Rencana fixture");
    await maintenance.getByRole("button", { name: "Reset filter", exact: true }).click();
    await page.waitForURL(url => !url.searchParams.has("p") && !url.searchParams.has("q") && !url.searchParams.has("year"));
    await maintenance.getByText("Rencana fixture 01", { exact: true }).waitFor();

    await page.goto(origin + "/sistu/quality?" + new URLSearchParams({ lab: massaLab.id, work: work.id }));
    const review = page.locator(`[data-inventory-review-version="${current.id}"]`);
    await review.getByText("RUSKA belum pasti fixture", { exact: true }).waitFor();
    assert.equal((await review.textContent()).includes("DHI resolved fixture"), false, "Current reviewed rows cannot revert to the first source version");
    assert.equal(await review.locator("[data-source-version]").count(), 2, "Both old and new pinned SOURCE documents remain discoverable");
    assert.equal(await review.locator("small").evaluateAll(nodes => nodes.every(node => node.scrollWidth <= node.clientWidth + 1)), true, "Long immutable source labels wrap within their own card");
    for (const pinned of [oldProof, newProof]) {
      const link = review.locator(`[data-source-version="${pinned.documentVersionId}"]`);
      assert.ok((await link.getAttribute("href")).includes("version=" + pinned.documentVersionId));
      assert.ok((await link.textContent()).includes(pinned.target.title));
    }
    await page.screenshot({ path: evidence + "/current-review-" + width + ".png", animations: "disabled" });
    await page.getByText("Baris sumber awal · versi 1", { exact: true }).click();
    const originalReview = page.locator(`[data-inventory-review-version="${original.id}"]`);
    assert.equal(await originalReview.getByText("DHI resolved fixture", { exact: true }).isVisible(), true);
    assert.equal(await originalReview.locator("[data-source-version]").count(), 1);
    await page.getByText("Pilih versi rekaman", { exact: true }).click();
    await page.getByRole("combobox", { name: "Versi tersimpan", exact: true }).selectOption(original.id);
    await page.waitForURL(url => url.searchParams.get("version") === original.id);
    assert.equal(await page.locator(`[data-inventory-review-version="${current.id}"]`).count(), 0, "The selected historical version controls the displayed review");
    assert.equal(await originalReview.getByText("DHI resolved fixture", { exact: true }).isVisible(), true);
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
    await context.close();
  }
  assert.deepEqual(errors, []); assert.deepEqual(writes, []);
  writeFileSync(evidence + "/journey-summary.json", JSON.stringify({ widths: [1440, 390], currentAndOriginalReviews: true, allPinnedSourceVersions: true, pagerFocusAfterActionOnly: true, nestedH3Focus: true, delayedServerFocus: true, noDelayedInitialScroll: true, maintenanceContextPreserved: true, businessWrites: writes, errors }, null, 2));
  console.log("Register range/pagination, action-only focus, URL filter context, current/original review and every pinned SOURCE version passed.");
} catch (error) {
  if (failurePage && !failurePage.isClosed()) {
    await failurePage.screenshot({ path: evidence + "/failure-" + failureWidth + ".png", animations: "disabled" }).catch(() => {});
    writeFileSync(evidence + "/failure-" + failureWidth + ".html", await failurePage.content());
    writeFileSync(evidence + "/failure-" + failureWidth + ".json", JSON.stringify({ error: error.stack || String(error), url: failurePage.url(), state: await failurePage.evaluate(() => ({ scrollY, width: innerWidth, scrollWidth: document.documentElement.scrollWidth, active: { tag: document.activeElement?.tagName, text: document.activeElement?.textContent }, headings: [...document.querySelectorAll("h2")].map(node => ({ text: node.textContent, top: node.getBoundingClientRect().top })) })), errors }, null, 2));
  }
  throw error;
} finally { await browser?.close(); server?.kill(); mock.close(); }

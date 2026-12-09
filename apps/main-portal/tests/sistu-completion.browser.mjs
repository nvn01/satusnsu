import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { cpSync, existsSync, mkdirSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";
import { massaLab, originalPlans, groupPlanId, singlePlanId, inventoryAssets } from "./fixtures/sistu-recalibration-links.mjs";

import { assertBrowserTestEnvironment } from "./browser-test-environment.mjs";
const origin = "http://127.0.0.1:3405", api = "http://127.0.0.1:8080", evidence = "sistu-completion-browser-evidence";
assertBrowserTestEnvironment([origin, api]);
const errors = [], completeBodies = [], writes = [];
const proofId = "51000000-0000-4000-8000-000000000003";
const proof = { purpose: "CERTIFICATE", documentVersionId: proofId, target: { id: proofId, kind: "DOCUMENT", title: "Sertifikat fixture empat alat", label: "Versi asli tersimpan", parentId: "41000000-0000-4000-8000-000000000002", source: "Fixture uji penyelesaian; bukan produksi", state: "RECORDED", revision: 1, checksum: "d".repeat(64), sourceUrl: "", hasFile: true } };
let assets, plans, actuals, staleNext, lostResponseNext, replayRequest;
function reset() {
  assets = Array.from({ length: 4 }, (_, index) => ({ ...inventoryAssets[0], id: "20000000-0000-4000-8000-" + String(index + 11).padStart(12, "0"), name: "Standar kalibrasi " + (index + 1), serial: "CI-SN-" + (index + 1), assetCode: "CI-ALAT-" + (index + 1), revision: 7,
    fields: index === 0 ? ["Tekanan", "Massa"] : ["Aliran"], schedules: index === 0 ? [{ function: "Tekanan · Piston gauge" }, { function: "Massa · Piston Mass" }] : [] }));
  const group = structuredClone(originalPlans[1]);
  group.data.recalibration.members = group.data.recalibration.members.map((member, index) => ({ ...member, assetId: assets[index].id }));
  group.data.externalCalibration = { stage: "RECEIVED_LAB", dates: { planning: "", quotation: "", outboundShipping: "", calibration: "", calibrationComplete: "2026-11-25", certificateIssued: "", returnShipping: "", receivedLab: "2026-11-26" }, costs: { estimate: 1234567, quotation: null, calibration: null, outboundShipping: null, returnShipping: null }, outboundForwarder: "", returnForwarder: "", proofs: [{ purpose: "CERTIFICATE", documentVersionId: proofId }] };
  group.workflowEvidence = [proof];
  plans = [structuredClone(originalPlans[0]), group]; actuals = []; staleNext = true; lostResponseNext = true; replayRequest = "";
}
reset();
const mock = createServer((request, response) => {
  const url = new URL(request.url, api), path = url.pathname.replace(/^\/main-portal/, "");
  const send = (body, status = 200) => { response.writeHead(status, { "Content-Type": "application/json", "Cache-Control": "no-store" }); response.end(JSON.stringify(body)); };
  const body = action => { let text = ""; request.setEncoding("utf8"); request.on("data", value => { text += value; }); request.on("end", () => action(JSON.parse(text))); };
  if (request.method !== "GET" && /^\/api\/sistu(?:\/|$)/.test(path)) writes.push({ method: request.method, path });
  if (path === "/api/auth/me") return send({ username: "ci-completion", displayName: "Fixture PIC penyelesaian", profile: "lab", role: "laboratory_manager", laboratories: [massaLab], sessionExpiresAt: "2099-12-31T00:00:00Z" });
  if (path === "/api/sistu") return send({ laboratories: [massaLab], assets, documents: [] });
  if (path === "/api/sistu/summary") return send({ laboratories: [massaLab], labs: [], years: [2026], schedule: [], environment: [], subscopes: { options: [] } });
  if (path === "/api/sistu/maintenance") return send({ items: plans, assets, notes: ["Fixture uji penyelesaian; bukan data produksi"] });
  if (path.startsWith("/api/sistu/maintenance/")) {
    const id = path.split("/")[4], plan = plans.find(item => item.id === id);
    if (!plan) return send({ error: "Rencana tidak tersedia" }, 404);
    if (request.method === "POST" && path.endsWith("/complete")) {
      body(input => {
        completeBodies.push(input); assert.equal(input.confirmed, true); assert.equal(input.laboratoryId, massaLab.id);
        assert.equal(input.revision, plan.revision); assert.equal(input.records.length, 5);
        assert.equal(new Set(input.records.map(row => row.assetId)).size, 4);
        if (staleNext) { staleNext = false; assets[0].revision++; return send({ error: "Revisi alat berubah. Muat ulang rencana dan tinjau kembali." }, 409); }
        if (plan.completion) {
          assert.equal(input.requestId, replayRequest); return send({ id, revision: plan.revision, replayed: true, completion: plan.completion });
        }
        const records = input.records.map((row, index) => ({ ...row, calibrationId: "ci-calibration-" + index, source: "Fixture penyelesaian dari rencana", proof: proof.target }));
        for (const row of records) {
          assert.equal(row.assetRevision, assets.find(asset => asset.id === row.assetId).revision);
          assert.equal(row.documentVersionId, proofId); assert.ok(row.certificate); assert.equal(row.calibratedAt, "2026-11-25");
          assert.equal(row.provider, ""); assert.equal(row.result, "");
        }
        assert.equal(records[0].dueAt, "2028-11-25"); assert.ok(records.slice(1).every(row => row.dueAt === ""));
        plan.completion = { id: "ci-completion-receipt", planId: id, planVersionId: plan.versionId, planRevision: plan.revision, receivedLab: "2026-11-26", recordedAt: "2026-11-26T00:00:00Z", actor: { id: "ci-actor", name: "Fixture PIC penyelesaian" }, reason: input.reason, records };
        actuals = records.map(row => ({ ...row, id: row.calibrationId, calibrationType: "EXTERNAL", calibratedYear: 0, dueYear: 0, dueText: "", recordedAt: "2026-11-26T00:00:00Z" }));
        replayRequest = input.requestId;
        if (lostResponseNext) { lostResponseNext = false; setTimeout(() => send({ error: "Respons terputus setelah pencatatan; coba kembali untuk menerima tanda terima yang sama." }, 503), 250); }
        else send({ id, revision: plan.revision, replayed: false, completion: plan.completion }, 201);
      }); return;
    }
    return send({ item: plan, history: [{ revision: plan.revision, reason: "Proses diterima lab tersimpan", data: plan.data, workflowEvidence: plan.workflowEvidence }] });
  }
  if (path.startsWith("/api/sistu/assets/")) {
    const asset = assets.find(item => item.id === path.split("/")[4]);
    if (!asset) return send({ error: "Alat tidak tersedia" }, 404);
    const historical = asset.schedules.map((row, index) => ({ ...row, id: "history-" + index, calibrationType: "UNKNOWN", calibratedAt: "", calibratedYear: 2022, dueAt: "", dueYear: 0, dueText: "", certificate: "", provider: "", result: "", source: "Fixture inventaris", notes: "", recordedAt: "2026-11-26T00:00:00Z" }));
    return send({ item: asset, calibrations: [...actuals.filter(row => row.assetId === asset.id), ...historical], documents: [], history: [], canEdit: true, relatedPlans: plans.filter(plan => plan.data.recalibration?.members?.some(member => member.assetId === asset.id)) });
  }
  return send({});
});
let server, browser, failurePage, failureWidth;
try {
  mkdirSync(evidence, { recursive: true }); cpSync(".next/static", ".next/standalone/.next/static", { recursive: true });
  if (existsSync("public")) cpSync("public", ".next/standalone/public", { recursive: true });
  await new Promise((resolve, reject) => { mock.once("error", reject); mock.listen(8080, "127.0.0.1", resolve); });
  server = spawn(process.execPath, [".next/standalone/server.js"], { env: { ...process.env, PORT: "3405", HOSTNAME: "127.0.0.1", API_INTERNAL_URL: api }, stdio: "inherit" });
  for (let index = 0; index < 100; index++) { if (await fetch(origin + "/login").then(response => response.ok).catch(() => false)) break; if (index === 99 || server.exitCode !== null) throw new Error("Compiled portal did not start"); await pause(200); }
  browser = await chromium.launch({ headless: true });
  for (const width of [1440, 390]) {
    reset(); const before = structuredClone(plans[1].data), startBodies = completeBodies.length, startWrites = writes.length;
    const context = await browser.newContext({ viewport: { width, height: 1000 }, locale: "id-ID", isMobile: width < 500 });
    await context.addCookies([{ name: "satusnsu_main_session", value: "ci-completion-fixture", url: origin }]);
    const page = await context.newPage(); failurePage = page; failureWidth = width; page.on("pageerror", error => errors.push(error.message));
    const path = id => origin + "/sistu/equipment?" + new URLSearchParams({ lab: massaLab.id, view: "maintenance", kind: "RECALIBRATION_PLAN", plan: id });
    const action = dialog => dialog.getByRole("button", { name: "Selesaikan dan catat kalibrasi", exact: true });
    async function viewPlan(id) {
      await page.goto(path(id));
      await page.waitForURL(url => url.pathname === "/labs/snsu-massa/recalibration/" + id && !url.searchParams.has("lab") && !url.searchParams.has("plan"));
      await page.getByRole("heading", { level: 1, name: "Rekalibrasi", exact: true }).waitFor();
      await page.getByRole("heading", { level: 2, name: plans.find(plan => plan.id === id).data.name, exact: true }).waitFor();
      assert.equal(await page.getByRole("dialog").count(), 0, "Direct navigation opens read-first details, including completed plans");
    }
    async function editPlan(id) {
      await viewPlan(id);
      await page.getByRole("button", { name: "Edit rekalibrasi", exact: true }).click();
      const editor = page.getByRole("dialog", { name: "Edit rekalibrasi", exact: true });
      await editor.locator('[data-editor-intent="recalibration"]').waitFor();
      assert.equal(await editor.locator("[data-process-stage]").count(), 1, "The same editor contains identity, schedule and process");
      assert.equal(await editor.getByRole("button", { name: "Simpan rekalibrasi", exact: true }).count(), 1);
      return editor;
    }
    async function captureEntry(dialog, name) {
      await dialog.getByRole("button", { name: "Tutup formulir", exact: true }).focus();
      await dialog.evaluate(node => { node.scrollTop = 0; });
      await page.evaluate(() => window.scrollTo(0, 0));
      if (width < 768) await page.waitForFunction(() => {
        const nav = document.querySelector("#dashboard-navigation");
        return !nav || nav.getBoundingClientRect().right <= 1;
      });
      await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
      assert.equal(await dialog.evaluate(node => node.scrollTop), 0, "Entry captures include the modal heading and first instructions");
      await page.screenshot({ path: evidence + "/" + name + "-" + width + ".png", animations: "disabled" });
    }
    await viewPlan(singlePlanId);
    assert.equal(await page.getByRole("button", { name: "Selesaikan & catat kalibrasi", exact: true }).count(), 0, "An ineligible plan cannot start completion from details");
    assert.equal(await page.getByRole("button", { name: /^(Perbarui proses|Edit rencana)$/ }).count(), 0);
    await page.getByRole("button", { name: "Edit rekalibrasi", exact: true }).click();
    let editor = page.getByRole("dialog", { name: "Edit rekalibrasi", exact: true });
    await editor.waitFor(); assert.equal(await action(editor).count(), 0, "The unified editor has no alternate completion entry");
    editor = await editPlan(groupPlanId);
    assert.equal(await action(editor).count(), 0, "Eligible plans are completed from saved read details");
    const reason = editor.getByLabel("Alasan perubahan", { exact: true });
    assert.equal(await reason.evaluate(input => input.required && !!input.closest("[data-maintenance-scroll]")), true, "The audit reason is required within the scrolling draft");
    assert.equal(await editor.locator("[data-maintenance-footer]").getByRole("textbox").count(), 0);
    await reason.fill("Alasan saja bukan perubahan rencana");
    assert.equal(await action(editor).count(), 0);
    await editor.getByRole("textbox", { name: "Catatan", exact: true }).fill("Draf perubahan belum disimpan");
    assert.equal(await page.locator("[data-completion-form]").count(), 0, "Unsaved recalibration edits cannot open a completion form behind the modal");
    assert.equal(writes.length, startWrites, "Opening and reviewing cannot auto-save plans or actual calibrations");
    page.once("dialog", dialog => dialog.dismiss());
    await page.keyboard.press("Escape");
    assert.equal(await editor.count(), 1, "Declining discard keeps the complete draft open");
    assert.equal(await editor.getByRole("textbox", { name: "Catatan", exact: true }).inputValue(), "Draf perubahan belum disimpan");
    page.once("dialog", dialog => dialog.accept());
    await editor.getByRole("button", { name: "Tutup formulir", exact: true }).click();
    await editor.waitFor({ state: "hidden" });
    assert.deepEqual(plans[1].data, before, "Discarding a unified draft preserves the persisted plan, stage, costs and evidence");
    assert.equal(await page.getByRole("button", { name: "Selesaikan & catat kalibrasi", exact: true }).isEnabled(), true);

    async function prepare(capture = false) {
      await viewPlan(groupPlanId);
      await page.getByRole("button", { name: "Selesaikan & catat kalibrasi", exact: true }).click();
      const dialog = page.getByRole("dialog", { name: "Selesaikan dan catat kalibrasi", exact: true });
      await dialog.locator('[data-completion-form]').waitFor();
      assert.equal(await page.locator("dialog[open]").count(), 1, "Explicit completion opens exactly one dialog from read-first details");
      assert.equal(await dialog.locator("[data-completion-record]").count(), 4, "Only one default row per asset; no automatic function expansion");
      if (capture) await captureEntry(dialog, "completion-entry");
      const first = dialog.locator('[data-completion-asset="' + assets[0].id + '"]');
      assert.equal(await first.getByRole("combobox", { name: "Fungsi yang dikalibrasi", exact: true }).inputValue(), "");
      await first.getByRole("button", { name: "Tambah fungsi untuk alat ini", exact: true }).click();
      for (let assetIndex = 0; assetIndex < assets.length; assetIndex++) {
        const section = dialog.locator('[data-completion-asset="' + assets[assetIndex].id + '"]'), rows = section.locator("[data-completion-record]");
        for (let rowIndex = 0; rowIndex < await rows.count(); rowIndex++) {
          const row = rows.nth(rowIndex);
          await row.getByRole("combobox", { name: "Fungsi yang dikalibrasi", exact: true }).selectOption(assetIndex === 0 ? "known:" + (rowIndex ? "Massa · Piston Mass" : "Tekanan · Piston gauge") : "general");
          assert.equal(await row.getByLabel("Tanggal kalibrasi", { exact: true }).inputValue(), "");
          await row.getByLabel("Tanggal kalibrasi", { exact: true }).fill("2026-11-25");
          assert.equal(await row.getByLabel("Jadwal berikutnya · opsional", { exact: true }).inputValue(), "");
          assert.equal(await row.getByLabel("Nomor sertifikat", { exact: true }).inputValue(), "");
          await row.getByLabel("Nomor sertifikat", { exact: true }).fill("CI-SERT-" + assetIndex + "-" + rowIndex);
          await row.getByRole("combobox", { name: "Versi bukti sertifikat", exact: true }).selectOption(proofId);
          if (assetIndex === 0 && rowIndex === 0) await row.getByLabel("Jadwal berikutnya · opsional", { exact: true }).fill("2028-11-25");
        }
      }
      await dialog.getByLabel("Alasan penyelesaian", { exact: true }).fill("PIC memeriksa lima catatan pada empat alat fixture");
      assert.equal(await action(dialog).isDisabled(), true);
      await dialog.getByRole("checkbox", { name: /Saya telah memeriksa alat/ }).check();
      return dialog;
    }
    let dialog = await prepare(true);
    await action(dialog).focus();
    await action(dialog).scrollIntoViewIfNeeded();
    await page.screenshot({ path: evidence + "/completion-confirmation-" + width + ".png", animations: "disabled" });
    await captureEntry(dialog, "completion-reviewed");
    await dialog.locator('[data-completion-asset="' + assets[0].id + '"] [data-completion-record]').nth(1).evaluate(node => node.scrollIntoView({ block: "start" }));
    await page.screenshot({ path: evidence + "/completion-second-function-" + width + ".png", animations: "disabled" });
    const stale = page.waitForResponse(response => response.url().endsWith("/complete")); await action(dialog).click(); assert.equal((await stale).status(), 409);
    await dialog.getByRole("alert").filter({ hasText: /Revisi alat berubah/ }).waitFor(); assert.equal(actuals.length, 0);
    const refreshedPlan = page.waitForResponse(response => response.request().method() === "GET" && new URL(response.url()).pathname.endsWith("/api/sistu/maintenance/" + groupPlanId));
    await dialog.getByRole("button", { name: "Muat ulang rincian rencana", exact: true }).click();
    assert.equal((await refreshedPlan).status(), 200);
    const reloadedForm = page.locator("[data-completion-form]");
    await reloadedForm.waitFor();
    await page.waitForFunction(() => document.querySelectorAll("[data-completion-record]").length === 4);
    assert.equal(await reloadedForm.locator("[data-completion-record]").count(), 4, "Conflict reload requires a fresh review of one default row per asset");
    assert.equal(await reloadedForm.getByRole("checkbox", { name: /Saya telah memeriksa alat/ }).isChecked(), false);
    assert.equal(actuals.length, 0, "Reloading a stale plan cannot create actual calibrations");
    dialog = await prepare();
    const lost = page.waitForResponse(response => response.url().endsWith("/complete"));
    await action(dialog).evaluate(node => { node.click(); node.click(); });
    await page.waitForFunction(() => document.querySelector("[data-completion-form] fieldset")?.matches(":disabled"));
    assert.equal((await lost).status(), 503); await dialog.getByRole("alert").filter({ hasText: /Respons terputus/ }).waitFor();
    assert.equal(completeBodies.length, startBodies + 2, "Double click cannot send a second concurrent request");
    assert.equal(actuals.length, 5);
    const replayed = page.waitForResponse(response => response.url().endsWith("/complete"));
    await action(dialog).click(); const replayResponse = await replayed; assert.equal(replayResponse.status(), 200); assert.equal((await replayResponse.json()).replayed, true);
    const receipt = page.getByRole("dialog", { name: "Rekalibrasi sudah diselesaikan", exact: true }); await receipt.waitFor();
    assert.equal(completeBodies.at(-1).requestId, completeBodies.at(-2).requestId, "An identical retry keeps its idempotency key");
    assert.equal(actuals.length, 5); assert.equal(await receipt.getByRole("button", { name: /^(Simpan versi|Simpan rekalibrasi)$/ }).count(), 0);
    await receipt.getByText(/5 catatan kalibrasi aktual telah dibuat/).waitFor();
    await captureEntry(receipt, "completion-receipt");
    assert.ok(await receipt.evaluate(node => node.scrollWidth <= node.clientWidth + 1));
    assert.deepEqual(plans[1].data, before, "Completion does not alter stage, costs, calendar/source dates or old source metadata");
    await receipt.getByRole("button", { name: "Tutup", exact: true }).click();
    await viewPlan(groupPlanId);
    assert.equal(await page.getByRole("button", { name: "Selesaikan & catat kalibrasi", exact: true }).count(), 0);
    await page.getByRole("button", { name: "Bukti penyelesaian", exact: true }).click();
    await receipt.waitFor(); assert.equal(await page.getByRole("button", { name: "Selesaikan dan catat kalibrasi", exact: true }).count(), 0);
    await receipt.getByRole("link", { name: "Lihat catatan alat →", exact: true }).first().click();
    await page.waitForURL(url => url.pathname === "/labs/snsu-massa/equipment/" + assets[0].id + "/calibration" && !url.searchParams.has("asset") && !url.searchParams.has("lab"));
    await page.getByRole("tabpanel", { name: "Kalibrasi", exact: true }).getByText("CI-SERT-0-0", { exact: false }).waitFor();
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1));
    await context.close();
  }
  assert.deepEqual(errors, []);
  assert.ok(writes.every(write => write.method === "POST" && write.path.endsWith("/complete")), "Every Sistu business mutation must be the explicit completion action");
  writeFileSync(evidence + "/journey-summary.json", JSON.stringify({ completionRequests: completeBodies.length, confirmedReview: completeBodies.every(body => body.confirmed), onlyCompletionWrites: writes.every(write => write.method === "POST" && write.path.endsWith("/complete")) }, null, 2));
  console.log("Completion eligibility, save-first, explicit functions, manual nullable due dates, stale revision, double-click/replay, immutable source/costs, receipt and mobile paths passed.");
} catch (error) {
  if (failurePage && !failurePage.isClosed()) {
    try {
      await failurePage.screenshot({ path: evidence + "/failure-" + failureWidth + ".png", animations: "disabled" });
      writeFileSync(evidence + "/failure-" + failureWidth + ".html", await failurePage.content());
      const state = await failurePage.evaluate(() => ({
        url: location.href, viewport: { width: innerWidth, height: innerHeight },
        focused: { tag: document.activeElement?.tagName, text: document.activeElement?.textContent, ariaLabel: document.activeElement?.getAttribute("aria-label") },
        dialogs: [...document.querySelectorAll("dialog[open]")].map(dialog => ({ text: dialog.textContent, scrollTop: dialog.scrollTop })),
        labels: [...document.querySelectorAll("dialog[open] label")].map(label => ({ text: label.textContent, control: label.control?.tagName, value: label.control?.value, ariaLabel: label.control?.getAttribute("aria-label") })),
      }));
      writeFileSync(evidence + "/failure-" + failureWidth + ".json", JSON.stringify({ error: error.stack || String(error), ...state, consoleErrors: errors }, null, 2));
    } catch (diagnosticError) { console.error("Completion failure evidence could not be fully captured:", diagnosticError); }
  }
  throw error;
} finally { await browser?.close(); server?.kill(); mock.close(); }

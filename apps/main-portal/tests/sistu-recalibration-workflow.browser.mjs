import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { createHash } from "node:crypto";
import { cpSync, existsSync, mkdirSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";
import { certificateFile, evidenceOption, existingCertificateVersionId, groupPlanId, inventoryAssets, massaLab, panjangLab, quoteFile, quoteVersionId, singlePlanId,
  sourcePlans, uploadedCertificateVersionId, workflowDateKeys, workflowDocuments, workflowLabels, workflowStages } from "./fixtures/sistu-recalibration-workflow.mjs";

import { assertBrowserTestEnvironment } from "./browser-test-environment.mjs";
const appURL = "http://127.0.0.1:3404", apiURL = "http://127.0.0.1:8080", evidenceDir = "sistu-recalibration-workflow-browser-evidence";
assertBrowserTestEnvironment([appURL, apiURL]);
const mutations = [], planAttempts = [], uploads = [], calibrations = [], calibrationAttempts = [], errors = [];
let plans, documents, histories, failUploadedRead = false, failNextPlanSave = false, holdNextPlanSave = false, pendingPlanSave = null, signalPlanSave;
let failNextCalibrationSave = false, holdNextCalibrationSave = false, pendingCalibrationSave = null, signalCalibrationSave;
function reset() {
  plans = structuredClone(sourcePlans); documents = workflowDocuments(); failUploadedRead = false; failNextPlanSave = false; holdNextPlanSave = false; pendingPlanSave = null;
  failNextCalibrationSave = false; holdNextCalibrationSave = false; pendingCalibrationSave = null;
  histories = new Map(plans.map(plan => [plan.id, [{ revision: plan.revision, data: structuredClone(plan.data), reason: "Catatan sumber tetap", recordedAt: plan.recordedAt, workflowEvidence: [] }]]));
}
reset();
function summary(plan) {
  const costs = plan.data.externalCalibration?.costs;
  const shipping = costs?.outboundShipping == null || costs?.returnShipping == null ? null : costs.outboundShipping + costs.returnShipping;
  const actual = costs?.calibration == null || shipping === null ? null : costs.calibration + shipping;
  return { ...plan, externalTotals: { shipping, actual }, workflowEvidence: (plan.data.externalCalibration?.proofs || []).map(proof => {
    const doc = documents.find(doc => doc.versions.some(version => version.id === proof.documentVersionId));
    return { ...proof, target: evidenceOption(doc, doc.versions.find(version => version.id === proof.documentVersionId)) };
  }) };
}
const mock = createServer((request, response) => {
  const url = new URL(request.url, apiURL), path = url.pathname.replace(/^\/main-portal/, ""), lab = url.searchParams.get("lab") || massaLab.id;
  const send = (body, status = 200) => { response.writeHead(status, { "Content-Type": "application/json", "Cache-Control": "no-store" }); response.end(JSON.stringify(body)); };
  const readBody = action => { let text = ""; request.setEncoding("utf8"); request.on("data", chunk => { text += chunk; }); request.on("end", () => action(JSON.parse(text))); };
  if (path === "/api/auth/me") return send({ username: "ci-workflow", displayName: "Akun uji proses rekalibrasi", profile: "lab", role: "laboratory_manager", laboratories: [massaLab, panjangLab], sessionExpiresAt: "2099-12-31T00:00:00Z" });
  if (path === "/api/sistu") return send({ laboratories: [massaLab, panjangLab], assets: inventoryAssets.filter(asset => asset.laboratoryId === lab), documents: documents.filter(doc => doc.item.laboratoryId === lab).map(doc => doc.item) });
  if (path === "/api/sistu/summary") return send({ laboratories: [massaLab, panjangLab], labs: [], years: [2026, 2027], schedule: [], environment: [], subscopes: { options: [] } });
  if (path === "/api/sistu/evidence/options") return send({ items: documents.filter(doc => doc.item.laboratoryId === lab).flatMap(doc => doc.versions.map(version => evidenceOption(doc, version))).filter(option => !url.searchParams.get("q") || JSON.stringify(option).toLowerCase().includes(url.searchParams.get("q").toLowerCase())), more: false });
  if (path === "/api/sistu/documents" && request.method === "POST") {
    readBody(body => {
      uploads.push(body);
      assert.equal(body.laboratoryId, massaLab.id); assert.ok(body.content); assert.equal(body.assetId, undefined);
      const checksum = createHash("sha256").update(Buffer.from(body.content, "base64")).digest("hex");
      const identical = documents.find(doc => doc.versions.some(version => version.checksum === checksum));
      if (identical) return send({ error: "Berkas identik sudah tersedia.", existingId: identical.item.id }, 409);
      const version = { id: uploadedCertificateVersionId, sequence: 1, label: body.versionLabel, issuedAt: body.issuedAt, issuedYear: body.issuedYear, sourceUrl: body.sourceUrl, source: body.source,
        checksum, fileName: body.fileName, hasFile: true, recordedAt: "2026-11-25T00:00:00Z" };
      const item = { id: "41000000-0000-4000-8000-000000000005", laboratoryId: body.laboratoryId, labName: massaLab.name, title: body.title, code: "", kind: body.kind, state: body.state, revision: 1, fields: [], notes: "", latest: version, assetCount: 0, updatedAt: "2026-11-25T00:00:00Z" };
      documents.push({ item, versions: [version], assets: [], history: [], canEdit: true });
      failUploadedRead = true; send({ id: item.id, revision: 1 }, 201);
    }); return;
  }
  if (path.startsWith("/api/sistu/documents/")) {
    const doc = documents.find(doc => doc.item.id === path.split("/").at(-1));
    if (!doc || doc.item.laboratoryId !== lab) return send({ error: "Dokumen tidak tersedia." }, 404);
    if (doc.versions[0].id === uploadedCertificateVersionId && failUploadedRead) { failUploadedRead = false; return send({ error: "Versi tersimpan belum dapat dibaca; coba kembali." }, 503); }
    return send(doc);
  }
  if (path === "/api/sistu/maintenance") return send({ items: plans.filter(plan => plan.laboratoryId === lab && plan.kind === url.searchParams.get("kind")).map(summary), assets: inventoryAssets.filter(asset => asset.laboratoryId === lab), notes: [] });
  if (path.startsWith("/api/sistu/maintenance/")) {
    const plan = plans.find(plan => plan.id === path.split("/").at(-1));
    if (!plan) return send({ error: "Rencana tidak tersedia." }, 404);
    if (request.method === "PUT") {
      readBody(body => {
        planAttempts.push({ id: plan.id, ...body });
        assert.equal(body.revision, plan.revision, "The unified draft sends its loaded revision");
        assert.equal(body.sourceKey, plan.sourceKey);
        assert.equal(body.laboratoryId, plan.laboratoryId);
        if (failNextPlanSave) { failNextPlanSave = false; return send({ error: "Penyimpanan rencana sementara gagal. Coba kembali tanpa mengisi ulang." }, 503); }
        const finish = () => {
          mutations.push({ id: plan.id, ...body });
          const next = { ...plan, data: body.data, revision: plan.revision + 1 };
          plans = plans.map(item => item.id === plan.id ? next : item);
          histories.get(plan.id).unshift({ revision: next.revision, data: structuredClone(next.data), reason: body.reason, recordedAt: "2026-11-25T00:00:00Z", workflowEvidence: structuredClone(summary(next).workflowEvidence) });
          send(summary(next));
        };
        if (holdNextPlanSave) { holdNextPlanSave = false; pendingPlanSave = finish; signalPlanSave?.(); }
        else finish();
      }); return;
    }
    return send({ item: summary(plan), history: histories.get(plan.id) });
  }
  if (path.startsWith("/api/sistu/assets/")) {
    const parts = path.split("/"), asset = inventoryAssets.find(asset => asset.id === parts[4]);
    if (!asset) return send({ error: "Alat tidak tersedia." }, 404);
    if (request.method === "POST" && parts[5] === "calibrations") {
      readBody(body => {
        calibrationAttempts.push(body);
        if (failNextCalibrationSave) { failNextCalibrationSave = false; return send({ error: "Penyimpanan sementara gagal. Coba lagi." }, 503); }
        const finish = () => { calibrations.push(body); send({ id: asset.id, revision: 2 }, 201); };
        if (holdNextCalibrationSave) { holdNextCalibrationSave = false; pendingCalibrationSave = finish; signalCalibrationSave?.(); }
        else finish();
      }); return;
    }
    return send({ item: asset, calibrations: [{ id: "old-calibration", calibratedAt: "", calibratedYear: 2025, dueAt: "", dueYear: 0, dueText: "–", certificate: "SERTIFIKAT-SUMBER-LAMA", provider: "Penyedia sumber", result: "", source: "Sumber historis", notes: "", recordedAt: "2026-11-24T00:00:00Z" }], documents: [], history: [], canEdit: true, relatedPlans: [] });
  }
  return send({});
});
const literal = data => { const source = structuredClone(data); delete source.externalCalibration; return source; };
const purpose = page => page.getByRole("combobox", { name: "Kegunaan bukti", exact: true });
let server, browser;
try {
  mkdirSync(evidenceDir, { recursive: true }); cpSync(".next/static", ".next/standalone/.next/static", { recursive: true });
  if (existsSync("public")) cpSync("public", ".next/standalone/public", { recursive: true });
  await new Promise((resolve, reject) => { mock.once("error", reject); mock.listen(8080, "127.0.0.1", resolve); });
  server = spawn(process.execPath, [".next/standalone/server.js"], { env: { ...process.env, PORT: "3404", HOSTNAME: "127.0.0.1", API_INTERNAL_URL: apiURL }, stdio: "inherit" });
  for (let index = 0; index < 100; index++) {
    if (await fetch(appURL + "/login").then(response => response.ok).catch(() => false)) break;
    if (index === 99 || server.exitCode !== null) throw new Error("Compiled portal did not start."); await pause(200);
  }
  browser = await chromium.launch({ headless: true });
  for (const width of [1440, 390]) {
    reset();
    const context = await browser.newContext({ viewport: { width, height: width < 500 ? 844 : 1000 }, locale: "id-ID", isMobile: width < 500 });
    await context.addCookies([{ name: "satusnsu_main_session", value: "ci-workflow-fixture", url: appURL }]);
    const page = await context.newPage(); page.on("pageerror", error => errors.push(error.message));
    async function openPlan(id) {
      const writesBeforeOpen = mutations.length;
      await page.goto(appURL + "/sistu/equipment?" + new URLSearchParams({ lab: massaLab.id, view: "maintenance", kind: "RECALIBRATION_PLAN", plan: id }));
      await page.waitForURL(url => url.pathname === "/labs/snsu-massa/recalibration/" + id && !url.searchParams.has("lab") && !url.searchParams.has("plan"));
      await page.getByRole("heading", { level: 1, name: "Rekalibrasi", exact: true }).waitFor();
      const action = page.getByRole("button", { name: "Edit rekalibrasi", exact: true });
      await action.waitFor();
      assert.equal(await action.count(), 1, "A plan has one explicit recalibration editor action");
      assert.equal(await page.getByRole("button", { name: /^(Perbarui proses|Edit rencana)$/ }).count(), 0);
      assert.equal(await page.getByRole("dialog").count(), 0, "A direct plan link opens read-first details");
      await action.click();
      const dialog = page.getByRole("dialog", { name: "Edit rekalibrasi", exact: true });
      await dialog.waitFor();
      assert.equal(await dialog.locator('[data-editor-intent="recalibration"]').count(), 1);
      assert.equal(await dialog.locator("[data-external-calibration-stage]").count(), 1, "Schedule, source identity and process share the same draft");
      assert.equal(await dialog.getByRole("textbox", { name: /^Nama alat \/ standar/ }).inputValue(), plans.find(plan => plan.id === id).data.name);
      assert.equal(await dialog.locator("[data-historical-plan-fields]").count(), 1);
      assert.equal(await dialog.locator("[data-completion-action]").count(), 0, "Actual calibration completion starts only from the read-first plan details");
      assert.equal(mutations.length, writesBeforeOpen, "Opening the unified editor cannot save a plan");
      await page.evaluate(() => document.fonts.ready);
      await assertSaveVisible(dialog);
      return dialog;
    }
    async function assertSaveVisible(dialog) {
      const geometry = await dialog.evaluate(node => {
        const form = node.querySelector('[data-editor-intent="recalibration"]');
        const body = form?.querySelector("[data-maintenance-scroll]");
        const footer = form?.querySelector("[data-maintenance-footer]");
        const reason = [...(body?.querySelectorAll("input") || [])].find(input => [...(input.labels || [])].some(label => label.textContent.includes("Alasan perubahan")));
        const controls = [...(footer?.querySelectorAll("button") || [])];
        const rect = element => element?.getBoundingClientRect().toJSON();
        return {
          dialog: rect(node),
          viewport: { top: 0, left: 0, right: innerWidth, bottom: innerHeight },
          scroll: rect(body),
          footer: rect(footer),
          footerOutsideScroll: !!body && !!footer && !body.contains(footer),
          reason: reason && { rect: rect(reason), required: reason.required, inBody: body.contains(reason), inFooter: footer.contains(reason) },
          buttons: controls.map(button => ({ name: button.textContent.trim(), inFooter: footer.contains(button), rect: rect(button) })),
        };
      });
      assert.equal(geometry.footerOutsideScroll, true, "The maintenance footer stays outside the dedicated scroll body");
      assert.ok(geometry.scroll.bottom <= geometry.footer.top + 1, "The footer does not overlap the scrolling fields");
      assert.deepEqual(geometry.buttons.map(button => button.name), ["Batal", "Simpan rekalibrasi"], "One cancel and one save action remain available");
      assert.equal(geometry.reason?.required, true, "The change reason remains required");
      assert.equal(geometry.reason?.inBody, true, "The reason is part of the scrolling draft");
      assert.equal(geometry.reason?.inFooter, false, "The fixed footer does not duplicate the reason field");
      const inside = (rect, area) => rect.width > 0 && rect.height > 0 &&
        rect.top >= area.top - 1 && rect.left >= area.left - 1 && rect.bottom <= area.bottom + 1 && rect.right <= area.right + 1;
      for (const button of geometry.buttons) {
        assert.ok(button.inFooter && [geometry.dialog, geometry.footer, geometry.viewport].every(area => inside(button.rect, area)),
          button.name + " is fully inside the footer, dialog and viewport: " + JSON.stringify(geometry));
      }
    }
    async function assertFooterWhileScrolling(dialog) {
      const body = dialog.locator("[data-maintenance-scroll]");
      const top = await body.evaluate(node => node.scrollTop);
      try {
        for (const edge of ["top", "bottom"]) {
          await body.evaluate((node, edge) => node.scrollTo({ top: edge === "top" ? 0 : node.scrollHeight, behavior: "instant" }), edge);
          await assertSaveVisible(dialog);
        }
        const reason = dialog.getByRole("textbox", { name: "Alasan perubahan", exact: true });
        await reason.scrollIntoViewIfNeeded();
        assert.equal(await reason.evaluate(input => {
          const rect = input.getBoundingClientRect(), body = input.closest("[data-maintenance-scroll]").getBoundingClientRect();
          const footer = input.form.querySelector("[data-maintenance-footer]").getBoundingClientRect();
          return rect.top >= body.top - 1 && rect.bottom <= body.bottom + 1 && rect.bottom <= footer.top + 1 && rect.left >= 0 && rect.right <= innerWidth + 1;
        }), true, "The required reason can be fully revealed without overlapping the fixed footer");
      } finally {
        await body.evaluate((node, top) => node.scrollTo({ top, behavior: "instant" }), top);
      }
    }
    async function viewport(name, dialog, anchor) {
      await page.evaluate(() => document.fonts.ready);
      if (anchor) await anchor.evaluate(node => { if (!node.closest("[data-editor-intent]") || node.closest("[data-maintenance-scroll]")) node.scrollIntoView({ block: "start" }); });
      else await dialog.evaluate(node => { (node.querySelector("[data-maintenance-scroll], [data-editor-scroll]") || node).scrollTop = 0; });
      assert.ok(await dialog.evaluate(node => node.scrollWidth <= node.clientWidth + 1), name + " does not overflow the dialog");
      if (await dialog.locator("[data-editor-intent]").count()) await assertSaveVisible(dialog);
      await page.screenshot({ path: evidenceDir + "/" + name + "-" + width + ".png", animations: "disabled" });
    }
    async function save(dialog, reason) {
      await dialog.getByRole("textbox", { name: "Alasan perubahan", exact: true }).fill(reason);
      await assertFooterWhileScrolling(dialog);
      const writesBeforeSave = mutations.length;
      const waiting = page.waitForResponse(response => response.request().method() === "PUT" && response.url().includes("/api/sistu/maintenance/"));
      await dialog.getByRole("button", { name: "Simpan rekalibrasi", exact: true }).click(); assert.equal((await waiting).status(), 200);
      await dialog.waitFor({ state: "hidden" });
      assert.equal(mutations.length, writesBeforeSave + 1, "One save creates one plan revision");
      return mutations.at(-1);
    }
    // Opening, cancelling and dismissing a dirty discard must not write or reset the persisted plan.
    const beforeCancel = structuredClone(plans.find(plan => plan.id === singlePlanId));
    const cancelWrites = mutations.length, cancelUploads = uploads.length, cancelCalibrations = calibrations.length;
    let dialog = await openPlan(singlePlanId);
    assert.equal(await dialog.locator("[data-historical-plan-fields]").getAttribute("open"), null);
    assert.notEqual(await dialog.locator("[data-asset-link-editor]").getAttribute("open"), null, "A source plan without a linked inventory asset exposes its unresolved link task");
    await viewport("historical-unknown", dialog);
    await dialog.getByRole("button", { name: "Tutup formulir", exact: true }).click();
    await dialog.waitFor({ state: "hidden" });
    assert.equal(await page.getByRole("button", { name: "Edit rekalibrasi", exact: true }).evaluate(button => document.activeElement === button), true, "Closing returns focus to the one edit action");
    dialog = await openPlan(singlePlanId);
    const cancelledStage = dialog.getByRole("combobox", { name: "Tahap rekalibrasi eksternal", exact: true });
    await cancelledStage.selectOption("QUOTATION");
    page.once("dialog", confirmation => confirmation.dismiss());
    await page.keyboard.press("Escape");
    assert.equal(await dialog.isVisible(), true, "Dismissing discard keeps the unified draft open");
    assert.equal(await cancelledStage.inputValue(), "QUOTATION");
    page.once("dialog", confirmation => confirmation.accept());
    await dialog.getByRole("button", { name: "Batal", exact: true }).click();
    await dialog.waitFor({ state: "hidden" });
    assert.deepEqual(plans.find(plan => plan.id === singlePlanId), beforeCancel, "Cancelling cannot change persisted identity, schedule, process or evidence");
    assert.equal(mutations.length, cancelWrites, "Opening/cancelling cannot send a plan PUT");
    assert.equal(uploads.length, cancelUploads);
    assert.equal(calibrations.length, cancelCalibrations);
    // Merely viewing a blank process or saving an untouched historical plan does not materialize it.
    dialog = await openPlan(singlePlanId);
    assert.equal(await dialog.getByRole("combobox", { name: "Tahap rekalibrasi eksternal", exact: true }).inputValue(), "UNKNOWN");
    // An unused, blank attachment draft imposes no file/title/date requirement on a plan.
    const proofSummary = dialog.locator('summary').filter({ hasText: /^Bukti penawaran dan sertifikat/ });
    await proofSummary.click();
    await dialog.getByRole("button", { name: "Tambah bukti", exact: true }).click();
    await dialog.getByRole("combobox", { name: "Tanggal dokumen yang diketahui", exact: true }).selectOption("year");
    const draftYear = dialog.getByRole("spinbutton", { name: "Tahun dokumen", exact: true });
    await draftYear.fill("1800");
    await proofSummary.click();
    await dialog.getByRole("textbox", { name: "Alasan perubahan", exact: true }).fill("Validasi draf bukti tertutup");
    const beforeDraftInvalid = mutations.length;
    await dialog.getByRole("button", { name: "Simpan rekalibrasi", exact: true }).click();
    assert.equal(mutations.length, beforeDraftInvalid);
    assert.equal(await draftYear.evaluate(node => node.closest("details").open && document.activeElement === node), true);
    await draftYear.fill("");
    await proofSummary.click();
    const untouched = await save(dialog, "Periksa sumber tanpa mengubah tahap atau biaya");
    assert.deepEqual(untouched.data, sourcePlans[0].data);
    assert.equal(Object.hasOwn(untouched.data, "externalCalibration"), false);

    for (let index = 0; index < workflowStages.length; index++) {
      dialog = await openPlan(groupPlanId);
      if (index === 0) {
        const title = dialog.getByText(sourcePlans[1].data.name, { exact: true });
        assert.ok(await title.evaluate(node => { const rect = node.getBoundingClientRect(); return rect.top >= 0 && rect.bottom <= innerHeight; }), "Plan identity is visible before editing the grouped process");
        await viewport("group-entry", dialog);
      }
      const stage = dialog.getByRole("combobox", { name: "Tahap rekalibrasi eksternal", exact: true });
      if (index === 0) { await stage.focus(); await page.keyboard.press("ArrowDown"); assert.equal(await stage.inputValue(), "PLANNING"); }
      else await stage.selectOption(workflowStages[index]);
      await dialog.locator('summary').filter({ hasText: /^Tanggal dan pengiriman$/ }).click();
      const dateInput = dialog.getByLabel(workflowLabels[index] + " · tanggal", { exact: true });
      assert.equal(await dateInput.evaluate(node => node.closest("details") === null), true, "The selected stage date is available directly beside its stage");
      if (index === 0) {
        const historicalDate = dialog.getByLabel(workflowLabels[1] + " · tanggal", { exact: true });
        await historicalDate.fill("1800-01-01");
        await dialog.locator('summary').filter({ hasText: /^Tanggal dan pengiriman$/ }).click();
        await dialog.getByRole("textbox", { name: "Alasan perubahan", exact: true }).fill("Validasi tanggal tahap tertutup");
        const beforeInvalid = mutations.length;
        await dialog.getByRole("button", { name: "Simpan rekalibrasi", exact: true }).click();
        assert.equal(mutations.length, beforeInvalid);
        assert.equal(await historicalDate.evaluate(node => node.closest("details").open && document.activeElement === node), true);
        await historicalDate.fill("");
      }
      await dateInput.fill("2026-11-" + String(index + 1).padStart(2, "0"));
      if (index === 2) await dialog.getByLabel("Forwarder pengiriman keluar", { exact: true }).fill("Forwarder keluar tercatat");
      if (index === 6) await dialog.getByLabel("Forwarder pengiriman kembali", { exact: true }).fill("Forwarder kembali tercatat");
      const changed = await save(dialog, "Catat bukti tahap " + workflowLabels[index]);
      assert.equal(changed.data.externalCalibration.stage, workflowStages[index]);
      assert.deepEqual(literal(changed.data), sourcePlans[1].data);
      assert.equal(changed.data.externalCalibration.dates[workflowDateKeys[index]], "2026-11-" + String(index + 1).padStart(2, "0"));
      assert.ok(workflowDateKeys.slice(index + 1).every(key => changed.data.externalCalibration.dates[key] === ""), "Later stages are not inferred from a selected stage");
    }
    dialog = await openPlan(groupPlanId);
    await dialog.getByRole("button", { name: "Riwayat versi", exact: true }).click();
    let historyPanel = page.getByRole("dialog", { name: "Riwayat versi", exact: true });
    const planningRevision = historyPanel.locator('[data-history-stage="PLANNING"]');
    if (width < 500) assert.ok(await planningRevision.locator("strong").first().evaluate(node => node.getBoundingClientRect().left >= 14), "Mobile history keeps its text inset from the viewport edge");
    await planningRevision.locator("summary").click();
    assert.match(await planningRevision.innerText(), /Perencanaan/);
    assert.match(await planningRevision.locator('[data-history-date="planning"]').innerText(), /2026/);
    for (const key of workflowDateKeys.slice(1)) assert.equal(await planningRevision.locator('[data-history-date="' + key + '"]').innerText(), "Belum tercatat", "Earlier revision retains its own blank date: " + key);
    assert.equal(await planningRevision.locator('[data-history-cost]').count(), 5);
    assert.equal(await planningRevision.locator('[data-history-total="actual"]').innerText(), "Belum tercatat");
    await viewport("history-planning", historyPanel, planningRevision);
    await historyPanel.getByRole("button", { name: "Tutup rincian", exact: true }).click();
    assert.equal(await dialog.getByRole("combobox", { name: "Tahap rekalibrasi eksternal", exact: true }).inputValue(), "RECEIVED_LAB");
    await dialog.getByRole("button", { name: "Tutup formulir", exact: true }).click();
    dialog = await openPlan(groupPlanId);
    const sourceSnapshot = dialog.locator("[data-historical-plan-fields]");
    await sourceSnapshot.locator("summary").click();
    assert.equal(await sourceSnapshot.locator("input,select,textarea").count(), 0, "Legacy source state and cost remain read-only");
    await sourceSnapshot.getByText(/100\.958\.000.*Jenis belum dipastikan/).waitFor();
    await sourceSnapshot.getByText("Dilaporkan · perlu tinjauan", { exact: true }).waitFor();
    assert.equal(await dialog.getByRole("combobox", { name: "Tahap rekalibrasi eksternal", exact: true }).inputValue(), "RECEIVED_LAB", "Inspecting source metadata cannot reset the saved stage");
    await dialog.getByRole("button", { name: "Tutup formulir", exact: true }).click();
    dialog = await openPlan(groupPlanId);
    const beforeCombined = structuredClone(plans.find(plan => plan.id === groupPlanId));
    const combinedWrites = mutations.length, combinedHistory = histories.get(groupPlanId).length;
    const expectedCombinedSource = structuredClone(sourcePlans[1].data);
    expectedCombinedSource.dueYear = 2027;
    expectedCombinedSource.recalibration.month = 12;
    await dialog.getByRole("combobox", { name: "Jadwal yang diketahui", exact: true }).selectOption("month");
    await dialog.getByRole("spinbutton", { name: "Tahun rencana", exact: true }).fill("2027");
    await dialog.getByRole("combobox", { name: "Bulan rencana", exact: true }).selectOption("12");
    await dialog.getByRole("combobox", { name: "Tahap rekalibrasi eksternal", exact: true }).selectOption("RETURN_SHIPPING");
    await dialog.locator('summary').filter({ hasText: /^Rincian biaya rupiah/ }).click();
    const fillMoney = (name, value) => dialog.getByRole("textbox", { name, exact: true }).fill(value);
    await fillMoney("Estimasi biaya rekalibrasi", "99,999,999"); await fillMoney("Biaya pada penawaran", "88,888,888");
    await fillMoney("Biaya kalibrasi aktual", "5,000,000"); await fillMoney("Biaya pengiriman keluar aktual", "250,000");
    assert.equal(await dialog.locator('[data-external-total="actual"]').innerText(), "Belum tercatat");
    await fillMoney("Biaya pengiriman kembali aktual", "0");
    assert.match(await dialog.locator('[data-external-total="actual"]').innerText(), /5\.250\.000/);
    assert.match(await dialog.locator('[data-external-total="shipping"]').innerText(), /250\.000/);
    await viewport("process-costs", dialog, dialog.locator('summary').filter({ hasText: /^Rincian biaya rupiah/ }));
    await dialog.locator('summary').filter({ hasText: /^Bukti penawaran dan sertifikat/ }).click();
    await dialog.getByRole("button", { name: "Tambah bukti", exact: true }).click();
    await dialog.getByLabel("Unggah berkas", { exact: true }).setInputFiles({ name: "penawaran-asli.pdf", mimeType: "application/pdf", buffer: quoteFile });
    await dialog.getByLabel("Label versi / edisi", { exact: true }).fill("Penawaran asli");
    await viewport("proof-upload", dialog, dialog.getByRole("combobox", { name: "Kegunaan bukti", exact: true }));
    await dialog.getByRole("button", { name: "Simpan berkas dan pilih versi", exact: true }).click();
    await dialog.getByText("Penawaran · Penawaran NMI", { exact: true }).waitFor();
    try { await page.waitForFunction(() => document.activeElement?.textContent === "Tambah bukti"); }
    catch (cause) {
      const focus = await dialog.evaluate(node => {
        const active = document.activeElement;
        return { focus: { tag: active?.tagName, text: active?.textContent?.slice(0, 300), label: active?.getAttribute("aria-label") },
          scrollBodyTop: node.querySelector("[data-maintenance-scroll]")?.scrollTop, proofDraftCount: node.querySelectorAll('fieldset legend').length,
          addButtons: Array.from(node.querySelectorAll("button")).filter(button => button.textContent === "Tambah bukti").map(button => ({ disabled: button.disabled, connected: button.isConnected, expanded: button.getAttribute("aria-expanded"), focused: active === button })) };
      });
      writeFileSync(evidenceDir + "/proof-focus-failure-" + width + ".json", JSON.stringify(focus, null, 2));
      await page.screenshot({ path: evidenceDir + "/proof-focus-failure-" + width + ".png", animations: "disabled" });
      throw cause;
    }
    assert.equal(await dialog.locator('a[href*="version=' + quoteVersionId + '"]').count(), 1, "Identical-file409 pins the matching historical checksum, not latest");
    await dialog.getByRole("button", { name: "Tambah bukti", exact: true }).click(); await purpose(dialog).selectOption("CERTIFICATE");
    await dialog.getByLabel("Unggah berkas", { exact: true }).setInputFiles({ name: "sertifikat-kedua.pdf", mimeType: "application/pdf", buffer: certificateFile });
    await dialog.getByLabel("Label versi / edisi", { exact: true }).fill("Sertifikat kedua");
    const uploadsBeforeRetry = uploads.length;
    await dialog.getByRole("button", { name: "Simpan berkas dan pilih versi", exact: true }).click();
    await dialog.getByRole("alert").filter({ hasText: /Versi tersimpan belum dapat dibaca/ }).waitFor();
    assert.equal(uploads.length, uploadsBeforeRetry + 1);
    await dialog.getByRole("button", { name: "Simpan berkas dan pilih versi", exact: true }).click();
    await dialog.getByText("Sertifikat · sertifikat-kedua", { exact: true }).waitFor();
    assert.equal(uploads.length, uploadsBeforeRetry + 1, "Retry of version read cannot upload a duplicate document");
    await dialog.getByRole("button", { name: "Tambah bukti", exact: true }).click();
    await dialog.getByRole("combobox", { name: "Sumber bukti", exact: true }).selectOption("existing");
    const chooser = dialog.getByRole("combobox", { name: "Versi dokumen tersimpan", exact: true });
    await chooser.locator('option[value="' + existingCertificateVersionId + '"]').waitFor({ state: "attached" });
    assert.equal(await chooser.locator('option').filter({ hasText: "Katalog tanpa berkas" }).count(), 0);
    assert.equal(await chooser.locator('option').filter({ hasText: "Bukti lab lain" }).count(), 0);
    await chooser.selectOption(existingCertificateVersionId); await dialog.getByRole("button", { name: "Pilih versi bukti", exact: true }).click();
    assert.equal(await dialog.locator('a[href*="version="]').count(), 3, "Grouped plan can pin distinct certificate versions without duplicating costs");
    const proofActions = dialog.locator('a[href*="version="]').first().locator("..");
    const actionBounds = await proofActions.evaluate(node => [...node.querySelectorAll("a,button")].map(control => { const box = control.getBoundingClientRect(); return {left:box.left,right:box.right,top:box.top,bottom:box.bottom,height:box.height}; }));
    assert.equal(actionBounds.length, 2);
    assert.ok(actionBounds.every(box => box.height >= 40), "Proof actions have distinct usable touch targets");
    assert.ok(actionBounds[1].left >= actionBounds[0].right + 12 || actionBounds[1].top >= actionBounds[0].bottom + 4, "Opening and unlinking proof cannot render as one joined action");
    assert.equal(await dialog.locator("form form").count(), 0);
    assert.ok(await dialog.evaluate(node => node.scrollWidth <= node.clientWidth + 1));
    await viewport("proof-list", dialog, dialog.locator('summary').filter({ hasText: /^Bukti penawaran dan sertifikat/ }));
    await viewport("process-footer", dialog, dialog.getByRole("button", { name: "Simpan rekalibrasi", exact: true }));
    // A pending plan save cannot start a document upload or change the submitted process.
    await dialog.getByRole("button", { name: "Tambah bukti", exact: true }).click();
    await dialog.getByRole("combobox", { name: "Sumber bukti", exact: true }).selectOption("upload");
    await dialog.getByLabel("Unggah berkas", { exact: true }).setInputFiles({ name: "unused-during-save.pdf", mimeType: "application/pdf", buffer: quoteFile });
    await dialog.getByRole("textbox", { name: "Alasan perubahan", exact: true }).fill("Rincian biaya dan tiga versi bukti diperiksa");
    await assertFooterWhileScrolling(dialog);
    assert.equal(mutations.length, combinedWrites, "Schedule, stage, cost and evidence edits remain one unsaved draft");
    assert.equal(await dialog.getByRole("spinbutton", { name: "Tahun rencana", exact: true }).inputValue(), "2027");
    assert.equal(await dialog.getByRole("combobox", { name: "Bulan rencana", exact: true }).inputValue(), "12");
    assert.equal(await dialog.getByRole("combobox", { name: "Tahap rekalibrasi eksternal", exact: true }).inputValue(), "RETURN_SHIPPING");
    failNextPlanSave = true;
    const failedSave = page.waitForResponse(response => response.request().method() === "PUT" && response.url().includes("/api/sistu/maintenance/"));
    await dialog.getByRole("button", { name: "Simpan rekalibrasi", exact: true }).click();
    assert.equal((await failedSave).status(), 503);
    await dialog.getByRole("alert").filter({ hasText: "Penyimpanan rencana sementara gagal" }).waitFor();
    assert.equal(mutations.length, combinedWrites);
    assert.deepEqual(plans.find(plan => plan.id === groupPlanId), beforeCombined, "A failed combined save leaves the persisted plan unchanged");
    assert.equal(await dialog.getByRole("spinbutton", { name: "Tahun rencana", exact: true }).inputValue(), "2027");
    assert.equal(await dialog.getByRole("combobox", { name: "Tahap rekalibrasi eksternal", exact: true }).inputValue(), "RETURN_SHIPPING");
    assert.equal(await dialog.getByRole("textbox", { name: "Biaya pengiriman kembali aktual", exact: true }).inputValue(), "0");
    assert.equal(await dialog.locator('a[href*="version="]').count(), 3);
    const failedPlanRequest = planAttempts.at(-1).requestId;
    const saveStarted = new Promise(resolve => { signalPlanSave = resolve; });
    const saved = page.waitForResponse(response => response.request().method() === "PUT" && response.url().includes("/api/sistu/maintenance/"));
    const uploadsBeforePlanSave = uploads.length;
    holdNextPlanSave = true;
    await dialog.getByRole("button", { name: "Simpan rekalibrasi", exact: true }).click();
    await Promise.race([saveStarted, pause(10000).then(() => { throw new Error("The delayed plan PUT did not start."); })]);
    await page.waitForFunction(() => document.querySelector('[data-external-calibration-stage] select')?.matches(":disabled"));
    assert.equal(await dialog.getByRole("button", { name: "Tambah bukti", exact: true }).isDisabled(), true);
    assert.equal(await dialog.getByRole("combobox", { name: "Sumber bukti", exact: true }).isDisabled(), true);
    assert.equal(await dialog.getByLabel("Unggah berkas", { exact: true }).isDisabled(), true);
    assert.ok((await dialog.getByRole("button", { name: /^Lepas / }).all()).length > 0);
    for (const button of await dialog.getByRole("button", { name: /^Lepas / }).all()) assert.equal(await button.isDisabled(), true);
    const uploadAction = dialog.getByRole("button", { name: "Simpan berkas dan pilih versi", exact: true });
    assert.equal(await uploadAction.isDisabled(), true);
    await uploadAction.evaluate(node => node.click());
    assert.equal(uploads.length, uploadsBeforePlanSave, "No document POST starts while the plan PUT is pending");
    pendingPlanSave(); pendingPlanSave = null; signalPlanSave = undefined;
    assert.equal((await saved).status(), 200); await dialog.waitFor({ state: "hidden" });
    const complete = mutations.at(-1);
    assert.deepEqual(complete.data.externalCalibration.proofs.map(proof => proof.documentVersionId), [quoteVersionId, uploadedCertificateVersionId, existingCertificateVersionId]);
    assert.deepEqual(complete.data.externalCalibration.costs, { estimate: 99999999, quotation: 88888888, calibration: 5000000, outboundShipping: 250000, returnShipping: 0 });
    assert.equal(mutations.length, combinedWrites + 1, "One successful PUT atomically saves schedule, stage, costs and proof links");
    assert.equal(planAttempts.at(-1).requestId, failedPlanRequest, "Retrying the unchanged combined draft retains its idempotency key");
    assert.equal(complete.revision, beforeCombined.revision);
    assert.deepEqual(literal(complete.data), expectedCombinedSource, "Only the explicitly edited schedule changes; identity, source amounts and member grain are preserved");
    assert.equal(complete.data.externalCalibration.stage, "RETURN_SHIPPING");
    assert.deepEqual(complete.data.externalCalibration.dates, beforeCombined.data.externalCalibration.dates, "Changing stage does not erase any known date");
    assert.equal(histories.get(groupPlanId).length, combinedHistory + 1);
    assert.deepEqual(histories.get(groupPlanId)[1].data, beforeCombined.data, "The previous immutable version survives the combined update");
    assert.equal(complete.data.recalibration.members.length, 4);

    // Reopening pins old evidence despite a newer quote version and later archive.
    documents.find(doc => doc.item.title === "Penawaran NMI").item.state = "ARCHIVED";
    dialog = await openPlan(groupPlanId); await dialog.locator('summary').filter({ hasText: /^Bukti penawaran dan sertifikat/ }).click();
    assert.equal(await dialog.locator('a[href*="version=' + quoteVersionId + '"]').count(), 1);
    assert.equal(await dialog.locator('a[href*="version=51000000-0000-4000-8000-000000000002"]').count(), 0);
    assert.equal(await dialog.getByRole("spinbutton", { name: "Tahun rencana", exact: true }).inputValue(), "2027");
    assert.equal(await dialog.getByRole("combobox", { name: "Bulan rencana", exact: true }).inputValue(), "12");
    assert.equal(await dialog.getByRole("combobox", { name: "Tahap rekalibrasi eksternal", exact: true }).inputValue(), "RETURN_SHIPPING");
    assert.deepEqual(plans.find(plan => plan.id === groupPlanId).data.externalCalibration.proofs, complete.data.externalCalibration.proofs, "Reopening the combined editor retains every chosen immutable proof version");
    await dialog.getByRole("button", { name: "Riwayat versi", exact: true }).click();
    historyPanel = page.getByRole("dialog", { name: "Riwayat versi", exact: true });
    const proofRevision = historyPanel.locator('[data-history-revision="' + plans.find(plan => plan.id === groupPlanId).revision + '"]');
    await proofRevision.locator("summary").click();
    assert.equal(await proofRevision.locator('a[href*="version=' + quoteVersionId + '"]').count(), 1);
    assert.equal(await proofRevision.locator('[data-history-cost="returnShipping"]').innerText(), "Rp0");
    assert.match(await proofRevision.locator('[data-history-total="actual"]').innerText(), /5\.250\.000/);
    await viewport("history-evidence", historyPanel, proofRevision.locator('a[href*="version=' + quoteVersionId + '"]'));
    await historyPanel.getByRole("button", { name: "Tutup rincian", exact: true }).click();
    await save(dialog, "Tinjau tautan bukti lama tanpa mengganti versi");
    await page.goto(appURL + "/sistu/equipment?" + new URLSearchParams({ lab: massaLab.id, asset: inventoryAssets[0].id, tab: "calibration" }));
    await page.waitForURL(url => url.pathname === "/labs/snsu-massa/equipment/" + inventoryAssets[0].id + "/calibration" && !url.searchParams.has("lab") && !url.searchParams.has("asset") && !url.searchParams.has("tab"));
    await page.getByRole("tabpanel", { name: "Kalibrasi", exact: true }).getByText("Belum diketahui", { exact: true }).waitFor();
    // Escape can close an untouched form, but edited input requires a deliberate discard.
    const calibrationTrigger = page.getByRole("button", { name: "Catat kalibrasi", exact: true });
    await calibrationTrigger.click();
    let editingCalibration = page.getByRole("dialog", { name: "Catat kalibrasi", exact: true });
    await page.keyboard.press("Escape");
    await editingCalibration.waitFor({ state: "hidden" });
    assert.equal(await calibrationTrigger.evaluate(button => document.activeElement === button), true, "Closing returns keyboard focus to the opening action");
    await calibrationTrigger.click();
    editingCalibration = page.getByRole("dialog", { name: "Catat kalibrasi", exact: true });
    await editingCalibration.getByLabel("Nomor sertifikat", { exact: true }).fill("CI-UNSAVED-CERTIFICATE");
    const writesBeforeEscape = calibrations.length;
    page.once("dialog", async confirmation => { assert.equal(confirmation.type(), "confirm"); assert.match(confirmation.message(), /isian yang belum disimpan/); await confirmation.dismiss(); });
    await page.keyboard.press("Escape");
    assert.equal(await editingCalibration.isVisible(), true);
    assert.equal(await editingCalibration.getByLabel("Nomor sertifikat", { exact: true }).inputValue(), "CI-UNSAVED-CERTIFICATE");
    page.once("dialog", async confirmation => { await confirmation.accept(); });
    await page.keyboard.press("Escape");
    await editingCalibration.waitFor({ state: "hidden" });
    assert.equal(calibrations.length, writesBeforeEscape, "Cancelling a form never submits a calibration");
    assert.equal(await calibrationTrigger.evaluate(button => document.activeElement === button), true);
    for (const type of ["UNKNOWN", "INTERNAL", "EXTERNAL"]) {
      await page.getByRole("button", { name: "Catat kalibrasi", exact: true }).click();
      const actual = page.getByRole("dialog", { name: "Catat kalibrasi", exact: true });
      async function editorActionsVisible() {
        const bounds = await actual.evaluate(node => {
          const footer = node.querySelector('[data-editor-footer]');
          const scroll = node.querySelector('[data-editor-scroll]');
          return { dialog: node.getBoundingClientRect().toJSON(), footer: footer.getBoundingClientRect().toJSON(), scroll: scroll.getBoundingClientRect().toJSON(), actions: [...footer.querySelectorAll('button')].map(button => button.getBoundingClientRect().toJSON()), width: innerWidth, height: innerHeight };
        });
        for (const action of bounds.actions) {
          assert.ok(action.top >= bounds.footer.top && action.bottom <= bounds.footer.bottom + 1);
          assert.ok(action.left >= 0 && action.right <= bounds.width + 1 && action.top >= 0 && action.bottom <= bounds.height + 1, JSON.stringify(bounds));
        }
        assert.ok(bounds.scroll.bottom <= bounds.footer.top + 1, "Editor actions stay outside the scrolling fields");
        assert.ok(Math.abs(bounds.footer.bottom - bounds.dialog.bottom) <= 2, "The action footer ends at the dialog boundary: " + JSON.stringify(bounds));
      }
      await editorActionsVisible();
      if (type === "UNKNOWN" && width === 390) {
        await page.setViewportSize({ width, height: 500 });
        await editorActionsVisible();
        await actual.locator('[data-editor-scroll]').evaluate(node => { node.scrollTop = node.scrollHeight; });
        await editorActionsVisible();
        await page.screenshot({ path: evidenceDir + "/actual-calibration-short-390.png", animations: "disabled" });
        await page.setViewportSize({ width, height: 844 });
      }
      assert.equal(await actual.getByRole("combobox", { name: "Jenis pelaksanaan kalibrasi", exact: true }).inputValue(), "UNKNOWN");
      await actual.getByRole("combobox", { name: "Jenis pelaksanaan kalibrasi", exact: true }).selectOption(type);
      await actual.getByLabel("Nomor sertifikat", { exact: true }).fill("CI-ACTUAL-" + type);
      await actual.getByLabel("Referensi bukti", { exact: true }).fill("SPARTA REF-TEXT-" + type);
      if (type === "INTERNAL") {
        await actual.getByRole("combobox", { name: "Tanggal kalibrasi yang diketahui", exact: true }).selectOption("date");
        await actual.getByLabel("Kalibrasi", { exact: true }).fill("2026-11-25");
        await actual.getByRole("combobox", { name: "Jadwal berikutnya yang diketahui", exact: true }).selectOption("year");
        await actual.getByRole("spinbutton", { name: "Tahun jadwal berikutnya", exact: true }).fill("2027");
      } else if (type === "EXTERNAL") {
        await actual.getByRole("combobox", { name: "Tanggal kalibrasi yang diketahui", exact: true }).selectOption("year");
        await actual.getByRole("spinbutton", { name: "Tahun kalibrasi", exact: true }).fill("2026");
        await actual.getByRole("combobox", { name: "Jadwal berikutnya yang diketahui", exact: true }).selectOption("date");
        await actual.getByLabel("Jadwal", { exact: true }).fill("2027-11-25");
      }
      assert.equal(await actual.locator('[data-external-calibration-stage]').count(), 0);
      await viewport("actual-calibration-" + type.toLowerCase(), actual);
      if (type === "EXTERNAL") await viewport("actual-calibration-footer", actual, actual.getByRole("button", { name: "Simpan catatan kalibrasi", exact: true }));
      const calibrationResponse = () => page.waitForResponse(response => response.request().method() === "POST" && response.url().includes("/calibrations"));
      if (type === "UNKNOWN") {
        failNextCalibrationSave = true;
        const failed = calibrationResponse();
        await actual.getByRole("button", { name: "Simpan catatan kalibrasi", exact: true }).click();
        assert.equal((await failed).status(), 503);
        await actual.getByRole("alert").filter({ hasText: "Penyimpanan sementara gagal" }).waitFor();
        assert.equal(await actual.getByLabel("Nomor sertifikat", { exact: true }).isEnabled(), true);
        assert.equal(await actual.getByLabel("Nomor sertifikat", { exact: true }).inputValue(), "CI-ACTUAL-UNKNOWN");
        const failedRequest = calibrationAttempts.at(-1).requestId;
        holdNextCalibrationSave = true;
        const started = new Promise(resolve => { signalCalibrationSave = resolve; });
        const waiting = calibrationResponse();
        await actual.getByRole("button", { name: "Simpan catatan kalibrasi", exact: true }).click();
        await Promise.race([started, pause(10000).then(() => { throw new Error("The delayed calibration POST did not start."); })]);
        assert.equal(await actual.getByLabel("Nomor sertifikat", { exact: true }).isDisabled(), true);
        assert.equal(await actual.getByRole("combobox", { name: "Jenis pelaksanaan kalibrasi", exact: true }).isDisabled(), true);
        await page.keyboard.press("Escape");
        assert.equal(await actual.isVisible(), true, "Saving cannot discard the active form");
        pendingCalibrationSave(); pendingCalibrationSave = null; signalCalibrationSave = undefined;
        assert.equal((await waiting).status(), 201);
        assert.equal(calibrationAttempts.at(-1).requestId, failedRequest, "Retry preserves the idempotency key");
      } else {
        const waiting = calibrationResponse();
        await actual.getByRole("button", { name: "Simpan catatan kalibrasi", exact: true }).click();
        assert.equal((await waiting).status(), 201);
      }
      await actual.waitFor({ state: "hidden" });
      assert.equal(calibrations.at(-1).calibrationType, type); assert.equal(calibrations.at(-1).source, "SPARTA REF-TEXT-" + type);
      const actualRecord = calibrations.at(-1);
      if (type === "INTERNAL") assert.deepEqual([actualRecord.calibratedAt, actualRecord.calibratedYear, actualRecord.dueAt, actualRecord.dueYear], ["2026-11-25", 0, "", 2027]);
      else if (type === "EXTERNAL") assert.deepEqual([actualRecord.calibratedAt, actualRecord.calibratedYear, actualRecord.dueAt, actualRecord.dueYear], ["", 2026, "2027-11-25", 0]);
      else assert.deepEqual([actualRecord.calibratedAt, actualRecord.calibratedYear, actualRecord.dueAt, actualRecord.dueYear], ["", 0, "", 0]);
    }
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1));
    await context.close();
  }
  assert.deepEqual(errors, []);
  writeFileSync(evidenceDir + "/journey-summary.json", JSON.stringify({ stagesSaved: mutations.filter(mutation => mutation.data.externalCalibration).map(mutation => mutation.data.externalCalibration.stage), uploadRequests: uploads.length, actualTypes: calibrations.map(item => item.calibrationType) }, null, 2));
  console.log("Sistu calibration kinds, eight explicit stages, source preservation, nullable actual totals, file-first immutable evidence, dedup/retry, group costs, and keyboard/mobile journeys passed.");
} finally { await browser?.close(); server?.kill(); mock.closeAllConnections(); mock.close(); }

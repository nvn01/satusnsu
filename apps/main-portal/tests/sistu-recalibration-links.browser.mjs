import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { cpSync, existsSync, mkdirSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";
import { futurePlanId, groupPlanId, inventoryAssets, massaLab, originalPlans, panjangLab, singlePlanId } from "./fixtures/sistu-recalibration-links.mjs";

if (process.env.GITHUB_ACTIONS !== "true") throw new Error("Use the compiled GitHub Actions build only.");
const appURL = "http://127.0.0.1:3403", apiURL = "http://127.0.0.1:8080", evidence = "sistu-recalibration-links-browser-evidence";
const mutations = [], errors = [], requests = [];
let records = structuredClone(originalPlans);
let histories = new Map(records.map(record => [record.id, [{ revision: record.revision, reason: "Impor fixture sumber", data: structuredClone(record.data), recordedAt: record.recordedAt }]]));
const mock = createServer((request, response) => {
  const url = new URL(request.url, apiURL), path = url.pathname.replace(/^\/main-portal/, ""), lab = url.searchParams.get("lab") || massaLab.id;
  requests.push({ method: request.method, path, query: Object.fromEntries(url.searchParams) });
  const send = (body, status = 200) => { response.writeHead(status, { "Content-Type": "application/json", "Cache-Control": "no-store" }); response.end(JSON.stringify(body)); };
  if (path === "/api/auth/me") return send({ username: "ci-sistu-links", displayName: "Akun uji PIC Massa", jobTitle: "PIC laboratorium", role: "laboratory_manager", profile: "lab", laboratories: [massaLab, panjangLab], sessionExpiresAt: "2099-12-31T00:00:00Z" });
  if (path === "/api/sistu") return send({ laboratories: [massaLab, panjangLab], assets: inventoryAssets.filter(asset => asset.laboratoryId === lab), documents: [] });
  if (path === "/api/sistu/summary") return send({ laboratories: [massaLab, panjangLab], labs: [], years: [2026, 2027], schedule: [], environment: [], year: 2026, subscopes: { options: [] } });
  if (path === "/api/sistu/maintenance") return send({ items: records.filter(record => record.laboratoryId === lab && record.kind === url.searchParams.get("kind")), assets: inventoryAssets.filter(asset => asset.laboratoryId === lab), notes: ["Fixture CI untuk tautan eksplisit; bukan rekaman produksi."] });
  if (path.startsWith("/api/sistu/maintenance/")) {
    const id = path.split("/").at(-1), current = records.find(record => record.id === id);
    if (!current) return send({ error: "Rekaman tidak tersedia." }, 404);
    if (request.method === "PUT") {
      let content = "";
      request.setEncoding("utf8"); request.on("data", chunk => { content += chunk; });
      request.on("end", () => {
        const body = JSON.parse(content); mutations.push({ id, ...body });
        const next = { ...current, revision: current.revision + 1, data: body.data };
        records = records.map(record => record.id === id ? next : record);
        histories.get(id).push({ revision: next.revision, reason: body.reason, data: structuredClone(next.data), recordedAt: "2026-11-24T01:00:00Z" });
        send(next);
      });
      return;
    }
    return send({ item: current, history: histories.get(id) });
  }
  if (path.startsWith("/api/sistu/assets/")) {
    const asset = inventoryAssets.find(asset => asset.id === path.split("/").at(-1));
    if (!asset || asset.laboratoryId !== lab) return send({ error: "Alat tidak tersedia." }, 404);
    return send({ item: asset, calibrations: [], documents: [], history: [], canEdit: true,
      relatedPlans: records.filter(record => record.data.state !== "ARCHIVED" && (record.data.assetId === asset.id || record.data.recalibration?.members?.some(member => member.assetId === asset.id))) });
  }
  return send({});
});
const sourceFields = data => ({ ...data, assetId: "", costRupiah: null, recalibration: data.recalibration && { ...data.recalibration, ...(data.recalibration.members ? { members: data.recalibration.members.map(member => { const literal = { ...member }; delete literal.assetId; return literal; }) } : {}) } });
async function paste(field, text) {
  await field.focus(); await field.press("ControlOrMeta+A");
  await field.evaluate((node, value) => { const data = new DataTransfer(); data.setData("text", value); node.dispatchEvent(new ClipboardEvent("paste", { clipboardData: data, bubbles: true, cancelable: true })); }, text);
}
let server, browser;
try {
  mkdirSync(evidence, { recursive: true });
  cpSync(".next/static", ".next/standalone/.next/static", { recursive: true });
  if (existsSync("public")) cpSync("public", ".next/standalone/public", { recursive: true });
  await new Promise((resolve, reject) => { mock.once("error", reject); mock.listen(8080, "127.0.0.1", resolve); });
  server = spawn(process.execPath, [".next/standalone/server.js"], { env: { ...process.env, PORT: "3403", HOSTNAME: "127.0.0.1", API_INTERNAL_URL: apiURL }, stdio: "inherit" });
  for (let i = 0; i < 100; i++) {
    if (await fetch(appURL + "/login").then(response => response.ok).catch(() => false)) break;
    if (i === 99 || server.exitCode !== null) throw new Error("Compiled portal did not start.");
    await pause(200);
  }
  browser = await chromium.launch({ headless: true });
  for (const width of [1440, 390]) {
    records = structuredClone(originalPlans);
    histories = new Map(records.map(record => [record.id, [{ revision: 1, reason: "Impor fixture sumber", data: structuredClone(record.data), recordedAt: record.recordedAt }]]));
    const context = await browser.newContext({ viewport: { width, height: width < 500 ? 844 : 1000 }, locale: "id-ID", isMobile: width < 500 });
    await context.addCookies([{ name: "satusnsu_main_session", value: "ci-sistu-fixture", url: appURL }]);
    const page = await context.newPage();
    page.on("pageerror", error => errors.push(error.message));
    async function openPlan(id) {
      await page.goto(appURL + "/sistu/equipment?" + new URLSearchParams({ lab: massaLab.id, view: "maintenance", kind: "RECALIBRATION_PLAN", plan: id }));
      await page.waitForURL(url => url.pathname === "/labs/snsu-massa/recalibration/" + id && !url.searchParams.has("lab") && !url.searchParams.has("plan"));
      await page.getByRole("heading", { level: 1, name: "Rekalibrasi", exact: true }).waitFor();
      await page.getByRole("button", { name: "Edit rencana", exact: true }).waitFor();
      assert.equal(await page.getByRole("dialog").count(), 0, "Opening a plan shows details before an explicit edit");
      await page.getByRole("button", { name: "Edit rencana", exact: true }).click();
      const dialog = page.getByRole("dialog", { name: "Edit rencana rekalibrasi", exact: true });
      await dialog.waitFor();
      assert.equal(await dialog.locator('[data-editor-intent="source"]').count(), 1);
      assert.equal(await dialog.locator("[data-external-calibration-stage]").count(), 0, "Source corrections do not render the process editor");
      assert.equal(await dialog.locator("[data-completion-action]").count(), 0, "Actual calibration completion starts only from the read-first plan details");
      const item = records.find(record => record.id === id);
      if (!item.data.recalibration?.members?.length) {
        const linked = inventoryAssets.find(asset => asset.id === item.data.assetId);
        assert.equal(await dialog.locator("[data-asset-link-editor]").getAttribute("open") !== null, !linked, "Only plans without an available linked asset expose the picker on entry");
      }
      await page.evaluate(() => document.fonts.ready);
      await assertSaveVisible(dialog);
      return dialog;
    }
    async function assertSaveVisible(dialog) {
      const geometry = await dialog.evaluate(node => {
        const form = node.querySelector("[data-editor-intent]");
        const body = form?.querySelector("[data-maintenance-scroll]");
        const footer = form?.querySelector("[data-maintenance-footer]");
        const reason = footer?.querySelector('input[aria-label^="Alasan "]');
        const controls = [...(form?.querySelectorAll("button") || [])].filter(button => /^(Batal|Simpan versi)$/.test(button.textContent.trim()));
        const rect = element => element.getBoundingClientRect().toJSON();
        return {
          dialog: rect(node),
          viewport: { top: 0, left: 0, right: innerWidth, bottom: innerHeight },
          scroll: body && rect(body),
          footer: footer && rect(footer),
          footerOutsideScroll: !!body && !!footer && !body.contains(footer),
          reason: reason && { rect: rect(reason), required: reason.required },
          buttons: controls.map(button => ({ name: button.textContent.trim(), inFooter: !!footer?.contains(button), rect: rect(button) })),
        };
      });
      assert.equal(geometry.footerOutsideScroll, true, "The maintenance footer stays outside the dedicated scroll body");
      assert.ok(geometry.scroll.bottom <= geometry.footer.top + 1, "The footer does not overlap the scrolling fields");
      assert.equal(geometry.buttons.length, 2, "Both cancel and save actions remain available");
      assert.equal(geometry.reason?.required, true, "The reason is required and stays in the footer");
      const inside = (rect, area) => rect.width > 0 && rect.height > 0 &&
        rect.top >= area.top - 1 && rect.left >= area.left - 1 && rect.bottom <= area.bottom + 1 && rect.right <= area.right + 1;
      const fullyVisible = rect => [geometry.dialog, geometry.footer, geometry.viewport].every(area => inside(rect, area));
      assert.ok(fullyVisible(geometry.reason.rect), "The reason input is fully visible: " + JSON.stringify(geometry));
      for (const button of geometry.buttons) {
        assert.ok(button.inFooter && fullyVisible(button.rect), button.name + " is fully inside the footer, dialog and viewport: " + JSON.stringify(geometry));
        assert.ok(geometry.reason.rect.bottom <= button.rect.top + 1 || (geometry.viewport.right > 700 && geometry.reason.rect.right <= button.rect.left + 1),
          "The reason input precedes without overlapping " + button.name);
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
      } finally {
        await body.evaluate((node, top) => node.scrollTo({ top, behavior: "instant" }), top);
      }
    }
    async function openAssetLinkEditor(dialog) {
      const disclosure = dialog.locator("[data-asset-link-editor]");
      if (await disclosure.getAttribute("open") === null) await disclosure.locator(":scope > summary").click();
      await disclosure.getByRole("combobox", { name: "Alat inventaris untuk jadwal", exact: true }).waitFor();
      return disclosure;
    }
    async function openHistoricalFields(dialog) {
      const fields = dialog.locator('[data-historical-plan-fields]');
      if (await fields.getAttribute("open") === null) await fields.locator(':scope > summary').click();
    }
    async function save(dialog, reason) {
      await dialog.getByLabel("Alasan pencatatan / koreksi", { exact: true }).fill(reason);
      await assertFooterWhileScrolling(dialog);
      const response = page.waitForResponse(response => response.request().method() === "PUT" && response.url().includes("/api/sistu/maintenance/"));
      await dialog.getByRole("button", { name: "Simpan versi", exact: true }).click();
      assert.equal((await response).status(), 200);
      await dialog.waitFor({ state: "hidden" });
      await page.getByText("Perubahan tersimpan pada rekaman ini.", { exact: true }).waitFor();
      return mutations.at(-1);
    }

    const single = await openPlan(singlePlanId);
    const linkEditor = await openAssetLinkEditor(single);
    const picker = linkEditor.getByRole("combobox", { name: "Alat inventaris untuk jadwal", exact: true });
    assert.equal(await picker.inputValue(), "");
    await linkEditor.getByText("Belum ditautkan ke alat inventaris.", { exact: true }).waitFor();
    await linkEditor.getByRole("searchbox", { name: "Cari alat inventaris untuk jadwal", exact: true }).fill("INV-SERIAL-001");
    assert.equal(await picker.locator("option").count(), 2);
    await picker.focus(); await page.keyboard.press("ArrowDown");
    await page.waitForFunction(id => document.querySelector('[aria-label="Alat inventaris terkait"] select')?.value === id, inventoryAssets[0].id);
    await openAssetLinkEditor(single);
    await linkEditor.locator("[data-selected-identity]").getByText(/INV-SERIAL-001/).waitFor();
    await linkEditor.locator("[data-source-identity]").getByText(/SOURCE-SERIAL-001/).waitFor();
    await linkEditor.getByText(/Tulisan identitas berbeda pada/).waitFor();
    const comparison = linkEditor.locator("[data-identity-comparison]");
    assert.equal(await comparison.getAttribute("open"), null, "Secondary comparisons start collapsed");
    await comparison.getByText("Bandingkan identitas", { exact: true }).focus();
    await page.keyboard.press("Enter");
    await comparison.getByText("VG-100", { exact: true }).waitFor();
    await comparison.getByText("Bandingkan identitas", { exact: true }).click();
    assert.equal(await comparison.getAttribute("open"), null);
    await linkEditor.locator(":scope > summary").click();
    assert.equal(await linkEditor.getAttribute("open"), null);
    const linkedSummary = single.getByRole("region", { name: "Rencana yang diperbarui", exact: true });
    await linkedSummary.evaluate(node => node.scrollIntoView({ block: "start" }));
    assert.equal(await linkedSummary.locator(":scope > p").filter({ hasText: /INV-SERIAL-001/ }).isVisible(), true, "The selected identity remains visible while its correction picker is collapsed");
    assert.equal(await linkedSummary.locator(":scope > p").filter({ hasText: /Penulisan .*sumber dan inventaris berbeda/ }).isVisible(), true, "The opening summary retains the mismatch warning while its correction picker is collapsed");
    await openHistoricalFields(single);
    const cost = single.getByLabel("Biaya rupiah · kosong bila belum diketahui", { exact: true });
    await cost.fill(""); await cost.pressSequentially("1234567", { delay: 20 });
    assert.equal(await cost.inputValue(), "1,234,567");
    await cost.evaluate(node => node.setSelectionRange(2, 2));
    await cost.pressSequentially("9");
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(resolve)));
    assert.equal(await cost.inputValue(), "19,234,567");
    assert.equal(await cost.evaluate(node => node.selectionStart), 2);
    await cost.press("Backspace");
    assert.equal(await cost.inputValue(), "1,234,567");
    await paste(cost, "Rp 1.234.567");
    assert.equal(await cost.inputValue(), "1,234,567");
    for (let repeat = 0; repeat < 3; repeat++) {
      await cost.press("End");
      await cost.pressSequentially("0");
      await cost.press("Backspace");
      await paste(cost, "1,234,567");
      assert.equal(await cost.inputValue(), "1,234,567", "A rapid edit followed by select-all paste replaces the full amount");
    }
    for (const invalid of ["1,5", "-10", "USD 10"]) {
      await paste(cost, invalid);
      assert.equal(await cost.getAttribute("aria-invalid"), "true");
      assert.equal(await cost.inputValue(), "1,234,567");
      await paste(cost, "1,234,567");
    }
    assert.ok(await single.evaluate(node => node.scrollWidth <= node.clientWidth + 1));
    await single.locator('[data-historical-plan-fields] > summary').click();
    await single.locator("[data-maintenance-scroll]").evaluate(node => { node.scrollTop = 0; });
    await assertSaveVisible(single);
    await page.screenshot({ path: evidence + "/single-linked-" + width + ".png", animations: "disabled" });
    const savedSingle = await save(single, "Tautkan secara eksplisit berdasarkan bukti inventaris");
    assert.equal(savedSingle.data.assetId, inventoryAssets[0].id);
    assert.equal(savedSingle.data.costRupiah, 1234567);
    assert.deepEqual(sourceFields(savedSingle.data), sourceFields(originalPlans[0].data));
    assert.ok(savedSingle.requestId);

    const group = await openPlan(groupPlanId);
    const memberJump = group.getByRole("button", { name: "Tinjau tautan anggota →", exact: true });
    const entry = await memberJump.evaluate(node => {
      const bounds = node.getBoundingClientRect(), dialog = node.closest("dialog"), body = node.closest("[data-maintenance-scroll]"), active = document.activeElement;
      return { rect: { top: bounds.top, bottom: bounds.bottom, left: bounds.left, right: bounds.right, width: bounds.width, height: bounds.height },
        viewport: { width: innerWidth, height: innerHeight }, scrollBodyTop: body.scrollTop, scrollBodyHeight: body.scrollHeight, scrollBodyClientHeight: body.clientHeight,
        focus: { tag: active?.tagName, text: active?.textContent?.slice(0, 200), label: active?.getAttribute("aria-label") },
        openDetails: Array.from(dialog.querySelectorAll("details[open] > summary")).map(summary => summary.textContent) };
    });
    writeFileSync(evidence + "/group-entry-" + width + ".json", JSON.stringify(entry, null, 2));
    await page.screenshot({ path: evidence + "/group-entry-" + width + ".png", animations: "disabled" });
    assert.ok(entry.rect.top >= 0 && entry.rect.bottom <= entry.viewport.height, "Grouped plan exposes its member task in the first viewport: " + JSON.stringify(entry));
    await memberJump.focus(); await page.keyboard.press("Enter");
    assert.equal(await group.getByRole("heading", { name: "Anggota jadwal gabungan (4)", exact: true }).evaluate(node => document.activeElement === node), true, "Member jump transfers keyboard focus to the section");
    assert.equal(await group.locator("[data-maintenance-asset-picker]").count(), 4);
    assert.equal(await group.getByRole("combobox", { name: "Alat inventaris untuk jadwal", exact: true }).count(), 0);
    for (let index = 1; index <= 4; index++) await group.getByRole("combobox", { name: "Alat inventaris untuk anggota " + index, exact: true }).selectOption(inventoryAssets[1].id);
    assert.equal(await group.locator("[data-identity-comparison][open]").count(), 0);
    assert.equal(await group.getByLabel("Nama pada sumber anggota", { exact: true }).first().isVisible(), false);
    const sourceDetails = group.getByText("Data sumber anggota", { exact: true }).first();
    await sourceDetails.focus(); await page.keyboard.press("Enter");
    assert.equal(await group.getByLabel("Nama pada sumber anggota", { exact: true }).first().inputValue(), originalPlans[1].data.recalibration.members[0].name);
    await sourceDetails.click();
    await group.getByLabel("Alasan pencatatan / koreksi", { exact: true }).fill("Periksa pemulihan validasi sumber anggota");
    for (const [label, invalidValue, originalValue] of [
      ["Nama pada sumber anggota", "", originalPlans[1].data.recalibration.members[0].name],
      ["Interval (tahun)", "101", String(originalPlans[1].data.recalibration.members[0].intervalYears || "")],
    ]) {
      await sourceDetails.click();
      const input = group.getByLabel(label, { exact: true }).first();
      await input.fill(invalidValue);
      await sourceDetails.click();
      const beforeInvalid = mutations.length;
      await group.getByRole("button", { name: "Simpan versi", exact: true }).click();
      assert.equal(mutations.length, beforeInvalid, "Invalid source input cannot create a revision");
      assert.equal(await input.evaluate(node => node.closest("details").open), true, "Invalid hidden source input reopens its disclosure");
      assert.equal(await input.evaluate(node => document.activeElement === node), true, "Focus reaches the invalid source input");
      await input.fill(originalValue);
      await sourceDetails.click();
    }
    await group.getByText("Pilih alat inventaris untuk setiap baris sumber. Jadwal dan biaya tetap satu rekaman untuk kelompok ini.", { exact: true }).waitFor();
    assert.ok(await group.evaluate(node => node.scrollWidth <= node.clientWidth + 1));
    await group.locator("[data-maintenance-scroll]").evaluate(node => { node.scrollTop = 0; });
    await assertSaveVisible(group);
    await page.screenshot({ path: evidence + "/group-plan-" + width + ".png", animations: "disabled" });
    await group.getByRole("heading", { name: "Anggota jadwal gabungan (4)", exact: true }).evaluate(node => node.scrollIntoView({ block: "start" }));
    await page.screenshot({ path: evidence + "/group-member-" + width + ".png", animations: "disabled" });
    await assertFooterWhileScrolling(group);
    await page.screenshot({ path: evidence + "/group-footer-" + width + ".png", animations: "disabled" });
    const savedGroup = await save(group, "Tautkan empat fungsi sumber pada alat inventaris yang dipilih");
    assert.equal(savedGroup.data.assetId, "");
    assert.deepEqual(savedGroup.data.recalibration.members.map(member => member.assetId), Array(4).fill(inventoryAssets[1].id));
    assert.deepEqual(sourceFields(savedGroup.data), sourceFields(originalPlans[1].data));
    assert.equal(savedGroup.data.costRupiah, 1234567);

    await page.goto(appURL + "/sistu/equipment?" + new URLSearchParams({ lab: massaLab.id, asset: inventoryAssets[1].id, tab: "calibration" }));
    await page.waitForURL(url => url.pathname === "/labs/snsu-massa/equipment/" + inventoryAssets[1].id + "/calibration" && !url.searchParams.has("lab") && !url.searchParams.has("asset") && !url.searchParams.has("tab"));
    const related = page.getByRole("region", { name: "Rencana rekalibrasi terkait", exact: true });
    await related.getByRole("link", { name: "Molbloc-L gabungan", exact: true }).waitFor();
    assert.equal(await related.getByRole("link").count(), 2, "Repeated member mappings stay one plan; a separate annual plan stays separate");
    const relatedURLs = await related.getByRole("link").evaluateAll(links => links.map(link => link.href));
    for (const id of [groupPlanId, futurePlanId]) assert.equal(relatedURLs.filter(href => new URL(href).pathname === "/labs/snsu-massa/recalibration/" + id).length, 1);
    const reverse = related.getByRole("link", { name: "Molbloc-L gabungan", exact: true });
    const reverseURL = new URL(await reverse.getAttribute("href"), appURL);
    assert.equal(reverseURL.pathname, "/labs/snsu-massa/recalibration/" + groupPlanId);
    assert.equal(reverseURL.searchParams.has("lab"), false, "The granted laboratory is encoded in the canonical path");
    assert.equal(reverseURL.searchParams.has("plan"), false);
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1));
    await page.screenshot({ path: evidence + "/asset-related-plans-" + width + ".png", fullPage: true, animations: "disabled" });
    await reverse.focus(); await page.keyboard.press("Enter");
    await page.waitForURL(url => url.pathname === "/labs/snsu-massa/recalibration/" + groupPlanId && !url.searchParams.has("plan") && !url.searchParams.has("lab"));
    await page.getByRole("button", { name: "Edit rencana", exact: true }).waitFor();
    assert.equal(await page.getByRole("dialog").count(), 0, "A reverse link opens the same read-first plan details");
    await page.getByRole("button", { name: "Edit rencana", exact: true }).click();
    const reopened = page.getByRole("dialog", { name: "Edit rencana rekalibrasi", exact: true });
    await reopened.getByRole("combobox", { name: "Alat inventaris untuk anggota 1", exact: true }).waitFor();
    assert.equal(await reopened.getByRole("combobox", { name: "Alat inventaris untuk anggota 1", exact: true }).inputValue(), inventoryAssets[1].id);
    await page.keyboard.press("Escape"); await reopened.waitFor({ state: "hidden" });

    let maximum = await openPlan(singlePlanId);
    await openHistoricalFields(maximum);
    let maximumCost = maximum.getByLabel("Biaya rupiah · kosong bila belum diketahui", { exact: true });
    await paste(maximumCost, "1,000,000,000,000,000");
    assert.equal(await maximumCost.inputValue(), "1,000,000,000,000,000");
    assert.equal((await save(maximum, "Nominal maksimal dicatat utuh")).data.costRupiah, 1000000000000000);
    maximum = await openPlan(singlePlanId);
    await openHistoricalFields(maximum);
    maximumCost = maximum.getByLabel("Biaya rupiah · kosong bila belum diketahui", { exact: true });
    await paste(maximumCost, "1,000,000,000,000,001");
    assert.equal(await maximumCost.getAttribute("aria-invalid"), "true");
    await maximum.getByLabel("Alasan pencatatan / koreksi", { exact: true }).fill("Nominal melebihi batas harus ditolak");
    const beforeInvalid = mutations.length;
    await maximum.getByRole("button", { name: "Simpan versi", exact: true }).click();
    assert.equal(mutations.length, beforeInvalid);
    await paste(maximumCost, "0");
    assert.equal(await maximumCost.inputValue(), "0");
    assert.equal((await save(maximum, "Nol dicatat secara eksplisit")).data.costRupiah, 0);
    const unknown = await openPlan(singlePlanId);
    await openHistoricalFields(unknown);
    await unknown.getByLabel("Biaya rupiah · kosong bila belum diketahui", { exact: true }).fill("");
    assert.equal((await save(unknown, "Biaya belum diketahui")).data.costRupiah, null);
    const clear = await openPlan(singlePlanId);
    const clearLinkEditor = await openAssetLinkEditor(clear);
    await clearLinkEditor.getByRole("combobox", { name: "Alat inventaris untuk jadwal", exact: true }).selectOption("");
    assert.equal((await save(clear, "Kosongkan tautan secara eksplisit")).data.assetId, "");
    await context.close();
  }
  assert.equal(requests.some(request => request.method === "POST" && /assets|calibration/.test(request.path)), false, "Linking plans cannot create assets or calibration evidence");
  assert.deepEqual(errors, []);
  writeFileSync(evidence + "/mutation-summary.json", JSON.stringify(mutations.map(({ id, data, reason }) => ({ id, assetId: data.assetId, memberAssetIds: data.recalibration?.members?.map(member => member.assetId || ""), costRupiah: data.costRupiah, reason })), null, 2));
  console.log("Sistu explicit single/group asset links, literal source preservation, annual reverse links, keyboard/mobile forms and formatted rupiah payloads passed.");
} finally {
  await browser?.close(); server?.kill(); mock.close();
}

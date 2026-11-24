import assert from "node:assert/strict";
import { serviceTimingResult, timingKinds } from "./fixtures/service-timing.mjs";

const count = value => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });

export async function assertTimingCards(page, query = {}, resolve = serviceTimingResult, existingWidgets = 2) {
  await page.waitForFunction(existing => document.querySelectorAll("article[data-chart]").length === existing + 3 && document.querySelectorAll("[data-insight-widget]").length === existing, existingWidgets);
  assert.equal(await page.locator("article[data-chart]").count(), existingWidgets + 3, "Three timing cards are appended to the existing profile widgets");
  assert.equal(await page.locator("[data-insight-widget]").count(), existingWidgets, "Existing monitoring/executor widgets keep their own structure");
  for (const timing of timingKinds) {
    const card = page.locator(`[data-chart="timing-${timing}"]`);
    await card.scrollIntoViewIfNeeded();
    const data = resolve({ year: "2026", ...query, timing });
    const expected = data.serviceTimingReview;
    await page.waitForFunction(({ timing, expected }) => {
      const note = document.querySelector(`[data-service-timing-review="${timing}"]`);
      return note && ["requests", "valid", "missing", "invalid"].every(key => note.getAttribute("data-timing-" + key) === String(expected[key]));
    }, { timing, expected });
    const note = card.locator(`[data-service-timing-review="${timing}"]`);
    assert.equal(await note.isVisible(), true);
    const text = await note.innerText();
    assert.ok(text.includes(`${count(expected.valid)} dari ${count(expected.requests)} order`), text);
    assert.ok(text.includes(`${count(expected.missing)} belum lengkap`), text);
    assert.ok(text.includes(`${count(expected.invalid)} perlu diperiksa`), text);
    assert.match(text, timing === "measurement" ? /pendaftaran/i : /pengesahan/i);
    assert.match(text, /hari kalender/i);
    assert.equal(await card.getByRole("alert").count(), 0);
    const footer = card.getByRole("link", { name: /^Lihat data/ });
    assert.equal(await footer.locator("svg").count(), 2);
    assert.equal(await footer.evaluate(node => getComputedStyle(node).justifyContent), "center");
    assert.equal(await card.locator("h3").evaluate(node => getComputedStyle(node).fontSize), "16px");
    const href = new URL(await footer.getAttribute("href"), page.url());
    assert.equal(href.searchParams.get("chart"), "timing-" + timing);
    assert.equal(href.searchParams.has("explore"), false, "Executor/event selections do not enter unrelated timing drilldowns");
    if (timing === "target" && expected.valid) {
      const preview = card.locator('[class*="progressPreview"] > p');
      assert.equal((await preview.innerText()).replace(/\s+/g, " ").trim(), `${count(expected.within)} dari ${count(expected.valid)} order`);
      assert.equal((await preview.innerText()).includes("sertifikat"), false, "Canonical order totals cannot be labeled certificates");
      assert.match(text, /bukan SLA resmi/);
      assert.ok(expected.valid < expected.requests || expected.missing + expected.invalid === 0);
    }
    if (expected.requests && !expected.valid) {
      await card.getByText("Belum ada pasangan tanggal valid yang dapat ditampilkan.", { exact: true }).waitFor();
      assert.equal(await card.locator('[class*="progressPreview"]').count(), 0, "Unknown timing coverage must not produce a zero-percent target result");
    }
  }
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1));
  await page.evaluate(() => window.scrollTo(0, 0));
}

import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";
import { REQUEST_OUTCOME_CHART, legacyRequestOutcomePath } from "../src/lib/request-outcomes.ts";
import { analysisDetailPath, analysisSource } from "../src/lib/analysis-pages.ts";
import { buildInsightCatalogue, searchInsights } from "../src/lib/insight-search.ts";
const source = readFileSync(new URL("../src/lib/executive-pages.ts", import.meta.url), "utf8").replace('from "./analysis-pages.ts"', `from ${JSON.stringify(new URL("../src/lib/analysis-pages.ts", import.meta.url).href)}`);
const { pagesForProfile, laboratoriesFor } = await import("data:text/javascript;base64," + Buffer.from(stripTypeScriptTypes(source)).toString("base64"));

test("MRB, TK and deputy have one dedicated outcome page and retain Operations charts", () => {
  for (const [profile, scope] of [["mrb", "mrb"], ["tk", "tk"], ["deputy", ""], ["deputy", "mrb"], ["deputy", "tk"]]) {
    const pages = pagesForProfile(profile, scope);
    const outcomePages = pages.filter(page => page.charts.some(chart => chart.id === REQUEST_OUTCOME_CHART));
    assert.equal(outcomePages.length, 1);
    assert.equal(outcomePages[0].slug, "rejections");
    assert.equal(outcomePages[0].section, "services");
    const operations = pages.find(page => page.slug === "operations");
    assert.ok(operations.charts.length >= 5);
    assert.ok(!operations.charts.some(chart => chart.id === REQUEST_OUTCOME_CHART));
    const field = laboratoriesFor(scope)[0].field;
    const href = new URL(analysisDetailPath(outcomePages[0], outcomePages[0].charts[0], field, "2025"), "https://portal.test");
    assert.equal(href.pathname, "/services/rejections");
    assert.equal(href.searchParams.get("lab"), field);
    assert.equal(href.searchParams.get("year"), "2025");
    assert.equal(href.searchParams.get("directorate"), profile === "mrb" ? null : scope);
    assert.equal(analysisSource(outcomePages[0].charts[0]).directorate, scope);
    for (const query of ["penolakan", "pembatalan", "rejected calibration", "cancellation reason"]) {
      const matches = searchInsights(buildInsightCatalogue(pages), query, laboratoriesFor(scope));
      assert.ok(matches.slice(0, 3).some(match => new URL(match.href, "https://portal.test").pathname === "/services/rejections"), `${profile}/${scope}: ${query}`);
    }
  }
});

test("legacy Operations links preserve the complete query and never redirect unrelated charts", () => {
  const original = { chart: REQUEST_OUTCOME_CHART, directorate: "tk", lab: "waktu&frekuensi", year: "2022", form: "reasons", explore: '{"search":"source note"}', extra: ["first", "second"] };
  const href = new URL(legacyRequestOutcomePath("services", "operations", original), "https://portal.test");
  assert.equal(href.pathname, "/services/rejections");
  for (const [key, value] of Object.entries(original)) assert.deepEqual(href.searchParams.getAll(key), Array.isArray(value) ? value : [value]);
  assert.equal(legacyRequestOutcomePath("services", "operations", { chart: "services-requests-Bidang-count-" }), undefined);
  assert.equal(legacyRequestOutcomePath("services", "rejections", original), undefined);
  assert.equal(legacyRequestOutcomePath("scientific", "operations", original), undefined);
});

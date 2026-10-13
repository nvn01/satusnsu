import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";
import { buildInsightCatalogue, normalizeInsightQuery, searchInsights } from "../src/lib/insight-search.ts";

const source = readFileSync(new URL("../src/lib/executive-pages.ts", import.meta.url), "utf8").replace('from "./analysis-pages"', `from ${JSON.stringify(new URL("../src/lib/analysis-pages.ts", import.meta.url).href)}`);
const { pagesForProfile, laboratoriesFor } = await import("data:text/javascript;base64," + Buffer.from(stripTypeScriptTypes(source)).toString("base64"));
const pages = pagesForProfile("mrb");
const catalogue = buildInsightCatalogue(pages);
const labs = laboratoriesFor("mrb");
const search = query => searchInsights(catalogue, query, labs);

test("ordinary questions, English synonyms and swapped-letter typos find the intended insight", () => {
  for (const [query, id] of [
    ["saya mau tahu alat yang telat", "delays-Bidang"],
    ["target yang diundur alasannya apa", "postponed-Alasan"],
    ["pendidikan karyawan", "mrb-education"],
    ["jabatan pegawai", "mrb-positions"],
    ["how many employees do we have", "mrb-personnel"],
    ["sertifkiat menurut tahun", "history-year-issued"],
    ["PNBP target dan realisasi", "mrb-pnbp"],
    ["keluhan pelanggan", "survey-topics"],
    ["revisi sertifikat menurut lab", "validated-revisi-lab"],
    ["skor kepuasan tiap pertanyaan", "survey-scores-p19"],
  ]) assert.ok(search(query).slice(0, 3).some(result => result.insight.chart.id === id), `${query}: ${search(query).slice(0,3).map(result => result.insight.chart.id).join(", ")}`);
  assert.ok(search("order belum selesai").slice(0, 5).some(result => result.insight.chart.source.metric === "queue"));
});

test("catalogue comes from actual allowed chart routes and keeps distinct cohorts", () => {
  assert.ok(catalogue.length > 75);
  assert.equal(new Set(catalogue.map(item => item.key)).size, catalogue.length);
  assert.ok(!catalogue.some(item => item.chart.id === "customer-province-map"));
  assert.ok(!catalogue.some(item => ["mrb-cmc-profile", "sparta-target", "delays-Lama Keterlambatan", "deadlines-Arah Perubahan"].includes(item.chart.id)));
  for (const item of catalogue) {
    const match = search(item.title).find(result => result.insight.key === item.key);
    assert.ok(match, item.title);
    const url = new URL(match.href, "https://example.test");
    const page = pages.find(page => url.pathname === `/${page.section}/${page.slug}`);
    assert.ok(page.charts.some(chart => chart.id === url.searchParams.get("chart")));
  }
  assert.ok(catalogue.some(item => item.chart.source.view === "validated" && item.chart.source.kind === "revisi"));
  assert.ok(catalogue.some(item => item.chart.source.view === "activities" && item.chart.source.kind === "revisi"));
});

test("matching a year and laboratory carries supported filters to the destination", () => {
  const results = search("antrean Massa 2025");
  assert.ok(results.length > 0);
  for (const result of results) {
    const url = new URL(result.href, "https://example.test");
    assert.equal(url.searchParams.get("year"), "2025");
    assert.equal(url.searchParams.get("lab"), "massa");
    assert.ok(result.context.includes("2025") && result.context.includes("Massa"));
  }
  assert.ok(!search("sertifikat 2025").some(result => result.insight.chart.id === "sparta-months"));
  assert.ok(search("sertifikat 2025 2026").every(result => new URL(result.href, "https://example.test").searchParams.get("year") === "0"));
  assert.equal(search("sertifikat 2099").length, 0);
});

test("TK and deputy results only link to charts their profile actually exposes", () => {
  for (const profile of ["tk", "deputy"]) {
    const allowed = pagesForProfile(profile);
    const entries = buildInsightCatalogue(allowed);
    const result = searchInsights(entries, "tagihan suhu", laboratoriesFor(profile === "tk" ? "tk" : ""));
    assert.ok(result.length > 0);
    assert.ok(entries.every(item => !["mrb", "mrq", "validated", "delays"].includes(item.chart.source.view)));
    assert.equal(searchInsights(entries, "jabatan pegawai", laboratoriesFor("tk")).length, 0);
    for (const item of result) {
      const url = new URL(item.href, "https://example.test");
      assert.equal(url.searchParams.get("directorate"), profile === "tk" ? "tk" : "");
      assert.equal(url.searchParams.get("lab"), "suhu");
      assert.ok(allowed.some(page => url.pathname === `/${page.section}/${page.slug}` && page.charts.some(chart => chart.id === url.searchParams.get("chart"))));
    }
  }
});

test("empty/reset, category filter, unknown phrases and query bounds behave predictably", () => {
  assert.equal(search("").length, catalogue.length);
  assert.equal(search("qzxwvv").length, 0);
  assert.equal(search("saya ingin tahu").length, 0);
  assert.ok(searchInsights(catalogue, "", labs, "financial").every(item => item.insight.section === "financial"));
  assert.deepEqual(search("sertifikat ".repeat(100)), search(("sertifikat ".repeat(100)).slice(0, 240)));
  assert.equal(normalizeInsightQuery("  SERTÍFIKAT—MASSA! "), "sertifikat massa");
});

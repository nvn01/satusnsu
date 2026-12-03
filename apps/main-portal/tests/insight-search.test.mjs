import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";
import { buildInsightCatalogue, normalizeInsightQuery, searchInsights } from "../src/lib/insight-search.ts";

const source = readFileSync(new URL("../src/lib/executive-pages.ts", import.meta.url), "utf8").replace('from "./analysis-pages.ts"', `from ${JSON.stringify(new URL("../src/lib/analysis-pages.ts", import.meta.url).href)}`);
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

test("meaningful title words stay discoverable at every prefix across all profiles", () => {
  const filler = new Set("dengan untuk dari pada sampai menurut setiap terhadap secara antara dalam terkait yang data".split(" "));
  for (const profile of ["mrb", "tk", "deputy"]) {
    const entries = buildInsightCatalogue(pagesForProfile(profile));
    for (const insight of entries) {
      const titleWords = new Set(normalizeInsightQuery(insight.title).split(" ").filter(word => /^[a-z]{4,}$/.test(word) && !filler.has(word)));
      for (const word of titleWords) {
        // No lab/year extraction: check title matching for the whole catalogue.
        for (let length = 3; length <= word.length; length++) {
          const prefix = word.slice(0, length);
          assert.ok(searchInsights(entries, prefix, []).some(result => result.insight.key === insight.key), `${profile}: ${prefix} must retain ${insight.title}`);
        }
      }
    }
  }
});

test("Indonesian and English synonym prefixes retain their intended insights", () => {
  for (const [word, id] of [
    ["pengunduran", "postponed-Bidang"], ["dimundurkan", "postponed-Bidang"], ["penundaan", "postponed-Bidang"],
    ["karyawan", "mrb-personnel"], ["employees", "mrb-personnel"], ["personnel", "mrb-personnel"],
    ["lulusan", "mrb-education"], ["sarjana", "mrb-education"], ["fungsional", "mrb-positions"],
    ["kompetensi", "mrb-training"], ["keterlambatan", "delays-Bidang"], ["certificate", "history-year-issued"],
    ["permintaan", "services-requests-Bidang-count-"], ["pendaftaran", "services-requests-Bidang-count-"],
    ["customers", "sparta-customers"], ["anggaran", "mrb-budget"], ["penerimaan", "mrb-pnbp"],
    ["publikasi", "mrb-papers"], ["pemeliharaan", "mrb-maintenance"],
    ["kepuasan", "survey-scores-p19"], ["satisfaction", "survey-scores-p19"],
  ]) {
    for (let length = 3; length <= word.length; length++) {
      const prefix = word.slice(0, length);
      assert.ok(search(prefix).some(result => result.insight.chart.id === id), `${prefix} must retain ${id}`);
    }
  }
});

test("partial words combine with everyday queries, categories and supported lab/year filters", () => {
  for (const query of ["pengun", "target pengun", "alasan pengun", "saya mau tahu pengun", "karyaw pendidikan", "skor kepua", "employ education", "sertifkiat"]) {
    assert.ok(search(query).length, query);
  }
  const postponed = searchInsights(catalogue, "pengun", labs, "services");
  assert.ok(postponed.some(result => result.insight.chart.id === "postponed-Pelaksana tercatat pada alat"));
  assert.ok(postponed.every(result => result.insight.section === "services"));
  assert.equal(searchInsights(catalogue, "pengun", labs, "qms").length, 0);
  const filtered = search("pengun Massa 2025");
  assert.ok(filtered.length);
  for (const result of filtered) {
    const url = new URL(result.href, "https://example.test");
    assert.equal(url.searchParams.get("lab"), "massa");
    assert.equal(url.searchParams.get("year"), "2025");
  }
  assert.equal(search("qxzv pengun qxzr").length, 0);
  assert.ok(search("per").some(result => result.insight.chart.source.metric === "ilc"));
  assert.ok(search("top").some(result => result.insight.chart.id === "mrb-development-lab"));
  assert.ok(search("karya").some(result => result.insight.chart.id === "mrb-personnel"));
  assert.ok(search("fungsionla").slice(0, 3).some(result => result.insight.chart.id === "mrb-positions"));
  assert.equal(search("saya ingin tahu").length, 0);
  assert.equal(search("yang").length, 0);
});

test("catalogue comes from actual allowed chart routes and keeps distinct cohorts", () => {
  assert.ok(catalogue.length > 75);
  assert.equal(new Set(catalogue.map(item => item.key)).size, catalogue.length);
  assert.ok(!catalogue.some(item => item.chart.id === "customer-province-map"));
  assert.ok(!catalogue.some(item => ["mrb-cmc-profile", "sparta-target", "deadlines-Arah Perubahan"].includes(item.chart.id)));
  for (const group of ["Bidang", "Lama Keterlambatan", "Bulan"]) assert.ok(catalogue.some(item => item.chart.source.view === "delays" && item.chart.group === group));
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
    assert.ok(entries.every(item => !["mrq", "validated"].includes(item.chart.source.view)));
    assert.ok(entries.filter(item => item.chart.source.view === "delays").every(item => item.page.slug === "turnaround-time" && item.chart.source.directorate === (profile === "tk" ? "tk" : "")));
    const reporting = entries.filter(item => item.chart.source.view === "mrb");
    assert.deepEqual(reporting.map(item => item.chart.source.metric).sort(), ["pnbp", "pnbp-monthly", "pnbp-quarterly"]);
    assert.ok(reporting.every(item => item.section === "financial" && item.page.slug === "pnbp"));
    const financial = searchInsights(entries, "PNBP", laboratoriesFor(profile === "tk" ? "tk" : ""), "financial");
    assert.equal(financial.length, 3);
    for (const item of financial) {
      const url = new URL(item.href, "https://example.test");
      assert.equal(url.pathname, "/financial/pnbp");
      assert.equal(url.searchParams.get("directorate"), profile === "tk" ? "tk" : "");
      assert.equal(url.searchParams.get("chart"), item.insight.chart.id);
      assert.equal(url.searchParams.has("lab"), false);
      assert.match(item.insight.description, /PNBP/);
    }
    assert.equal(searchInsights(entries, "PNBP suhu", laboratoriesFor(profile === "tk" ? "tk" : ""), "financial").length, 0, "A reporting total cannot become an unsupported laboratory filter");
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

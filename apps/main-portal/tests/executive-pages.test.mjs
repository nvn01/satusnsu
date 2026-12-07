import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";
import { analysisSource, analysisDetailPath } from "../src/lib/analysis-pages.ts";
const source = readFileSync(new URL("../src/lib/executive-pages.ts", import.meta.url), "utf8").replace('from "./analysis-pages.ts"', `from ${JSON.stringify(new URL("../src/lib/analysis-pages.ts", import.meta.url).href)}`);
const { pagesForProfile, visiblePagesForProfile, laboratoriesFor, navigationForProfile } = await import("data:text/javascript;base64," + Buffer.from(stripTypeScriptTypes(source)).toString("base64"));

test("V2 Massa monitoring never enters the certificate population charts", () => {
  for (const profile of ["mrb", "tk", "deputy"]) {
    for (const page of pagesForProfile(profile).filter(page => page.slug.includes("certificate"))) {
      assert.equal(page.charts.some(chart => chart.source.metric === "service-standards"), false);
    }
  }
});

test("executive catalogues expose scoped reported PNBP to TK and deputy without MRB-only management data", () => {
  for (const profile of ["deputy", "tk"]) {
    const scope = profile === "tk" ? "tk" : "";
    const pages = pagesForProfile(profile);
    for (const page of pages) for (const chart of page.charts) {
      assert.ok(!["mrb", "mrq"].includes(chart.source.view) || page.section === "financial" && page.slug === "pnbp" && chart.source.view === "mrb");
      assert.equal(analysisSource(chart).directorate, scope);
    }
    assert.ok(navigationForProfile(profile).every(group => !["scientific", "qms"].includes(group.section)));
    assert.equal(navigationForProfile(profile).some(group => group.section === "financial"), true);
    assert.equal(pages.some(page => page.section === "financial" && page.slug === "pnbp"), true);
    assert.equal(navigationForProfile(profile).find(group => group.section === "reports").href, "/reports/", "Report composer must be reachable from the executive sidebar");
    const certificates = pages.find(page => page.slug === "certificates");
    assert.equal(certificates.charts[0].group, "Triwulan");
    assert.equal(certificates.charts[0].source.view, "history");
    assert.equal(certificates.charts[0].source.chartId, "history-quarters");
  }
  assert.equal(laboratoriesFor("tk").length, 5);
  assert.equal(laboratoriesFor("").length, 10);
  const page = pagesForProfile("deputy", "tk").find(page => page.labEntry);
  const link = analysisDetailPath(page, page.charts[0], "suhu");
  assert.ok(link.includes("directorate=tk"));
  assert.ok(link.includes("lab=suhu"));
});

test("source-backed late authorizations remain available in each executive timing scope", () => {
  for (const profile of ["mrb", "tk", "deputy"]) {
    const scope = profile === "deputy" ? "" : profile;
    const page = pagesForProfile(profile).find(page => page.slug === "turnaround-time");
    assert.ok(page);
    for (const group of ["Bidang", "Lama Keterlambatan", "Bulan"]) {
      const chart = page.charts.find(chart => chart.source.view === "delays" && chart.group === group);
      assert.ok(chart, `${profile} must expose source-based lateness by ${group}`);
      assert.equal(chart.labs, true);
      assert.equal(chart.years, true);
      assert.equal(analysisSource(chart, "", "2026").directorate, scope);
      assert.equal(analysisSource(chart, "", "2026").year, "2026");
      const href = new URL(analysisDetailPath(page, chart, "", "2026"), "https://data.satusnsu.site");
      assert.equal(href.searchParams.get("chart"), chart.id);
      assert.equal(href.searchParams.get("directorate"), profile === "mrb" ? null : scope);
    }
    assert.equal(page.charts.filter(chart => chart.source.metric === "service-stages").length, 11);
  }
});

test("customer composition uses scoped certificate records in every executive portfolio", () => {
  for (const profile of ["mrb", "tk", "deputy"]) {
    const page = pagesForProfile(profile).find(page => page.slug === (profile === "mrb" ? "customers" : "portfolio"));
    assert.ok(page.periodYears.includes("2026"));
    const chart = page.charts.find(chart => chart.id === "history-customer-relations");
    assert.ok(chart, `${profile} needs a certificate-cohort customer composition`);
    assert.equal(chart.source.view, "history");
    assert.equal(chart.source.chartType, "pie");
    assert.equal(chart.group, "Jenis Pelanggan");
    const source = analysisSource(chart, "", "2025");
    assert.equal(source.year, "2025");
    assert.equal(source.directorate, profile === "deputy" ? "" : profile);
    const href = new URL(analysisDetailPath(page, chart, "", "2025"), "https://data.satusnsu.site");
    assert.equal(href.searchParams.get("chart"), chart.id);
    assert.equal(href.searchParams.get("year"), "2025");
  }
});

test("lab PIC uses the same portal for CMC and reading service follow-up", () => {
  const pages = pagesForProfile("lab");
  assert.deepEqual(pages.map(page => [page.section, page.slug, page.charts.length]), [["sistu", "overview", 0], ["sistu", "personnel", 0], ["sistu", "equipment", 0], ["sistu", "recalibration", 0], ["sistu", "maintenance", 0], ["sistu", "insitu", 0], ["sistu", "environment", 0], ["sistu", "capabilities", 0], ["sistu", "quality", 0], ["sistu", "documents", 0], ["scientific", "cmc", 0], ["customers", "cmc-coverage", 0], ["services", "feedback-followup", 0], ["services", "manual-up", 0]]);
  assert.deepEqual(navigationForProfile("lab").map(group => group.href), [undefined, "/services/feedback-followup"]);
  assert.equal(navigationForProfile("lab",[{code:"SNSU-MASSA"}]).some(group=>group.href==="/services/manual-up"),false);
  assert.equal(navigationForProfile("lab",[{code:"SNSU-KIMIA"}]).some(group=>group.href==="/services/manual-up"),true);
  assert.deepEqual(pagesForProfile("deputy").filter(p => p.section === "sistu").map(p => p.slug), ["overview"]);
  assert.equal(navigationForProfile("deputy").find(g => g.section === "sistu").href, "/sistu/overview");
  for (const profile of ["mrb", "tk"]) {
    assert.equal(visiblePagesForProfile(profile).some(page => page.section === "sistu" || page.slug === "manual-up"), false);
    assert.equal(pagesForProfile(profile).some(page => page.section === "sistu"), true, "Authorized bookmarks remain available");
    assert.equal(navigationForProfile(profile).some(group => group.section === "sistu" || group.href === "/services/manual-up"), false);
  }
});

test("temporary service PIC has only the follow-up workspace", () => {
  assert.deepEqual(pagesForProfile("service").map(p => [p.section, p.slug]), [["services", "feedback-followup"]]);
  assert.deepEqual(navigationForProfile("service").map(g => g.href), ["/services/feedback-followup"]);
  for (const profile of ["mrb", "tk", "deputy"]) assert.ok(pagesForProfile(profile).some(p => p.slug === "feedback-followup"));
});

test("data admin has four operational menus without director or laboratory analytics", () => {
  assert.deepEqual(pagesForProfile("admin"), []);
  assert.deepEqual(navigationForProfile("admin").map(g => g.href), ["/admin-data", "/admin-data/imports", "/admin-data/issues", "/admin-data/system"]);
});

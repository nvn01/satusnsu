import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";
import { subscopePresentationViews, selectedSubscopeView, serviceSubscopeQuery, servicesSubscopeHref, serviceOrderSource, customerRelationTotals, serviceInsightMonths, serviceAnalysisContext, serviceFilterQuery, SERVICE_COMPARE_VALUE, serviceComparisonSource, serviceComparisonHref, serviceSubscopePage, serviceSubscopeSupported, withServiceContext } from "../src/lib/service-subscopes.ts";
import { analysisCohortContext } from "../src/lib/customer-type.ts";
import { directorAnalysisSource } from "../src/lib/director-period.ts";
import { serviceTimingOptions } from "../src/lib/service-timing.ts";
const pagesSource = readFileSync(new URL("../src/lib/executive-pages.ts", import.meta.url), "utf8").replace('from "./analysis-pages.ts"', `from ${JSON.stringify(new URL("../src/lib/analysis-pages.ts", import.meta.url).href)}`);
const { pagesForProfile } = await import("data:text/javascript;base64," + Buffer.from(stripTypeScriptTypes(pagesSource)).toString("base64"));

test("director Sistu recap excludes service views while operational recap remains combined", () => {
  assert.deepEqual(subscopePresentationViews("management").map(([key]) => key), ["capabilities", "support"]);
  assert.equal(selectedSubscopeView("management", "services"), "capabilities");
  assert.equal(selectedSubscopeView("services", "support"), "services");
  assert.deepEqual(subscopePresentationViews("combined").map(([key]) => key), ["services", "capabilities", "support"]);
  assert.equal(selectedSubscopeView("combined", "support"), "support");
});

test("primary service insight calendar retains separate years and missing observations", () => {
  const rows = [{ laboratoryId: "a", code: "gaya", name: "Gaya", year: 2025, month: 3, requests: 7, certificates: 3 }, { laboratoryId: "a", code: "gaya", name: "Gaya", year: 2026, month: 3, requests: 2, certificates: 0 }, { laboratoryId: "a", code: "torsi", name: "Torsi", year: 2026, month: 3, requests: 1, certificates: 1 }];
  assert.deepEqual(serviceInsightMonths(rows), [
    { year: 2025, requests: [null,null,7,null,null,null,null,null,null,null,null,null], certificates: [null,null,3,null,null,null,null,null,null,null,null,null] },
    { year: 2026, requests: [null,null,3,null,null,null,null,null,null,null,null,null], certificates: [null,null,1,null,null,null,null,null,null,null,null,null] },
  ]);
});

test("lab insight detail source retains scope and discards unsupported operational context", () => {
  const params = new URLSearchParams({ lab: "massa", year: "2026", subscope: "gaya-torsi", measurement: "torsi", document: "private" });
  assert.deepEqual(serviceAnalysisContext(params), { subscope: "gaya-torsi", measurement: "torsi" });
  params.delete("subscope"); params.delete("measurement");
  assert.deepEqual(serviceAnalysisContext(params), {});
});

test("lab selector resets stale subscope and pagination while retaining customer type and period", () => {
  const params = new URLSearchParams({ lab: "massa", year: "2025,2026", directorate: "mrb", subscope: "gaya-torsi", measurement: "torsi", customerType: "internal", p: "3", q: "stale", explore: "old", scopeview: "services" });
  const next = serviceFilterQuery(params, "lab", "panjang");
  assert.equal(next.get("lab"), "panjang");
  assert.equal(next.get("customerType"), "internal");
  assert.equal(next.get("year"), "2025,2026");
  assert.equal(next.get("directorate"), "mrb");
  for (const key of ["subscope", "measurement", "p", "q", "explore", "scopeview"]) assert.equal(next.has(key), false, key);
  assert.equal(serviceFilterQuery(next, "lab", "").has("lab"), false);
});

test("customer type is retained through service drilldowns without changing Sistu option counts", () => {
  const params = new URLSearchParams({ lab: "massa", year: "2026", customerType: "external", subscope: "gaya-torsi" });
  assert.deepEqual(serviceAnalysisContext(params), { subscope: "gaya-torsi", customerType: "external" });
  assert.equal(serviceOrderSource(params).customerType, "external");
  assert.equal(serviceSubscopeQuery(params).has("customerType"), false);
  assert.match(servicesSubscopeHref(params, [{ id: "a", code: "SNSU-MASSA", field: "massa" }]), /customerType=external/);
  params.delete("customerType");
  assert.equal(serviceOrderSource(params).customerType, undefined);
});

test("service scope request translates field codes through authorized laboratories and preserves canonical selection", () => {
  const labs = [{ id: "a", field: "massa", code: "lab-massa" }, { id: "b", field: "suhu", code: "lab-suhu" }];
  const params = new URLSearchParams({ lab: "massa", year: "2026", subscope: "gaya-torsi", measurement: "torsi", directorate: "mrb", document: "private" });
  assert.equal(serviceSubscopeQuery(params, labs).toString(), "lab=a&year=2026&directorate=mrb&subscope=gaya-torsi&measurement=torsi");
  params.set("lab", "unauthorized-lab");
  assert.equal(serviceSubscopeQuery(params, labs), null);
  const saved = new URLSearchParams({ lab: "a", year: "2025", subscope: "gaya-torsi", measurement: "torsi", scopeview: "services" });
  assert.equal(servicesSubscopeHref(saved, labs), "/services/laboratories?lab=massa&year=2025&directorate=&subscope=gaya-torsi&measurement=torsi");
});

test("internal external comparison keeps unknown rows in the disclosed denominator and aggregates counts", () => {
  const rows = [{ year: 2025, total: 10, external: 4, internal: 3, interlab: 1 }, { year: 2026, total: 20, external: 9, internal: 5, interlab: 2 }];
  assert.deepEqual(customerRelationTotals(rows, "2026"), { total: 20, external: 9, internal: 5, interlab: 2, unknown: 4 });
  assert.deepEqual(customerRelationTotals(rows, "0"), { total: 30, external: 13, internal: 8, interlab: 3, unknown: 6 });
  assert.deepEqual(customerRelationTotals(rows, "2025,2026"), { total: 30, external: 13, internal: 8, interlab: 3, unknown: 6 });
  assert.deepEqual(customerRelationTotals(rows, "2024"), { total: 0, external: 0, internal: 0, interlab: 0, unknown: 0 });
});

test("comparison is an explicit lab view and never a subscope sent to the source API", () => {
  const original = new URLSearchParams({ lab: "massa", subscope: "gaya-torsi", measurement: "torsi", chart: "history-year", customerType: "internal", year: "2025,2026" });
  const comparing = serviceFilterQuery(original, "subscope", SERVICE_COMPARE_VALUE);
  assert.equal(comparing.get("compare"), "subscopes");
  for (const key of ["subscope", "measurement", "chart"]) assert.equal(comparing.has(key), false);
  assert.equal(comparing.get("customerType"), "internal");
  assert.equal(comparing.get("year"), "2025,2026");
  assert.equal(serviceFilterQuery(comparing, "lab", "").has("compare"), false);
  assert.equal(serviceFilterQuery(comparing, "subscope", "tekanan").has("compare"), false);
  assert.equal(original.get("measurement"), "torsi");
});

test("comparison counts use the same all-service and authorization cohorts as their drilldowns", () => {
  const params = new URLSearchParams({ lab: "metkim", year: "2025,2026", customerType: "unknown", directorate: "tk", measurement: "old", document: "private" });
  const lab = { id: "kimia", code: "SNSU-KIMIA" };
  const requests = serviceComparisonSource(params, lab, "requests", "kimia");
  assert.deepEqual(requests, { view: "services", metric: "requests", field: "metkim", year: "0", years: "2025,2026", compareYears: "1", directorate: "tk", customerType: "unknown", subscope: "kimia", pageSize: "5", group: "Jenis Layanan" });
  assert.equal(requests.kind, undefined);
  assert.equal(requests.cohort, undefined);
  const certificates = serviceComparisonSource(params, lab, "certificates", "kimia");
  assert.equal(certificates.view, "history");
  assert.equal(certificates.metric, undefined);
  assert.equal(certificates.measurement, undefined);
  const href = new URL(serviceComparisonHref(params, lab, "certificates", "kimia"), "https://portal.invalid");
  assert.equal(href.searchParams.get("subscope"), "kimia");
  assert.equal(href.searchParams.get("customerType"), "unknown");
  assert.equal(href.searchParams.get("year"), "2025,2026");
  assert.equal(href.searchParams.get("chart"), "history-year");
  assert.equal(href.searchParams.has("document"), false);
});

test("subscope request drilldown preserves selected source period and canonical scope without operational identities", () => {
  const params = new URLSearchParams({ lab: "SNSU-MASSA", year: "2025,2026", directorate: "mrb", subscope: "gaya-torsi", measurement: "torsi", document: "private" });
  assert.deepEqual(serviceOrderSource(params), { view: "services", metric: "requests", kind: "kalibrasi", cohort: "registered", field: "massa", directorate: "mrb", year: "0", years: "2025,2026", compareYears: "1", subscope: "gaya-torsi", measurement: "torsi" });
  params.set("lab", "unresolved");
  assert.equal(serviceOrderSource(params), null);
  params.set("lab", "b97033e6-c44f-4b75-a055-6c4afc735134");
  assert.equal(serviceOrderSource(params), null);
  assert.equal(serviceOrderSource(params, { id: params.get("lab"), code: "SNSU-PANJANG" }).field, "panjang");
  params.delete("lab"); params.set("year", "0");
  assert.equal(serviceOrderSource(params).year, "0");
  assert.equal(serviceOrderSource(params).cohort, "registered");
});

test("shared scope controls follow source attribution for service and CMC pages", () => {
  for (const slug of ["laboratories", "turnaround-time", "certificate-issued", "certificates", "backlog-rate", "operations", "certificate-accuracy", "rejections"]) assert.equal(serviceSubscopePage("services", slug), true, slug);
  assert.equal(serviceSubscopePage("scientific", "cmc"), true);
  for (const [section, slug] of [["financial", "budget"], ["scientific", "recalibration"], ["services", "satisfaction-score"], ["customers", "cmc-coverage"]]) assert.equal(serviceSubscopePage(section, slug), false, slug);
  const context = { subscope: "gaya-torsi", measurement: "torsi", customerType: "internal" };
  for (const view of ["deadlines", "delays"]) {
    assert.equal(serviceSubscopeSupported({ view }), true);
    assert.deepEqual(analysisCohortContext({ view }, context), { subscope: "gaya-torsi", measurement: "torsi" });
  }
  assert.deepEqual(analysisCohortContext({ view: "services", metric: "service-stages" }, context), context);
  assert.deepEqual(analysisCohortContext({ view: "services", metric: "request-outcomes" }, context), context);
  assert.deepEqual(analysisCohortContext({ view: "validated", kind: "revisi" }, context), context);
  for (const metric of ["submissions", "inventory"]) assert.deepEqual(analysisCohortContext({ view: "cmc", metric }, context), { subscope: "gaya-torsi", measurement: "torsi" });
  for (const source of [{ view: "mrb", metric: "cmc-count" }, { view: "survey" }, { view: "validated", kind: "billing" }, { view: "activities", kind: "revisi" }, { view: "services", metric: "materials" }]) assert.equal(serviceSubscopeSupported(source), false);
});

test("TAT source, drilldown and return retain scope and selected years for all executive profiles", () => {
  const context = { subscope: "gaya-torsi", measurement: "torsi", document: "private" };
  for (const [profile, scope] of [["mrb", "mrb"], ["tk", "tk"], ["deputy", "mrb"]]) {
    const page = pagesForProfile(profile, scope).find(page => page.slug === "turnaround-time");
    const option = page.charts.find(chart => chart.preview === "postponement-register");
    const source = { ...directorAnalysisSource(option, "massa", "2025,2026"), ...analysisCohortContext(option.source, context) };
    assert.equal(source.year, "0");
    assert.equal(source.years, "2025,2026");
    assert.equal(source.subscope, "gaya-torsi");
    assert.equal(source.measurement, "torsi");
    assert.equal(source.document, undefined);
    const href = withServiceContext("/services/turnaround-time?year=2025%2C2026&lab=massa&chart=postponed-Bulan&explore=person-selection", context);
    const query = new URL(href, "https://portal.invalid").searchParams;
    for (const [key, value] of [["year", "2025,2026"], ["lab", "massa"], ["subscope", "gaya-torsi"], ["measurement", "torsi"], ["explore", "person-selection"]]) assert.equal(query.get(key), value);
    assert.equal(query.has("document"), false);
  }
});

test("timing cards remain in TAT for MRB, TK and deputy without adding cards to Certificates", () => {
  const context = { subscope: "gaya-torsi", measurement: "torsi", customerType: "internal" };
  for (const [profile, scope] of [["mrb", "mrb"], ["tk", "tk"], ["deputy", "mrb"]]) {
    const pages = pagesForProfile(profile, scope);
    const page = pages.find(page => page.slug === "turnaround-time");
    const options = page.charts.filter(chart => chart.source.metric === "service-timing");
    assert.deepEqual(options.map(chart => chart.id), serviceTimingOptions.map(chart => chart.id), profile);
    for (const option of options) {
      const source = { ...directorAnalysisSource(option, profile === "tk" ? "kelistrikan" : "massa", "2025,2026"), ...analysisCohortContext(option.source, context) };
      assert.equal(source.directorate, scope);
      assert.equal(source.year, "0");
      assert.equal(source.years, "2025,2026");
      for (const key of ["subscope", "measurement"]) assert.equal(source[key], context[key]);
      assert.equal(source.customerType, undefined);
    }
    const certificates = pages.find(page => page.slug === "certificates" || page.slug === "certificate-issued");
    assert.ok(certificates);
    assert.equal(certificates.charts.some(chart => chart.source.metric === "service-timing"), false, profile);
  }
});

test("Massa monitoring, backlog and parameter details share canonical subscope attribution",()=>{
  const context={subscope:"gaya-torsi",measurement:"torsi",customerType:"external"};
  for(const metric of ["service-standards","backlog-v2","service-parameters"]){
    const source={view:"services",metric};
    assert.equal(serviceSubscopeSupported(source),true);
    const expected=metric==="service-parameters"?context:{subscope:"gaya-torsi",measurement:"torsi"};
    assert.deepEqual(analysisCohortContext(source,context),expected);
  }
});

test("scope changes clear individual selections and paging while retaining cohort and form", () => {
  const before = new URLSearchParams({ year: "2025,2026", lab: "massa", subscope: "gaya-torsi", measurement: "torsi", customerType: "internal", chart: "postponed-Bulan", explore: "person-selection", p: "9", page: "9", cmc: "submission-id", form: "reasons" });
  const parent = serviceFilterQuery(before, "subscope", "tekanan");
  assert.equal(parent.get("subscope"), "tekanan");
  for (const key of ["measurement", "explore", "p", "page", "cmc"]) assert.equal(parent.has(key), false);
  assert.equal(parent.get("chart"), "postponed-Bulan");
  const other = serviceFilterQuery(before, "lab", "panjang");
  for (const key of ["subscope", "measurement", "explore", "p", "page"]) assert.equal(other.has(key), false);
  for (const key of ["year", "customerType", "form"]) assert.equal(other.get(key), before.get(key));
  assert.equal(serviceFilterQuery(before, "measurement", "gaya").get("subscope"), "gaya-torsi");
});

import assert from "node:assert/strict";
import test from "node:test";
import { serviceStandardCohort, serviceStandardHref, serviceStandardOverviewHref, serviceStandardOptions, serviceStandardDate, serviceStandardTargetDirection } from "../src/lib/service-standards.ts";
import { analysisPages } from "../src/lib/analysis-pages.ts";
import { serviceSubscopeSupported } from "../src/lib/service-subscopes.ts";
import { customerTypeSupported } from "../src/lib/customer-type.ts";
import { recordTableColumns } from "../src/lib/record-table-layout.ts";

test("Massa monitoring preserves explicit pilot and year scopes", () => {
  assert.equal(serviceStandardCohort(null), "pilot");
  assert.equal(serviceStandardCohort("year"), "year");
});

test("the shared stage-detail back link retains scope without detail-only filters", () => {
  const params = new URLSearchParams("year=2025,2026&lab=panjang&cohort=pilot&subscope=gaya-torsi&measurement=torsi&chart=standards-delays&lateStage=3&delayView=late&q=private-search");
  const url = new URL(serviceStandardOverviewHref(params), "https://portal.invalid");
  assert.equal(url.pathname, "/services/turnaround-time");
  for (const key of ["year", "lab", "cohort", "subscope", "measurement"]) assert.equal(url.searchParams.get(key), params.get(key));
  for (const key of ["chart", "lateStage", "delayView", "q"]) assert.equal(url.searchParams.has(key), false);
  assert.equal(url.searchParams.get("directorate"), "mrb");
  assert.equal(url.searchParams.get("tat"), "standards");
  const all = new URL(serviceStandardOverviewHref(new URLSearchParams(), "0"), "https://portal.invalid");
  assert.equal(all.searchParams.get("year"), "0");
  assert.equal(all.searchParams.get("cohort"), "year");
  assert.equal(all.searchParams.has("lab"), false);
});

test("all standard drilldowns keep the Massa cohort and the selected reporting year", () => {
  for (const stage of [undefined, "1", "2", "3", "4", "5"]) {
    const url = new URL(serviceStandardHref("2025,2026", "year", stage), "https://portal.invalid");
    assert.equal(url.searchParams.get("year"), "2025,2026");
    assert.equal(url.searchParams.get("lab"), "massa");
    assert.equal(url.searchParams.get("cohort"), "year");
    assert.equal(url.searchParams.get("delayView"), "late");
    assert.equal(url.searchParams.get("lateStage"), stage || null);
    const option = serviceStandardOptions.find(option => option.id === url.searchParams.get("chart"));
    assert.equal(option.fixedLab, undefined);
    assert.equal(option.labs, true);
    assert.equal(option.source.metric, "service-standards");
    assert.equal(serviceSubscopeSupported(option.source), true);
    assert.equal(customerTypeSupported(option.source), false);
  }
});

test("pilot monitoring remains in the Massa source scope of TAT", () => {
  assert.equal(analysisPages.find(page => page.slug === "turnaround-time").charts.filter(chart => chart.source.metric === "service-standards").length, 7);
  assert.ok(serviceStandardOptions.filter(chart => chart.id !== "standards-delays").every(chart => chart.fixedLab === "massa" && chart.source.field === "massa"));
  for (const lab of ["", "massa", "panjang", "akustik", "radiasipengion", "biologi"]) {
    const url = new URL(serviceStandardHref("2026", "year", "3", lab), "https://portal.invalid");
    assert.equal(url.searchParams.get("lab"), lab || null);
    assert.equal(url.searchParams.get("lateStage"), "3");
  }
});

test("the compact monitoring table keeps all three review stages visible", () => {
  const columns = ["No. Order", "ID kalibrasi sumber", "Bidang", "Tanggal Daftar", "No. Sertifikat", "Tahap terlambat", "Jumlah perubahan target", "Hasil target akhir"].map(label => ({ label, type: "text" }));
  const visible = recordTableColumns({ view: "services", metric: "service-standards" }, columns);
  assert.deepEqual(visible.map(item => columns[item.index].label), ["No. Order", "Bidang", "Tanggal Daftar", "Tahap terlambat", "Jumlah perubahan target", "Hasil target akhir"]);
});

test("V2 target history preserves literal direction and invalid dates", () => {
  assert.equal(serviceStandardTargetDirection("2026-10-23", "2026-10-29"), "Target mundur");
  assert.equal(serviceStandardTargetDirection("2026-09-16", "2026-09-14"), "Target maju");
  assert.equal(serviceStandardTargetDirection("2026-09-16", "2026-09-16"), "Target tetap");
  assert.equal(serviceStandardTargetDirection("2026-02-30", "2026-03-04"), "Tanggal belum dapat dibandingkan");
  assert.equal(serviceStandardTargetDirection("", "2026-03-04"), "Tanggal belum dapat dibandingkan");
  assert.equal(serviceStandardDate(""), "Belum tercatat");
  assert.equal(serviceStandardDate("0000-00-00"), "Belum tercatat");
  assert.equal(serviceStandardDate("2026-02-30"), "2026-02-30 · perlu diperiksa");
});

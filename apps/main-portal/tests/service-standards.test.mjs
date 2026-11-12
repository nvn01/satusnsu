import assert from "node:assert/strict";
import test from "node:test";
import { serviceStandardCohort, serviceStandardHref, serviceStandardMode, serviceStandardOptions } from "../src/lib/service-standards.ts";
import { analysisPages } from "../src/lib/analysis-pages.ts";
import { pagesForProfile } from "../src/lib/executive-pages.ts";
import { serviceSubscopeSupported } from "../src/lib/service-subscopes.ts";
import { customerTypeSupported } from "../src/lib/customer-type.ts";
import { recordTableColumns } from "../src/lib/record-table-layout.ts";

test("Massa standards preserve explicit target-change links and filtered journeys", () => {
  assert.equal(serviceStandardMode(null, false, false), "standards");
  assert.equal(serviceStandardMode(null, true, false), "targets");
  assert.equal(serviceStandardMode(null, false, true), "targets");
  assert.equal(serviceStandardMode("targets", false, false), "targets");
  assert.equal(serviceStandardMode("standards", true, false), "standards");
  assert.equal(serviceStandardCohort(null), "pilot");
  assert.equal(serviceStandardCohort("year"), "year");
});

test("all standard drilldowns keep the Massa cohort and the selected reporting year", () => {
  for (const stage of [undefined, "1", "2", "3", "4", "5"]) {
    const url = new URL(serviceStandardHref("2025,2026", "year", stage), "https://portal.invalid");
    assert.equal(url.searchParams.get("year"), "2025,2026");
    assert.equal(url.searchParams.get("lab"), "massa");
    assert.equal(url.searchParams.get("cohort"), "year");
    assert.equal(url.searchParams.get("tat"), "standards");
    const option = serviceStandardOptions.find(option => option.id === url.searchParams.get("chart"));
    assert.equal(option.fixedLab, "massa");
    assert.equal(option.source.metric, "service-standards");
    assert.equal(serviceSubscopeSupported(option.source), false);
    assert.equal(customerTypeSupported(option.source), false);
  }
});

test("pilot monitoring remains in TAT Massa without entering certificate population charts", () => {
  assert.equal(analysisPages.find(page => page.slug === "turnaround-time").charts.filter(chart => chart.source.metric === "service-standards").length, 6);
  for (const profile of ["mrb", "tk", "deputy"]) {
    for (const page of pagesForProfile(profile).filter(page => page.slug.includes("certificate"))) {
      assert.equal(page.charts.some(chart => chart.source.metric === "service-standards"), false);
    }
  }
});

test("the compact monitoring table keeps all three review stages visible", () => {
  const columns = ["No. Order", "ID kalibrasi V2", "Bidang", "Tanggal Daftar", "No. Sertifikat", "Status SPARTA", "Status Penyeliaan", "Status Kalab", "Status Direktur"].map(label => ({ label, type: "text" }));
  const visible = recordTableColumns({ view: "services", metric: "service-standards" }, columns);
  assert.deepEqual(visible.map(item => columns[item.index].label), ["No. Order", "ID kalibrasi V2", "Tanggal Daftar", "Status Penyeliaan", "Status Kalab", "Status Direktur"]);
});

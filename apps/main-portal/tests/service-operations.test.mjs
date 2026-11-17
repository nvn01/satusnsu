import test from "node:test";
import assert from "node:assert/strict";
import { analysisGroups, analysisSource, findAnalysisPage, dashboardDestination } from "../src/lib/analysis-pages.ts";
import { directorAnalysisSource } from "../src/lib/director-period.ts";
import { recordTableColumns } from "../src/lib/record-table-layout.ts";

test("Massa operations uses common orders and six dated stages with scoped detail links", () => {
  const page = findAnalysisPage("services", "operations");
  const visible = analysisGroups(page,"massa").flatMap(group=>group.charts);
  assert.equal(visible.length,11);
  assert.equal(visible.filter(chart=>chart.source.metric==="requests").length,5);
  const stages = visible.filter(chart=>chart.source.metric==="operations");
  assert.equal(stages.length,6);
  assert.ok(visible.every(chart=>chart.source.view==="services"));
  assert.equal(new Set(stages.map(chart=>chart.source.phase)).size,6);
  for(const chart of stages) {
    const source=analysisSource(chart,"massa","2026");
    assert.equal(source.field,"massa");
    assert.equal(source.phase,chart.source.phase);
    const target=new URL(dashboardDestination(source,"Bulan"),"https://portal.test");
    assert.equal(target.pathname,"/services/operations");
    assert.equal(target.searchParams.get("chart"),chart.id);
    const multiple=directorAnalysisSource(chart,"massa","2025,2026");
    assert.equal(multiple.years,"2025,2026");
  }
  const other=analysisGroups(page,"panjang").flatMap(group=>group.charts);
  assert.ok(other.some(chart=>chart.source.view==="validated"));
  assert.ok(!other.some(chart=>chart.source.metric==="operations"));
});

test("operation summaries show event date and retain registration as separate context", () => {
  const columns=["No. Order","Alat / Skema","Bidang","Status SPARTA","Tanggal Daftar","Tanggal Tahap"].map(label=>({label,type:label.startsWith("Tanggal")?"date":"text"}));
  const displayed=recordTableColumns({view:"services",metric:"operations"},columns);
  assert.deepEqual(displayed.map(column=>column.index),[0,1,2,3,5,4]);
});

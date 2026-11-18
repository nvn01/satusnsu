import assert from "node:assert/strict";
import { test } from "node:test";
import { analysisChartTitle, analysisGroups, analysisSource, certificateAnalysisSource, findAnalysisPage } from "../src/lib/analysis-pages.ts";
import { directorAnalysisSource, directorDetailPath, directorYearRequests } from "../src/lib/director-period.ts";
import { recordTableColumns } from "../src/lib/record-table-layout.ts";

const page = findAnalysisPage("services", "customers");
const charts = lab => analysisGroups(page,lab).flatMap(group => group.charts);

test("all current Massa customer cards use canonical services with the selected year and origin", () => {
  assert.equal(charts("massa").length,12);
  for (const lab of ["", "panjang"]) assert.equal(charts(lab).length,10);
  for (const year of ["2026", "0", "2025,2026"]) for (const chart of charts("massa")) {
    const input = { ...directorAnalysisSource(chart,"massa",year),customerType:"internal" };
    const source = certificateAnalysisSource(page,input);
    assert.equal(source.view,"services",chart.id);
    assert.match(source.metric,/^customer-/);
    assert.equal(source.field,"massa");
    assert.equal(source.customerType,"internal");
    assert.equal(source.year,year.includes(",")?"0":year);
    if (year.includes(",")) assert.equal(source.years,year);
    assert.equal(source.snapshot,undefined);
    const detail=new URL(directorDetailPath(page,chart,"massa",year),"https://portal.test");
    assert.equal(detail.searchParams.get("lab"),"massa");
    assert.equal(detail.searchParams.get("year"),year);
    assert.deepEqual(input,{ ...directorAnalysisSource(chart,"massa",year),customerType:"internal" });
  }
  const offices=charts("massa").find(chart=>chart.id==="sparta-customers");
  assert.equal(certificateAnalysisSource(page,analysisSource(offices,"massa","2026")).group,"Nama Pemilik");
  assert.equal(analysisChartTitle(page,offices,"massa"),"Pelanggan dengan sertifikat terbanyak");
});

test("archived sources and other laboratories retain their original reader and title", () => {
  for (const chart of charts("panjang")) {
    const other=analysisSource(chart,"panjang","2026","july");
    assert.deepEqual(certificateAnalysisSource(page,other),other);
    const archived={...analysisSource(chart,"massa","2026","july"),customerArchive:"1"};
    assert.deepEqual(certificateAnalysisSource(page,archived),archived);
    assert.equal(analysisChartTitle(page,chart,"massa",true),chart.title);
  }
});

test("Massa customer year discovery follows the same canonical source and group as its cards", () => {
  const queries=directorYearRequests(page,"mrb","massa").map(path=>new URL(path,"https://portal.test").searchParams);
  assert.equal(queries.length,8);
  for (const query of queries) {
    assert.equal(query.get("view"),"services");
    assert.match(query.get("metric"),/^customer-/);
    assert.equal(query.get("field"),"massa");
    assert.equal(query.get("year"),"0");
    assert.equal(query.get("snapshot"),null);
  }
});

test("customer order summaries retain full addresses and certificate aggregates retain missing billing", () => {
  const labels=["No. Order","Nama Pemilik","Alamat Pemilik","Jenis Pelanggan","Provinsi","Tanggal Daftar","No. Sertifikat","Tanggal Pengesahan"];
  const columns=labels.map(label=>({label,type:"text"}));
  const summary=recordTableColumns({view:"services",metric:"customer-orders"},columns).map(column=>labels[column.index]);
  assert.ok(summary.includes("Nama Pemilik"));
  assert.ok(summary.includes("Alamat Pemilik"));
  assert.ok(summary.includes("Tanggal Daftar"));
  const groupLabels=["Nama Pemilik","Tahun","Jumlah Sertifikat","Nilai Tagihan","Kelompok Pelanggan","Tagihan Terisi","Tagihan Belum Tercatat","Jenis Pelanggan"];
  const groupSummary=recordTableColumns({view:"services",metric:"customer-contribution"},groupLabels.map(label=>({label,type:"text"}))).map(column=>groupLabels[column.index]);
  assert.ok(groupSummary.includes("Tagihan Belum Tercatat"));
});

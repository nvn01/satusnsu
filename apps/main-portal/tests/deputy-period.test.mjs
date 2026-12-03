import test from "node:test";
import assert from "node:assert/strict";
import { directorYear, directorPeriodLabel, directorPeriodSource, directorAnalysisSource, directorDetailPath, directorOverviewGroups, directorPeriodQuery, directorYearRequests, directorYearOptions } from "../src/lib/director-period.ts";
import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";
import { analysisPeriodTitle } from "../src/lib/analysis-period.ts";
import { executiveMonthlyComparison, executiveCategoryComparison, executiveMetricComparison } from "../src/lib/executive-period.ts";
const source = readFileSync(new URL("../src/lib/executive-pages.ts", import.meta.url), "utf8").replace('from "./analysis-pages.ts"', `from ${JSON.stringify(new URL("../src/lib/analysis-pages.ts", import.meta.url).href)}`);
const { pagesForProfile } = await import("data:text/javascript;base64," + Buffer.from(stripTypeScriptTypes(source)).toString("base64"));

test("non-consecutive Deputy years remain exact across API queries, detail URLs and scope changes", () => {
  assert.equal(directorYear("2026,2023"),"2023,2026");
  assert.equal(directorYear("2026,0"),"2026");
  assert.equal(directorYear("2026,2026"),"2026");
  assert.equal(directorPeriodLabel("2023,2026"),"2023, 2026");
  assert.deepEqual(directorPeriodSource("2023,2026"),{year:"0",years:"2023,2026",compareYears:"1"});
  for(const scope of ["","mrb","tk"]) for(const page of pagesForProfile("deputy",scope)) {
    const charts=directorOverviewGroups(page,"","2023,2026").flatMap(group=>group.charts);
    assert.equal(new Set(charts.map(chart=>chart.id)).size,charts.length,page.slug);
    for(const chart of charts) {
      const source=directorAnalysisSource(chart,"","2023,2026");
      assert.equal(source.directorate,scope,page.slug);
      assert.equal(source.year,"0",chart.id);
      assert.equal(source.years,"2023,2026",chart.id);
      const url=new URL(directorDetailPath(page,chart,"","2023,2026"),"https://portal.test");
      assert.equal(url.searchParams.get("year"),"2023,2026");
      assert.equal(url.searchParams.get("directorate"),scope);
    }
  }
  assert.equal(directorPeriodQuery(new URLSearchParams({directorate:"tk",lab:"suhu",chart:"x",page:"2"}),"2023,2026").get("directorate"),"tk");
});

test("period titles preserve exact years instead of implying the years between them",()=>{
  assert.equal(analysisPeriodTitle("Sertifikat",{label:"Tahun terpilih · 2023, 2026",basis:"",selectedYears:["2023","2026"]}),"Sertifikat · 2023, 2026");
  const cooperation=pagesForProfile("deputy").find(page=>page.section==="cooperation");
  assert.ok(directorYearRequests(cooperation,"")[0].includes("directorate=&year=0"));
});

test("monthly comparison keeps past full-year months while leaving future and unavailable year blank",()=>{
  const monthly=Array.from({length:12},(_,i)=>({year:i+1,total:i+1}));
  const data={comparison:[{year:2025,cutoff:"2026-07-31",annual:[{year:2025}],monthly},{year:2026,cutoff:"2026-07-31",annual:[{year:2026}],monthly},{year:2023,cutoff:"2026-07-31",annual:[{year:2026}],monthly}]};
  const series=executiveMonthlyComparison(data);
  assert.equal(series[0].values[11],12);
  assert.equal(series[1].values[6],7);
  assert.equal(series[1].values[7],null);
  assert.ok(series[2].values.every(value=>value===null));
  const categories=executiveCategoryComparison({fields:[{label:"Massa",count:1}],comparison:[{year:2017,fields:[]},{year:2026,fields:[{label:"Massa",count:1}]}]},"fields");
  assert.deepEqual(categories.series.map(series=>series.values),[[null],[1]]);
});

test("undated requests retain their own comparison without implying dated certificate coverage",()=>{
  const monthly=Array.from({length:12},(_,i)=>({year:i+1,total:0}));
  const dated={year:2026,cutoff:"2026-07-31",annual:[{year:2026}],monthly,certificates:1,customers:1,requests:8,queue:2,fields:[{label:"Massa",count:1}],kinds:[{label:"Kalibrasi",count:8}]};
  const undated={year:0,cutoff:"",annual:[],monthly,certificates:0,customers:0,requests:124,queue:7,fields:[],kinds:[{label:"Pengujian",count:124}]};
  const data={fields:dated.fields,kinds:[...dated.kinds,...undated.kinds],comparison:[undated,dated]};
  assert.deepEqual(executiveMetricComparison(data,"requests"),[{year:0,label:"Tahun belum tercatat",value:124},{year:2026,label:"2026",value:8}]);
  assert.deepEqual(executiveMetricComparison(data,"queue"),[{year:0,label:"Tahun belum tercatat",value:7},{year:2026,label:"2026",value:2}]);
  for(const key of ["certificates","customers"]) assert.deepEqual(executiveMetricComparison(data,key),[{year:2026,label:"2026",value:1}]);
  const months=executiveMonthlyComparison(data),fields=executiveCategoryComparison(data,"fields"),kinds=executiveCategoryComparison(data,"kinds");
  assert.deepEqual(months.map(row=>row.label),["2026"]);
  assert.deepEqual(fields.series.map(row=>row.label),["2026"]);
  assert.equal(months[0].color,fields.series[0].color);
  assert.equal(months[0].color,kinds.series[1].color);
  assert.deepEqual(kinds.categories,["Kalibrasi","Pengujian"]);
  assert.deepEqual(kinds.series.map(row=>({label:row.label,values:row.values})),[{label:"Tahun belum tercatat",values:[0,124]},{label:"2026",values:[8,0]}]);
  assert.deepEqual(directorYearOptions([0,2026]),["2026"]);
});

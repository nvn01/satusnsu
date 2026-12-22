import test from "node:test";
import assert from "node:assert/strict";
import { cmcAnnualPlot, cmcStatusPoints, cmcLinkedSubmission, cmcRange, cmcReportingYears, cmcStatusCounts, cmcStockTotal, cmcStockYears, cmcSubmissionRows } from "../src/lib/cmc-director.ts";

test("director charts preserve absent observations, zeros and the last setting event", () => {
 const labs = [{id:"a",name:"Laboratorium SNSU Massa"},{id:"b",name:"Biologi"}];
 const rows = [{laboratoryId:"a",year:2025,value:0},{laboratoryId:"a",year:2026,value:42}];
 const plot = cmcAnnualPlot(labs,rows,[2025,2026]);
 assert.deepEqual(plot.categories,["Massa","Biologi"]);
 assert.deepEqual(plot.series.map(s=>s.values),[[0,null],[42,null]]);
 assert.deepEqual(cmcAnnualPlot([labs[0]],rows,[2024,2025,2026]).series[0].values,[null,0,42]);
 const stages = cmcStatusPoints([{events:[{setsCurrent:true,status:"PUBLISHED"},{setsCurrent:false,status:"WITHDRAWN"}]},{events:[]}]);
 assert.equal(stages.find(s=>s.label==="Published").value,1);
 assert.equal(stages.find(s=>s.label==="Belum diketahui").value,1);
 assert.equal(stages.reduce((sum,p)=>sum+p.value,0),2);
});
test("annual capability stock preserves partial coverage and explicit zero", () => {
 const rows=[{year:2025,value:41},{year:2025,value:0},{year:2026,value:40},{year:2026,value:null}];
 assert.deepEqual(cmcStockYears(rows),[2025,2026]);
 assert.deepEqual(cmcStockTotal(rows,2025),{value:41,known:2});
 assert.deepEqual(cmcStockTotal(rows,2026),{value:40,known:1});
 assert.deepEqual(cmcStockTotal(rows,2024),{value:null,known:0});
});
test("a revision submission is not automatically revision requested or a new-year submission", () => {
 const record={submissionYear:2025,submissionKind:"REVISION",events:[{status:"PUBLISHED",setsCurrent:true},{status:"UNDER_REVIEW",setsCurrent:false}]};
 assert.deepEqual(cmcStatusCounts([record]),{PUBLISHED:1});
 assert.equal(cmcSubmissionRows([record],"2026").length,0);
 assert.equal(cmcSubmissionRows([record],"0").length,1);
});
test("a lab without stock retains reporting periods and unavailable values", () => {
 assert.deepEqual(cmcReportingYears([], [2026,2025]),[2025,2026]);
 assert.deepEqual(cmcStockTotal([],2026),{value:null,known:0});
 assert.deepEqual(cmcReportingYears([{year:2025,value:0}], [2026,2025]),[2025,2026]);
});
test("official inventory links by exact version and laboratory only", () => {
 const old={identifier:"APMP-M-ID-00000LU4-1",laboratoryId:"mass",title:"Force"};
 const item={identifier:"APMP-M-ID-00000LU4-2",laboratoryId:"mass",title:"Force"};
 const other={...item,laboratoryId:"other"};
 assert.equal(cmcLinkedSubmission(item,[old,other]),undefined);
 assert.equal(cmcLinkedSubmission(item,[old,item]),item);
 assert.equal(cmcRange({range:{lowerLimit:1,upperLimit:1,unit:"kg"}}),"1 kg");
 assert.equal(cmcRange({range:{lowerLimit:1,upperLimit:10,unit:"m/s<sup>2</sup>"}}),"1–10 m/s²");
 assert.equal(cmcRange({range:{lowerLimit:1,upperLimit:1,unit:"C (m/s<sup>2</sup>)<sup>-1</sup>"}}),"1 C (m/s²)⁻¹");
});

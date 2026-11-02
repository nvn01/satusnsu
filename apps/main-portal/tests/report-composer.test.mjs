import test from "node:test";
import assert from "node:assert/strict";
import { availableReportSections, reportComposerQuery } from "../src/lib/reports.ts";

test("report composer preserves one selected period and canonical service context", () => {
  const query = new URLSearchParams(reportComposerQuery({ year:"2026",directorate:"mrb",field:"massa",subscope:"gaya-torsi",measurement:"torsi",sections:["certificates","laboratories"] }));
  assert.deepEqual(Object.fromEntries(query), { year:"2026",directorate:"mrb",field:"massa",subscope:"gaya-torsi",measurement:"torsi",sections:"certificates,laboratories" });
  const all = new URLSearchParams(reportComposerQuery({year:"0",directorate:"",field:"",subscope:"",measurement:""}));
  assert.equal(all.get("year"),"0");
  for (const key of ["field","subscope","measurement","sections"]) assert.equal(all.has(key),false);
});

test("changing scope removes unavailable selections without substituting a different report", () => {
  const sections = [{id:"certificates",available:true},{id:"budget",available:false},{id:"pnbp",available:true}];
  assert.deepEqual(availableReportSections(sections,["budget","certificates","certificates","unknown"]),["certificates"]);
  assert.deepEqual(availableReportSections(sections,["pnbp"]),["pnbp"]);
});

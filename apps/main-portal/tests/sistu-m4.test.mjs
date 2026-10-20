import test from "node:test";
import assert from "node:assert/strict";
import { returnCoverage,workOriginHref } from "../src/lib/sistu-works.ts";

test("return coverage requires condition and inspector on every source row",()=>{
 assert.equal(returnCoverage([]),"NO_ITEMS");
 assert.equal(returnCoverage([{returningCondition:"",returningInspector:""}]),"UNKNOWN");
 assert.equal(returnCoverage([{returningCondition:"Baik",returningInspector:""}]),"PARTIAL");
 assert.equal(returnCoverage([{returningCondition:"Baik",returningInspector:"PIC"},{returningCondition:"",returningInspector:""}]),"PARTIAL");
 assert.equal(returnCoverage([{returningCondition:"Baik",returningInspector:"PIC"}]),"RECORDED");
 assert.equal(returnCoverage([{returningCondition:" ",returningInspector:"\n"}]),"UNKNOWN");
});
test("a quality action links to the existing P04 identity and never creates a complaint",()=>{
 const target=new URL(workOriginHref({kind:"FEEDBACK",id:"case-id",parentId:"source-key"},"lab"),"https://example.invalid");
 assert.equal(target.pathname,"/services/feedback-followup");assert.equal(target.searchParams.get("feedback"),"source-key");
});
test("action origins retain capability version and laboratory",()=>{
 for(const [kind,view] of [["METHOD","methods"],["ASSURANCE","assurance"],["SCOPE","scopes"]]){
  const target=new URL(workOriginHref({kind,id:"pinned-version",parentId:"same-record"},"lab"),"https://example.invalid");
  assert.equal(target.searchParams.get("lab"),"lab");assert.equal(target.searchParams.get("record"),"same-record");assert.equal(target.searchParams.get("version"),"pinned-version");assert.equal(target.searchParams.get("view"),view);
 }
});
test("environment origins reopen the historical series with its source filters",()=>{
 const url=new URL(workOriginHref({kind:"ENVIRONMENT",id:"series",year:2025,month:3,room:"R.051",parameter:"DENSITY",state:"ARCHIVED"},"lab"),"https://example.invalid");
 for(const [key,value] of Object.entries({series:"series",year:"2025",month:"3",room:"R.051",parameter:"DENSITY",state:"ARCHIVED",lab:"lab"}))assert.equal(url.searchParams.get(key),value);
});

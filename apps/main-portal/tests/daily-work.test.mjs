import test from "node:test";
import assert from "node:assert/strict";
import { akipWorkValues } from "../src/lib/akip-work.ts";
import { akipAttachmentPath, akipEventLabel } from "../src/lib/akip.ts";
import { manualObservations } from "../src/lib/sistu-observation-entry.ts";

test("native work overrides imported cells without changing the original source", () => {
  const data={title:"Event",work:{owner:"",participants:"Updated"},fields:[{name:"PiC",value:"Original",cell:"G5"},{name:"PESERTA",value:"Original participants",cell:"H5"},{name:"Waktu",value:"09:00",cell:"E5"}]};
  const snapshot=JSON.stringify(data);
  assert.deepEqual(akipWorkValues("EVENT",data),{owner:"",participants:"Updated",time:"09:00"});
  assert.equal(JSON.stringify(data),snapshot);
  assert.equal(akipWorkValues("GUIDE",{title:"Guide",fields:[{name:"Status TW1",value:"Draft",cell:"E6"}]}).quarter1,"Draft");
});

test("ambiguous or formula-only source headers do not silently populate work fields", () => {
  const data={title:"Event",fields:[{name:"PiC",value:"A",cell:"G5"},{name:"PIC",value:"B",cell:"G6"},{name:"PESERTA",value:"5",formula:"COUNTA(A1:A5)",cell:"H5"}]};
  assert.deepEqual(akipWorkValues("EVENT",data),{});
});

test("only valid file identifiers become internal attachment destinations", () => {
  const id="10000000-0000-4000-8000-000000000001";
  assert.equal(akipAttachmentPath(id),`/api/akip/attachments/${id}/file`);
  for(const value of ["../../private","javascript:alert(1)","",id+"/../private"]) assert.equal(akipAttachmentPath(value),"");
  assert.equal(akipEventLabel("SUBMIT"),"Diajukan untuk review");
});

test("manual observations preserve zero, missing values and explicit WIB time", () => {
  const result=manualObservations([{time:"2026-11-04T09:00",value:"0",label:"zero"},{time:"2026-11-04T10:00",value:"",label:"missing"},{time:"",value:"",label:""}],"DATETIME");
  assert.equal(result.length,2);
  assert.equal(result[0].value,0);
  assert.equal(result[1].value,null);
  assert.equal(result[0].at,"2026-11-04T09:00:00+07:00");
  assert.equal(result[0].derived,false);
  assert.match(result[0].cell,/Input langsung/);
  assert.equal(manualObservations([{time:"",value:"1.5",label:"Reading A"}],"ORDER")[0].at,"");
});

test("manual entry rejects absent time, unlabelled order and nonfinite values", () => {
  assert.throws(()=>manualObservations([{time:"",value:"1",label:"A"}],"DATETIME"),/waktu/);
  assert.throws(()=>manualObservations([{time:"",value:"1",label:""}],"ORDER"),/label/);
  assert.throws(()=>manualObservations([{time:"",value:"Infinity",label:"A"}],"ORDER"),/Nilai/);
  assert.throws(()=>manualObservations([{time:"",value:"",label:""}],"ORDER"),/minimal/);
});

import test from "node:test";
import assert from "node:assert/strict";
import { parseObservationCSV, environmentDomain, filterPersonnel } from "../src/lib/sistu.ts";

test("normalized observation CSV retains gaps and precise source labels", () => {
  const rows = parseObservationCSV('\uFEFFwaktu,nilai,label,sel_sumber\n2026-10-01T09:00:00+07:00,20.1,"pagi, sumber",Januari!D6\n2026-10-01T11:00:00+07:00,,siang,Januari!D7');
  assert.equal(rows.length, 2); assert.equal(rows[0].label, "pagi, sumber"); assert.equal(rows[1].value, null);
  assert.equal(rows[0].at, "2026-10-01T09:00:00+07:00"); assert.equal(rows[1].derived, false);
  assert.equal(parseObservationCSV('waktu;nilai;label\n;20,1;Pengamatan awal')[0].value, 20.1);
  assert.throws(() => parseObservationCSV('waktu,nilai\n,=AVERAGE(A1:A3)'), /bukan angka/);
  assert.throws(() => parseObservationCSV('tanggal,angka\n2026-10-01,0'), /kolom awal/);
});
test("chart domains include applicable source bounds and never zero-fill gaps", () => {
  const [lo, hi] = environmentDomain([19.9, null, 20.1], [19, 21]);
  assert.ok(lo < 19 && lo > 0); assert.ok(hi > 21);
  assert.deepEqual(environmentDomain([null]), [0, 1]);
  const [a, b] = environmentDomain([0, 0]); assert.ok(a < 0 && b > 0);
});
test("personnel filtering keeps historic drafts distinct from recorded profiles", () => {
  const people = [{ id: "draft", name: "Ian", role: "", fields: [], state: "DRAFT" }, { id: "recorded", name: "Other", role: "Penyelia", fields: ["Massa"], state: "RECORDED" }, { id: "old", name: "Old", role: "", fields: [], state: "ARCHIVED" }];
  assert.deepEqual(filterPersonnel(people, "", "", "").map(p => p.id), ["draft", "recorded"]);
  assert.deepEqual(filterPersonnel(people, "PENYELIA", "RECORDED", "Massa").map(p => p.id), ["recorded"]);
  assert.equal(filterPersonnel(people, "", "ARCHIVED", "").length, 1);
});

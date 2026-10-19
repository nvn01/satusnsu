import test from "node:test";
import assert from "node:assert/strict";
import { calibrationDue, defaultSistuLab, duePrecision, filterAssets, filterDocuments, scheduleYears, sistuDate, sourceHref } from "../src/lib/sistu.ts";

const filter = { q: "", state: "", field: "", kind: "", due: "" };
test("default laboratory respects PIC membership and the TK directorate", () => {
  assert.equal(defaultSistuLab("lab", [{ id: "authorized-lab" }]), "authorized-lab");
  assert.equal(defaultSistuLab("tk"), "SNSU-SUHU");
  assert.equal(defaultSistuLab("mrb"), "SNSU-MASSA");
  assert.equal(defaultSistuLab("deputy"), "SNSU-MASSA");
});
const rows = [
  { id: "year-only", name: "Komparator", assetCode: "A1", manufacturer: "M", model: "XP", serial: "001", location: "R.051", fields: ["Massa"], state: "DRAFT", latest: { dueAt: "", dueYear: 2027 } },
  { id: "unknown", name: "Thermometer", assetCode: "A2", manufacturer: "M", model: "T", serial: "002", location: "R.051", fields: ["Massa"], state: "RECORDED", latest: { dueAt: "", dueYear: 0, dueText: "–" } },
  { id: "archived", name: "Other", assetCode: "A3", manufacturer: "M", model: "X", serial: "003", location: "R.052", fields: ["Tekanan"], state: "ARCHIVED", latest: { dueAt: "2028-04-09", dueYear: 0 } },
];
test("year-only and absent dates retain precision without inventing overdue status", () => {
  assert.equal(calibrationDue(rows[0].latest), "2027");
  assert.equal(duePrecision(rows[0].latest), "year");
  assert.equal(calibrationDue(rows[1].latest), "–");
  assert.equal(duePrecision(rows[1].latest), "unknown");
  assert.equal(sistuDate(""), "Belum tercatat");
  assert.equal(sistuDate("", 2025), "2025");
  assert.deepEqual(scheduleYears(rows), [{ label: "2027", count: 1, exact: 0, yearOnly: 1 }]);
});
test("table and schedule drill-downs preserve cohort and exclude archived by default", () => {
  assert.deepEqual(filterAssets(rows, filter).map(v => v.id), ["year-only", "unknown"]);
  assert.deepEqual(filterAssets(rows, { ...filter, due: "unknown" }).map(v => v.id), ["unknown"]);
  assert.deepEqual(filterAssets(rows, { ...filter, state: "ARCHIVED", field: "Tekanan", q: "003" }).map(v => v.id), ["archived"]);
  assert.deepEqual(filterAssets(rows, { ...filter, q: "  XP  " }).map(v => v.id), ["year-only"]);
});
test("one physical device can have independent function calendars", () => {
  const device = { ...rows[0], schedules: [{ id: "rh", function: "Thermohigrometer", dueAt: "2028-04-09", dueYear: 0 }, { id: "pressure", function: "Barometer", dueAt: "", dueYear: 2027 }] };
  assert.deepEqual(scheduleYears([device]).map(y => [y.label, y.count]), [["2027", 1], ["2028", 1]]);
  assert.equal(filterAssets([device], { ...filter, due: "exact" }).length, 1);
  assert.equal(filterAssets([device], { ...filter, due: "year" }).length, 1);
  assert.equal(filterAssets([device], filter).length, 1);
});
test("document filters retain linked identity and accept only safe source navigation", () => {
  const docs = [{ id: "one", title: "Bukti Massa", code: "PR01", notes: "", kind: "RECORD", state: "DRAFT", fields: ["Massa"] }, { id: "two", title: "Old", code: "", notes: "", kind: "REFERENCE", state: "ARCHIVED", fields: ["Tekanan"] }];
  assert.deepEqual(filterDocuments(docs, { ...filter, q: "PR01", kind: "RECORD" }).map(v => v.id), ["one"]);
  assert.equal(sourceHref("javascript:alert(1)"), undefined);
  assert.equal(sourceHref("https://user:password@example.org/file"), undefined);
  assert.equal(sourceHref("http://example.org/file"), undefined);
  assert.equal(sourceHref("https://drive.google.com/file/d/source/view"), "https://drive.google.com/file/d/source/view");
});

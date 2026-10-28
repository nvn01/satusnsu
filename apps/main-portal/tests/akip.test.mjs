import test from "node:test";
import assert from "node:assert/strict";
import { akipDisplayValue, akipFileError, akipCanSelectRow, akipPageCount, akipSafeLink, akipChangeFields, akipReviewState, akipScopeLabel, akipRecordValues } from "../src/lib/akip.ts";

test("missing reported and verified AKIP values stay blank, while explicit zero is retained", () => {
  assert.equal(akipDisplayValue(null, "%"), "—");
  assert.equal(akipDisplayValue(undefined, "Sertifikat"), "—");
  assert.equal(akipDisplayValue(0, "%"), "0%");
  assert.equal(akipDisplayValue(95, "%"), "95%");
  assert.equal(akipDisplayValue("Level 4 Terkelola dan Terukur", "Nilai"), "Level 4 Terkelola dan Terukur");
  assert.equal(akipDisplayValue(Number.NaN, "%"), "—");
});

test("unreviewed workbook cache never replaces a published verified value", () => {
  const row = { reportedValue: 74.445, value: null, textValue: "", unit: "%", achievement: null };
  assert.deepEqual(akipRecordValues(row), { reported: "74,45%", verified: "—", achievement: "—" });
  assert.deepEqual(akipRecordValues({ ...row, value: 0, achievement: 0 }), { reported: "74,45%", verified: "0%", achievement: "0%" });
  assert.equal(akipRecordValues({ ...row, unit: "Nilai", textValue: "Level 4", achievement: null }).verified, "Level 4");
});

test("only new or changed valid import rows can be selected", () => {
  assert.equal(akipCanSelectRow({ status: "NEW", after: { title: "New" }, errors: [] }), true);
  assert.equal(akipCanSelectRow({ status: "CHANGED", after: { title: "Changed" }, errors: [] }), true);
  for (const status of ["SAME", "CONFLICT", "INVALID", "SKIPPED", "APPLIED", "unknown"]) {
    assert.equal(akipCanSelectRow({ status, after: { title: "Row" }, errors: [] }), false, status);
  }
  assert.equal(akipCanSelectRow({ status: "NEW", after: null, errors: [] }), false);
  assert.equal(akipCanSelectRow({ status: "NEW", after: { title: "Bad" }, errors: ["Unknown unit"] }), false);
});

test("upload selection rejects empty files, disguised extensions and server size overflow", () => {
  const limit = 16 * 1024 * 1024;
  assert.equal(akipFileError({ name: "Monitoring AKIP.XLSX", size: 4_886_676 }, limit), "");
  assert.match(akipFileError({ name: "data.xlsx.exe", size: 42 }, limit), /\.xlsx/);
  assert.match(akipFileError({ name: "data.xlsx", size: 0 }, limit), /kosong/);
  assert.match(akipFileError({ name: "data.xlsx", size: limit + 1 }, limit), /16 MiB/);
});

test("source differences preserve zero and compare values rather than object key order", () => {
  assert.deepEqual(akipChangeFields({ target: 0, title: "A" }, { title: "A", target: 1 }), [{ key: "target", label: "Target", before: "0", after: "1" }]);
  assert.equal(akipChangeFields({ title: "A", evidence: [{ label: "B", reference: "C" }] }, { evidence: [{ reference: "C", label: "B" }], title: "A" }).length, 0);
  assert.equal(akipChangeFields(null, { reportedValue: 0 })[0].after, "0");
});

test("evidence links never render script or local filesystem destinations", () => {
  assert.equal(akipSafeLink("https://drive.google.com/file/d/one/view"), "https://drive.google.com/file/d/one/view");
  for (const value of ["javascript:alert(1)", "data:text/html,hello", "file:///C:/private", "//other.invalid/path", "", undefined]) assert.equal(akipSafeLink(value), "");
});

test("pagination and labels retain categorical review meaning", () => {
  assert.equal(akipPageCount(0, 20), 1);
  assert.equal(akipPageCount(21, 20), 2);
  assert.equal(akipReviewState("DRAFT"), "Draf");
  assert.equal(akipReviewState("VERIFIED"), "Terverifikasi");
  assert.equal(akipReviewState("PUBLISHED"), "Dipublikasikan");
  assert.equal(akipScopeLabel("MRB"), "SNSU MRB");
  assert.equal(akipScopeLabel("SNSU"), "Deputi SNSU");
});

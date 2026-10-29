import test from "node:test";
import assert from "node:assert/strict";
import { akipDisplayValue, akipFileError, akipCanSelectRow, akipPageCount, akipSafeLink, akipChangeFields, akipReviewState, akipScopeLabel, akipRecordValues, akipNavigationHref, akipFilterIndicators, akipDate } from "../src/lib/akip.ts";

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

test("AKIP navigation keeps reporting filters without carrying unrelated lab or import state", () => {
  assert.equal(akipNavigationHref("indicators", new URLSearchParams("scope=TK&year=2026&period=2026-09&lab=private&status=NEW")), "/akip/indicators?year=2026&period=2026-09&scope=TK");
  assert.equal(akipNavigationHref("overview", new URLSearchParams()), "/akip/overview");
});

test("indicator search and status apply to the complete list before pagination", () => {
  const rows = Array.from({ length: 17 }, (_, index) => ({ id: String(index), title: index === 16 ? "Ketepatan Layanan" : "Jumlah layanan", code: "IKU-" + (index + 1), scope: index > 11 ? "SNSU" : index > 5 ? "TK" : "MRB", validationState: index === 16 ? "VERIFIED" : "DRAFT" }));
  assert.deepEqual(akipFilterIndicators(rows, " ketepatan ", "VERIFIED").map(row => row.id), ["16"]);
  assert.equal(akipFilterIndicators(rows, "SNSU TK", "DRAFT").length, 6);
  assert.equal(akipFilterIndicators(rows, "IKU-17", "DRAFT").length, 0);
  assert.equal(akipFilterIndicators(rows, "", "").length, 17);
});

test("AKIP source timestamps accept PostgreSQL hour offsets and preserve Jakarta date", () => {
  assert.equal(akipDate("2026-10-28T18:10:00+00"), akipDate("2026-10-28T18:10:00Z"));
  assert.equal(akipDate("2026-10-29T01:10:00+07"), akipDate("2026-10-29T01:10:00+07:00"));
  assert.match(akipDate("2026-10-28T18:10:00+00"), /29/);
  assert.equal(akipDate(null), "Belum diketahui");
  assert.equal(akipDate("invalid"), "Belum diketahui");
});

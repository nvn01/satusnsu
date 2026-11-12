import test from "node:test";
import assert from "node:assert/strict";
import { adminBytes, adminDate, adminErrorMessage, adminFileError, adminHasCompleteReport, adminJobActive, adminJobRetryable, adminProgress, adminSpartaLayout } from "../src/lib/admin-data.ts";

test("SQL selection accepts the real backup size, rejects empty or unsupported files and waits for a server limit", () => {
  const sample = { name: "db_sparta_230926.sql", size: 49_650_370 };
  assert.equal(adminFileError(sample, 128 * 1024 * 1024), "");
  assert.equal(adminFileError({ ...sample, name: "BACKUP.SQL" }, sample.size), "");
  assert.match(adminFileError({ ...sample, name: "db.sql.exe" }, sample.size), /\.sql/);
  assert.match(adminFileError({ ...sample, size: 0 }, sample.size), /kosong/);
  assert.match(adminFileError(sample, sample.size - 1), /melampaui/);
  assert.match(adminFileError(sample, 0), /belum dapat diperiksa/);
});
test("unknown progress never becomes a fabricated zero percent and byte progress is bounded", () => {
  assert.equal(adminProgress(50), null);
  assert.equal(adminProgress(0, 0), null);
  assert.equal(adminProgress(-1, 100), null);
  assert.equal(adminProgress(40, 100), 40);
  assert.equal(adminProgress(200, 100), 100);
});
test("only pending inspections can be cancelled and only failed or cancelled inspections retried", () => {
  assert.equal(adminJobActive({ status: "running" }), true);
  assert.equal(adminJobActive({ status: "inspected" }), false);
  assert.equal(adminJobRetryable({ status: "failed" }), true);
  assert.equal(adminJobRetryable({ status: "cancelled" }), true);
  assert.equal(adminJobRetryable({ status: "inspected" }), false);
});
test("failed or unfinished SQL inspection metadata cannot be presented as completed counts; inspected zero is valid", () => {
  const report = { format: "unknown", classification: "unknown", tables: 0, dataTables: 0, insertStatements: 0, schemaOnly: true, warnings: [], findings: [] };
  for (const status of ["failed", "running", "queued", "cancelled"]) {
    assert.equal(adminHasCompleteReport({ status, report }), false, status);
  }
  assert.equal(adminHasCompleteReport({ status: "inspected", report }), true);
  assert.equal(adminHasCompleteReport({ status: "inspected", report: null }), false);
});
test("source times remain unknown when absent and byte zero is retained", () => {
  assert.equal(adminDate(null), "Belum diketahui");
  assert.equal(adminDate("invalid"), "Belum diketahui");
  assert.match(adminDate("2026-10-22T01:00:00Z"), /08[.:]00.*WIB/);
  assert.equal(adminBytes(0), "0 byte");
  assert.equal(adminBytes(null), "Belum diketahui");
  assert.match(adminBytes(49_650_370), /47,35 MiB/);
});
test("reconciliation layout follows inspected table shape and order data", () => {
  const v2 = { tables: 128, findings: [{ name: "kalibrasi", hasData: true }] };
  const v1 = { tables: 96, findings: [{ name: "tb_pendaftarankalibrasi", hasData: true }] };
  assert.equal(adminSpartaLayout(v2), "v2");
  assert.equal(adminSpartaLayout(v1), "v1-expanded");
  assert.equal(adminSpartaLayout({ ...v1, tables: 95 }), "legacy");
  assert.equal(adminSpartaLayout({ ...v2, findings: [] }), "legacy");
});
test("diagnostics use only valid UUID references from the response header or safe body fallback", () => {
  const header = "01234567-89ab-4cde-8123-456789abcdef";
  const body = "fedcba98-7654-4321-8765-0123456789ab";
  assert.equal(adminErrorMessage("Gagal.", header, { requestId: body }), `Gagal. Referensi request: ${header}.`);
  assert.equal(adminErrorMessage("Gagal.", null, { requestId: body }), `Gagal. Referensi request: ${body}.`);
  assert.equal(adminErrorMessage("Gagal.", "bad-header", { requestId: body }), `Gagal. Referensi request: ${body}.`);
  for (const value of ["<script>ignored</script>", "x".repeat(500), "01234567-89ab-4cde-8123-456789abcdef\nprivate", null, 15, {}]) {
    assert.equal(adminErrorMessage("Gagal.", value, { requestId: value }), "Gagal.");
  }
  assert.equal(adminErrorMessage("Gagal.", null, null), "Gagal.");
});

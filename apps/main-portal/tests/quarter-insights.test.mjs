import test from "node:test";
import assert from "node:assert/strict";
import { quarterCoverageLabel } from "../src/lib/quarter-insights.ts";

test("quarter coverage keeps partial reports and absent quarters distinct from explicit zero", () => {
  assert.equal(quarterCoverageLabel({ label: "TW 1", year: "2026", status: "reported", value: 0, reportedCells: 15, totalCells: 15 }), "Tercatat · 15/15 sel bulanan");
  assert.equal(quarterCoverageLabel({ label: "TW 3", year: "2026", status: "partial", value: 120, reportedCells: 6, totalCells: 15 }), "Parsial · 6/15 sel bulanan");
  assert.equal(quarterCoverageLabel({ label: "TW 4", year: "2026", status: "missing", value: null }), "Belum tersedia");
  assert.equal(quarterCoverageLabel({ label: "TW 1", year: "2026", status: "partial", value: 0, reportedCells: 15, totalCells: 15 }), "15/15 sel bulanan · cakupan waktu belum dikonfirmasi");
  assert.equal(quarterCoverageLabel({ label: "TW 1", year: "2026", status: "partial", value: 12, reportedCells: 15, totalCells: 15, cutoff: "2026-02-15" }), "Parsial · 15/15 sel bulanan");
});

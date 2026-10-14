import assert from "node:assert/strict";
import { test } from "node:test";
import { emptyPostponementSelection, postponementQuery, postponementTableSelection, readPostponementSelection, unrecordedExecutor } from "../src/lib/postponement-selection.ts";

test("shared overview selections retain the same source filters in the detail table", () => {
  const selection = readPostponementSelection(JSON.stringify({ ...emptyPostponementSelection, search: " Microphone ", executor: "Maharani Ratna Palupi", quality: "Alasan belum rinci", from: "2026-01-01", to: "2026-09-15", minDays: "7", maxDays: "30" }));
  const request = postponementQuery(selection);
  const table = postponementTableSelection(selection);
  assert.equal(request.get("q"), table.search);
  assert.deepEqual(JSON.parse(request.get("filters")), table.filters);
  assert.deepEqual(JSON.parse(request.get("bounds")), { "Selisih Target (hari)": { min: 7, max: 30 } });
  assert.equal(request.get("from"), table.range.from);
  assert.equal(request.get("to"), table.range.to);
  assert.equal(table.search, "Microphone");
});

test("missing executor is an explicit source filter, distinct from all executors", () => {
  assert.equal(postponementQuery(emptyPostponementSelection).has("filters"), false);
  assert.deepEqual(JSON.parse(postponementQuery({ ...emptyPostponementSelection, executor: unrecordedExecutor }).get("filters")), { "Pelaksana tercatat pada alat": [""] });
});

test("invalid shared URL values do not crash or create invalid date or numeric requests", () => {
  for (const value of ["not-json", "null", "[]", "x".repeat(8193)]) assert.deepEqual(readPostponementSelection(value), emptyPostponementSelection);
  const malformed = readPostponementSelection('{"from":"2026-02-30","to":"2026-13-01","minDays":"-1","maxDays":"NaN","executor":{},"search":false}');
  assert.deepEqual(malformed, emptyPostponementSelection);
  const inverted = readPostponementSelection('{"from":"2026-09-15","to":"2026-01-01","minDays":"30","maxDays":"7"}');
  assert.equal(postponementQuery(inverted).size, 0);
});

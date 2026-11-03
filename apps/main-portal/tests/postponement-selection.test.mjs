import assert from "node:assert/strict";
import { test } from "node:test";
import { emptyPostponementSelection, hasPostponementFilters, hasPostponementSelection, postponementFilterChips, postponementQuery, postponementSorts, postponementTableSelection, readPostponementSelection, unrecordedExecutor } from "../src/lib/postponement-selection.ts";

test("shared overview selections retain the same source filters in the detail table", () => {
  const selection = readPostponementSelection(JSON.stringify({ ...emptyPostponementSelection, name: " Ratna ", orderKind: "Internal (I)", sort: "days-desc" }));
  const request = postponementQuery(selection);
  const table = postponementTableSelection(selection);
  assert.equal(request.has("q"), false);
  assert.equal(request.get("executorName"), table.executorName);
  assert.equal(request.get("eventSort"), table.eventSort);
  assert.deepEqual(JSON.parse(request.get("filters")), table.filters);
  assert.deepEqual(table.filters, { "Jenis Order": ["Internal (I)"] });
  assert.equal(table.executorName, "Ratna");
  assert.equal(table.search, "");
});

test("missing executor is an explicit source filter, distinct from all executors", () => {
  assert.equal(postponementQuery(emptyPostponementSelection).has("filters"), false);
  assert.deepEqual(JSON.parse(postponementQuery({ ...emptyPostponementSelection, executor: unrecordedExecutor }).get("filters")), { "Pelaksana tercatat pada alat": [""] });
});

test("old advanced controls and invalid URL values cannot create invisible filters", () => {
  for (const value of ["not-json", "null", "[]", "x".repeat(8193)]) assert.deepEqual(readPostponementSelection(value), emptyPostponementSelection);
  const malformed = readPostponementSelection('{"from":"2026-02-30","to":"2026-13-01","minDays":"-1","maxDays":"NaN","executor":{},"name":false,"sort":"sql","orderKind":"Other"}');
  assert.deepEqual(malformed, emptyPostponementSelection);
  const legacy = readPostponementSelection('{"from":"2026-09-15","to":"2026-01-01","minDays":"30","maxDays":"7","search":"Microphone","quality":"Alasan belum rinci","timing":"Sesudah target lama"}');
  assert.equal(postponementQuery(legacy).toString(), "eventSort=newest");
  assert.equal(readPostponementSelection(JSON.stringify({ name: "x".repeat(121) })).name, "");
});

test("sorting is shared URL state without counting as an active data filter", () => {
  assert.equal(hasPostponementSelection(emptyPostponementSelection), false);
  for (const sort of postponementSorts) {
    const selection = readPostponementSelection(JSON.stringify({ sort: sort.value }));
    assert.equal(postponementQuery(selection).get("eventSort"), sort.value);
    assert.equal(hasPostponementFilters(selection), false);
    assert.equal(hasPostponementSelection(selection), sort.value !== "newest");
  }
  assert.deepEqual(postponementTableSelection(readPostponementSelection('{"orderKind":"Belum terklasifikasi"}')).filters, { "Jenis Order": ["Belum terklasifikasi"] });
});

test("individual links preserve source cohort while retired stage inference is cleared", () => {
  const selection = readPostponementSelection(JSON.stringify({ person:"1152", stage:"verification", query:"source detail" }));
  const query = postponementQuery(selection), table = postponementTableSelection(selection);
  assert.equal(query.get("executorId"), "1152");
  assert.equal(query.get("stage"), null);
  assert.equal(query.get("q"), "source detail");
  assert.equal(table.executorId, query.get("executorId"));
  assert.equal(table.stage, "");
  assert.equal(table.search, query.get("q"));
  assert.deepEqual(readPostponementSelection('{"person":"Maharani","stage":"director-is-cause"}'),emptyPostponementSelection);
  assert.equal(postponementQuery({ ...emptyPostponementSelection, person:unrecordedExecutor }).get("executorId"),unrecordedExecutor);
});

test("every retained legacy selection is exposed as a removable overview chip", () => {
  const selection = readPostponementSelection(JSON.stringify({ person: "1152", stage: "insufficient", name: "Ratna", orderKind: "Internal (I)", executor: "Legacy group", reason: "Alasan umum", query: "source ID", sort: "days-desc" }));
  const chips = postponementFilterChips(selection, "Name", "Tanggal belum cukup");
  assert.deepEqual(chips.map(chip => chip.key).sort(), Object.keys(selection).filter(key => !["stage", "reason"].includes(key)).sort());
  assert.ok(chips.every(chip => chip.label.includes(": ")));
  assert.deepEqual(postponementFilterChips(emptyPostponementSelection, "", ""), []);
});

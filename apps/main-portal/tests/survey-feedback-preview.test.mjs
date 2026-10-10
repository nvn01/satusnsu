import assert from "node:assert/strict";
import { test } from "node:test";
import { surveyFeedbackPreview } from "../src/lib/survey-feedback-preview.ts";

test("feedback sample keeps original text, includes detailed topics, and does not change source rows", () => {
  const row = (day, order, text, topic) => ({ cells: [day, "Massa", order, text, topic] });
  const input = [
    row("2026-09-23", "E-1", "Baik", "Pelayanan umum"),
    row("2026-09-22", "E-2", " baik ", "Pelayanan umum"),
    row("2026-09-21", "E-3", "Bagus", "Pelayanan umum"),
    row("2026-09-20", "E-4", "Masukan tentang waktu", "Waktu penyelesaian"),
    row("2026-09-19", "E-5", "Masukan yang belum ditinjau", "Belum dikelompokkan"),
    row("2026-09-18", "E-6", "Masukan tentang komunikasi", "Komunikasi & informasi"),
    row("2026-09-17", "E-7", "Masukan tentang alat", "Peralatan & fasilitas"),
  ];
  const before = structuredClone(input);
  const selected = surveyFeedbackPreview(input);
  assert.deepEqual(input, before);
  assert.equal(selected.length, 5);
  assert.equal(selected.filter(row => row.cells[4] === "Pelayanan umum").length, 1);
  assert.ok(selected.includes(input[4]));
  assert.equal(selected[0], input[0]);
  for (const row of selected) assert.ok(input.includes(row));
  assert.deepEqual(surveyFeedbackPreview([]), []);
  assert.deepEqual(surveyFeedbackPreview(input.slice(0, 3)), [input[0], input[2]]);
});

import assert from "node:assert/strict";
import test from "node:test";
import { jakartaCalendarDate, monthWeeks, scheduleCost, schedulePeriod, scheduledYear, shiftCalendarMonth, upcomingRecalibrations, visibleSchedules } from "../src/lib/recalibration-calendar.ts";

test("calendar keeps source precision, including a known zero cost", () => {
  assert.equal(schedulePeriod({ dueAt: "", dueYear: 2026 }), "2026 · Bulan belum tercatat");
  assert.equal(schedulePeriod({ dueAt: "", dueYear: 2026, month: 8 }), "Agustus 2026");
  assert.equal(scheduledYear({ dueAt: "2027-04-17", dueYear: 0 }), 2027);
  assert.equal(schedulePeriod({ dueAt: "", dueYear: 0 }), "Periode belum tercatat");
  assert.equal(scheduleCost(0), "Rp0");
  assert.equal(scheduleCost(null), "Belum tercatat");
});

test("calendar lists one card per group and orders known dates before year-only plans", () => {
  const record = { dueAt: "", dueYear: 2026, state: "PLANNED", name: "Standar", specification: "", labName: "Massa", members: [] };
  const entries = [
    { ...record, id: "year" },
    { ...record, id: "month", month: 8 },
    { ...record, id: "date", dueAt: "2026-08-08", dueYear: 0 },
    { ...record, id: "unknown", dueYear: 0, members: [{ name: "Pembanding" }, { name: "Standar kedua" }] },
  ];
  assert.deepEqual(visibleSchedules(entries, "PLANNED", "").map(item => item.id), ["date", "month", "year", "unknown"]);
  assert.deepEqual(visibleSchedules(entries, "", "pembanding").map(item => item.id), ["unknown"]);
  assert.deepEqual(visibleSchedules(entries, "IN_PROGRESS", ""), []);
});

test("month grid starts on Monday and preserves leap days and month boundaries", () => {
  const weeks = monthWeeks({ year: 2024, month: 2 });
  assert.deepEqual(weeks[0], [null, null, null, "2024-02-01", "2024-02-02", "2024-02-03", "2024-02-04"]);
  assert.equal(weeks.flat().filter(Boolean).length, 29);
  assert.equal(weeks.at(-1)[3], "2024-02-29");
  assert.deepEqual(shiftCalendarMonth({ year: 2026, month: 12 }, 1), { year: 2027, month: 1 });
  assert.equal(jakartaCalendarDate(new Date("2026-11-08T18:00:00Z")), "2026-11-09");
});

test("nearest agenda crosses years and uses only dated active schedules", () => {
  const items = [
    { id: "year-only", dueAt: "", dueYear: 2026, state: "PLANNED" },
    { id: "month-only", dueAt: "", dueYear: 2026, month: 12, state: "PLANNED" },
    { id: "past", dueAt: "2026-12-29", state: "PLANNED" },
    { id: "reported", dueAt: "2026-12-31", state: "REALIZATION_REPORTED" },
    { id: "cancelled", dueAt: "2026-12-31", state: "CANCELLED" },
    { id: "next-year", dueAt: "2027-01-02", state: "IN_PROGRESS" },
    { id: "today", dueAt: "2026-12-30", state: "PLANNED" },
  ];
  assert.deepEqual(upcomingRecalibrations(items, "2026-12-30").map(item => item.id), ["today", "next-year"]);
});

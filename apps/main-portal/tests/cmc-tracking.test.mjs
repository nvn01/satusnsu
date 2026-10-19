import test from "node:test";
import assert from "node:assert/strict";
import { cmcCurrent, cmcBase, cmcDate, cmcSourceLink, cmcQuery } from "../src/lib/cmc-tracking.ts";

test("historical evidence does not override current status or create a second identity", () => {
  const record = { id: "stable-uuid", events: [{ status: "PUBLISHED", setsCurrent: true }, { status: "JCRB_REVIEW", setsCurrent: false }] };
  assert.equal(cmcCurrent(record).status, "PUBLISHED");
  assert.equal(cmcCurrent({ events: [] }), undefined);
  assert.equal(cmcBase("APMP-M-ID-00000LU4-2"), cmcBase("APMP-M-ID-00000LU4-A"));
  assert.equal(cmcBase("APMP-M-ID-00000LU4-0"), null);
  assert.equal(cmcBase("Force 2026"), null);
});
test("unknown dates stay unknown and source references cannot execute code", () => {
  assert.equal(cmcDate(null), "Belum diketahui");
  assert.equal(cmcDate("garbage"), "Belum diketahui");
  assert.equal(cmcSourceLink("javascript:alert(1)"), null);
  assert.equal(cmcSourceLink("https://user:password@example.test"), null);
  assert.equal(cmcSourceLink("CMC Submission!E6:F6"), null);
  assert.equal(cmcSourceLink("https://www.bipm.org/en/cipm-mra/kcdb-help"), "https://www.bipm.org/en/cipm-mra/kcdb-help");
});
test("detail and filter navigation preserve year, lab, status and search independently of event dates", () => {
  const q = cmcQuery({ year: "2025", lab: "massa", q: "Force", status: "PUBLISHED", p: "2" }, "mrb", { page: "1" });
  assert.equal(q.get("year"), "2025"); assert.equal(q.get("lab"), "massa"); assert.equal(q.get("status"), "PUBLISHED"); assert.equal(q.get("q"), "Force"); assert.equal(q.get("directorate"), "mrb"); assert.equal(q.has("page"), false);
  assert.equal(cmcQuery({ year: "", lab: "" }, "").get("year"), "0");
});

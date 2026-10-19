import test from "node:test";
import assert from "node:assert/strict";
import { feedbackQuery, feedbackAPIQuery, validateFeedbackDraft, feedbackLabels } from "../src/lib/feedback-followup.ts";

test("feedback detail links retain source year, laboratory, search, status and register page", () => {
  const q = feedbackQuery({ year: "2026", lab: "massa", status: "RESPONDED", q: "alat", p: "2", explore: "register" }, "mrb", { feedback: "a".repeat(64) });
  assert.equal(q.get("p"), "2"); assert.equal(q.get("year"), "2026"); assert.equal(q.get("status"), "RESPONDED"); assert.equal(q.get("q"), "alat");
  const api = feedbackAPIQuery(q);
  assert.equal(api.get("field"), "massa"); assert.equal(api.get("page"), "2"); assert.equal(api.get("directorate"), "mrb");
  assert.equal(api.has("feedback"), false); assert.equal(api.has("lab"), false);
  assert.equal(feedbackQuery({ year: "0", lab: "" }, "").get("year"), "0");
});
test("reply, action and closure remain distinct and no-action decisions require a reason", () => {
  const draft = { status: "RESPONDED", assigneeId: "operator", response: "Sudah dijawab", action: "", evidence: "", notes: "" };
  assert.equal(validateFeedbackDraft(draft), "");
  assert.match(validateFeedbackDraft({ ...draft, status: "DONE" }), /tindakan/);
  assert.match(validateFeedbackDraft({ ...draft, status: "DONE", action: "Perbaikan" }), /bukti/);
  assert.equal(validateFeedbackDraft({ ...draft, status: "DONE", action: "Perbaikan", evidence: "BA-01" }), "");
  assert.match(validateFeedbackDraft({ ...draft, status: "NO_ACTION" }), /alasan/);
  assert.equal(validateFeedbackDraft({ ...draft, status: "NO_ACTION", notes: "Apresiasi; tidak meminta tindakan" }), "");
  assert.match(feedbackLabels.UNTRACKED, /Belum ada catatan/);
});

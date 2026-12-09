import test from "node:test";
import assert from "node:assert/strict";
import { completionAssetIds, completionDate, completionEligibility, completionFunctions, completionLatestDate, completionProblems, completionProofs, initialCompletionRecords } from "../src/lib/sistu-completion.ts";

const certificate = { purpose: "CERTIFICATE", documentVersionId: "certificate-v1", target: { id: "certificate-v1", kind: "DOCUMENT", hasFile: true, state: "RECORDED" } };
function plan(members) {
  return { id: "plan", laboratoryId: "massa", kind: "RECALIBRATION_PLAN", revision: 3, data: { assetId: members ? "" : "asset-a", state: "REPORTED", costRupiah: 100958000, costKind: "UNKNOWN",
    recalibration: members ? { members } : undefined, externalCalibration: { stage: "RECEIVED_LAB", dates: { receivedLab: "2026-11-26", calibrationComplete: "2026-11-25" }, costs: { calibration: null }, proofs: [{ purpose: "CERTIFICATE", documentVersionId: "certificate-v1" }] } }, workflowEvidence: [certificate] };
}
function detail(id = "asset-a", functions = []) { return { item: { id, revision: 7, laboratoryId: "massa", state: "DRAFT", serial: id }, canEdit: true, calibrations: functions.map(name => ({ function: name })) }; }
function reviewed(item, details) { return initialCompletionRecords(item, details).map(row => ({ ...row, function: "Tekanan", calibratedAt: "2026-11-25", certificate: "SERT-123", documentVersionId: "certificate-v1" })); }

test("eligibility requires persisted received stage/date, stored certificate bytes, and complete asset links", () => {
  const item = plan();
  assert.deepEqual(completionEligibility(item).issues, []);
  for (const changed of [
    { ...item, data: { ...item.data, externalCalibration: { ...item.data.externalCalibration, stage: "CALIBRATION_COMPLETE" } } },
    { ...item, data: { ...item.data, assetId: "" } },
    { ...item, data: { ...item.data, externalCalibration: { ...item.data.externalCalibration, dates: { receivedLab: "2026" } } } },
    { ...item, workflowEvidence: [{ ...certificate, target: { ...certificate.target, hasFile: false } }] },
    { ...item, workflowEvidence: [{ ...certificate, target: { ...certificate.target, state: "ARCHIVED" } }] },
    { ...item, workflowEvidence: [{ ...certificate, purpose: "QUOTATION" }] },
    { ...item, completion: { id: "already-completed" } },
  ]) assert.ok(completionEligibility(changed).issues.length);
});

test("saved processes with omitted empty proofs stay readable and cannot use an unpinned certificate", () => {
  for (const stage of ["UNKNOWN", "PLANNING", "QUOTATION", "OUTBOUND_SHIPPING", "CALIBRATION", "CALIBRATION_COMPLETE", "CERTIFICATE_ISSUED", "RETURN_SHIPPING", "RECEIVED_LAB"]) {
    for (const proofs of [undefined, null, []]) {
      const item = plan();
      item.data.externalCalibration.stage = stage;
      // The Go API serializes an empty proof list with json:"proofs,omitempty".
      if (proofs === undefined) delete item.data.externalCalibration.proofs;
      else item.data.externalCalibration.proofs = proofs;
      const before = JSON.stringify(item);
      assert.deepEqual(completionProofs(item), [], "An active evidence option alone is not a pinned plan proof");
      const eligibility = completionEligibility(item);
      assert.ok(eligibility.issues.some(issue => issue.includes("bukti Sertifikat")), "Missing proofs must still block completion");
      assert.deepEqual(eligibility.proofs, []);
      assert.equal(JSON.stringify(item), before, "Reading eligibility must not rewrite the saved process/source");
    }
  }
  for (const dates of [undefined, null]) {
    const item = plan();
    item.data.externalCalibration.dates = dates;
    assert.ok(completionEligibility(item).issues.some(issue => issue.includes("tanggal Diterima lab")), "A partial process cannot supply a missing receipt date");
  }
});

test("group assets are deduplicated without selecting or generating historical functions", () => {
  const item = plan([{ assetId: "asset-a" }, { assetId: "asset-a" }, { assetId: "asset-b" }]);
  const details = [detail("asset-a", ["Tekanan", "Massa", "Tekanan"]), detail("asset-b")];
  assert.deepEqual(completionAssetIds(item), ["asset-a", "asset-b"]);
  assert.deepEqual(completionFunctions(details[0]), ["Tekanan", "Massa"]);
  const before = JSON.stringify(item), rows = initialCompletionRecords(item, details);
  assert.equal(rows.length, 2);
  assert.ok(rows.every(row => row.function === "" && row.dueAt === "" && row.certificate === "" && row.documentVersionId === "" && row.provider === "" && row.result === ""));
  assert.ok(rows.every(row => row.calibratedAt === "" && row.assetRevision === 7), "PIC enters the exact date even when a workflow date is known");
  assert.equal(JSON.stringify(item), before, "Default preparation cannot modify source amounts or workflow data");
  item.data.externalCalibration.dates.calibrationComplete = "";
  assert.equal(initialCompletionRecords(item, details)[0].calibratedAt, "", "Received date never supplies a calibration date");
});

test("manual optional due date preserves blank and rejects invalid or earlier dates", () => {
  const item = plan(), details = [detail()], rows = reviewed(item, details);
  assert.deepEqual(completionProblems(item, details, rows, true, "PIC reviewed"), []);
  assert.equal(rows[0].dueAt, "");
  for (const dueAt of ["2026-11-24", "2027", "2027-02-29"]) assert.ok(completionProblems(item, details, [{ ...rows[0], dueAt }], true, "Reviewed").length);
  assert.deepEqual(completionProblems(item, details, [{ ...rows[0], dueAt: "2027-11-25" }], true, "Reviewed"), []);
  assert.equal(completionDate("2024-02-29"), true); assert.equal(completionDate("2026-02-29"), false);
});

test("every linked asset needs coverage and each selected function is distinct per asset", () => {
  const item = plan([{ assetId: "asset-a" }, { assetId: "asset-b" }]), details = [detail("asset-a", ["Tekanan", "Massa"]), detail("asset-b")];
  const rows = reviewed(item, details);
  assert.ok(completionProblems(item, details, rows.slice(0, 1), true, "Reviewed").length);
  assert.ok(completionProblems(item, details, [...rows, { ...rows[0], function: " tekanan " }], true, "Reviewed").length);
  assert.deepEqual(completionProblems(item, details, [...rows, { ...rows[0], function: "Massa" }], true, "Reviewed"), []);
  assert.ok(completionProblems(item, details, [{ ...rows[0], function: "" }, rows[1]], true, "Reviewed").length);
  assert.ok(completionProblems(item, details, [...rows, { ...rows[0], assetId: "foreign-asset" }], true, "Reviewed").length);
});

test("actual date cannot follow persisted receipt or known certificate issue date", () => {
  const item = plan(), details = [detail()], rows = reviewed(item, details);
  assert.equal(completionLatestDate(item), "2026-11-26");
  assert.ok(completionProblems(item, details, [{ ...rows[0], calibratedAt: "2026-11-27" }], true, "Reviewed").length);
  item.data.externalCalibration.dates.certificateIssued = "2026-11-24";
  assert.equal(completionLatestDate(item), "2026-11-24");
  assert.ok(completionProblems(item, details, rows, true, "Reviewed").length);
  assert.deepEqual(completionProblems(item, details, [{ ...rows[0], calibratedAt: "2026-11-24" }], true, "Reviewed"), []);
});

test("explicit review, certificate number, pinned proof, asset revision and lab permission are required", () => {
  const item = plan(), details = [detail()], rows = reviewed(item, details);
  assert.ok(completionProblems(item, details, rows, false, "Reviewed").length);
  assert.ok(completionProblems(item, details, rows, true, " ").length);
  for (const patch of [{ certificate: "" }, { documentVersionId: "latest-unpinned" }, { assetRevision: 6 }, { calibratedAt: "2026" }]) assert.ok(completionProblems(item, details, [{ ...rows[0], ...patch }], true, "Reviewed").length);
  for (const changed of [{ ...details[0], canEdit: false }, { ...details[0], item: { ...details[0].item, laboratoryId: "other-lab" } }, { ...details[0], item: { ...details[0].item, state: "ARCHIVED" } }]) assert.ok(completionProblems(item, [changed], rows, true, "Reviewed").length);
});

test("general whole-asset function is allowed only once for an asset without historical functions", () => {
  const item = plan(), details = [detail()], rows = reviewed(item, details).map(row => ({ ...row, function: "" }));
  assert.deepEqual(completionProblems(item, details, rows, true, "Reviewed"), []);
  assert.ok(completionProblems(item, details, [...rows, { ...rows[0], function: "Massa" }], true, "Reviewed").length);
});

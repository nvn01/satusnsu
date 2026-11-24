import test from "node:test";
import assert from "node:assert/strict";
import { emptyMaintenance, maintenanceAssetChoices, recalibrationIdentityDifferences, recalibrationLinkCoverage, recalibrationPlanHref } from "../src/lib/sistu-maintenance.ts";
import { changeSubscopeFilter } from "../src/lib/sistu-subscopes.ts";

const asset = (id, fields = {}) => ({ id, name: "Standar inventaris", assetCode: "INV-" + id, manufacturer: "Pabrikan", model: "M-1", serial: "SN-" + id, location: "R.052", state: "RECORDED", ...fields });

test("inventory search filters existing identities and never discards a stored selection", () => {
  const assets = [asset("one", { name: "Vacuum Gauge" }), asset("two", { name: "Vacuum Gauge", serial: "EXACT-222" }), asset("archived", { state: "ARCHIVED" })];
  assert.deepEqual(maintenanceAssetChoices(assets, "vacuum").map(value => value.id), ["one", "two"]);
  assert.deepEqual(maintenanceAssetChoices(assets, "exact-222").map(value => value.id), ["two"]);
  assert.deepEqual(maintenanceAssetChoices(assets, "not found", "one").map(value => value.id), ["one"]);
  assert.deepEqual(maintenanceAssetChoices(assets, "", "archived").map(value => value.id), ["one", "two", "archived"]);
  assert.deepEqual(maintenanceAssetChoices(assets, "SN-archived"), [], "Archived assets are evidence for existing links, not new choices");
});

test("identity differences expose source/inventory text differences without guessing a specification match", () => {
  const inventory = asset("one", { name: "Load Cell", manufacturer: "HBM", serial: "SER-123" });
  assert.deepEqual(recalibrationIdentityDifferences({ name: " load cell ", manufacturer: "hbm", serial: "SER-123" }, inventory), []);
  assert.deepEqual(recalibrationIdentityDifferences({ name: "Load Cell sumber", manufacturer: "Pabrikan sumber", serial: "SER-999" }, inventory), ["Nama", "Merek", "Nomor seri"]);
  assert.deepEqual(recalibrationIdentityDifferences({ name: "", manufacturer: "", serial: "" }, inventory), [], "Unknown source identity is not a conflicting value");
});

test("group link coverage counts source rows while preserving one plan and its literal cost", () => {
  const data = { ...emptyMaintenance(), name: "Molbloc-L sumber", costRupiah: 0, assetId: "", recalibration: { members: [
    { name: "Molbloc-L fungsi 1", assetId: "same-asset", specification: "100 sccm" },
    { name: "Molbloc-L fungsi 2", assetId: "same-asset", specification: "1 slm" },
    { name: "Molbloc-L fungsi 3", specification: "10 slm" },
    { name: "Molbloc-L fungsi 4", assetId: "other-asset", specification: "100 slm" },
  ] } };
  assert.deepEqual(recalibrationLinkCoverage(data), { total: 4, linked: 3 });
  assert.equal(data.costRupiah, 0);
  assert.deepEqual(data.recalibration.members.map(member => member.specification), ["100 sccm", "1 slm", "10 slm", "100 slm"]);
  assert.deepEqual(recalibrationLinkCoverage({ ...emptyMaintenance(), costRupiah: null }), { total: 1, linked: 0 });
  assert.deepEqual(recalibrationLinkCoverage({ ...emptyMaintenance(), assetId: "asset" }), { total: 1, linked: 1 });
});

test("asset-to-plan navigation retains the laboratory and scope, then clears stale asset identity", () => {
  const context = new URLSearchParams({ lab: "wrong-lab", year: "2026", subscope: "gaya-torsi", measurement: "torsi", asset: "old-asset", tab: "calibration", p: "4", q: "old-search" });
  const href = new URL(recalibrationPlanHref("lab-massa", "plan-2026", context), "https://portal.test");
  assert.equal(href.pathname, "/sistu/equipment");
  assert.deepEqual(Object.fromEntries(href.searchParams), { lab: "lab-massa", year: "2026", subscope: "gaya-torsi", measurement: "torsi", view: "maintenance", kind: "RECALIBRATION_PLAN", plan: "plan-2026" });
  assert.equal(changeSubscopeFilter(href.searchParams, "lab", "lab-panjang").has("plan"), false);
});

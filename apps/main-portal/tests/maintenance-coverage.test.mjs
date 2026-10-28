import test from "node:test";
import assert from "node:assert/strict";
import { maintenanceAmount, emptyMaintenance } from "../src/lib/sistu-maintenance.ts";
import { customerCMCRatio, customerCMCCategories } from "../src/lib/customer-cmc.ts";

test("unknown maintenance cost and explicit zero stay distinct", () => {
  assert.equal(maintenanceAmount(null), "Belum tersedia");
  assert.notEqual(maintenanceAmount(0), "Belum tersedia");
  const data = emptyMaintenance();
  assert.equal(data.costRupiah, null);
  assert.equal(data.assetId, "");
  assert.equal(data.dueAt, "");
  assert.equal(data.dueYear, 0);
});
test("coverage ratio states its denominator and does not fill no-review with zero", () => {
  assert.equal(customerCMCRatio(0, 0), "Belum tersedia");
  assert.equal(customerCMCRatio(1, 4), "25%");
  assert.notEqual(customerCMCCategories.UNREVIEWED, customerCMCCategories.CONFIRMED_GAP);
  assert.notEqual(customerCMCCategories.STALE, customerCMCCategories.VERIFIED);
});

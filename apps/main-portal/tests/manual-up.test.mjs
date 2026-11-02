import test from "node:test";
import assert from "node:assert/strict";
import { manualUpEmpty, manualUpMoney, manualUpQuery, manualUpSafeURL } from "../src/lib/manual-up.ts";
test("manual UP preserves unknown source dates and confirmed zero", () => {
 const data = manualUpEmpty(2025); assert.equal(data.sourceYear, 2025); assert.equal(data.registeredAt, ""); assert.equal(data.authorizedAt, ""); assert.equal(data.billedRupiah, null);
 assert.equal(manualUpMoney(""), null); assert.equal(manualUpMoney("0"), 0); assert.equal(manualUpMoney("45000"), 45000);
 for (const value of ["-1", "NaN", "2.5", "9007199254740992"]) assert.throws(() => manualUpMoney(value));
});
test("manual UP filter encodes literal input and source links reject credentials", () => {
 const query = new URLSearchParams(manualUpQuery("lab-id", "2026", "DRAFT", "A&B", 2)); assert.equal(query.get("search"), "A&B"); assert.equal(query.get("page"), "2"); assert.equal(query.get("lab"), "lab-id");
 assert.equal(manualUpSafeURL("javascript:alert(1)"), undefined); assert.equal(manualUpSafeURL("https://user:pass@example.org/"), undefined); assert.equal(manualUpSafeURL("https://example.org/source"), "https://example.org/source");
});

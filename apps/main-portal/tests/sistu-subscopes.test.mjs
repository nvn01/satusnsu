import test from "node:test";
import assert from "node:assert/strict";
import { changeSubscopeFilter, scopeParameters, sistuScopeHref, preserveSubscopeHref, scopeOptions, measurementOptions, mappingChoices, elapsedDays, monthlyServiceTotals } from "../src/lib/sistu-subscopes.ts";
import { cmcQuery } from "../src/lib/cmc-tracking.ts";

test("canonical scope navigation retains only relevant scope and resets stale identities", () => {
  const current = new URLSearchParams({ lab: "lab-a", year: "2026", subscope: "gaya-torsi", measurement: "torsi", record: "old", q: "private search", field: "source label" });
  assert.equal(sistuScopeHref("capabilities", current, { view: "methods" }), "/sistu/capabilities?lab=lab-a&year=2026&subscope=gaya-torsi&measurement=torsi&view=methods");
  assert.deepEqual(scopeParameters(current), { subscope: "gaya-torsi", measurement: "torsi" });
  const next = changeSubscopeFilter(current, "subscope", "aliran");
  assert.equal(next.get("measurement"), null);
  assert.equal(next.get("record"), null);
  assert.equal(next.get("field"), null);
  assert.equal(next.get("lab"), "lab-a");
  const other = changeSubscopeFilter(current, "lab", "lab-b");
  assert.equal(other.get("subscope"), null);
  assert.equal(other.get("measurement"), null);
  const directorate = changeSubscopeFilter(current, "directorate", "tk");
  assert.equal(directorate.get("subscope"), null);
  assert.equal(directorate.get("measurement"), null);
  assert.equal(preserveSubscopeHref("/sistu/documents?lab=lab-a&document=version-parent", current), "/sistu/documents?lab=lab-a&document=version-parent&subscope=gaya-torsi&measurement=torsi");
  assert.equal(preserveSubscopeHref("https://example.test/source", current), "https://example.test/source");
});

test("embedded CMC navigation and exports retain canonical selection", () => {
  const query = cmcQuery({ lab: "lab-a", year: "2026", subscope: "aliran", measurement: "aliran" }, "", { page: "2" });
  assert.equal(query.get("subscope"), "aliran");
  assert.equal(query.get("measurement"), "aliran");
  assert.equal(query.get("page"), "2");
  assert.equal(query.get("lab"), "lab-a");
});

test("taxonomy choices respect laboratory and parent group without title inference", () => {
  const options = [
    { laboratoryId: "a", code: "gaya-torsi", name: "Gaya & Torsi", measurements: [{ code: "gaya", name: "Gaya" }, { code: "torsi", name: "Torsi" }] },
    { laboratoryId: "b", code: "aliran", name: "Aliran", measurements: [{ code: "aliran", name: "Aliran" }] },
  ];
  assert.equal(scopeOptions(options, "a").length, 1);
  assert.deepEqual(measurementOptions(options, "a", "gaya-torsi").map(r => r.code), ["gaya", "torsi"]);
  assert.deepEqual(measurementOptions(options, "a", "aliran"), []);
  assert.deepEqual(mappingChoices(options, "a", ["gaya-torsi"], ["torsi", "aliran"]), { subscopes: ["gaya-torsi"], measurements: ["torsi"] });
});

test("missing elapsed time differs from observed zero and month cohorts stay separate", () => {
  assert.equal(elapsedDays(null), "Belum dapat dihitung");
  assert.equal(elapsedDays(0), "0 hari");
  assert.equal(elapsedDays(2.5), "2,5 hari");
  const rows = [{ laboratoryId: "a", code: "massa", name: "Massa", year: 2026, month: 1, requests: 4, certificates: 2 }, { laboratoryId: "a", code: "tekanan", name: "Tekanan", year: 2026, month: 1, requests: 3, certificates: 6 }, { laboratoryId: "b", code: "massa", name: "Massa", year: 2025, month: 1, requests: 1, certificates: 0 }];
  assert.deepEqual(monthlyServiceTotals(rows), [{ year: 2025, month: 1, requests: 1, certificates: 0 }, { year: 2026, month: 1, requests: 7, certificates: 8 }]);
});

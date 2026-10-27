import test from "node:test";
import assert from "node:assert/strict";
import { environmentGroups, environmentRooms, recentHref, recordedSistuLabCount } from "../src/lib/sistu-overview.ts";

const emptyLab = id => ({ id, equipment: 0, personnel: 0, documents: 0, series: 0 });
const emptySubscope = laboratoryId => ({ laboratoryId, capabilities: { scopes: 0, methods: 0, assurance: 0 }, support: { assets: 0, personnel: 0, documents: 0, environmentSeries: 0, cmc: 0, quality: 0, insitu: 0 }, services: { requests: 0, certificates: 0 } });

test("recorded Sistu labs include capability-only labs once and exclude service-only or unauthorized labs", () => {
 const scope = emptySubscope("a"); scope.capabilities.scopes = 13;
 const method = emptySubscope("a"); method.capabilities.methods = 2;
 const service = emptySubscope("b"); service.services = { requests: 40, certificates: 30 };
 const outside = emptySubscope("outside"); outside.capabilities.scopes = 10;
 assert.equal(recordedSistuLabCount({ labs: [emptyLab("a"), emptyLab("b")], subscopes: { rows: [scope, method, service, outside] } }), 1);
});

test("each recorded support and capability kind counts without requiring equipment", () => {
 for (const [group, keys] of [["capabilities", ["scopes", "methods", "assurance"]], ["support", ["assets", "personnel", "documents", "environmentSeries", "cmc", "quality", "insitu"]]]) {
  for (const key of keys) {
   const row = emptySubscope("a"); row[group][key] = 1;
   assert.equal(recordedSistuLabCount({ labs: [emptyLab("a")], subscopes: { rows: [row] } }), 1, group + "." + key);
  }
 }
});

test("recorded Sistu lab count falls back to existing support and deduplicates combined records", () => {
 const equipment = { ...emptyLab("a"), equipment: 1 };
 const personnel = { ...emptyLab("b"), personnel: 1 };
 assert.equal(recordedSistuLabCount({ labs: [equipment, personnel, emptyLab("c")] }), 2);
 const row = emptySubscope("a"); row.capabilities.methods = 1;
 assert.equal(recordedSistuLabCount({ labs: [equipment, personnel], subscopes: { rows: [row, row] } }), 2);
 assert.equal(recordedSistuLabCount({ labs: [], subscopes: { rows: [row] } }), 0);
});

test("same room name in different labs and units stays separate", () => {
 const rows = [{ laboratoryId: "a", room: "R.051", parameter: "PRESSURE", unit: "Pa" }, { laboratoryId: "b", room: "R.051", parameter: "PRESSURE", unit: "Pa" }, { laboratoryId: "a", room: "R.051", parameter: "PRESSURE", unit: "hPa" }];
 const rooms = environmentRooms(rows, [{ id: "a", name: "Massa" }, { id: "b", name: "Panjang" }]);
 assert.deepEqual(rooms, [{ key: "a|R.051", label: "Massa · R.051" }, { key: "b|R.051", label: "Panjang · R.051" }]);
 assert.equal(environmentGroups(rows, "a|R.051").length, 2);
 assert.equal(environmentGroups(rows, "b|R.051").length, 1);
 assert.deepEqual(environmentGroups([], "a|R.051"), []);
});
test("cross-process links keep object, lab, pinned version and environmental cohort", () => {
 const row = { laboratoryId: "a", objectId: "id", versionId: "edition-a", objectKind: "INSITU" };
 const insitu = new URL(recentHref(row), "https://example.test");
 assert.equal(insitu.pathname, "/sistu/equipment"); assert.equal(insitu.searchParams.get("view"), "insitu"); assert.equal(insitu.searchParams.get("work"), "id"); assert.equal(insitu.searchParams.get("version"), "edition-a");
 const env = new URL(recentHref({ ...row, objectKind: "ENVIRONMENT", year: 2025, month: 9, parameter: "DENSITY", room: "R.051 & R.052" }), "https://example.test");
 assert.equal(env.searchParams.get("year"), "2025"); assert.equal(env.searchParams.get("month"), "9"); assert.equal(env.searchParams.get("room"), "R.051 & R.052"); assert.equal(env.searchParams.get("lab"), "a");
 const scope = new URL(recentHref({ ...row, objectKind: "SCOPE" }), "https://example.test"); assert.equal(scope.searchParams.get("view"), "scopes"); assert.equal(scope.searchParams.get("record"), "id"); assert.equal(scope.searchParams.get("version"), "edition-a");
});

import test from "node:test";
import assert from "node:assert/strict";
import { environmentGroups, environmentRooms, recentHref } from "../src/lib/sistu-overview.ts";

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

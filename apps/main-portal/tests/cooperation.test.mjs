import test from "node:test";
import assert from "node:assert/strict";
import { cooperationPeople, cooperationTimeline, cooperationMatchesQuery, newCooperationData } from "../src/lib/cooperation.ts";
import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";
const source = readFileSync(new URL("../src/lib/executive-pages.ts", import.meta.url), "utf8").replace('from "./analysis-pages.ts"', `from ${JSON.stringify(new URL("../src/lib/analysis-pages.ts", import.meta.url).href)}`);
const { pagesForProfile, navigationForProfile } = await import("data:text/javascript;base64," + Buffer.from(stripTypeScriptTypes(source)).toString("base64"));

test("a multi-committee person is counted once within the source scope", () => {
  const rows = [
    { kind: "REPRESENTATION", scope: "SNSU", current: { data: { person: "Same person", subjectId: "one" } } },
    { kind: "REPRESENTATION", scope: "SNSU", current: { data: { person: "Same person", subjectId: "one" } } },
    { kind: "REPRESENTATION", scope: "SNSU_TK", current: { data: { person: "Other person", subjectId: "two" } } },
  ];
  assert.deepEqual(cooperationPeople(rows, "SNSU"), [{ id: "one", name: "Same person" }]);
  assert.deepEqual(cooperationPeople(rows, "SNSU_MRB"), []);
});
test("calendar positions use elapsed dates rather than evenly spaced text labels", () => {
  const scale = cooperationTimeline([{ start: "2025-12-08", end: "2030-12-08" }]);
  assert.equal(scale.first, 2025); assert.equal(scale.last, 2030);
  assert.equal(scale.position("2025-01-01"), 0); assert.equal(scale.position("2031-01-01"), 100);
  assert.ok(Math.abs(scale.position("2026-01-01") - 100 / 6) < .05);
  assert.equal(cooperationTimeline([{ start: "", end: "" }]), null);
});
test("register search uses literal source values, without matching JSON property names", () => {
  const data = { ...newCooperationData("AGREEMENT"), title: 'Mitra <A> "B"' };
  assert.equal(cooperationMatchesQuery(data, '  <A> "B"  '), true);
  assert.equal(cooperationMatchesQuery(data, "partnerNumber"), false);
});
test("operators have one workspace; director pages retain bookmarks and exclude management", () => {
  assert.deepEqual(pagesForProfile("cooperation").map(p => `${p.section}/${p.slug}`), ["cooperation/manage"]);
  assert.equal(navigationForProfile("cooperation").length, 1);
  for (const profile of ["mrb", "tk", "deputy"]) {
    const pages = pagesForProfile(profile).filter(p => p.section === "cooperation");
    assert.equal(pages.length, 3); assert.equal(pages.some(p => p.slug === "manage"), false);
  }
  for (const profile of ["lab", "service"]) assert.equal(pagesForProfile(profile).some(p => p.section === "cooperation"), false);
});

import test from "node:test";
import assert from "node:assert/strict";
import { cmcWorkspaceHref, evidenceDestination } from "../src/lib/sistu-capabilities.ts";

test("evidence drill-down retains the selected capability version and laboratory", () => {
 const target = { id: "older-version", parentId: "same-method", kind: "METHOD" };
 const link = new URL(evidenceDestination(target, "lab-massa"), "https://example.invalid");
 assert.equal(link.pathname, "/sistu/capabilities");
 assert.equal(link.searchParams.get("record"), "same-method");
 assert.equal(link.searchParams.get("version"), "older-version");
 assert.equal(link.searchParams.get("lab"), "lab-massa");
 assert.equal(link.searchParams.get("view"), "methods");
 for (const [kind, view] of [["ASSURANCE", "assurance"], ["SCOPE", "scopes"]]) {
  assert.equal(new URL(evidenceDestination({ ...target, kind }, "lab-massa"), "https://example.invalid").searchParams.get("view"), view);
 }
});

test("evidence returns to the operational source with its proper identity", () => {
 for (const [kind, page, key] of [["DOCUMENT", "documents", "document"], ["CALIBRATION", "equipment", "asset"], ["COMPETENCE", "personnel", "person"], ["ENVIRONMENT", "environment", "series"]]) {
  const url = new URL(evidenceDestination({ kind, id: "proof", parentId: "source" }, "lab"), "https://example.invalid");
  assert.equal(url.pathname, "/sistu/" + page); assert.equal(url.searchParams.get(key), "source");
 }
});

test("legacy CMC bookmarks retain filters and resolve only a permitted laboratory", () => {
 const initial = { lab: "massa", year: "2025", cmc: "same-cmc-id", status: "UNDER_REVIEW", q: "CMC & older revision", p: "2" };
 const labs = [{ id: "massa-id", code: "SNSU-MASSA" }, { id: "panjang-id", code: "SNSU-PANJANG" }];
 const url = new URL(cmcWorkspaceHref(initial, labs), "https://example.invalid");
 assert.equal(url.pathname, "/sistu/capabilities"); assert.equal(url.searchParams.get("view"), "cmc"); assert.equal(url.searchParams.get("lab"), "massa-id");
 for (const key of ["year", "cmc", "status", "q", "p"]) assert.equal(url.searchParams.get(key), initial[key]);
 assert.equal(new URL(cmcWorkspaceHref({ ...initial, lab: "not-granted" }, labs), "https://example.invalid").searchParams.get("lab"), "massa-id");
});

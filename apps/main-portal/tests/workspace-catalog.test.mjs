import assert from "node:assert/strict";
import test from "node:test";
import { workspaceCatalog } from "../src/lib/sistu-register.ts";

const select = (section, query = "", linking = false) => workspaceCatalog(section, new URLSearchParams(query), linking);

test("detail routes request only the register needed by the active editor", () => {
  assert.equal(select("equipment", "asset=x"), "access");
  assert.equal(select("equipment", "asset=x", true), "documents");
  assert.equal(select("documents", "document=y"), "access");
  assert.equal(select("equipment", "view=maintenance"), "access");
  for (const id of ["plan", "record"]) assert.equal(select("equipment", "view=maintenance&" + id + "=x"), "assets");
});

test("workspace projections retain both field lists and all required pickers", () => {
  assert.equal(select("environment"), "");
  assert.equal(select("equipment"), "assets");
  assert.equal(select("documents"), "documents");
  for (const name of ["quality", "capabilities"]) assert.equal(select(name), "access");
  assert.equal(select("equipment", "view=insitu"), "access");
  assert.equal(select("personnel"), "documents");
  assert.equal(select("documents", "view=folders"), "documents");
  assert.equal(select("documents", "view=sources"), "access");
});

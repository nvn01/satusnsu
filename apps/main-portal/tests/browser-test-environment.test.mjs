import test from "node:test";
import assert from "node:assert/strict";
import { assertBrowserTestEnvironment } from "./browser-test-environment.mjs";

test("fixture browsers require explicit CI or local mode", () => {
  assert.throws(() => assertBrowserTestEnvironment(["http://127.0.0.1:3418"], {}), /explicitly opt in/);
  assert.equal(assertBrowserTestEnvironment(["http://127.0.0.1:3418", "http://localhost:8080"], { SATUSNSU_LOCAL_TESTS: "true" }), "local");
  assert.equal(assertBrowserTestEnvironment(["http://127.0.0.1:3418"], { GITHUB_ACTIONS: "true" }), "ci");
});

test("fixture browsers reject non-local targets in both modes", () => {
  for (const env of [{ SATUSNSU_LOCAL_TESTS: "true" }, { GITHUB_ACTIONS: "true" }]) {
    for (const origin of ["https://data.satusnsu.site", "http://example.com", "http://localhost.example.com", "https://localhost"]) {
      assert.throws(() => assertBrowserTestEnvironment([origin], env), /loopback/);
    }
    assert.throws(() => assertBrowserTestEnvironment([], env), /loopback/);
  }
});

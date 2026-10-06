import assert from "node:assert/strict";
import { test } from "node:test";

async function withBrowser(path, response, run) {
  const previousWindow = globalThis.window;
  const previousFetch = globalThis.fetch;
  const redirects = [];
  globalThis.window = { location: { pathname: path, replace: value => redirects.push(value) } };
  globalThis.fetch = async () => response;
  try {
    const { apiFetch } = await import(`../src/lib/portal-api.ts?test=${Math.random()}`);
    await run(apiFetch, redirects);
  } finally {
    globalThis.window = previousWindow;
    globalThis.fetch = previousFetch;
  }
}

test("expired API and export requests redirect once without rendering an error response", async () => {
  await withBrowser("/", new Response('{"error":"Silakan masuk"}', { status: 401 }), async (apiFetch, redirects) => {
    for (const path of ["/api/table-view", "/api/analytics/mrb-performance/export"]) {
      await assert.rejects(apiFetch(path), { name: "AbortError" });
    }
    assert.deepEqual(redirects, ["/login"]);
  });
});

test("an incorrect login stays on the login form", async () => {
  const response = new Response("Incorrect password", { status: 401 });
  await withBrowser("/login", response, async (apiFetch, redirects) => {
    assert.equal(await apiFetch("/api/auth/login"), response);
    assert.deepEqual(redirects, []);
  });
});

test("valid responses, access denials, rate limits and server errors do not redirect", async () => {
  for (const status of [200, 403, 429, 503]) {
    const response = new Response("Response", { status });
    await withBrowser("/", response, async (apiFetch, redirects) => {
      assert.equal(await apiFetch("/api/table-view"), response);
      assert.deepEqual(redirects, []);
    });
  }
});

test("request cancellation retains its AbortError", async () => {
  await withBrowser("/", null, async (apiFetch, redirects) => {
    globalThis.fetch = async () => { throw new DOMException("Aborted", "AbortError"); };
    await assert.rejects(apiFetch("/api/table-view"), { name: "AbortError" });
    assert.deepEqual(redirects, []);
  });
});

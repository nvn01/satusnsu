import assert from "node:assert/strict";
import { test } from "node:test";

async function withBrowser(path, response, run) {
  const previousWindow = globalThis.window;
  const previousFetch = globalThis.fetch;
  const redirects = [];
  const url = new URL(path, "https://data.satusnsu.site");
  globalThis.window = { location: { pathname: url.pathname, search: url.search, origin: url.origin, replace: value => redirects.push(value) }, dispatchEvent: () => true };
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

test("the first browser drill-down stays on the server-rendered SPARTA publication", async () => {
  await withBrowser("/dashboard/mrb", null, async apiFetch => {
    const previous = globalThis.document;
    try {
      globalThis.document = { querySelector: selector => selector.includes("satusnsu-publication") ? { content: "42" } : null };
      globalThis.fetch = async (_input, { headers }) => {
        assert.equal(headers.get("X-Sparta-Publication"), "42");
        return new Response("changed", { headers: { "X-Sparta-Publication": "43" } });
      };
      await assert.rejects(apiFetch("/api/table-view"), /Sumber data sudah diperbarui/);
    } finally {
      if (previous === undefined) delete globalThis.document;
      else globalThis.document = previous;
    }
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

test("dashboard, detail and export carry one source version and refuse a changed publication", async () => {
  await withBrowser("/scientific/cmc", null, async apiFetch => {
    const seen = []; const events = []; let publication = "source-a";
    globalThis.window.dispatchEvent = event => { events.push(event.type); return true; };
    globalThis.fetch = async (input, init) => {
      if (String(input).includes("/telemetry/")) return new Response(null, { status: 202 });
      seen.push(new Headers(init?.headers).get("X-Sparta-Publication"));
      return new Response("data", { status: publication === "source-a" ? 200 : 409, headers: { "X-Sparta-Publication": publication } });
    };
    await apiFetch("/api/analytics/overview");
    await apiFetch("/api/table-view");
    publication = "source-b";
    await assert.rejects(apiFetch("/api/analytics/overview/export"), /Sumber data sudah diperbarui/);
    assert.deepEqual(seen, [null, "source-a", "source-a"]);
    assert.deepEqual(events, ["portal:source-stale"]);
    await assert.rejects(apiFetch("/api/table-view"), /Sumber data sudah diperbarui/);
  });
});

test("Admin Data remains usable while another dashboard needs its source refreshed", async () => {
  await withBrowser("/admin-data", null, async apiFetch => {
    let publication = "a";
    globalThis.fetch = async input => new Response("data", { headers: String(input).includes("admin-data") ? {} : { "X-Sparta-Publication": publication } });
    await apiFetch("/api/table-view"); publication = "b";
    await assert.rejects(apiFetch("/api/table-view"));
    assert.equal((await apiFetch("/api/admin-data/publications")).status, 200);
  });
});

test("an expired session redirects even after a publication changed", async () => {
  const destination = "/dashboard/mrb/services/laboratories?year=2026&lab=massa";
  await withBrowser(destination, null, async (apiFetch, redirects) => {
    let publication = "a";
    globalThis.fetch = async () => new Response("data", { headers: { "X-Sparta-Publication": publication } });
    await apiFetch("/api/table-view");
    publication = "b";
    await assert.rejects(apiFetch("/api/table-view"), /Sumber data sudah diperbarui/);
    globalThis.fetch = async () => new Response("expired", { status: 401 });
    await assert.rejects(apiFetch("/api/table-view"), { name: "AbortError" });
    assert.deepEqual(redirects, ["/login?" + new URLSearchParams({ next: destination })]);
  });
});

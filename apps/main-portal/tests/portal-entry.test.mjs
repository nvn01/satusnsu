import test from "node:test";
import assert from "node:assert/strict";
import { accountFor, massaLab } from "./fixtures/portal-routing.mjs";
import { entryReads, isEntryPath } from "../src/lib/portal-entry.ts";
import { readEntryData, readSession } from "../src/lib/portal-server.ts";

test("only exact home routes in the current context prepare reads", () => {
  for (const path of ["/login", "/api/auth/me", "/labs/snsu-massa/documents/folders", "/dashboard/mrb?year=0", "/up/records", "//evil.invalid"]) {
    assert.equal(isEntryPath(path), false);
  }
  assert.deepEqual(entryReads("/dashboard/tk", accountFor("mrb")), []);
  assert.deepEqual(entryReads("/labs/snsu-massa", accountFor("mrb")), []);
  assert.deepEqual(entryReads("/labs/snsu-kimia/equipment", accountFor("lab")), []);
  assert.deepEqual(entryReads("/akip", accountFor("admin")), []);
  const queries = entryReads("/labs/snsu-massa/equipment", accountFor("lab"));
  assert.equal(queries.length, 2);
  assert.match(queries[0], /catalog=assets&includeRelatedFields=1&firstPage=1$/);
  assert.match(entryReads("/labs/snsu-massa/documents", accountFor("lab"))[0], /catalog=documents&includeRelatedFields=1&firstPage=1$/);
  assert.ok(queries.every(query => new URL(query, "https://example.invalid").searchParams.get("lab") === massaLab.id));
});

test("unavailable sessions fail closed and responses never persist between users", async t => {
  const user = accountFor("tk");
  t.mock.method(globalThis, "fetch", async (_url, options) => {
    assert.equal(options.cache, "no-store");
    assert.equal(options.redirect, "error");
    return options.headers.cookie === "first" ? Response.json(user) : new Response(null, { status: 401 });
  });
  assert.deepEqual((await readSession("first")).user, user);
  assert.equal(await readSession("other"), null);
});

test("published results must agree and failed reads never become empty business data", async t => {
  let version = "a";
  t.mock.method(globalThis, "fetch", async url => {
    if (url.includes("insights")) return new Response(null, { status: 503 });
    const publication = url.includes("history") ? version : "a";
    return Response.json({ total: 0 }, { headers: { "X-Sparta-Publication": publication } });
  });
  const read = () => readEntryData("/dashboard/mrb", accountFor("mrb"), "first");
  const entry = await read();
  assert.equal(entry.publication, "a");
  assert.deepEqual(Object.values(entry.values), [{ total: 0 }, { total: 0 }]);
  version = "b";
  assert.deepEqual((await read()).values, {});
});

test("AKIP cannot issue dependent requests until access is confirmed", async t => {
  const calls = [];
  t.mock.method(globalThis, "fetch", async url => {
    calls.push(new URL(url).pathname);
    return Response.json({ access: { canRead: false, scopes: [] } });
  });
  await readEntryData("/akip", accountFor("akip"), "first");
  assert.deepEqual(calls, ["/main-portal/api/akip/access"]);
});

test("chunked responses stop at the entry budget even without a Content-Length", async t => {
  let cancelled = false;
  t.mock.method(globalThis, "fetch", async () => new Response(new ReadableStream({
    pull(controller) { controller.enqueue(new Uint8Array(32 * 1024)); },
    cancel() { cancelled = true; },
  })));
  const entry = await readEntryData("/dashboard/tk", accountFor("tk"), "first");
  assert.equal(cancelled, true);
  assert.deepEqual(entry.values, {});
});

test("a summary split inside a UTF-8 character reaches hydration intact", async t => {
  const raw = new TextEncoder().encode(JSON.stringify({ label: "°C" }));
  const split = raw.indexOf(0xc2) + 1;
  t.mock.method(globalThis, "fetch", async () => new Response(new ReadableStream({
    start(controller) {
      controller.enqueue(raw.slice(0, split));
      controller.enqueue(raw.slice(split));
      controller.close();
    },
  })));
  const entry = await readEntryData("/dashboard/tk", accountFor("tk"), "first");
  assert.deepEqual(Object.values(entry.values), [{ label: "°C" }]);
});

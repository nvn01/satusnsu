import test from "node:test";
import assert from "node:assert/strict";
import { executiveQuery, REPORTING_YEAR } from "../src/lib/reporting-defaults.ts";
import { accountFor, massaLab } from "./fixtures/portal-routing.mjs";
import { entryReads, isEntryPath, isPortalAccount, samePortalAccess } from "../src/lib/portal-entry.ts";
import { readEntryData, readSession } from "../src/lib/portal-server.ts";

test("only exact document routes in the current context prepare reads", () => {
  for (const path of ["/login", "/api/auth/me", "/labs/snsu-massa/documents/folders/123", "/labs/snsu-massa/maintenance/123", "/labs/snsu-massa/unknown", "/dashboard/mrb?year=0", "/up/records", "//evil.invalid"]) {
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

test("direct navigation prepares only the selected authorized feature", () => {
  const path = "/dashboard/mrb/cooperation/national-cooperation";
  assert.deepEqual(entryReads(path, accountFor("mrb")), [
    "/api/cooperation/summary?directorate=mrb&year=" + REPORTING_YEAR + "&area=NATIONAL",
  ]);
  assert.deepEqual(entryReads(path, accountFor("lab")), []);
  assert.deepEqual(entryReads(path + "?year=2025", accountFor("mrb")), []);
  assert.deepEqual(entryReads("/dashboard/mrb/akip", accountFor("mrb")), ["/api/akip/access"]);
  assert.ok(isEntryPath("/dashboard/mrb/reports"));
  assert.deepEqual(entryReads("/dashboard/mrb/reports", accountFor("mrb")), []);
  const sources = entryReads("/labs/snsu-massa/documents/sources", accountFor("lab"));
  assert.equal(sources.length, 1);
  assert.equal(new URL(sources[0], "https://example.invalid").searchParams.get("lab"), massaLab.id);
  assert.deepEqual(entryReads("/labs/snsu-kimia/documents/sources", accountFor("lab")), []);
});

test("lab indexes share navigation and keep large catalogues on the browser path", () => {
  const root = "/labs/snsu-massa/";
  const user = accountFor("lab");
  for (const task of ["recalibration", "maintenance", "movements", "quality", "capabilities"]) {
    assert.ok(isEntryPath(root + task), task);
    assert.deepEqual(entryReads(root + task, user), ["/api/sistu?lab=" + massaLab.id + "&catalog=access"], task);
    assert.deepEqual(entryReads(root + task, accountFor("mrb")), []);
    assert.deepEqual(entryReads("/labs/snsu-kimia/" + task, user), []);
  }
  for (const task of ["documents/folders", "personnel", "recap", "environment", "customer-coverage"]) {
    assert.ok(isEntryPath(root + task), task);
    assert.deepEqual(entryReads(root + task, user), [], task);
  }
  for (const suffix of ["equipment/sources", "documents/other", "unknown", "equipment?year=2026", "maintenance/"]) {
    assert.equal(isEntryPath(root + suffix), false, suffix);
  }
});

test("unavailable sessions fail closed and responses never persist between users", async t => {
  const user = accountFor("tk");
  t.mock.method(globalThis, "fetch", async (_url, options) => {
    assert.equal(options.cache, "no-store");
    assert.equal(options.redirect, "error");
    return options.headers.cookie === "first" ? Response.json(user) : new Response(null, { status: 401 });
  });
  assert.deepEqual((await readSession("first")).session.user, user);
  assert.deepEqual(await readSession("other"), { kind: "signed-out" });
});

test("outages, unreadable responses and invalid profiles never become sign-in redirects", async t => {
  const responses = [new Response(null, { status: 503 }), new Response("broken"), Response.json({ profile: "unknown" })];
  t.mock.method(globalThis, "fetch", async () => {
    if (!responses.length) throw new Error("offline");
    return responses.shift();
  });
  for (let i = 0; i < 4; i++) assert.deepEqual(await readSession("session"), { kind: "unavailable" });
});

test("partial sessions cannot render data or resume an open workspace", async t => {
  for (const profile of ["mrb", "tk", "deputy", "lab", "up", "admin", "cooperation", "service", "akip"]) {
    assert.equal(isPortalAccount(accountFor(profile)), true, profile);
  }
  const user = accountFor("lab");
  const invalid = [{ profile: "lab" }, ...[
    { username: "" }, { displayName: null }, { sessionExpiresAt: "broken" }, { roles: [null] },
    { role: "different" }, { laboratories: [] }, { laboratories: [{ id: massaLab.id }] },
  ].map(change => ({ ...user, ...change }))];
  t.mock.method(globalThis, "fetch", async (_url, options) => Response.json(invalid[Number(options.headers.cookie)]));
  for (const i of invalid.keys()) assert.deepEqual(await readSession(String(i)), { kind: "unavailable" });
});

test("hidden sources do not enter the server document, and arbitrary IDs never create reads", () => {
  const dashboard = { revision: 3, panels: {
    home: { order: ["https://other.invalid", "volume"], hidden: ["people", "finance", "scientific", "history"] },
    "home.volume": { order: [], hidden: ["sparta-months", "sparta-divisions"] },
  } };
  const account = { ...accountFor("mrb"), dashboard };
  assert.deepEqual(entryReads("/dashboard/mrb", account), []);
  dashboard.panels["home.volume"].hidden.pop();
  assert.deepEqual(entryReads("/dashboard/mrb", account), ["/api/sparta/insights?directorate=mrb"]);
  dashboard.panels.home.hidden = ["metrics", "trend", "mix"];
  assert.deepEqual(entryReads("/dashboard/tk", { ...accountFor("tk"), dashboard }), []);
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

test("server entry and interactive filters use the same published year and URL keys", () => {
  assert.deepEqual(entryReads("/dashboard/tk", accountFor("tk")), ["/api/analytics/executive?directorate=tk&year=" + REPORTING_YEAR]);
  assert.deepEqual(entryReads("/dashboard/deputy", accountFor("deputy")), ["/api/analytics/executive?directorate=&year=" + REPORTING_YEAR]);
  assert.deepEqual(entryReads("/service-desk", accountFor("service")), ["/api/feedback-followup?year=" + REPORTING_YEAR + "&directorate=mrb"]);
  assert.deepEqual(entryReads("/up", accountFor("up")), ["/api/manual-up/access", "/api/manual-up/records?page=1&year=" + REPORTING_YEAR]);
  assert.equal(executiveQuery("mrb", "0"), "directorate=mrb&years=0");
  assert.equal(executiveQuery("tk", "2024"), "directorate=tk&year=2024");
});

test("returning to an open browser only resumes the same account and access scope", () => {
  const user = accountFor("lab");
  assert.equal(samePortalAccess(user, { ...user, laboratories: [...user.laboratories].reverse() }), true);
  for (const change of [{ username: "someone-else" }, { profile: "tk" }, { role: "lab_head" }, { laboratories: [] }]) {
    assert.equal(samePortalAccess(user, { ...user, ...change }), false);
  }
});

import assert from "node:assert/strict";
import { once } from "node:events";
import { createServer } from "node:http";
import { test } from "node:test";
import { setTimeout as delay } from "node:timers/promises";
import nextProxy from "next/dist/server/lib/router-utils/proxy-request.js";
import { limitIdleApiConnections } from "../src/lib/api-connections.ts";

async function listen(t, serve) {
  const server = createServer(serve);
  server.keepAliveTimeout = 30_000;
  server.listen(0, "127.0.0.1");
  await once(server, "listening");
  t.after(() => { server.close(); server.closeAllConnections(); });
  return "http://127.0.0.1:" + server.address().port;
}

// Exercise the same Next rewrite and HTTP agent as the standalone image.
// A shorter idle interval keeps this test independent of Go's 60 s timer.
test("API rewrites retire idle sockets locally without shortening a live transfer", { timeout: 15_000 }, async t => {
  const idleMs = 500;
  const reads = [];
  const api = await listen(t, async (req, res) => {
    reads.push({ socket: req.socket, method: req.method, path: req.url });
    if (req.url.endsWith("/export")) {
      res.write("first");
      await delay(2 * idleMs);
    }
    res.end("last");
  });
  const other = [];
  const unrelated = await listen(t, (req, res) => {
    other.push(req.socket);
    res.end("other");
  });
  const stop = limitIdleApiConnections(api, idleMs);
  t.after(stop);
  const portal = await listen(t, (req, res) => {
    const { protocol, hostname, port } = new URL(req.url === "/other" ? unrelated : api);
    const pathname = req.url === "/other" ? "/main-portal/api/table-view" : "/main-portal" + req.url;
    return nextProxy.proxyRequest(req, res, { protocol, hostname, port, pathname, query: {} }, undefined, undefined, 10_000);
  });
  async function read(path, method = "GET") {
    const response = await fetch(portal + path, { method });
    assert.equal(response.status, 200);
    return response.text();
  }

  assert.equal(await read("/other"), "other");
  assert.equal(await read("/api/table-view"), "last");
  const first = reads[0].socket;
  assert.equal(await read("/api/table-view/export"), "firstlast");
  assert.equal(reads[1].socket, first, "rapid requests reuse the same internal connection");
  assert.equal(first.destroyed, false, "the stream finished normally");
  await once(first, "close", { signal: AbortSignal.timeout(5_000) });
  assert.equal(other[0].destroyed, false, "unrelated upstream pools retain their own policy");
  assert.equal(await read("/api/auth/dashboard", "POST"), "last");
  assert.notEqual(reads[2].socket, first);
  assert.deepEqual(reads.map(r => [r.method, r.path]), [
    ["GET", "/main-portal/api/table-view"],
    ["GET", "/main-portal/api/table-view/export"],
    ["POST", "/main-portal/api/auth/dashboard"],
  ]);
});

import { akipQuery, type AkipAccessResponse } from "./akip.ts";
import { entryReads, isPortalAccount, type Account, type EntryData, type PortalSession } from "./portal-entry.ts";

const api = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

function get(cookie: string, path: string, signal: AbortSignal) {
  return fetch(api + "/main-portal" + path, {
    headers: { cookie }, cache: "no-store", redirect: "error", signal,
  });
}

type SessionResult =
  | { kind: "authenticated"; session: PortalSession }
  | { kind: "signed-out" }
  | { kind: "unavailable" };

export async function readSession(cookie: string): Promise<SessionResult> {
  try {
    const response = await get(cookie, "/api/auth/me", AbortSignal.timeout(5000));
    if (!response.ok) {
      await response.body?.cancel();
      return response.status === 401 ? { kind: "signed-out" } : { kind: "unavailable" };
    }
    const user: unknown = await response.json();
    if (!isPortalAccount(user)) return { kind: "unavailable" };
    const serverTime = Date.parse(response.headers.get("date") ?? "") || Date.now();
    return { kind: "authenticated", session: { user, serverTime } };
  } catch {
    return { kind: "unavailable" };
  }
}

const entryByteLimit = 96 * 1024;

// Check the decoded stream too. A chunked or compressed response may have no
// useful Content-Length, and the full register belongs on the browser path.
async function readSmallJSON(response: Response) {
  if (!response.ok || !response.body || Number(response.headers.get("content-length")) > entryByteLimit) {
    await response.body?.cancel();
    return;
  }
  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let bytes = 0, text = "";
  try {
    while (true) {
      const { value, done } = await reader.read();
      if (done) return JSON.parse(text + decoder.decode());
      bytes += value.byteLength;
      if (bytes > entryByteLimit) {
        await reader.cancel();
        return;
      }
      text += decoder.decode(value, { stream: true });
    }
  } finally {
    reader.releaseLock();
  }
}

// Only read the fixed, authorized defaults for this document. The existing
// browser request owns retries, larger lists, filters, and every mutation.
export async function readEntryData(path: string, user: Account, cookie: string): Promise<EntryData> {
  const values: Record<string, unknown> = {};
  const versions = new Set<string>();
  const urls = entryReads(path, user);
  // Do not hold several available panels for one slow secondary request. A
  // single summary may finish behind the shell without restarting its query.
  const singleSummary = urls.length === 1 && !urls[0].startsWith("/api/akip/") && !urls[0].startsWith("/api/sistu/summary");
  const signal = AbortSignal.timeout(singleSummary ? 2500 : 750);
  async function read(url: string) {
    try {
      const response = await get(cookie, url, signal);
      const body = await readSmallJSON(response);
      if (!body || typeof body !== "object") return;
      const version = response.headers.get("X-Sparta-Publication");
      if (version) versions.add(version);
      values[url] = body;
    } catch {
      // A failed or incomplete read must never be interpreted as an empty list.
    }
  }
  await Promise.all(urls.map(read));
  const config = values["/api/akip/access"] as AkipAccessResponse | undefined;
  if (config?.access?.canRead && Array.isArray(config.access.scopes)) {
    const scope = config.access.scopes.length === 1 ? config.access.scopes[0] : "";
    const query = akipQuery({ year: new Date().getFullYear(), scope, period: "" });
    const overview = path.endsWith("/akip");
    if (overview || path.endsWith("/indicators") || config.access.aggregateOnly) {
      const reads = [read("/api/akip/summary?" + query)];
      if (overview && !config.access.aggregateOnly) reads.push(read("/api/akip/workbench?" + query));
      await Promise.all(reads);
    }
  }
  const receivedAt = new Date().toISOString();
  if (versions.size > 1) return { values: {}, receivedAt };
  return { values, publication: [...versions][0], receivedAt };
}

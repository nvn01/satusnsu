import { akipQuery, type AkipAccessResponse } from "./akip.ts";
import { entryReads, supportedProfile, type Account, type EntryData, type PortalSession } from "./portal-entry.ts";

const api = process.env.API_INTERNAL_URL ?? "http://localhost:8080";

function get(cookie: string, path: string, signal: AbortSignal) {
  return fetch(api + "/main-portal" + path, {
    headers: { cookie }, cache: "no-store", redirect: "error", signal,
  });
}

export async function readSession(cookie: string): Promise<PortalSession | null> {
  try {
    const response = await get(cookie, "/api/auth/me", AbortSignal.timeout(5000));
    if (!response.ok) return null;
    const user: Account = await response.json();
    if (!supportedProfile(user.profile)) return null;
    return { user, serverTime: Date.parse(response.headers.get("date") ?? "") || Date.now() };
  } catch {
    return null;
  }
}

// Only read the fixed, authorized defaults for this document. The existing
// browser request owns retries, larger lists, filters, and every mutation.
export async function readEntryData(path: string, user: Account, cookie: string): Promise<EntryData> {
  const values: Record<string, unknown> = {};
  const versions = new Set<string>();
  const signal = AbortSignal.timeout(750);
  const limit = 96 * 1024;
  async function read(url: string) {
    try {
      const response = await get(cookie, url, signal);
      if (!response.ok || Number(response.headers.get("content-length")) > limit) {
        await response.body?.cancel();
        return;
      }
      const bytes = await response.arrayBuffer();
      if (bytes.byteLength > limit) return;
      const body = JSON.parse(new TextDecoder().decode(bytes));
      if (!body || typeof body !== "object") return;
      const version = response.headers.get("X-Sparta-Publication");
      if (version) versions.add(version);
      values[url] = body;
    } catch {
      // A failed or incomplete read must never be interpreted as an empty list.
    }
  }
  await Promise.all(entryReads(path, user).map(read));
  const config = values["/api/akip/access"] as AkipAccessResponse | undefined;
  if (config?.access?.canRead && Array.isArray(config.access.scopes)) {
    const scope = config.access.scopes.length === 1 ? config.access.scopes[0] : "";
    const query = akipQuery({ year: new Date().getFullYear(), scope, period: "" });
    await Promise.all([read("/api/akip/summary?" + query), read("/api/akip/workbench?" + query)]);
  }
  const receivedAt = new Date().toISOString();
  if (versions.size > 1) return { values: {}, receivedAt };
  return { values, publication: [...versions][0], receivedAt };
}

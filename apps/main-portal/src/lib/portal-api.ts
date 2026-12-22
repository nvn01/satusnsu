import { reportUI } from "./portal-observation.ts";
import { portalLoginHref } from "./portal-routes.ts";

let redirecting = false;
let sourcePublication: string | null = null;
let sourceStale = false;

export async function apiFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const target = typeof input === "string" ? input : input instanceof URL ? input.pathname : input.url;
  const sourceRequest = typeof window !== "undefined" && (target.startsWith("/api/") || target.startsWith(window.location.origin + "/api/")) && !target.includes("/api/auth/") && !target.includes("/api/admin-data/");
  const headers = new Headers(init?.headers || (input instanceof Request ? input.headers : undefined));
  if (sourceRequest && !sourcePublication && typeof document !== "undefined") {
    sourcePublication = document.querySelector<HTMLMetaElement>('meta[name="satusnsu-publication"]')?.content || null;
  }
  if (sourceRequest && sourcePublication) headers.set("X-Sparta-Publication", sourcePublication);
  if (typeof window !== "undefined" && target.includes("/export")) reportUI("export_requested");
  let response: Response;
  try { response = await fetch(input, { ...init, headers }); }
  catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) reportUI("frontend_error", "UI_LOAD_FAILED"); throw cause; }
  if (response.status >= 500) reportUI("frontend_error", "UI_LOAD_FAILED", response.headers.get("X-Request-ID") || "");
  if (response.status === 401 && typeof window !== "undefined" && window.location.pathname !== "/login") {
    if (!redirecting) {
      redirecting = true;
      window.location.replace(portalLoginHref(window.location.pathname + (window.location.search || "")));
    }
    // An expired session must still redirect when a source refresh is pending.
    throw new DOMException("Mengalihkan ke halaman masuk.", "AbortError");
  }
  if (sourceRequest) {
    const publication = response.headers.get("X-Sparta-Publication");
    if (sourceStale || publication && sourcePublication && publication !== sourcePublication) {
      sourceStale = true;
      window.dispatchEvent(new Event("portal:source-stale"));
      throw new Error("Sumber data sudah diperbarui. Muat ulang halaman untuk melihat angka dan rincian dari versi yang sama.");
    }
    if (publication) sourcePublication = publication;
  }
  return response;
}

const diagramUnavailable = "Diagram belum dapat dimuat. Muat ulang halaman untuk mencoba lagi.";

// A reset between the portal and the API can return plain text instead of the
// normal JSON error. Only this read may be replayed, never a preference save.
export async function readOverviewTable(query: string, signal: AbortSignal) {
  const read = () => apiFetch("/api/table-view?" + query, { credentials: "same-origin", cache: "no-store", signal });
  let response = await read();
  if ([500, 502, 503, 504].includes(response.status) && !response.headers.has("Retry-After")
      && !response.headers.get("Content-Type")?.toLowerCase().includes("json")) {
    await response.body?.cancel().catch(() => undefined);
    await new Promise(resolve => setTimeout(resolve, 200));
    signal.throwIfAborted();
    response = await read();
  }
  const body = await response.json().catch(cause => {
    if (cause instanceof SyntaxError) throw new Error(diagramUnavailable);
    throw cause;
  });
  if (!response.ok) throw new Error(body?.error || diagramUnavailable);
  return body;
}

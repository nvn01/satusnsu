type UIEvent = "page_view" | "frontend_error" | "export_requested";
const recent = new Map<string, number>();

// Only route names and fixed codes leave the browser. No form content, query,
// exception message, stack, document name or user identity is collected here.
export function reportUI(event: UIEvent, code = "", requestId = "") {
  if (typeof window === "undefined") return;
  const page = window.location.pathname;
  if (!(page === "/" || page === "/admin-data" || page === "/cooperation" || /^\/(scientific|qms|services|financial|cooperation|sistu|admin-data)\/[a-z][a-z-]{0,47}$/.test(page))) return;
  const key = `${event}:${page}:${code}:${requestId}`;
  const now = Date.now();
  if (event === "frontend_error" && now - (recent.get(key) || 0) < 30000) return;
  recent.set(key, now); if (recent.size > 64) for (const [id, at] of recent) if (now - at > 60000 || recent.size > 64) recent.delete(id);
  void fetch("/api/telemetry/frontend", { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ page, event, code, requestId }), keepalive: true }).catch(() => { /* Observation never breaks the user action. */ });
}

"use client";

import { Activity, createContext, useContext, useEffect, useRef, useState, type ReactNode } from "react";
import { apiFetch } from "../lib/portal-api";
import type { DashboardLayout } from "../lib/dashboard-layout";
import { isPortalAccount, samePortalAccess, sessionUnavailable, type Account, type PortalSession } from "../lib/portal-entry";

const AccountContext = createContext<{ user: Account | null; error: string; onDashboardSaved?: (layout: DashboardLayout) => void }>({ user: null, error: "" });
export const usePortalAccount = () => useContext(AccountContext);

export function SessionUnavailable({ onRetry }: { onRetry?: () => void }) {
  return <section className="route-access" role="alert">
    <p>{sessionUnavailable}</p>
    <button type="button" onClick={onRetry ?? (() => window.location.reload())}>Coba lagi</button>
  </section>;
}

export default function PortalAccount({ children, session }: { children: ReactNode; session?: PortalSession }) {
  const [user, setUser] = useState<Account | null>(session?.user ?? null);
  const [error, setError] = useState("");
  const retry = useRef<(() => void) | undefined>(undefined);
  useEffect(() => {
    const controller = new AbortController();
    let timer: number | undefined;
    let checking = false;
    let active = session?.user;
    async function checkSession() {
      if (checking || controller.signal.aborted) return;
      checking = true;
      window.clearTimeout(timer);
      try {
        const response = await apiFetch("/api/auth/me", { credentials: "same-origin", cache: "no-store", signal: AbortSignal.any([controller.signal, AbortSignal.timeout(5000)]) });
        if (!response.ok) throw new Error("Akun belum dapat diperiksa");
        const account = await response.json();
        if (controller.signal.aborted) return;
        if (!isPortalAccount(account)) throw new Error(sessionUnavailable);
        if (active && !samePortalAccess(active, account)) {
          window.location.reload();
          return;
        }
        active = account;
        setUser(current => current?.dashboard && (account.dashboard?.revision ?? -1) < current.dashboard.revision
          ? { ...account, dashboard: current.dashboard } : account);
        setError("");
        schedule(account, Date.parse(response.headers.get("date") ?? "") || Date.now());
      } catch {
        if (!controller.signal.aborted) {
          setError(sessionUnavailable);
          timer = window.setTimeout(checkSession, 30_000);
        }
      } finally { checking = false; }
    }
    function schedule(account: Account, serverTime: number) {
      const expires = Date.parse(account.sessionExpiresAt);
      timer = window.setTimeout(checkSession, Number.isFinite(expires) ? Math.min(2_147_483_647, Math.max(1000, expires - serverTime + 1000)) : 60_000);
    }
    const checkWhenVisible = () => { if (document.visibilityState === "visible") void checkSession(); };
    retry.current = checkSession;
    if (session) schedule(session.user, session.serverTime + performance.now());
    else void checkSession();
    window.addEventListener("focus", checkWhenVisible);
    window.addEventListener("online", checkWhenVisible);
    document.addEventListener("visibilitychange", checkWhenVisible);
    return () => { controller.abort(); window.clearTimeout(timer); window.removeEventListener("focus", checkWhenVisible); window.removeEventListener("online", checkWhenVisible); document.removeEventListener("visibilitychange", checkWhenVisible); };
  }, [session]);
  function onDashboardSaved(layout: DashboardLayout) {
    setUser(current => current && layout.revision > (current.dashboard?.revision ?? -1) ? { ...current, dashboard: layout } : current);
  }
  return <AccountContext.Provider value={{ user, error, onDashboardSaved }}>
    {error && <SessionUnavailable onRetry={() => retry.current?.()} />}
    <Activity mode={error ? "hidden" : "visible"}>{children}</Activity>
  </AccountContext.Provider>;
}

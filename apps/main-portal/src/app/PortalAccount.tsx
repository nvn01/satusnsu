"use client";

import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { apiFetch } from "../lib/portal-api";
import type { PortalProfile } from "../lib/executive-pages";

type Account = { username: string; displayName: string; jobTitle: string; role: string; roles?: { role: string; profile: PortalProfile; label: string }[]; profile: PortalProfile; sessionExpiresAt: string; laboratories?: { id: string; code: string; name: string }[] };
const AccountContext = createContext<{ user: Account | null; error: string }>({ user: null, error: "" });
export const usePortalAccount = () => useContext(AccountContext);
export default function PortalAccount({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<Account | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    const controller = new AbortController();
    let timer: number | undefined;
    let checking = false;
    async function checkSession() {
      if (checking || controller.signal.aborted) return;
      checking = true;
      window.clearTimeout(timer);
      try {
        const response = await apiFetch("/api/auth/me", { credentials: "same-origin", cache: "no-store", signal: controller.signal });
        if (!response.ok) throw new Error("Akun belum dapat diperiksa");
        const account = await response.json();
        if (controller.signal.aborted) return;
        if (!["mrb", "tk", "deputy", "lab", "service", "cooperation", "admin", "akip", "up"].includes(account.profile)) throw new Error("Role portal belum tersedia untuk akun ini.");
        setUser(account);
        setError("");
        const expires = Date.parse(account.sessionExpiresAt);
        const serverTime = Date.parse(response.headers.get("date") ?? "") || Date.now();
        timer = window.setTimeout(checkSession, Number.isFinite(expires) ? Math.min(2_147_483_647, Math.max(1000, expires - serverTime + 1000)) : 60_000);
      } catch (cause) {
        if (!controller.signal.aborted) { setError(cause instanceof Error ? cause.message : "Akun belum dapat diperiksa"); timer = window.setTimeout(checkSession, 30_000); }
      } finally { checking = false; }
    }
    const checkWhenVisible = () => { if (document.visibilityState === "visible") void checkSession(); };
    void checkSession();
    window.addEventListener("focus", checkWhenVisible);
    window.addEventListener("online", checkWhenVisible);
    document.addEventListener("visibilitychange", checkWhenVisible);
    return () => { controller.abort(); window.clearTimeout(timer); window.removeEventListener("focus", checkWhenVisible); window.removeEventListener("online", checkWhenVisible); document.removeEventListener("visibilitychange", checkWhenVisible); };
  }, []);
  return <AccountContext.Provider value={{ user, error }}>{children}</AccountContext.Provider>;
}

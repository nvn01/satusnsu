"use client";

import NextLink from "next/link";
import { usePathname as useNextPathname, useRouter as useNextRouter, useSearchParams as useNextSearchParams } from "next/navigation";
import { createContext, useContext, useMemo, useState, type ComponentProps, type ReactNode } from "react";
import { portalHome, portalHref, resolvePortalRoute, type PortalRoute, type RouteAccount } from "../lib/portal-routes";
import { apiFetch } from "../lib/portal-api";

const RouteContext = createContext<{ route: PortalRoute; account: RouteAccount } | null>(null);

export function PortalRoutingProvider({ account, children }: { account: RouteAccount; children: ReactNode }) {
  const pathname = useNextPathname();
  const query = useNextSearchParams().toString();
  const value = useMemo(() => {
    const route = resolvePortalRoute(pathname, new URLSearchParams(query), account);
    const navigationAccount = route.laboratory ? { ...account, laboratories: [route.laboratory, ...(account.laboratories || []).filter(lab => lab.id !== route.laboratory?.id)] } : account;
    return { account: navigationAccount, route };
  }, [account, pathname, query]);
  return <RouteContext.Provider value={value}>{children}</RouteContext.Provider>;
}
export function usePortalRoute() { return useContext(RouteContext)?.route; }
export function usePathname() {
  const context = useContext(RouteContext);
  const fallback = useNextPathname();
  return context?.route.featurePath ?? fallback;
}
export function useSearchParams() {
  const context = useContext(RouteContext);
  const fallback = useNextSearchParams();
  return context?.route.query ?? fallback;
}
export function useRouter() {
  const router = useNextRouter();
  const context = useContext(RouteContext);
  return useMemo(() => {
    const href = (value: string) => context ? portalHref(value, context.account) : value;
    return { ...router, push: (value: string, options?: Parameters<typeof router.push>[1]) => router.push(href(value), options), replace: (value: string, options?: Parameters<typeof router.replace>[1]) => router.replace(href(value), options), prefetch: (value: string, options?: Parameters<typeof router.prefetch>[1]) => router.prefetch(href(value), options) };
  }, [router, context]);
}
export default function Link({ href, ...props }: ComponentProps<typeof NextLink>) {
  const context = useContext(RouteContext);
  const text = typeof href === "string" ? href : href.pathname ? href.pathname + (href.query ? "?" + new URLSearchParams(Object.entries(href.query).filter((entry): entry is [string, string] => typeof entry[1] === "string")) : "") + (href.hash || "") : null;
  const destination = text && context ? portalHref(text, context.account) : href;
  // Every speculative navigation rechecks the session through the proxy.
  // Large registers can contain dozens of links that no one will follow.
  return <NextLink prefetch={false} {...props} href={destination} />;
}

export function RouteAccessBoundary({ children }: { children: ReactNode }) {
  const context = useContext(RouteContext);
  const [busy, setBusy] = useState(false), [error, setError] = useState("");
  if (!context || !context.route.error) return children;
  const { route, account } = context;
  const alternative = route.error === "profile" && route.requiredProfile !== account.profile
    ? account.roles?.find(role => role.profile === route.requiredProfile && role.profile !== account.profile)
    : undefined;
  async function switchContext() {
    if (!alternative || busy) return;
    setBusy(true); setError("");
    try {
      const response = await apiFetch("/api/auth/context", { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "portal" }, body: JSON.stringify({ role: alternative.role }) });
      if (!response.ok) throw new Error("Konteks tugas belum dapat diganti. Coba lagi.");
      window.location.reload();
    } catch (cause) { setBusy(false); setError(cause instanceof Error ? cause.message : "Konteks tugas belum dapat diganti."); }
  }
  return <section className="route-access" aria-labelledby="route-access-title"><h1 id="route-access-title">{route.error === "not-found" ? "Halaman tidak ditemukan" : route.error === "laboratory" ? "Laboratorium tidak tersedia untuk akun ini" : "Halaman berada di konteks tugas lain"}</h1><p>{route.error === "laboratory" ? "Pilih laboratorium yang termasuk akses aktif Anda melalui menu ruang kerja." : alternative ? "Ganti konteks tugas untuk membuka tautan ini. Data dari konteks sebelumnya akan ditutup." : "Gunakan menu ruang kerja untuk membuka halaman sesuai akses akun Anda."}</p>{alternative && <button type="button" disabled={busy} onClick={() => void switchContext()}>{busy ? "Mengganti konteks…" : "Buka sebagai " + alternative.label}</button>}<NextLink href={portalHome(account)}>Kembali ke ruang kerja saya</NextLink>{error && <p role="alert">{error}</p>}</section>;
}

import type { Metadata } from "next";
import { headers } from "next/headers";
import { redirect } from "next/navigation";
import { entryHeader, isEntryPath, type EntryData } from "../lib/portal-entry";
import { readSession, readEntryData } from "../lib/portal-server";
import { portalLoginHref, resolvePortalRoute } from "../lib/portal-routes";
import { Suspense, type ReactNode } from "react";
import { EntryProvider, PortalControls } from "../lib/use-portal-resource";
import { initialNavigation } from "../lib/initial-navigation";
import "./globals.css";
import "./portal-polish.css";
import "./executive-elements.css";
import "./lab-workspace.css";
import { SessionUnavailable } from "./PortalAccount";
import PortalFrame, { PortalLoading } from "./PortalFrame";

export const metadata: Metadata = {
  title: "Dashboard Kinerja | Satu SNSU",
  description: "Portal data dan kinerja Direktorat SNSU",
};

async function documentEntry() {
  const request = await headers();
  const path = request.get(entryHeader);
  if (!path || !isEntryPath(path)) return;
  const cookie = request.get("cookie") ?? "";
  const result = await readSession(cookie);
  if (result.kind === "signed-out") redirect(portalLoginHref(path));
  if (result.kind === "unavailable") return result;
  const { session } = result;
  const route = resolvePortalRoute(path, new URLSearchParams(), session.user);
  if (!route.error && route.href !== path) redirect(route.href);
  const pending = readEntryData(path, session.user, cookie);
  // Fast summaries belong in the first paint. On slower requests, release
  // the authorized shell and stream the same read into its own boundary.
  let timer: ReturnType<typeof setTimeout> | undefined;
  const release = new Promise<undefined>(resolve => { timer = setTimeout(() => resolve(undefined), 150); });
  try {
    const data = await Promise.race([pending, release]);
    return { session, data, deferred: data ? undefined : pending };
  } finally {
    clearTimeout(timer);
  }
}

async function DeferredWorkspace({ data, children }: { data: Promise<EntryData>; children: ReactNode }) {
  // The outer controls may already be active when this region hydrates.
  return <EntryProvider data={await data}><PortalControls>{children}</PortalControls></EntryProvider>;
}

export default async function RootLayout({ children }: Readonly<{ children: ReactNode }>) {
  const entry = await documentEntry();
  if (entry && "kind" in entry) return <html lang="id"><body><SessionUnavailable /></body></html>;
  return (
    <html lang="id">
      <body>
        <PortalFrame session={entry?.session} data={entry?.data}>
          {entry?.deferred ? <Suspense fallback={<PortalLoading message="Memuat halaman" />}>
            <DeferredWorkspace data={entry.deferred}>{children}</DeferredWorkspace>
          </Suspense> : children}
        </PortalFrame>
        {entry?.session && <script dangerouslySetInnerHTML={{ __html: initialNavigation }} />}
      </body>
    </html>
  );
}

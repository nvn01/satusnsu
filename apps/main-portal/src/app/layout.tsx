import type { Metadata } from "next";
import { headers } from "next/headers";
import { redirect } from "next/navigation";
import { entryHeader, isEntryPath } from "../lib/portal-entry";
import { readSession, readEntryData } from "../lib/portal-server";
import { portalLoginHref, resolvePortalRoute } from "../lib/portal-routes";
import type { ReactNode } from "react";
import "./globals.css";
import "./portal-polish.css";
import "./executive-elements.css";
import "./lab-workspace.css";
import PortalFrame from "./PortalFrame";

export const metadata: Metadata = {
  title: "Dashboard Kinerja | Satu SNSU",
  description: "Portal data dan kinerja Direktorat SNSU",
};

async function documentEntry() {
  const request = await headers();
  const path = request.get(entryHeader);
  if (!path || !isEntryPath(path)) return;
  const cookie = request.get("cookie") ?? "";
  const session = await readSession(cookie);
  if (!session) redirect(portalLoginHref(path));
  const route = resolvePortalRoute(path, new URLSearchParams(), session.user);
  if (!route.error && route.href !== path) redirect(route.href);
  return { session, data: await readEntryData(path, session.user, cookie) };
}

export default async function RootLayout({ children }: Readonly<{ children: ReactNode }>) {
  const entry = await documentEntry();
  return (
    <html lang="id">
      <body><PortalFrame session={entry?.session} data={entry?.data}>{children}</PortalFrame></body>
    </html>
  );
}

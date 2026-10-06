"use client";

import { usePathname } from "next/navigation";
import { findAnalysisPage, navigationGroups } from "../lib/analysis-pages";
import PortalShell from "./PortalShell";

// The shared layout keeps navigation mounted while only its page content changes.
export default function PortalFrame({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  if (pathname === "/login") return children;
  const [, section, slug] = pathname.split("/");
  const page = findAnalysisPage(section, slug);
  const group = navigationGroups.find(item => item.section === page?.section);
  return <PortalShell title={page?.label} subtitle={page ? `${group?.label ?? "Analisis"} · SNSU MRB` : undefined} section={page?.section}>{children}</PortalShell>;
}

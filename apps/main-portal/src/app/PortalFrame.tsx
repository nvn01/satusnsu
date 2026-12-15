"use client";

import { usePathname } from "next/navigation";
import { pagesForProfile, navigationForProfile, profileLabel } from "../lib/executive-pages";
import { analysisRoutePage } from "../lib/analysis-pages";
import type { EntryData, PortalSession } from "../lib/portal-entry";
import { EntryProvider } from "../lib/use-portal-resource";
import PortalShell from "./PortalShell";
import PortalAccount, { usePortalAccount } from "./PortalAccount";
import { PortalRoutingProvider, RouteAccessBoundary, usePathname as useFeaturePathname } from "./PortalRouting";

// The shared layout keeps navigation mounted while only its page content changes.
export default function PortalFrame({ children, session, data }: { children: React.ReactNode; session?: PortalSession; data?: EntryData }) {
  const pathname = usePathname();
  if (pathname === "/login") return children;
  return <PortalAccount session={session}>
    <EntryProvider data={data}><AccountFrame>{children}</AccountFrame></EntryProvider>
  </PortalAccount>;
}
// Use the shell's existing styles on every route. Importing a feature
// skeleton here also pulls the register stylesheet into login and dashboards.
export function PortalLoading({ message, error }: { message: string; error?: string }) {
  return <section className="account-loading" aria-busy={!error}>
    <p role={error ? "alert" : "status"} aria-label={error ? undefined : message}>{error || message + "…"}</p>
    <div className="account-skeleton" aria-hidden="true" />
  </section>;
}

function AccountFrame({ children }: { children: React.ReactNode }) {
  const { user, error } = usePortalAccount();
  if (!user) return <PortalLoading error={error} message="Memuat dashboard sesuai akses akun" />;
  return <PortalRoutingProvider account={user}><RoutedAccountFrame>{children}</RoutedAccountFrame></PortalRoutingProvider>;
}
function RoutedAccountFrame({ children }: { children: React.ReactNode }) {
  const pathname = useFeaturePathname();
  const { user } = usePortalAccount();
  const [, section, slug] = pathname.split("/");
  const page = user && analysisRoutePage(pagesForProfile(user.profile), section, slug);
  const group = user && navigationForProfile(user.profile).find(item => item.section === page?.section);
  const label = user ? profileLabel(user.profile) : "SNSU";
  const reportIndex = pathname === "/reports" || pathname === "/reports/";
  const akipContext = pathname === "/akip" || pathname.startsWith("/akip/") || user?.profile === "akip" && pathname === "/";
  const title = reportIndex ? "Pelaporan" : page?.label ?? (user?.profile === "cooperation" ? "Ruang kerja sama SNSU" : user?.profile === "lab" ? "Ruang kerja laboratorium" : user?.profile === "mrb" ? "Dashboard Kinerja SNSU MRB" : user?.profile === "tk" ? "Dashboard SNSU TK" : user?.profile === "deputy" ? "Dashboard Deputi SNSU" : "Dashboard SNSU");
  const subtitle = user?.profile === "cooperation" ? "Perjanjian, representasi dan kegiatan · MRB dan TK" : user?.profile === "lab" ? user.laboratories?.map(lab => lab.name).join(" · ") : reportIndex ? `Dokumen dan rekap laporan · ${label}` : page ? `${group?.label ?? "Analisis"} · ${label}` : user?.profile === "mrb" ? undefined : "Ringkasan layanan, sertifikat, dan pelanggan.";
  return <PortalShell title={akipContext ? "Kinerja AKIP SNSU" : user?.profile === "service" && !page ? "Ruang kerja Tim Layanan" : title} subtitle={akipContext ? "Target, realisasi, bukti dukung dan pembaruan data." : user?.profile === "service" ? "Tanggapan, tindakan, dan riwayat masukan · SNSU MRB" : subtitle} section={akipContext ? "akip" : reportIndex ? "reports" : page?.section ?? (user?.profile === "cooperation" ? "cooperation" : undefined)}><RouteAccessBoundary>{children}</RouteAccessBoundary></PortalShell>;
}

"use client";

import { usePathname } from "next/navigation";
import { Suspense } from "react";
import { pagesForProfile, navigationForProfile, profileLabel } from "../lib/executive-pages";
import PortalShell from "./PortalShell";
import PortalAccount, { usePortalAccount } from "./PortalAccount";

// The shared layout keeps navigation mounted while only its page content changes.
export default function PortalFrame({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  if (pathname === "/login") return children;
  return <PortalAccount><Suspense fallback={<p className="account-loading" role="status">Memuat ruang kerja…</p>}><AccountFrame>{children}</AccountFrame></Suspense></PortalAccount>;
}
function AccountFrame({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const { user, error } = usePortalAccount();
  const [, section, slug] = pathname.split("/");
  const page = user && pagesForProfile(user.profile).find(item => item.section === section && item.slug === slug);
  const group = user && navigationForProfile(user.profile).find(item => item.section === page?.section);
  const label = user ? profileLabel(user.profile) : "SNSU";
  const reportIndex = pathname === "/reports" || pathname === "/reports/";
  const title = reportIndex ? "Pelaporan" : page?.label ?? (user?.profile === "cooperation" ? "Ruang kerja sama SNSU" : user?.profile === "lab" ? "Ruang kerja laboratorium" : user?.profile === "mrb" ? "Dashboard Kinerja SNSU MRB" : user?.profile === "tk" ? "Dashboard SNSU TK" : user?.profile === "deputy" ? "Dashboard Deputi SNSU" : "Dashboard SNSU");
  const subtitle = user?.profile === "cooperation" ? "Perjanjian, representasi dan kegiatan · MRB dan TK" : user?.profile === "lab" ? user.laboratories?.map(lab => lab.name).join(" · ") : reportIndex ? `Dokumen dan rekap laporan · ${label}` : page ? `${group?.label ?? "Analisis"} · ${label}` : user?.profile === "mrb" ? undefined : "Ringkasan layanan, sertifikat, dan pelanggan.";
  return <PortalShell title={user?.profile === "service" && !page ? "Ruang kerja Tim Layanan" : title} subtitle={user?.profile === "service" ? "Tanggapan, tindakan, dan riwayat masukan · SNSU MRB" : subtitle} section={reportIndex ? "reports" : page?.section ?? (user?.profile === "cooperation" ? "cooperation" : undefined)}>{user ? children : <section className="account-loading" aria-busy={!error}><p role={error ? "alert" : "status"}>{error || "Memuat dashboard sesuai akses akun…"}</p><div className="account-skeleton" aria-hidden="true" /></section>}</PortalShell>;
}

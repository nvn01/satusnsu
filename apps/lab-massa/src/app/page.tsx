"use client";

import Image from "next/image";
import Link from "next/link";
import { useEffect, useState } from "react";
import CertificateSummary from "./CertificateSummary";
import CertificateHistory from "./CertificateHistory";

type IconName = "dashboard" | "tools" | "order" | "calendar" | "report" | "import" | "history" | "archive";

const navigation: Array<{ section?: string; label: string; icon: IconName; active?: boolean }> = [
  { section: "Ruang kerja", label: "Dasbor", icon: "dashboard", active: true },
  { label: "Daftar Alat", icon: "tools" },
  { label: "Permohonan Kalibrasi", icon: "order" },
  { label: "Jadwal Kalibrasi", icon: "calendar" },
  { label: "Laporan Hasil", icon: "report" },
  { section: "Pantauan & aktivitas", label: "Riwayat Validasi", icon: "history" },
  { label: "Arsip Ekspor", icon: "archive" },
];

function Icon({ name, size = 20 }: { name: IconName; size?: number }) {
  const props = { width: size, height: size, viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", strokeWidth: 1.8, strokeLinecap: "round" as const, strokeLinejoin: "round" as const, "aria-hidden": true };
  if (name === "dashboard") return <svg {...props}><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></svg>;
  if (name === "tools") return <svg {...props}><path d="M4 20h16M7 20V9h10v11M9 9V4h6v5M10 13h4"/></svg>;
  if (name === "order") return <svg {...props}><path d="M6 3h12v18H6zM9 7h6M9 11h6M9 15h4"/></svg>;
  if (name === "calendar") return <svg {...props}><rect x="3" y="5" width="18" height="16" rx="2"/><path d="M16 3v4M8 3v4M3 10h18M8 14h3M13 14h3M8 17h3"/></svg>;
  if (name === "report") return <svg {...props}><path d="M5 3h10l4 4v14H5zM15 3v5h5M8 13h8M8 17h6"/></svg>;
  if (name === "import") return <svg {...props}><path d="M12 3v12M8 11l4 4 4-4M4 19h16"/></svg>;
  if (name === "history") return <svg {...props}><path d="M3 12a9 9 0 1 0 3-6.7L3 8M3 3v5h5M12 7v5l3 2"/></svg>;
  return <svg {...props}><path d="M4 7h16v14H4zM3 3h18v4H3zM9 11h6"/></svg>;
}

export default function Home() {
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [user, setUser] = useState<{ displayName: string; jobTitle: string } | null>(null);
  useEffect(() => {
    fetch("/api/auth/me", { credentials: "same-origin", cache: "no-store" })
      .then(async (response) => { if (response.ok) setUser(await response.json()); else window.location.replace("/login"); })
      .catch(() => window.location.replace("/login"));
  }, []);
  const initials = user?.displayName.split(" ").map((part) => part[0]).slice(0, 2).join("") ?? "··";
  async function signOut() {
    await fetch("/api/auth/logout", { method: "POST", credentials: "same-origin" });
    window.location.replace("/login");
  }

  return <div className="massa-app">
    <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
      <div className="brand"><Image src="/snsu-si-logo.png" alt="Logo SI Satuan Internasional" width={48} height={48} priority/><div><strong>Laboratorium SNSU Massa</strong><span>Satu SNSU</span></div><button type="button" aria-label="Tutup navigasi" onClick={() => setSidebarOpen(false)}>×</button></div>
      <nav aria-label="Navigasi Laboratorium Massa">{navigation.map((item) => <div className="nav-entry" key={item.label}>{item.section ? <p>{item.section}</p> : null}<button className={item.active ? "active" : ""} type="button"><Icon name={item.icon}/><span>{item.label}</span>{item.active ? <i/> : null}</button></div>)}</nav>
    </aside>
    {sidebarOpen ? <button className="scrim" type="button" aria-label="Tutup navigasi" onClick={() => setSidebarOpen(false)}/> : null}

    <main>
      <header className="topbar"><button className="menu-button" type="button" aria-label="Buka navigasi" onClick={() => setSidebarOpen(true)}><span/><span/><span/></button><strong className="topbar-title">Laboratorium SNSU Massa</strong><div className="top-actions"><details className="account-menu"><summary className="profile" aria-label="Buka menu akun"><span>{initials}</span><div><strong>{user?.displayName ?? "Memuat akun"}</strong><small>{user?.jobTitle ?? ""}</small></div><svg className="account-chevron" viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="m5 7.5 5 5 5-5" /></svg></summary><div className="account-popover"><strong>{user?.displayName ?? "Memuat akun"}</strong><small>{user?.jobTitle ?? ""}</small><button type="button" onClick={signOut}>Keluar</button></div></details></div></header>

      <div className="content">
        <div className="page-heading"><div><span>Dasbor Laboratorium</span><h1>Laboratorium SNSU Massa</h1><p>Ringkasan sertifikat kalibrasi yang sudah tercatat.</p></div><div className="heading-actions"><Link className="secondary" href="/sertifikat"><Icon name="archive" size={18}/> Daftar sertifikat</Link></div></div>
        <CertificateSummary />
        <p><Link className="secondary" href="/cmc">Pengajuan dan riwayat CMC · ruang PIC laboratorium</Link></p>
        <CertificateHistory />
      </div>
    </main>
  </div>;
}

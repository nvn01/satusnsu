"use client";

import { useEffect, useState, useSyncExternalStore } from "react";
import { ChevronDown } from "lucide-react";
import Image from "next/image";
import SpartaAnalytics from "./SpartaAnalytics";
import CertificateHistory from "./CertificateHistory";
import MRQDashboard from "./MRQDashboard";
import DataExploration from "./DataExploration";
import explorationStyles from "./data-exploration.module.css";

type IconName = "dashboard" | "science" | "qms" | "service" | "cooperation" | "financial";
type NavGroup = { label: string; icon: IconName; items?: string[] };
const subscribeDate = () => () => undefined;
const currentDate = () => new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric", weekday: "long", timeZone: "Asia/Jakarta" }).format(new Date());

// The full navigation follows the director's layout. Other sections receive
// their own data sources later; the current screen only reports SPARTA facts.
const navigation: NavGroup[] = [
  { label: "Dashboard", icon: "dashboard" },
  { label: "Scientific", icon: "science", items: ["CMC", "Key Comparison", "Peer Review", "New Development", "Recalibration", "SNSU Guideline", "Scientific Paper"] },
  { label: "QMS", icon: "qms", items: ["Compliance", "Human Resources"] },
  { label: "Services", icon: "service", items: ["Certificate Issued", "Turnaround Time", "Backlog Rate", "Satisfaction Score", "Certificate Accuracy", "CRM", "PT"] },
  { label: "Cooperation", icon: "cooperation", items: ["Int’l Representation", "National Cooperation", "Int’l Cooperation"] },
  { label: "Financial", icon: "financial", items: ["Budget", "PNBP", "Grant", "Maintenance"] },
];

function Icon({ name }: { name: IconName }) {
  const common = { width: 20, height: 20, viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", strokeWidth: 1.8, strokeLinecap: "round" as const, strokeLinejoin: "round" as const, "aria-hidden": true };
  if (name === "dashboard") return <svg {...common}><rect x="3" y="3" width="7" height="7" rx="1" /><rect x="14" y="3" width="7" height="7" rx="1" /><rect x="3" y="14" width="7" height="7" rx="1" /><rect x="14" y="14" width="7" height="7" rx="1" /></svg>;
  if (name === "science") return <svg {...common}><path d="M9 3h6" /><path d="M10 3v6l-5.2 8.4A2.3 2.3 0 0 0 6.8 21h10.4a2.3 2.3 0 0 0 2-3.6L14 9V3" /><path d="M7.4 16h9.2" /></svg>;
  if (name === "qms") return <svg {...common}><path d="m12 3 7 3v5c0 4.7-2.8 8-7 10-4.2-2-7-5.3-7-10V6l7-3Z" /><path d="m9 12 2 2 4-4" /></svg>;
  if (name === "service") return <svg {...common}><path d="M4 5h16v14H4z" /><path d="M8 3v4M16 3v4M4 10h16" /><path d="m9 15 2 2 4-4" /></svg>;
  if (name === "cooperation") return <svg {...common}><circle cx="8" cy="8" r="3" /><circle cx="17" cy="9" r="2.5" /><path d="M3 20c.5-4 2.2-6 5-6s4.5 2 5 6" /><path d="M14 15c3.5-.4 5.7 1.2 6.5 4.5" /></svg>;
  return <svg {...common}><path d="M4 20V10M9 20V4M15 20v-7M20 20V7" /><path d="M2 20h20" /></svg>;
}

export default function Home() {
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [dashboard, setDashboard] = useState("snsu");
  const [user, setUser] = useState<{ displayName: string; jobTitle: string } | null>(null);
  const [signingOut, setSigningOut] = useState(false);
  const [signOutError, setSignOutError] = useState("");
  useEffect(() => {
    fetch("/api/auth/me", { credentials: "same-origin", cache: "no-store" })
      .then(async (response) => { if (response.ok) setUser(await response.json()); else window.location.replace("/login"); })
      .catch(() => window.location.replace("/login"));
  }, []);
  const initials = user?.displayName.split(" ").map((part) => part[0]).slice(0, 2).join("") ?? "··";
  async function signOut() {
    if (signingOut) return;
    setSigningOut(true);
    setSignOutError("");
    try {
      const response = await fetch("/api/auth/logout", { method: "POST", credentials: "same-origin", cache: "no-store" });
      if (!response.ok) throw new Error("Logout gagal");
      window.location.replace("/login");
    } catch {
      setSignOutError("Gagal keluar. Coba lagi.");
      setSigningOut(false);
    }
  }
  const today = useSyncExternalStore(subscribeDate, currentDate, () => "");

  return <div className="app-shell">
    <aside className={`sidebar ${sidebarOpen ? "sidebar-open" : ""}`}>
      <div className="brand-block"><Image className="brand-mark" src="/snsu-si-logo.png" alt="Logo SI Satuan Internasional" width={58} height={58} priority /><div><strong>SATU SNSU</strong><span>Data &amp; Kinerja</span></div><button className="sidebar-close" type="button" aria-label="Tutup navigasi" onClick={() => setSidebarOpen(false)}>×</button></div>
      <nav className="main-nav" aria-label="Navigasi utama"><p className="nav-label">Menu utama</p>{navigation.map((group) => <div className="nav-group" key={group.label}><button className={`nav-parent ${group.label === "Dashboard" ? "active" : ""}`} type="button"><span className="nav-icon"><Icon name={group.icon} /></span><span>{group.label}</span>{group.items ? <ChevronDown size={16} aria-hidden="true" /> : null}</button>{group.items ? <div className="nav-children">{group.items.map((item) => <button type="button" key={item}>{item}</button>)}</div> : null}</div>)}</nav>
    </aside>
    {sidebarOpen ? <button className="sidebar-scrim" aria-label="Tutup navigasi" onClick={() => setSidebarOpen(false)} /> : null}
    <main className="main-area">
      <header className="top-header"><div className="topbar"><button className="menu-button" type="button" aria-label="Buka navigasi" onClick={() => setSidebarOpen(true)}><span /><span /><span /></button><div className="date-block"><strong>{today}</strong></div><div className="header-actions"><details className="account-menu"><summary className="header-profile" aria-label="Buka menu akun"><span>{initials}</span><div><strong>{user?.displayName ?? "Memuat akun"}</strong><small>{user?.jobTitle ?? ""}</small></div><svg className="account-chevron" viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="m5 7.5 5 5 5-5" /></svg></summary><div className="account-popover"><strong>{user?.displayName ?? "Memuat akun"}</strong><small>{user?.jobTitle ?? ""}</small><button type="button" onClick={signOut} disabled={signingOut} aria-busy={signingOut}>{signingOut ? "Sedang keluar…" : "Keluar"}</button>{signOutError ? <small role="alert">{signOutError}</small> : null}</div></details></div></div><div className="page-intro"><div><span className="page-kicker">SNSU MRB &amp; TK</span><h1>Dashboard Kinerja SNSU</h1><p>{dashboard === "services" ? "Permohonan dan layanan dari seluruh laboratorium." : dashboard === "recap" ? "Pola pelanggan dan tagihan berdasarkan parameter Rekap2." : "Ringkasan sertifikat dan kinerja layanan yang tersedia."}</p></div><div className="period-control"><label>Periode data</label><span className="period-static">{dashboard === "services" ? "Acuan sumber pada tiap analisis" : dashboard === "recap" ? "Pilihan snapshot Juli / September 2026" : "Snapshot 18 September 2026"}</span></div></div></header>
      <div className="dashboard-canvas"><nav className={explorationStyles.tabs} aria-label="Kelompok analisis dashboard">{[["snsu", "Kinerja SNSU"], ["mrq", "Kinerja MRQ"], ["services", "Layanan lintas lab"], ["recap", "Pelanggan & tagihan · Rekap2"]].map(([key, label]) => <button key={key} type="button" aria-current={dashboard === key ? "page" : undefined} onClick={() => setDashboard(key)}>{label}</button>)}</nav>{dashboard === "snsu" && <><CertificateHistory /><SpartaAnalytics /></>}{dashboard === "mrq" && <MRQDashboard />}{(dashboard === "services" || dashboard === "recap") && <DataExploration key={dashboard} kind={dashboard} />}</div>
    </main>
  </div>;
}

"use client";

import { useEffect, useState, type ReactNode } from "react";
import Image from "next/image";
import SpartaSummary from "./SpartaSummary";

type IconName = "dashboard" | "science" | "qms" | "service" | "cooperation" | "financial";
type NavGroup = { label: string; icon: IconName; items?: string[] };

const navigation: NavGroup[] = [
  { label: "Dashboard", icon: "dashboard" },
  { label: "Scientific", icon: "science", items: ["CMC", "Key Comparison", "Peer Review", "New Development", "Recalibration", "SNSU Guideline", "Scientific Paper"] },
  { label: "QMS", icon: "qms", items: ["Compliance", "Human Resources"] },
  { label: "Services", icon: "service", items: ["Certificate Issued", "Turnaround Time", "Backlog Rate", "Satisfaction Score", "Certificate Accuracy", "CRM", "PT"] },
  { label: "Cooperation", icon: "cooperation", items: ["Int’l Representation", "National Cooperation", "Int’l Cooperation"] },
  { label: "Financial", icon: "financial", items: ["Budget", "PNBP", "Grant", "Maintenance"] },
];

const serviceMetrics = [
  { label: "Certificate Issued", value: "2.549", detail: "+5,2% dari 2025", tone: "blue" },
  { label: "Turnaround Time", value: "8,4 hari", detail: "Target ≤ 10 hari", tone: "teal" },
  { label: "Backlog Rate", value: "3,1%", detail: "76 layanan terbuka", tone: "amber" },
  { label: "Satisfaction Score", value: "94,2%", detail: "1.086 respons", tone: "violet" },
  { label: "Certificate Accuracy", value: "99,1%", detail: "23 revisi tahun ini", tone: "green" },
  { label: "CRM", value: "186 PT", detail: "Pelanggan aktif", tone: "navy" },
  { label: "PT", value: "112", detail: "Perusahaan terlayani", tone: "cyan" },
];

function Icon({ name, size = 20 }: { name: IconName; size?: number }) {
  const common = { width: size, height: size, viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", strokeWidth: 1.8, strokeLinecap: "round" as const, strokeLinejoin: "round" as const, "aria-hidden": true };
  if (name === "dashboard") return <svg {...common}><rect x="3" y="3" width="7" height="7" rx="1" /><rect x="14" y="3" width="7" height="7" rx="1" /><rect x="3" y="14" width="7" height="7" rx="1" /><rect x="14" y="14" width="7" height="7" rx="1" /></svg>;
  if (name === "science") return <svg {...common}><path d="M9 3h6" /><path d="M10 3v6l-5.2 8.4A2.3 2.3 0 0 0 6.8 21h10.4a2.3 2.3 0 0 0 2-3.6L14 9V3" /><path d="M7.4 16h9.2" /></svg>;
  if (name === "qms") return <svg {...common}><path d="m12 3 7 3v5c0 4.7-2.8 8-7 10-4.2-2-7-5.3-7-10V6l7-3Z" /><path d="m9 12 2 2 4-4" /></svg>;
  if (name === "service") return <svg {...common}><path d="M4 5h16v14H4z" /><path d="M8 3v4M16 3v4M4 10h16" /><path d="m9 15 2 2 4-4" /></svg>;
  if (name === "cooperation") return <svg {...common}><circle cx="8" cy="8" r="3" /><circle cx="17" cy="9" r="2.5" /><path d="M3 20c.5-4 2.2-6 5-6s4.5 2 5 6" /><path d="M14 15c3.5-.4 5.7 1.2 6.5 4.5" /></svg>;
  return <svg {...common}><path d="M4 20V10M9 20V4M15 20v-7M20 20V7" /><path d="M2 20h20" /></svg>;
}

function Chevron() {
  return <svg width="16" height="16" viewBox="0 0 20 20" fill="none" aria-hidden="true"><path d="m6 8 4 4 4-4" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" /></svg>;
}

function SectionTitle({ eyebrow, title, action }: { eyebrow: string; title: string; action?: string }) {
  return <div className="section-title"><div><span>{eyebrow}</span><h2>{title}</h2></div>{action ? <button className="text-action" type="button">{action}<span aria-hidden="true">→</span></button> : null}</div>;
}

function Card({ children, className = "" }: { children: ReactNode; className?: string }) {
  return <article className={`card ${className}`}>{children}</article>;
}

function MiniBars({ values }: { values: number[] }) {
  return <div className="mini-bars" aria-hidden="true">{values.map((value, index) => <span key={`${value}-${index}`} style={{ height: `${value}%` }} />)}</div>;
}

function DonutChart() {
  return <div className="donut-wrap"><div className="donut" role="img" aria-label="Komposisi pendidikan: S3 18 persen, S2 46 persen, S1 31 persen, lainnya 5 persen"><div className="donut-center"><strong>126</strong><span>pegawai</span></div></div><div className="donut-legend"><span><i className="legend-s3" />S3 <b>18%</b></span><span><i className="legend-s2" />S2 <b>46%</b></span><span><i className="legend-s1" />S1 <b>31%</b></span><span><i className="legend-other" />Lainnya <b>5%</b></span></div></div>;
}

function RevenueChart() {
  const points = "16,122 82,101 148,111 214,72 280,88 346,39";
  return <div className="revenue-chart"><div className="chart-scale" aria-hidden="true"><span>15 M</span><span>10 M</span><span>5 M</span><span>0</span></div><svg viewBox="0 0 364 146" role="img" aria-label="Grafik PNBP 2021 sampai 2026 dengan tren meningkat"><defs><linearGradient id="revenueFill" x1="0" x2="0" y1="0" y2="1"><stop offset="0%" stopColor="#2196e8" stopOpacity="0.33" /><stop offset="100%" stopColor="#2196e8" stopOpacity="0.02" /></linearGradient></defs><g className="grid-lines"><line x1="8" y1="16" x2="356" y2="16" /><line x1="8" y1="54" x2="356" y2="54" /><line x1="8" y1="92" x2="356" y2="92" /><line x1="8" y1="130" x2="356" y2="130" /></g><path d={`M ${points} L346 130 L16 130 Z`} fill="url(#revenueFill)" /><polyline points={points} fill="none" stroke="#168ed9" strokeWidth="3.2" strokeLinecap="round" strokeLinejoin="round" />{points.split(" ").map((point) => { const [cx, cy] = point.split(","); return <circle key={point} cx={cx} cy={cy} r="4.5" fill="#fff" stroke="#168ed9" strokeWidth="3" />; })}</svg><div className="chart-years" aria-hidden="true"><span>2021</span><span>2022</span><span>2023</span><span>2024</span><span>2025</span><span>2026</span></div></div>;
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
  return <div className="app-shell">
    <aside className={`sidebar ${sidebarOpen ? "sidebar-open" : ""}`}>
      <div className="brand-block"><Image className="brand-mark" src="/snsu-si-logo.png" alt="Logo SI Satuan Internasional" width={58} height={58} priority /><div><strong>SATU SNSU</strong><span>Data &amp; Kinerja</span></div><button className="sidebar-close" type="button" aria-label="Tutup navigasi" onClick={() => setSidebarOpen(false)}>×</button></div>
      <nav className="main-nav" aria-label="Navigasi utama"><p className="nav-label">Menu utama</p>{navigation.map((group) => <div className="nav-group" key={group.label}><button className={`nav-parent ${group.label === "Dashboard" ? "active" : ""}`} type="button"><span className="nav-icon"><Icon name={group.icon} /></span><span>{group.label}</span>{group.items ? <Chevron /> : null}</button>{group.items ? <div className="nav-children">{group.items.map((item) => <button type="button" key={item}>{item}</button>)}</div> : null}</div>)}</nav>
      <div className="sidebar-user"><div className="avatar">{initials}</div><div><strong>{user?.displayName ?? "Memuat akun"}</strong><span>{user?.jobTitle ?? ""}</span></div><button type="button" aria-label="Keluar dari akun" onClick={signOut}>Keluar</button></div>
    </aside>
    {sidebarOpen ? <button className="sidebar-scrim" aria-label="Tutup navigasi" onClick={() => setSidebarOpen(false)} /> : null}

    <main className="main-area">
      <header className="top-header"><div className="topbar"><button className="menu-button" type="button" aria-label="Buka navigasi" onClick={() => setSidebarOpen(true)}><span /><span /><span /></button><div className="date-block"><span>Kamis</span><strong>24 September 2026</strong></div><div className="header-actions"><button type="button" aria-label="Pencarian"><svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="11" cy="11" r="7" /><path d="m16 16 5 5" /></svg></button><button type="button" aria-label="Notifikasi" className="notification-button"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9" /><path d="M10 21h4" /></svg><i /></button><div className="header-profile"><span>{initials}</span><div><strong>{user?.displayName ?? "Memuat akun"}</strong><small>{user?.jobTitle ?? ""}</small></div></div></div></div><div className="page-intro"><div><span className="page-kicker">Direktorat SNSU MRB</span><h1>Dashboard Kinerja SNSU</h1><p>Ringkasan layanan, sumber daya, mutu, kerja sama, dan keuangan.</p></div><div className="period-control"><label htmlFor="period">Periode laporan</label><select id="period" defaultValue="2026"><option value="2026">Januari – September 2026</option><option value="2025">Januari – Desember 2025</option></select></div></div></header>

      <div className="dashboard-canvas">
        <SpartaSummary />
        <div className="status-banner"><div className="status-icon" aria-hidden="true">i</div><div><strong>Dasbor dalam pengembangan</strong><span>Bagian SPARTA memakai data ekspor 2026. Indikator lain di bawahnya masih contoh sampai sumber datanya tersedia.</span></div><button type="button">Lihat riwayat data <span aria-hidden="true">→</span></button></div>

        <section className="dashboard-section"><SectionTitle eyebrow="Human resources" title="Sumber daya manusia" action="Buka analisis" /><div className="people-grid">
          <Card className="people-card personnel-card"><div className="card-top"><span>Jumlah pegawai</span><button type="button" aria-label="Lihat detail jumlah pegawai">↗</button></div><div className="big-value"><strong>126</strong><span>orang</span></div><div className="personnel-footer"><span><i />118 aktif</span><span>8 penugasan</span></div></Card>
          <Card className="people-card"><div className="card-top"><span>Gender</span><button type="button" aria-label="Lihat detail gender">↗</button></div><div className="gender-chart"><div><strong>58</strong><span>Perempuan</span><i style={{ height: "68%" }} /></div><div><strong>68</strong><span>Laki-laki</span><i style={{ height: "80%" }} /></div></div></Card>
          <Card className="people-card education-card"><div className="card-top"><span>Pendidikan</span><button type="button" aria-label="Lihat detail pendidikan">↗</button></div><DonutChart /></Card>
          <Card className="people-card"><div className="card-top"><span>Jabatan fungsional</span><button type="button" aria-label="Lihat detail jabatan fungsional">↗</button></div><MiniBars values={[36, 58, 82, 66, 44]} /><div className="bar-labels"><span>Penera</span><span>PM</span><span>Peneliti</span><span>Teknisi</span><span>Lainnya</span></div></Card>
        </div></section>

        <section className="dashboard-section performance-section"><SectionTitle eyebrow="Financial & key performance" title="Kinerja direktorat" action="Lihat seluruh indikator" /><div className="performance-grid">
          <Card className="revenue-card"><div className="chart-card-header"><div><span>Realisasi PNBP</span><strong>Rp12,8 miliar</strong></div><div className="growth-chip">↑ 8,6%</div></div><RevenueChart /></Card>
          <Card className="target-card"><div className="card-top"><span>Indikator kinerja</span><button type="button" aria-label="Lihat detail indikator">↗</button></div><div className="target-score"><strong>78%</strong><span>14 dari 18 indikator mencapai target</span></div><div className="progress-track"><i /></div><div className="target-list"><span><i className="status-good" />14 sesuai target</span><span><i className="status-warning" />3 perlu perhatian</span><span><i className="status-bad" />1 di bawah target</span></div></Card>
          <Card className="qms-card"><div className="card-top"><span>QMS compliance</span><button type="button" aria-label="Lihat detail QMS">↗</button></div><div className="qms-score"><strong>92</strong><span>/100</span></div><p>23 dari 25 persyaratan telah sesuai.</p><div className="qms-note"><span>2</span> tindak lanjut audit terbuka</div></Card>
        </div></section>

        <section className="dashboard-section"><SectionTitle eyebrow="Services" title="Kinerja layanan" action="Buka data layanan" /><div className="service-grid">{serviceMetrics.map((metric, index) => <Card className={`service-card tone-${metric.tone} ${index === 0 ? "service-featured" : ""}`} key={metric.label}><div className="service-card-head"><span className="metric-icon"><Icon name="service" size={18} /></span><button type="button" aria-label={`Buka ${metric.label}`}>↗</button></div><span className="service-label">{metric.label}</span><strong>{metric.value}</strong><small>{metric.detail}</small>{index === 0 ? <MiniBars values={[42, 54, 49, 67, 73, 88, 82]} /> : null}</Card>)}</div></section>

        <section className="dashboard-section bottom-section"><div className="bottom-grid">
          <Card className="cooperation-card"><SectionTitle eyebrow="Cooperation" title="Kerja sama" /><div className="cooperation-list"><button type="button"><span><i className="cooperation-icon">IN</i><b>Representasi internasional</b></span><strong>24</strong></button><button type="button"><span><i className="cooperation-icon national">ID</i><b>Kerja sama nasional</b></span><strong>38</strong></button><button type="button"><span><i className="cooperation-icon global">GL</i><b>Kerja sama internasional</b></span><strong>17</strong></button></div></Card>
          <Card className="financial-card"><SectionTitle eyebrow="Financial" title="Ringkasan keuangan" /><div className="finance-summary"><div className="budget-ring"><div><strong>74%</strong><span>terserap</span></div></div><div className="finance-values"><span><small>Anggaran</small><strong>Rp18,4 M</strong></span><span><small>Realisasi</small><strong>Rp13,6 M</strong></span><span><small>Grant</small><strong>Rp2,1 M</strong></span><span><small>Maintenance</small><strong>Rp1,4 M</strong></span></div></div></Card>
        </div></section>
      </div>
    </main>
  </div>;
}

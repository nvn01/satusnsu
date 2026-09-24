"use client";

import Image from "next/image";
import { useState, type ReactNode } from "react";

type IconName = "dashboard" | "tools" | "order" | "calendar" | "report" | "import" | "history" | "archive";

const navigation: Array<{ section?: string; label: string; icon: IconName; active?: boolean }> = [
  { section: "Ruang kerja", label: "Dasbor", icon: "dashboard", active: true },
  { label: "Daftar Alat", icon: "tools" },
  { label: "Permohonan Kalibrasi", icon: "order" },
  { label: "Jadwal Kalibrasi", icon: "calendar" },
  { label: "Laporan Hasil", icon: "report" },
  { label: "Impor Data", icon: "import" },
  { section: "Pantauan & aktivitas", label: "Riwayat Validasi", icon: "history" },
  { label: "Arsip Ekspor", icon: "archive" },
];

const weeklyActivity = [
  { label: "Minggu 1", incoming: 8, completed: 6 },
  { label: "Minggu 2", incoming: 13, completed: 9 },
  { label: "Minggu 3", incoming: 11, completed: 12 },
  { label: "Minggu 4", incoming: 16, completed: 12 },
];

const instrumentTypes = [
  { label: "Timbangan elektronik", value: 31 },
  { label: "Standar massa", value: 24 },
  { label: "Sel beban", value: 18 },
  { label: "Transduser torsi dan lainnya", value: 27 },
];

const recentRequests = [
  { id: "MSS-2609-041", pemohon: "PT Kalibrasi Nusantara", alat: "Timbangan elektronik", tanggal: "24 Sep 2026", status: "Diajukan" },
  { id: "MSS-2609-040", pemohon: "PT Prima Metrologi", alat: "Standar massa", tanggal: "23 Sep 2026", status: "Perlu Perbaikan" },
  { id: "MSS-2609-039", pemohon: "CV Presisi Utama", alat: "Sel beban", tanggal: "22 Sep 2026", status: "Disetujui" },
  { id: "MSS-2609-038", pemohon: "PT Instrumen Jaya", alat: "Transduser torsi", tanggal: "21 Sep 2026", status: "Draf" },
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

function Panel({ children, className = "" }: { children: ReactNode; className?: string }) {
  return <section className={`panel ${className}`}>{children}</section>;
}

export default function Home() {
  const [sidebarOpen, setSidebarOpen] = useState(false);

  return <div className="massa-app">
    <aside className={`sidebar ${sidebarOpen ? "open" : ""}`}>
      <div className="brand"><Image src="/snsu-si-logo.png" alt="Logo SI Satuan Internasional" width={48} height={48} priority/><div><strong>Laboratorium SNSU Massa</strong><span>Satu SNSU</span></div><button type="button" aria-label="Tutup navigasi" onClick={() => setSidebarOpen(false)}>×</button></div>
      <nav aria-label="Navigasi Laboratorium Massa">{navigation.map((item) => <div className="nav-entry" key={item.label}>{item.section ? <p>{item.section}</p> : null}<button className={item.active ? "active" : ""} type="button"><Icon name={item.icon}/><span>{item.label}</span>{item.active ? <i/> : null}</button></div>)}</nav>
      <div className="sidebar-user"><span>FI</span><div><strong>Fadhli Ihsan</strong><small>Staf Laboratorium Massa</small></div><button type="button" aria-label="Buka menu akun">⌄</button></div>
    </aside>
    {sidebarOpen ? <button className="scrim" type="button" aria-label="Tutup navigasi" onClick={() => setSidebarOpen(false)}/> : null}

    <main>
      <header className="topbar"><button className="menu-button" type="button" aria-label="Buka navigasi" onClick={() => setSidebarOpen(true)}><span/><span/><span/></button><div className="search"><svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="11" cy="11" r="7"/><path d="m16 16 5 5"/></svg><span>Cari permohonan, alat, atau laporan</span><kbd>Ctrl K</kbd></div><div className="top-actions"><button type="button" aria-label="Ubah tema">☾</button><button className="bell" type="button" aria-label="Notifikasi"><svg viewBox="0 0 24 24"><path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9M10 21h4"/></svg><i/></button><div className="profile"><span>FI</span><div><strong>Fadhli Ihsan</strong><small>Laboratorium Massa</small></div></div></div></header>

      <div className="content">
        <div className="page-heading"><div><span>Dasbor Laboratorium</span><h1>Laboratorium SNSU Massa</h1><p>Pantau data alat, permohonan kalibrasi, validasi, dan laporan dalam satu ruang kerja.</p></div><div className="heading-actions"><button className="secondary" type="button"><Icon name="import" size={18}/> Impor Excel</button><button className="primary" type="button">＋ Tambah Data</button></div></div>

        <div className="overview-grid">
          <Panel className="trend-panel">
            <div className="trend-heading"><div><span>Enam bulan terakhir</span><h2>Tren penyelesaian kalibrasi</h2></div><div className="trend-total"><strong>39</strong><span>Selesai September</span></div></div>
            <div className="trend-chart">
              <svg viewBox="0 0 720 190" role="img" aria-label="Jumlah kalibrasi selesai dari April sampai September: 24, 28, 31, 35, 34, dan 39">
                <defs><linearGradient id="trend-fill" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stopColor="#67bdb2" stopOpacity="0.38"/><stop offset="100%" stopColor="#67bdb2" stopOpacity="0.03"/></linearGradient></defs>
                <g className="trend-grid"><line x1="24" y1="30" x2="696" y2="30"/><line x1="24" y1="82" x2="696" y2="82"/><line x1="24" y1="134" x2="696" y2="134"/></g>
                <path className="trend-area" d="M24 132 C70 128 96 116 154 110 S244 96 284 92 S390 66 414 64 S520 76 544 70 S650 36 696 30 L696 160 L24 160 Z"/>
                <path className="trend-line" d="M24 132 C70 128 96 116 154 110 S244 96 284 92 S390 66 414 64 S520 76 544 70 S650 36 696 30"/>
                <g className="trend-points"><circle cx="24" cy="132" r="5"/><circle cx="154" cy="110" r="5"/><circle cx="284" cy="92" r="5"/><circle cx="414" cy="64" r="5"/><circle cx="544" cy="70" r="5"/><circle cx="696" cy="30" r="6"/></g>
              </svg>
              <div className="trend-labels"><span>Apr<small>24</small></span><span>Mei<small>28</small></span><span>Jun<small>31</small></span><span>Jul<small>35</small></span><span>Agu<small>34</small></span><span>Sep<small>39</small></span></div>
            </div>
          </Panel>
          <div className="side-summary">
            <Panel className="status-panel"><div className="panel-title"><h3>Status data September</h3><span>Perlu ditinjau</span></div><div className="status-list"><div><span>Draf</span><strong>12</strong></div><div><span>Diajukan</span><strong>4</strong></div><div><span>Perlu perbaikan</span><strong className="danger">2</strong></div><div><span>Disetujui</span><strong className="success">30</strong></div></div></Panel>
            <div className="notice"><span>i</span><p><strong>2 permohonan mendekati batas waktu.</strong> Periksa jadwal kalibrasi sebelum 26 September 2026.</p></div>
          </div>
        </div>

        <div className="workspace-grid">
          <Panel className="analytics-panel"><div className="section-header"><div><span>Aktivitas operasional</span><h2>Kinerja kalibrasi September</h2></div><button type="button">Lihat analisis →</button></div><p className="section-description">Perbandingan permohonan masuk dan pekerjaan selesai, serta komposisi jenis alat yang ditangani laboratorium.</p><div className="analytics-body"><div className="weekly-activity"><div className="chart-legend"><span><i className="incoming-dot"/>Permohonan masuk</span><span><i className="completed-dot"/>Selesai</span></div><div className="activity-bars">{weeklyActivity.map((week) => <div className="activity-column" key={week.label}><div className="bar-pair"><i className="incoming-bar" style={{ height: `${week.incoming * 7}px` }}><b>{week.incoming}</b></i><i className="completed-bar" style={{ height: `${week.completed * 7}px` }}><b>{week.completed}</b></i></div><span>{week.label}</span></div>)}</div></div><div className="instrument-breakdown"><h3>Jenis alat dilayani</h3>{instrumentTypes.map((item) => <div className="instrument-row" key={item.label}><div><span>{item.label}</span><strong>{item.value}%</strong></div><i><b style={{ width: `${item.value}%` }}/></i></div>)}</div></div><div className="analytics-footer"><span><small>Rata-rata waktu penyelesaian</small><strong>17 hari</strong></span><span><small>Selesai tepat waktu</small><strong>89%</strong></span><span><small>Jatuh tempo 7 hari</small><strong className="warning-value">6 permohonan</strong></span></div></Panel>

          <div className="right-column">
            <Panel className="period-panel"><div className="panel-title"><h3>Ringkasan periode</h3><span className="ready">Aktif</span></div><span className="period-label">Periode laporan</span><strong className="period-name">September 2026</strong><div className="period-detail"><span><i>48</i><small>Permohonan</small></span><span><i>72</i><small>Alat</small></span><span><i>39</i><small>Laporan</small></span></div><div className="deadline"><span>⌁</span><div><small>Batas pengajuan</small><strong>30 September 2026</strong></div></div></Panel>
            <Panel className="quick-panel"><h3>Aksi cepat</h3><button type="button"><Icon name="tools" size={18}/><span><strong>Tambah data alat</strong><small>Catat alat dan status kalibrasi</small></span>→</button><button type="button"><Icon name="report" size={18}/><span><strong>Buat laporan hasil</strong><small>Mulai dari permohonan yang selesai</small></span>→</button></Panel>
          </div>
        </div>

        <Panel className="orders-panel"><div className="section-header"><div><span>Aktivitas terbaru</span><h2>Permohonan kalibrasi terakhir</h2></div><button type="button">Lihat semua permohonan →</button></div><div className="table-wrap"><table><thead><tr><th>No. permohonan</th><th>Pemohon</th><th>Jenis alat</th><th>Tanggal</th><th>Status</th><th><span className="sr-only">Aksi</span></th></tr></thead><tbody>{recentRequests.map((request) => <tr key={request.id}><td><strong>{request.id}</strong></td><td>{request.pemohon}</td><td>{request.alat}</td><td>{request.tanggal}</td><td><span className={`status-badge ${request.status.toLowerCase().replaceAll(" ", "-")}`}>{request.status}</span></td><td><button type="button" aria-label={`Buka permohonan ${request.id}`}>→</button></td></tr>)}</tbody></table></div></Panel>
      </div>
    </main>
  </div>;
}

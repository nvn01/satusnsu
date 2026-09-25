"use client";

import Image from "next/image";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import styles from "./sparta.module.css";

const sheets = [
  "Daftar Order", "Daftar Pelaksana", "Daftar Penyelia", "Billing",
  "Perubahan Target Selesai", "Perubahan Target Terima Alat", "Revisi Sertifikat",
];
type User = { username: string; displayName: string; jobTitle: string };
type Row = { sourceRowNumber: number; fields: Record<string, string | number | null> };
type Records = { sheet: string; page: number; pageSize: number; total: number; records: Row[] };

export default function SpartaDataPage() {
  const [user, setUser] = useState<User | null>(null);
  const [checking, setChecking] = useState(true);
  const [error, setError] = useState("");
  const [sheet, setSheet] = useState(sheets[0]);
  const [page, setPage] = useState(1);
  const [data, setData] = useState<Records | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    fetch("/api/auth/me", { credentials: "same-origin", cache: "no-store" })
      .then(async (response) => { if (response.ok) setUser(await response.json()); else window.location.replace("/login"); })
      .finally(() => setChecking(false));
  }, []);

  const load = useCallback(async () => {
    if (!user) return;
    setLoading(true);
    setError("");
    try {
      const response = await fetch(`/api/sparta/records?sheet=${encodeURIComponent(sheet)}&page=${page}`, { credentials: "same-origin", cache: "no-store" });
      if (response.status === 401) { window.location.replace("/login"); return; }
      if (!response.ok) throw new Error("Data SPARTA belum tersedia.");
      setData(await response.json());
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Gagal memuat data.");
    } finally { setLoading(false); }
  }, [user, sheet, page]);

  useEffect(() => { const timer = setTimeout(() => { void load(); }, 0); return () => clearTimeout(timer); }, [load]);

  async function signOut() {
    await fetch("/api/auth/logout", { method: "POST", credentials: "same-origin" });
    window.location.replace("/login");
  }

  const columns = data?.records[0] ? Object.keys(data.records[0].fields) : [];
  return <main className={styles.page}>
    <header className={styles.header}>
      <div className={styles.brand}><Image src="/snsu-si-logo.png" alt="Logo SI" width={42} height={42}/><div><strong>Data SPARTA · Lab Massa</strong><span>Rekap kalibrasi dan sertifikat 2026</span></div></div>
      <Link href="/">Kembali ke dasbor</Link>
    </header>
    <section className={styles.intro}>
      <div><p className={styles.eyebrow}>SUMBER DATA · 18 SEPTEMBER 2026</p><h1>Rincian data SPARTA</h1>
      <p>Data dibaca dari satu ekspor SPARTA. Pilih lembar untuk melihat semua kolom asli yang terkait Laboratorium Massa. Perubahan data tetap dilakukan di SPARTA.</p></div>
      {user ? <div className={styles.account}><span>{user.displayName}<small>{user.jobTitle}</small></span><button onClick={signOut}>Keluar</button></div> : null}
    </section>
    {checking || !user ? <p className={styles.message}>Memeriksa sesi…</p> :
      <section className={styles.data}>
        <div className={styles.tabs} role="tablist" aria-label="Lembar SPARTA">
          {sheets.map((name) => <button role="tab" aria-selected={sheet === name} className={sheet === name ? styles.active : ""} key={name} onClick={() => { setSheet(name); setPage(1); setData(null); }}>{name}</button>)}
        </div>
        <div className={styles.tableHeader}><div><h2>{sheet}</h2><p>{loading ? "Memuat…" : `${data?.total.toLocaleString("id-ID") ?? "–"} baris · 25 baris per halaman`}</p></div>
          <div className={styles.pagination}><button disabled={page <= 1 || loading} onClick={() => setPage(page - 1)}>← Sebelumnya</button><span>Halaman {page}</span><button disabled={loading || !data || page * data.pageSize >= data.total} onClick={() => setPage(page + 1)}>Berikutnya →</button></div>
        </div>
        {error ? <p role="alert" className={styles.error}>{error}</p> : null}
        <div className={styles.tableWrap}><table><thead><tr><th>Baris sumber</th>{columns.map((key) => <th key={key}>{key}</th>)}</tr></thead>
          <tbody>{data?.records.map((row) => <tr key={row.sourceRowNumber}><td>{row.sourceRowNumber}</td>{columns.map((key) => <td key={key}>{row.fields[key] == null ? "–" : String(row.fields[key])}</td>)}</tr>)}</tbody></table>
          {!loading && data?.records.length === 0 ? <p className={styles.message}>Tidak ada baris pada lembar ini.</p> : null}
        </div>
      </section>}
  </main>;
}

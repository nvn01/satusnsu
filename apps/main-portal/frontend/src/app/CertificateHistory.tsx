"use client";

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import styles from "./certificate-history.module.css";

type Year = { year: number; total: number; mrb: number; tk: number; massa: number; external: number; internal: number; interlab: number };
type RecordRow = { certificate: string; order: string; field: string; directorate: string; relation: string; owner: string; authorized: string };
type Records = { total: number; page: number; pageSize: number; records: RecordRow[] };
const format = (value: number) => value.toLocaleString("id-ID");
const relationName: Record<string, string> = { E: "Eksternal", IL: "Internal laboratorium", AL: "Antarlaboratorium" };
const relationPalette = ["#1386cf", "#49bfac", "#f0a335"];

export default function CertificateHistory() {
  const [years, setYears] = useState<Year[] | null>(null);
  const [selected, setSelected] = useState<number | null>(null);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [records, setRecords] = useState<Records | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    fetch("/api/certificates/history", { cache: "no-store" })
      .then(async response => { if (!response.ok) throw new Error(); setYears((await response.json()).years); })
      .catch(() => setError("Riwayat sertifikat belum tersedia."));
  }, []);
  useEffect(() => {
    if (selected === null) return;
    const controller = new AbortController();
    const timer = window.setTimeout(() => {
      const query = new URLSearchParams({ year: String(selected), page: String(page), q: search.trim() });
      fetch(`/api/certificates/records?${query}`, { cache: "no-store", signal: controller.signal })
        .then(async response => { if (!response.ok) throw new Error(); setRecords(await response.json()); })
        .catch(cause => { if (cause.name !== "AbortError") setRecords(null); });
    }, 200);
    return () => { window.clearTimeout(timer); controller.abort(); };
  }, [selected, page, search]);
  useEffect(() => {
    if (selected === null) return;
    const onKey = (event: KeyboardEvent) => { if (event.key === "Escape") setSelected(null); };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => { document.removeEventListener("keydown", onKey); document.body.style.overflow = ""; };
  }, [selected]);
  if (error) return <p className={styles.message}>{error}</p>;
  if (!years) return <p className={styles.message}>Memuat riwayat sertifikat…</p>;
  const max = Math.max(...years.map(item => item.total), 1);
  const total = years.reduce((sum, item) => sum + item.total, 0);
  const external = years.reduce((sum, item) => sum + item.external, 0);
  const internal = years.reduce((sum, item) => sum + item.internal, 0);
  const interlab = years.reduce((sum, item) => sum + item.interlab, 0);
  const known = external + internal + interlab;
  function open(year: number) { setSelected(year); setPage(1); setSearch(""); setRecords(null); }
  return <section className={styles.section}>
    <div className={styles.heading}><div><span>RIWAYAT SERTIFIKAT</span><h2>Perkembangan 2020–2026</h2><p>Nomor sertifikat yang sama dihitung sekali meski muncul di dua berkas.</p></div><strong>{format(total)}<small> sertifikat</small></strong></div>
    <div className={styles.layout}>
      <div className={styles.chart} role="group" aria-label="Sertifikat menurut tahun">
        {years.map(item => {
          const isCurrentYear = item.year === 2026;
          const isPeakYear = item.total === max;
          const barColor = isCurrentYear ? "#49bfac" : isPeakYear ? "#1386cf" : "#4a9fd8";
          return <button key={item.year} type="button" onClick={() => open(item.year)} aria-label={`Lihat ${format(item.total)} sertifikat tahun ${item.year}`}>
            <strong>{format(item.total)}</strong><span><i style={{ height: `${item.total / max * 100}%`, background: barColor }} /></span><small>{item.year}</small>
          </button>;
        })}
      </div>
      <div className={styles.side}>
        <h3>Jenis pelanggan</h3>
        <p><span><i style={{ display: "inline-block", width: 9, height: 9, borderRadius: "50%", background: relationPalette[0], marginRight: 7 }} />Eksternal</span><strong>{format(external)}</strong></p>
        <p><span><i style={{ display: "inline-block", width: 9, height: 9, borderRadius: "50%", background: relationPalette[1], marginRight: 7 }} />Internal laboratorium</span><strong>{format(internal)}</strong></p>
        <p><span><i style={{ display: "inline-block", width: 9, height: 9, borderRadius: "50%", background: relationPalette[2], marginRight: 7 }} />Antarlaboratorium</span><strong>{format(interlab)}</strong></p>
        <small>Jenis pelanggan tersedia pada {format(known)} dari {format(total)} sertifikat. Data 2026 menggabungkan rekap Juli dan ekspor September.</small>
      </div>
    </div>
    {selected !== null && createPortal(<div className={styles.overlay} role="dialog" aria-modal="true" aria-label={`Sertifikat tahun ${selected}`}>
      <header><div><small>RINCIAN SERTIFIKAT</small><h2>Tahun {selected}</h2></div><button type="button" onClick={() => setSelected(null)} aria-label="Tutup">×</button></header>
      <div className={styles.dialogBody}><div className={styles.controls}><p>{records ? `${format(records.total)} sertifikat` : "Memuat daftar…"}</p><input aria-label="Cari nomor sertifikat, order, atau pemilik" placeholder="Cari sertifikat, order, atau pemilik" value={search} onChange={event => { setSearch(event.target.value); setPage(1); setRecords(null); }}/></div>
        <div className={styles.table}><table><thead><tr><th>No. sertifikat</th><th>No. order</th><th>Bidang</th><th>Direktorat</th><th>Jenis pelanggan</th><th>Nama pemilik</th><th>Disahkan</th></tr></thead><tbody>{records?.records.map(row => <tr key={row.certificate}><td><strong>{row.certificate}</strong></td><td>{row.order}</td><td>{row.field}</td><td>{row.directorate.replace("SNSU_", "") || "–"}</td><td>{relationName[row.relation] ?? "–"}</td><td>{row.owner || "–"}</td><td>{row.authorized}</td></tr>)}</tbody></table>{!records && <p className={styles.message}>Memuat daftar…</p>}{records?.records.length === 0 && <p className={styles.message}>Tidak ada sertifikat yang cocok.</p>}</div>
        <footer><span>Halaman {page}</span><button type="button" disabled={page === 1} onClick={() => { setPage(page - 1); setRecords(null); }}>Sebelumnya</button><button type="button" disabled={!records || page * records.pageSize >= records.total} onClick={() => { setPage(page + 1); setRecords(null); }}>Berikutnya</button></footer>
      </div>
    </div>, document.body)}
  </section>;
}

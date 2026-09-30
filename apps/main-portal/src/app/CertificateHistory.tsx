"use client";

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import RecordTable from "./RecordTable";
import styles from "./certificate-history.module.css";

type Year = { year: number; total: number; mrb: number; tk: number; massa: number; external: number; internal: number; interlab: number };
const format = (value: number) => value.toLocaleString("id-ID");
const relationName: Record<string, string> = { E: "Eksternal", IL: "Internal laboratorium", AL: "Antarlaboratorium" };
const relationShades = ["rgba(17, 156, 217, 0.28)", "rgba(17, 156, 217, 0.16)", "rgba(17, 156, 217, 0.08)"];

export default function CertificateHistory() {
  const [years, setYears] = useState<Year[] | null>(null);
  const [selected, setSelected] = useState<number | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    fetch("/api/certificates/history", { cache: "no-store" })
      .then(async response => { if (!response.ok) throw new Error(); setYears((await response.json()).years); })
      .catch(() => setError("Riwayat sertifikat belum tersedia."));
  }, []);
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
  function open(year: number) { setSelected(year); }
  return <section className={styles.section}>
    <div className={styles.heading}><div><span>RIWAYAT SERTIFIKAT</span><h2>Perkembangan 2020–2026</h2><p>Nomor sertifikat yang sama dihitung sekali meski muncul di dua berkas.</p></div><strong>{format(total)}<small> sertifikat</small></strong></div>
    <div className={styles.layout}>
      <div className={styles.chart} role="group" aria-label="Sertifikat menurut tahun">
        {years.map(item => (
          <button key={item.year} type="button" onClick={() => open(item.year)} aria-label={`Lihat ${format(item.total)} sertifikat tahun ${item.year}`}>
            <span><strong style={{ bottom: `calc(${item.total / max * 100}% + 4px)` }}>{format(item.total)}</strong><i style={{ height: `${item.total / max * 100}%` }} /></span><small>{item.year}</small>
          </button>
        ))}
      </div>
      <div className={styles.side}>
        <div className={styles.sideHeader}><span>Jenis pelanggan</span><span>Jumlah</span></div>
        <p><span>Eksternal</span><strong style={{ background: relationShades[0] }}>{format(external)}</strong></p>
        <p><span>Internal laboratorium</span><strong style={{ background: relationShades[1] }}>{format(internal)}</strong></p>
        <p><span>Antarlaboratorium</span><strong style={{ background: relationShades[2] }}>{format(interlab)}</strong></p>
        <small>Jenis pelanggan tersedia pada {format(known)} dari {format(total)} sertifikat. Data 2026 menggabungkan rekap Juli dan ekspor September.</small>
      </div>
    </div>
    {selected !== null && createPortal(<div className={styles.overlay} role="dialog" aria-modal="true" aria-label={`Sertifikat tahun ${selected}`}>
      <header><div><small>RINCIAN SERTIFIKAT</small><h2>Tahun {selected}</h2></div><button type="button" onClick={() => setSelected(null)} aria-label="Tutup">×</button></header>
      <div className={styles.dialogBody}><RecordTable key={selected} source={{ view: "history", year: selected }} description="Baris sertifikat tervalidasi yang membentuk jumlah tahun ini." badge={`Tahun ${selected}`} initialGroup="Bulan" /></div>
    </div>, document.body)}
  </section>;
}

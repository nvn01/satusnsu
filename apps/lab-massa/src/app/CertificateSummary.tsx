"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import styles from "./certificate-summary.module.css";

type Summary = { total: number; monthly: number[] };
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];

export default function CertificateSummary() {
  const [summary, setSummary] = useState<Summary | null>(null);
  const [july, setJuly] = useState<number | null>(null);
  const [error, setError] = useState(false);
  useEffect(() => {
    fetch("/api/certificates/summary?year=2026", { cache: "no-store" }).then(async response => {
      if (!response.ok) throw new Error("unavailable");
      setSummary(await response.json());
    }).catch(() => setError(true));
    fetch("/api/certificates/summary?year=2026&through=2026-07-08", { cache: "no-store" }).then(async response => {
      if (response.ok) setJuly((await response.json()).total);
    }).catch(() => {});
  }, []);
  const maxMonth = Math.max(...(summary?.monthly ?? [1]), 1);
  return <section className={styles.section}>
    <div className={styles.heading}><div><span>SERTIFIKAT · 2026</span><h2>Sertifikat kalibrasi yang disahkan</h2><p>Hitungan berdasarkan tanggal pengesahan. Asal data tersedia pada rincian tiap sertifikat.</p></div><Link href="/sertifikat?tahun=2026">Buka daftar sertifikat →</Link></div>
    {error ? <p className={styles.unavailable}>Ringkasan sertifikat belum tersedia.</p> : !summary ? <p className={styles.unavailable}>Memuat data…</p> :
      <div className={`${styles.content} ${styles.massaContent}`}>
        <div className={styles.total}><small>Laboratorium Massa</small><strong>{summary.total.toLocaleString("id-ID")}</strong><span>sertifikat disahkan pada 2026</span>{july !== null ? <p><b>{july.toLocaleString("id-ID")}</b> sampai 8 Juli 2026, sesuai angka sertifikat pada PDF MRQ.</p> : null}</div>
        <div className={styles.chart}><h3>Per bulan</h3><div className={styles.bars}>{summary.monthly.map((value,index) => <div key={months[index]} className={styles.barCell}><strong>{value || "–"}</strong><div className={styles.barTrack}><i style={{height:`${Math.max(value/maxMonth*100,value?4:0)}%`}}/></div><span>{months[index]}</span></div>)}</div></div>
      </div>}
    <p className={styles.note}>Angka ini hanya mencakup sertifikat yang sudah tercatat. Jumlah permohonan masuk, PNBP, sublingkup, dan layanan insitu memerlukan sumber data tambahan.</p>
  </section>;
}

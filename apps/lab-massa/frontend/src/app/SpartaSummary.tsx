"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import styles from "./sparta-summary.module.css";

type Summary = { total: number; monthly: number[]; byDivision: Record<string, number>; sourceAsOf: string | null };
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
const labNames: Record<string,string> = {
  massa: "Massa", panjang: "Panjang", suhu: "Suhu", akustik: "Akustik dan Vibrasi",
  "waktu&frekuensi": "Waktu dan Frekuensi", kelistrikan: "Kelistrikan",
  radiasipengion: "Radiasi Pengion", pr: "PR", metkim: "Metkim",
};

export default function SpartaSummary({ massaOnly = false }: { massaOnly?: boolean }) {
  const [summary, setSummary] = useState<Summary | null>(null);
  const [july, setJuly] = useState<number | null>(null);
  const [error, setError] = useState(false);
  useEffect(() => {
    const params = massaOnly ? "?division=massa" : "";
    fetch("/api/sparta/summary" + params).then(async response => {
      if (!response.ok) throw new Error("unavailable");
      setSummary(await response.json());
    }).catch(() => setError(true));
    if (massaOnly) fetch("/api/sparta/summary?through=2026-07-08").then(async response => {
      if (response.ok) setJuly((await response.json()).total);
    }).catch(() => {});
  }, [massaOnly]);
  const maxMonth = Math.max(...(summary?.monthly ?? [1]), 1);
  const divisions = Object.entries(summary?.byDivision ?? {}).sort((a,b) => b[1]-a[1]);
  return <section className={styles.section}>
    <div className={styles.heading}><div><span>SERTIFIKAT · 2026</span><h2>Sertifikat kalibrasi yang disahkan</h2><p>Hitungan berdasarkan tanggal pengesahan. Sumber saat ini: ekspor SPARTA 18 September 2026.</p></div><Link href="/sertifikat?tahun=2026">Buka daftar sertifikat →</Link></div>
    {error ? <p className={styles.unavailable}>Data SPARTA belum tersedia.</p> : !summary ? <p className={styles.unavailable}>Memuat data…</p> :
      <div className={`${styles.content} ${massaOnly ? styles.massaContent : ""}`}>
        <div className={styles.total}><small>{massaOnly ? "Laboratorium Massa" : "Seluruh bidang pada ekspor"}</small><strong>{summary.total.toLocaleString("id-ID")}</strong><span>sertifikat disahkan pada 2026</span>{massaOnly && july !== null ? <p><b>{july.toLocaleString("id-ID")}</b> sampai 8 Juli 2026, sesuai angka sertifikat pada PDF MRQ.</p> : null}</div>
        <div className={styles.chart}><h3>Per bulan</h3><div className={styles.bars}>{summary.monthly.map((value,index) => <div key={months[index]} className={styles.barCell}><strong>{value || "–"}</strong><div className={styles.barTrack}><i style={{height:`${Math.max(value/maxMonth*100,value?4:0)}%`}}/></div><span>{months[index]}</span></div>)}</div></div>
        {!massaOnly ? <div className={styles.divisions}><h3>Menurut bidang SNSU</h3>{divisions.map(([name,value]) => <div className={styles.division} key={name}><span>{labNames[name] ?? name}</span><b>{value.toLocaleString("id-ID")}</b></div>)}</div> : null}
      </div>}
    <p className={styles.note}>Angka ini hanya mencakup sertifikat pada ekspor. Jumlah permohonan masuk, PNBP, sublingkup, dan layanan insitu memerlukan sumber data tambahan.</p>
  </section>;
}

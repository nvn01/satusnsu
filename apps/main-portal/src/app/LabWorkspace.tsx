"use client";
import Link from "next/link";
import { useSistuRequest } from "../lib/use-sistu";
import type { SistuLab } from "../lib/sistu";
import styles from "./sistu.module.css";

export default function LabWorkspace() {
  const { data, error } = useSistuRequest<{ laboratories: SistuLab[] }>("/api/sistu/workspaces");
  return <section className={styles.page} aria-label="Pilih ruang kerja laboratorium"><div className={styles.sectionHead}><div><h2>Laboratorium saya</h2><p className={styles.muted}>Pilih laboratorium untuk mengelola rekaman dan bukti Sistu.</p></div></div>{error ? <p className={styles.error} role="alert">{error}</p> : !data ? <p role="status">Memuat laboratorium…</p> : <div className={`${styles.workspaceGrid} ${styles.entryGrid}`}>{data.laboratories.filter(l => l.canEdit).map(l => <article key={l.id} className={styles.workspaceCard}><span className={styles.note}>{l.code}</span><h3>{l.name}</h3><p>Personel · Peralatan · Lingkungan · Dokumen</p><Link className={styles.primary} href={"/sistu/overview?lab=" + l.id}>Masuk ruang kerja →</Link></article>)}</div>}<p className={styles.sourceNote}>Pengajuan CMC dan tindak lanjut masukan tetap tersedia melalui menu yang sama. Hak kelola mengikuti keanggotaan laboratorium akun.</p></section>;
}

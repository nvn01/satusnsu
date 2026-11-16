"use client";

import Link from "next/link";
import { usePortalAccount } from "./PortalAccount";
import styles from "./analysis-detail.module.css";

export default function OperationsSourceNote({ lab, year, filtered = false }: { lab: string; year: string; filtered?: boolean }) {
  const { user } = usePortalAccount();
  if (user?.profile !== "mrb" || lab !== "massa") return null;
  const query = new URLSearchParams({ year, lab: "massa" }).toString();
  return <aside className={styles.dataNote} aria-label="Sumber data Operasional Massa">
    <p>Permohonan memakai data historis SPARTA V1. Status dan tanggal Massa V2 tersedia di <Link href={"/services/backlog-rate?" + query}>Backlog Massa V2</Link> dan <Link href={"/services/turnaround-time?" + query}>TAT Massa V2</Link>.</p>
    <p>Kegiatan bertanggal memakai kohort sertifikat terbit 2026. Catatan ekspor kegiatan memakai workbook terpisah untuk seluruh MRB, tanpa filter lab. Nol berarti tidak ada catatan pada ekspor.</p>
    {filtered && <p>Tautan V2 membuka tahun yang sama untuk seluruh sublingkup, pengukuran, dan jenis pelanggan.</p>}
  </aside>;
}

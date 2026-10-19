"use client";
import Link from "next/link";
import { usePortalAccount } from "./PortalAccount";
import styles from "./cmc-insights.module.css";

export default function LabWorkspace() {
  const { user } = usePortalAccount();
  return <section className={styles.workspace} aria-label="Ruang PIC laboratorium">
    <h2>Selamat datang, {user?.displayName}</h2>
    <p>Kelola pengajuan dan pembaruan untuk {user?.laboratories?.map(lab => lab.name).join(" · ")}.</p>
    <article><h3>Pengajuan CMC</h3><p>Cari pengajuan yang sudah ada, lanjutkan statusnya, atau catat versi baru beserta bukti. Riwayat tetap tersimpan saat berganti tahun.</p><Link href="/scientific/cmc">Buka pengajuan CMC →</Link></article>
    <p className={styles.note}>Sistu juga akan tersedia melalui portal SATU SNSU ini.</p>
  </section>;
}

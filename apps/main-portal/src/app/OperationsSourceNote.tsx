"use client";

import Link from "./PortalRouting";
import { useEffect, useState } from "react";
import { directorPeriodSource } from "../lib/director-period";
import { apiFetch } from "../lib/portal-api";
import { usePortalAccount } from "./PortalAccount";
import styles from "./analysis-detail.module.css";

export default function OperationsSourceNote({ lab, year, filtered = false }: { lab: string; year: string; filtered?: boolean }) {
  const { user } = usePortalAccount();
  const enabled = user?.profile === "mrb" && lab === "massa";
  const sourceQuery = new URLSearchParams({ view: "services", metric: "requests", field: "massa", kind: "kalibrasi", directorate: "mrb", ...directorPeriodSource(year), pageSize: "5" }).toString();
  const [resource, setResource] = useState<{ key: string; review?: { orders: number; currentSnapshot: number; historicalOnly: number }; error?: string }>();
  useEffect(() => {
    if (!enabled) return;
    const controller = new AbortController();
    apiFetch("/api/table-view?" + sourceQuery, { cache: "no-store", signal: controller.signal })
      .then(async response => {
        const body = await response.json();
        if (!response.ok || !body.serviceOperationsReview) throw new Error("Cakupan pembaruan belum dapat dimuat.");
        if (!controller.signal.aborted) setResource({ key: sourceQuery, review: body.serviceOperationsReview });
      }).catch(() => { if (!controller.signal.aborted) setResource({ key: sourceQuery, error: "Cakupan pembaruan belum dapat dimuat." }); });
    return () => controller.abort();
  }, [enabled, sourceQuery]);
  if (user?.profile !== "mrb" || lab !== "massa") return null;
  const current = resource?.key === sourceQuery ? resource : undefined;
  const count = (value: number) => value.toLocaleString("id-ID");
  const query = new URLSearchParams({ year, lab: "massa" }).toString();
  return <aside className={styles.dataNote} aria-label="Sumber data Operasional Massa">
    <p>Permohonan SPARTA tersimpan sebagai satu data layanan. {current?.review ? <>{filtered ? "Seluruh Massa pada tahun terpilih: " : "Tahun terpilih: "}{count(current.review.orders)} order unik; {count(current.review.currentSnapshot)} tercakup backup terbaru dan {count(current.review.historicalOnly)} hanya pada riwayat sebelumnya.</> : <span role="status">{current?.error || "Memuat cakupan pembaruan…"}</span>} Status riwayat belum tentu mencerminkan kondisi saat ini.</p>
    <p>Permohonan mengikuti tahun daftar; grafik tahapan mengikuti tanggal kejadian. Tanggal kosong tidak dihitung sebagai kegiatan. Lihat <Link href={"/services/backlog-rate?" + query}>Backlog Massa</Link> atau <Link href={"/services/turnaround-time?" + query}>TAT Massa</Link>.</p>
    {filtered && <p>Tautan membuka tahun yang sama untuk seluruh sublingkup, pengukuran, dan jenis pelanggan.</p>}
  </aside>;
}

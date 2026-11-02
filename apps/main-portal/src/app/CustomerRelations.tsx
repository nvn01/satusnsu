"use client";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { customerRelationTotals, type CustomerRelationYear } from "../lib/service-subscopes";
import { useSistuRequest } from "../lib/use-sistu";
import styles from "./sistu.module.css";

export default function CustomerRelations() {
  const params = useSearchParams(), year = params.get("year") || "2026";
  const query = new URLSearchParams({ field: params.get("lab") || "", directorate: params.get("directorate") || "" });
  const { data, error } = useSistuRequest<{ years: CustomerRelationYear[] }>("/api/certificates/history?" + query);
  const totals = customerRelationTotals(data?.years || [], year);
  const rows = [["Eksternal", totals.external], ["Internal laboratorium", totals.internal], ["Antarlaboratorium", totals.interlab], ["Belum terklasifikasi", totals.unknown]] as const;
  const detail = new URLSearchParams({ year, ...(params.get("lab") ? { lab: params.get("lab")! } : {}), ...(params.get("directorate") ? { directorate: params.get("directorate")! } : {}), chart: "history-labs-issued" });
  return <section className={`${styles.page} ${styles.overviewPanel}`} aria-label="Komposisi layanan internal dan eksternal">
    <div className={styles.sectionHead}><h3>Komposisi layanan internal dan eksternal · {year === "0" ? "Semua tahun" : year}</h3><Link href={"/services/certificate-issued?" + detail}>Lihat sertifikat →</Link></div>
    {error ? <p className={styles.error} role="alert">{error}</p> : !data ? <p role="status">Memuat komposisi layanan…</p> : totals.total === 0 ? <p className={styles.empty}>Belum ada sertifikat pada periode dan cakupan ini.</p> : <div className={styles.subscopeTableWrap}><table className={styles.subscopeTable}><thead><tr><th scope="col">Kelompok pelanggan</th><th scope="col">Sertifikat</th><th scope="col">Proporsi dari seluruh sertifikat</th></tr></thead><tbody>{rows.map(([label, count]) => <tr key={label}><th scope="row">{label}</th><td>{count.toLocaleString("id-ID")}</td><td>{(100 * count / totals.total).toLocaleString("id-ID", { maximumFractionDigits: 1 })}%</td></tr>)}</tbody></table></div>}
  </section>;
}

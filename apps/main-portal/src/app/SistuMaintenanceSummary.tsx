"use client";

import { useSistuRequest } from "../lib/use-sistu";
import { maintenanceAmount, maintenanceCostKinds, maintenanceStates } from "../lib/sistu-maintenance";
import styles from "./sistu.module.css";

type Summary = { rows: { laboratoryId: string; kind: string; year: string; state: string; costKind: string; count: number; knownCost: number; amountRupiah: number | null }[]; labs: { id: string; name: string }[]; selectedYears: number[]; unit: string; subscopeBasis: string };

export default function SistuMaintenanceSummary({ lab, year, directorate = "" }: { lab: string; year: string; directorate?: string }) {
  const { data, error } = useSistuRequest<Summary>("/api/sistu/maintenance/summary?" + new URLSearchParams({ lab, year, ...(directorate ? { directorate } : {}) }));
  return <section className={styles.overviewPanel} aria-label="Rekap pemeliharaan dan rencana rekalibrasi"><h3>Pemeliharaan dan rencana rekalibrasi</h3>
    {error && <p className={styles.error} role="alert">{error}</p>}{!data && !error && <p role="status">Memuat rekap…</p>}
    {data && <><p className={styles.note}>{data.unit} · {data.selectedYears.length ? data.selectedYears.join(", ") : "Semua tahun sumber"}</p>
      {data.rows.length ? <div className={styles.subscopeTableWrap}><table className={styles.subscopeTable}><thead><tr><th>Lab / jenis</th><th>Tahun sumber</th><th>Status</th><th>Rekaman</th><th>Biaya tercatat</th></tr></thead><tbody>{data.rows.map((r, i) => <tr key={r.laboratoryId + ":" + r.kind + ":" + r.year + ":" + r.state + ":" + r.costKind + ":" + i}><th scope="row">{data.labs.find(l => l.id === r.laboratoryId)?.name || "Lab"}<small>{r.kind === "MAINTENANCE" ? "Pemeliharaan" : "Rencana rekalibrasi"}</small></th><td>{r.year === "0" ? "Belum diketahui" : r.year}</td><td>{maintenanceStates[r.state] || r.state}</td><td>{r.count}</td><td>{maintenanceAmount(r.amountRupiah)}<small>{maintenanceCostKinds[r.costKind] || r.costKind} · {r.knownCost}/{r.count} nilai tersedia</small></td></tr>)}</tbody></table></div> : <p className={styles.empty}>Belum ada rekaman pemeliharaan atau rencana rekalibrasi pada periode dan cakupan ini. Ketiadaan rekaman belum menunjukkan ketiadaan kegiatan.</p>}
      <p className={styles.note}>Estimasi dan realisasi dibaca terpisah; nilai kosong tetap belum diketahui. Rencana rekalibrasi berbeda dari riwayat sertifikat kalibrasi.</p><p className={styles.note}>{data.subscopeBasis}</p></>}
  </section>;
}

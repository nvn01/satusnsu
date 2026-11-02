"use client";
import { outcomeLabels, stageLabels } from "../lib/sistu-capabilities";
import { cmcStatuses } from "../lib/cmc-tracking";
import { type SistuCapabilitySummary } from "../lib/sistu";
import { CountBars } from "./SistuCharts";
import styles from "./sistu.module.css";

function sumRows<T>(rows: T[], label: (row: T) => string, count: (row: T) => number) {
 const map = new Map<string, number>(); for (const row of rows) { const key = label(row); map.set(key, (map.get(key) || 0) + count(row)); }
 return [...map].map(([label, count]) => ({ label, count }));
}
export default function SistuCapabilityInsights({ data, year: sourceYear }: { data?: SistuCapabilitySummary; year: string }) {
 const year = sourceYear === "0" ? "Semua tahun" : sourceYear;
 if (!data) return null;
 const methods = data.groups.filter(r => r.kind === "METHOD");
 const results = sumRows(data.results, r => outcomeLabels[r.outcome] || r.outcome, r => r.count), scope = sumRows(data.scopes, r => stageLabels[r.stage] || r.stage, r => r.count);
 return <section aria-label="Rekap kapabilitas, jaminan hasil, CMC dan KAN"><h3>Kapabilitas & jaminan hasil</h3><div className={styles.chartGrid}>
  <section className={styles.section}><CountBars title="Metode di Sistu" unit="identitas metode per lingkup · seluruh tahun sumber" rows={sumRows(methods, r => r.field, r => r.count)} /></section>
  <section className={styles.section}><CountBars title={"Hasil dilaporkan · " + year} unit="rekaman hasil" rows={results} />{!results.length && <p className={styles.empty}>Belum ada hasil terstruktur pada tahun ini.</p>}</section>
  <section className={styles.section}><CountBars title={"Tahap lingkup KAN · " + year} unit="rentang klaim pada versi terakhir dicatat" rows={scope} />{!scope.length && <p className={styles.empty}>Belum ada klaim terstruktur pada tahun ini.</p>}</section>
  <section className={styles.section}><CountBars title={"Status pengajuan CMC · " + year} unit="catatan pengajuan · tahun sumber" rows={sumRows(data.cmc, r => cmcStatuses[r.status] || r.status, r => r.count)} />{!data.cmc.length && <p className={styles.empty}>Belum ada pengajuan pada tahun ini.</p>}</section>
 </div></section>;
}

"use client";
import { assuranceLabels, outcomeLabels, stageLabels } from "../lib/sistu-capabilities";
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
 const methods = data.groups.filter(r => r.kind === "METHOD"), drafts = methods.filter(r => r.state === "DRAFT").reduce((s, r) => s + r.count, 0);
 const results = sumRows(data.results, r => outcomeLabels[r.outcome] || r.outcome, r => r.count), scope = sumRows(data.scopes, r => stageLabels[r.stage] || r.stage, r => r.count);
 const resultKinds = [...new Set(data.results.map(r => assuranceLabels[r.kind] || r.kind))];
 return <section aria-label="Rekap kapabilitas, jaminan hasil, CMC dan KAN"><h3>Kapabilitas & jaminan hasil</h3><div className={styles.chartGrid}>
  <section className={styles.section}><CountBars title="Metode apa yang sudah masuk Sistu?" unit="identitas metode per lingkup · seluruh tahun sumber" rows={sumRows(methods, r => r.field, r => r.count)} /><p className={styles.note}>{methods.filter(r => r.methodSource === "REFERENCE").reduce((s, r) => s + r.count, 0)} pengelompokan masih berupa rujukan, belum mempunyai dokumen instruksi induk. {drafts} pengelompokan masih draf. Satu metode dapat mencakup beberapa lingkup; versi dan berkas pendukung tidak menambah jumlah metode.</p></section>
  <section className={styles.section}><CountBars title={"Hasil apa yang dilaporkan? · " + year} unit="rekaman hasil, bukan jumlah pengujian" rows={results} />{!results.length && <p className={styles.empty}>Belum ada hasil terstruktur pada tahun ini. Arsip awal Lab Massa memuat ringkasan cek antara tekanan 2022 dan 2025.</p>}<p className={styles.note}>{resultKinds.length ? resultKinds.join(" · ") + ". " : ""}Lulus/tidak lulus mengikuti isian sumber. Kolom kosong tetap belum dinilai; rekaman draf perlu ditinjau PIC.</p></section>
  <section className={styles.section}><CountBars title={"Di tahap apa lingkup KAN tercatat? · " + year} unit="rentang klaim pada versi terakhir dicatat" rows={scope} />{!scope.length && <p className={styles.empty}>Belum ada klaim terstruktur pada tahun ini.</p>}<p className={styles.note}>Usulan dan rekomendasi dipisahkan dari keputusan akreditasi. Arsip awal mengikuti usulan reakreditasi 2026; belum ada masa berlaku keputusan yang terkonfirmasi.</p></section>
  <section className={styles.section}><CountBars title={"Bagaimana status pengajuan CMC? · " + year} unit="catatan pengajuan berjudul · tahun pengajuan sumber" rows={sumRows(data.cmc, r => cmcStatuses[r.status] || r.status, r => r.count)} />{!data.cmc.length && <p className={styles.empty}>Belum ada pengajuan pada tahun ini.</p>}<p className={styles.note}>{data.cmc.filter(r => r.verified).reduce((s, r) => s + r.count, 0)} status terverifikasi pada sumber publik. Jumlah pengajuan berbeda dari stok CMC; tautan bukti Sistu tidak mengubah status pengakuan.</p></section>
 </div></section>;
}

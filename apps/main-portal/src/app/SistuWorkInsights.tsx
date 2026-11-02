"use client";
import type { WorkSummary } from "../lib/sistu-works";
import { returnLabels,workPhases } from "../lib/sistu-works";
import { CountBars } from "./SistuCharts";
import styles from "./sistu.module.css";
export default function SistuWorkInsights({data,year}:{data?:WorkSummary;year:string}){
 if(!data)return null;const map=new Map<string,number>();for(const r of data.phases.filter(r=>r.kind!=="INSITU"))map.set(r.phase,(map.get(r.phase)||0)+r.count);
 return <section aria-label="Rekap Insitu dan Tindakan Mutu"><h3>Insitu &amp; tindakan mutu · {year}</h3><div className={styles.chartGrid}><section className={styles.section}><CountBars title="Pemeriksaan alat kembali" unit="kegiatan insitu · tahun sumber" rows={data.returnCoverage.map(r=>({label:returnLabels[r.coverage],count:r.count}))}/>{!data.returnCoverage.length&&<p className={styles.empty}>Belum ada kegiatan insitu terstruktur pada periode ini.</p>}</section><section className={styles.section}><CountBars title="Tahap tindakan mutu" unit="tindakan peningkatan / perbaikan · tahun sumber" rows={[...map].map(([phase,count])=>({label:workPhases[phase]||phase,count}))}/>{!map.size&&<p className={styles.empty}>Belum ada tindakan mutu tercatat pada periode ini.</p>}</section></div></section>;
}

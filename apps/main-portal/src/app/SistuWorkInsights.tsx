"use client";
import type { WorkSummary } from "../lib/sistu-works";
import { returnLabels,workPhases } from "../lib/sistu-works";
import { CountBars } from "./SistuCharts";
import styles from "./sistu.module.css";
export default function SistuWorkInsights({data,year}:{data?:WorkSummary;year:string}){
 if(!data)return null;const map=new Map<string,number>();for(const r of data.phases.filter(r=>r.kind!=="INSITU"))map.set(r.phase,(map.get(r.phase)||0)+r.count);
 const drafts=data.phases.filter(r=>r.state==="DRAFT").reduce((n,r)=>n+r.count,0);
 return <section aria-label="Rekap Insitu dan Tindakan Mutu"><h3>Insitu &amp; tindakan mutu · {year}</h3><div className={styles.chartGrid}><section className={styles.section}><CountBars title="Apakah pemeriksaan alat kembali tercatat?" unit="kegiatan insitu · tahun sumber" rows={data.returnCoverage.map(r=>({label:returnLabels[r.coverage],count:r.count}))}/>{!data.returnCoverage.length&&<p className={styles.empty}>Belum ada kegiatan insitu terstruktur pada periode ini.</p>}<p className={styles.note}>Kondisi dan pemeriksa kembali dibaca per baris alat. Kolom kosong belum membuktikan alat belum kembali; catatan kembali juga bukan keputusan kelayakan teknis.</p></section><section className={styles.section}><CountBars title="Sampai tahap mana tindakan mutu?" unit="tindakan peningkatan / perbaikan · tahun sumber" rows={[...map].map(([phase,count])=>({label:workPhases[phase]||phase,count}))}/>{!map.size&&<p className={styles.empty}>Belum ada tindakan mutu tercatat pada periode ini. Template kosong tidak dihitung sebagai tindakan.</p>}<p className={styles.note}>Selesai mengikuti verifikasi yang dicatat PIC dengan bukti; status masukan layanan tetap mengikuti P04.</p></section></div><p className={styles.sourceNote}>{drafts} rekaman pada rekap ini masih draf. Tahun mengikuti tanggal/tahun kegiatan pada sumber, bukan waktu unggah.</p></section>;
}

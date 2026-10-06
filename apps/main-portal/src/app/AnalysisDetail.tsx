"use client";

import { useState } from "react";
import Link from "next/link";
import { ArrowLeft, ArrowRight, Building2 } from "lucide-react";
import { type AnalysisPage, mrbLaboratories } from "../lib/analysis-pages";
import RecordTable from "./RecordTable";
import styles from "./analysis-detail.module.css";

const pkSources = [
  ["Jumlah layanan baru", "Topik pengembangan tersedia; layanan yang sudah beroperasi dan target PK belum terkonfirmasi.", "/scientific/new-development"],
  ["Submit CMC", "Stok CMC tersedia; jumlah submission dan target PK belum tersedia.", "/scientific/cmc"],
  ["Jumlah sertifikat", "Rekap MRB dan sertifikat individual tersedia; target PK perlu disamakan dengan periode serta definisinya.", "/services/certificate-issued"],
  ["% ketepatan layanan", "Target selesai SPARTA tersedia; definisi dan target ketepatan pada PK perlu konfirmasi.", "/services/turnaround-time"],
  ["Serapan anggaran", "Capaian indikator anggaran ada pada Renstra/IKU; rincian anggaran PNBP tersedia secara terpisah.", "/financial/budget"],
];

export default function AnalysisDetail({ page, initial }: { page: AnalysisPage; initial: { chart: string; lab: string; year: string; snapshot: string } }) {
  const starting = page.charts.find(chart => chart.id === initial.chart) ?? page.charts[0];
  const [chartId, setChartId] = useState(starting?.id ?? "");
  const [lab, setLab] = useState(starting?.fixedLab ?? (mrbLaboratories.some(item => item.field === initial.lab) ? initial.lab : ""));
  const yearOptions = (source: AnalysisPage["charts"][number]["source"] | undefined) => Array.from({ length: source?.metric === "pnbp" && source.view === "mrb" ? 8 : source?.view === "services" ? 10 : source?.view === "recap" ? 6 : 7 }, (_, i) => String(source?.metric === "pnbp" && source.view === "mrb" ? 2029 - i : 2026 - i));
  const [year, setYear] = useState(yearOptions(starting?.source).includes(initial.year) || initial.year === "0" && starting?.source.view !== "recap" ? initial.year : String(starting?.source.year ?? 0));
  const [snapshot, setSnapshot] = useState(initial.snapshot);
  const chart = page.charts.find(item => item.id === chartId) ?? starting;
  const source = chart ? { ...chart.source, directorate: "mrb", ...(chart.labs && lab ? { field: lab } : {}), ...(chart.years ? { year } : {}), ...(chart.source.view === "recap" ? { snapshot } : {}) } : null;
  const available = page.labEntry ? page.charts.filter(item => !item.fixedLab || item.fixedLab === lab) : page.charts;
  function changeChart(id: string) {
    const next = page.charts.find(item => item.id === id);
    if (!next) return;
    setChartId(id);
    if (next.fixedLab) setLab(next.fixedLab);
    setYear(String(next.source.year ?? 0));
  }
  function changeLab(field: string) {
    setLab(field);
    if (chart?.fixedLab && chart.fixedLab !== field) {
      const next = page.charts.find(item => item.labs);
      if (next) changeChart(next.id);
    }
  }
  return <section className={styles.page} aria-label={page.label + " · MRB"}>
    <Link href="/" className={styles.back}><ArrowLeft size={16} aria-hidden="true" />Dashboard</Link>
    {page.pending ? <div className={styles.pending}><h2>Data belum tersedia</h2><p>{page.pending}</p></div> : <>
      {page.labEntry && <div className={styles.labPicker}><h2>Pilih laboratorium MRB</h2><div>{mrbLaboratories.map(item => <button type="button" key={item.field} aria-pressed={lab === item.field} onClick={() => changeLab(item.field)}><Building2 size={20} aria-hidden="true" /><strong>{item.label}</strong><ArrowRight size={16} aria-hidden="true" /></button>)}</div></div>}
      {(!page.labEntry || lab) && chart && source && <>
        <div className={styles.controls}>
          <label>Grafik<select aria-label="Pilih grafik" value={chartId} onChange={event => changeChart(event.target.value)}>{available.map(item => <option key={item.id} value={item.id}>{item.title}</option>)}</select></label>
          {(chart.labs || chart.fixedLab) && !page.labEntry && <label>Laboratorium<select aria-label="Laboratorium MRB" value={lab} onChange={event => changeLab(event.target.value)}><option value="">Semua laboratorium MRB</option>{mrbLaboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>}
          {chart.years && <label>Tahun<select aria-label="Tahun data" value={year} onChange={event => setYear(event.target.value)}>{chart.source.view !== "recap" && <option value="0">Semua tahun sumber</option>}{yearOptions(chart.source).map(value => <option key={value} value={value}>{value}</option>)}</select></label>}
          {chart.source.view === "recap" && <label>Snapshot<select aria-label="Snapshot data" value={snapshot} onChange={event => setSnapshot(event.target.value)}><option value="july">Juli 2026 · sumber Rekap2</option><option value="latest">September 2026 · publikasi terbaru</option></select></label>}
        </div>
        {page.note && <p className={styles.note}>{page.note}</p>}
        {chart.source.view === "activities" && <p className={styles.note}>Hanya catatan yang dapat dikaitkan ke laboratorium MRB ikut dihitung. Angka nol di sini belum membuktikan tidak ada kegiatan; catatan tanpa kaitan lab belum tercakup.</p>}
        {page.slug === "performance" && <div className={styles.pkTable}><h2>IKU Perjanjian Kinerja yang diminta</h2><table><thead><tr><th>Indikator</th><th>Ketersediaan data</th><th>Detail</th></tr></thead><tbody>{pkSources.map(([label, status, url]) => <tr key={label}><th scope="row">{label}</th><td>{status}</td><td><Link href={url}>Lihat data <ArrowRight size={14} aria-hidden="true" /></Link></td></tr>)}</tbody></table></div>}
        <RecordTable key={JSON.stringify([chart.id, source, chart.group])} source={source} initialGroup={chart.group} description={chart.title} explorable />
      </>}
    </>}
  </section>;
}

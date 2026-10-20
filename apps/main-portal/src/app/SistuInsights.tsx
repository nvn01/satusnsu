"use client";
import { useRouter, useSearchParams } from "next/navigation";
import { useTransition } from "react";
import { monthLabels, type EnvironmentalAggregate, type SistuSummary, type SistuCapabilitySummary } from "../lib/sistu";
import { useSistuRequest } from "../lib/use-sistu";
import { AggregateEnvironmentPlot, CountBars } from "./SistuCharts";
import SistuCapabilityInsights from "./SistuCapabilityInsights";
import SistuWorkInsights from "./SistuWorkInsights";
import type { WorkSummary } from "../lib/sistu-works";
import styles from "./sistu.module.css";

export default function SistuInsights() {
  const params = useSearchParams(), router = useRouter();
  const [filterPending, startFilterTransition] = useTransition();
  const lab = params.get("lab") || "", year = params.get("year") || "2026";
  const { data, error } = useSistuRequest<SistuSummary & { capabilities?: SistuCapabilitySummary; works?: WorkSummary }>("/api/sistu/summary?" + new URLSearchParams({ lab, year }));
  function filter(key: string, value: string) { const next = new URLSearchParams(params); if (value) next.set(key, value); else next.delete(key); startFilterTransition(() => router.replace("/sistu/overview?" + next, { scroll: false })); }
  const groups = new Map<string, EnvironmentalAggregate[]>();
  for (const r of data?.environment ?? []) { const key = [r.laboratoryId, r.room, r.parameter, r.unit].join("|"); groups.set(key, [...groups.get(key) ?? [], r]); }
  const total = (key: "equipment" | "personnel" | "personnelDrafts" | "withEvaluation" | "withTraining" | "documents" | "unknownCondition") => data?.labs.reduce((n, r) => n + r[key], 0) ?? 0;
  const dates = [...new Set(data?.environment.map(r => `${monthLabels[r.month] || "Tahun"} ${r.year}`) ?? [])];
  return <section className={styles.page} aria-label="Insight Sistu laboratorium"><div className={styles.toolbar}><div><h2>Kesiapan rekaman laboratorium</h2><p className={styles.muted}>Rekap personel, peralatan, lingkungan, kapabilitas dan kegiatan lab dari Sistu.</p></div><div className={styles.filters} aria-busy={filterPending}><label>Laboratorium<select disabled={filterPending} value={lab} onChange={e => filter("lab", e.target.value)}><option value="">Seluruh lab dalam akses</option>{data?.laboratories.map(l => <option key={l.id} value={l.id}>{l.name}</option>)}</select></label><label>Tahun data sumber<select disabled={filterPending} value={year} onChange={e => filter("year", e.target.value)}>{[...new Set([2026, ...data?.years ?? []])].sort((a, b) => b - a).map(y => <option key={y}>{y}</option>)}</select></label></div></div>
    {error ? <p className={styles.error} role="alert">{error}</p> : !data ? <p role="status">Memuat rekap Sistu…</p> : <>
      <div className={styles.statLine}><div><strong>{total("personnel")}</strong><span>rekaman personel</span></div><div><strong>{total("equipment")}</strong><span>rekaman alat</span></div><div><strong>{data.environment.reduce((n, r) => n + r.valid, 0).toLocaleString("id-ID")}</strong><span>nilai lingkungan · {year}</span></div></div>
      <p className={styles.sourceNote}>Cakupan awal Lab Massa. Angka menunjukkan rekaman yang tersedia; {total("personnelDrafts")} profil personel masih draf. Kelengkapan arsip bukan penetapan kompetensi atau kelayakan operasional.</p>
      <SistuCapabilityInsights data={data.capabilities} year={year} />
      <SistuWorkInsights data={data.works} year={year} />
      <div className={styles.columns}><section className={styles.section}><CountBars title="Personel: bukti apa yang sudah tercatat?" unit="profil dengan rekaman bukti; kelompok dapat tumpang tindih" rows={[{ label: "Profil dalam Sistu", count: total("personnel") }, { label: `Evaluasi · ${year}`, count: total("withEvaluation") }, { label: `Pelatihan · ${year}`, count: total("withTraining") }]} /><p className={styles.note}>Profil memuat seluruh tahun sumber. Rekaman evaluasi/pelatihan mengikuti tahun sumber yang diketahui; tanpa tahun tidak dimasukkan ke tahun tertentu. Keberadaan bukti belum menyatakan personel kompeten.</p></section>
      <section className={styles.section}><CountBars title="Kapan kalibrasi berikutnya tercatat?" unit="jadwal per fungsi alat, seluruh tahun jadwal" rows={data.schedule.map(r => ({ label: String(r.year), count: r.count }))} /><p className={styles.note}>{total("unknownCondition")} rekaman alat belum mempunyai kondisi tercatat. Jadwal merupakan rencana sumber; tahun saja tidak diperlakukan sebagai tanggal pasti.</p></section></div>
      <section className={styles.section}><div className={styles.sectionHead}><div><h3>Lingkungan: rentang pengamatan per bulan</h3><p className={styles.note}>{dates.length ? dates.join(" · ") : `Belum ada pengamatan terstruktur tahun ${year}.`}</p></div></div>{groups.size ? <div className={styles.chartGrid}>{[...groups.entries()].map(([key, rows]) => <AggregateEnvironmentPlot key={key} rows={rows} />)}</div> : <p className={styles.empty}>Data belum tersedia pada cakupan ini. Lab tanpa pengamatan belum dapat dinilai.</p>}<p className={styles.sourceNote}>Setiap ruang, parameter dan satuan ditampilkan terpisah. Jumlah di luar batas adalah jumlah sampel, bukan jumlah hari atau durasi. Rekap ini mengikuti sumber yang sudah dimasukkan ke Sistu.</p></section>
      <section className={styles.section}><CountBars title="Sebaran rekaman alat per laboratorium" unit="rekaman; belum ada rekaman tidak berarti lab tidak mempunyai alat" rows={data.labs.map(l => ({ label: l.name, count: l.equipment }))} /></section>
    </>}
  </section>;
}

"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { analysisPath, analysisSource, type AnalysisPage } from "../lib/analysis-pages";
import { apiFetch } from "../lib/portal-api";
import { budgetAxis, budgetColors, budgetDetailHref, budgetFocus, budgetMoney, budgetNumber, budgetPercent, budgetSignedMoney, budgetSignedPercent, type BudgetReview, type BudgetYear } from "../lib/budget-insights";
import styles from "./budget-insights.module.css";

function Annual({ review, page, year, choose }: { review: BudgetReview; page: AnalysisPage; year: string; choose: (year: string) => void }) {
  const ref = useRef<HTMLDivElement>(null), [width, setWidth] = useState(0);
  useEffect(() => {
    if (!ref.current) return;
    const observer = new ResizeObserver(entries => setWidth(Math.floor(entries[0].contentRect.width)));
    observer.observe(ref.current);
    return () => observer.disconnect();
  }, []);
  const narrow = width < 540, left = narrow ? 2 : 57, right = width - (narrow ? 5 : 158);
  const values = review.years.flatMap(row => [row.pagu ?? 0, row.usage ?? 0]);
  const positive = budgetAxis(Math.max(0, ...values)), negative = Math.min(0, ...values) < 0 ? budgetAxis(-Math.min(...values)).slice(1).reverse().map(value => -value) : [];
  const ticks = [...negative, ...positive], minimum = ticks[0], maximum = ticks.at(-1)!;
  const x = (value: number) => left + (value - minimum) / (maximum - minimum) * Math.max(1, right - left);
  const stride = narrow ? 142 : 92, top = narrow ? 40 : 27, bottom = top + review.years.length * stride;
  return <div ref={ref} className={styles.plot}>{width > 0 && <svg width={width} height={bottom + 36} viewBox={`0 0 ${width} ${bottom + 36}`} role="group" aria-label="Pagu dan penggunaan 2022–2026, anggaran bersumber PNBP" data-budget-annual data-baseline="0" className={styles.svg}>
    <text className={styles.axis} x={left} y="14">Rp miliar</text>
    {ticks.map(tick => <g key={tick}><line className={styles.grid} x1={x(tick)} x2={x(tick)} y1={23} y2={bottom} /><text className={styles.axis} x={x(tick)} y={bottom + 22} textAnchor={tick === 0 ? "start" : tick === maximum ? "end" : "middle"}>{budgetNumber(tick / 1e9, tick / 1e9 % 1 ? 1 : 0)}</text></g>)}
    {review.years.map((row, index) => {
      const y = top + index * stride, selected = year === row.year;
      return <g key={row.year} data-budget-year={row.year} data-selected={selected}>
        <g role="button" tabIndex={0} className={styles.year} aria-label={`Sorot tahun ${row.year}`} aria-pressed={selected} onClick={() => choose(row.year)} onKeyDown={event => { if (event.key === "Enter" || event.key === " ") { event.preventDefault(); choose(row.year); } }}>
          <rect className={styles.hit} x="0" y={narrow ? y - 18 : y + 8} width="46" height="30" rx="3" />
          <text className={styles.yearLabel} x="2" y={narrow ? y + 2 : y + 29}>{row.year}</text>
        </g>
        {(["pagu", "usage"] as const).map((key, i) => {
          const value = row[key], label = key === "pagu" ? "Pagu" : "Penggunaan", labelY = narrow ? y + 29 + i * 53 : y + 16 + i * 31;
          const markY = narrow ? labelY + 10 : labelY - 10;
          const amount = (key === "pagu" ? row.paguSources.length : row.usageSources.length) > 1 ? "Perlu konfirmasi" : budgetMoney(value);
          return <a key={key} href={budgetDetailHref(page, row.year, label)} className={styles.mark} aria-label={`${label} ${row.year}: ${amount}. Buka rincian.`} data-series={key} data-value={value ?? "missing"}>
            <title>{`${label} ${row.year}: ${amount}`}</title>
            <rect className={styles.hit} x={left} y={labelY - 15} width={width - left} height={narrow ? 44 : 29} />
            {narrow && <text className={styles.seriesLabel} x={left} y={labelY}>{label}</text>}
            {value !== null && <rect x={x(Math.min(0, value))} y={markY} width={Math.max(value === 0 ? 1.5 : 0, Math.abs(x(value) - x(0)))} height={narrow ? 10 : 12} fill={budgetColors[key]} data-budget-mark />}
            <text x={narrow ? width - 3 : right + 12} y={labelY} textAnchor={narrow ? "end" : "start"} className={value === null ? styles.missing : styles.value}>{amount}</text>
          </a>;
        })}
      </g>;
    })}
  </svg>}</div>;
}

function YearSummary({ row, all, review }: { row?: BudgetYear; all: boolean; review: BudgetReview }) {
  return <aside className={styles.summary} data-budget-summary aria-live="polite">
    <h2>{all ? "Pasangan lengkap terakhir" : `Tahun ${row?.year ?? "pilihan"}`}</h2>
    {all && <p className={styles.note}>{row ? `${row.year} · ${review.completePairs} dari ${review.years.length} tahun memiliki pasangan yang dapat dihitung.` : "Belum ada pasangan pagu dan penggunaan yang dapat dihitung."}</p>}
    {row && <>
      <dl className={styles.amounts}><div><dt>Pagu tercatat</dt><dd>{row.paguSources.length > 1 ? "Perlu konfirmasi" : budgetMoney(row.pagu)}</dd>{row.paguChange !== null && row.paguChangePercent !== null && <dd className={styles.delta}>{budgetSignedMoney(row.paguChange)}<span>{budgetSignedPercent(row.paguChangePercent)} terhadap {row.previousYear}</span></dd>}</div><div><dt>Penggunaan tercatat</dt><dd className={row.usage === null ? styles.unavailable : undefined}>{row.usageSources.length > 1 ? "Perlu konfirmasi" : budgetMoney(row.usage)}</dd></div></dl>
      {row.pairState === "complete" && row.usagePercent !== null && row.remainder !== null ? <>
        <dl className={styles.calculations}><div><dt>Penggunaan ÷ pagu</dt><dd>{budgetPercent(row.usagePercent)}</dd></div><div><dt>Selisih pagu − penggunaan</dt><dd>{budgetMoney(row.remainder)}</dd></div></dl>
        <p className={styles.note}>Selisih aritmetis rekap, bukan saldo kas. Cutoff resmi belum tersedia.</p>
      </> : <p className={styles.limitation}>{row.pairState === "ambiguous" ? "Pasangan sumber perlu dikonfirmasi; rasio dan selisih tidak dihitung." : row.pairState === "invalid-pagu" ? "Pagu tidak positif; rasio dan selisih tidak ditampilkan." : "Rasio dan selisih belum dapat dihitung. Nilai belum diisi tidak berarti Rp 0."}</p>}
    </>}
  </aside>;
}

export default function BudgetInsights({ page, year, onYearChange }: { page: AnalysisPage; year: string; onYearChange: (year: string) => void }) {
  const router = useRouter(), option = page.charts.find(chart => chart.source.metric === "budget")!;
  const query = new URLSearchParams(Object.entries(analysisSource(option, "", "0")).map(([key, value]) => [key, String(value)]));
  query.set("group", "Kategori"); query.set("pageSize", "5");
  const queryString = query.toString();
  const [state, setState] = useState<{ query: string; review?: BudgetReview; error?: string }>(), [revision, setRevision] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/table-view?" + queryString, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Insight belum dapat dimuat."); if (!body.budgetReview) throw new Error("Ringkasan anggaran belum tersedia."); return body.budgetReview as BudgetReview; })
      .then(review => setState({ query: queryString, review })).catch(error => { if (error.name !== "AbortError") setState({ query: queryString, error: error.message }); });
    return () => controller.abort();
  }, [queryString, revision]);
  const current = state?.query === queryString ? state : undefined, review = current?.review;
  const choose = (value: string) => {
    onYearChange(value);
    const params = new URLSearchParams({ year: value });
    if (option.source.directorate !== undefined) params.set("directorate", String(option.source.directorate));
    router.replace(analysisPath(page) + "?" + params, { scroll: false });
  };
  return <section className={styles.insights} data-budget-executive="v1" aria-label="Insight anggaran bersumber PNBP">
    <header className={styles.heading}><div><h1>Anggaran bersumber PNBP</h1><p>SNSU MRB · Rekap tahunan 2022–2026</p></div><label>Tahun sorotan<select aria-label="Tahun ringkasan" value={year} onChange={event => choose(event.target.value)}><option value="0">Semua tahun</option>{page.periodYears?.map(value => <option value={value} key={value}>{value}</option>)}</select></label></header>
    {review?.years.length ? <>
      <div className={styles.canvas}>
        <article className={styles.history} data-chart="budget-annual"><h2>Pagu dan penggunaan per tahun</h2><p className={styles.note}>Seluruh riwayat sebagai pembanding; pilih tahun untuk menyorot ringkasannya.</p><div className={styles.legend}><span><i style={{ background: budgetColors.pagu }} />Pagu</span><span><i style={{ background: budgetColors.usage }} />Penggunaan</span></div><Annual review={review} page={page} year={year} choose={choose} /><p className={styles.note}>Pagu terisi {review.knownPagu} dari {review.years.length} tahun · Penggunaan terisi {review.knownUsage} dari {review.years.length} tahun.</p></article>
        <YearSummary row={budgetFocus(review, year)} all={year === "0"} review={review} />
      </div>
      <p className={styles.hint}>Pilih nominal atau batang untuk menelusuri sel pembentuknya.</p>
    </> : <div className={styles.empty} role={current?.error ? "alert" : "status"}><p>{current?.error ?? (review ? "Belum ada rekap anggaran pada sumber ini." : "Memuat rekap anggaran…")}</p>{current?.error && <button onClick={() => setRevision(value => value + 1)} type="button">Coba lagi</button>}</div>}
    <footer className={styles.source}><p>Rekap Excel MRB · Rekap PNBP · anggaran bersumber PNBP. Rincian bulanan dan cutoff resmi belum tersedia.</p><Link href={budgetDetailHref(page, year)}>{year === "0" ? "Rincian seluruh tahun & ekspor" : `Rincian ${year} & ekspor`}</Link><details><summary>Definisi dan cakupan sumber</summary><p>Pagu mengikuti kolom E dan penggunaan kolom F pada tahun/baris sumber yang sama. Angka ini belum mencakup seluruh anggaran direktorat. Pemasukan PNBP, estimasi pemeliharaan dan serapan per RO adalah ukuran berbeda. Persentase = penggunaan ÷ pagu × 100; selisih = pagu − penggunaan. Keduanya memerlukan pasangan lengkap dan pagu positif. Perubahan pagu hanya membandingkan tahun kalender berurutan dengan pagu pembanding positif; kenaikan bukan penilaian kinerja belanja. Nilai tampilan dibulatkan ke rupiah terdekat; presisi sumber dipertahankan pada rincian dan ekspor. Pagu lintas tahun tidak dijumlahkan.</p></details></footer>
  </section>;
}

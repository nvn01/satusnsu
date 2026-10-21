"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { analysisPath, analysisSource, type AnalysisPage } from "../lib/analysis-pages";
import { apiFetch } from "../lib/portal-api";
import { maintenanceAxis, maintenanceColors, maintenanceCoverage, maintenanceDetailHref, maintenanceMillions, maintenanceMoney, maintenanceNumber as count, maintenanceStatus, type MaintenanceFilters, type MaintenanceReview } from "../lib/maintenance-insights";
import styles from "./maintenance-insights.module.css";

type Result = { maintenanceReview?: MaintenanceReview };
type LoadState = { key: string; data?: Result; error?: string };
type BarRow = { key: string; label: string; value: number | null; valueLabel?: string; context?: string; color?: string; href: string };

function useWidth() {
  const ref = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  useEffect(() => {
    if (!ref.current) return;
    const observer = new ResizeObserver(entries => setWidth(Math.floor(entries[0].contentRect.width)));
    observer.observe(ref.current);
    return () => observer.disconnect();
  }, []);
  return { ref, width };
}

function wrap(value: string, limit: number) {
  return value.split(/\s+/).reduce<string[]>((lines, word) => {
    const last = lines.length - 1;
    if (last >= 0 && (lines[last] + " " + word).length <= limit) lines[last] += " " + word;
    else lines.push(word);
    return lines;
  }, []);
}

function Bars({ rows, title, currency = true, paired = false }: { rows: BarRow[]; title: string; currency?: boolean; paired?: boolean }) {
  const { ref, width } = useWidth();
  const ticks = maintenanceAxis(Math.max(0, ...rows.map(row => row.value ?? 0))), maximum = ticks[ticks.length - 1];
  const right = width - (currency ? 146 : 38), top = 24;
  const arranged = rows.map(row => ({ ...row, lines: wrap(row.label, Math.max(20, Math.floor(width / 7.3))), contextLines: row.context ? wrap(row.context, Math.max(20, Math.floor(width / 6.8))) : [] }));
  const heights = arranged.map(row => row.lines.length * 18 + 37 + Math.max(paired ? 1 : 0, row.contextLines.length) * 18);
  const positions = heights.map((height, i) => ({ height, y: top + heights.slice(0, i).reduce((sum, n) => sum + n, 0) }));
  const bottom = top + heights.reduce((sum, n) => sum + n, 0), x = (n: number) => n / maximum * Math.max(1, right);
  return <div ref={ref} className={styles.plot}>{width > 0 && <svg width={width} height={bottom + 30} viewBox={`0 0 ${width} ${bottom + 30}`} role="group" aria-label={title} className={styles.svg} data-maintenance-bars data-baseline="0">
    <text className={styles.axis} x="0" y="13">{currency ? "Rp juta · estimasi diketahui" : "Pekerjaan"}</text>
    {arranged.map((row, index) => {
      const position = positions[index], markY = position.y + row.lines.length * 18 + 10;
      const value = row.valueLabel ?? (currency ? maintenanceMoney(row.value) : count(row.value ?? 0));
      return <a href={row.href} key={row.key} className={styles.mark} aria-label={`${row.label}: ${value}${row.context ? ". " + row.context : ""}. Buka rincian.`} data-maintenance-key={row.key} data-value={row.value ?? "missing"}>
        <title>{row.label}: {value}{row.context ? " · " + row.context : ""}</title>
        <rect className={styles.hit} x="-3" y={position.y} width={width + 3} height={position.height - 3} rx="3" />
        <text className={styles.label} x="0" y={position.y + 16}>{row.lines.map((line, i) => <tspan key={i} x="0" dy={i ? 18 : 0}>{line}</tspan>)}</text>
        {ticks.map(tick => <line key={tick} className={styles.grid} x1={x(tick)} x2={x(tick)} y1={markY - 12} y2={markY + 10} />)}
        {row.value !== null && row.value > 0 && <rect x="0" y={markY - 8} width={x(row.value)} height="14" fill={row.color ?? "#176f95"} />}
        <text className={styles.value} x={currency ? right + 10 : x(row.value ?? 0) + 8} y={markY + 4}>{value}</text>
        {!!row.contextLines.length && <text className={styles.context} x="0" y={markY + 28}>{row.contextLines.map((line, i) => <tspan key={i} x="0" dy={i ? 18 : 0}>{line}</tspan>)}</text>}
      </a>;
    })}
    <g className={styles.axis}>{ticks.map(tick => <text key={tick} x={x(tick)} y={bottom + 18} textAnchor={tick === 0 ? "start" : "middle"}>{currency ? maintenanceMillions(tick) : count(tick)}</text>)}</g>
  </svg>}</div>;
}

function Annual({ review, year, onChoose }: { review: MaintenanceReview; year: string; onChoose: (year: string) => void }) {
  const { ref, width } = useWidth(), ticks = maintenanceAxis(Math.max(0, ...review.years.map(row => row.estimate ?? 0))), maximum = ticks[ticks.length - 1];
  const left = 49, right = width - 12, top = 54, bottom = 242;
  const y = (value: number) => bottom - value / maximum * (bottom - top);
  return <div ref={ref} className={styles.plot}>{width > 0 && <svg width={width} height="357" viewBox={`0 0 ${width} 357`} role="group" aria-label="Rekap estimasi dan cakupan per tahun" className={styles.svg} data-maintenance-history data-baseline="0">
    <text x="0" y="15" className={styles.axis}>Rp juta · estimasi diketahui</text>
    <g className={styles.axis}>{ticks.map(tick => <g key={tick}><line className={styles.grid} x1={left} x2={right} y1={y(tick)} y2={y(tick)} /><text x={left - 7} y={y(tick) + 4} textAnchor="end">{maintenanceMillions(tick)}</text></g>)}</g>
    {review.years.map((row, index) => {
      const center = left + (index + .5) * (right - left) / review.years.length, barWidth = Math.min(68, (right - left) / review.years.length * .44);
      const choose = () => onChoose(row.label);
      return <g key={row.label} role="button" tabIndex={0} onClick={choose} onKeyDown={event => { if (event.key === "Enter" || event.key === " ") { event.preventDefault(); choose(); } }} aria-label={`Tahun ${row.label}: ${maintenanceMoney(row.estimate)}, ${row.known} dari ${row.records} estimasi terisi. Tampilkan tahun ini.`} aria-pressed={year === row.label} className={styles.mark} data-maintenance-year={row.label}>
        <title>{row.label}: {maintenanceMoney(row.estimate)} · {row.known}/{row.records} estimasi terisi · {row.completed} selesai tercatat</title>
        <rect className={styles.hit} x={center - (right - left) / review.years.length / 2 + 3} y={top - 20} width={(right - left) / review.years.length - 6} height="302" rx="3" />
        {row.estimate !== null && <rect x={center - barWidth / 2} y={y(row.estimate)} width={barWidth} height={bottom - y(row.estimate)} fill={year === row.label ? "#176f95" : "#b5cbd6"} />}
        <text x={center} y={y(row.estimate ?? 0) - 10} textAnchor="middle" className={styles.value}>{row.estimate === null ? "Belum diisi" : maintenanceMillions(row.estimate)}</text>
        <text x={center} y={bottom + 25} textAnchor="middle" className={styles.label}>{row.label}</text>
        <text x={center} y={bottom + 49} textAnchor="middle" className={styles.context}>{count(row.known)}/{count(row.records)} terisi</text>
        <text x={center} y={bottom + 68} textAnchor="middle" className={styles.context}>{count(row.missing)} kosong</text>
        <text x={center} y={bottom + 92} textAnchor="middle" className={styles.context}>{count(row.completed)}/{count(row.records)} selesai</text>
      </g>;
    })}
  </svg>}</div>;
}

function useReview(query: string, revision: number) {
  const [result, setResult] = useState<LoadState>({ key: "" });
  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/table-view?" + query, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Insight belum dapat dimuat."); if (!body.maintenanceReview) throw new Error("Ringkasan pemeliharaan belum tersedia."); return body as Result; })
      .then(data => { if (!controller.signal.aborted) setResult({ key: query, data }); })
      .catch(cause => { if (!controller.signal.aborted) setResult({ key: query, error: cause.message }); });
    return () => controller.abort();
  }, [query, revision]);
  return result.key === query ? result : undefined;
}

export default function MaintenanceInsights({ page, year, onYearChange, unifiedYear = false }: { page: AnalysisPage; year: string; onYearChange: (year: string) => void; unifiedYear?: boolean }) {
  const router = useRouter(), [mode, setMode] = useState<"groups" | "jobs">("groups"), [revision, setRevision] = useState(0);
  const option = page.charts.find(chart => chart.source.metric === "maintenance-estimates")!;
  const query = new URLSearchParams(Object.entries(analysisSource(option, "", year)).map(([key, value]) => [key, String(value)]));
  query.set("group", "Kategori"); query.set("pageSize", "5");
  const current = useReview(query.toString(), revision);
  query.set("year", "0");
  const history = useReview(query.toString(), revision), review = current?.data?.maintenanceReview;
  const chooseYear = (next: string) => {
    onYearChange(next);
    const params = new URLSearchParams({ year: next });
    if (option.source.directorate !== undefined) params.set("directorate", String(option.source.directorate));
    router.replace(analysisPath(page) + "?" + params, { scroll: false });
  };
  const href = (filters: MaintenanceFilters = {}) => maintenanceDetailHref(page, year, filters);
  const empty = <p className={styles.empty} role="status">{current?.error ? "Grafik belum dapat dimuat." : review ? "Tidak ada pekerjaan pada pilihan ini." : "Memuat insight…"}</p>;
  const jobsTotal = review?.contributors.reduce((sum, row) => sum + row.estimate, 0) ?? 0;
  const rows: BarRow[] = !review ? [] : mode === "groups" ? review.groups.map(row => ({ key: row.label, label: row.label, value: row.estimate, context: `${count(row.records)} pekerjaan · ${row.known}/${row.records} estimasi terisi${row.missing ? ` · ${row.missing} kosong` : ""}`, href: href({ Laboratorium: [row.label] }) })) : review.contributors.map(row => ({ key: row.id, label: (year === "0" ? row.year + " · " : "") + row.subject, value: row.estimate, color: maintenanceColors[["Selesai tercatat", "Proses / rencana lainnya", "Status belum diisi"].indexOf(row.status)], context: row.lab + " · " + row.status, href: href({ Kategori: [row.category] }) }));
  return <section className={styles.insights} data-maintenance-executive="v1" aria-label="Insight pemeliharaan sarana dan prasarana">
    <header className={styles.heading}><div>{!unifiedYear && <h1>Pemeliharaan sarana dan prasarana</h1>}<p>Rekap tahunan · {year === "0" ? "2025–2026" : year}</p></div>{!unifiedYear && <label>Tahun<select aria-label="Tahun ringkasan" value={year} onChange={event => chooseYear(event.target.value)}><option value="0">Semua tahun</option>{page.periodYears?.map(value => <option key={value} value={value}>{value}</option>)}</select></label>}</header>
    {current?.error && <p role="alert" className={styles.note}>{current.error} <button type="button" onClick={() => setRevision(revision + 1)}>Coba lagi</button></p>}
    <dl className={styles.summary} aria-live="polite"><div><dt>{year === "0" ? "Catatan pekerjaan · 2 tahun" : "Pekerjaan tercatat"}</dt><dd>{review ? count(review.records) : "…"}</dd></div><div><dt>Estimasi diketahui{review && <span> · {review.known}/{review.records} terisi</span>}</dt><dd>{review ? maintenanceMoney(review.estimate) : "…"}</dd></div></dl>
    <article className={styles.statusPanel} data-chart="maintenance-status-estimates"><h2>Status pekerjaan dan estimasinya</h2><p className={styles.note}>Selesai mengikuti status pekerjaan; estimasi belum menjadi realisasi pengeluaran.</p>
      {review?.records ? <><div className={styles.statusPlots}><Bars paired currency={false} title="Jumlah pekerjaan menurut status" rows={review.statuses.map((row, i) => ({ key: row.label, label: row.label, value: row.records, color: maintenanceColors[i], href: href({ [maintenanceStatus]: [row.label] }) }))} /><Bars paired title="Estimasi diketahui menurut status, dengan cakupan nominal" rows={review.statuses.map((row, i) => ({ key: row.label, label: row.label, value: row.estimate, valueLabel: row.records ? undefined : "—", color: maintenanceColors[i], context: row.records ? `${row.known}/${row.records} estimasi terisi${row.missing ? ` · ${row.missing} kosong` : ""}` : "Tidak ada pekerjaan", href: href({ [maintenanceStatus]: [row.label] }) }))} /></div>
      <div className={styles.followup}><Link href={href({ [maintenanceCoverage]: ["Belum diisi"] })}>{count(review.missing)} estimasi belum diisi</Link><Link href={href({ [maintenanceCoverage]: ["Nol tercatat"] })}>{count(review.zero)} tercatat Rp 0</Link><span>Rp 0 tidak memastikan pekerjaan tanpa biaya.</span></div></> : empty}
    </article>
    <div className={styles.secondary}>
      <article className={styles.contributors} data-chart="maintenance-contributors"><div className={styles.panelHeading}><h2>Pembentuk estimasi</h2><div role="group" aria-label="Rincian pembentuk estimasi" className={styles.toggle}><button type="button" aria-pressed={mode === "groups"} onClick={() => setMode("groups")}>Kelompok sumber</button><button type="button" aria-pressed={mode === "jobs"} onClick={() => setMode("jobs")}>Pekerjaan</button></div></div>
        <p className={styles.note}>{mode === "groups" ? "Nama kelompok mengikuti sumber; label yang berbeda tetap terpisah." : "Lima estimasi positif terbesar; nominal bukan ukuran risiko layanan."}</p>
        {review?.records ? <><Bars title={mode === "groups" ? "Estimasi menurut kelompok sumber" : "Lima pekerjaan pembentuk estimasi terbesar"} rows={rows} />{mode === "jobs" && <p className={styles.note}>{review.contributors.length ? <>{count(review.contributors.length)} dari {count(review.positive)} pekerjaan bernominal positif membentuk {review.estimate ? count(jobsTotal / review.estimate * 100, 1) : "—"}% estimasi diketahui.</> : "Tidak ada estimasi positif pada pilihan ini."}</p>}</> : empty}
      </article>
      <article className={styles.annual} data-chart="maintenance-annual"><h2>Konteks rekap tahunan</h2><p className={styles.note}>Seluruh pekerjaan pada masing-masing tahun.</p>{history?.data?.maintenanceReview?.years.length ? <Annual review={history.data.maintenanceReview} year={year} onChoose={chooseYear} /> : <p className={styles.empty} role="status">{history?.error ?? "Memuat rekap tahunan…"}</p>}<p className={styles.note}>Cakupan nominal dan pekerjaan berbeda. Bulan serta cutoff resmi belum tersedia; grafik ini tidak mengukur perubahan kinerja setahun penuh.</p></article>
    </div>
    {!!review?.records && <p className={styles.hint}>Pilih batang untuk menelusuri data pembentuk; pilih tahun pada grafik untuk mengganti periode.</p>}
    <footer className={styles.source}><p>Rekap Excel MRB · Pemeliharaan SARPRAS · satu baris pekerjaan per tahun, dapat mencakup beberapa unit.</p><Link href={href()}>Rincian pekerjaan & ekspor</Link><details><summary>Definisi dan cakupan sumber</summary><p>Ringkasan mencakup seluruh pekerjaan pada tahun terpilih. Status selain selesai atau kosong dikelompokkan sebagai proses/rencana; keterangan asli tetap tersedia pada rincian. Nilai formula dievaluasi, subtotal tidak menjadi pekerjaan baru. Kosong dan tanda “-” tidak dianggap nol. Sumber tahunan tidak menyediakan tanggal pembaruan resmi, durasi perbaikan, pembayaran atau tingkat kekritisan alat.</p></details></footer>
  </section>;
}

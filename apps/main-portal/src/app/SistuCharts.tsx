"use client";
import { useEffect, useRef, useState } from "react";
import { environmentDomain, monthLabels, parameterLabels, type EnvironmentalAggregate, type EnvironmentSeries, type Observation } from "../lib/sistu";
import styles from "./sistu.module.css";

function number(value: number, parameter: string) { return new Intl.NumberFormat("id-ID", { maximumFractionDigits: parameter === "DENSITY" ? 3 : parameter === "PRESSURE" ? 0 : 1 }).format(value); }
function usePlotWidth() {
  const ref = useRef<HTMLElement>(null), [width, setWidth] = useState(640);
  useEffect(() => { if (!ref.current) return; const observer = new ResizeObserver(entries => setWidth(Math.max(240, Math.round(entries[0].contentRect.width)))); observer.observe(ref.current); return () => observer.disconnect(); }, []);
  return { ref, width };
}
export function CountBars({ title, rows, unit = "rekaman" }: { title: string; rows: { label: string; count: number }[]; unit?: string }) {
  const max = Math.max(1, ...rows.map(r => r.count));
  return <figure className={styles.chartFigure}><figcaption>{title}<small>{unit}</small></figcaption><div className={styles.countRows}>{rows.map((r, i) => <div key={i} className={styles.countRow}><span>{r.label}</span><span className={styles.countTrack}><i style={{ width: `${r.count / max * 100}%` }} /></span><strong>{r.count.toLocaleString("id-ID")}</strong></div>)}</div></figure>;
}
export function EnvironmentPlot({ series, points }: { series: EnvironmentSeries; points: Observation[] }) {
  const { ref, width } = usePlotWidth();
  const ordered = series.timePrecision === "DATETIME" ? [...points].sort((a, b) => a.at.localeCompare(b.at)) : points;
  const [low, high] = environmentDomain(points.map(p => p.value), [series.lower, series.upper]);
  const left = 78, right = width - 25, top = 28, bottom = 235;
  const times = ordered.map(p => series.timePrecision === "DATETIME" ? new Date(p.at).valueOf() : p.sequence);
  const start = Math.min(...times), end = Math.max(...times);
  const x = (t: number) => start === end ? (left + right) / 2 : left + (t - start) / (end - start) * (right - left);
  const y = (v: number) => bottom - (v - low) / (high - low) * (bottom - top);
  let path = "", connected = false;
  for (let i = 0; i < ordered.length; i++) { const p = ordered[i]; if (p.value === null) { connected = false; continue; } path += `${connected ? " L" : " M"}${x(times[i]).toFixed(2)},${y(p.value).toFixed(2)}`; connected = true; }
  const tick = (t: number) => series.timePrecision === "DATETIME" ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", timeZone: "Asia/Jakarta" }).format(t) : String(Math.round(t));
  return <figure ref={ref} className={styles.chartFigure}><figcaption>{parameterLabels[series.parameter]}<small>{series.unit} · {series.room} · {monthLabels[series.month]} {series.year}</small></figcaption><svg className={styles.plot} viewBox={`0 0 ${width} 284`} role="img" aria-label={`Pengamatan ${parameterLabels[series.parameter]}, ${series.valid} nilai numerik, ${series.lower !== null || series.upper !== null ? `${series.outside} di luar batas sumber` : "batas sumber belum tersedia"}`}>
    <title>{parameterLabels[series.parameter]} — {series.room}</title><desc>Garis menghubungkan pengamatan yang tersedia. Nilai kosong memutus garis. Batas hanya mengikuti sumber seri ini.</desc>
    {series.lower !== null && series.upper !== null && <rect x={left} y={y(series.upper)} width={right - left} height={y(series.lower) - y(series.upper)} fill="#eef3f7" />}
    {Array.from({ length: 5 }, (_, i) => { const value = low + (high - low) * i / 4; return <g key={i}><line x1={left} x2={right} y1={y(value)} y2={y(value)} stroke="#e2e9ef" /><text x={left - 12} y={y(value) + 4} textAnchor="end">{number(value, series.parameter)}</text></g>; })}
    {[series.lower, series.upper].map((v, i) => v !== null && <line key={i} x1={left} x2={right} y1={y(v)} y2={y(v)} stroke="#7b8c9b" strokeDasharray="5 4" />)}
    <line x1={left} x2={right} y1={bottom} y2={bottom} stroke="#aabac6" /><path d={path} fill="none" stroke="#087ba8" strokeWidth="2" strokeLinejoin="round" />
    {ordered.map((p, i) => p.value !== null && <circle key={p.sequence} cx={x(times[i])} cy={y(p.value)} r={ordered.length > 500 ? 1 : 2.5} fill={(series.lower !== null && p.value < series.lower || series.upper !== null && p.value > series.upper) ? "#c46b24" : "#087ba8"}><title>{p.label}: {number(p.value, series.parameter)} {series.unit} · {p.cell}</title></circle>)}
    {Array.from({ length: start === end ? 1 : 4 }, (_, i) => { const t = start === end ? start : start + (end - start) * i / 3; return <text key={i} x={x(t)} y={bottom + 23} textAnchor={i === 0 && start !== end ? "start" : i === 3 ? "end" : "middle"}>{tick(t)}</text>; })}
    <text x={(left + right) / 2} y="281" textAnchor="middle">{series.timePrecision === "DATETIME" ? "Tanggal pengamatan · WIB" : "Urutan pengamatan sumber"}</text>
  </svg><div className={styles.plotLegend}><span><i />{points.some(p => p.derived) ? "Nilai turunan workbook" : "Pengamatan"}</span>{(series.lower !== null || series.upper !== null) && <><span><i data-kind="bound" />Batas sumber</span><span><i data-kind="outside" />Di luar batas sumber</span></>}</div></figure>;
}
export function AggregateEnvironmentPlot({ rows }: { rows: EnvironmentalAggregate[] }) {
  const { ref, width } = usePlotWidth();
  const series = rows[0];
  const ordered = [...rows].sort((a, b) => a.year - b.year || a.month - b.month);
  const [lo, hi] = environmentDomain(rows.flatMap(r => [r.minimum, r.maximum]), rows.flatMap(r => [r.lower, r.upper]));
  const left = 78, right = width - 25, top = 28, bottom = 217, y = (v: number) => bottom - (v - lo) / (hi - lo) * (bottom - top);
  const calendar = ordered.every(r => r.month > 0), periods = ordered.map((r, i) => calendar ? r.year * 12 + r.month - 1 : i), start = Math.min(...periods), end = Math.max(...periods);
  const x = (i: number) => left + (periods[i] - start + .5) / (end - start + 1) * (right - left);
  const tickIndices: number[] = []; for (let i = 0; i < ordered.length; i++) if (!tickIndices.length || x(i) - x(tickIndices[tickIndices.length - 1]) >= 48) tickIndices.push(i);
  if (ordered.length > 1 && tickIndices[tickIndices.length - 1] !== ordered.length - 1) { if (tickIndices.length > 1 && x(ordered.length - 1) - x(tickIndices[tickIndices.length - 1]) < 48) tickIndices.pop(); tickIndices.push(ordered.length - 1); }
  const years = [...new Set(ordered.map(r => r.year))];
  return <figure ref={ref} className={styles.chartFigure}><figcaption>{parameterLabels[series.parameter]}<small>{series.unit} · {series.room} · {years.join(", ")}</small></figcaption><svg className={styles.plot} viewBox={`0 0 ${width} 260`} role="img" aria-label={`Rekap rentang dan rata-rata bulanan ${parameterLabels[series.parameter]}`}><title>Rentang pengamatan dan rata-rata {parameterLabels[series.parameter]}</title><desc>Garis vertikal menunjukkan minimum sampai maksimum sampel, titik menunjukkan rata-rata. Ini bukan interval ketidakpastian.</desc>
    {Array.from({ length: 5 }, (_, i) => { const value = lo + (hi - lo) * i / 4; return <g key={i}><line x1={left} x2={right} y1={y(value)} y2={y(value)} stroke="#e2e9ef" /><text x={left - 12} y={y(value) + 4} textAnchor="end">{number(value, series.parameter)}</text></g>; })}
    {ordered.map((r, i) => <g key={i}>{r.lower !== null && <line x1={x(i) - 25} x2={x(i) + 25} y1={y(r.lower)} y2={y(r.lower)} stroke="#8c9ba5" strokeDasharray="4 3" />}{r.upper !== null && <line x1={x(i) - 25} x2={x(i) + 25} y1={y(r.upper)} y2={y(r.upper)} stroke="#8c9ba5" strokeDasharray="4 3" />}{r.minimum !== null && r.maximum !== null && <><line x1={x(i)} x2={x(i)} y1={y(r.minimum)} y2={y(r.maximum)} stroke="#087ba8" strokeWidth="3" /><line x1={x(i) - 7} x2={x(i) + 7} y1={y(r.minimum)} y2={y(r.minimum)} stroke="#087ba8" /><line x1={x(i) - 7} x2={x(i) + 7} y1={y(r.maximum)} y2={y(r.maximum)} stroke="#087ba8" /></>}{r.mean !== null && <circle cx={x(i)} cy={y(r.mean)} r="5" fill="#087ba8"><title>{monthLabels[r.month]} {r.year}: rata-rata {number(r.mean, r.parameter)} {r.unit}; {r.valid} sampel, {r.outside} di luar batas sumber</title></circle>}{tickIndices.includes(i) && <text x={x(i)} y={bottom + 24} textAnchor="middle">{r.month ? monthLabels[r.month] + (years.length > 1 ? " " + String(r.year).slice(-2) : "") : r.year}</text>}</g>)}
  </svg><p className={styles.note}>Titik: rata-rata · garis: minimum–maksimum sampel. {rows.reduce((n, r) => n + r.valid, 0)} nilai numerik{rows.some(r => r.hasBounds) ? ` · ${rows.reduce((n, r) => n + r.outside, 0)} di luar batas sumber` : " · batas belum tercatat"}.</p></figure>;
}

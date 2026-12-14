"use client";

import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import type { Chart } from "./RecordDiagram";
import ChartLabel from "./ChartLabel";
import { axisTicks } from "../lib/postponement-insights";
import styles from "./service-standard-chart.module.css";

// Order counts use the available width at native text size, rather than
// shrinking a desktop-sized SVG and its labels on a narrow detail page.
export default function ServiceStandardChart({ chart, onPoint, selection }: {
  chart: Chart; onPoint: (category: string) => void;
  selection: { category: string; series?: string } | null;
}) {
  const root = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(300);
  useEffect(() => {
    if (!root.current) return;
    const observer = new ResizeObserver(entries => setWidth(Math.max(260, Math.floor(entries[0].contentRect.width))));
    observer.observe(root.current);
    return () => observer.disconnect();
  }, []);
  const count = (value: number) => value.toLocaleString("id-ID");
  const color = (index: number) => "#" + (chart.points[index].color || ["056992", "547d70", "7273a5", "b77916", "80919f"][index % 5]).replace(/^#/, "");
  const activate = (event: KeyboardEvent<SVGGElement>, category: string) => {
    if (event.key === "Enter" || event.key === " ") { event.preventDefault(); onPoint(category); }
  };
  const state = (category: string) => ({ "data-chart-category": category, "data-selected": selection ? selection.category === category : undefined });
  const known = chart.points.filter(point => !point.missing);
  const total = known.reduce((sum, point) => sum + point.value, 0);
  const ticks = axisTicks(Math.max(0, ...known.map(point => point.value)));
  const maximum = Math.max(1, ...ticks);
  const left = 40, right = width - 16, top = 30, bottom = 200;
  const band = (right - left) / Math.max(1, chart.points.length);
  const y = (value: number) => bottom - value / maximum * (bottom - top);

  return <div ref={root} className={styles.chart} data-responsive-standard-chart={chart.type}>
    {chart.type === "column" ? <svg viewBox={`0 0 ${width} 275`} role="img" aria-label={chart.title} style={{ width: "100%", height: "auto" }}>
      <title>{chart.title}</title><desc>Jumlah order menurut kelompok. Nilai yang belum tercatat tidak digambar sebagai nol.</desc>
      {ticks.map(tick => <g key={tick}><line x1={left} x2={right} y1={y(tick)} y2={y(tick)} stroke="#dfe8ee" /><text x={left - 8} y={y(tick) + 4} textAnchor="end" fontSize={12} fill="#526b7b">{count(tick)}</text></g>)}
      {chart.points.map((point, index) => {
        const center = left + band * (index + .5), barWidth = Math.min(72, band * .55);
        return <g key={point.label} {...state(point.label)} role="button" tabIndex={0} className={styles.point} aria-label={`${point.label}: ${point.missing ? "belum tercatat" : count(point.value)} order`} onClick={() => onPoint(point.label)} onKeyDown={event => activate(event, point.label)}>
          {!point.missing && <rect x={center - barWidth / 2} y={y(point.value)} width={barWidth} height={bottom - y(point.value)} rx={3} fill={color(index)} />}
          <text x={center} y={point.missing ? bottom - 10 : y(point.value) - 10} textAnchor="middle" fontSize={13} fontWeight={600} fill="#173d52">{point.missing ? "—" : count(point.value)}</text>
          <ChartLabel label={point.label} maxWidth={Math.max(40, band - 8)} x={center} y={bottom + 24} textAnchor="middle" maxLines={3} fontSize={12} fill="#526b7b" />
        </g>;
      })}
    </svg> : <div className={styles.doughnut}>
      <svg viewBox="0 0 240 240" role="img" aria-label={`${chart.title}: ${known.length ? count(total) : "belum tercatat"} order`} style={{ width: "min(100%, 240px)", height: "auto", maxWidth: 240 }}>
        <title>{chart.title}</title><circle cx={120} cy={120} r={80} fill="none" stroke="#eaf0f4" strokeWidth={48} />
        <g transform="rotate(-90 120 120)">{chart.points.map((point, index) => {
          if (point.missing || point.value <= 0 || total <= 0) return null;
          const circumference = 2 * Math.PI * 80;
          const length = point.value / total * circumference;
          const offset = chart.points.slice(0, index).reduce((sum, previous) => sum + (previous.missing ? 0 : previous.value), 0) / total * circumference;
          return <circle key={point.label} {...state(point.label)} r={80} cx={120} cy={120} fill="none" stroke={color(index)} strokeWidth={48} strokeDasharray={`${length} ${circumference - length}`} strokeDashoffset={-offset} className={styles.point} role="button" tabIndex={0} aria-label={`${point.label}: ${count(point.value)} order`} onClick={() => onPoint(point.label)} onKeyDown={event => activate(event, point.label)} />;
        })}</g>
        <text x={120} y={120} textAnchor="middle" fontSize={28} fontWeight={600} fill="#173d52">{known.length ? count(total) : "—"}</text><text x={120} y={144} textAnchor="middle" fontSize={12} fill="#526b7b">order</text>
      </svg>
      <ul className={styles.legend}>{chart.points.map((point, index) => <li key={point.label}><button type="button" {...state(point.label)} disabled={!!point.missing} onClick={() => onPoint(point.label)} aria-label={`${point.label}: ${point.missing ? "belum tercatat" : count(point.value)} order`}><i style={{ background: color(index) }} aria-hidden="true" /><span>{point.label}</span><strong>{point.missing ? "—" : count(point.value)}</strong><small>{!point.missing && total > 0 ? count(Math.round(point.value / total * 100)) + "%" : ""}</small></button></li>)}</ul>
    </div>}
  </div>;
}

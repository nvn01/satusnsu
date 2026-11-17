"use client";

import { useEffect, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { axisTicks, insightNumber as count, monthLabel, monthTickIndices, wrapInsightLabel } from "../lib/postponement-insights";
import type { PostponementPersonCount, PostponementReview } from "../lib/postponement-types";
import type { ServiceStandardStage } from "../lib/service-standards";
import styles from "./postponement-explorer.module.css";

function usePlotWidth() {
  const ref = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  useEffect(() => {
    const node = ref.current;
    if (!node) return;
    const observer = new ResizeObserver(entries => setWidth(Math.floor(entries[0].contentRect.width)));
    observer.observe(node);
    return () => observer.disconnect();
  }, []);
  return { ref, width };
}

function activate(event: KeyboardEvent<SVGGElement>, choose: () => void) {
  if (event.key === "Enter" || event.key === " ") { event.preventDefault(); choose(); }
}

function PlotSvg({ width, height, label, children, interactive = false }: { width: number; height: number; label: string; children: ReactNode; interactive?: boolean }) {
  return <svg className={styles.svg} role={interactive ? "group" : "img"} aria-label={label} width={width} height={height} viewBox={`0 0 ${width} ${height}`} data-baseline="0">{children}</svg>;
}

function YAxis({ ticks, left, right, top, bottom, y, label = "Kejadian" }: { ticks: number[]; left: number; right: number; top: number; bottom: number; y: (value: number) => number; label?: string }) {
  return <g className={styles.axes} data-axis="count"><text x={left} y={top - 36}>{label}</text>{ticks.map(tick => <g key={tick}><line x1={left} x2={right} y1={y(tick)} y2={y(tick)} /><text x={left - 9} y={y(tick) + 4} textAnchor="end">{count(tick)}</text></g>)}<line className={styles.baseline} x1={left} x2={right} y1={bottom} y2={bottom} /></g>;
}

export function StagePlot({ stages, selected, onChoose }: { stages: PostponementReview["stages"]; selected: string; onChoose: (code: string) => void }) {
  const { ref, width } = usePlotWidth();
  const rows = stages.filter(stage => stage.certain), ticks = axisTicks(Math.max(0, ...rows.map(row => row.events))), maximum = ticks[ticks.length - 1];
  const narrow = width < 440, left = narrow ? 145 : 43, right = width - (narrow ? 36 : 10), top = narrow ? 30 : 54;
  const bottom = narrow ? top + rows.length * 52 : 250, height = bottom + (narrow ? 46 : 66);
  const y = (value: number) => bottom - value / maximum * (bottom - top);
  const x = (value: number) => left + value / maximum * (right - left);
  const peak = Math.max(0, ...rows.map(row => row.events));
  return <div ref={ref} className={styles.plot}>{width > 0 && <PlotSvg interactive width={width} height={height} label="Jumlah kejadian menurut indikasi tahap. Pilih tahap untuk menyaring.">
    {narrow ? <g className={styles.axes}><text x={left} y={top - 12}>Kejadian</text>{ticks.map(tick => <g key={tick}><line x1={x(tick)} x2={x(tick)} y1={top} y2={bottom} /><text x={x(tick)} y={bottom + 22} textAnchor="middle">{count(tick)}</text></g>)}<line className={styles.baseline} x1={left} x2={right} y1={bottom} y2={bottom} /></g> : <YAxis ticks={ticks} left={left} right={right} top={top} bottom={bottom} y={y} />}
    {rows.map((row, index) => {
      const center = narrow ? top + index * 52 + 24 : left + (index + .5) * (right - left) / rows.length;
      const lines = wrapInsightLabel(row.label, narrow ? 19 : 12);
      const barWidth = (right - left) / rows.length * .6;
      const choose = () => onChoose(row.code);
      return <g key={row.code} role="button" tabIndex={0} aria-label={`${row.label}: ${count(row.events)} kejadian`} aria-pressed={selected === row.code} className={styles.mark} onClick={choose} onKeyDown={event => activate(event, choose)} data-stage={row.code} data-value={row.events}>
        <title>{row.label}: {count(row.events)} kejadian</title>
        <rect className={styles.hit} x={narrow ? 0 : center - (right - left) / rows.length / 2} y={narrow ? center - 24 : top - 10} width={narrow ? width : (right - left) / rows.length} height={narrow ? 48 : height - top} rx="3" />
        <rect className={row.events === peak && peak > 0 ? styles.accent : styles.blue} x={narrow ? left : center - barWidth / 2} y={narrow ? center - 10 : y(row.events)} width={narrow ? x(row.events) - left : barWidth} height={narrow ? 20 : bottom - y(row.events)} />
        <text className={styles.value} x={narrow ? x(row.events) + 8 : center} y={narrow ? center + 4 : y(row.events) - 8} textAnchor={narrow ? "start" : "middle"}>{count(row.events)}</text>
        <text className={styles.category} x={narrow ? left - 12 : center} y={narrow ? center - (lines.length - 1) * 8 + 4 : bottom + 23} textAnchor={narrow ? "end" : "middle"}>{lines.map((line, i) => <tspan key={i} x={narrow ? left - 12 : center} dy={i ? 16 : 0}>{line}</tspan>)}</text>
      </g>;
    })}
  </PlotSvg>}</div>;
}

export function StageCoverage({ review }: { review: PostponementReview }) {
  const known = review.boundedStageEvents, unknown = review.events - known, percent = review.events ? known / review.events * 100 : 0;
  if (!review.events) return null;
  return <p className={styles.coverage} data-known={known} data-unknown={unknown}><span>{count(known)} terindikasi ({count(percent)}%)</span><span>{count(unknown)} belum terpetakan ({count(100 - percent)}%)</span></p>;
}

export function PeoplePlot({ people, selected, onChoose }: { people: PostponementPersonCount[]; selected: string; onChoose: (id: string) => void }) {
  const { ref, width } = usePlotWidth();
  const narrow = width < 440, left = narrow ? 12 : Math.min(213, Math.floor(width * .44)), right = width - 36, top = 10;
  const ticks = axisTicks(Math.max(0, ...people.map(row => row.events))), maximum = ticks[ticks.length - 1];
  const rows = people.map(row => ({ ...row, lines: wrapInsightLabel(row.name, narrow ? 38 : Math.max(17, Math.floor((left - 12) / 7))) }));
  const heights = rows.map(row => narrow ? Math.max(62, row.lines.length * 17 + 35) : Math.max(44, row.lines.length * 17 + 12));
  const positions = heights.map((height, i) => ({ height, start: top + heights.slice(0, i).reduce((sum, value) => sum + value, 0) }));
  const bottom = top + heights.reduce((sum, value) => sum + value, 0) + 3, height = bottom + 50, x = (value: number) => left + value / maximum * (right - left);
  return <div ref={ref} className={styles.plot}>{width > 0 && <PlotSvg interactive width={width} height={height} label="Kejadian pada pekerjaan terkait setiap pelaksana. Satu kejadian bisa terkait beberapa orang. Pilih nama atau titik untuk menyaring.">
    <g className={styles.axes}>{ticks.map(tick => <g key={tick}><line x1={x(tick)} x2={x(tick)} y1={top} y2={bottom} /><text x={x(tick)} y={bottom + 21} textAnchor="middle">{count(tick)}</text></g>)}<line className={styles.baseline} x1={left} x2={right} y1={bottom} y2={bottom} /><text x={(left + right) / 2} y={bottom + 43} textAnchor="middle">Kejadian pada pekerjaan terkait</text></g>
    {rows.map((row, i) => {
      const { start, height } = positions[i], center = narrow ? start + row.lines.length * 17 + 16 : start + height / 2;
      const choose = () => onChoose(row.id);
      return <g key={row.id} role="button" tabIndex={0} aria-label={`${row.name}: ${count(row.events)} kejadian`} aria-pressed={selected === row.id} className={styles.mark} onClick={choose} onKeyDown={event => activate(event, choose)} data-person-id={row.id} data-value={row.events}>
        <title>{row.name} [ID {row.id}]: {count(row.events)} kejadian</title>
        <rect className={styles.hit} x="0" y={start} width={width} height={height} rx="3" />
        <text className={styles.category} x={narrow ? 0 : left - 12} y={narrow ? start + 14 : center - (row.lines.length - 1) * 8 + 4} textAnchor={narrow ? "start" : "end"}>{row.lines.map((line, j) => <tspan key={j} x={narrow ? 0 : left - 12} dy={j ? 17 : 0}>{line}</tspan>)}</text>
        <line className={styles.stem} x1={left} x2={x(row.events)} y1={center} y2={center} /><circle className={styles.blue} cx={x(row.events)} cy={center} r="5" />
        <text className={styles.value} x={x(row.events) + 11} y={center + 4}>{count(row.events)}</text>
      </g>;
    })}
  </PlotSvg>}</div>;
}

export function MonitoringStagePlot({ stages, onChoose }: { stages: ServiceStandardStage[]; onChoose: (stage: string) => void }) {
  const { ref, width } = usePlotWidth();
  const narrow = width < 440, left = narrow ? 145 : 43, right = width - (narrow ? 36 : 10), top = narrow ? 30 : 54;
  const ticks = axisTicks(Math.max(0, ...stages.map(stage => stage.late))), maximum = ticks[ticks.length - 1];
  const bottom = narrow ? top + stages.length * 52 : 250, height = bottom + (narrow ? 46 : 66);
  const x = (value: number) => left + value / maximum * (right - left);
  const y = (value: number) => bottom - value / maximum * (bottom - top);
  const peak = Math.max(0, ...stages.map(stage => stage.late));
  return <div ref={ref} className={styles.plot}>{width > 0 && <PlotSvg interactive width={width} height={height} label="Order yang melewati target per tahap. Pilih tahap untuk melihat order dan riwayat perubahan target.">
    {narrow ? <g className={styles.axes}><text x={left} y={top - 12}>Order</text>{ticks.map(tick => <g key={tick}><line x1={x(tick)} x2={x(tick)} y1={top} y2={bottom} /><text x={x(tick)} y={bottom + 22} textAnchor="middle">{count(tick)}</text></g>)}<line className={styles.baseline} x1={left} x2={right} y1={bottom} y2={bottom} /></g> : <YAxis ticks={ticks} left={left} right={right} top={top} bottom={bottom} y={y} label="Order" />}
    {stages.map((stage, index) => {
      const center = narrow ? top + index * 52 + 24 : left + (index + .5) * (right - left) / stages.length;
      const lines = wrapInsightLabel(stage.label, narrow ? 19 : 12);
      const barWidth = (right - left) / stages.length * .6;
      const choose = () => onChoose(stage.id);
      return <g key={stage.id} role="button" tabIndex={0} aria-label={`${stage.label}: ${stage.covered ? count(stage.late) + " order terlambat" : "monitoring belum tercatat"}`} className={styles.mark} onClick={choose} onKeyDown={event => activate(event, choose)} data-monitoring-stage={stage.id} data-value={stage.covered ? stage.late : undefined}>
        <title>{stage.label}: {count(stage.late)} order terlambat; {count(stage.missing)} monitoring belum tercatat</title>
        <rect className={styles.hit} x={narrow ? 0 : center - (right - left) / stages.length / 2} y={narrow ? center - 24 : top - 10} width={narrow ? width : (right - left) / stages.length} height={narrow ? 48 : height - top} rx="3" />
        {stage.covered > 0 && <rect className={stage.late === peak && peak > 0 ? styles.accent : styles.blue} x={narrow ? left : center - barWidth / 2} y={narrow ? center - 10 : y(stage.late)} width={narrow ? x(stage.late) - left : barWidth} height={narrow ? 20 : bottom - y(stage.late)} />}
        <text className={styles.value} x={narrow ? x(stage.covered ? stage.late : 0) + 8 : center} y={narrow ? center + 4 : y(stage.covered ? stage.late : 0) - 8} textAnchor={narrow ? "start" : "middle"}>{stage.covered ? count(stage.late) : "—"}</text>
        <text className={styles.category} x={narrow ? left - 12 : center} y={narrow ? center - (lines.length - 1) * 8 + 4 : bottom + 23} textAnchor={narrow ? "end" : "middle"}>{lines.map((line, i) => <tspan key={i} x={narrow ? left - 12 : center} dy={i ? 16 : 0}>{line}</tspan>)}</text>
      </g>;
    })}
  </PlotSvg>}</div>;
}

export function MonthlyPlot({ review }: { review: PostponementReview }) {
  const { ref, width } = usePlotWidth(), rows = review.monthly;
  const chartWidth = width;
  const left = 40, right = chartWidth - 15, top = 54, bottom = 240;
  const ticks = axisTicks(Math.max(0, ...rows.map(row => row.events))), maximum = ticks[ticks.length - 1];
  const x = (index: number) => left + (rows.length === 1 ? .5 : index / (rows.length - 1)) * (right - left);
  const y = (value: number) => bottom - value / maximum * (bottom - top);
  const full = review.lastMonthPartial ? rows.slice(0, -1) : rows;
  const tickIndices = new Set(monthTickIndices(rows.length, right - left));
  const peak = Math.max(...rows.map(row => row.events)), peakIndex = rows.findIndex(row => row.events === peak);
  const multipleYears = new Set(rows.map(row => row.month.slice(0, 4))).size > 1;
  const staggerLabels = rows.length <= 12 && (right - left) / Math.max(1, rows.length - 1) < 38;
  const height = bottom + (multipleYears && staggerLabels ? 84 : 58);
  return <div ref={ref} className={styles.plot}><div className={styles.timelineViewport}>{width > 0 && <PlotSvg width={chartWidth} height={height} label="Jumlah kejadian menurut bulan tanggal perubahan. Marker terbuka dan garis putus-putus menandai bulan terakhir yang belum lengkap.">
    <YAxis ticks={ticks} left={left} right={right} top={top} bottom={bottom} y={y} />
    <polyline className={styles.trend} style={{ strokeWidth: rows.length > 12 ? 1.5 : 2.5 }} points={full.map((row, i) => `${x(i)},${y(row.events)}`).join(" ")} />
    {review.lastMonthPartial && rows.length > 1 && <line className={styles.partial} style={{ strokeWidth: rows.length > 12 ? 1.5 : 2.5 }} x1={x(rows.length - 2)} y1={y(rows[rows.length - 2].events)} x2={x(rows.length - 1)} y2={y(rows[rows.length - 1].events)} />}
    {rows.map((row, i) => <g key={row.month} data-month={row.month} data-value={row.events} data-partial={i === rows.length - 1 && review.lastMonthPartial || undefined}>
      <title>{monthLabel(row.month, true, true)}: {count(row.events)} kejadian{i === rows.length - 1 && review.lastMonthPartial ? "; catatan bulan belum lengkap" : ""}</title>
      <circle className={i === rows.length - 1 && review.lastMonthPartial ? styles.openMarker : styles.blue} cx={x(i)} cy={y(row.events)} r={rows.length > 12 ? "2.5" : "4.5"} />
      {(rows.length <= 12 || i === peakIndex || i === rows.length - 1) && <text className={styles.value} x={x(i)} y={y(row.events) - 11} textAnchor="middle">{count(row.events)}</text>}
      {tickIndices.has(i) && <text className={styles.category} data-month-label={row.month} x={x(i)} y={bottom + 23 + (staggerLabels && i % 2 ? multipleYears ? 36 : 20 : 0)} textAnchor="middle">{monthLabel(row.month)}{multipleYears && <tspan x={x(i)} dy="16">{row.month.slice(0, 4)}</tspan>}</text>}
    </g>)}
  </PlotSvg>}</div></div>;
}

export function ExtensionPlot({ review }: { review: PostponementReview }) {
  const { ref, width } = usePlotWidth(), rows = review.extensionBins;
  const left = 40, right = width - 10, top = 54, bottom = 240, height = 280;
  const ticks = axisTicks(Math.max(0, ...rows.map(row => row.events))), maximum = ticks[ticks.length - 1];
  const y = (value: number) => bottom - value / maximum * (bottom - top);
  return <div ref={ref} className={styles.plot}>{width > 0 && <PlotSvg width={width} height={height} label="Jumlah kejadian per kelompok rentang tambahan hari kalender, bukan durasi layanan atau pelanggaran SLA.">
    <YAxis ticks={ticks} left={left} right={right} top={top} bottom={bottom} y={y} />
    {rows.map((row, i) => { const step = (right - left) / rows.length, center = left + (i + .5) * step; return <g key={row.label} data-extension-bin={row.label} data-value={row.events}>
      <title>{row.label} hari kalender: {count(row.events)} kejadian</title><rect className={styles.blue} x={center - step * .29} width={step * .58} y={y(row.events)} height={bottom - y(row.events)} />
      <text className={styles.value} x={center} y={y(row.events) - 8} textAnchor="middle">{count(row.events)}</text><text className={styles.category} x={center} y={bottom + 23} textAnchor="middle">{row.label}</text>
    </g>; })}
  </PlotSvg>}</div>;
}

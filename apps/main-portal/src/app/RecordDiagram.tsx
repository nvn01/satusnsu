"use client";

import type { CSSProperties, KeyboardEvent as ReactKeyboardEvent, MouseEvent as ReactMouseEvent } from "react";
import styles from "./record-table.module.css";
import { INDONESIA_PROVINCE_PATHS, MAP_WIDTH, MAP_HEIGHT, NEIGHBOR_PATHS, PROVINCE_COORDS } from "./indonesiaMapTemplate";
import MrbVisual from "./MrbVisual";
import MaintenanceEstimateChart from "./MaintenanceEstimateChart";
import RequestOutcomeChart from "./RequestOutcomeChart";
import TargetProgress from "./TargetProgress";
import SurveyScoreChart, { type QuestionScore } from "./SurveyScoreChart";
import ChartLabel, { chartLabelLines } from "./ChartLabel";

type Point = { label: string; value: number; remainder?: boolean; color?: string; missing?: boolean; attention?: string };
export type Chart = { title: string; group: string; groupLabel: string; valueLabel: string; type: string; currency: boolean; points: Point[]; series?: { label: string; color: string; values: number[]; missing?: boolean[] }[]; seriesGroup?: string; recordCount?: number; recordUnit?: string; percentage?: boolean; scores?: QuestionScore[]; exactCurrencyLabels?: boolean; maintenanceEstimates?: boolean; requestOutcomes?: boolean; overlapping?: boolean };
export type ChartSelection = { category: string; series?: string };

const count = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });
const money = (value: number) => `Rp ${value.toLocaleString("id-ID", { maximumFractionDigits: 0 })}`;

export function Diagram({ chart, onPoint, selection }: { chart: Chart; onPoint?: (category: string, series?: string) => void; selection?: ChartSelection | null }) {
  if (chart.type === "target" && chart.recordUnit === "order") return <TargetProgress chart={chart} onPoint={onPoint} selection={selection} />;
  const points = chart.points;
  const colors = ["#056992", "#4f86a6", "#7da0b6", "#a9becb", "#d8dee3", "#e5b8a4", "#df8c6d", "#dc5b41"];
  const pointColor = (point: Point, index: number) => point.color ? `#${point.color}` : colors[index % colors.length];
  const value = (n: number) => chart.currency ? money(n) : count(n);
  const barValueStyle = { "--bar-value-width": Math.max(6, ...points.map(point => value(point.value).length + 2), ...(chart.series ?? []).flatMap(item => item.values.map(number => value(number).length + 2))) + "ch" } as CSSProperties;
  const max = Math.max(...points.map(point => point.value), 1);
  const interactive = (point: Point, series?: string) => ({
    "data-chart-category": point.label,
    "data-chart-series": series,
    "data-selected": selection ? selection.category === point.label && (!selection.series || !series || selection.series === series) : undefined,
    ...(onPoint && !point.remainder && !point.missing ? {
      role: "button", tabIndex: 0, className: styles.chartPoint,
      "aria-label": `${point.label}${series ? `, ${series}` : ""}`,
      onClick: (event: ReactMouseEvent<SVGElement>) => { event.stopPropagation(); onPoint(point.label, series); },
      onKeyDown: (event: ReactKeyboardEvent<SVGElement>) => { if (event.key === "Enter" || event.key === " ") { event.preventDefault(); event.stopPropagation(); onPoint(point.label, series); } },
    } : {}),
  });
  if (!points.length) return <p>Tidak ada data sesuai filter.</p>;
  if (chart.maintenanceEstimates && chart.type === "bar") return <MaintenanceEstimateChart title={chart.title} categoryLabel={chart.group === "Kategori" ? "Pekerjaan pemeliharaan" : chart.groupLabel || chart.group} points={points} onPoint={onPoint} selection={selection} />;
  if (chart.requestOutcomes && chart.type === "bar") return <RequestOutcomeChart title={chart.title} categoryLabel={chart.groupLabel || chart.group} points={points} overlapping={chart.overlapping} onPoint={onPoint} selection={selection} />;
  if (chart.type === "likert") return <SurveyScoreChart scores={chart.scores ?? []} onPoint={onPoint} />;
  if (["pie", "line", "grouped-column", "bullet", "dot", "heatmap"].includes(chart.type) || chart.type === "column" && points.some(point => point.missing)) return <MrbVisual onPoint={onPoint} selection={selection} exactCurrencyLabels={chart.exactCurrencyLabels} plot={{ id: "drilldown", title: chart.title, note: "Observasi sumber sesuai filter. Nilai kosong bukan nol.", unit: chart.currency ? "IDR" : chart.percentage ? "% target" : chart.valueLabel, type: chart.type, categoryLabel: chart.groupLabel || chart.group, pointColors: points.map(p => p.color), categories: points.map(p => p.label), series: chart.series?.map(s => ({ ...s, values: s.values.map((v, i) => s.missing?.[i] ? null : v) })) ?? [{ label: chart.valueLabel, color: "056992", values: points.map(p => p.missing ? null : p.value) }] }} />;
  if (chart.type === "grouped-bar") {
    const series = chart.series ?? [];
    const seriesMax = Math.max(1, ...series.flatMap(item => item.values));
    return <div className={styles.horizontalBars} style={barValueStyle} role="group" aria-label={chart.title}>
      {points.map((point, index) => <div className={styles.barGroup} key={point.label}><strong>{point.label}</strong>{series.map(item => {
        const missing = item.missing?.[index] || !Number.isFinite(item.values[index]);
        return <HorizontalBar key={item.label} label={item.label} category={point.label} series={item.label} value={missing ? "–" : value(item.values[index])} width={missing ? 0 : item.values[index] / seriesMax * 100} color={`#${item.color}`} onPoint={!point.remainder && !missing ? onPoint : undefined} selection={selection} />;
      })}</div>)}
    </div>;
  }
  if (chart.type === "stacked-column") {
    const series = chart.series ?? [];
    const width = 850 / points.length;
    const legendY = 310 + Math.max(...points.map(p => chartLabelLines(p.label, width - 10, 12).length)) * 18;
    return <svg className={styles.diagramSvg} viewBox={`0 0 960 ${legendY + Math.ceil(series.length / 4) * 60}`} role="img" aria-label={chart.title}>
      {[0, 1, 2, 3, 4].map(tick => <g key={tick}><line x1="70" x2="935" y1={270 - tick * 55} y2={270 - tick * 55} stroke="#e3edf4"/><text x="60" y={274 - tick * 55} textAnchor="end" fontSize="12" fill="#173d52">{count(max * tick / 4)}</text></g>)}
      {points.map((point, index) => <g key={point.label}>{series.map((item, seriesIndex) => {
        const below = series.slice(0, seriesIndex).reduce((sum, previous) => sum + previous.values[index], 0);
        const height = item.values[index] / max * 220;
        return <rect key={item.label} {...interactive(point, item.label)} x={75 + index * width + width * .18} y={270 - (below + item.values[index]) / max * 220} width={width * .64} height={height} fill={`#${item.color}`}><title>{`${point.label} · ${item.label}: ${value(item.values[index])}`}</title></rect>;
      })}<text x={75 + index * width + width / 2} y={260 - point.value / max * 220} textAnchor="middle" fontSize="12" fill="#173d52">{point.value ? count(point.value) : ""}</text><ChartLabel label={point.label} maxWidth={width - 10} x={75 + index * width + width / 2} y={296} fontSize={12} textAnchor="middle" fill="#173d52" /></g>)}
      {series.map((item, index) => <g key={item.label} transform={`translate(${65 + index % 4 * 225} ${legendY + Math.floor(index / 4) * 60})`}><circle cx="5" cy="-4" r="6" fill={`#${item.color}`} /><ChartLabel label={item.label} maxWidth={190} x={20} y={0} maxLines={3} fill="#173d52" /></g>)}
    </svg>;
  }
  if (chart.type === "progress" || chart.type === "target") {
    const series = chart.series ?? [];
    const totals = series.map(item => item.values.reduce((sum, number) => sum + number, 0));
    const total = totals.reduce((sum, number) => sum + number, 0);
    const legendY = 100 + points.length * 36;
    return <svg className={styles.diagramSvg} viewBox={`0 0 960 ${legendY + 50}`} role="img" aria-label={chart.title}>
      <text x="25" y="37" fontSize="28" fontWeight="700" fill="#173d52">{count(totals[0] ?? 0)} <tspan fontSize="17" fontWeight="400">dari {count(total)} {chart.recordUnit || "sertifikat"}</tspan></text>
      {points.map((point, index) => <g key={point.label} transform={`translate(0 ${75 + index * 36})`}><text x="185" y="19" textAnchor="end" fontSize="14" fill="#173d52">{point.label}</text>{series.map((item, seriesIndex) => {
        const below = series.slice(0, seriesIndex).reduce((sum, previous) => sum + previous.values[index], 0);
        return <rect key={item.label} {...interactive(point, item.label)} x={205 + below / Math.max(point.value, 1) * 620} y="0" width={item.values[index] / Math.max(point.value, 1) * 620} height="25" fill={`#${item.color}`}><title>{`${point.label} · ${item.label}: ${count(item.values[index])}`}</title></rect>;
      })}<text x="945" y="19" textAnchor="end" fontSize="14" fontWeight="600" fill="#173d52">{count((series[0]?.values[index] ?? 0) / Math.max(point.value, 1) * 100)}%</text></g>)}
      {series.map((item, index) => <g key={item.label} transform={`translate(${25 + index * 310} ${legendY + 12})`}><circle cx="5" cy="-5" r="6" fill={`#${item.color}`}/><text x="20" fontSize="14" fill="#173d52">{item.label}: {count(totals[index])}</text></g>)}
    </svg>;
  }
  if (chart.type === "map") return <svg className={styles.diagramSvg} viewBox={`0 0 ${MAP_WIDTH} ${MAP_HEIGHT + Math.ceil(points.length / 3) * 28 + 34}`} role="img" aria-label={chart.title}>
    <svg x="0" y="0" width={MAP_WIDTH} height={MAP_HEIGHT} viewBox={`0 0 ${MAP_WIDTH} ${MAP_HEIGHT}`} overflow="hidden">
    <rect width={MAP_WIDTH} height={MAP_HEIGHT} fill="#bcbcbc"/>
    <g fill="#efefef" stroke="#d5d5d5" strokeWidth=".7">{NEIGHBOR_PATHS.map(country => <path key={country.name} d={country.d}/>)}</g>
    <g fill="#f7f7f7" stroke="#d4d4d4" strokeWidth=".85">{INDONESIA_PROVINCE_PATHS.map(province => <path key={province.name} d={province.d}/>)}</g>
    {points.map(point => { const position = PROVINCE_COORDS[point.label]; return position ? <circle key={point.label} {...interactive(point)} cx={position.x} cy={position.y} r={4 + Math.sqrt(point.value / max) * 22} fill="#168bd2" fillOpacity=".45" stroke="#087abd" strokeWidth="1.5"><title>{`${point.label}: ${value(point.value)}`}</title></circle> : null; })}
    </svg>
    {points.map((point, index) => <g key={point.label} {...interactive(point)} transform={`translate(${(index % 3) * MAP_WIDTH / 3 + 10} ${MAP_HEIGHT + 30 + Math.floor(index / 3) * 28})`}><circle cx="5" cy="-5" r="4" fill="#168bd2"/><text x="18" y="0" fontSize="13" fill="#173d52">{point.label}</text><text x={MAP_WIDTH / 3 - 27} y="0" fontSize="13" fontWeight="600" textAnchor="end" fill="#173d52">{value(point.value)}</text></g>)}
  </svg>;
  if (chart.type === "stacked-bar") {
    const series = chart.series ?? [];
    const rowHeight = Math.max(42, ...points.map(p => chartLabelLines(p.label, 160, 15, 3).length * 18 + 10));
    const legendY = points.length * rowHeight + 45;
    return <svg className={styles.diagramSvg} viewBox={`0 0 960 ${legendY + Math.ceil(series.length / 3) * 58}`} role="img" aria-label={chart.title}>
      {[0, 1, 2, 3, 4, 5].map(tick => <line key={tick} x1={190 + tick * 138} x2={190 + tick * 138} y1="0" y2={points.length * rowHeight} stroke="#e3edf4" />)}
      {points.map((point, index) => <g key={point.label} transform={`translate(0 ${index * rowHeight + 8})`}>
        <ChartLabel label={point.label} maxWidth={160} x={165} y={20} centerY maxLines={3} fontSize={15} textAnchor="end" fill="#173d52" />
        {series.map((item, seriesIndex) => {
          const offset = series.slice(0, seriesIndex).reduce((sum, previous) => sum + previous.values[index], 0);
          return <rect key={item.label} {...interactive(point, item.label)} x={190 + offset / max * 690} y="0" width={item.values[index] / max * 690} height="27" fill={`#${item.color}`}><title>{`${point.label} · ${item.label}: ${value(item.values[index])}`}</title></rect>;
        })}
        <text x="950" y="20" textAnchor="end" fontSize="15" fontWeight="600" fill="#173d52">{value(point.value)}</text>
      </g>)}
      {series.map((item, index) => <g key={item.label} transform={`translate(${35 + index % 3 * 300} ${legendY + Math.floor(index / 3) * 58})`}><circle cx="7" cy="-5" r="7" fill={`#${item.color}`} /><ChartLabel label={item.label} maxWidth={260} x={24} y={0} maxLines={3} fontSize={14} fill="#173d52" /></g>)}
    </svg>;
  }
  if (chart.type === "summary-table") {
    const total = points.reduce((sum, point) => sum + point.value, 0);
    return <svg className={styles.diagramSvg} viewBox={`0 0 960 ${points.length * 40 + 185}`} role="img" aria-label={chart.title}>
      <rect x="1" y="1" width="958" height="106" rx="12" fill="#ffffff" stroke="#bdd0df" />
      <text x="480" y="32" textAnchor="middle" fontSize="15" fill="#173d52">Total tagihan bertanggal bayar ({count(chart.recordCount ?? 0)} tagihan)</text>
      <text x="480" y="77" textAnchor="middle" fontSize="40" fontWeight="700" fill="#0f1f32">{money(total)}</text>
      <g fontSize="15" fontWeight="600" fill="#173d52"><text x="12" y="150">Sublingkup</text><text x="585" y="150" textAnchor="end">Porsi</text><text x="947" y="150" textAnchor="end">Nilai PNBP</text></g>
      <line x1="0" x2="960" y1="122" y2="122" stroke="#cbdfea" />
      {points.map((point, index) => {
        const ratio = point.value / max;
        return <g key={point.label} {...interactive(point)} transform={`translate(0 ${165 + index * 40})`}>
          <rect x="445" width="155" height="39" fill={`rgba(224,145,50,${.07 + ratio * .31})`} />
          <rect x="600" width="360" height="39" fill={`rgba(17,156,217,${.1 + ratio * .78})`} />
          <line x1="0" x2="960" y1="0" y2="0" stroke="#e3edf4" />
          <text x="12" y="25" fontSize="15" fill="#173d52">{point.label}</text>
          <text x="585" y="25" textAnchor="end" fontSize="15" fontWeight="600" fill="#173d52">{count(total ? point.value / total * 100 : 0)}%</text>
          <text x="947" y="25" textAnchor="end" fontSize="15" fontWeight="600" fill={ratio > .62 ? "#ffffff" : "#0f1f32"}>{money(point.value)}</text>
        </g>;
      })}
    </svg>;
  }
  if (chart.type === "doughnut") {
    const total = points.reduce((sum, point) => sum + point.value, 0);
    const rowHeight = Math.max(32, ...points.map(p => chartLabelLines(p.label, 330, 15, 2).length * 18 + 10));
    return <svg className={styles.diagramSvg} viewBox={`0 0 960 ${Math.max(400, points.length * rowHeight + 105)}`} role="img" aria-label={chart.title}>
      <g transform="translate(210 200) rotate(-90)">{points.map((point, index) => {
        const circumference = 2 * Math.PI * 100;
        const length = total ? point.value / total * circumference : 0;
        const offset = total ? points.slice(0, index).reduce((sum, previous) => sum + previous.value, 0) / total * circumference : 0;
        return <circle key={point.label} {...interactive(point)} r="100" fill="none" stroke={pointColor(point, index)} strokeWidth="90" strokeDasharray={`${length} ${circumference - length}`} strokeDashoffset={-offset}><title>{`${point.label}: ${value(point.value)}`}</title></circle>;
      })}</g>
      {points.map((point, index) => {
        if (!total || point.value / total < .065) return null;
        const previous = points.slice(0, index).reduce((sum, item) => sum + item.value, 0);
        const angle = (previous + point.value / 2) / total * Math.PI * 2 - Math.PI / 2;
        const color = pointColor(point, index).toLowerCase();
        return <text key={point.label} x={210 + Math.cos(angle) * 100} y={200 + Math.sin(angle) * 100} dy=".35em" textAnchor="middle" fontSize="15" fontWeight="600" fill={["#056992", "#4f86a6", "#c43d3d", "#c86a3b", "#b77916", "#547d70", "#7273a5"].includes(color) ? "#ffffff" : "#173d52"}>{count(point.value / total * 100)}%</text>;
      })}
      {points.map((point, index) => <g key={point.label} {...interactive(point)} transform={`translate(420 ${70 + index * rowHeight})`}><rect width="12" height="12" rx="3" fill={pointColor(point, index)}/><ChartLabel label={point.label} maxWidth={330} x={24} y={11} maxLines={2} fontSize={15} fill="#173d52" /><text x="525" y="11" textAnchor="end" fontSize="15" fontWeight="600" fill="#173d52">{value(point.value)}</text></g>)}
      <text x="420" y={100 + points.length * rowHeight} fontSize="15" fontWeight="600" fill="#173d52">Total: {value(total)}</text>
    </svg>;
  }
  if (chart.type === "column") {
    const width = 850 / points.length;
    const labelHeight = Math.max(...points.map(p => chartLabelLines(p.label, width - 10, 13).length)) * 18;
    return <svg className={styles.diagramSvg} viewBox={`0 0 960 ${310 + labelHeight}`} role="img" aria-label={chart.title}>
      {[0, 1, 2, 3, 4].map(tick => <g key={tick}><line x1="70" x2="935" y1={270 - tick * 55} y2={270 - tick * 55} stroke="#e3edf4"/><text x="60" y={274 - tick * 55} textAnchor="end" fontSize="12" fill="#6c8292">{chart.currency ? `${count(max * tick / 4 / 1e6)} jt` : count(max * tick / 4)}</text></g>)}
      {points.map((point, index) => { const height = point.value / max * 220; const x = 75 + index * width; return <g key={point.label} {...interactive(point)}><rect x={x + width * .18} y={270 - height} width={width * .64} height={height} rx="3" fill={point.color ? `#${point.color}` : "#056992"}><title>{`${point.label}: ${value(point.value)}`}</title></rect><text x={x + width / 2} y={260 - height} textAnchor="middle" fontSize="12" fill="#173d52">{point.value ? (chart.currency ? `${count(point.value / 1e6)} jt` : count(point.value)) : ""}</text><ChartLabel label={point.label} maxWidth={width - 10} x={x + width / 2} y={296} textAnchor="middle" fill="#173d52" /></g>; })}
    </svg>;
  }
  return <div className={styles.horizontalBars} style={barValueStyle} role="group" aria-label={chart.title}>
    {points.map(point => <HorizontalBar key={point.label} label={point.label} category={point.label} value={point.missing ? "–" : value(point.value)} width={point.missing ? 0 : point.value / max * 100} color={point.color ? `#${point.color}` : point.remainder ? "#7da0b6" : "#056992"} onPoint={!point.remainder && !point.missing ? onPoint : undefined} selection={selection} />)}
  </div>;
}

function HorizontalBar({ label, category, series, value, width, color, onPoint, selection }: { label: string; category: string; series?: string; value: string; width: number; color: string; onPoint?: (category: string, series?: string) => void; selection?: ChartSelection | null }) {
  const content = <><span className={styles.barLabel}>{label}</span><span className={styles.barTrack} aria-hidden="true"><i style={{ width: `${Math.max(0, Math.min(100, width))}%`, background: color }} /></span><strong className={styles.barValue}>{value}</strong></>;
  const state = { "data-chart-category": category, "data-chart-series": series, "data-selected": selection ? selection.category === category && (!selection.series || !series || selection.series === series) : undefined };
  return onPoint ? <button type="button" className={styles.horizontalBar} {...state} aria-label={`${category}${series ? `, ${series}` : ""}: ${value}`} onClick={event => { event.stopPropagation(); onPoint(category, series); }}>{content}</button> : <div className={styles.horizontalBar} {...state}>{content}</div>;
}

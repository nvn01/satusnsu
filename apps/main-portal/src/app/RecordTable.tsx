"use client";

import { useCallback, useEffect, useId, useRef, useState, type CSSProperties, type RefObject, type KeyboardEvent as ReactKeyboardEvent, type MouseEvent as ReactMouseEvent } from "react";
import { flushSync } from "react-dom";
import { CalendarCheck, CalendarDays, ChevronDown, ChevronLeft, ChevronRight, ChevronUp, ChevronsLeft, ChevronsRight, Coins, Download, FileCheck, FileSpreadsheet, FileText, ImageDown, ListChecks, ListOrdered, LoaderCircle, RotateCcw, Users, X } from "lucide-react";
import { DayPicker, useNavigation, type CaptionProps } from "react-day-picker";
import { format } from "date-fns";
import { id as indonesian } from "date-fns/locale";
import styles from "./record-table.module.css";
import TableFilters, { type Facet, type NumericFilter, type FilterValues, type BoundsValues } from "./TableFilters";
import { INDONESIA_PROVINCE_PATHS, MAP_WIDTH, MAP_HEIGHT, NEIGHBOR_PATHS, PROVINCE_COORDS } from "./indonesiaMapTemplate";
import MrbVisual from "./MrbVisual";
import MaintenanceEstimateChart from "./MaintenanceEstimateChart";
import RequestOutcomeChart from "./RequestOutcomeChart";
import type { RequestOutcomeContext } from "../lib/request-outcomes";
import RecordDrawer, { type RecordRow } from "./RecordDrawer";
import ChartShapeSelect from "./ChartShapeSelect";
import ServiceStandardChart from "./ServiceStandardChart";
import TargetProgress from "./TargetProgress";
import SurveyScoreChart, { type QuestionScore } from "./SurveyScoreChart";
import { apiFetch } from "../lib/portal-api";
import ChartLabel, { chartLabelLines } from "./ChartLabel";
import { analysisPeriodTitle, type AnalysisPeriodData } from "../lib/analysis-period";
import { chartPointSelection } from "../lib/chart-selection";
import { completeRecordDetails, recordTableColumns, type RecordTableColumn } from "../lib/record-table-layout";
import type { PostponementPersonCount, PostponementReview } from "../lib/postponement-types";
import { serviceStandardDate } from "../lib/service-standards";

type Column = RecordTableColumn;
type Row = RecordRow;
type Point = { label: string; value: number; remainder?: boolean; color?: string; missing?: boolean; attention?: string };
export type Chart = { title: string; group: string; groupLabel: string; valueLabel: string; type: string; currency: boolean; points: Point[]; series?: { label: string; color: string; values: number[]; missing?: boolean[] }[]; seriesGroup?: string; recordCount?: number; recordUnit?: string; percentage?: boolean; scores?: QuestionScore[]; exactCurrencyLabels?: boolean; maintenanceEstimates?: boolean; requestOutcomes?: boolean; overlapping?: boolean };
type ChartSelection = { category: string; series?: string };
type TableData = {
  title: string; dateLabel: string; columns: Column[]; records: Row[];
  total: number; sourceTotal: number; page: number; pageSize: number; undated: number;
  metrics: { label: string; value: number; unit?: string }[];
  chart: Chart;
  nativeChartType?: string;
  presentations?: { value: string; label: string }[];
  facets: Facet[];
  numericFilters: NumericFilter[];
  sourceLabel?: string; grainNote?: string;
  period?: AnalysisPeriodData;
  outcomeContext?: RequestOutcomeContext;
  postponementExecutors?: PostponementPersonCount[];
  postponementReview?: PostponementReview;
};
type Range = { from: string; to: string };
type Selection = { all: boolean; ids: Set<string> };
type ExportScope = "all" | "selected";
const count = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });
const money = (value: number) => `Rp ${value.toLocaleString("id-ID", { maximumFractionDigits: 0 })}`;
const dateLabel = (value: string) => value ? serviceStandardDate(value) : "";
const dayKey = (day: Date) => `${day.getFullYear()}-${String(day.getMonth() + 1).padStart(2, "0")}-${String(day.getDate()).padStart(2, "0")}`;
const rangeLabel = (range: Range) => range.from && range.to ? `${dateLabel(range.from)} – ${dateLabel(range.to)}` : range.from ? `mulai ${dateLabel(range.from)}` : range.to ? `sampai ${dateLabel(range.to)}` : "semua tanggal";
const formatCell = (value: string | number | null, column: Column) => {
  if (value === null || value === "") return "–";
  if (column.type === "currency") return money(Number(value));
  if (column.type === "number") return count(Number(value));
  if (column.type === "date") return dateLabel(String(value));
  return String(value);
};

function CalendarCaption({ id, displayMonth }: CaptionProps) {
  const { goToMonth, previousMonth, nextMonth } = useNavigation();
  return <div className={styles.monthCaption}>
    <button type="button" className={styles.monthNavigationButton} disabled={!previousMonth} aria-label="Bulan sebelumnya" onClick={() => previousMonth && goToMonth(previousMonth)}><ChevronLeft size={16} aria-hidden="true" /></button>
    <span id={id} className={styles.monthName}>{format(displayMonth, "MMMM yyyy", { locale: indonesian })}</span>
    <div className={styles.monthSelectors}>
      <select aria-label="Bulan" value={displayMonth.getMonth()} onChange={event => goToMonth(new Date(displayMonth.getFullYear(), Number(event.target.value), 1))}>{Array.from({ length: 12 }, (_, month) => <option key={month} value={month}>{format(new Date(2026, month, 1), "MMMM", { locale: indonesian })}</option>)}</select>
      <input key={displayMonth.getFullYear()} type="number" aria-label="Tahun" min={1000} max={9999} defaultValue={displayMonth.getFullYear()} onChange={event => { const year = Number(event.target.value); if (year >= 1000 && year <= 9999) goToMonth(new Date(year, displayMonth.getMonth(), 1)); }} onBlur={event => { event.target.value = String(displayMonth.getFullYear()); }} onKeyDown={event => { if (event.key === "Enter") { event.preventDefault(); event.currentTarget.blur(); } }} />
    </div>
    <button type="button" className={styles.monthNavigationButton} disabled={!nextMonth} aria-label="Bulan berikutnya" onClick={() => nextMonth && goToMonth(nextMonth)}><ChevronRight size={16} aria-hidden="true" /></button>
  </div>;
}

function DateRangePicker({ value, label, disabled, onApply }: { value: Range; label: string; disabled: boolean; onApply: (range: Range) => void }) {
  const [open, setOpen] = useState<"from" | "to" | null>(null);
  const selectedValue = open ? value[open] : "";
  const selected = selectedValue ? new Date(`${selectedValue}T12:00:00`) : undefined;
  const opposite = open === "from" ? value.to : value.from;
  const oppositeDate = opposite ? new Date(`${opposite}T12:00:00`) : undefined;
  const fieldLabel = open === "from" ? "Tanggal Mulai" : "Tanggal Akhir";
  const root = useRef<HTMLDivElement>(null);
  const startButton = useRef<HTMLButtonElement>(null);
  const endButton = useRef<HTMLButtonElement>(null);
  const id = useId();
  function close(restoreFocus = false) {
    if (restoreFocus) (open === "from" ? startButton : endButton).current?.focus();
    setOpen(null);
  }
  useEffect(() => {
    if (!open) return;
    const outside = (event: PointerEvent) => { if (!root.current?.contains(event.target as Node)) setOpen(null); };
    const escape = (event: KeyboardEvent) => { if (event.key === "Escape") { event.stopPropagation(); (open === "from" ? startButton : endButton).current?.focus(); setOpen(null); } };
    document.addEventListener("pointerdown", outside);
    root.current?.addEventListener("keydown", escape);
    const node = root.current;
    return () => { document.removeEventListener("pointerdown", outside); node?.removeEventListener("keydown", escape); };
  }, [open]);
  return <div className={styles.datePicker} ref={root}>
    {(["from", "to"] as const).map(field => <button key={field} ref={field === "from" ? startButton : endButton} type="button" className={styles.controlButton} disabled={disabled} aria-label={`${field === "from" ? "Tanggal Mulai" : "Tanggal Akhir"}${value[field] ? `: ${format(new Date(`${value[field]}T12:00:00`), "dd/MM/yyyy")}` : ""}`} aria-haspopup="dialog" aria-expanded={open === field} aria-controls={open === field ? id : undefined} onClick={() => setOpen(open === field ? null : field)}>
      <CalendarDays aria-hidden="true" />
      {field === "from" ? "Tanggal Mulai" : "Tanggal Akhir"}{value[field] ? `: ${format(new Date(`${value[field]}T12:00:00`), "dd/MM/yyyy")}` : ""}
    </button>)}
    {open && <div className={`${styles.calendarPopover} ${open === "to" ? styles.endCalendar : ""}`} id={id} role="dialog" aria-label={`Pilih ${fieldLabel.toLowerCase()}`}>
      <p className={styles.calendarHint}>{fieldLabel} · {label}</p>
      <DayPicker key={open} initialFocus mode="single" required fromYear={1000} toYear={9999} defaultMonth={selected ?? oppositeDate} selected={selected}
        disabled={oppositeDate ? open === "from" ? { after: oppositeDate } : { before: oppositeDate } : undefined}
        onSelect={next => { if (next && open) { onApply({ ...value, [open]: dayKey(next) }); close(true); } }}
        showOutsideDays weekStartsOn={0} locale={indonesian}
        components={{ Caption: CalendarCaption }}
        classNames={{ root: styles.calendar, months: styles.months, month: styles.month, caption: styles.monthCaption,
          table: styles.calendarTable, head_row: styles.week, head_cell: styles.weekday, row: styles.week, cell: styles.dayCell, day: styles.day,
          day_selected: styles.selectedDay, day_outside: styles.outsideDay, day_disabled: styles.disabledDay, day_today: styles.today, day_hidden: styles.hiddenDay }} />
      <div className={styles.calendarFooter}>
        {opposite && <p className={styles.calendarHint}>{open === "from" ? `Paling akhir ${dateLabel(opposite)}` : `Paling awal ${dateLabel(opposite)}`}</p>}
        <div className={styles.calendarActions}>{selected && <button type="button" onClick={() => { if (open) onApply({ ...value, [open]: "" }); close(true); }}>Hapus tanggal</button>}<button type="button" className={styles.primaryButton} onClick={() => close(true)}>Tutup</button></div>
      </div>
    </div>}
  </div>;
}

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

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a"); anchor.href = url; anchor.download = filename;
  document.body.appendChild(anchor); anchor.click(); anchor.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function ExportDiagram({ data, note, caption, chartRef }: { data: TableData; note: string; caption: string; chartRef: RefObject<HTMLDivElement | null> }) {
  const chart = { ...data.chart, title: analysisPeriodTitle(data.chart.title, data.period) };
  const review = data.postponementReview;
  const context = chart.group === "Pelaksana individu" ? `${review ? `${count(review.sharedEvents)} kejadian bersama; ${count(review.personEventPairs)} pasangan kejadian–pelaksana. ` : ""}Satu kejadian dihitung sekali per ID pelaksana; jumlah antarbatang tidak aditif.` : chart.group === "Indikasi tahap saat pengunduran" ? "Indikasi dari interval ketat dua milestone bertetangga pada snapshot. Tanggal sama, kosong/tidak urut dan rentang sebelum lab tetap belum pasti; bukan status telat resmi." : "";
  return <div className={styles.exportCanvas} aria-hidden="true" inert><div className={styles.diagram} ref={chartRef}><header><span>SATU SNSU · {count(data.total)} {caption}</span><h3>{chart.title}</h3><p>{note}{context && <> {context}</>}</p></header><Diagram chart={chart}/>{data.chart.points.some(point => point.remainder) && <small>{data.chart.points.filter(point => !point.remainder).length} kelompok terbesar; kelompok lain digabung. Sheet Data tetap memuat semua baris yang diekspor.</small>}</div></div>;
}

function blobBase64(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result).split(",")[1]);
    reader.onerror = () => reject(new Error("Gambar peta belum berhasil dibuat."));
    reader.readAsDataURL(blob);
  });
}

export default function RecordTable({ source, initialGroup, initialSelection, explorable = false, onPeriodChange, onOutcomeContextChange }: { source: Record<string, string | number>; description: string; badge?: string; initialGroup?: string; initialSelection?: { search: string; filters: FilterValues; bounds: BoundsValues; range: Range; executorName?: string; executorId?: string; stage?: string; eventSort?: string }; explorable?: boolean; onPeriodChange?: (period?: AnalysisPeriodData) => void; onOutcomeContextChange?: (context?: RequestOutcomeContext) => void }) {
  const baseQuery = new URLSearchParams(Object.entries(source).filter(([key]) => key !== "filters").map(([key, value]) => [key, String(value)])).toString();
  const [search, setSearch] = useState(initialSelection?.search ?? "");
  const [executorName, setExecutorName] = useState(initialSelection?.executorName ?? "");
  const [executorId, setExecutorId] = useState(initialSelection?.executorId ?? "");
  const [stage, setStage] = useState(initialSelection?.stage ?? "");
  const [filters, setFilters] = useState<FilterValues>(() => initialSelection?.filters ?? (typeof source.filters === "string" ? JSON.parse(source.filters) as FilterValues : {}));
  const [bounds, setBounds] = useState<BoundsValues>(initialSelection?.bounds ?? {});
  const [range, setRange] = useState<Range>(initialSelection?.range ?? { from: "", to: "" });
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const group = initialGroup ?? "";
  const [data, setData] = useState<TableData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [expanded, setExpanded] = useState<string | null>(null);
  const [chartSelection, setChartSelection] = useState<ChartSelection | null>(null);
  const [chartContext, setChartContext] = useState<Chart | null>(null);
  const [presentation, setPresentation] = useState("");
  const hasChartSelection = chartSelection !== null;
  const closeRow = useCallback(() => setExpanded(null), [setExpanded]);
  const [exportOpen, setExportOpen] = useState<ExportScope | null>(null);
  const [selection, setSelection] = useState<Selection>({ all: false, ids: new Set() });
  const [capture, setCapture] = useState<{ data: TableData; scope: ExportScope } | null>(null);
  const [busy, setBusy] = useState("");
  const captureRef = useRef<HTMLDivElement>(null);
  const tableRef = useRef<HTMLDivElement>(null);
  const [tableWidth, setTableWidth] = useState(0);
  const selectAllRef = useRef<HTMLInputElement>(null);
  const allExportRef = useRef<HTMLDivElement>(null);
  const selectedExportRef = useRef<HTMLDivElement>(null);
  const searchId = useId();
  const selectionNoteId = useId();
  const chartTitleId = useId();
  const lastRequestedSearch = useRef("");
  const query = new URLSearchParams(baseQuery);
  query.set("q", search.trim()); query.set("page", String(page)); query.set("pageSize", String(pageSize));
  if (executorName) query.set("executorName", executorName);
  if (executorId) query.set("executorId", executorId);
  if (stage) query.set("stage", stage);
  if (initialSelection?.eventSort) query.set("eventSort", initialSelection.eventSort);
  if (range.from) query.set("from", range.from);
  if (range.to) query.set("to", range.to);
  if (Object.keys(filters).length) query.set("filters", JSON.stringify(filters));
  if (Object.keys(bounds).length) query.set("bounds", JSON.stringify(Object.fromEntries(Object.entries(bounds).map(([label, limit]) => [label, { ...(limit.min !== "" ? { min: Number(limit.min) } : {}), ...(limit.max !== "" ? { max: Number(limit.max) } : {}) }]))));
  if (group) query.set("group", group);
  if (presentation) query.set("presentation", presentation);
  if (query.get("chartType") === "map" && group && group !== "Provinsi") query.set("chartType", group === "Bulan" || group === "Triwulan" ? "column" : "bar");
  const queryString = query.toString();
  const hasFilters = !!(search.trim() || executorName || executorId || stage || range.from || range.to || Object.keys(filters).length || Object.keys(bounds).length);
  const selectedCount = selection.all ? Math.max(0, (data?.total ?? 0) - selection.ids.size) : selection.ids.size;
  const allSelected = !!data?.total && selectedCount === data.total;
  const exportCount = selectedCount || (hasFilters ? data?.total ?? 0 : 0);
  useEffect(() => {
    if (!tableRef.current) return;
    const observer = new ResizeObserver(entries => setTableWidth(Math.floor(entries[0].contentRect.width)));
    observer.observe(tableRef.current);
    return () => observer.disconnect();
  }, []);
  useEffect(() => {
    const controller = new AbortController();
    const requestedSearch = new URLSearchParams(queryString).get("q") ?? "";
    const debounceSearch = requestedSearch !== lastRequestedSearch.current;
    lastRequestedSearch.current = requestedSearch;
    const timer = window.setTimeout(() => {
      setLoading(true); setError("");
      apiFetch(`/api/table-view?${queryString}`, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
        .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Tabel belum dapat dimuat."); return body as TableData; })
        .then(body => {
          if (controller.signal.aborted) return;
          setData(body);
          onPeriodChange?.(body.period);
          onOutcomeContextChange?.(body.outcomeContext);
          // Replace comparison context only when the new query has settled.
          if (!hasChartSelection) setChartContext(null);
        })
        .catch(cause => { if (cause.name !== "AbortError") { setData(null); setError(cause.message); } })
        .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    }, debounceSearch ? 250 : 0);
    return () => { window.clearTimeout(timer); controller.abort(); };
  }, [queryString, hasChartSelection, onPeriodChange, onOutcomeContextChange]);
  useEffect(() => {
    if (!exportOpen) return;
    const node = (exportOpen === "all" ? allExportRef : selectedExportRef).current;
    const outside = (event: PointerEvent) => { if (!node?.contains(event.target as Node)) setExportOpen(null); };
    const escape = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.stopPropagation();
        setExportOpen(null);
        node?.querySelector<HTMLButtonElement>(`[data-export="${exportOpen}"]`)?.focus();
      }
    };
    document.addEventListener("pointerdown", outside);
    node?.addEventListener("keydown", escape);
    return () => { document.removeEventListener("pointerdown", outside); node?.removeEventListener("keydown", escape); };
  }, [exportOpen]);
  useEffect(() => {
    if (selectAllRef.current) selectAllRef.current.indeterminate = selectedCount > 0 && !allSelected;
  }, [selectedCount, allSelected]);
  function changed(clearSelection = false, point: ChartSelection | null = null) {
    setPage(1); setExpanded(null); setLoading(true); setExportOpen(null);
    setChartSelection(point);
    if (!point) setChartContext(previous => previous ?? data?.chart ?? null);
    if (clearSelection) setSelection({ all: false, ids: new Set() });
  }
  function resetFilters() {
    setSearch(""); setExecutorName(""); setExecutorId(""); setStage(""); setFilters({}); setBounds({}); setRange({ from: "", to: "" });
    changed(true);
    if (!hasFilters && page === 1) { setChartContext(null); setLoading(false); }
  }
  function applyChartPoint(category: string, series?: string) {
    if (loading || busy || !data) return;
    const next = { ...filters };
    const apply = (label: string | undefined, value: string) => {
      const facet = data.facets.find(item => item.label === label);
      if (!facet) return;
      const missing = ["Tidak tercatat", "Tanpa tanggal", "Belum diisi"].includes(value);
      next[facet.label] = [missing && !facet.options.some(option => option.value === value) && facet.options.some(option => option.value === "") ? "" : value];
    };
    const context = chartContext ?? data.chart;
    const point = chartPointSelection(context, category, series);
    apply(context.group, point.category);
    if (point.series) apply(context.seriesGroup, point.series);
    // Keep the comparison chart and scale while point filters update the table.
    setChartContext(context);
    if (JSON.stringify(next) === JSON.stringify(filters)) {
      setChartSelection(point);
      return;
    }
    setFilters(next);
    changed(true, point);
  }
  function toggleRow(id: string, checked: boolean) {
    setSelection(previous => {
      const ids = new Set(previous.ids);
      if (checked !== previous.all) ids.add(id); else ids.delete(id);
      return { all: previous.all, ids };
    });
  }
  async function exportData(format: "csv" | "xlsx" | "png", scope: ExportScope) {
    setExportOpen(null); setBusy(`${scope}-${format}`); setError("");
    try {
      const exportQuery = new URLSearchParams(queryString);
      exportQuery.set("exportScope", scope === "all" ? "all" : selectedCount ? "selected" : "filtered");
      const payload: { selection?: { mode: "include" | "exclude"; ids: string[] }; chartImage?: string } = {};
      if (scope === "selected" && selectedCount) payload.selection = { mode: selection.all ? "exclude" : "include", ids: [...selection.ids] };
      const request = (): RequestInit => ({ credentials: "same-origin", cache: "no-store", ...(payload.selection || payload.chartImage ? { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(payload) } : {}) });
      if (format === "png" || format === "xlsx" && data?.chart.type === "map") {
        // Render the exact export selection, including a full export while the
        // visible table has filters. The visible page is never the image source.
        const previewResponse = await apiFetch(`/api/table-view?${exportQuery}`, request());
        const preview = await previewResponse.json();
        if (!previewResponse.ok) throw new Error(preview.error ?? "Diagram belum dapat dimuat.");
        const exportPreview = preview as TableData;
        if (source.view === "mrb" && source.metric === "maintenance-estimates") exportPreview.chart = { ...exportPreview.chart, maintenanceEstimates: true, ...(!presentation ? { type: "bar" } : {}) };
        flushSync(() => setCapture({ data: exportPreview, scope }));
        if (!captureRef.current) throw new Error("Gambar diagram belum berhasil dibuat.");
        const { toBlob } = await import("html-to-image");
        const image = await toBlob(captureRef.current, { backgroundColor: "#ffffff", pixelRatio: Math.max(2, 1800 / Math.max(captureRef.current.clientWidth, 1)), skipFonts: true });
        if (!image) throw new Error("Gambar diagram belum berhasil dibuat.");
        if (format === "png") {
          downloadBlob(image, previewResponse.headers.get("x-export-filename") ?? "satu-snsu-diagram.png");
          return;
        }
        payload.chartImage = await blobBase64(image);
      }
      exportQuery.set("format", format);
      const response = await apiFetch(`/api/table-view/export?${exportQuery}`, request());
      if (!response.ok) throw new Error((await response.json()).error ?? "Ekspor belum berhasil.");
      const filename = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? `satusnsu.${format}`;
      downloadBlob(await response.blob(), filename);
    } catch (cause) { setError(cause instanceof Error ? cause.message : "Ekspor belum berhasil."); }
    finally { setBusy(""); setCapture(null); }
  }
  const disabled = loading || !!busy || !data;
  const totalPages = data ? Math.max(1, Math.ceil(data.total / data.pageSize)) : 1;
  const currentPage = data?.page ?? page;
  const selectedRow = data?.records.find(row => row.id === expanded);
  const summaryColumns = data ? recordTableColumns(source, data.columns) : [];
  const columnWeight = summaryColumns.reduce((sum, column) => sum + column.weight, 0);
  const contextChart = chartContext ?? data?.chart;
  const reportedPnbp = source.view === "mrb" && source.metric === "pnbp";
  const maintenanceEstimates = source.view === "mrb" && source.metric === "maintenance-estimates";
  // Match the root comparison without changing API queries or a chosen shape.
  const visibleChart = contextChart ? { ...contextChart, title: analysisPeriodTitle(contextChart.title, data?.period, String(source.year ?? "0")), maintenanceEstimates, exactCurrencyLabels: reportedPnbp, ...(!presentation && maintenanceEstimates ? { type: "bar" } : {}), ...(!presentation && reportedPnbp ? { type: "grouped-column" } : {}), ...(!presentation && source.view === "mrb" && source.metric === "papers" && contextChart.group === "Kategori" ? { type: "heatmap" } : {}) } : undefined;
  function exportControl(scope: ExportScope) {
    return <div className={styles.export} ref={scope === "all" ? allExportRef : selectedExportRef}>
      <button type="button" data-export={scope} className={`${styles.controlButton} ${scope === "selected" ? styles.selectedExport : ""}`} disabled={disabled || (scope === "all" ? !data?.sourceTotal : !exportCount)} aria-haspopup="menu" aria-expanded={exportOpen === scope} title={scope === "all" ? "Ekspor seluruh data tabel, tanpa filter atau centang tambahan" : "Ekspor baris yang dicentang, atau seluruh hasil filter"} onClick={() => setExportOpen(exportOpen === scope ? null : scope)}><Download aria-hidden="true" />{busy.startsWith(`${scope}-`) ? "Mengekspor…" : scope === "all" ? "Export data" : "Ekspor terpilih"}{exportOpen === scope ? <ChevronUp aria-hidden="true" /> : <ChevronDown aria-hidden="true" />}</button>
      {exportOpen === scope && <div className={styles.exportMenu} role="menu" aria-label={scope === "all" ? "Format ekspor seluruh data" : "Format ekspor terpilih"}><button type="button" role="menuitem" onClick={() => exportData("csv", scope)}><FileText size={17} aria-hidden="true" />CSV (.csv)</button><button type="button" role="menuitem" onClick={() => exportData("xlsx", scope)}><FileSpreadsheet size={17} aria-hidden="true" />Excel + diagram (.xlsx)</button><button type="button" role="menuitem" onClick={() => exportData("png", scope)}><ImageDown size={17} aria-hidden="true" />Diagram (.png)</button></div>}
    </div>;
  }
  const serviceStandards = source.view === "services" && source.metric === "service-standards";
  const singleStandardPoint = serviceStandards && !presentation && visibleChart?.type === "bar" && !visibleChart.series?.length && visibleChart.points.length === 1 ? visibleChart.points[0] : undefined;
  const shapeControl = explorable && (data?.presentations?.length ?? 0) > 1 && <ChartShapeSelect value={presentation} options={data?.presentations ?? []} nativeType={maintenanceEstimates ? "bar" : reportedPnbp ? "grouped-column" : data?.nativeChartType ?? data?.chart.type} disabled={disabled} onChange={next => {
      setPresentation(next);
      if (chartSelection) setChartContext(previous => ({ ...(previous ?? data!.chart), type: next || (maintenanceEstimates ? "bar" : data!.nativeChartType || data!.chart.type) }));
      changed(false, chartSelection);
    }} />;
  const chartHeading = visibleChart && <header><span>{singleStandardPoint ? "RINGKASAN HASIL FILTER" : "GRAFIK HASIL FILTER"}</span><h3 id={chartTitleId}>{visibleChart.title}</h3>{loading && <span className={styles.chartUpdating} role="status">Memperbarui…</span>}</header>;
  return <div className={`${styles.tableView} ${serviceStandards ? styles.standardsView : ""}`}>
    <div className={styles.chartToolbar}>
    {!serviceStandards && shapeControl}
    <div className={styles.insights} aria-label="Ringkasan hasil filter">{data?.metrics.map(metric => {
      const MetricIcon = metric.unit === "IDR" ? Coins : /petugas|pelanggan|pemilik/i.test(metric.label) ? Users : /tanggal/i.test(metric.label) ? CalendarCheck : /order/i.test(metric.label) ? ListOrdered : FileCheck;
      return <article key={metric.label} className={metric.unit === "IDR" ? styles.insightCurrency : undefined}><div className={styles.insightLabel}><MetricIcon size={18} aria-hidden="true" /><span>{metric.label}</span></div><strong>{metric.unit === "IDR" ? money(metric.value) : `${count(metric.value)}${metric.unit ? ` ${metric.unit}` : ""}`}</strong></article>;
    })}</div>
    </div>
    {visibleChart && <section className={`${styles.chartPreview} ${singleStandardPoint ? styles.compactStandardChart : ""}`} aria-labelledby={chartTitleId} aria-busy={loading}>
      {serviceStandards ? <div className={styles.standardsChartHeading}>{chartHeading}{shapeControl && <div className={styles.presentationControl}>{shapeControl}</div>}</div> : chartHeading}
      {singleStandardPoint ? <button type="button" className={styles.singleStandardPoint} aria-label={`${singleStandardPoint.label}: ${count(singleStandardPoint.value)} order. Pilih kelompok`} aria-pressed={chartSelection?.category === singleStandardPoint.label} disabled={disabled} onClick={() => applyChartPoint(singleStandardPoint.label)}><span>{singleStandardPoint.label}</span><strong>{count(singleStandardPoint.value)}<small> order</small></strong><ChevronRight size={16} aria-hidden="true" /></button>
        : <div className={styles.chartContent} data-loading={loading} data-scroll={visibleChart.type === "dot" && visibleChart.points.length > 8 ? "true" : undefined}>{serviceStandards && ["column", "doughnut"].includes(visibleChart.type) && !visibleChart.series?.length ? <ServiceStandardChart chart={visibleChart} onPoint={applyChartPoint} selection={chartSelection} /> : <Diagram chart={visibleChart} onPoint={applyChartPoint} selection={chartSelection} />}</div>}
    </section>}
    <div className={styles.toolbar}>
      <label className={styles.search} htmlFor={searchId}><span>Cari di semua kolom dan rincian</span><input id={searchId} type="search" value={search} disabled={!!busy} placeholder={source.view === "mrb" ? "Kategori, laboratorium, judul, status, sumber…" : "Sertifikat, order, bidang, kantor, alat, petugas…"} onChange={event => { setSearch(event.target.value); if (event.target.value.trim() !== search.trim()) changed(true); }}/></label>
      <div className={styles.actions}>
        <TableFilters facets={data?.facets ?? []} numeric={data?.numericFilters ?? []} value={filters} bounds={bounds} disabled={!data || !!busy} onApply={(next, nextBounds) => {
          if (JSON.stringify([next, nextBounds]) === JSON.stringify([filters, bounds])) return;
          setFilters(next); setBounds(nextBounds); changed(true);
        }} />
        <button type="button" className={styles.controlButton} disabled={!data || !!busy || !hasFilters && !chartSelection} onClick={resetFilters}><RotateCcw aria-hidden="true" />Reset filter</button>
        {serviceStandards && exportControl("all")}
        <DateRangePicker value={range} label={data?.dateLabel ?? "Tanggal"} disabled={disabled || source.view === "recap" && ["frequency", "contribution", "customers"].includes(String(source.metric))} onApply={next => {
          if (next.from === range.from && next.to === range.to) return;
          setRange(next); changed(true);
        }} />
        {!serviceStandards && exportControl("all")}
      </div>
    </div>
    {hasFilters && <div className={styles.filterNote}><span>{Object.entries(filters).map(([label, values]) => `${data?.facets.find(facet => facet.label === label)?.displayLabel ?? label}: ${values.map(value => value || "Belum diisi").join(", ")}`).concat(executorName ? [`Nama pelaksana: ${executorName}`] : [], executorId ? [`Pelaksana: ${data?.postponementExecutors?.find(person => person.id === executorId)?.name ?? (executorId === "__unrecorded__" ? "Identitas belum tersedia" : "ID " + executorId)}`] : [], stage ? [`Indikasi tahap: ${data?.records[0]?.postponement?.stage.label ?? stage}`] : [], Object.entries(bounds).map(([label, limit]) => `${label}: ${limit.min === "" ? "tanpa batas" : limit.min} – ${limit.max === "" ? "tanpa batas" : limit.max}`), range.from || range.to ? [`Tanggal: ${rangeLabel(range)}`] : []).join(" · ")}</span></div>}
    {(selectedCount > 0 || hasFilters) && <div className={styles.selectionBar}>
      <div id={selectionNoteId} role="status"><ListChecks size={18} aria-hidden="true" /><span>{loading ? "Menghitung hasil…" : selectedCount ? <><strong>{count(selectedCount)} baris dipilih</strong> untuk ekspor</> : <><strong>{count(data?.total ?? 0)} baris hasil filter</strong> untuk ekspor</>}<small>Termasuk baris di halaman lain</small></span></div>
      <div className={styles.selectionActions}>{exportControl("selected")}{selectedCount > 0 && <button type="button" className={styles.clearSelection} disabled={!!busy} onClick={() => { setSelection({ all: false, ids: new Set() }); setExportOpen(null); }}><X size={15} aria-hidden="true" />Hapus pilihan</button>}</div>
    </div>}
    {error && <p className={styles.error} role="alert">{error}</p>}
    <div ref={tableRef} className={styles.tableShell} aria-busy={loading}>
      <div className={styles.tableContent} data-loading={loading}>
      <div className={styles.tableScroll}>
        <table className={styles.compactTable} role="table" aria-label={data?.title ?? "Data sumber"}>
          <caption className={styles.tableCaption}>Ringkasan data. Buka Rincian untuk seluruh field; ekspor memuat semua kolom.</caption>
          {/* Table-column sizing ignores mixed percentage/pixel calc() in Chromium. */}
          <colgroup><col style={{ width: 42 }} />{summaryColumns.map(column => <col key={column.index} style={{ width: tableWidth ? Math.max(0, tableWidth - 134) * column.weight / columnWeight : undefined }} />)}<col style={{ width: 92 }} /></colgroup>
          <thead role="rowgroup"><tr role="row"><th scope="col" role="columnheader" className={styles.checkboxCell}><input ref={selectAllRef} type="checkbox" className={styles.rowCheckbox} checked={allSelected} disabled={disabled || !data?.total} aria-label={`Pilih semua ${count(data?.total ?? 0)} baris hasil filter`} title="Pilih semua hasil, termasuk halaman lain" aria-describedby={selectedCount > 0 || hasFilters ? selectionNoteId : undefined} onChange={event => { setSelection({ all: event.target.checked, ids: new Set() }); setExportOpen(null); }}/></th>{summaryColumns.map(column => <th key={column.index} scope="col" role="columnheader" data-column-type={column.type}>{column.label}</th>)}<th scope="col" role="columnheader">Aksi</th></tr></thead>
          <tbody role="rowgroup">{data?.records.map(row => <tr role="row" key={row.id} className={`${expanded === row.id ? styles.activeRow : ""} ${(selection.all ? !selection.ids.has(row.id) : selection.ids.has(row.id)) ? styles.selectedRow : ""}`}><td role="cell" data-label="Pilih baris" className={styles.checkboxCell}><input type="checkbox" className={styles.rowCheckbox} checked={selection.all ? !selection.ids.has(row.id) : selection.ids.has(row.id)} disabled={disabled} aria-label={`Pilih baris ${row.cells[0] ?? ""} (${row.sourceTable} ${row.sourceId})`} onChange={event => toggleRow(row.id, event.target.checked)}/></td>{summaryColumns.map((column, position) => {
            const text = formatCell(row.cells[column.index] ?? null, column);
            const lateTags = serviceStandards && column.label === "Tahap terlambat" && text !== "–";
            return <td role="cell" key={column.index} data-label={column.label} data-column-type={column.type}>{lateTags ? <span className={styles.stageTags}>{text.split(";").map(label => <span key={label}>{label.trim()}</span>)}</span> : <span title={text} data-service-outcome={serviceStandards && column.label === "Target akhir" ? text : undefined} className={`${styles.cellText} ${position === 0 ? styles.primaryCell : ""} ${column.status ? styles.statusCell : ""}`}>{text}</span>}{column.secondary !== undefined && <small className={styles.cellSecondary}>{serviceStandards && position === 0 ? "ID " : ""}{formatCell(row.cells[column.secondary] ?? null, data.columns[column.secondary])}</small>}</td>;
          })}<td role="cell" data-label="Aksi"><button type="button" className={styles.rowAction} disabled={loading} aria-label={`Rincian ${row.cells[summaryColumns[0]?.index ?? 0] ?? "data"} (${row.sourceTable} ${row.sourceId})`} aria-haspopup="dialog" aria-expanded={expanded === row.id} aria-controls={expanded === row.id ? `record-${row.id}` : undefined} onClick={() => setExpanded(row.id)}>Rincian <ChevronRight size={16} aria-hidden="true" /></button></td></tr>)}</tbody>
        </table>
        {!loading && data?.total === 0 && <p className={styles.message}>Tidak ada data yang cocok dengan filter ini.</p>}
      </div>
      {loading && <div className={styles.tableLoading} role="status"><span className={styles.loadingBars} aria-hidden="true">{[0, 1, 2, 3, 4].map(bar => <i key={bar} />)}</span><span>Memuat data…</span></div>}
      </div>
      <div className={styles.footer}>
        <label>Baris per halaman<select aria-label="Baris per halaman" value={pageSize} disabled={disabled} onChange={event => { setPageSize(Number(event.target.value)); setPage(1); setExpanded(null); setLoading(true); setExportOpen(null); }}>{[5, 10, 25, 50, 100].map(size => <option key={size} value={size}>{size}</option>)}</select></label>
        <span className={styles.pageCount}>{loading ? <><LoaderCircle className={styles.paginationSpinner} size={15} aria-hidden="true" />Memuat…</> : data ? `${data.total ? count((currentPage - 1) * data.pageSize + 1) : "0"}–${count((currentPage - 1) * data.pageSize + data.records.length)} dari ${count(data.total)}` : "–"}</span>
        <nav aria-label="Halaman tabel">
          <button type="button" disabled={disabled || currentPage === 1} aria-label="Halaman pertama" onClick={() => { setPage(1); setExpanded(null); setLoading(true); }}><ChevronsLeft size={16} aria-hidden="true" /></button>
          <button type="button" disabled={disabled || currentPage === 1} aria-label="Halaman sebelumnya" onClick={() => { setPage(currentPage - 1); setExpanded(null); setLoading(true); }}><ChevronLeft size={16} aria-hidden="true" /></button>
          <span>{currentPage} / {totalPages}</span>
          <button type="button" disabled={disabled || currentPage >= totalPages} aria-label="Halaman berikutnya" onClick={() => { setPage(currentPage + 1); setExpanded(null); setLoading(true); }}><ChevronRight size={16} aria-hidden="true" /></button>
          <button type="button" disabled={disabled || currentPage >= totalPages} aria-label="Halaman terakhir" onClick={() => { setPage(totalPages); setExpanded(null); setLoading(true); }}><ChevronsRight size={16} aria-hidden="true" /></button>
        </nav>
      </div>
    </div>
    {selectedRow && data && <RecordDrawer row={{ ...selectedRow, details: completeRecordDetails(data.columns, selectedRow, formatCell) }} personnelRecord={source.view === "mrb" && source.metric === "positions"} onClose={closeRow} />}
    {/* Downloads render their exact export selection in a separate canvas. */}
    {capture && <ExportDiagram data={capture.data} chartRef={captureRef} caption={capture.scope === "all" ? "BARIS" : "BARIS TERPILIH"} note={(capture.scope === "all" ? capture.data.dateLabel : `${capture.data.dateLabel} · Ekspor terpilih`) + (["deadlines", "delays"].includes(String(source.view)) ? ` · Snapshot SPARTA; cutoff resmi belum tersedia, bukan tahun penuh. ${source.view === "deadlines" ? "Satu baris adalah satu kejadian perubahan target, bukan jumlah alat terlambat." : "Satu baris adalah satu entri alat pada satu permohonan dengan sertifikat terakhir melewati target terakhir."} Selisih memakai hari kalender; aktor dan sebab keterlambatan belum dapat dibuktikan dari snapshot.` : "")}/>}
  </div>;
}

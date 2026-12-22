"use client";

import styles from "./mrb-performance.module.css";
import { useEffect, useRef, useState, type KeyboardEvent as ReactKeyboardEvent } from "react";
import ChartLabel from "./ChartLabel";
import { lineAxis, lineSegments, lineValueLabelIndices } from "../lib/time-series";

export type MrbPlot = { id: string; showMissing?: boolean; maxColumnWidth?: number; title: string; type: string; note: string; unit: string; sourceLabel?: string; grainNote?: string; categoryLabel?: string; pointColors?: (string | undefined)[]; categories: string[]; series: { label: string; color: string; values: (number | null)[] }[] };
const number = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });
const amount = (value: number) => `Rp ${new Intl.NumberFormat("id-ID", { notation: "compact", maximumFractionDigits: 1 }).format(value)}`;
const shortLabels: Record<string, string> = { "Akustik dan Vibrasi": "Akustik Vibrasi", "Direktur MRB": "Direktur", "Radiasi Pengion": "Radiasi", "Metrolog Ahli Pertama": "Metrolog Pertama", "Metrolog Ahli Madya": "Metrolog Madya", "Metrolog Ahli Muda": "Metrolog Muda", "Metrolog Ahli Utama": "Metrolog Utama", "Penelaah Ketetelusuran Standar Pengukuran": "Penelaah Standar", "JANUARI": "Jan", "FEBRUARI": "Feb", "MARET": "Mar", "APRIL": "Apr", "MEI": "Mei", "JUNI": "Jun", "JULI": "Jul", "AGUSTUS": "Agu", "SEPTEMBER": "Sep", "OKTOBER": "Okt", "NOVEMBER": "Nov", "DESEMBER": "Des" };
const monthNames = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
const short = (label: string) => /^20\d{2}-(0[1-9]|1[0-2])$/.test(label) ? monthNames[Number(label.slice(-2)) - 1] : shortLabels[label] ?? label;
const lines = (label: string, limit: number) => {
  const result: string[] = [];
  for (const word of short(label).split(" ")) {
    const last = result.length - 1;
    if (last >= 0 && `${result[last]} ${word}`.length <= limit) result[last] += ` ${word}`;
    else result.push(word);
  }
  return result.length > 3 ? [...result.slice(0, 2), `${result[2]}…`] : result;
};

export default function MrbVisual({ plot, onPoint, compact = false, overview = false, widePreview = false, dashboardPreview = false, exactCurrencyLabels = false, selection }: { plot: MrbPlot; onPoint?: (category: string, series?: string) => void; compact?: boolean; overview?: boolean; widePreview?: boolean; dashboardPreview?: boolean; exactCurrencyLabels?: boolean; selection?: { category: string; series?: string } | null }) {
  const exactAmounts = plot.unit === "IDR" && plot.type === "grouped-column" && (exactCurrencyLabels || plot.id === "pnbp");
  const fitColumns = overview && !compact && plot.maxColumnWidth !== undefined;
  const singleAmount = exactAmounts && plot.categories.length === 1;
  const plotContainer = useRef<HTMLDivElement>(null);
  const [plotWidth, setPlotWidth] = useState<number>();
  useEffect(() => {
    if ((plot.type !== "line" && !exactAmounts && !fitColumns) || !plotContainer.current) return;
    const observer = new ResizeObserver(entries => {
      const width = Math.round(entries[0].contentRect.width);
      if (width > 0) setPlotWidth(width);
    });
    observer.observe(plotContainer.current);
    return () => observer.disconnect();
  }, [plot.type, plot.categories.length, exactAmounts, fitColumns]);
  // Match the forming table's whole-rupiah presentation; formula values stay intact.
  const formatAmount = (n: number) => `Rp ${n.toLocaleString("id-ID", { maximumFractionDigits: 0 })}`;
  const format = (n: number) => plot.unit === "IDR" ? exactAmounts ? formatAmount(n) : amount(n) : `${number(n)}${plot.unit === "% target" ? "%" : ""}`;
  const pointColor = (i: number, color: string) => `#${plot.series.length === 1 ? plot.pointColors?.[i] ?? color : color}`;
  const click = (category: string, series?: string) => () => onPoint?.(category, series);
  const key = (category: string, series?: string) => (event: ReactKeyboardEvent<SVGGElement>) => { if (event.key === "Enter" || event.key === " ") { event.preventDefault(); onPoint?.(category, series); } };
  const pointState = (category: string, series?: string) => ({ "data-chart-category": category, "data-chart-series": series, "data-selected": selection ? selection.category === category && (!selection.series || !series || selection.series === series) : undefined });
  const interactive = (category: string, series?: string) => ({ ...pointState(category, series), ...(onPoint ? { role: "button", tabIndex: 0, onClick: click(category, series), onKeyDown: key(category, series), className: styles.svgPoint } : {}) });
  if (!plot.categories.length) return <p className={styles.empty}>Belum ada catatan sumber.</p>;

  // Long categorical labels need their own rows in a four-card overview.
  // This presentation is root-only; the full source chart remains unchanged.
  if (dashboardPreview && compact && ["positions", "ilc"].includes(plot.id) && plot.series.length === 1) {
    const values = plot.series[0].values;
    const max = Math.max(1, ...values.map(value => value ?? 0));
    return <div className={styles.dashboardBars} role="group" aria-label={plot.title}><span className={styles.dashboardUnit}>{plot.unit}</span>{plot.categories.map((cat, i) => <button type="button" className={styles.dashboardBarRow} key={cat} {...pointState(cat)} disabled={!onPoint} onClick={click(cat)} aria-label={`${cat}: ${values[i] === null ? "belum tercatat" : format(values[i]!)}`} title={cat}><span>{short(cat)}</span><span className={styles.dashboardBarTrack}>{values[i] !== null && <i style={{ width: `${(values[i] ?? 0) / max * 100}%`, background: pointColor(i, plot.series[0].color) }} />}</span><strong>{values[i] === null ? "–" : format(values[i]!)}</strong></button>)}</div>;
  }

  if (plot.type === "dot") {
    const max = Math.max(1, ...plot.series.flatMap(s => s.values.map(v => v ?? 0)));
    return <div className={styles.dots}>{plot.categories.map((cat,i) => <div key={cat}><button type="button" {...pointState(cat)} onClick={click(cat)} disabled={!onPoint} title={cat}>{cat.length > 48 ? `${cat.slice(0,48)}…` : cat}</button><div>{plot.series.map(s => s.values[i] === null ? <span className={styles.noValue} key={s.label}>Belum diisi</span> : <button type="button" className={styles.dotValue} {...pointState(cat,s.label)} key={s.label} disabled={!onPoint} onClick={click(cat,s.label)} aria-label={`${cat}: ${format(s.values[i]!)}`}><i style={{left:`${(s.values[i] ?? 0)/max*90}%`,background:`#${s.color}`}}/><strong>{format(s.values[i]!)}</strong></button>)}</div></div>)}</div>;
  }

  if (plot.type === "heatmap") {
    const max = Math.max(1, ...plot.series.flatMap(s => s.values.map(v => v ?? 0)));
    return <div className={styles.matrix}><table aria-label={plot.title} style={{ minWidth: plot.series.length > 3 ? 660 : undefined }}><colgroup><col style={{ width: "28%" }} />{plot.series.map(s => <col key={s.label} style={{ width: `${72 / plot.series.length}%` }} />)}</colgroup><thead><tr><th scope="col">{plot.categoryLabel ?? "Laboratorium"}</th>{plot.series.map(s => <th scope="col" key={s.label}>{s.label}</th>)}</tr></thead><tbody>{plot.categories.map((cat, i) => <tr key={cat}><th scope="row">{cat}</th>{plot.series.map(s => <td key={s.label}><button type="button" {...pointState(cat,s.label)} disabled={s.values[i] === null || !onPoint} onClick={click(cat, s.label)} style={{ background: s.values[i] === null ? "#f4f6f8" : `rgba(5,105,146,${.08 + (s.values[i] ?? 0) / max * .55})` }} aria-label={`${cat}, ${s.label}: ${s.values[i] === null ? "belum tercatat" : format(s.values[i]!)}`}>{s.values[i] === null ? "–" : format(s.values[i]!)}</button></td>)}</tr>)}</tbody></table>{!compact && <p className={styles.scale}>Warna lebih pekat = lebih banyak catatan. “–” = belum tercatat.</p>}</div>;
  }
  if (plot.type === "bullet") {
    const max = Math.ceil(Math.max(125, ...plot.series.flatMap(s => s.values.map(v => v ?? 0))) / 25) * 25;
    return <div className={styles.bullets}>{plot.categories.map((cat, i) => <div className={styles.targetMetric} key={cat}><strong>{cat.replace(/^\s*\d+[.)]\s+/, "")}</strong><div className={styles.bulletRows}>{plot.series.map(s => <div className={styles.bulletRow} key={s.label} data-missing={s.values[i] === null || undefined}><div className={styles.bulletMeta}><span>{s.label}</span><em>{s.values[i] === null ? "Belum diisi" : format(s.values[i]!)}</em></div>{s.values[i] !== null && <div className={styles.bulletPlot}><div className={styles.bulletScale} aria-hidden="true"><span>0%</span><b style={{ left: `${100 / max * 100}%` }}>Target 100%</b><span>{number(max)}%</span></div><button type="button" {...pointState(cat,s.label)} disabled={!onPoint} onClick={click(cat, s.label)} aria-label={`${cat}, ${s.label}: ${format(s.values[i]!)}, target 100%`}><i style={{ width: `${(s.values[i] ?? 0) / max * 100}%`, background: `#${s.color}` }} /><b style={{ left: `${100 / max * 100}%` }} /></button></div>}</div>)}</div></div>)}{!compact && <p className={styles.scale}>Capaian dibandingkan dengan target masing-masing indikator. Nilai yang belum diisi tidak digambar sebagai nol.</p>}</div>;
  }
  if (plot.type === "pie") {
    const values = plot.series[0]?.values ?? [];
    const total = values.reduce<number>((sum, v) => sum + (v ?? 0), 0);
    const colors = ["056992", "547D70", "7273A5", "B77916", "80919F"];
    const color = (i: number) => `#${plot.pointColors?.[i] ?? colors[i % colors.length]}`;
    const textColor = (i: number) => {
      const hex = color(i).slice(1), rgb = [0, 2, 4].map(n => parseInt(hex.slice(n, n + 2), 16) / 255).map(n => n <= .04045 ? n / 12.92 : ((n + .055) / 1.055) ** 2.4);
      return rgb[0] * .2126 + rgb[1] * .7152 + rgb[2] * .0722 < .179 ? "#fff" : "#173d52";
    };
    return <div className={styles.pieLayout}><svg viewBox="0 0 280 270" role="img" aria-label={`${plot.title}, ${format(total)} ${plot.unit}`}><title>{plot.title}</title>{total <= 0 && <circle cx="140" cy="132" r="108" fill="#edf3f7" />}{values.map((v, i) => {
      if (v === null || v <= 0 || total <= 0) return null;
      const start = -Math.PI / 2 + values.slice(0, i).reduce<number>((sum, n) => sum + (n ?? 0), 0) / total * Math.PI * 2, end = start + v / total * Math.PI * 2, mid = (start + end) / 2;
      const x1 = 140 + 108 * Math.cos(start), y1 = 132 + 108 * Math.sin(start), x2 = 140 + 108 * Math.cos(end), y2 = 132 + 108 * Math.sin(end);
      return <g key={plot.categories[i]} {...interactive(plot.categories[i])} aria-label={`${plot.categories[i]}: ${format(v)}, ${number(v / total * 100)}%`}>{v === total ? <circle cx="140" cy="132" r="108" fill={color(i)} stroke="white" strokeWidth="2" /> : <path d={`M 140 132 L ${x1} ${y1} A 108 108 0 ${end - start > Math.PI ? 1 : 0} 1 ${x2} ${y2} Z`} fill={color(i)} stroke="white" strokeWidth="2" />}{v / total >= .065 && <text x={v === total ? 140 : 140 + 70 * Math.cos(mid)} y={v === total ? 132 : 132 + 70 * Math.sin(mid)} dy=".35em" textAnchor="middle" fontSize={dashboardPreview ? 19 : 14} fontWeight="650" fill={textColor(i)} pointerEvents="none">{number(v / total * 100)}%</text>}<title>{`${plot.categories[i]}: ${format(v)} (${number(v / total * 100)}%)`}</title></g>;
    })}</svg><div className={styles.pieSummary}><ul>{plot.categories.map((cat, i) => <li key={cat}><button type="button" {...pointState(cat)} onClick={click(cat)} disabled={!onPoint || values[i] === null} title={`${cat}: ${values[i] === null ? "Belum tercatat" : `${format(values[i] ?? 0)} (${number((values[i] ?? 0) / (total || 1) * 100)}%)`}`}><i style={{ background: color(i) }} /><span>{cat}</span><strong>{values[i] === null ? "–" : format(values[i] ?? 0)}</strong></button></li>)}</ul>{!overview && !dashboardPreview && <p className={styles.pieTotal}><span>Total</span><strong>{format(total)}{plot.unit && plot.unit !== "IDR" ? ` ${plot.unit}` : ""}</strong></p>}</div></div>;
  }

  const series = plot.series;
  const stacked = plot.type === "stacked-column";
  const maxValue = stacked ? Math.max(1, ...plot.categories.map((_, i) => series.reduce((sum, s) => sum + (s.values[i] ?? 0), 0))) : Math.max(1, ...series.flatMap(s => s.values.map(v => v ?? 0)));
  const integral = plot.unit !== "IDR" && plot.unit !== "% target" && series.every(s => s.values.every(value => value === null || Number.isInteger(value)));
  const max = integral && maxValue <= 10 ? Math.ceil(maxValue / 4) * 4 : Math.ceil(maxValue / Math.pow(10, Math.floor(Math.log10(maxValue)))) * Math.pow(10, Math.floor(Math.log10(maxValue)));
  const menu = overview && !compact;
  // Size the viewBox to the card so a 12 px tick stays legible on phones.
  const columnFrame = Math.min(560, Math.max(280, plotWidth ?? 560));
  const narrowColumns = fitColumns && columnFrame < 440;
  const intervals = fitColumns && integral && max % 4 !== 0 ? max % 3 === 0 ? 3 : 5 : 4;
  const dashboard = dashboardPreview && compact;
  const dashboardTeamAxis = dashboard && ["personnel", "gender"].includes(plot.id);
  const left = narrowColumns ? 32 : exactAmounts ? singleAmount ? 68 : 84 : dashboard ? 30 : widePreview ? 110 : menu ? plot.unit === "IDR" ? 86 : 56 : compact ? plot.unit === "IDR" ? 72 : 42 : 70;
  // Keep a separate band for the unit and maximum-value labels. The plot's
  // height stays bounded in menu cards instead of scaling with the full page.
  const top = exactAmounts ? 44 : dashboard ? 40 : overview || compact ? 42 : 46;
  const height = narrowColumns ? 146 : exactAmounts ? 230 : dashboard ? 134 : widePreview ? 170 : menu ? 165 : compact ? 128 : 204;
  // Keep full rupiah labels at a readable physical size, including narrow previews.
  const amountBand = exactAmounts ? Math.max(176, ...series.flatMap(s => s.values.map(value => value === null ? 0 : Math.ceil((formatAmount(value).length * 6.5 + 12) / .66)))) : 0;
  // A single year needs a focused comparison, not two bars across the full page.
  const frameWidth = fitColumns ? columnFrame : exactAmounts ? singleAmount ? Math.max(300, Math.min(plotWidth ?? 680, 680)) : Math.max(360, left + plot.categories.length * amountBand + 24, plotWidth ?? 0) : plot.type === "line" && plotWidth ? plotWidth : dashboard ? 320 : widePreview ? 960 : menu ? 560 : compact ? 420 : 720;
  const frameHeight = narrowColumns ? 242 : exactAmounts ? 320 : dashboard ? 194 : widePreview || menu ? 276 : compact ? 232 : 345;
  const width = fitColumns ? columnFrame - left - 12 : exactAmounts ? frameWidth - left - 24 : plot.type === "line" && plotWidth ? Math.max(80, frameWidth - left - 18) : dashboard ? 278 : widePreview ? 940 - left : menu ? 542 - left : compact ? 402 - left : 610;
  const axisSize = narrowColumns ? 12 : exactAmounts ? 12 : dashboard ? 14 : widePreview ? 16 : plot.type === "line" || overview || compact ? 13 : 11;
  const band = width / plot.categories.length;
  const columnWidth = Math.min(plot.maxColumnWidth ?? Infinity, band * .68 / Math.max(1, series.length));
  const columnCenter = (index: number, seriesIndex: number) =>
    left + band * (index + .5) + (seriesIndex - (series.length - 1) / 2) * columnWidth;
  const timeline = lineAxis(plot.categories, width - band, axisSize);
  const x = (i: number) => plot.type === "line" ? left + band / 2 + (width - band) * timeline.positions[i] : left + band * (i + .5);
  const y = (v: number) => top + height - v / max * height;
  const amountLabelY = (value: number, index: number, seriesIndex: number) => {
    if (singleAmount) {
      const crowded = band / Math.max(2, series.length) < Math.max(...series.map(s => s.values[index] === null ? 0 : formatAmount(s.values[index]!).length * 6.5 + 12));
      const lower = series.flatMap((s, si) => { const other = s.values[index]; return other !== null && (other < value || other === value && si > seriesIndex) && Math.abs(y(other) - y(value)) < 20 ? [y(other) - 30] : []; });
      return crowded && lower.length ? Math.min(y(value) - 10, ...lower) : y(value) - 10;
    }
    // Full amounts can extend across the neighboring bar. Keep both text rows
    // above the pair; thin guides associate a raised label with its own bar.
    const highest = Math.max(value, ...series.map(s => s.values[index] ?? 0));
    return y(highest) - 8 - (series.length - 1 - seriesIndex) * 20;
  };
  return <><div ref={plotContainer} className={`${styles.plotScroll} ${dashboard ? styles.dashboardPlot : ""}`} tabIndex={exactAmounts ? 0 : undefined} role={exactAmounts ? "region" : undefined} aria-label={exactAmounts ? `${plot.title}. Geser mendatar untuk melihat semua tahun.` : undefined}><svg viewBox={`0 0 ${frameWidth} ${frameHeight}`} data-visual-type={plot.type} data-dashboard-preview={dashboard || undefined} data-wide-preview={widePreview || undefined} data-exact-amounts={exactAmounts || undefined} data-single-amount={singleAmount || undefined} style={exactAmounts ? { width: frameWidth, minWidth: frameWidth, height: frameHeight } : undefined} className={styles.plot} role="img" aria-label={plot.title}><title>{plot.title}</title><desc>{plot.note} Nilai kosong tidak digambar sebagai nol.</desc>{!exactAmounts && <text x={left} y="14" fontSize={axisSize} fill="#64748b">{plot.unit === "IDR" ? "Rupiah" : plot.unit}</text>}{Array.from({ length: intervals + 1 }, (_, t) => <g key={t}><line x1={left} x2={left + width} y1={y(max * t / intervals)} y2={y(max * t / intervals)} stroke="#e2e8f0" /><text x={left - 9} y={y(max * t / intervals) + 4} textAnchor="end" fontSize={plot.type !== "line" && !widePreview && (compact || overview) && plot.unit === "IDR" ? 11 : axisSize} fill="#64748b">{exactAmounts ? amount(max * t / intervals) : format(max * t / intervals)}</text></g>)}
    {!dashboard && plot.categories.map((cat, i) => {
      if (plot.type === "line") {
        const tick = timeline.ticks.find(tick => tick.index === i);
        return tick ? <g key={cat}><text x={x(i)} y={top + height + 21} fontSize={axisSize} textAnchor="middle" fill="#475569">{tick.label.split("\n").map((part, n) => <tspan key={n} x={x(i)} dy={n ? 14 : 0}>{part}</tspan>)}</text><title>{cat}</title></g> : null;
      }
      const categoryLines = lines(cat, Math.max(7, Math.floor(band / 7))); const labelSize = Math.min(axisSize, (band - 5) * 1.7 / Math.max(...categoryLines.map(line => line.length))); return <g key={cat}>{compact || overview ? <text x={x(i)} y={top + height + 21} fontSize={labelSize} textAnchor="middle" fill="#475569">{categoryLines.map((line, n) => <tspan key={n} x={x(i)} dy={n ? 14 : 0}>{line}</tspan>)}</text> : <ChartLabel label={cat} maxWidth={band - 10} x={x(i)} y={top + height + 21} fontSize={axisSize} lineHeight={14} fill="#475569" textAnchor="middle" />}<title>{cat}</title></g>;
    })}
    {series.map((s, si) => { if (plot.type === "line") {
      const valueLabels = lineValueLabelIndices(s.values.map(value => value === null || !Number.isFinite(value) ? null : format(value)), timeline.positions, width - band, axisSize);
      return <g key={s.label}>{lineSegments(s.values).filter(segment => segment.length > 1).map(segment => <path key={segment[0]} data-line-segment d={segment.map((i, n) => `${n ? "L" : "M"}${x(i)},${y(s.values[i]!)}`).join(" ")} data-selected={selection ? false : undefined} stroke={`#${s.color}`} strokeWidth="2.5" strokeDasharray={si ? "6 4" : undefined} fill="none" />)}{s.values.map((v, i) => v === null || !Number.isFinite(v) ? null : <g key={plot.categories[i]} {...interactive(plot.categories[i], s.label)} aria-label={`${plot.categories[i]}, ${s.label}: ${format(v)}`}><circle cx={x(i)} cy={y(v)} r="5" fill={si ? "white" : pointColor(i, s.color)} stroke={si ? `#${s.color}` : "white"} strokeWidth={si ? "2" : "1.5"} /><title>{`${plot.categories[i]} · ${s.label}: ${format(v)}`}</title>{series.length === 1 && valueLabels.includes(i) && <text x={x(i)} y={y(v) - 10} textAnchor="middle" fontSize={axisSize} fill="#334155">{format(v)}</text>}</g>)}</g>;
    }
      return <g key={s.label}>{s.values.map((v, i) => { if (v === null) {
        if (!plot.showMissing) return null;
        const middle = columnCenter(i, si);
        return <g key={plot.categories[i]} data-missing="true" {...pointState(plot.categories[i], s.label)}>
          <title>{plot.categories[i]} · {s.label} · Belum tercatat</title>
          <text x={middle} y={y(0) - 7} fontSize={axisSize} textAnchor="middle" fill="#64748b">—</text>
        </g>;
      }
      const below = stacked ? series.slice(0, si).reduce((sum, previous) => sum + (previous.values[i] ?? 0), 0) : 0; const barWidth = stacked ? band * .58 : exactAmounts ? Math.min(singleAmount ? 64 : 44, band * (singleAmount ? .44 : .52) / Math.max(1, series.length)) : columnWidth; const barGap = exactAmounts ? singleAmount ? Math.max(16, band / Math.max(2, series.length) - barWidth) : 16 : 0; const start = stacked ? x(i) - barWidth / 2 : exactAmounts ? x(i) - (barWidth * series.length + barGap * (series.length - 1)) / 2 + si * (barWidth + barGap) : columnCenter(i, si) - barWidth / 2; const center = start + Math.max(2, barWidth - (stacked ? 0 : 2)) / 2; const labelY = exactAmounts ? amountLabelY(v, i, si) : y(v) - 7; return <g key={plot.categories[i]} {...interactive(plot.categories[i], s.label)} aria-label={`${plot.categories[i]}, ${s.label}: ${format(v)}`}><rect x={start} y={y(v + below)} width={Math.max(2, barWidth - (stacked ? 0 : 2))} height={v / max * height} fill={pointColor(i, s.color)} rx="1" /><title>{`${plot.categories[i]} · ${s.label}: ${format(v)}`}</title>{exactAmounts && labelY < y(v) - 10 && <line x1={center} x2={center} y1={labelY + 3} y2={y(v) - 2} stroke="#64748b" strokeWidth=".75" />}{(exactAmounts || series.length === 1 || (plot.showMissing && v === 0 && columnWidth >= 11)) && <text data-exact-amount={exactAmounts || undefined} x={exactAmounts || series.length > 1 ? center : x(i)} y={labelY} textAnchor="middle" fontSize={axisSize} fill="#334155">{format(v)}</text>}</g>; })}</g>;
    })}</svg>{dashboard && <div className={styles.dashboardAxis} data-angled={dashboardTeamAxis || undefined} style={{ paddingLeft: `${left / 320 * 100}%`, paddingRight: `${(320 - left - width) / 320 * 100}%`, gridTemplateColumns: `repeat(${plot.categories.length}, minmax(0, 1fr))` }}>{plot.categories.map(cat => <span key={cat} title={cat}>{cat === "Direktur MRB" ? "Dir." : cat === "Akustik dan Vibrasi" ? "A&V" : short(cat)}</span>)}</div>}</div>{(!compact && !overview || series.length > 1) && <ul className={styles.legend}>{series.map((s, i) => <li key={s.label}><i style={plot.type === "line" ? { background: "none", width: 18, height: 0, borderTop: `2.5px ${i ? "dashed" : "solid"} #${s.color}` } : { background: `#${s.color}` }} />{s.label}</li>)}</ul>}{plot.showMissing && series.some(s => s.values.includes(null)) && <p className={styles.scale}>— Belum tercatat</p>}</>;
}

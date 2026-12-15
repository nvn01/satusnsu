"use client";

import type { Chart } from "./RecordDiagram";
import styles from "./analysis-detail.module.css";

const count = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });

export default function TargetProgress({ chart, onPoint, selection }: { chart: Chart; onPoint?: (category: string) => void; selection?: { category: string } | null }) {
  const series = chart.series ?? [];
  const totals = series.map(item => item.values.reduce((sum, number, index) => sum + (item.missing?.[index] ? 0 : number), 0));
  const total = totals.reduce((sum, number) => sum + number, 0);
  return <div className={styles.progressPreview} role="group" aria-label={chart.title}>
    <p><strong>{count(totals[0] ?? 0)}</strong> dari {count(total)} {chart.recordUnit || "sertifikat"}</p>
    <div className={styles.barList}>{chart.points.map((point, index) => {
      const known = !point.missing && point.value > 0;
      const percentage = known ? count((series[0]?.values[index] ?? 0) / point.value * 100) + "%" : "–";
      const content = <><span>{point.label}</span><div aria-hidden="true">{series.map(item => <i key={item.label} title={`${item.label}: ${known ? count(item.values[index]) : "Belum dapat dinilai"}`} style={{ width: (known ? item.values[index] / point.value * 100 : 0) + "%", background: "#" + item.color }} />)}</div><strong>{percentage}</strong></>;
      return onPoint && known ? <button type="button" key={point.label} data-chart-category={point.label} aria-label={`${point.label}: ${percentage} sesuai target`} aria-pressed={selection ? selection.category === point.label : false} onClick={() => onPoint(point.label)}>{content}</button>
        : <div key={point.label} data-chart-category={point.label} title={known ? point.label : point.label + ": pasangan tanggal belum dapat dinilai"}>{content}</div>;
    })}</div>
    <ul className={styles.seriesLegend}>{series.map((item, index) => <li key={item.label}><i style={{ background: "#" + item.color }} /><span>{item.label}: {count(totals[index])}</span></li>)}</ul>
  </div>;
}

"use client";

import type { CSSProperties } from "react";
import styles from "./analysis-detail.module.css";

type Point = { id?: string; label: string; value: number; color?: string; missing?: boolean };
const count = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });

export default function OverviewBars({ title, points, formatValue = count, onChoose, selected }: {
  title: string; points: Point[]; formatValue?: (value: number) => string;
  onChoose?: (id: string) => void; selected?: string;
}) {
  const maximum = Math.max(1, ...points.map(point => point.value));
  const valueWidth = { "--bar-value-width": Math.max(6, ...points.map(point => formatValue(point.value).length + 2)) + "ch" } as CSSProperties;
  return <div className={styles.barList} style={valueWidth} role={onChoose ? "group" : "img"} aria-label={title}>{points.map(point => {
    const id = point.id ?? point.label;
    const value = point.missing ? "–" : formatValue(point.value);
    const content = <><span>{point.label}</span><div aria-hidden="true"><i style={{ width: (point.missing ? 0 : point.value / maximum * 100) + "%", background: "#" + (point.color ?? "056992") }} /></div><strong>{value}</strong></>;
    const tooltip = point.label + ": " + (point.missing ? "Belum tercatat" : value);
    return onChoose && !point.missing ? <button type="button" key={id} title={tooltip} data-chart-category={point.label} data-chart-id={id}
      aria-label={point.label + ": " + value} aria-pressed={selected === undefined ? undefined : selected === id} onClick={() => onChoose(id)}>{content}</button>
      : <div key={id} title={tooltip} data-chart-category={point.label} data-chart-id={id}>{content}</div>;
  })}</div>;
}

"use client";

import { useEffect, useState, type CSSProperties, type ReactNode } from "react";
import { analysisSource, analysisDetailPath, type AnalysisOption, type AnalysisPage } from "../lib/analysis-pages";
import { directorAnalysisSource, directorDetailPath } from "../lib/director-period";
import { analysisPeriodTitle, type AnalysisPeriodData } from "../lib/analysis-period";
import { apiFetch } from "../lib/portal-api";
import InsightWidget from "./InsightWidget";
import { Diagram, type Chart } from "./RecordTable";
import MrbVisual from "./MrbVisual";
import shared from "./analysis-detail.module.css";

export function TimingBars({ chart, labelLink }: { chart: Chart; labelLink?: (label: string) => ReactNode }) {
  const maximum = Math.max(1, ...chart.points.map(point => point.value));
  const format = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });
  const width = { "--bar-value-width": Math.max(6, ...chart.points.map(point => format(point.value).length + 2)) + "ch" } as CSSProperties;
  return <div className={shared.barList} style={width} role={labelLink ? "list" : "img"} aria-label={chart.title}>{chart.points.map(point => <div key={point.label} role={labelLink ? "listitem" : undefined} title={`${point.label}: ${point.missing ? "Belum tersedia" : format(point.value)}`}>
    <span>{labelLink ? labelLink(point.label) : point.label}</span><div><i style={{ width: (point.missing ? 0 : point.value / maximum * 100) + "%", background: "#" + (point.color ?? "056992") }} /></div><strong>{point.missing ? "—" : format(point.value)}</strong>
  </div>)}</div>;
}

export default function ServiceTimingWidget({ page, option, lab, year, unifiedYear }: { page: AnalysisPage; option: AnalysisOption; lab: string; year: string; unifiedYear: boolean }) {
  const source = unifiedYear ? directorAnalysisSource(option, lab, year) : analysisSource(option, lab, year);
  const query = new URLSearchParams(Object.entries(source).map(([key, value]) => [key, String(value)]));
  query.set("group", option.group); query.set("pageSize", "5");
  const key = query.toString();
  const [result, setResult] = useState<{ key: string; chart?: Chart; total?: number; period?: AnalysisPeriodData; error?: string }>();
  const current = result?.key === key ? result : undefined;
  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/table-view?" + key, { signal: controller.signal, cache: "no-store" })
      .then(async response => { const data = await response.json(); if (!response.ok) throw new Error(data.error || "Diagram keterlambatan belum dapat dimuat"); return data; })
      .then(data => { if (!controller.signal.aborted) setResult({ key, chart: data.chart, total: data.total, period: data.period }); })
      .catch(error => { if (!controller.signal.aborted) setResult({ key, error: error instanceof Error ? error.message : "Diagram keterlambatan belum dapat dimuat" }); });
    return () => controller.abort();
  }, [key]);
  const title = analysisPeriodTitle(option.title, current?.period, year);
  const href = unifiedYear ? directorDetailPath(page, option, lab, year) : analysisDetailPath(page, option, lab, year);
  const chart = current?.chart ? { ...current.chart, title } : undefined;
  return <InsightWidget title={title} href={href} chart={option.id}>
    {current?.error ? <p className={shared.emptyPreview} role="alert">{current.error}</p>
      : !chart ? <p className={shared.emptyPreview} role="status">Memuat diagram…</p>
      : current?.total === 0 ? <p className={shared.emptyPreview}>Tidak ada pengesahan yang melewati target terakhir pada pilihan ini.</p>
      : chart.type === "bar" ? <TimingBars chart={chart} />
      : chart.type === "column" ? <MrbVisual overview plot={{ id: option.id, title, note: "", unit: chart.valueLabel, type: chart.type, categoryLabel: chart.groupLabel || chart.group, pointColors: chart.points.map(point => point.color), categories: chart.points.map(point => point.label), series: chart.series?.map(series => ({ ...series, values: series.values.map((value, i) => series.missing?.[i] ? null : value) })) ?? [{ label: chart.valueLabel, color: "C43D3D", values: chart.points.map(point => point.missing ? null : point.value) }] }} />
      : <Diagram chart={chart} />}
  </InsightWidget>;
}

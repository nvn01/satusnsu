"use client";

import { useCallback, useEffect, useId, useRef, useState } from "react";
import { Diagram, type Chart, type ChartSelection } from "./RecordDiagram";
import { CalendarCheck, ChevronDown, ChevronLeft, ChevronRight, ChevronUp, ChevronsLeft, ChevronsRight, Coins, Download, FileCheck, FileSpreadsheet, FileText, ImageDown, ListChecks, ListOrdered, LoaderCircle, RotateCcw, Users, X } from "lucide-react";
import styles from "./record-table.module.css";
import TableFilters, { type FilterValues, type BoundsValues } from "./TableFilters";
import RecordDrawer from "./RecordDrawer";
import ChartShapeSelect from "./ChartShapeSelect";
import ServiceStandardChart from "./ServiceStandardChart";
import { analysisPeriodTitle } from "../lib/analysis-period";
import { chartPointSelection } from "../lib/chart-selection";
import { completeRecordDetails, recordTableColumns, type RecordTableColumn } from "../lib/record-table-layout";
import { serviceStandardDate } from "../lib/service-standards";
import { quarterCoverageLabel } from "../lib/quarter-insights";
import type { RecordTableProps, ExportScope, Range } from "./record-table-types";
import { useRecordData, useRecordSelection } from "./use-record-data";
import { useTableExport } from "./use-table-export";
import DateRangePicker, { rangeLabel } from "./DateRangePicker";

type Column = RecordTableColumn;
const count = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });
const money = (value: number) => `Rp ${value.toLocaleString("id-ID", { maximumFractionDigits: 0 })}`;
const dateLabel = (value: string) => value ? serviceStandardDate(value) : "";
const formatCell = (value: string | number | null, column: Column) => {
  if (value === null || value === "") return "–";
  if (column.type === "currency") return money(Number(value));
  if (column.type === "number") return count(Number(value));
  if (column.type === "date") return dateLabel(String(value));
  return String(value);
};

export default function RecordTable(props: RecordTableProps) {
  const { source, initialGroup, initialSelection, explorable = false } = props;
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
  const [expanded, setExpanded] = useState<string | null>(null);
  const [chartSelection, setChartSelection] = useState<ChartSelection | null>(null);
  const [chartContext, setChartContext] = useState<Chart | null>(null);
  const [presentation, setPresentation] = useState("");
  const hasChartSelection = chartSelection !== null;
  const closeRow = useCallback(() => setExpanded(null), [setExpanded]);
  const tableRef = useRef<HTMLDivElement>(null);
  const [tableWidth, setTableWidth] = useState(0);
  const searchId = useId();
  const selectionNoteId = useId();
  const chartTitleId = useId();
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

  const { data, loading, setLoading, error, setError } = useRecordData(queryString, hasChartSelection, setChartContext, props);
  const { selection, setSelection, selectedCount, allSelected, toggleRow, selectAllRef, clearSelection } = useRecordSelection(data?.total ?? 0);
  const { busy, canvas, exportData, exportOpen, setExportOpen, allExportRef, selectedExportRef } =
    useTableExport(source, queryString, presentation, data, selection, selectedCount, setError);
  const exportCount = selectedCount || (hasFilters ? data?.total ?? 0 : 0);
  useEffect(() => {
    if (!tableRef.current) return;
    const observer = new ResizeObserver(entries => setTableWidth(Math.floor(entries[0].contentRect.width)));
    observer.observe(tableRef.current);
    return () => observer.disconnect();
  }, []);

  function changed(resetRows = false, point: ChartSelection | null = null) {
    setPage(1); setExpanded(null); setLoading(true); setExportOpen(null);
    setChartSelection(point);
    if (!point) setChartContext(previous => previous ?? data?.chart ?? null);
    if (resetRows) clearSelection();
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
    {!!data?.quarterCoverage?.length && <details className={styles.coverage}>
      <summary>Cakupan data per triwulan</summary>
      <ul>{data.quarterCoverage.map(item => <li key={item.year + item.label}>
        {item.label} {item.year} · {quarterCoverageLabel(item)}
      </li>)}</ul>
    </details>}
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
      <div className={styles.selectionActions}>{exportControl("selected")}{selectedCount > 0 && <button type="button" className={styles.clearSelection} disabled={!!busy} onClick={() => { clearSelection(); setExportOpen(null); }}><X size={15} aria-hidden="true" />Hapus pilihan</button>}</div>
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
    {canvas}
  </div>;
}

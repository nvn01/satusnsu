"use client";

import { REPORTING_YEAR, executiveQuery } from "../lib/reporting-defaults";
import { usePortalResource } from "../lib/use-portal-resource";
import { useState, type ReactNode } from "react";
import { visibleGroups, tkHome } from "../lib/dashboard-layout";
import DashboardSettings, { WidgetTile } from "./DashboardSettings";
import { TkPeopleCards } from "./TkPeople";
import { usePortalAccount } from "./PortalAccount";
import Link from "./PortalRouting";
import { ArrowRight, ChevronDown, Download, FileCheck2, Users, ClipboardList, Clock3 } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { useDismissibleDetails } from "../lib/use-dismissible-details";
import { visiblePagesForProfile, scopeLabel, type PortalProfile, type Directorate } from "../lib/executive-pages";
import { analysisDetailPath } from "../lib/analysis-pages";
import MrbVisual, { type MrbPlot } from "./MrbVisual";
import styles from "./executive-dashboard.module.css";
import DeputyDashboard from "./DeputyDashboard";

type Annual = { year: number; mrb: number; tk: number; unmapped: number; total: number };
type Point = { label: string; count: number };
type Data = { scope: string; year: number; cutoff: string; queueReference: string; certificates: number; customers: number; amount: number; missingAmount: number; unmapped: number; requests: number; queue: number; annual: Annual[]; monthly: Annual[]; directorates: { code: string; certificates: number; customers: number; amount: number; missingAmount: number; requests: number; queue: number }[]; fields: Point[]; relations: Point[]; kinds: Point[]; notes: string[] };
const count = (value: number) => value.toLocaleString("id-ID");
const money = (value: number) => "Rp " + value.toLocaleString("id-ID", { maximumFractionDigits: 0 });
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];

function PlotCard({ plot, href }: { plot: MrbPlot; href: string; note?: string }) {
  return <article className={styles.chart} data-chart={plot.id}><h3>{plot.title}</h3><div className={styles.visual}><MrbVisual plot={plot} overview /></div><Link href={href} className={styles.detail}>Lihat data<ArrowRight size={15} aria-hidden="true" /></Link></article>;
}
export default function ExecutiveDashboard(props: { profile: PortalProfile; initialScope?: Directorate; coverage?: boolean }) {
  return props.profile === "deputy" ? <DeputyDashboard initialScope={props.initialScope} coverage={props.coverage} /> : <DirectorDashboard {...props} />;
}
function DirectorDashboard({ profile, initialScope, coverage = false }: { profile: PortalProfile; initialScope?: Directorate; coverage?: boolean }) {
  const [scope, setScope] = useState<Directorate>(profile === "tk" ? "tk" : initialScope ?? "");
  const [year, setYear] = useState<string>(REPORTING_YEAR);
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState("");
  const exportRef = useDismissibleDetails();
  const query = executiveQuery(scope, year);
  const { user } = usePortalAccount();
  const area = coverage ? "view.reports.coverage" : "home";
  const catalogue = coverage ? tkHome.filter(group => group.id !== "people") : tkHome;
  const groups = visibleGroups(catalogue, user?.dashboard?.panels ?? {}, area);
  const needsExecutive = groups.some(group => group.id !== "people");
  const { data, error } = usePortalResource<Data>(needsExecutive ? "/api/analytics/executive?" + query : null, 0, "Ringkasan belum tersedia");
  async function exportReport() {
    if (exporting) return;
    if (exportRef.current) exportRef.current.open = false;
    setExporting(true); setExportError("");
    try {
      const response = await apiFetch("/api/analytics/executive/export?" + query, { credentials: "same-origin", cache: "no-store" });
      if (!response.ok) { const body = await response.json(); throw new Error(body.error ?? "Ekspor belum tersedia"); }
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement("a"); link.href = url;
      link.download = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? "Rekap-SNSU.xlsx";
      document.body.append(link); link.click(); link.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (cause) { setExportError(cause instanceof Error ? cause.message : "Ekspor belum tersedia"); }
    finally { setExporting(false); }
  }
  const pages = visiblePagesForProfile(profile, scope);
  const detail = (slug: string, group?: string) => {
    const page = pages.find(item => item.slug === slug)!;
    const chart = page.charts.find(item => !group || item.group === group) ?? page.charts[0];
    return analysisDetailPath(page, chart) + "&year=" + year;
  };
  const series = (rows: Annual[], monthly = false) => [
    ...(scope !== "tk" ? [{ label: "MRB", color: "056992", values: rows.map(row => monthly && data && Number(year) === Number(data.cutoff.slice(0, 4)) && row.year > Number(data.cutoff.slice(5, 7)) ? null : row.mrb) }] : []),
    ...(scope !== "mrb" ? [{ label: "TK", color: "dc5b41", values: rows.map(row => monthly && data && Number(year) === Number(data.cutoff.slice(0, 4)) && row.year > Number(data.cutoff.slice(5, 7)) ? null : row.tk) }] : []),
    ...(!scope && rows.some(row => row.unmapped) ? [{ label: "Belum terpetakan", color: "8299a8", values: rows.map(row => monthly && data && Number(year) === Number(data.cutoff.slice(0, 4)) && row.year > Number(data.cutoff.slice(5, 7)) ? null : row.unmapped) }] : []),
  ];
  const simplePlot = (id: string, title: string, unit: string, points: Point[]): MrbPlot => ({ id, title, type: "column", unit, note: "", categories: points.map(point => point.label), series: [{ label: unit, color: "056992", values: points.map(point => point.count) }] });
  function widget(id: string): ReactNode {
    if (!data) return null;
    const metrics = {
      certificates: [FileCheck2, data.certificates, "Menurut tanggal pengesahan", detail("certificates", "Tahun")],
      customers: [Users, data.customers, "Menurut nama pemilik", "/customers/portfolio?directorate=" + scope + "&year=" + year],
      requests: [ClipboardList, data.requests, "Tahun daftar atau tahun sumber", detail("operations", "Jenis Layanan")],
      queue: [Clock3, data.queue, "Permohonan periode " + year, detail("operations", "Status Analitik")],
    } as const;
    if (id === "annual" || id === "monthly") {
      const monthly = id === "monthly";
      return <PlotCard key={id} plot={{ id: "executive-" + id, title: monthly ? "Sertifikat per bulan · " + year : "Sertifikat disahkan menurut tahun", type: "line", unit: "sertifikat", note: "", categories: monthly ? months : data.annual.map(row => String(row.year)), series: series(monthly ? data.monthly : data.annual, monthly) }} href={detail("certificates", "Tahun")} />;
    }
    if (id === "table") return <div key={id} className={styles.tableScroll} data-chart="executive-table"><table>
      <caption>Ringkasan direktorat · {year}</caption>
      <thead><tr><th>Direktorat</th><th>Sertifikat</th><th>Pelanggan eksternal</th><th>Tagihan tercatat (Rp)</th><th>Permohonan</th></tr></thead>
      <tbody>{data.directorates.map(row => <tr key={row.code}>
        <th scope="row">{row.code.replace("SNSU_", "SNSU ")}</th>
        <td>{count(row.certificates)}</td><td>{count(row.customers)}</td>
        <td>{row.certificates === row.missingAmount ? "–" : money(row.amount)}{row.missingAmount > 0 && <small>{count(row.missingAmount)} nilai belum tersedia</small>}</td>
        <td>{count(row.requests)}</td>
      </tr>)}</tbody>
    </table></div>;
    if (id === "fields") return <PlotCard key={id} plot={simplePlot("executive-fields", "Sertifikat per laboratorium · " + year, "sertifikat", data.fields)} href={detail("certificates", "Bidang")} />;
    if (id === "kinds") return <PlotCard key={id} plot={simplePlot("executive-kinds", "Jenis permohonan · " + year, "permohonan", data.kinds)} href={detail("operations", "Jenis Layanan")} />;
    const [Icon, value, note, href] = metrics[id as keyof typeof metrics];
    const label = tkHome[0].items.find(item => item.id === id)?.label;
    return <Link href={href} className={styles.metric} key={id} data-chart={"executive-" + id}>
      <Icon size={24} aria-hidden /><div><span>{label}</span><strong>{count(value)}</strong><small>{note}</small></div>
    </Link>;
  }
  return <section className={styles.page} aria-label={coverage ? "Rekap dan cakupan data" : "Ringkasan eksekutif"}>
    <div className={styles.heading}><h2>{coverage ? "Rekap & cakupan data" : "Ringkasan " + scopeLabel(scope)}</h2><details ref={exportRef} className={styles.export}><summary><Download size={17} aria-hidden="true" />{exporting ? "Menyiapkan Excel…" : "Excel rekap SNSU"}<ChevronDown size={16} aria-hidden="true" /></summary><div><button type="button" onClick={exportReport} disabled={exporting}>Rekap {scopeLabel(scope)} · format Pak Kris</button></div></details></div>
    {exportError && <p role="alert">{exportError}</p>}
    <div className={styles.controls}>{profile === "deputy" && <label>Direktorat<select aria-label="Cakupan direktorat" value={scope} onChange={event => setScope(event.target.value as Directorate)}><option value="">Seluruh SNSU · MRB dan TK</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label>}<label>Periode ringkasan<select aria-label="Tahun ringkasan" value={year} onChange={event => setYear(event.target.value)}>{Array.from({ length: 7 }, (_, i) => Number(REPORTING_YEAR) - i).map(y => <option value={y} key={y}>{y}{String(y) === REPORTING_YEAR ? " · berjalan" : ""}</option>)}</select></label></div>
    <DashboardSettings groups={catalogue} area={area}>
      {!groups.length && <p>Tidak ada widget yang ditampilkan. Pilih daftar widget tersembunyi untuk mengembalikannya.</p>}
      {needsExecutive && !data && <div className={styles.loading} aria-busy={!error}><p role={error ? "alert" : "status"}>{error ?? "Memuat ringkasan dan diagram…"}</p>{!error && <div className={styles.skeleton} aria-hidden="true" />}</div>}
      {groups.map(group => {
        if (!data && group.id !== "people") return null;
        const cards = group.items.map(({ id }) => <WidgetTile key={id} id={id} wide={id === "table"}>
          {group.id !== "people" && widget(id)}
        </WidgetTile>);
        if (group.id === "metrics") return <div className={styles.metrics} key={group.id}>{cards}</div>;
        return <section key={group.id} className={styles.section}>
          <h2>{group.label}</h2>
          {group.id === "people" ? <TkPeopleCards group={group} /> : <div className={styles.grid}>{cards}</div>}
        </section>;
      })}
    </DashboardSettings>
  </section>;
}

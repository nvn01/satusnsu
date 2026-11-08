"use client";
import Link from "next/link";
import { useEffect, useState, useTransition, type ReactNode } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { ArrowDownToLine, ArrowRight, CalendarDays, FileCheck2, Layers3, Users, Workflow } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { pagesForProfile, laboratoriesFor, type Directorate, type PortalProfile } from "../lib/executive-pages";
import { analysisSource, type AnalysisOption, type AnalysisPage } from "../lib/analysis-pages";
import { directorDetailPath, directorPeriodLabel, directorPeriodQuery } from "../lib/director-period";
import { deputyMonthlySeries, deputySingleYear } from "../lib/deputy-dashboard";
import type { ExecutiveAnnual } from "../lib/executive-period";
import MrbVisual, { type MrbPlot } from "./MrbVisual";
import MrbPerformance from "./MrbPerformance";
import { Diagram, type Chart } from "./RecordTable";
import YearFilter from "./YearFilter";
import styles from "./leadership-dashboard.module.css";

type Point = { label: string; count: number };
type DirectorateRow = { code: string; certificates: number; customers: number; amount: number; missingAmount: number; requests: number; queue: number };
type Summary = {
  cutoff: string; queueReference: string; certificates: number; customers: number; requests: number; queue: number;
  annual: ExecutiveAnnual[]; monthly: ExecutiveAnnual[]; directorates: DirectorateRow[];
  fields: Point[]; kinds: Point[]; relations: Point[]; notes: string[];
};
const number = (value: number) => value.toLocaleString("id-ID");
const date = (value: string) => value ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(value.slice(0,10) + "T00:00:00Z")) : "Belum tercatat";
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];

function Panel({ title, note, href, action = "Lihat data", children, className = "" }: {
  title: string; note?: string; href?: string; action?: string; children: ReactNode; className?: string;
}) {
  return <section className={styles.panel + " " + className} aria-label={title}>
    <div className={styles.panelHeading}><div><h2>{title}</h2>{note && <p>{note}</p>}</div>
      {href && <Link href={href} aria-label={action + " " + title}>{action}<ArrowRight size={15} aria-hidden="true" /></Link>}
    </div>{children}
  </section>;
}

function Ranking({ rows, href, color = "blue", unit = "sertifikat" }: { rows: Point[]; href?: (label: string) => string | undefined; color?: string; unit?: string }) {
  const maximum = Math.max(1,...rows.map(row => row.count));
  return rows.length ? <ul className={styles.ranking}>{rows.map(row => {
    const destination = href?.(row.label);
    const content = <><span>{row.label}</span><strong>{number(row.count)}</strong>
      <span className={styles.barTrack} aria-hidden="true"><i data-color={color} style={{width:(row.count / maximum * 100) + "%"}} /></span></>;
    return <li key={row.label}>{destination ? <Link href={destination} aria-label={row.label + ", " + number(row.count) + " " + unit + ". Lihat data."}>{content}</Link> : <div>{content}</div>}</li>;
  })}</ul> : <p className={styles.empty}>Belum ada catatan untuk periode ini.</p>;
}

export default function LeadershipDashboard({ profile }: { profile: PortalProfile }) {
  const params = useSearchParams(), router = useRouter(), pathname = usePathname();
  const [pending, transition] = useTransition();
  const scope: Directorate = profile === "mrb" ? "mrb" : profile === "tk" ? "tk" :
    params.get("directorate") === "mrb" || params.get("directorate") === "tk" ? params.get("directorate") as Directorate : "";
  const year = deputySingleYear(params.get("year")), period = directorPeriodLabel(year);
  const query = new URLSearchParams({ directorate: scope, ...(year === "0" ? {years:"0"} : {year}) }).toString();
  const [result,setResult] = useState<{query:string;data?:Summary;error?:string}>();
  const [exporting,setExporting] = useState(false), [exportError,setExportError] = useState("");
  useEffect(() => {
    const abort = new AbortController();
    apiFetch("/api/analytics/executive?" + query, {cache:"no-store",signal:abort.signal}).then(async response => {
      const body = await response.json();
      if (!response.ok) throw Error(body.error || "Ringkasan belum dapat dimuat.");
      return body;
    }).then(data => {if (!abort.signal.aborted) setResult({query,data});})
      .catch(error => {if (!abort.signal.aborted) setResult({query,error:error.message});});
    return () => abort.abort();
  },[query]);
  const data = result?.query === query ? result.data : undefined;
  const error = result?.query === query ? result.error : undefined;
  const pages = pagesForProfile(profile,scope);
  const certificates = pages.find(page => page.slug === (profile === "mrb" ? "certificate-issued" : "certificates"))!;
  const operations = pages.find(page => page.slug === "operations")!;
  function detail(page: AnalysisPage, group: string, selectedYear = year, lab = "") {
    const chart = page.charts.find(chart => chart.group === group && !chart.source.kind) || page.charts[0];
    const url = new URL(directorDetailPath(page,chart,lab,selectedYear),"https://portal.invalid");
    url.searchParams.set("directorate",scope);
    return url.pathname + url.search;
  }
  function select(key: string,value: string) {
    const next = directorPeriodQuery(new URLSearchParams(params),key === "year" ? value : year);
    if (key !== "year") next.set(key,value);
    transition(() => router.replace(pathname + "?" + next,{scroll:false}));
  }
  async function exportReport() {
    setExporting(true);setExportError("");
    try {
      const response = await apiFetch("/api/analytics/executive/export?" + new URLSearchParams({directorate:scope,year:"2026"}),{cache:"no-store"});
      if (!response.ok) throw Error("Laporan belum dapat disiapkan.");
      const url = URL.createObjectURL(await response.blob()), link = document.createElement("a");
      link.href = url;link.download = "Rekap-SNSU.xlsx";document.body.append(link);link.click();link.remove();
      window.setTimeout(() => URL.revokeObjectURL(url),1000);
    } catch(cause) {setExportError(cause instanceof Error ? cause.message : "Laporan belum tersedia.");}
    finally {setExporting(false);}
  }
  const title = profile === "deputy" ? "Dashboard Deputi SNSU" : "Dashboard SNSU " + profile.toUpperCase();
  const lastMonthPartial = data && Number(data.cutoff.slice(8,10)) < new Date(Date.UTC(Number(data.cutoff.slice(0,4)),Number(data.cutoff.slice(5,7)),0)).getUTCDate();
  const monthlyNote = year === "0" ? "Bulan yang sama digabung dari seluruh tahun sumber." : year === data?.cutoff.slice(0,4)
    ? (lastMonthPartial ? "Bulan terakhir teramati belum mewakili bulan penuh. " : "") + "Data sampai pengesahan terakhir tercatat; bulan berikutnya belum tersedia."
    : "Distribusi menurut bulan pengesahan pada tahun " + period + ".";
  const monthly: MrbPlot | undefined = data && {id:"leadership-monthly",title:"Sertifikat menurut bulan",type:"line",unit:"sertifikat",
    note:monthlyNote,
    categories:months,series:deputyMonthlySeries(data.monthly,data.cutoff,year,scope)};
  const annual: MrbPlot | undefined = data && {id:"leadership-history",title:"Riwayat pengesahan sertifikat",type:"line",unit:"sertifikat",
    note:"Riwayat seluruh tahun sumber. Tahun terakhir dapat masih parsial.",
    categories:data.annual.map(row => String(row.year)),series:[
      ...(scope !== "tk" ? [{label:"MRB",color:"056992",values:data.annual.map(row => row.mrb)}] : []),
      ...(scope !== "mrb" ? [{label:"TK",color:"dc5b41",values:data.annual.map(row => row.tk)}] : []),
      ...(!scope && data.annual.some(row => row.unmapped) ? [{label:"Belum terpetakan",color:"63788b",values:data.annual.map(row => row.unmapped)}] : []),
    ]};
  const metrics = [
    {label:"Sertifikat disahkan",value:data?.certificates,icon:FileCheck2,note:"Menurut tanggal pengesahan",href:detail(certificates,"Tahun")},
    {label:"Permohonan terdaftar",value:data?.requests,icon:Layers3,note:"Menurut tahun daftar / sumber",href:detail(operations,"Jenis Layanan")},
    {label:"Dalam proses",value:data?.queue,icon:Workflow,note:"Status pada snapshot permohonan",href:detail(operations,"Status Analitik")},
    {label:"Pemilik eksternal unik",value:data?.customers,icon:Users,note:profile === "deputy" && !scope ? "Nama pemilik E · deduplikasi MRB–TK" : "Nama pemilik E · tahun pengesahan"},
  ];
  return <section className={styles.page} data-profile={profile} aria-label="Ringkasan pimpinan">
    <header className={styles.heading}>
      <div><p className={styles.eyebrow}>Data &amp; kinerja · {profile === "deputy" ? "Deputi SNSU" : "Direktur SNSU " + profile.toUpperCase()}</p>
        <h1>{title}</h1><p>Hasil layanan, cakupan sumber, dan rincian untuk ditinjau.</p></div>
      <div className={styles.controls} aria-busy={pending}>
        {profile === "deputy" && <label>Direktorat<select aria-label="Cakupan direktorat" value={scope} disabled={pending} onChange={event => select("directorate",event.target.value)}><option value="">Seluruh SNSU</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label>}
        <YearFilter value={year} years={data?.annual.map(row => row.year) || []} disabled={pending} onChange={value => select("year",value)} />
        <button className={styles.export} type="button" disabled={exporting} onClick={exportReport} title="Rekap lengkap sumber yang tersedia, termasuk seluruh tahun"><ArrowDownToLine size={16} aria-hidden="true" />{exporting ? "Menyiapkan…" : "Excel semua tahun"}</button>
      </div>
    </header>
    {exportError && <p role="alert" className={styles.error}>{exportError}</p>}
    {!data ? <p className={styles.loading} role={error ? "alert" : "status"}>{error || "Memuat ringkasan layanan…"}</p> : <div inert={pending} aria-busy={pending}>
      <div className={styles.context}><span><CalendarDays size={14} aria-hidden="true" /><strong>{period}</strong>{year === data.cutoff.slice(0,4) && <span className={styles.partial}>Periode berjalan</span>}</span>
        <span>Pengesahan terakhir tercatat <strong>{date(data.cutoff)}</strong></span>
        <span>Acuan status antrean <strong>{date(data.queueReference)}</strong></span></div>
      <div className={styles.metrics}>{metrics.map(({label,value,icon:Icon,note,href}) => <article key={label}>
        <div className={styles.metricLabel}><span>{label}</span><Icon size={18} aria-hidden="true" /></div>
        <strong>{number(value ?? 0)}</strong><small>{note}</small>
        {href && <Link href={href} aria-label={"Lihat data " + label}>Lihat data<ArrowRight size={14} aria-hidden="true" /></Link>}
      </article>)}</div>
      <div className={styles.mainGrid}>
        <Panel title={year === "0" ? "Sebaran bulan pengesahan" : "Perkembangan sertifikat"} note={period + " · menurut bulan pengesahan"} href={detail(certificates,"Tahun")} action="Rincian sertifikat">
          <div className={styles.trend}>{monthly && <MrbVisual plot={monthly} overview />}</div>
          <p className={styles.caption}>{monthlyNote}</p>
        </Panel>
        {profile === "deputy" && !scope ? <Panel title="Perbandingan direktorat" note={period + " · dua kohort layanan"} className={styles.sidePanel}>
          <div className={styles.directorates}>{data.directorates.filter(row => ["SNSU_MRB","SNSU_TK"].includes(row.code) || row.certificates || row.requests || row.queue || row.customers || row.amount || row.missingAmount).map(row => <article key={row.code} data-directorate={row.code}>
            <div><strong>{row.code.replace("SNSU_","SNSU ")}</strong>{["SNSU_MRB","SNSU_TK"].includes(row.code) && <button onClick={() => select("directorate",row.code === "SNSU_MRB" ? "mrb" : "tk")}>Tinjau<ArrowRight size={14} aria-hidden="true" /></button>}</div>
            <dl><div><dt>Sertifikat</dt><dd>{number(row.certificates)}</dd></div><div><dt>Permohonan</dt><dd>{number(row.requests)}</dd></div><div><dt>Dalam proses</dt><dd>{number(row.queue)}</dd></div></dl>
          </article>)}</div>
          <p className={styles.caption}>Sertifikat dan permohonan memakai dasar tanggal masing-masing.</p>
        </Panel> : <Panel title="Sertifikat per laboratorium" note={period + " · kelompok yang tercatat"} className={styles.sidePanel}>
          <Ranking rows={data.fields} color={scope === "tk" ? "orange" : "blue"} href={label => {
            const lab = laboratoriesFor(scope).find(lab => lab.label.toLowerCase() === label.toLowerCase());
            return lab ? detail(certificates,"Bidang",year,lab.field) : undefined;
          }} />
          <p className={styles.caption}>Daftar mengikuti laboratorium pada sertifikat yang disahkan.</p>
        </Panel>}
      </div>
      {profile === "mrb" && <Monitoring />}
      <div className={styles.secondaryGrid}>
        <Panel title={profile === "deputy" && !scope ? "Sertifikat per laboratorium" : "Jenis permohonan"} note={period}>
          <Ranking rows={profile === "deputy" && !scope ? data.fields : data.kinds} color={scope === "tk" ? "orange" : "blue"} unit={profile === "deputy" && !scope ? "sertifikat" : "permohonan"} />
        </Panel>
        <Panel title="Riwayat sertifikat" note={"Seluruh tahun sumber · " + data.cutoff.slice(0,4) + " masih parsial"} href={detail(certificates,"Tahun","0")}>
          <div className={styles.history}>{annual && <MrbVisual plot={annual} overview />}</div>
          {profile === "deputy" && !scope && <div className={styles.kinds}><h3>Jenis permohonan</h3><dl>{data.kinds.map(row => <div key={row.label}><dt>{row.label}</dt><dd>{number(row.count)}</dd></div>)}</dl><Link href={detail(operations,"Jenis Layanan")}>Rincian permohonan<ArrowRight size={14} aria-hidden="true" /></Link></div>}
        </Panel>
      </div>
      {profile === "mrb" && <div className={styles.resources}><MrbPerformance executive /></div>}
      <details className={styles.definitions}><summary>Sumber, definisi, dan tagihan pada sertifikat</summary>
        <ul>{data.notes.map(note => <li key={note}>{note}</li>)}</ul>
        <div className={styles.tableScroll} tabIndex={0} role="region" aria-label="Tagihan dan pelanggan menurut direktorat">
          <table><caption>{period} · tagihan tercatat pada sertifikat</caption><thead><tr><th scope="col">Direktorat</th><th scope="col">Pemilik eksternal unik</th><th scope="col">Tagihan tercatat</th></tr></thead>
            <tbody>{data.directorates.map(row => <tr key={row.code}><th scope="row">{row.code.replace("SNSU_","SNSU ")}</th><td>{number(row.customers)}</td>
              <td>{row.certificates === row.missingAmount ? "Belum tercatat" : "Rp " + number(row.amount)}{row.missingAmount > 0 && <small>{number(row.missingAmount)} nilai tagihan belum tersedia</small>}</td></tr>)}</tbody>
          </table>
        </div>
      </details>
    </div>}
  </section>;
}

function Monitoring() {
  const page = pagesForProfile("mrb").find(page => page.slug === "turnaround-time")!;
  const revisionPage = pagesForProfile("mrb").find(page => page.slug === "certificate-accuracy")!;
  const cards = [
    {page,option:page.charts.find(chart => chart.id === "postponed-Bidang")!,label:"Pengunduran target selesai"},
    {page:revisionPage,option:revisionPage.charts.find(chart => chart.id === "validated-revisi-lab")!,label:"Aktivitas revisi tercatat"},
  ];
  return <section className={styles.monitoring} aria-labelledby="leadership-monitoring"><div className={styles.sectionHeading}><h2 id="leadership-monitoring">Pemantauan layanan MRB</h2><p>SPARTA 2026 · kejadian dan aktivitas pada sumber</p></div>
    <div className={styles.secondaryGrid}>{cards.map(card => <AttentionCard key={card.option.id} {...card} />)}</div>
  </section>;
}

function AttentionCard({page,option,label}: {page:AnalysisPage;option:AnalysisOption;label:string}) {
  const query = new URLSearchParams({...Object.fromEntries(Object.entries(analysisSource(option,"","2026")).map(([key,value]) => [key,String(value)])),group:option.group,pageSize:"5"}).toString();
  const [result,setResult] = useState<{chart?:Chart;error?:string}>();
  useEffect(() => {
    const abort = new AbortController();
    apiFetch("/api/table-view?" + query,{cache:"no-store",signal:abort.signal}).then(async response => {
      const body = await response.json();if (!response.ok) throw Error(body.error || "Data belum tersedia.");return body;
    }).then(body => {if (!abort.signal.aborted) setResult({chart:body.chart});})
      .catch(error => {if (!abort.signal.aborted) setResult({error:error.message});});
    return () => abort.abort();
  },[query]);
  return <Panel title={label} note="2026 · per laboratorium" href={directorDetailPath(page,option,"","2026")}>
    {result?.error ? <p role="alert" className={styles.error}>{result.error}</p> : !result?.chart ? <p role="status">Memuat pemantauan…</p> : <div className={styles.attentionChart}><Diagram chart={result.chart} /></div>}
  </Panel>;
}

"use client";
import Link from "./PortalRouting";
import { useRouter, useSearchParams } from "./PortalRouting";
import type { ReactNode } from "react";
import { FileText, Users, Wrench, ClipboardCheck, ArrowRight } from "lucide-react";
import { sistuDate } from "../lib/sistu";
import { environmentGroups, environmentRooms, objectLabels, type OverviewSummary } from "../lib/sistu-overview";
import { AggregateEnvironmentPlot, CountBars } from "./SistuCharts";
import SistuCapabilityInsights from "./SistuCapabilityInsights";
import SistuWorkInsights from "./SistuWorkInsights";
import SistuSubscopes from "./SistuSubscopes";
import SistuSubscopeMappings from "./SistuSubscopeMappings";
import SistuMaintenanceSummary from "./SistuMaintenanceSummary";
import { sistuScopeHref } from "../lib/sistu-subscopes";
import styles from "./sistu.module.css";
import layout from "./workspace-layout.module.css";

export default function SistuRecap({ data, year, lab, operational = false, onMappingSaved, filters }: { data: OverviewSummary; year: string; lab: string; operational?: boolean; onMappingSaved?: () => void; filters?: ReactNode }) {
 const params = useSearchParams(), router = useRouter();
 const displayYear = year === "0" ? "Semua tahun" : year;
 const view = ["insight", "subscopes", "monitor", "capabilities", "records", ...(operational ? ["mappings"] : [])].includes(params.get("recap") || "") ? params.get("recap")! : operational ? "insight" : "subscopes", roomChoice = params.get("space") || "";
 function select(key: string, value: string) { const q = new URLSearchParams(params); q.set(key, value); router.replace("/sistu/overview?" + q, { scroll: false }); }
 function setView(value: string) { select("recap", value); }
 const rooms = environmentRooms(data.environment, data.labs), room = rooms.some(r => r.key === roomChoice) ? roomChoice : rooms[0]?.key || "";
 const groups = environmentGroups(data.environment, room);
 const total = (key: "equipment" | "personnel" | "documents" | "unknownCondition") => data.labs.reduce((n, l) => n + l[key], 0);
 const env = groups.flatMap(g => g.rows);
 const coverage = data.coverage || [], kinds = [...new Set(coverage.map(r => r.kind))];
 const serviceRows = data.subscopes?.rows || [];
 const serviceMax = serviceRows.reduce((maximum, row) => Math.max(maximum, row.services.requests, row.services.certificates), 1);
 const views = [["insight", "Ringkasan"], ["subscopes", "Sublingkup"], ["monitor", "Pantauan lab"], ["capabilities", "Kapabilitas"], ["records", "Cakupan rekaman"], ...(operational ? [["mappings", "Pemetaan"]] : [])];
 function tabKey(key: string, current: number) { const next = key === "Home" ? 0 : key === "End" ? views.length - 1 : key === "ArrowRight" ? (current + 1) % views.length : key === "ArrowLeft" ? (current + views.length - 1) % views.length : -1; if (next < 0) return false; setView(views[next][0]); document.getElementById("recap-tab-" + views[next][0])?.focus(); return true; }
 return <>
  <div className={filters ? styles.recapToolbar : styles.recapNav}>
    <div className={styles.overviewTabs} role="tablist" aria-label="Tampilan rekap Sistu">{views.map(([key, label], i) => <button key={key} id={"recap-tab-" + key} role="tab" tabIndex={view === key ? 0 : -1} aria-selected={view === key} aria-controls={"recap-panel-" + key} onKeyDown={event => { if (tabKey(event.key, i)) event.preventDefault(); }} onClick={() => setView(key)}>{label}</button>)}</div>
    {filters}
  </div>
  <div role="tabpanel" id="recap-panel-insight" aria-labelledby="recap-tab-insight" hidden={view !== "insight"}>
   <div className={styles.overviewLayout}>
     <section className={layout.panel} aria-label="Layanan per sublingkup">
       <div className={styles.insightHeading}><div><h2>Layanan per sublingkup</h2><p>{displayYear} · permohonan menurut tanggal daftar, sertifikat menurut tanggal pengesahan</p></div></div>
       {data.subscopes && <div className={styles.sourceCoverage}><span>Cutoff sumber <strong>{sistuDate(data.subscopes.periods.sourceCutoff)}</strong></span><span>Permohonan terakhir <strong>{sistuDate(data.subscopes.periods.requestThrough)}</strong></span><span>Pengesahan terakhir <strong>{sistuDate(data.subscopes.periods.certificateThrough)}</strong></span></div>}
       {serviceRows.length ? <>
         <div className={styles.serviceLegend}><span data-series="requests">Permohonan masuk</span><span data-series="certificates">Sertifikat terbit</span><small>Skala bersama 0–{serviceMax.toLocaleString("id-ID")}</small></div>
         <dl className={styles.serviceComparison}>{serviceRows.map(row => <div key={row.laboratoryId + row.code}>
           <dt>{data.labs.length > 1 ? row.laboratoryName + " · " + row.name : row.name}</dt>
           <dd>{(["requests", "certificates"] as const).map(key => <span className={styles.serviceBar} data-series={key} key={key}>
             <span className={styles.serviceTrack} aria-hidden="true"><i style={{ width: row.services[key] / serviceMax * 100 + "%" }} /></span>
             <strong><span className={styles.srOnly}>{key === "requests" ? "Permohonan: " : "Sertifikat: "}</span>{row.services[key].toLocaleString("id-ID")}</strong>
           </span>)}</dd>
         </div>)}</dl>
         <button type="button" className={styles.insightFooter} onClick={() => setView("subscopes")}>Lihat data layanan<ArrowRight size={15} aria-hidden="true" /></button>
       </> : <p className={styles.empty}>Belum ada data layanan pada tahun dan sublingkup ini.</p>}
     </section>
     <section className={`${layout.panel} ${styles.inventorySnapshot}`} aria-label="Gambaran laboratorium">
       <div className={styles.insightHeading}><div><h2>Gambaran laboratorium</h2><p>Identitas aktif · seluruh tahun sumber</p></div></div>
       <div className={styles.insightTotals}>
    {[{label:"Peralatan",value:total("equipment"),note:`${total("unknownCondition").toLocaleString("id-ID")} kondisi belum tercatat`,icon:Wrench,module:"equipment"},{label:"Dokumen",value:total("documents"),note:"Dokumen dalam katalog",icon:FileText,module:"documents"},{label:"Personel",value:total("personnel"),note:"Profil yang tercatat",icon:Users,module:"personnel"},{label:"Rekaman draf",value:coverage.filter(r=>r.state==="DRAFT").reduce((n,r)=>n+r.count,0),note:"Seluruh jenis rekaman",icon:ClipboardCheck,module:""}].map(({label,value,note,icon:Icon,module})=><article className={styles.insightCard} key={label}><div className={styles.insightCardLabel}><span>{label}</span><Icon size={18} aria-hidden="true" /></div><strong>{value.toLocaleString("id-ID")}</strong><small>{note}</small>{operational && (module ? <Link href={sistuScopeHref(module,params,{lab})} aria-label={"Lihat data "+label.toLowerCase()}>Lihat data<ArrowRight size={14} aria-hidden="true" /></Link> : <button onClick={()=>setView("records")}>Lihat cakupan<ArrowRight size={14} aria-hidden="true" /></button>)}</article>)}
       </div>
     </section>
   </div>
  </div>
  <div role="tabpanel" id="recap-panel-subscopes" aria-labelledby="recap-tab-subscopes" hidden={view !== "subscopes"}><SistuSubscopes data={data.subscopes} year={year} lab={lab} operational={operational} presentation={operational ? "combined" : "management"} /></div>
  <div role="tabpanel" id="recap-panel-monitor" aria-labelledby="recap-tab-monitor" hidden={view !== "monitor"}>
   <section className={styles.overviewPanel}><div className={styles.sectionHead}><h3>Rentang pengamatan lingkungan · {displayYear}</h3>{rooms.length > 0 && <label className={styles.roomPicker}>Ruang pengamatan<select value={room} onChange={e => select("space", e.target.value)}>{rooms.map(r => <option value={r.key} key={r.key}>{r.label}</option>)}</select></label>}</div>
    {groups.length ? <div className={styles.chartGrid}>{groups.map(g => <AggregateEnvironmentPlot key={g.key} rows={g.rows} />)}</div> : <p className={styles.empty}>Belum ada pengamatan terstruktur pada tahun ini.</p>}
    {operational && <Link href={sistuScopeHref("environment", params, { lab, year, ...(env[0] ? { room: env[0].room, parameter: env[0].parameter } : {}) })}>Buka pengamatan →</Link>}
   </section>
   <SistuWorkInsights data={data.works} year={displayYear} />
   {operational && <div className={styles.actions}><Link href={sistuScopeHref("equipment", params, { lab, year, view: "insitu" })}>Buka Insitu →</Link><Link href={sistuScopeHref("quality", params, { lab, year })}>Buka tindakan mutu →</Link></div>}
   <section className={styles.overviewPanel}><CountBars title="Jadwal kalibrasi berikutnya" unit="jadwal terakhir per fungsi alat · seluruh tahun jadwal" rows={data.schedule.map(r => ({ label: String(r.year), count: r.count }))} />{operational && <Link href={sistuScopeHref("equipment", params, { lab })}>Buka peralatan →</Link>}</section>
   {!operational && <SistuMaintenanceSummary lab={lab} year={year} directorate={params.get("directorate") || ""} />}
  </div>
  <div role="tabpanel" id="recap-panel-capabilities" aria-labelledby="recap-tab-capabilities" hidden={view !== "capabilities"}><SistuCapabilityInsights data={data.capabilities} year={year} />{operational && <Link href={sistuScopeHref("capabilities", params, { lab })}>Buka kapabilitas &amp; metode →</Link>}</div>
  <div role="tabpanel" id="recap-panel-records" aria-labelledby="recap-tab-records" hidden={view !== "records"}>
   <section className={styles.overviewPanel}><h3>Rekaman tersedia · Semua tahun</h3><figure className={styles.coverageFigure}><figcaption className={styles.srOnly}>Identitas aktif menurut status pencatatan</figcaption>{kinds.length ? <div className={styles.coverageRows}>{kinds.map(kind => { const rows = coverage.filter(r => r.kind === kind), all = rows.reduce((n, r) => n + r.count, 0), drafts = rows.filter(r => r.state === "DRAFT").reduce((n, r) => n + r.count, 0); return <div key={kind} className={styles.coverageRow}><span>{objectLabels[kind] || kind}</span><span className={styles.coverageTrack} role="img" aria-label={`${all} identitas; ${drafts} draf; ${all - drafts} dicatat`}><i style={{ width: drafts / all * 100 + "%" }} /><b style={{ width: (all - drafts) / all * 100 + "%" }} /></span><span><strong>{all}</strong><small>{drafts} draf · {all - drafts} dicatat</small></span></div>; })}</div> : <p className={styles.empty}>Belum ada rekaman Sistu pada cakupan ini.</p>}<div className={styles.coverageLegend}><span><i />Draf</span><span><b />Dicatat</span></div></figure></section>
   <section className={styles.overviewPanel}><CountBars title={"Bukti personel · " + displayYear} unit="profil; kelompok bukti dapat tumpang tindih" rows={[{ label: "Profil · seluruh tahun", count: total("personnel") }, { label: "Dengan evaluasi · " + displayYear, count: data.labs.reduce((n, l) => n + l.withEvaluation, 0) }, { label: "Dengan pelatihan · " + displayYear, count: data.labs.reduce((n, l) => n + l.withTraining, 0) }]} /></section>
  </div>

  {operational && <div role="tabpanel" id="recap-panel-mappings" aria-labelledby="recap-tab-mappings" hidden={view !== "mappings"}>{view === "mappings" && (lab && data.subscopes ? <SistuSubscopeMappings key={lab} lab={lab} options={data.subscopes.options} onSaved={onMappingSaved} /> : <p className={styles.empty}>Pilih laboratorium untuk meninjau pemetaan.</p>)}</div>}
 </>;
}

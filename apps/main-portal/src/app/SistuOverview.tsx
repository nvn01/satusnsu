"use client";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState, useTransition } from "react";
import { apiFetch } from "../lib/portal-api";
import { defaultSistuLab, sistuDate } from "../lib/sistu";
import { changeLabels, objectLabels, recentHref, type OverviewSummary, type Workbench } from "../lib/sistu-overview";
import { useSistuRequest } from "../lib/use-sistu";
import { usePortalAccount } from "./PortalAccount";
import SistuRecap from "./SistuRecap";
import SistuInfo from "./SistuInfo";
import { History, Upload, ClipboardPen, Wrench, Users, ShieldCheck, ChevronDown } from "lucide-react";
import { changeSubscopeFilter, preserveSubscopeHref, scopeParameters } from "../lib/sistu-subscopes";
import { SubscopeFilters } from "./SistuSubscopes";
import { WorkspaceHeading } from "./WorkspaceLayout";
import styles from "./sistu.module.css";

export default function SistuOverview() {
 const { user } = usePortalAccount(), params = useSearchParams(), router = useRouter();
 const lab = params.get("lab") || defaultSistuLab(user?.profile, user?.laboratories), year = params.get("year") || "2026";
 const [pending, transition] = useTransition(), [downloading, setDownloading] = useState(false), [notice, setNotice] = useState(""), [refresh, setRefresh] = useState(0);
 const [expanded,setExpanded] = useState(false);
 const [actionsOpen,setActionsOpen] = useState(false);
 const summary = useSistuRequest<OverviewSummary>("/api/sistu/summary?" + new URLSearchParams({ lab, year, ...scopeParameters(params) }), refresh);
 const bench = useSistuRequest<Workbench>("/api/sistu/workbench?" + new URLSearchParams({ lab }));
 const selected = summary.data?.laboratories.find(l => l.id === lab || l.code === lab);
 function filter(key: string, value: string) { const q = changeSubscopeFilter(params.toString(), key, value); if (key !== "lab") q.set("lab", selected?.id || lab); transition(() => router.replace("/sistu/overview?" + q, { scroll: false })); }
 async function download() {
  setDownloading(true); setNotice("");
  try { const res = await apiFetch("/api/sistu/report?" + new URLSearchParams({ lab }), { credentials: "same-origin", cache: "no-store" }); if (!res.ok) { const body = await res.json(); throw new Error(body.error || "Indeks belum dapat diunduh."); } const url = URL.createObjectURL(await res.blob()), a = document.createElement("a"); a.href = url; a.download = "indeks-bukti-sistu.xlsx"; document.body.append(a); a.click(); a.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000); setNotice("Unduhan indeks bukti seluruh tahun sumber dimulai."); }
  catch (e) { setNotice(e instanceof Error ? e.message : "Unduhan belum tersedia."); } finally { setDownloading(false); }
 }
 return <section className={styles.page} aria-label="Ringkasan kerja Sistu">
  <WorkspaceHeading title="Ringkasan Sistu" context={selected ? `Sistu · ${selected.name}` : "Sistu · Ruang kerja laboratorium"}
    description="Layanan, rekaman laboratorium, dan pekerjaan yang perlu ditinjau."
    tools={<>
  {summary.data && summary.data.laboratories.filter(l => l.canEdit).length > 1 && <label>Laboratorium<select value={selected?.id || lab} onChange={e => filter("lab", e.target.value)}>{summary.data.laboratories.filter(l => l.canEdit).map(l => <option key={l.id} value={l.id}>{l.name}</option>)}</select></label>}
  {selected?.canEdit && <div className={styles.overviewActionBar}>
   <Link className={styles.primary} href={preserveSubscopeHref("/sistu/environment?"+new URLSearchParams({lab,new:"1"}),params)}><ClipboardPen size={16} aria-hidden="true" />Catat pengamatan</Link>
   <button className={`${styles.button} ${styles.mobileActionToggle}`} type="button" aria-expanded={actionsOpen} aria-controls="sistu-quick-actions" onClick={()=>setActionsOpen(open=>!open)}>Tindakan lain<ChevronDown size={15} aria-hidden="true" /></button>
   <nav id="sistu-quick-actions" className={styles.dailyActions} data-expanded={actionsOpen} aria-label="Pekerjaan laboratorium">
   <Link href={preserveSubscopeHref("/sistu/documents?"+new URLSearchParams({lab,new:"1"}),params)}><Upload size={16} aria-hidden="true" />Unggah dokumen</Link>
   <Link href={preserveSubscopeHref("/sistu/equipment?"+new URLSearchParams({lab}),params)}><Wrench size={16} aria-hidden="true" />Peralatan</Link>
   <Link href={preserveSubscopeHref("/sistu/personnel?"+new URLSearchParams({lab}),params)}><Users size={16} aria-hidden="true" />Personel</Link>
   <Link href={preserveSubscopeHref("/sistu/quality?"+new URLSearchParams({lab}),params)}><ShieldCheck size={16} aria-hidden="true" />Tindakan mutu</Link>
   </nav>
  </div>}
  </>} />
  {notice && <p className={styles.notice} role="status">{notice}</p>}
  {summary.error ? <p className={styles.error} role="alert">{summary.error}</p> : !summary.data ? <p role="status">Memuat rekap Sistu…</p> :
    <SistuRecap data={summary.data} year={year} lab={selected?.id || lab} operational onMappingSaved={() => { setNotice("Pemetaan sublingkup tersimpan beserta riwayatnya."); setRefresh(n => n + 1); }}
      filters={<SubscopeFilters options={summary.data.subscopes?.options || []} lab={selected?.id || lab} pending={pending} onChange={filter} compact><label>Tahun data sumber<select value={year} disabled={pending} onChange={e => filter("year", e.target.value)}>{[...new Set([0, Number(year), 2026, ...summary.data.years || []])].sort((a, b) => b - a).map(y => <option key={y} value={y}>{y === 0 ? "Semua tahun" : y}</option>)}</select></label></SubscopeFilters>} />}
  <section className={styles.workQueue} aria-labelledby="sistu-work-queue">
   <div className={styles.sectionHead}><div><h2 id="sistu-work-queue">Rekaman untuk ditinjau <span className={styles.countBadge}>{bench.data?.reviewTotal.toLocaleString("id-ID") ?? "—"}</span></h2><p className={styles.note}>Seluruh tahun dan sublingkup laboratorium · tidak mengikuti filter rekap di atas</p></div></div>
   {bench.error ? <p className={styles.error} role="alert">{bench.error}</p> : !bench.data ? <p role="status">Memuat pekerjaan…</p> : bench.data.review.length ? <>
    <div className={styles.registerScroll}><table className={styles.table}><thead><tr><th scope="col">Rekaman / jenis</th><th scope="col">Alasan tinjauan</th><th scope="col">Aksi</th></tr></thead><tbody>{bench.data.review.slice(0,expanded ? 8 : 4).map(r=><tr key={r.id}><td><strong>{r.title}</strong><small>{objectLabels[r.kind] || r.kind}{r.year ? " · sumber "+r.year : ""}</small></td><td data-label="Alasan tinjauan">{r.reason}</td><td><Link className={styles.button} aria-label={"Tinjau "+r.title} href={preserveSubscopeHref(r.href,params)}>Tinjau →</Link></td></tr>)}</tbody></table></div>
    {bench.data.review.length>4 && <button type="button" className={styles.quiet} aria-expanded={expanded} onClick={()=>setExpanded(value=>!value)}>{expanded ? "Ringkas daftar" : "Lihat contoh pekerjaan lainnya"}</button>}
    <p className={styles.note}>Pratinjau hingga {expanded ? 8 : 4} rekaman. Buka menu masing-masing untuk daftar lengkap.</p>
   </> : <p className={styles.empty}>Tidak ada rekaman yang memenuhi kriteria tinjauan pencatatan ini.</p>}
  </section>
  <div className={styles.overviewUtilities}><SistuInfo label="Riwayat pencatatan" title="Perubahan pencatatan Sistu" icon={History}>{bench.error ? <p className={styles.error} role="alert">{bench.error}</p> : !bench.data ? <p role="status">Memuat perubahan…</p> : bench.data.recent.length ? <ul className={styles.overviewQueue}>{bench.data.recent.map(r => <li key={r.id}><div><small>{sistuDate(r.recordedAt)} · {r.actor}</small><strong>{r.title}</strong><p>{changeLabels[r.kind] || "Rekaman diperbarui"}</p></div><Link href={preserveSubscopeHref(recentHref(r), params)} aria-label={"Buka perubahan " + r.title}>Buka →</Link></li>)}</ul> : <p className={styles.empty}>Belum ada perubahan pengguna yang tercatat.</p>}</SistuInfo><button className={styles.button} onClick={download} disabled={downloading || !bench.data}>{downloading ? "Menyiapkan indeks…" : "Indeks bukti · Excel"}</button></div>
 </section>;
}

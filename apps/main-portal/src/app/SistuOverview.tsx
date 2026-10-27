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
import { ClipboardList, History } from "lucide-react";
import { changeSubscopeFilter, preserveSubscopeHref, scopeParameters } from "../lib/sistu-subscopes";
import { SubscopeFilters } from "./SistuSubscopes";
import styles from "./sistu.module.css";

export default function SistuOverview() {
 const { user } = usePortalAccount(), params = useSearchParams(), router = useRouter();
 const lab = params.get("lab") || defaultSistuLab(user?.profile, user?.laboratories), year = params.get("year") || "2026";
 const [pending, transition] = useTransition(), [downloading, setDownloading] = useState(false), [notice, setNotice] = useState(""), [refresh, setRefresh] = useState(0);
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
  <div className={styles.scope}><div className={styles.breadcrumb}><Link href="/">Ruang kerja lab</Link><span aria-hidden="true">/</span><strong>{selected?.name || "Laboratorium"}</strong></div>{summary.data && summary.data.laboratories.filter(l => l.canEdit).length > 1 && <label>Laboratorium<select value={selected?.id || lab} onChange={e => filter("lab", e.target.value)}>{summary.data.laboratories.filter(l => l.canEdit).map(l => <option key={l.id} value={l.id}>{l.name}</option>)}</select></label>}</div>
  <div className={styles.toolbar}><p className={styles.muted}>Tinjau rekaman, pantau pengamatan, dan telusuri bukti lab.</p><div className={styles.actions}><SistuInfo label="Riwayat pencatatan" title="Perubahan pencatatan Sistu" icon={History}><p className={styles.note}>Waktu pencatatan aplikasi · bukan tanggal kegiatan.</p>{bench.error ? <p className={styles.error} role="alert">{bench.error}</p> : !bench.data ? <p role="status">Memuat perubahan…</p> : bench.data.recent.length ? <ul className={styles.overviewQueue}>{bench.data.recent.map(r => <li key={r.id}><div><small>{sistuDate(r.recordedAt)} · {r.actor}</small><strong>{r.title}</strong><p>{changeLabels[r.kind] || "Rekaman diperbarui"}</p></div><Link href={preserveSubscopeHref(recentHref(r), params)} aria-label={"Buka perubahan " + r.title}>Buka →</Link></li>)}</ul> : <p className={styles.empty}>Belum ada perubahan pengguna yang tercatat. Impor arsip awal tidak ditampilkan sebagai aktivitas pengguna.</p>}</SistuInfo><div><button className={styles.button} onClick={download} disabled={downloading || !bench.data}>{downloading ? "Menyiapkan indeks…" : "Indeks bukti · Excel"}</button><small className={styles.downloadHint}>Seluruh tahun sumber · indeks tautan dan versi</small></div></div></div>
  {notice && <p className={styles.notice} role="status">{notice}</p>}
  <section className={styles.reviewPanel}><div><h2>Perlu ditinjau{bench.data && <span>{bench.data.reviewTotal} rekaman</span>}</h2><p className={styles.note}>Lintas modul · seluruh tahun sumber · draf memerlukan tinjauan pemilik sumber.</p></div><SistuInfo label="Tinjau rekaman" title="Perlu ditinjau" icon={ClipboardList}>{bench.error ? <p className={styles.error} role="alert">{bench.error}</p> : !bench.data ? <p role="status">Memuat tinjauan…</p> : bench.data.review.length ? <><ul className={styles.overviewQueue}>{bench.data.review.map(r => <li key={r.id}><div><small>{objectLabels[r.kind] || r.kind}{r.year ? " · sumber " + r.year : ""}</small><strong>{r.title}</strong><p>{r.reason}</p></div><Link aria-label={"Buka " + r.title} href={preserveSubscopeHref(r.href, params)}>Buka →</Link></li>)}</ul><p className={styles.note}>Maksimal lima objek dari berbagai jenis rekaman. Menunggu verifikasi didahulukan; draf bukan pernyataan terlambat atau tidak layak. Daftar lengkap ada di menu masing-masing.</p></> : <p className={styles.empty}>Tidak ada rekaman yang memenuhi kriteria tinjauan ini. Kondisi teknis tetap mengikuti bukti dan keputusan lab.</p>}</SistuInfo></section>
  <div className={styles.recapHeader}><h2>Rekap lab</h2></div>
  <div className={styles.filterBar}><SubscopeFilters options={summary.data?.subscopes?.options || []} lab={selected?.id || lab} pending={pending || !summary.data} onChange={filter}><label>Tahun data sumber<select value={year} disabled={pending} onChange={e => filter("year", e.target.value)}>{[...new Set([0, Number(year), 2026, ...summary.data?.years || []])].sort((a, b) => b - a).map(y => <option key={y} value={y}>{y === 0 ? "Semua tahun" : y}</option>)}</select></label></SubscopeFilters></div>
  {summary.error ? <p className={styles.error} role="alert">{summary.error}</p> : !summary.data ? <p role="status">Memuat rekap Sistu…</p> : <SistuRecap data={summary.data} year={year} lab={selected?.id || lab} operational onMappingSaved={() => { setNotice("Pemetaan sublingkup tersimpan beserta riwayatnya."); setRefresh(n => n + 1); }} />}
 </section>;
}

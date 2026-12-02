"use client";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState, useTransition, type FormEvent } from "react";
import { ArrowRight, ClipboardPen, FileText, FolderOpen, History, ListChecks, Search, Truck, Wrench } from "lucide-react";
import { defaultSistuLab, filterAssets, filterDocuments, parameterLabels, sistuDate, type SistuCatalog, type SistuLab } from "../lib/sistu";
import { changeLabels, objectLabels, recentHref, type OverviewSummary, type Workbench } from "../lib/sistu-overview";
import { changeSubscopeFilter, sistuScopeHref, scopeParameters } from "../lib/sistu-subscopes";
import { inventoryReviewQuery, type WorkList } from "../lib/sistu-works";
import { sistuDownload, useSistuRequest } from "../lib/use-sistu";
import { usePortalAccount } from "./PortalAccount";
import SistuRecap from "./SistuRecap";
import SistuCalibrationOverview from "./SistuCalibrationOverview";
import SistuInfo from "./SistuInfo";
import { SubscopeFilters } from "./SistuSubscopes";
import { WorkspaceHeading } from "./WorkspaceLayout";
import styles from "./sistu.module.css";

export default function SistuOverview() {
  const { user } = usePortalAccount(), params = useSearchParams(), router = useRouter();
  const [pending, transition] = useTransition();
  const workspaces = useSistuRequest<{ laboratories: SistuLab[] }>("/api/sistu/workspaces");
  const labs = workspaces.data?.laboratories.filter(lab => lab.canEdit) ?? [];
  const lab = params.get("lab") || labs[0]?.id || defaultSistuLab(user?.profile, user?.laboratories);
  const selected = labs.find(item => item.id === lab || item.code === lab);
  const recap = params.has("recap") || params.get("view") === "recap";
  const query = (params.get("q") || "").trim().slice(0, 200);

  function changeLab(value: string) {
    const next = changeSubscopeFilter(params.toString(), "lab", value);
    transition(() => router.replace("/sistu/overview?" + next, { scroll: false }));
  }

  return <section className={styles.page} aria-label="Sistu">
    <WorkspaceHeading title={recap ? "Rekap lab" : "Ruang kerja lab"}
      context={selected ? "Sistu · " + selected.name : "Sistu · Laboratorium"}
      description={recap ? "Lihat layanan, kondisi ruangan, jadwal alat, dan kelengkapan rekaman per lingkup." : "Temukan bukti, pantau peralatan, dan lanjutkan pekerjaan lab."}
      tools={labs.length > 1 ? <label>Laboratorium<select value={selected?.id ?? ""} disabled={pending} onChange={event => changeLab(event.target.value)}>
        <option value="" disabled>Pilih laboratorium</option>
        {labs.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </select></label> : undefined} />
    {workspaces.error ? <p className={styles.error} role="alert">{workspaces.error}</p> :
      !workspaces.data ? <p role="status">Memuat ruang kerja…</p> :
      !selected ? <p className={styles.empty}>{labs.length ? <>Laboratorium pada tautan ini tidak tersedia. <Link href={"/sistu/overview?" + new URLSearchParams({ lab: labs[0].id })}>Buka {labs[0].name} →</Link></> : "Belum ada ruang kerja lab yang dapat dikelola oleh akun ini."}</p> :
      recap ? <LabRecap key={selected.id} lab={selected.id} /> : <LabHome key={selected.id} lab={selected.id} query={query} calibrationPilot={selected.code === "SNSU-MASSA"} />}
  </section>;
}

function LabHome({ lab, query, calibrationPilot }: { lab: string; query: string; calibrationPilot: boolean }) {
  const params = useSearchParams(), router = useRouter();
  const [expanded, setExpanded] = useState(false);
  const bench = useSistuRequest<Workbench>(query ? null : "/api/sistu/workbench?" + new URLSearchParams({ lab }));
  const quality = useSistuRequest<WorkList>(query ? null : "/api/sistu/works?" + new URLSearchParams({ lab, kind: "QUALITY", q: inventoryReviewQuery }));
  const href = (module: string, patch: Record<string, string> = {}) => sistuScopeHref(module, params, { lab, year: "", subscope: "", measurement: "", ...patch });

  function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const q = String(new FormData(event.currentTarget).get("q") || "").trim();
    router.push(href("overview", { q }), { scroll: false });
  }

  return <>
    <form className={styles.homeSearch} role="search" aria-label="Cari rekaman lab" key={query} onSubmit={search}>
      <label htmlFor="sistu-home-search">Cari dokumen, alat, atau kegiatan insitu</label>
      <div className={styles.homeSearchRow}>
        <div><Search size={19} aria-hidden="true" /><input id="sistu-home-search" name="q" type="search" maxLength={200} defaultValue={query} placeholder="Berkas, nomor seri, atau order" /></div>
        <button className={styles.primary}>Cari</button>
      </div>
      <p>Gunakan kode berkas, nomor seri alat, atau nomor berita acara.</p>
    </form>
    {query ? <LabSearchResults lab={lab} query={query} /> : <>
      <section className={styles.homeTasks} aria-labelledby="sistu-tasks">
        <h2 id="sistu-tasks">Mulai kerja</h2>
        <div className={styles.taskGrid}>
          {[
            { label: "Catat kondisi ruangan", detail: "Isi waktu dan hasil ukur suhu, kelembapan, atau parameter lain.", hint: "Hasil pengamatan", icon: ClipboardPen, url: href("environment", { new: "1" }) },
            { label: "Cari alat & kalibrasi", detail: "Cek nomor seri, lokasi, jadwal, dan sertifikat alat.", hint: "Jadwal & bukti", icon: Wrench, url: href("equipment") },
            { label: "Alat keluar & kembali", detail: "Catat pemeriksaan alat dan tautkan berita acara di kegiatan insitu.", hint: "Kegiatan insitu", icon: Truck, url: href("equipment", { view: "insitu" }) },
            { label: "Cari formulir & bukti", detail: "Telusuri nama berkas atau folder yang biasa Anda buka di Drive.", hint: "Folder & berkas", icon: FolderOpen, url: href("documents") },
          ].map(({ label, detail, hint, icon: TaskIcon, url }) => <Link key={label} href={url} className={styles.taskCard}>
            <span className={styles.taskIcon}><TaskIcon size={20} aria-hidden="true" /></span>
            <strong>{label}</strong><span>{detail}</span><small className={styles.taskHint}>{hint}</small><ArrowRight className={styles.taskArrow} size={17} aria-hidden="true" />
          </Link>)}
        </div>
      </section>
      {calibrationPilot && <SistuCalibrationOverview lab={lab} />}
      <div className={styles.homeLower}>
        <section className={styles.homePanel} aria-labelledby="sistu-work-queue">
          <div className={styles.sectionHead}><div>
            <h2 id="sistu-work-queue">Perlu ditinjau {bench.data && <span className={styles.countBadge}>{bench.data.reviewTotal.toLocaleString("id-ID")}</span>}</h2>
            <p className={styles.note}>Pemeriksaan rekaman lab dari semua tahun.</p>
          </div></div>
          {bench.error ? <p className={styles.error} role="alert">{bench.error}</p> : !bench.data ? <p role="status">Memuat pekerjaan…</p> : bench.data.review.length ? <>
            <ul className={styles.homeList}>{bench.data.review.slice(0, expanded ? 8 : 4).map(item => <li key={item.id}>
              <div><strong>{item.kind === "ENVIRONMENT" ? item.room + " · " + (parameterLabels[item.parameter] || item.parameter) : item.title}</strong>
                <small>{objectLabels[item.kind] || item.kind}{item.year ? " · sumber " + item.year : ""} · {item.reason}</small></div>
              <Link aria-label={"Tinjau " + item.title} href={item.href}>Tinjau <ArrowRight size={15} aria-hidden="true" /></Link>
            </li>)}</ul>
            {bench.data.review.length > 4 && <button type="button" className={styles.quiet} aria-expanded={expanded} onClick={() => setExpanded(value => !value)}>{expanded ? "Ringkas daftar" : "Tampilkan empat rekaman lagi"}</button>}
            <p className={styles.note}>Menampilkan {Math.min(bench.data.review.length, expanded ? 8 : 4)} dari {bench.data.reviewTotal.toLocaleString("id-ID")}. Daftar lengkap ada di menu tiap jenis rekaman.</p>
          </> : <p className={styles.empty}>Belum ada rekaman yang perlu ditinjau.</p>}
        </section>
        <aside className={styles.homePanel} aria-labelledby="sistu-work-tools">
          <h2 id="sistu-work-tools">Buka juga</h2>
          <div className={styles.homeAside}>
            {quality.data?.total ? <Link href={href("quality", { q: inventoryReviewQuery })}>
              <ListChecks size={19} aria-hidden="true" /><span><strong>Periksa identitas alat</strong><small>{quality.data.total} kelompok baris inventaris dari sumber migrasi</small></span><ArrowRight size={16} aria-hidden="true" />
            </Link> : null}
            <Link href={href("overview", { view: "recap" })}>
              <FileText size={19} aria-hidden="true" /><span><strong>Rekap lab</strong><small>Layanan, cakupan rekaman, dan pantauan kondisi lab</small></span><ArrowRight size={16} aria-hidden="true" />
            </Link>
            <Link href={href("documents", { view: "folders" })}>
              <FolderOpen size={19} aria-hidden="true" /><span><strong>Jelajah folder sumber</strong><small>Buka salinan menurut folder asal</small></span><ArrowRight size={16} aria-hidden="true" />
            </Link>
          </div>
        </aside>
      </div>
      <div className={styles.overviewUtilities}><SistuInfo label="Riwayat pencatatan" title="Perubahan pencatatan Sistu" icon={History}>
        {bench.error ? <p className={styles.error} role="alert">{bench.error}</p> : !bench.data ? <p role="status">Memuat perubahan…</p> : bench.data.recent.length ?
          <ul className={styles.overviewQueue}>{bench.data.recent.map(item => <li key={item.id}><div><small>{sistuDate(item.recordedAt)} · {item.actor}</small><strong>{item.title}</strong><p>{changeLabels[item.kind] || "Rekaman diperbarui"}</p></div><Link href={recentHref(item)} aria-label={"Buka perubahan " + item.title}>Buka →</Link></li>)}</ul> :
          <p className={styles.empty}>Belum ada perubahan pengguna yang tercatat.</p>}
      </SistuInfo></div>
    </>}
  </>;
}

function LabSearchResults({ lab, query }: { lab: string; query: string }) {
  const params = useSearchParams();
  const href = (module: string, patch: Record<string, string> = {}) => sistuScopeHref(module, params, { lab, year: "", subscope: "", measurement: "", ...patch });
  const catalog = useSistuRequest<SistuCatalog>("/api/sistu?" + new URLSearchParams({ lab }));
  const insitu = useSistuRequest<WorkList>("/api/sistu/works?" + new URLSearchParams({ lab, q: query, kind: "INSITU" }));
  const filter = { q: query, state: "", field: "", kind: "", due: "" };
  const documents = filterDocuments(catalog.data?.documents ?? [], filter);
  const assets = filterAssets(catalog.data?.assets ?? [], filter);
  const groups = [
    { title: "Dokumen & bukti", total: documents.length, error: catalog.error, ready: Boolean(catalog.data), url: href("documents", { q: query }), items: documents.slice(0, 4).map(item => ({ id: item.id, title: item.title, note: item.code || item.latest?.fileName, url: href("documents", { document: item.id, q: query }) })) },
    { title: "Peralatan", total: assets.length, error: catalog.error, ready: Boolean(catalog.data), url: href("equipment", { q: query }), items: assets.slice(0, 4).map(item => ({ id: item.id, title: item.name, note: [item.serial && "SN " + item.serial, item.model, item.location].filter(Boolean).join(" · "), url: href("equipment", { asset: item.id, q: query }) })) },
    { title: "Kegiatan insitu", total: insitu.data?.total ?? 0, error: insitu.error, ready: Boolean(insitu.data), url: href("equipment", { view: "insitu", q: query }), items: insitu.data?.items.slice(0, 4).map(item => ({ id: item.id, title: item.latest.title, note: item.latest.insitu?.minutesNumber || item.latest.orders.map(order => order.order).filter(Boolean).join(" · ") || item.latest.insitu?.destination, url: href("equipment", { view: "insitu", work: item.id, q: query }) })) ?? [] },
  ];
  const visible = groups.filter(group => group.total > 0 || !group.ready || group.error).sort((a, b) => Number(b.total > 0) - Number(a.total > 0));
  return <section className={styles.homeTasks} aria-labelledby="sistu-search-results">
    <div className={styles.sectionHead}><h2 id="sistu-search-results" aria-live="polite">Hasil pencarian “{query}”</h2><Link href={href("overview")}>Kembali ke ruang kerja</Link></div>
    {!visible.length && <p className={styles.empty}>Belum ada kecocokan di katalog, inventaris, atau kegiatan insitu.</p>}
    <div className={styles.searchGrid}>{visible.map(group => <section key={group.title} className={styles.homePanel} aria-label={group.title}>
      <h3>{group.title} {group.ready && <span className={styles.countBadge}>{group.total.toLocaleString("id-ID")}</span>}</h3>
      {group.error ? <p className={styles.error} role="alert">{group.error}</p> : !group.ready ? <p role="status">Mencari…</p> :
        <ul className={styles.searchList}>{group.items.map(item => <li key={item.id}><Link href={item.url}><strong>{item.title}</strong><ArrowRight size={16} aria-hidden="true" /></Link>{item.note && <small>{item.note}</small>}</li>)}</ul>}
      {group.total > group.items.length && <Link href={group.url}>Lihat semua hasil →</Link>}
    </section>)}</div>
    <p className={styles.note}>Ingat nama folder Drive? <Link href={href("documents", { view: "folders", q: query })}>Cari di folder sumber →</Link></p>
  </section>;
}

function LabRecap({ lab }: { lab: string }) {
  const params = useSearchParams(), router = useRouter();
  const year = params.get("year") || "2026";
  const [pending, transition] = useTransition();
  const [downloading, setDownloading] = useState(false), [notice, setNotice] = useState(""), [refresh, setRefresh] = useState(0);
  const summary = useSistuRequest<OverviewSummary>("/api/sistu/summary?" + new URLSearchParams({ lab, year, ...scopeParameters(params) }), refresh);
  function filter(key: string, value: string) {
    const next = changeSubscopeFilter(params.toString(), key, value);
    next.set("lab", lab);
    transition(() => router.replace("/sistu/overview?" + next, { scroll: false }));
  }
  async function download() {
    setDownloading(true);
    setNotice("");
    try {
      await sistuDownload("/api/sistu/report?" + new URLSearchParams({ lab }), "indeks-bukti-sistu.xlsx");
      setNotice("Unduhan indeks bukti seluruh tahun sumber dimulai.");
    } catch (cause) {
      setNotice(cause instanceof Error ? cause.message : "Unduhan belum tersedia.");
    } finally {
      setDownloading(false);
    }
  }

  return <>
    {notice && <p className={styles.notice} role="status">{notice}</p>}
    {summary.error ? <p className={styles.error} role="alert">{summary.error}</p> : !summary.data ? <p role="status">Memuat rekap Sistu…</p> :
      <SistuRecap data={summary.data} year={year} lab={lab} operational onMappingSaved={() => { setNotice("Pemetaan sublingkup tersimpan beserta riwayatnya."); setRefresh(n => n + 1); }}
        filters={<SubscopeFilters options={summary.data.subscopes?.options || []} lab={lab} pending={pending} onChange={filter} compact>
          <label>Tahun data sumber<select value={year} disabled={pending} onChange={event => filter("year", event.target.value)}>
            {[...new Set([0, Number(year), 2026, ...summary.data.years || []])].sort((a, b) => b - a).map(value => <option key={value} value={value}>{value === 0 ? "Semua tahun" : value}</option>)}
          </select></label>
        </SubscopeFilters>} />}
    <div className={styles.overviewUtilities}><button className={styles.button} onClick={download} disabled={downloading}>{downloading ? "Menyiapkan indeks…" : "Unduh indeks bukti · Excel"}</button></div>
  </>;
}

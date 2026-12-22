"use client";

import Link from "./PortalRouting";
import { usePathname, useRouter, useSearchParams } from "./PortalRouting";
import { useState, useTransition } from "react";
import { Download, FileText, Plus } from "lucide-react";
import { documentFileType } from "../lib/document-presentation";
import {
  assetSchedules, conditionLabels, defaultSistuLab, documentKinds, sistuDate, sistuModules,
  sourceHref, stateLabels, type SistuCatalog, type SistuFilter,
} from "../lib/sistu";
import { workspaceSection } from "../lib/sistu-register";
import { useSistuWorkspace } from "../lib/use-sistu-workspace";
import { usePortalAccount } from "./PortalAccount";
import { recalibrationPlanHref } from "../lib/sistu-maintenance";
import { DocumentDetailView, EquipmentDetail } from "./SistuRecordDetails";
import { Empty, Schedules, State } from "./SistuRecordSummary";
import type { SistuForm } from "./SistuEditor";
import dynamic from "next/dynamic";
import PageSkeleton from "./PageSkeleton";
import styles from "./sistu.module.css";
import { equipmentDestinations } from "../lib/portal-routes";
import SistuInfo from "./SistuInfo";
import { sistuLabFeatures } from "../lib/sistu-lab";
import { sistuDownload, useSubscopeChoices, WorkspaceChoices } from "../lib/use-sistu";
import SistuOverview from "./SistuOverview";
import { changeSubscopeFilter, scopeParameters, sistuScopeHref, subscopeChoicesUrl } from "../lib/sistu-subscopes";
import { SubscopeContext } from "./SistuSubscopes";
import { WorkspaceHeading, WorkspaceRegister } from "./WorkspaceLayout";
import { SistuActiveFilters, SistuFilterDetails, SistuSearch } from "./SistuRegisterFilters";
import { SistuPager, useSistuRegisterFocus } from "./SistuRegisterNavigation";

const SistuEditor = dynamic(() => import("./SistuEditor"), { loading: PageSkeleton });
const SistuMaintenance = dynamic(() => import("./SistuMaintenance"), { loading: PageSkeleton });
const SistuDocumentFolders = dynamic(() => import("./SistuDocumentFolders"), { loading: PageSkeleton });
const SistuDocumentSources = dynamic(() => import("./SistuDocumentSources"), { loading: PageSkeleton });
const SistuPersonnel = dynamic(() => import("./SistuPersonnel"), { loading: PageSkeleton });
const SistuEnvironment = dynamic(() => import("./SistuEnvironment"), { loading: PageSkeleton });
const SistuCapabilities = dynamic(() => import("./SistuCapabilities"), { loading: PageSkeleton });
const SistuWorks = dynamic(() => import("./SistuWorks"), { loading: PageSkeleton });

const moduleDescriptions: Record<string, string> = {
  documents: "Temukan berkas, buka riwayat, atau tambahkan versi.",
  equipment: "Kelola inventaris, kalibrasi, dan kegiatan insitu.",
  personnel: "Kelola profil, lingkup kerja, dan bukti kompetensi.",
  environment: "Pantau seri pengamatan menurut ruang, sensor, dan parameter.",
  capabilities: "Telusuri metode, penjaminan hasil, lingkup, dan CMC.",
  quality: "Pantau tindakan peningkatan dan bukti verifikasinya.",
};

const clearedRegisterFilters = { q: "", state: "", field: "", due: "", kind: "" };

export default function SistuWorkspace({ module = "overview" }: { module?: string }) {
  return module === "overview" ? <SistuOverview /> : <SistuWorkspaceBody module={workspaceSection(module)} equipmentModule={module} />;
}
function SistuWorkspaceBody({ module, equipmentModule }: { module: string; equipmentModule: string }) {
  const { user } = usePortalAccount();
  const route = useSearchParams();
  const [pending, startNavigation] = useTransition();
  const [intent, setIntent] = useState<{ from: string; query: URLSearchParams }>();
  const params = pending && intent?.from === route.toString() ? intent.query : route;
  const router = useRouter();
  const pathname = usePathname();
  const lab = params.get("lab") || defaultSistuLab(user?.profile, user?.laboratories);
  const [refresh, setRefresh] = useState(0);
  const [form, setForm] = useState<SistuForm | null>(module === "documents" && params.get("new") === "1" ? {type:"document"} : null);
  const [notice, setNotice] = useState("");
  const [downloading, setDownloading] = useState(false);
  const {
    catalog, selectedLab, selectedAsset, selectedDocument, showRecord, sourceView, folderView, scopeLists,
    maintenanceView, assetDetail, documentDetail, choices, retryChoices, labQuery,
    filter, assets, documents, fields, total, page,
  } = useSistuWorkspace(module, lab, params, refresh, form?.type === "link");
  const canEdit = selectedLab?.canEdit ?? false;
  // Match a current grant before scheduling the selector alongside the
  // register. On hydration this also consumes the authorized entry read.
  const granted = user?.laboratories?.find(item => item.id === lab || item.code === lab);
  const scopeLab = !showRecord && !sourceView && !folderView && !maintenanceView ? granted?.id ?? null : null;
  const scopeChoices = useSubscopeChoices(scopeLab);
  const { anchor: registerRef, requestPageFocus } = useSistuRegisterFocus(page, Boolean(catalog.data) && !showRecord, JSON.stringify([module, lab, filter, showRecord, params.get("view")]));
  function changePage(next: number) { requestPageFocus(next); navigate({ p: String(next) }); }
  const base = pathname.startsWith("/sistu/") ? pathname : "/sistu/" + module;
  function navigate(patch: Record<string, string>, target = base) {
    const next = new URLSearchParams(params.toString());
    Object.entries(patch).forEach(([key, value]) => value ? next.set(key, value) : next.delete(key));
    const replace = () => router.replace(target + (next.size ? "?" + next : ""), { scroll: false });
    // Begin the scoped API read alongside Next's navigation for explicit
    // pager and filter actions. The committed URL wins on cancellation.
    if ("p" in patch && target === base) {
      setIntent({ from: route.toString(), query: next });
      startNavigation(replace);
    } else replace();
  }
  function destination(target: string, patch: Record<string, string> = {}) { return sistuScopeHref(target, params, { lab, ...patch }); }
  async function download(kind: "assets" | "documents") {
    setDownloading(true); setNotice("");
    try { const query = new URLSearchParams({ lab, ...filter, ...scopeParameters(params) }); await sistuDownload("/api/sistu/" + kind + "/export?" + query, kind === "assets" ? "peralatan-sistu.xlsx" : "dokumen-sistu.xlsx"); setNotice("Unduhan sesuai filter telah dimulai."); }
    catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setNotice(cause instanceof Error ? cause.message : "Ekspor belum tersedia."); }
    finally { setDownloading(false); }
  }
  function saved(id: string) {
    const current = form; setForm(null); setRefresh(n => n + 1); setNotice("Perubahan tersimpan. Riwayat sebelumnya tetap tersedia.");
    if (current?.type === "asset" && !current.asset) navigate({ asset: id }, "/sistu/equipment");
    if (current?.type === "document" && !current.document && !current.assetId) navigate({ document: id, new:"" }, "/sistu/documents");
  }
  async function downloadDocument(document: SistuCatalog["documents"][number]) {
    if (!document.latest?.hasFile || downloading) return;
    setDownloading(true); setNotice("");
    try { await sistuDownload(`/api/sistu/documents/${document.id}/versions/${document.latest.id}/file` + labQuery, document.latest.fileName || "dokumen"); setNotice("Unduhan berkas dimulai."); }
    catch(cause) { setNotice(cause instanceof Error ? cause.message : "Berkas belum dapat diunduh."); }
    finally { setDownloading(false); }
  }
  return <WorkspaceChoices.Provider value={scopeLab ? { url: subscopeChoicesUrl(scopeLab, ""), result: scopeChoices } : null}>
    <section className={styles.page} aria-label="Ruang kerja Sistu" data-record-view={showRecord || undefined}>
    <WorkspaceHeading title={module === "equipment" ? equipmentDestinations.find(item => item.module === equipmentModule)?.title || (params.get("view") === "insitu" ? "Alat keluar & kembali" : "Inventaris alat") : sistuModules.find(item => item.slug === module)?.label || "Ruang kerja Sistu"}
      context={selectedLab ? `Sistu · ${selectedLab.name}` : "Sistu · Ruang kerja laboratorium"}
      description={!showRecord && !["equipment", "documents"].includes(module) ? moduleDescriptions[module] : undefined}
      compact={showRecord}
      tools={<>
        {catalog.data && catalog.data.laboratories.length > 1 && <label>Laboratorium<select value={selectedLab?.id ?? ""} onChange={e => {
          setForm(null);
          const next = changeSubscopeFilter(params.toString(), "lab", e.target.value);
          for (const key of ["due", "state"]) next.delete(key);
          router.replace(base + "?" + next, { scroll: false });
        }}><option value="" disabled>Pilih laboratorium</option>{catalog.data.laboratories.map(l => <option key={l.id} value={l.id}>{l.name}</option>)}</select></label>}
        {scopeLab && selectedLab?.id === scopeLab && <SubscopeContext lab={scopeLab} />}
      </>} />
    {notice && <p className={styles.notice} role="status" aria-live="polite">{notice}</p>}
    {catalog.error ? <p className={styles.error} role="alert">
      {catalog.error} <button className={styles.quiet} onClick={() => setRefresh(n => n + 1)}>Coba lagi</button>
      {scopeLists && !showRecord && Object.values(filter).some(Boolean) &&
        <button className={styles.quiet} onClick={() => navigate({ ...clearedRegisterFilters, p: "" })}>Reset filter</button>}
    </p> : !catalog.data ? <p role="status">Memuat ruang kerja laboratorium…</p> : <>
      {module === "personnel" && selectedLab && <SistuPersonnel key={lab} lab={selectedLab} documents={catalog.data.documents} />}
      {module === "environment" && selectedLab && <SistuEnvironment key={lab} lab={selectedLab} documents={catalog.data.documents} assets={catalog.data.assets} />}
      {module === "capabilities" && selectedLab && <SistuCapabilities key={lab} lab={selectedLab} />}
      {module === "quality" && selectedLab && <SistuWorks key={lab} lab={selectedLab} />}
      {module === "equipment" && params.get("view") === "maintenance" && selectedLab?.canEdit && <SistuMaintenance key={[selectedLab.id, params.get("kind"), params.get("plan"), params.get("record")].join(":")} lab={selectedLab.id} catalogAssets={catalog.data.assets} calendarEnabled={sistuLabFeatures(selectedLab).directorCalendar} assetLinksEnabled={sistuLabFeatures(selectedLab).externalRecalibration} />}
      {module === "equipment" && params.get("view") === "insitu" && selectedLab && <SistuWorks key={lab} lab={selectedLab} insitu />}
      {module === "equipment" && !["insitu", "maintenance"].includes(params.get("view") || "") && (selectedAsset ? <>{assetDetail.error ? <p className={styles.error} role="alert">{assetDetail.error}</p> : !assetDetail.data ? <p role="status">Memuat rincian alat…</p> : <EquipmentDetail detail={assetDetail.data} assetLinksEnabled={sistuLabFeatures(selectedLab).externalRecalibration} initialTab={params.get("tab") || ""} back={destination("equipment", Object.fromEntries([...params].filter(([key]) => !["asset", "tab", "lab"].includes(key))))} documentHref={id => destination("documents", { document: id })} planHref={id => recalibrationPlanHref(assetDetail.data!.item.laboratoryId, id, params)} onEdit={() => setForm({ type: "asset", asset: assetDetail.data!.item })} onCalibration={() => setForm({ type: "calibration", asset: assetDetail.data!.item })} onDocument={() => setForm({ type: "document", assetId: assetDetail.data!.item.id })} onLink={() => setForm({ type: "link", asset: assetDetail.data!.item, linked: assetDetail.data!.documents.map(d => d.id) })} />}</> : <>
        <WorkspaceRegister hideTitle inlineTools title="Inventaris alat" count={total} countLabel="alat"
          description="Kondisi tercatat dan jadwal kalibrasi per alat."
          actions={<><button className={styles.button} disabled={downloading} aria-label={downloading ? "Menyiapkan Excel" : "Unduh Excel"} title="Unduh Excel" onClick={() => download("assets")}><Download size={16} aria-hidden="true" /><span className={styles.compactActionLabel}>{downloading ? "Menyiapkan…" : "Unduh Excel"}</span><span className={styles.mobileActionLabel} aria-hidden="true">Excel</span></button>{canEdit && <button className={styles.primary} aria-label="Tambah alat" title="Tambah alat" onClick={() => setForm({ type: "asset" })}><Plus size={17} aria-hidden="true" /><span className={styles.compactActionLabel}>Tambah alat</span><span className={styles.mobileActionLabel} aria-hidden="true">Tambah</span></button>}</>}
          filters={<Filters key={params.toString()} filter={filter} fields={fields} equipment onChange={patch => navigate({ ...patch, p: "" })} />}>
        <div ref={registerRef} className={styles.registerAnchor}>
        <SistuPager page={page} total={total} position="top" scope={filter.state ? undefined : "Belum diarsipkan"} onChange={changePage} />
        {assets.length ? <table className={`${styles.table} ${styles.inventoryTable}`}>
          <thead><tr><th scope="col">Alat &amp; identitas</th><th scope="col">Lokasi / lingkup</th><th scope="col">Kalibrasi berikutnya</th><th scope="col">Kondisi / rekaman</th><th scope="col">Aksi</th></tr></thead>
          <tbody>{assets.map(a => <tr key={a.id}>
            <td><strong>{a.name}</strong><small>{[a.manufacturer, a.model].filter(Boolean).join(" · ")}</small><small>{a.serial ? "SN " + a.serial : "Serial belum tercatat"}</small></td>
            <td data-label="Lokasi / lingkup"><span>{a.location || "Lokasi belum tercatat"}<small>{a.fields.join(" · ") || "Lingkup belum tercatat"}</small></span></td>
            <td data-label="Jadwal kalibrasi"><span><Schedules asset={a} />{assetSchedules(a).length > 0 && <Link className={styles.calibrationLink} href={destination("equipment", { ...filter, p: String(page), asset: a.id, tab: "calibration" })}>Lihat kalibrasi →</Link>}</span></td>
            <td className={styles.assetStateCell}><dl className={styles.assetStatus}>
              <div><dt>Kondisi</dt><dd>{conditionLabels[a.condition] || "Belum tercatat"}</dd></div>
              <div><dt>Rekaman</dt><dd><State value={a.state} /></dd></div>
            </dl></td>
            <td><div className={styles.rowActions}><Link href={destination("equipment", { ...filter, p: String(page), asset: a.id })}>Rincian</Link>{canEdit && <button className={styles.quiet} onClick={() => setForm({ type: "asset", asset: a })}>Edit</button>}</div></td>
          </tr>)}</tbody>
        </table> : <Empty title="Belum ada alat pada cakupan ini" text="Coba filter lain atau tambahkan rekaman dari sumber laboratorium." />}
        <SistuPager page={page} total={total} onChange={changePage} />
        <footer><SistuInfo label="Sumber dan cara membaca"><p>Draf memerlukan tinjauan pemilik sumber. Kondisi alat, status pencatatan dan jadwal ditampilkan terpisah. Tahun saja tetap bertahun; “–” tidak berarti nol. Catatan kalibrasi terakhir per fungsi berarti yang paling akhir dicatat, dengan seluruh riwayat pada rincian.</p></SistuInfo></footer>
        </div></WorkspaceRegister>
      </>)}
      {module === "documents" && !selectedDocument && <div className={styles.documentBar}>
        <nav className={styles.workTabs} aria-label="Bagian Dokumen">
          <Link aria-current={!sourceView && !folderView ? "page" : undefined} href={destination("documents", { view: "" })}>Katalog dokumen</Link>
          {canEdit && <Link aria-current={folderView ? "page" : undefined} href={destination("documents", { view: "folders", q: filter.q })}>Folder sumber</Link>}
          {canEdit && <Link aria-label="Kelola sumber & impor" aria-current={sourceView ? "page" : undefined} href={destination("documents", { view: "sources" })}>Sumber &amp; impor</Link>}
        </nav>
      </div>}
      {sourceView && !selectedDocument && selectedLab?.canEdit && <SistuDocumentSources key={selectedLab.id} lab={selectedLab.id} />}
      {folderView && !selectedDocument && selectedLab?.canEdit && <SistuDocumentFolders key={selectedLab.id} lab={selectedLab.id} documents={catalog.data.documents} />}
      {module === "documents" && (!sourceView && !folderView || !!selectedDocument) && (selectedDocument ? <>{documentDetail.error ? <p className={styles.error} role="alert">{documentDetail.error}</p> : !documentDetail.data ? <p role="status">Memuat dokumen dan versinya…</p> : <DocumentDetailView detail={documentDetail.data} versionId={params.get("version") || ""} back={destination("documents", Object.fromEntries([...params].filter(([key]) => !["document", "version", "lab"].includes(key))))} assetHref={id => destination("equipment", { asset: id })} onEdit={() => setForm({ type: "document", document: documentDetail.data!.item })} onVersion={() => setForm({ type: "version", document: documentDetail.data!.item })} />}</> : <>
        <WorkspaceRegister title="Katalog dokumen" count={total} countLabel="dokumen" compactActions
          actions={<><button className={styles.button} disabled={downloading} aria-label={downloading ? "Menyiapkan Excel" : "Unduh Excel"} title="Unduh Excel" onClick={() => download("documents")}><Download size={16} aria-hidden="true" /><span className={styles.compactActionLabel}>{downloading ? "Menyiapkan…" : "Unduh Excel"}</span><span className={styles.mobileActionLabel} aria-hidden="true">Excel</span></button>{canEdit && <button className={styles.primary} aria-label="Tambah dokumen" title="Tambah dokumen" onClick={() => setForm({ type: "document" })}><Plus size={17} aria-hidden="true" /><span className={styles.compactActionLabel}>Tambah dokumen</span><span className={styles.mobileActionLabel} aria-hidden="true">Tambah</span></button>}</>}
          filters={<Filters key={params.toString()} filter={filter} fields={fields} onChange={patch => navigate({ ...patch, p: "" })} />}>
        <div ref={registerRef} className={styles.registerAnchor}>
        <SistuPager page={page} total={total} position="top" onChange={changePage} />
        {documents.length ? <table className={`${styles.table} ${styles.documentTable}`}>
          <thead><tr><th scope="col">Nama berkas</th><th scope="col">Jenis &amp; status</th><th scope="col">Bukti tersedia</th><th scope="col">Aksi</th></tr></thead>
          <tbody>{documents.map(d => {
            const url = destination("documents", { ...filter, p: String(page), document: d.id });
            const type = documentFileType(d.latest?.fileName || d.title);
            return <tr key={d.id}>
              <td><div className={styles.documentName}>
                <span className={styles.fileIcon} data-type={type} aria-hidden="true"><FileText size={19} /><small>{type}</small></span>
                <div><Link className={styles.documentTitle} href={url}>{d.title}</Link>{(d.code || d.fields.length > 0) && <small>{[d.code, ...d.fields].filter(Boolean).join(" · ")}</small>}</div>
              </div></td>
              <td data-label="Jenis & status"><span>{documentKinds[d.kind]} <State value={d.state} /></span></td>
              <td data-label="Bukti"><span>{d.latest?.hasFile ? "Salinan tersimpan" : sourceHref(d.latest?.sourceUrl || "") ? "Tautan sumber" : "Berkas belum tersedia"}{d.latest?.recordedAt && <small>Disimpan {sistuDate(d.latest.recordedAt)}</small>}</span></td>
              <td>{d.latest?.hasFile ?
                <button className={styles.button} disabled={downloading} onClick={() => void downloadDocument(d)} aria-label={"Unduh " + d.title}><Download size={15} aria-hidden="true" />Unduh</button> :
                <Link className={styles.button} href={url}>Buka</Link>}</td>
            </tr>;
          })}</tbody>
        </table> : <Empty title="Belum ada dokumen pada cakupan ini" text="Ubah pencarian, jelajahi folder asal, atau unggah berkas pendukung." />}
        <SistuPager page={page} total={total} onChange={changePage} />
        <footer><p className={styles.sourceNote}>Versi sumber dan urutan penyimpanan dibedakan. “Dicatat” menunjukkan rekaman telah dilengkapi; pengesahan teknis tetap mengikuti bukti dan kewenangan yang berlaku.</p></footer>
        </div></WorkspaceRegister>
      </>)}
      {form && selectedLab?.canEdit && <SistuEditor key={pathname + ":" + lab + ":" + form.type + ":" + (form.asset?.id || form.document?.id || "new")} form={form} lab={selectedLab}
        documents={choices.data?.documents} documentError={choices.error} retryDocuments={retryChoices}
        onClose={() => { setForm(null); if (params.has("new")) navigate({new:""}); }} onSaved={saved} />}
    </>}
    </section>
  </WorkspaceChoices.Provider>;
}

function Filters({ filter, fields, equipment = false, onChange }: { filter: SistuFilter; fields: string[]; equipment?: boolean; onChange: (patch: Record<string, string>) => void }) {
  const [query, setQuery] = useState(filter.q);
  return <form className={`${styles.registerFilters} ${styles.compactRegisterFilters}`} data-inventory={equipment || undefined} onSubmit={event => { event.preventDefault(); onChange({ q: query.trim() }); }}>
    <SistuSearch label={equipment ? "Cari alat" : "Cari dokumen"}>
      <input type="search" value={query} maxLength={200} placeholder={equipment ? "Nama atau nomor seri" : "Berkas, kode, atau folder"} onChange={event => setQuery(event.target.value)} />
    </SistuSearch>
    <SistuFilterDetails label="Filter" open={Boolean(filter.state || filter.field || filter.kind || filter.due)}>
      <label>Status<select value={filter.state} onChange={event => onChange({ state: event.target.value })}><option value="">Belum diarsipkan</option>{Object.entries(stateLabels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
      {fields.length > 0 && <label>Lingkup tercatat<select value={filter.field} onChange={event => onChange({ field: event.target.value })}><option value="">Semua lingkup</option>{fields.map(field => <option key={field}>{field}</option>)}</select></label>}
      {equipment ? <label>Ketelitian jadwal<select value={filter.due} onChange={event => onChange({ due: event.target.value })}><option value="">Semua jadwal</option><option value="exact">Tanggal lengkap</option><option value="year">Tahun saja</option><option value="unknown">Tanpa tanggal/tahun</option></select></label> : <label>Jenis dokumen<select value={filter.kind} onChange={event => onChange({ kind: event.target.value })}><option value="">Semua jenis</option>{Object.entries(documentKinds).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>}
    </SistuFilterDetails>
    {!equipment && !filter.state && <p className={styles.filterScope} aria-label="Status rekaman">Belum diarsipkan</p>}
    <SistuActiveFilters values={[filter.q && `Pencarian: ${filter.q}`, filter.state && `Status: ${stateLabels[filter.state] || filter.state}`, filter.field && `Lingkup: ${filter.field}`, filter.due && `Jadwal: ${filter.due === "exact" ? "Tanggal lengkap" : filter.due === "year" ? "Tahun saja" : "Tanpa tanggal/tahun"}`, filter.kind && `Jenis: ${documentKinds[filter.kind] || filter.kind}`]} onReset={() => onChange(clearedRegisterFilters)} />
  </form>;
}

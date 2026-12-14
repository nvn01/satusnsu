"use client";

import Link from "./PortalRouting";
import { usePathname, useRouter, useSearchParams } from "./PortalRouting";
import { useState } from "react";
import { Download, FileText, Plus } from "lucide-react";
import { documentFileType, documentVersionLabel } from "../lib/document-presentation";
import { apiFetch } from "../lib/portal-api";
import { assetSchedules, calibrationDue, conditionLabels, defaultSistuLab, documentKinds, duePrecision, eventLabels, filterAssets, filterDocuments, sistuDate, sistuModules, sourceHref, stateLabels, type AssetDetail, type DocumentDetail, type DocumentVersion, type LabAsset, type SistuCatalog, type SistuEvent, type SistuFilter } from "../lib/sistu";
import { usePortalAccount } from "./PortalAccount";
import { maintenanceCostKinds, recalibrationPlanHref } from "../lib/sistu-maintenance";
import { calibrationTypes, externalCalibrationStageLabel } from "../lib/sistu-calibration-workflow";
import { scheduleCost, schedulePeriod } from "../lib/recalibration-calendar";
import SistuEditor, { type SistuForm } from "./SistuEditor";
import type { DocumentChoice } from "../lib/sistu-documents";
import dynamic from "next/dynamic";
import PageSkeleton from "./PageSkeleton";
import styles from "./sistu.module.css";
import { equipmentDestinations } from "../lib/portal-routes";
import SistuInfo from "./SistuInfo";
import { sistuDownload, useSistuRequest } from "../lib/use-sistu";
import SistuOverview from "./SistuOverview";
import { changeSubscopeFilter, scopeParameters, sistuScopeHref } from "../lib/sistu-subscopes";
import { SubscopeContext } from "./SistuSubscopes";
import { WorkspaceHeading, WorkspaceRegister } from "./WorkspaceLayout";
import { SistuActiveFilters, SistuFilterDetails, SistuSearch } from "./SistuRegisterFilters";
import { isFirstRegisterPage, registerPagination, workspaceCatalog } from "../lib/sistu-register";
import { SistuPager, useSistuRegisterFocus } from "./SistuRegisterNavigation";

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

export function SourceReference({ value }: { value: string }) {
  const url = value.match(/https:\/\/[^\s]+/)?.[0];
  const href = url ? sourceHref(url) : undefined;
  const summary = value.replace(url || /$^/, "").replace(/\b(?:SHA(?:-?256)?|checksum)\s*[:=]?\s*[0-9a-f]{64}\b/gi, "").replace(/\b[0-9a-f]{64}\b/gi, "").replace(/^[\s;·|:-]+|[\s;·|:-]+$/g, "").trim();
  const technical = Boolean(href) || /\b[0-9a-f]{64}\b/i.test(value);
  return technical ? <div className={styles.sourceReference}>{summary && <span>{summary}</span>}{href && <a href={href} target="_blank" rel="noopener noreferrer">Buka sumber ↗</a>}{value !== url && <details><summary>Rincian sumber</summary><p>{value}</p></details>}</div> : <>{value || "Belum tercatat"}</>;
}
function State({ value }: { value: string }) { return <span className={styles.tag} data-state={value}>{stateLabels[value] ?? value}</span>; }
function Schedules({ asset }: { asset: LabAsset }) { const schedules = assetSchedules(asset); return schedules.length ? <>{schedules.map(c => <span key={c.id} style={{ display: "block", marginBottom: 5 }}>{c.function && <small>{c.function}</small>}{calibrationDue(c)}{duePrecision(c) === "year" && <small>Tahun saja</small>}</span>)}</> : <>{asset.sourceScheduleText || "Belum tercatat"}</>; }
function Facts({ entries }: { entries: [string, string | number | null | undefined][] }) { return <dl className={styles.facts}>{entries.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value === "" || value == null ? "Belum tercatat" : value}</dd></div>)}</dl>; }
function History({ events }: { events: SistuEvent[] }) {
  const labels: Record<string, string> = { name: "Nama alat", title: "Judul", assetCode: "Kode alat", manufacturer: "Pabrikan", model: "Model", serial: "Serial", range: "Rentang", unit: "Satuan", location: "Lokasi", function: "Fungsi / parameter", source: "Sumber", state: "Status rekaman", condition: "Kondisi tercatat", notes: "Catatan", fields: "Lingkup", calibratedAt: "Tanggal kalibrasi", calibratedYear: "Tahun kalibrasi", dueAt: "Tanggal jadwal", dueYear: "Tahun jadwal", dueText: "Teks jadwal sumber", certificate: "Sertifikat", provider: "Penyedia", result: "Hasil dilaporkan", documentId: "Dokumen terkait", versionLabel: "Versi sumber", sourceUrl: "Tautan sumber", checksum: "SHA256" };
  return <section className={styles.section}><h3>Riwayat pencatatan</h3>{events.length ? <ol className={styles.history}>{events.map(event => {
    const snapshot = event.snapshot.document && typeof event.snapshot.document === "object" ? { ...event.snapshot.document as Record<string, unknown>, checksum: event.snapshot.checksum } : event.snapshot;
    return <li key={event.id}><details><summary><strong>{eventLabels[event.kind] ?? event.kind}</strong><span>{sistuDate(event.recordedAt)} · {event.actor} · revisi {event.revision}</span></summary><Facts entries={Object.entries(labels).filter(([key]) => snapshot[key] !== undefined && snapshot[key] !== null && snapshot[key] !== "" && snapshot[key] !== 0).map(([key, label]) => [label, key === "state" ? stateLabels[String(snapshot[key])] : key === "condition" ? conditionLabels[String(snapshot[key])] : Array.isArray(snapshot[key]) ? (snapshot[key] as string[]).join(" · ") : String(snapshot[key])])} /></details></li>;
  })}</ol> : <p className={styles.muted}>Belum ada riwayat pencatatan.</p>}</section>;
}

export default function SistuWorkspace({ module = "overview" }: { module?: string }) {
  return module === "overview" ? <SistuOverview /> : <SistuWorkspaceBody module={["recalibration", "maintenance", "insitu"].includes(module) ? "equipment" : module} equipmentModule={module} />;
}
function SistuWorkspaceBody({ module, equipmentModule }: { module: string; equipmentModule: string }) {
  const { user } = usePortalAccount();
  const params = useSearchParams();
  const router = useRouter();
  const pathname = usePathname();
  const lab = params.get("lab") || defaultSistuLab(user?.profile, user?.laboratories);
  const [refresh, setRefresh] = useState(0);
  const [form, setForm] = useState<SistuForm | null>(module === "documents" && params.get("new") === "1" ? {type:"document"} : null);
  const [notice, setNotice] = useState("");
  const [downloading, setDownloading] = useState(false);
  const sourceView = module === "documents" && params.get("view") === "sources";
  const folderView = module === "documents" && params.get("view") === "folders";
  const maintenanceView = module === "equipment" && params.get("view") === "maintenance";
  const scopeLists = module === "documents" && !sourceView && !folderView || module === "equipment" && !["insitu", "maintenance"].includes(params.get("view") || "");
  // Sources refresh their own catalogue. Re-read the workspace when leaving
  // that view, without unmounting an active upload/review after each mutation.
  const selectedAsset = module === "equipment" ? params.get("asset") || "" : "";
  const selectedDocument = module === "documents" ? params.get("document") || "" : "";
  const projection = workspaceCatalog(module, params);
  const request = new URLSearchParams({ lab, ...(scopeLists ? scopeParameters(params) : {}) });
  if (projection) request.set("catalog", projection);
  if (scopeLists && !selectedAsset && !selectedDocument) {
    request.set("includeRelatedFields", "1");
    if (isFirstRegisterPage(params)) request.set("firstPage", "1");
  }
  const catalog = useSistuRequest<SistuCatalog>("/api/sistu?" + request, refresh * 2 + Number(sourceView));
  const showRecord = Boolean(selectedAsset || selectedDocument || module === "quality" && params.get("work") || module === "equipment" && (params.get("work") || params.get("plan") || params.get("record")) || module === "personnel" && params.get("person") || module === "capabilities" && (params.get("record") || params.get("cmc")));
  const labQuery = "?" + new URLSearchParams({ lab });
  const assetDetail = useSistuRequest<AssetDetail>(selectedAsset ? "/api/sistu/assets/" + encodeURIComponent(selectedAsset) + labQuery : null, refresh);
  const documentDetail = useSistuRequest<DocumentDetail>(selectedDocument ? "/api/sistu/documents/" + encodeURIComponent(selectedDocument) + labQuery : null, refresh);
  // Keep the asset and its focus target mounted while choices load. The
  // document tab starts the request before the user opens the link dialog.
  const [linkRetry, setLinkRetry] = useState(0);
  const needsChoices = selectedAsset && (params.get("tab") === "documents" || form?.type === "link");
  const choices = useSistuRequest<{ documents: DocumentChoice[] }>(needsChoices
    ? "/api/sistu?" + new URLSearchParams({ lab, ...scopeParameters(params), catalog: "document-options" })
    : null, refresh + linkRetry);
  const selectedLab = catalog.data?.laboratories.find(l => l.id === lab || l.code === lab);
  const canEdit = selectedLab?.canEdit ?? false;
  const filter: SistuFilter = { q: params.get("q") || "", state: params.get("state") || "", field: params.get("field") || "", kind: params.get("kind") || "", due: params.get("due") || "" };
  const assets = module === "equipment" && !showRecord && scopeLists ? filterAssets(catalog.data?.assets ?? [], filter) : [];
  const documents = module === "documents" && !showRecord && scopeLists ? filterDocuments(catalog.data?.documents ?? [], filter) : [];
  const total = catalog.data?.registerTotal ?? (module === "equipment" ? assets.length : documents.length);
  const { page } = registerPagination(params.get("p") || "1", total);
  const { anchor: registerRef, requestPageFocus } = useSistuRegisterFocus(page, Boolean(catalog.data) && !showRecord, JSON.stringify([module, lab, filter, showRecord, params.get("view")]));
  function changePage(next: number) { requestPageFocus(next); navigate({ p: String(next) }); }
  const fields = !scopeLists || showRecord ? [] : [...new Set([...(catalog.data?.relatedFields ?? []), ...(catalog.data?.assets.flatMap(a => a.fields) ?? []), ...(catalog.data?.documents.flatMap(d => d.fields) ?? [])])].sort();
  const base = pathname.startsWith("/sistu/") ? pathname : "/sistu/" + module;
  function navigate(patch: Record<string, string>, target = base) {
    const next = new URLSearchParams(params.toString());
    Object.entries(patch).forEach(([key, value]) => value ? next.set(key, value) : next.delete(key));
    router.replace(target + (next.size ? "?" + next : ""), { scroll: false });
  }
  function destination(target: string, patch: Record<string, string> = {}) { return sistuScopeHref(target, params, { lab, ...patch }); }
  async function download(kind: "assets" | "documents") {
    setDownloading(true); setNotice("");
    try { const query = new URLSearchParams({ lab, ...filter, ...scopeParameters(params) }); const response = await apiFetch("/api/sistu/" + kind + "/export?" + query, { credentials: "same-origin", cache: "no-store" }); if (!response.ok) { const body = await response.json(); throw new Error(body.error || "Ekspor belum tersedia."); } const object = URL.createObjectURL(await response.blob()); const a = document.createElement("a"); a.href = object; a.download = kind === "assets" ? "peralatan-sistu.xlsx" : "dokumen-sistu.xlsx"; document.body.append(a); a.click(); a.remove(); window.setTimeout(() => URL.revokeObjectURL(object), 1000); setNotice("Unduhan sesuai filter telah dimulai."); }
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
  return <section className={styles.page} aria-label="Ruang kerja Sistu" data-record-view={showRecord || undefined}>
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
        {selectedLab && !showRecord && !sourceView && !folderView && !maintenanceView && <SubscopeContext lab={selectedLab.id} />}
      </>} />
    {notice && <p className={styles.notice} role="status" aria-live="polite">{notice}</p>}
    {catalog.error ? <p className={styles.error} role="alert">{catalog.error} <button className={styles.quiet} onClick={() => setRefresh(n => n + 1)}>Coba lagi</button></p> : !catalog.data ? <p role="status">Memuat ruang kerja laboratorium…</p> : <>
      {module === "personnel" && selectedLab && <SistuPersonnel key={lab} lab={selectedLab} documents={catalog.data.documents} />}
      {module === "environment" && selectedLab && <SistuEnvironment key={lab} lab={selectedLab} documents={catalog.data.documents} assets={catalog.data.assets} />}
      {module === "capabilities" && selectedLab && <SistuCapabilities key={lab} lab={selectedLab} />}
      {module === "quality" && selectedLab && <SistuWorks key={lab} lab={selectedLab} />}
      {module === "equipment" && params.get("view") === "maintenance" && selectedLab?.canEdit && <SistuMaintenance key={[selectedLab.id, params.get("kind"), params.get("plan"), params.get("record")].join(":")} lab={selectedLab.id} catalogAssets={catalog.data.assets} calendarEnabled={selectedLab.directorate === "SNSU_MRB"} assetLinksEnabled={selectedLab.code === "SNSU-MASSA"} />}
      {module === "equipment" && params.get("view") === "insitu" && selectedLab && <SistuWorks key={lab} lab={selectedLab} insitu />}
      {module === "equipment" && !["insitu", "maintenance"].includes(params.get("view") || "") && (selectedAsset ? <>{assetDetail.error ? <p className={styles.error} role="alert">{assetDetail.error}</p> : !assetDetail.data ? <p role="status">Memuat rincian alat…</p> : <EquipmentDetail detail={assetDetail.data} assetLinksEnabled={selectedLab?.code === "SNSU-MASSA"} initialTab={params.get("tab") || ""} back={destination("equipment", Object.fromEntries([...params].filter(([key]) => !["asset", "tab", "lab"].includes(key))))} documentHref={id => destination("documents", { document: id })} planHref={id => recalibrationPlanHref(assetDetail.data!.item.laboratoryId, id, params)} onEdit={() => setForm({ type: "asset", asset: assetDetail.data!.item })} onCalibration={() => setForm({ type: "calibration", asset: assetDetail.data!.item })} onDocument={() => setForm({ type: "document", assetId: assetDetail.data!.item.id })} onLink={() => setForm({ type: "link", asset: assetDetail.data!.item, linked: assetDetail.data!.documents.map(d => d.id) })} />}</> : <>
        <WorkspaceRegister hideTitle title="Inventaris alat" count={total} countLabel="alat" compactActions
          description="Kondisi tercatat dan jadwal kalibrasi per alat."
          actions={<><button className={styles.button} disabled={downloading} aria-label={downloading ? "Menyiapkan Excel" : "Unduh Excel"} title="Unduh Excel" onClick={() => download("assets")}><Download size={16} aria-hidden="true" /><span className={styles.compactActionLabel}>{downloading ? "Menyiapkan…" : "Unduh Excel"}</span><span className={styles.mobileActionLabel} aria-hidden="true">Excel</span></button>{canEdit && <button className={styles.primary} aria-label="Tambah alat" title="Tambah alat" onClick={() => setForm({ type: "asset" })}><Plus size={17} aria-hidden="true" /><span className={styles.compactActionLabel}>Tambah alat</span><span className={styles.mobileActionLabel} aria-hidden="true">Tambah</span></button>}</>}
          filters={<Filters key={params.toString()} filter={filter} fields={fields} equipment onChange={patch => navigate({ ...patch, p: "" })} />}>
        <div ref={registerRef} className={styles.registerAnchor}>
        <SistuPager page={page} total={total} position="top" onChange={changePage} />
        {assets.length ? <table className={`${styles.table} ${styles.inventoryTable}`}>
          <thead><tr><th scope="col">Alat &amp; identitas</th><th scope="col">Lokasi / lingkup</th><th scope="col">Kalibrasi berikutnya</th><th scope="col">Kondisi / rekaman</th><th scope="col">Aksi</th></tr></thead>
          <tbody>{assets.slice((page - 1) * 20, page * 20).map(a => <tr key={a.id}>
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
          <tbody>{documents.slice((page - 1) * 20, page * 20).map(d => {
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
        documents={choices.data?.documents} documentError={choices.error} retryDocuments={() => setLinkRetry(n => n + 1)}
        onClose={() => { setForm(null); if (params.has("new")) navigate({new:""}); }} onSaved={saved} />}
    </>}
  </section>;
}

function Empty({ title, text }: { title: string; text: string }) { return <div className={styles.empty}><strong>{title}</strong><p>{text}</p></div>; }
function Filters({ filter, fields, equipment = false, onChange }: { filter: SistuFilter; fields: string[]; equipment?: boolean; onChange: (patch: Record<string, string>) => void }) {
  const [query, setQuery] = useState(filter.q);
  return <form className={`${styles.registerFilters} ${styles.compactRegisterFilters}`} onSubmit={event => { event.preventDefault(); onChange({ q: query.trim() }); }}>
    <SistuSearch label={equipment ? "Cari alat" : "Cari dokumen"}>
      <input type="search" value={query} maxLength={200} placeholder={equipment ? "Nama atau nomor seri" : "Berkas, kode, atau folder"} onChange={event => setQuery(event.target.value)} />
    </SistuSearch>
    <SistuFilterDetails label="Filter" open={Boolean(filter.state || filter.field || filter.kind || filter.due)}>
      <label>Status<select value={filter.state} onChange={event => onChange({ state: event.target.value })}><option value="">Belum diarsipkan</option>{Object.entries(stateLabels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
      {fields.length > 0 && <label>Lingkup tercatat<select value={filter.field} onChange={event => onChange({ field: event.target.value })}><option value="">Semua lingkup</option>{fields.map(field => <option key={field}>{field}</option>)}</select></label>}
      {equipment ? <label>Ketelitian jadwal<select value={filter.due} onChange={event => onChange({ due: event.target.value })}><option value="">Semua jadwal</option><option value="exact">Tanggal lengkap</option><option value="year">Tahun saja</option><option value="unknown">Tanpa tanggal/tahun</option></select></label> : <label>Jenis dokumen<select value={filter.kind} onChange={event => onChange({ kind: event.target.value })}><option value="">Semua jenis</option>{Object.entries(documentKinds).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>}
    </SistuFilterDetails>
    {!filter.state && <p className={styles.filterScope} aria-label="Status rekaman">Belum diarsipkan</p>}
    <SistuActiveFilters values={[filter.q && `Pencarian: ${filter.q}`, filter.state && `Status: ${stateLabels[filter.state] || filter.state}`, filter.field && `Lingkup: ${filter.field}`, filter.due && `Jadwal: ${filter.due === "exact" ? "Tanggal lengkap" : filter.due === "year" ? "Tahun saja" : "Tanpa tanggal/tahun"}`, filter.kind && `Jenis: ${documentKinds[filter.kind] || filter.kind}`]} onReset={() => onChange({ q: "", state: "", field: "", due: "", kind: "" })} />
  </form>;
}


function EquipmentDetail({ detail, assetLinksEnabled, initialTab, back, documentHref, planHref, onEdit, onCalibration, onDocument, onLink }: { detail: AssetDetail; assetLinksEnabled: boolean; initialTab: string; back: string; documentHref: (id: string) => string; planHref: (id: string) => string; onEdit: () => void; onCalibration: () => void; onDocument: () => void; onLink: () => void }) {
  const a = detail.item;
  const relatedPlans = [...new Map((detail.relatedPlans || []).map(plan => [plan.id, plan])).values()];
  const router = useRouter(), pathname = usePathname(), params = useSearchParams();
  const tab = ["identity", "calibration", "documents", "label"].includes(initialTab) ? initialTab : "identity";
  function setTab(value: string) { const next = new URLSearchParams(params); if (value === "identity") next.delete("tab"); else next.set("tab", value); router.replace(pathname + "?" + next, { scroll: false }); }
  const assetTabs = [["identity", "Identitas"], ["calibration", "Kalibrasi"], ["documents", "Dokumen"], ["label", "Label"]];
  function moveTab(key: string, current: number) { const next = key === "Home" ? 0 : key === "End" ? assetTabs.length - 1 : key === "ArrowRight" ? (current + 1) % assetTabs.length : key === "ArrowLeft" ? (current + assetTabs.length - 1) % assetTabs.length : -1; if (next < 0) return false; setTab(assetTabs[next][0]); document.getElementById("asset-tab-" + assetTabs[next][0])?.focus(); return true; }
  function printLabel() { document.body.classList.add("sistu-print-label"); window.print(); document.body.classList.remove("sistu-print-label"); }
  return <><Link className={styles.back} href={back}>← Kembali ke daftar alat</Link><div className={styles.detailHeading}><div><h2>{a.name}</h2><p>{[a.manufacturer, a.model, a.serial && "SN " + a.serial].filter(Boolean).join(" · ")}</p><p><State value={a.state} /></p></div>{detail.canEdit && <div className={styles.actions}><button className={styles.button} onClick={onEdit}>Edit identitas</button>{a.state !== "ARCHIVED" && <button className={styles.primary} onClick={onCalibration}>Catat kalibrasi</button>}</div>}</div><div className={styles.tabs} role="tablist" aria-label="Rincian alat">{assetTabs.map(([key, label], index) => <button key={key} role="tab" id={"asset-tab-" + key} tabIndex={tab === key ? 0 : -1} aria-selected={tab === key} aria-controls={"asset-panel-" + key} onKeyDown={event => { if (moveTab(event.key, index)) event.preventDefault(); }} onClick={() => setTab(key)}>{label}</button>)}</div>
    <section className={styles.section} role="tabpanel" id="asset-panel-identity" aria-labelledby="asset-tab-identity" hidden={tab !== "identity"}><Facts entries={[["Kode alat", a.assetCode], ["Kategori", a.category], ["Pabrikan / model", [a.manufacturer, a.model].filter(Boolean).join(" · ")], ["Nomor seri", a.serial], ["Lingkup", a.fields.join(" · ")], ["Lokasi", a.location], ["Rentang pengukuran", a.range], ["Satuan", a.unit], ["Kondisi tercatat", conditionLabels[a.condition] || "Belum tercatat"], ["Status rekaman", stateLabels[a.state]], ["Catatan", a.notes]]} /><div className={styles.source}><h4>Sumber identitas</h4><SourceReference value={a.source} /></div></section>
    <section className={styles.section} role="tabpanel" id="asset-panel-calibration" aria-labelledby="asset-tab-calibration" hidden={tab !== "calibration"}><div className={styles.sectionHead}><h3>Catatan kalibrasi</h3></div>{detail.calibrations.length ? detail.calibrations.map(c => <article className={styles.record} key={c.id}><h4>{c.function ? c.function + " · " : ""}{c.certificate || "Nomor sertifikat belum tercatat"}<span className={styles.note}>Dicatat {sistuDate(c.recordedAt)}</span></h4><Facts entries={[...(assetLinksEnabled ? [["Jenis pelaksanaan", calibrationTypes[c.calibrationType || "UNKNOWN"]] as [string, string]] : []), ["Tanggal / tahun kalibrasi", sistuDate(c.calibratedAt, c.calibratedYear)], ["Jadwal berikutnya", calibrationDue(c)], ["Penyedia", c.provider], ["Hasil yang dilaporkan", c.result], ["Keterangan jadwal sumber", c.dueText], ["Catatan", c.notes]]} /><div className={styles.source}><SourceReference value={c.source} /></div></article>) : <Empty title="Belum ada catatan kalibrasi" text="Catat tanggal atau tahun yang diketahui, nomor sertifikat, dan sumbernya." />}<p className={styles.sourceNote}>Koreksi dicatat sebagai catatan baru. Rekaman sebelumnya tetap tersedia; tanggal dan hasil tidak disimpulkan dari tahun atau nama berkas.</p>
      {assetLinksEnabled && <section className={styles.source} aria-label="Rencana rekalibrasi terkait"><h3>Rencana rekalibrasi terkait</h3>
        {relatedPlans.length ? <ul className={styles.reviewList}>{relatedPlans.map(plan => <li key={plan.id}><div><strong><Link href={planHref(plan.id)}>{plan.data.name}</Link></strong><p>{schedulePeriod({ ...plan.data, month: plan.data.recalibration?.month })} · {externalCalibrationStageLabel(plan.data.externalCalibration?.stage)}</p><p>Total aktual: {scheduleCost(plan.externalTotals?.actual ?? null)} · satu biaya pada rencana</p><p>Biaya sumber: {scheduleCost(plan.data.costRupiah)} · {maintenanceCostKinds[plan.data.costKind] || plan.data.costKind}</p>{plan.data.recalibration?.members?.some(member => member.assetId === a.id) && <p>Baris sumber terkait: {plan.data.recalibration.members.filter(member => member.assetId === a.id).map(member => member.name).join("; ")}</p>}<p>Versi {plan.revision} · {plan.data.source || "Sumber belum tercatat"}</p></div></li>)}</ul> : <p>Belum ada rencana rekalibrasi yang ditautkan ke alat ini.</p>}
        <p className={styles.note}>Tautan rencana menunjukkan jadwal yang tersimpan. Bukti pelaksanaan tetap pada catatan kalibrasi di atas.</p>
      </section>}
    </section>
    <section className={styles.section} role="tabpanel" id="asset-panel-documents" aria-labelledby="asset-tab-documents" hidden={tab !== "documents"}><div className={styles.sectionHead}><h3>Dokumen terkait</h3>{detail.canEdit && a.state !== "ARCHIVED" && <div className={styles.actions}><button className={styles.button} onClick={onLink}>Tautkan dokumen</button><button className={styles.primary} onClick={onDocument}>Tambah bukti</button></div>}</div>{detail.documents.length ? <ul className={styles.reviewList}>{detail.documents.map(d => <li key={d.id}><div><strong>{d.title}</strong><p>{documentKinds[d.kind]} · {d.latest?.label || "Versi belum dicantumkan"}</p></div><Link href={documentHref(d.id)}>Rincian</Link></li>)}</ul> : <Empty title="Belum ada bukti yang ditautkan" text="Gunakan dokumen dari katalog atau tambahkan bukti yang belum tersedia." />}</section>
    <section className={styles.section} role="tabpanel" id="asset-panel-label" aria-labelledby="asset-tab-label" hidden={tab !== "label"}><div className={styles.sectionHead}><h3>Label identitas dan jadwal</h3><button className={styles.button} onClick={printLabel}>Cetak label</button></div><div className={styles.labelPrint} data-sistu-label><small>SATU SNSU · {a.labName}</small><strong>{a.name}</strong><p>{a.assetCode} · {a.serial || "Serial belum tercatat"}</p><div>Jadwal tercatat: <Schedules asset={a} /></div><p>{stateLabels[a.state]} · {conditionLabels[a.condition] || "Kondisi belum tercatat"}</p></div><p className={styles.note}>Label mengikuti rekaman ini. Pengesahan/kelayakan teknis mengikuti bukti yang berlaku.</p></section><History events={detail.history} /></>;
}

function DocumentDetailView({ detail, versionId, back, assetHref, onEdit, onVersion }: { detail: DocumentDetail; versionId: string; back: string; assetHref: (id: string) => string; onEdit: () => void; onVersion: () => void }) {
  const d = detail.item;
  const [fileError, setFileError] = useState("");
  const chosen = versionId ? detail.versions.find(version => version.id === versionId) : detail.versions[0];
  const other = detail.versions.filter(version => version.id !== chosen?.id);
  function versionTitle(version: DocumentVersion) {
    const label = documentVersionLabel(version.label);
    return label === "Lihat riwayat versi" ? (version.hasFile ? "Salinan tersimpan" : "Versi sumber") : label;
  }
  async function download(version: DocumentVersion) {
    setFileError("");
    try {
      await sistuDownload("/api/sistu/documents/" + d.id + "/versions/" + version.id + "/file?" + new URLSearchParams({ lab: d.laboratoryId }), version.fileName || "bukti");
    } catch (cause) {
      setFileError(cause instanceof Error ? cause.message : "Unduhan gagal.");
    }
  }
  function versionDetails(version: DocumentVersion, featured = false) {
    const source = sourceHref(version.sourceUrl);
    return <>
      <p className={styles.note}>{version.fileName || "Nama berkas belum tercatat"} · Disimpan {sistuDate(version.recordedAt)}</p>
      <div className={styles.actions}>
        {version.hasFile && <button className={featured ? styles.primary : styles.button} onClick={() => void download(version)}><Download size={15} aria-hidden="true" />Unduh salinan</button>}
        {source && <a href={source} target="_blank" rel="noopener noreferrer">Buka sumber asli ↗</a>}
        {!version.hasFile && !source && <p className={styles.note}>Salinan dan tautan sumber belum tersedia.</p>}
      </div>
      <details className={styles.source}><summary>Rincian sumber &amp; identitas berkas</summary>
        <Facts entries={[["Label versi pada sumber", version.label], ["Tanggal / tahun dokumen", sistuDate(version.issuedAt, version.issuedYear)], ["Urutan penyimpanan", version.sequence], ["Sumber", version.source], ["SHA256", version.checksum]]} />
      </details>
    </>;
  }
  return <>
    <Link className={styles.back} href={back}>← Kembali ke {back.includes("view=folders") ? "folder sumber" : back.includes("view=sources") ? "pengelolaan sumber" : "katalog dokumen"}</Link>
    <div className={styles.detailHeading}>
      <div><h2>{d.title}</h2><p>{[documentKinds[d.kind], d.code, ...d.fields].filter(Boolean).join(" · ")} <State value={d.state} /></p></div>
      {detail.canEdit && <div className={styles.actions}><button className={styles.button} onClick={onEdit}>Edit identitas</button>{d.state !== "ARCHIVED" && <button className={styles.button} onClick={onVersion}>Tambah versi</button>}</div>}
    </div>
    {fileError && <p className={styles.error} role="alert">{fileError}</p>}
    {chosen ? <section className={styles.versionHero} aria-label="Versi dan bukti sumber">
      <h3>{versionTitle(chosen)}</h3>{versionDetails(chosen, true)}
    </section> : <p className={styles.empty}>{versionId ? "Versi pada tautan ini tidak tersedia. Versi lain dapat dibuka di bawah." : "Belum ada versi yang tersimpan."}</p>}
    {other.length > 0 && <details className={styles.section}><summary>Versi lainnya ({other.length})</summary>
      {other.map(version => <article className={styles.record} key={version.id}><h4>{versionTitle(version)}</h4>{versionDetails(version)}</article>)}
    </details>}
    {(d.notes || detail.assets.length > 0) && <section className={styles.section}>
      {d.notes && <Facts entries={[["Catatan", d.notes]]} />}
      {detail.assets.length > 0 && <div className={styles.source}><h4>Digunakan pada</h4>{detail.assets.map(a => <p key={a.id}><Link href={assetHref(a.id)}>{a.name} · {a.serial || a.assetCode}</Link></p>)}</div>}
    </section>}
    <History events={detail.history} />
  </>;
}

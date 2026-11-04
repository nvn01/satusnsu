"use client";

import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";
import { apiFetch } from "../lib/portal-api";
import { assetSchedules, calibrationDue, conditionLabels, defaultSistuLab, documentKinds, duePrecision, eventLabels, filterAssets, filterDocuments, sistuDate, sourceHref, stateLabels, type AssetDetail, type DocumentDetail, type DocumentVersion, type LabAsset, type SistuCatalog, type SistuEvent, type SistuFilter } from "../lib/sistu";
import { usePortalAccount } from "./PortalAccount";
import SistuMaintenance from "./SistuMaintenance";
import SistuDocumentSources from "./SistuDocumentSources";
import SistuEditor, { type SistuForm } from "./SistuEditor";
import styles from "./sistu.module.css";
import SistuInfo from "./SistuInfo";
import { sistuDownload, useSistuRequest } from "../lib/use-sistu";
import SistuPersonnel from "./SistuPersonnel";
import SistuEnvironment from "./SistuEnvironment";
import SistuCapabilities from "./SistuCapabilities";
import SistuWorks from "./SistuWorks";
import SistuOverview from "./SistuOverview";
import { scopeParameters, sistuScopeHref } from "../lib/sistu-subscopes";
import { SubscopeContext } from "./SistuSubscopes";

export function SourceReference({ value }: { value: string }) {
  const url = value.match(/https:\/\/[^\s]+/)?.[0];
  const href = url ? sourceHref(url) : undefined;
  return href ? <><a href={href} target="_blank" rel="noopener noreferrer">Buka sumber ↗</a>{value !== url && <span className={styles.note}> · {value.replace(url!, "").trim()}</span>}</> : <>{value || "Belum tercatat"}</>;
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
  return module === "overview" ? <SistuOverview /> : <SistuWorkspaceBody module={module} />;
}
function SistuWorkspaceBody({ module }: { module: string }) {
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
  const scopeLists = module === "documents" && params.get("view") !== "sources" || module === "equipment" && !["insitu", "maintenance"].includes(params.get("view") || "");
  // Sources refresh their own catalogue. Re-read the workspace when leaving
  // that view, without unmounting an active upload/review after each mutation.
  const catalog = useSistuRequest<SistuCatalog>("/api/sistu?" + new URLSearchParams({ lab, ...(scopeLists ? scopeParameters(params) : {}) }), refresh * 2 + Number(sourceView));
  const selectedAsset = module === "equipment" ? params.get("asset") || "" : "";
  const selectedDocument = module === "documents" ? params.get("document") || "" : "";
  const assetDetail = useSistuRequest<AssetDetail>(selectedAsset ? "/api/sistu/assets/" + encodeURIComponent(selectedAsset) : null, refresh);
  const documentDetail = useSistuRequest<DocumentDetail>(selectedDocument ? "/api/sistu/documents/" + encodeURIComponent(selectedDocument) : null, refresh);
  const selectedLab = catalog.data?.laboratories.find(l => l.id === lab || l.code === lab);
  const canEdit = selectedLab?.canEdit ?? false;
  const filter: SistuFilter = { q: params.get("q") || "", state: params.get("state") || "", field: params.get("field") || "", kind: params.get("kind") || "", due: params.get("due") || "" };
  const assets = filterAssets(catalog.data?.assets ?? [], filter);
  const documents = filterDocuments(catalog.data?.documents ?? [], filter);
  const page = Math.max(1, Number.parseInt(params.get("p") || "1", 10) || 1);
  const total = module === "equipment" ? assets.length : documents.length;
  const pages = Math.max(1, Math.ceil(total / 20));
  const fields = [...new Set([...(catalog.data?.assets.flatMap(a => a.fields) ?? []), ...(catalog.data?.documents.flatMap(d => d.fields) ?? [])])].sort();
  const base = "/sistu/" + module;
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
    try { await sistuDownload(`/api/sistu/documents/${document.id}/versions/${document.latest.id}/file`,document.latest.fileName || "dokumen"); setNotice("Unduhan berkas dimulai."); }
    catch(cause) { setNotice(cause instanceof Error ? cause.message : "Berkas belum dapat diunduh."); }
    finally { setDownloading(false); }
  }
  return <section className={styles.page} aria-label="Ruang kerja Sistu">
    <div className={styles.scope}><div className={styles.breadcrumb}><Link className={styles.contextBack} href="/">Ruang kerja lab</Link><span aria-hidden="true">/</span><strong>{selectedLab?.name ?? "Memuat laboratorium…"}</strong></div>{catalog.data && catalog.data.laboratories.length > 1 && <label>Laboratorium<select value={selectedLab?.id ?? ""} onChange={e => { setForm(null); navigate({ lab: e.target.value, asset: "", document: "", q: "", field: "", kind: "", due: "", state: "", p: "" }); }}><option value="" disabled>Pilih laboratorium</option>{catalog.data.laboratories.map(l => <option key={l.id} value={l.id}>{l.name}</option>)}</select></label>}</div>
    <p className={styles.notice} role="status" aria-live="polite">{notice}</p>
    {selectedLab && <SubscopeContext lab={selectedLab.id} />}
    {catalog.error ? <p className={styles.error} role="alert">{catalog.error} <button className={styles.quiet} onClick={() => setRefresh(n => n + 1)}>Coba lagi</button></p> : !catalog.data ? <p role="status">Memuat ruang kerja laboratorium…</p> : <>
      {module === "personnel" && selectedLab && <SistuPersonnel key={lab} lab={selectedLab} documents={catalog.data.documents} />}
      {module === "environment" && selectedLab && <SistuEnvironment key={lab} lab={selectedLab} documents={catalog.data.documents} assets={catalog.data.assets} />}
      {module === "capabilities" && selectedLab && <SistuCapabilities key={lab} lab={selectedLab} />}
      {module === "quality" && selectedLab && <SistuWorks key={lab} lab={selectedLab} />}
      {module === "equipment" && <nav className={styles.workTabs} aria-label="Bagian Peralatan"><Link aria-current={!["insitu", "maintenance"].includes(params.get("view") || "") ? "page" : undefined} href={destination("equipment", { view: "" })}>Inventaris</Link><Link aria-current={params.get("view") === "insitu" ? "page" : undefined} href={destination("equipment", { view: "insitu" })}>Insitu</Link><Link aria-current={params.get("view") === "maintenance" ? "page" : undefined} href={destination("equipment", { view: "maintenance", asset: "" })}>Pemeliharaan &amp; Rekal</Link></nav>}
      {module === "equipment" && params.get("view") === "maintenance" && selectedLab?.canEdit && <SistuMaintenance key={selectedLab.id} lab={selectedLab.id} />}
      {module === "equipment" && params.get("view") === "insitu" && selectedLab && <SistuWorks key={lab} lab={selectedLab} insitu />}
      {module === "equipment" && !["insitu", "maintenance"].includes(params.get("view") || "") && (selectedAsset ? <>{assetDetail.error ? <p className={styles.error} role="alert">{assetDetail.error}</p> : !assetDetail.data ? <p role="status">Memuat rincian alat…</p> : <EquipmentDetail detail={assetDetail.data} back={destination("equipment", Object.fromEntries([...params].filter(([key]) => !["asset", "lab"].includes(key))))} documentHref={id => destination("documents", { document: id })} onEdit={() => setForm({ type: "asset", asset: assetDetail.data!.item })} onCalibration={() => setForm({ type: "calibration", asset: assetDetail.data!.item })} onDocument={() => setForm({ type: "document", assetId: assetDetail.data!.item.id })} onLink={() => setForm({ type: "link", asset: assetDetail.data!.item, linked: assetDetail.data!.documents.map(d => d.id) })} />}</> : <>
        <div className={styles.toolbar}><div><h3>Daftar peralatan</h3><span className={styles.note}>{total} alat sesuai filter</span></div><div className={styles.actions}><button className={styles.button} disabled={downloading} onClick={() => download("assets")}>{downloading ? "Menyiapkan…" : "Unduh Excel"}</button>{canEdit && <button className={styles.primary} onClick={() => setForm({ type: "asset" })}>Tambah alat</button>}</div></div>
        <Filters key={params.toString()} filter={filter} fields={fields} equipment onChange={patch => navigate({ ...patch, p: "" })} />
        <section className={styles.section}>{assets.length ? <table className={styles.table}><thead><tr><th>Alat &amp; identitas</th><th>Lingkup / lokasi</th><th>Kondisi &amp; rekaman</th><th>Jadwal tercatat</th><th>Aksi</th></tr></thead><tbody>{assets.slice((page - 1) * 20, page * 20).map(a => <tr key={a.id}><td><strong>{a.name}</strong><small>{[a.manufacturer, a.model].filter(Boolean).join(" · ")}</small><small>{a.serial ? "SN " + a.serial : "Serial belum tercatat"}</small></td><td data-label="Penggunaan"><span>{a.fields.join(" · ") || "Belum tercatat"}<small>{a.location || "Lokasi belum tercatat"}</small></span></td><td data-label="Kondisi"><span>{conditionLabels[a.condition] || "Belum tercatat"}<small><State value={a.state} /></small></span></td><td data-label="Jadwal"><span><Schedules asset={a} /></span></td><td><div className={styles.rowActions}><Link href={destination("equipment", { ...filter, p: String(page), asset: a.id })}>Rincian</Link>{canEdit && <button className={styles.quiet} onClick={() => setForm({ type: "asset", asset: a })}>Edit</button>}</div></td></tr>)}</tbody></table> : <Empty title="Belum ada alat pada cakupan ini" text="Coba filter lain atau tambahkan rekaman dari sumber laboratorium." />}
        <Pagination page={page} pages={pages} onChange={p => navigate({ p: String(p) })} />
        <SistuInfo label="Sumber dan cara membaca"><p>Draf memerlukan tinjauan pemilik sumber. Kondisi alat, status pencatatan dan jadwal ditampilkan terpisah. Tahun saja tetap bertahun; “–” tidak berarti nol. Catatan kalibrasi terakhir per fungsi berarti yang paling akhir dicatat, dengan seluruh riwayat pada rincian.</p></SistuInfo></section>
      </>)}
      {module === "documents" && !selectedDocument && <nav className={styles.workTabs} aria-label="Bagian Dokumen"><Link aria-current={params.get("view") !== "sources" ? "page" : undefined} href={destination("documents", { view: "" })}>Katalog dokumen</Link><Link aria-current={params.get("view") === "sources" ? "page" : undefined} href={destination("documents", { view: "sources" })}>Sumber &amp; impor</Link></nav>}
      {sourceView && !selectedDocument && selectedLab?.canEdit && <SistuDocumentSources key={selectedLab.id} lab={selectedLab.id} />}
      {module === "documents" && (params.get("view") !== "sources" || !!selectedDocument) && (selectedDocument ? <>{documentDetail.error ? <p className={styles.error} role="alert">{documentDetail.error}</p> : !documentDetail.data ? <p role="status">Memuat dokumen dan versinya…</p> : <DocumentDetailView detail={documentDetail.data} back={destination("documents", Object.fromEntries([...params].filter(([key]) => !["document", "lab"].includes(key))))} assetHref={id => destination("equipment", { asset: id })} onEdit={() => setForm({ type: "document", document: documentDetail.data!.item })} onVersion={() => setForm({ type: "version", document: documentDetail.data!.item })} />}</> : <>
        <div className={styles.toolbar}><div><h3>Dokumen laboratorium</h3><span className={styles.note}>{total} dokumen sesuai filter</span></div><div className={styles.actions}><button className={styles.button} disabled={downloading} onClick={() => download("documents")}>Unduh Excel</button>{canEdit && <button className={styles.primary} onClick={() => setForm({ type: "document" })}>Tambah dokumen</button>}</div></div>
        <Filters key={params.toString()} filter={filter} fields={fields} onChange={patch => navigate({ ...patch, p: "" })} />
        <section className={styles.section}>{documents.length ? <table className={styles.table}><thead><tr><th>Judul / kode</th><th>Jenis &amp; lingkup</th><th>Versi sumber</th><th>Rekaman</th><th>Aksi</th></tr></thead><tbody>{documents.slice((page - 1) * 20, page * 20).map(d => <tr key={d.id}><td><strong>{d.title}</strong><small>{d.code || "Kode belum dicantumkan"}</small></td><td data-label="Jenis"><span>{documentKinds[d.kind]}<small>{d.fields.join(" · ") || "Lingkup belum tercatat"}</small></span></td><td data-label="Versi"><span>{d.latest?.label || "Belum dicantumkan"}<small>{sistuDate(d.latest?.issuedAt || "", d.latest?.issuedYear || 0)}</small></span></td><td data-label="Rekaman"><span><State value={d.state} /><small>Ditautkan ke {d.assetCount} alat</small></span></td><td><div className={styles.rowActions}><Link href={destination("documents", { ...filter, p: String(page), document: d.id })}>Rincian</Link>{d.latest?.hasFile && <button className={styles.quiet} disabled={downloading} onClick={() => void downloadDocument(d)}>Unduh</button>}{canEdit && d.state !== "ARCHIVED" && <button className={styles.quiet} onClick={() => setForm({ type: "version", document: d })}>Versi baru</button>}</div></td></tr>)}</tbody></table> : <Empty title="Belum ada dokumen pada cakupan ini" text="Unggah berkas pendukung ke aplikasi. Dokumen yang sama dapat digunakan kembali dari rincian alat atau pekerjaan." />}
        <Pagination page={page} pages={pages} onChange={p => navigate({ p: String(p) })} /><p className={styles.sourceNote}>Versi sumber dan urutan penyimpanan dibedakan. “Dicatat” menunjukkan rekaman telah dilengkapi; pengesahan teknis tetap mengikuti bukti dan kewenangan yang berlaku.</p></section>
      </>)}
      {form && selectedLab?.canEdit && <SistuEditor key={pathname + ":" + lab + ":" + form.type + ":" + (form.asset?.id || form.document?.id || "new")} form={form} lab={selectedLab} documents={catalog.data.documents} onClose={() => { setForm(null); if (params.has("new")) navigate({new:""}); }} onSaved={saved} />}
    </>}
  </section>;
}

function Empty({ title, text }: { title: string; text: string }) { return <div className={styles.empty}><strong>{title}</strong><p>{text}</p></div>; }
function Pagination({ page, pages, onChange }: { page: number; pages: number; onChange: (p: number) => void }) { return pages > 1 || page > 1 ? <nav className={styles.pagination} aria-label="Halaman daftar Sistu"><button className={styles.button} disabled={page <= 1} onClick={() => onChange(page - 1)}>Sebelumnya</button><span>Halaman {page} / {pages}</span><button className={styles.button} disabled={page >= pages} onClick={() => onChange(page + 1)}>Berikutnya</button></nav> : null; }
function Filters({ filter, fields, equipment = false, onChange }: { filter: SistuFilter; fields: string[]; equipment?: boolean; onChange: (patch: Record<string, string>) => void }) {
  const [query, setQuery] = useState(filter.q);
  return <form className={styles.toolbar} onSubmit={e => { e.preventDefault(); onChange({ q: query.trim() }); }}><div className={styles.filters}><label>Cari<input type="search" value={query} maxLength={200} placeholder={equipment ? "Nama, model, serial atau lokasi" : "Judul atau kode dokumen"} onChange={e => setQuery(e.target.value)} /></label><label>Status rekaman<select value={filter.state} onChange={e => onChange({ state: e.target.value })}><option value="">Semua yang belum diarsipkan</option>{Object.entries(stateLabels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>{fields.length > 0 && <label>Lingkup<select value={filter.field} onChange={e => onChange({ field: e.target.value })}><option value="">Semua lingkup</option>{fields.map(f => <option key={f}>{f}</option>)}</select></label>}{equipment ? <label>Ketelitian jadwal<select value={filter.due} onChange={e => onChange({ due: e.target.value })}><option value="">Semua jadwal</option><option value="exact">Tanggal lengkap</option><option value="year">Tahun saja</option><option value="unknown">Tanpa tanggal/tahun</option></select></label> : <label>Jenis dokumen<select value={filter.kind} onChange={e => onChange({ kind: e.target.value })}><option value="">Semua jenis</option>{Object.entries(documentKinds).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>}<button className={styles.button}>Cari</button>{Object.values(filter).some(Boolean) && <button className={styles.quiet} type="button" onClick={() => onChange({ q: "", state: "", field: "", due: "", kind: "" })}>Reset filter</button>}</div></form>;
}


function EquipmentDetail({ detail, back, documentHref, onEdit, onCalibration, onDocument, onLink }: { detail: AssetDetail; back: string; documentHref: (id: string) => string; onEdit: () => void; onCalibration: () => void; onDocument: () => void; onLink: () => void }) {
  const a = detail.item; const [tab, setTab] = useState("identity");
  function printLabel() { document.body.classList.add("sistu-print-label"); window.print(); document.body.classList.remove("sistu-print-label"); }
  return <><Link className={styles.back} href={back}>← Kembali ke daftar alat</Link><div className={styles.detailHeading}><div><h2>{a.name}</h2><p>{[a.manufacturer, a.model, a.serial && "SN " + a.serial].filter(Boolean).join(" · ")}</p><p><State value={a.state} /></p></div>{detail.canEdit && <button className={styles.button} onClick={onEdit}>Edit rekaman alat</button>}</div><div className={styles.tabs} role="tablist" aria-label="Rincian alat">{[["identity", "Identitas"], ["calibration", "Kalibrasi"], ["documents", "Dokumen"], ["label", "Label"]].map(([key, label]) => <button key={key} role="tab" id={"asset-tab-" + key} aria-selected={tab === key} aria-controls={"asset-panel-" + key} onClick={() => setTab(key)}>{label}</button>)}</div>
    <section className={styles.section} role="tabpanel" id="asset-panel-identity" aria-labelledby="asset-tab-identity" hidden={tab !== "identity"}><Facts entries={[["Kode alat", a.assetCode], ["Kategori", a.category], ["Pabrikan / model", [a.manufacturer, a.model].filter(Boolean).join(" · ")], ["Nomor seri", a.serial], ["Lingkup", a.fields.join(" · ")], ["Lokasi", a.location], ["Rentang pengukuran", a.range], ["Satuan", a.unit], ["Kondisi tercatat", conditionLabels[a.condition] || "Belum tercatat"], ["Status rekaman", stateLabels[a.state]], ["Catatan", a.notes]]} /><div className={styles.source}><h4>Sumber identitas</h4><SourceReference value={a.source} /></div></section>
    <section className={styles.section} role="tabpanel" id="asset-panel-calibration" aria-labelledby="asset-tab-calibration" hidden={tab !== "calibration"}><div className={styles.sectionHead}><h3>Catatan kalibrasi</h3>{detail.canEdit && a.state !== "ARCHIVED" && <button className={styles.button} onClick={onCalibration}>Catat kalibrasi</button>}</div>{detail.calibrations.length ? detail.calibrations.map(c => <article className={styles.record} key={c.id}><h4>{c.function ? c.function + " · " : ""}{c.certificate || "Nomor sertifikat belum tercatat"}<span className={styles.note}>Dicatat {sistuDate(c.recordedAt)}</span></h4><Facts entries={[["Tanggal / tahun kalibrasi", sistuDate(c.calibratedAt, c.calibratedYear)], ["Jadwal berikutnya", calibrationDue(c)], ["Penyedia", c.provider], ["Hasil yang dilaporkan", c.result], ["Keterangan jadwal sumber", c.dueText], ["Catatan", c.notes]]} /><p className={styles.source}><SourceReference value={c.source} /></p></article>) : <Empty title="Belum ada catatan kalibrasi" text="Catat tanggal atau tahun yang diketahui, nomor sertifikat, dan sumbernya." />}<p className={styles.sourceNote}>Koreksi dicatat sebagai catatan baru. Rekaman sebelumnya dipertahankan; tanggal dan hasil tidak disimpulkan dari tahun atau nama berkas.</p></section>
    <section className={styles.section} role="tabpanel" id="asset-panel-documents" aria-labelledby="asset-tab-documents" hidden={tab !== "documents"}><div className={styles.sectionHead}><h3>Dokumen terkait</h3>{detail.canEdit && a.state !== "ARCHIVED" && <div className={styles.actions}><button className={styles.button} onClick={onLink}>Tautkan dokumen</button><button className={styles.primary} onClick={onDocument}>Tambah bukti</button></div>}</div>{detail.documents.length ? <ul className={styles.reviewList}>{detail.documents.map(d => <li key={d.id}><div><strong>{d.title}</strong><p>{documentKinds[d.kind]} · {d.latest?.label || "Versi belum dicantumkan"}</p></div><Link href={documentHref(d.id)}>Rincian</Link></li>)}</ul> : <Empty title="Belum ada bukti yang ditautkan" text="Gunakan dokumen dari katalog atau tambahkan bukti yang belum tersedia." />}</section>
    <section className={styles.section} role="tabpanel" id="asset-panel-label" aria-labelledby="asset-tab-label" hidden={tab !== "label"}><div className={styles.sectionHead}><h3>Label identitas dan jadwal</h3><button className={styles.button} onClick={printLabel}>Cetak label</button></div><div className={styles.labelPrint} data-sistu-label><small>SATU SNSU · {a.labName}</small><strong>{a.name}</strong><p>{a.assetCode} · {a.serial || "Serial belum tercatat"}</p><div>Jadwal tercatat: <Schedules asset={a} /></div><p>{stateLabels[a.state]} · {conditionLabels[a.condition] || "Kondisi belum tercatat"}</p></div><p className={styles.note}>Label mengikuti rekaman ini. Pengesahan/kelayakan teknis mengikuti bukti yang berlaku.</p></section><History events={detail.history} /></>;
}

function DocumentDetailView({ detail, back, assetHref, onEdit, onVersion }: { detail: DocumentDetail; back: string; assetHref: (id: string) => string; onEdit: () => void; onVersion: () => void }) {
  const d = detail.item; const [fileError, setFileError] = useState("");
  async function download(v: DocumentVersion) { try { const response = await apiFetch("/api/sistu/documents/" + d.id + "/versions/" + v.id + "/file", { credentials: "same-origin", cache: "no-store" }); if (!response.ok) { const body = await response.json(); throw new Error(body.error || "Berkas belum dapat diunduh."); } const url = URL.createObjectURL(await response.blob()); const a = document.createElement("a"); a.href = url; a.download = v.fileName || "bukti"; document.body.append(a); a.click(); a.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000); } catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setFileError(cause instanceof Error ? cause.message : "Unduhan gagal."); } }
  return <><Link className={styles.back} href={back}>← Kembali ke katalog dokumen</Link><div className={styles.detailHeading}><div><h2>{d.title}</h2><p>{documentKinds[d.kind]} · {d.code || "Kode belum dicantumkan"}</p><p><State value={d.state} /></p></div>{detail.canEdit && <div className={styles.actions}><button className={styles.button} onClick={onEdit}>Edit identitas</button>{d.state !== "ARCHIVED" && <button className={styles.primary} onClick={onVersion}>Tambah versi</button>}</div>}</div><section className={styles.section}><Facts entries={[["Lingkup", d.fields.join(" · ")], ["Catatan", d.notes]]} />{detail.assets.length > 0 && <div className={styles.source}><h4>Digunakan pada</h4>{detail.assets.map(a => <p key={a.id}><Link href={assetHref(a.id)}>{a.name} · {a.serial || a.assetCode}</Link></p>)}</div>}</section><section className={styles.section}><h3>Versi dan bukti sumber</h3>{fileError && <p className={styles.error} role="alert">{fileError}</p>}{detail.versions.map(v => <article className={styles.record} key={v.id}><div className={styles.sectionHead}><h4>{v.label || "Label versi sumber belum dicantumkan"}</h4><span className={styles.note}>Urutan penyimpanan {v.sequence} · {sistuDate(v.recordedAt)}</span></div><Facts entries={[["Tanggal / tahun dokumen", sistuDate(v.issuedAt, v.issuedYear)], ["Nama berkas", v.fileName]]} /><p className={styles.source}>{v.source}</p><div className={styles.actions}>{v.hasFile && <button className={styles.button} onClick={() => download(v)}>Unduh berkas</button>}{sourceHref(v.sourceUrl) && <a href={sourceHref(v.sourceUrl)} target="_blank" rel="noopener noreferrer">Buka sumber ↗</a>}</div>{v.checksum && <SistuInfo label="Identitas berkas"><p className={styles.checksum}>SHA256 {v.checksum}</p></SistuInfo>}</article>)}<p className={styles.sourceNote}>Versi baru tidak menimpa bukti lama dan dimulai sebagai draf. Nomor urutan penyimpanan bukan nomor revisi teknis.</p></section><History events={detail.history} /></>;
}

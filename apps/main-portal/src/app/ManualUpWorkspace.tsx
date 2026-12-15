"use client";

import { REPORTING_YEAR } from "../lib/reporting-defaults";
import { useState, type FormEvent } from "react";
import { Download, Plus, RefreshCw } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { akipDownload, akipResponse } from "../lib/akip-api";
import { manualUpEmpty, manualUpLabel, manualUpMoney, manualUpQuery, manualUpSafeURL, type ManualUpAccess, type ManualUpData, type ManualUpDetail, type ManualUpLaboratory, type ManualUpRecord, type ManualUpRecords, type ManualUpSummary } from "../lib/manual-up";
import { AkipMessage, AkipPagination, AkipPanel, useAkipRequestIdentity, useAkipResource } from "./AkipShared";
import Link, { useRouter, useSearchParams } from "./PortalRouting";
import styles from "./manual-up.module.css";

const registerPath = "/services/manual-up";
const recordID = /^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;
const reviewStates = ["DRAFT", "VERIFIED", "REJECTED"];
const searchEncoder = new TextEncoder();
const amount = (value: number | null) => value === null ? "—" : "Rp " + value.toLocaleString("id-ID");
const message = (cause: unknown) => cause instanceof Error ? cause.message : "Permintaan belum dapat diproses.";

export default function ManualUpWorkspace() {
  const params = useSearchParams(), router = useRouter();
  const [refresh, setRefresh] = useState(0), [error, setError] = useState(""), [notice, setNotice] = useState(""), [downloading, setDownloading] = useState(false);
  const [draft, setDraft] = useState<{ register: string; record: ManualUpRecord | "new" } | null>(null);
  const access = useAkipResource<ManualUpAccess>("/api/manual-up/access", refresh);
  const laboratories = access.data?.laboratories || [], editable = laboratories.filter(item => item.canEdit);
  const requestedLab = params.get("lab") || "";
  const selectedLab = requestedLab && laboratories.find(item => item.id === requestedLab || item.code.toLowerCase() === requestedLab.toLowerCase());
  const lab = selectedLab ? selectedLab.id : "";
  const invalidLab = Boolean(access.data && requestedLab && !selectedLab);
  const requestedYear = params.get("year") || "";
  const year = requestedYear === "0" || /^(?:20\d\d|2100)$/.test(requestedYear) ? requestedYear : REPORTING_YEAR;
  const requestedState = params.get("state") || "";
  const state = reviewStates.includes(requestedState) ? requestedState : "";
  const search = (params.get("q") || "").trim();
  const longSearch = searchEncoder.encode(search).length > 160;
  const requestedPage = params.get("p") || "";
  const page = /^(?:[1-9]\d{0,4}|100000)$/.test(requestedPage) ? Number(requestedPage) : 1;
  const tab = params.get("view") === "summary" ? "summary" : "register";
  const record = params.get("record") || "";
  const detail = tab === "register" && recordID.test(record) ? record : "";
  const editorKey = params.toString();
  const editing = draft?.register === editorKey ? draft.record : null;
  const query = manualUpQuery(lab, year, state, search, page);
  const records = useAkipResource<ManualUpRecords>(access.data && !invalidLab && !longSearch && tab === "register" ? "/api/manual-up/records?" + query : null, refresh);
  const summary = useAkipResource<ManualUpSummary>(access.data && !invalidLab && tab === "summary" ? "/api/manual-up/summary?" + manualUpQuery(lab, year) : null, refresh);
  const laboratoryLabel = laboratories.length === 1 ? laboratories[0].code === "SNSU-KIMIA" ? "Kimia" : "Biologi" : "Kimia & Biologi";
  const changed = () => setRefresh(value => value + 1);
  function destination(patch: Record<string, string> = {}) {
    const next = new URLSearchParams();
    const values = {
      lab: selectedLab ? selectedLab.code.toLowerCase() : requestedLab,
      year: year === REPORTING_YEAR ? "" : year,
      q: tab === "register" ? search : "",
      state: tab === "register" ? state : "",
      p: tab === "register" && page > 1 ? String(page) : "",
      view: tab === "summary" ? "summary" : "",
      ...patch,
    };
    Object.entries(values).forEach(([key, value]) => { if (value) next.set(key, value); });
    return registerPath + (next.size ? "?" + next : "");
  }
  function navigate(patch: Record<string, string>) {
    setNotice(""); setError("");
    router.push(destination(patch), { scroll: false });
  }
  function filter(key: string, value: string) { navigate({ [key]: value, p: "" }); }
  function searchRecords(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const value = String(new FormData(event.currentTarget).get("q") || "").trim();
    if (searchEncoder.encode(value).length > 160) setError("Pencarian terlalu panjang.");
    else if (value !== search) filter("q", value);
  }
  async function download() {
    setDownloading(true); setError("");
    try { await akipDownload("/api/manual-up/export?" + query, "UP-manual.xlsx"); }
    catch (cause) { setError(message(cause)); }
    finally { setDownloading(false); }
  }
  const lastPage = records.data ? Math.max(1, Math.ceil(records.data.total / records.data.pageSize)) : 1;
  return <section className={styles.page}>
    <header className={styles.heading}><div><h1>UP manual · {laboratoryLabel}</h1></div><div className={styles.actions}><button type="button" onClick={changed} disabled={access.busy}><RefreshCw size={15} aria-hidden="true" />Muat ulang</button>{!invalidLab && editable.length > 0 && <button type="button" className={styles.primary} onClick={() => setDraft({ register: editorKey, record: "new" })}><Plus size={15} aria-hidden="true" />Tambah transaksi</button>}</div></header>
    <AkipMessage busy={access.busy && !access.data} error={access.error} />
    {invalidLab && <p role="alert" className={styles.error}>Laboratorium pada tautan ini tidak tersedia untuk akun Anda. <Link href={destination({ lab: "", p: "" })}>Buka UP sesuai akses</Link></p>}
    {access.data && !invalidLab && <>
      <nav className={styles.tabs} aria-label="Tampilan UP manual"><button type="button" aria-current={tab === "register" ? "page" : undefined} onClick={() => { if (tab !== "register") navigate({ view: "" }); }}>Register transaksi</button><button type="button" aria-current={tab === "summary" ? "page" : undefined} onClick={() => { if (tab !== "summary") navigate({ view: "summary", q: "", state: "", p: "" }); }}>Ringkasan ditinjau</button></nav>
      <div className={styles.filters}>
        <label>Laboratorium<select value={lab} onChange={event => filter("lab", laboratories.find(item => item.id === event.target.value)?.code.toLowerCase() || "")}><option value="">Seluruh akses</option>{laboratories.map(item => <option value={item.id} key={item.id}>{item.name}</option>)}</select></label>
        <label>Tahun pencatatan<select value={year} onChange={event => filter("year", event.target.value === REPORTING_YEAR ? "" : event.target.value)}><option value="0">Semua tahun</option>{Array.from(new Set([Number(REPORTING_YEAR), ...access.data.years, ...(year === "0" ? [] : [Number(year)])])).sort((a, b) => b - a).map(value => <option key={value}>{value}</option>)}</select></label>
        {tab === "register" && <><label>Tinjauan<select value={state} onChange={event => filter("state", event.target.value)}><option value="">Semua status</option>{reviewStates.map(value => <option key={value} value={value}>{manualUpLabel(value)}</option>)}</select></label>
          <form className={styles.search} onSubmit={searchRecords}><label>Cari transaksi<input key={search} name="q" type="search" defaultValue={search} maxLength={160} placeholder="Nomor, skema, atau pelanggan" /></label><button type="submit">Cari</button></form></>}
      </div>
      {notice && <p role="status" className={styles.note}>{notice}</p>}{error && <p role="alert" className={styles.error}>{error}</p>}
      {tab === "register" ? <>
        <div className={styles.toolbar}><p>{records.data ? `${records.data.total.toLocaleString("id-ID")} transaksi` : "Register mengikuti akses akun"}</p><button type="button" disabled={longSearch || records.busy || downloading} onClick={() => void download()}><Download size={15} aria-hidden="true" />{downloading ? "Menyiapkan…" : "Unduh Excel"}</button></div>
        <AkipMessage busy={records.busy && !records.data} error={records.error} />
        {longSearch && <p role="alert" className={styles.error}>Pencarian pada tautan ini terlalu panjang. <Link href={destination({ q: "", p: "" })}>Hapus pencarian</Link></p>}
        {records.data && (records.data.rows.length ? <><div className={styles.tableWrap}><table><thead><tr><th scope="col">Transaksi / skema</th><th scope="col">Laboratorium / pelanggan</th><th scope="col">Tanggal sumber</th><th scope="col">Tinjauan</th><th scope="col">Aksi</th></tr></thead><tbody>{records.data.rows.map(row => <tr key={row.id}><td><strong>{row.data.orderNumber || row.data.certificateNumber}</strong><span>{row.data.scheme}</span><small>{row.sourceKey} · versi {row.revision}</small></td><td>{row.laboratory}<span>{row.data.customer || "Pelanggan belum dicatat"}</span><small>{row.data.customerKind === "INTERNAL" ? "Internal" : row.data.customerKind === "EXTERNAL" ? "Eksternal" : "Jenis belum diketahui"}</small></td><td>Daftar: {row.data.registeredAt || "Belum diketahui"}<span>Pengesahan: {row.data.authorizedAt || "Belum diketahui"}</span></td><td><strong>{manualUpLabel(row.state)}</strong>{row.conflicts > 0 && <span className={styles.warning}>{row.conflicts} kecocokan identitas perlu diperiksa</span>}{row.data.withdrawn && <span>Penarikan diajukan</span>}{row.included && <small>Versi ditinjau tersedia dalam ringkasan</small>}</td><td><Link href={destination({ record: row.id })} scroll={false} aria-label={`Rincian ${row.data.orderNumber || row.data.certificateNumber || row.data.scheme}`}>Rincian</Link></td></tr>)}</tbody></table></div><AkipPagination page={records.data.page} pageSize={records.data.pageSize} total={records.data.total} busy={records.busy} onPage={value => navigate({ p: value > 1 ? String(value) : "" })} /></> : <p className={styles.empty}>{records.data.total && page > lastPage ? <>Halaman ini tidak tersedia. <Link href={destination({ p: lastPage > 1 ? String(lastPage) : "" })}>Buka halaman {lastPage}</Link></> : "Belum ada transaksi yang sesuai filter ini."}</p>)}
      </> : <>
        <AkipMessage busy={summary.busy && !summary.data} error={summary.error} />
        {summary.data && <><dl className={styles.stats}><div><dt>Transaksi ditinjau</dt><dd>{summary.data.reviewedRecords}</dd></div><div><dt>Memiliki tanggal daftar</dt><dd>{summary.data.registeredRecords}</dd></div><div><dt>Sertifikat dengan pengesahan</dt><dd>{summary.data.certificates}</dd></div><div><dt>Tanggal daftar belum diketahui</dt><dd>{summary.data.unknownRegistrationDates}</dd></div><div><dt>Tanggal pengesahan belum diketahui</dt><dd>{summary.data.unknownApprovalDates}</dd></div></dl><div className={styles.tableWrap}><table><thead><tr><th scope="col">Periode tanggal sumber</th><th scope="col">Pendaftaran</th><th scope="col">Sertifikat disahkan</th></tr></thead><tbody>{summary.data.quarters.map(row => <tr key={`${row.year}-${row.quarter}`}><th scope="row">{row.year} · TW {row.quarter}</th><td>{row.requests}</td><td>{row.certificates}</td></tr>)}{!summary.data.quarters.length && <tr><td colSpan={3}>Belum ada tanggal sumber yang dapat dikelompokkan.</td></tr>}</tbody></table></div></>}
      </>}
    </>}
    {detail && access.data && !invalidLab && !editing && <ManualUpDetails key={detail} id={detail} lab={lab} refresh={refresh} onClose={() => router.replace(destination(), { scroll: false })} onChanged={changed} onEdit={record => setDraft({ register: editorKey, record })} />}
    {editing && !invalidLab && <ManualUpEditor record={editing === "new" ? null : editing} laboratories={editable} initialLab={lab} onClose={() => setDraft(null)} onSaved={(id, savedLab) => {
      setDraft(null); setNotice("Draf tersimpan. Periksa identitas sumber sebelum meninjaunya."); changed();
      if (id !== detail) {
        const changedLab = lab && savedLab !== lab;
        const nextLab = laboratories.find(item => item.id === savedLab)?.code.toLowerCase() || savedLab;
        router.push(destination({ ...(changedLab ? { lab: nextLab, p: "" } : {}), view: "", record: id }), { scroll: false });
      }
    }} />}
  </section>;
}

function ManualUpDetails({ id, lab, refresh, onClose, onChanged, onEdit }: { id: string; lab: string; refresh: number; onClose: () => void; onChanged: () => void; onEdit: (record: ManualUpRecord) => void }) {
  const resource = useAkipResource<ManualUpDetail>("/api/manual-up/records/" + id, refresh);
  const outOfScope = Boolean(lab && resource.data && resource.data.record.laboratoryId !== lab);
  const data = outOfScope ? null : resource.data;
  const [note, setNote] = useState(""), [busy, setBusy] = useState(false), [error, setError] = useState(""); const requestIdentity = useAkipRequestIdentity();
  async function review(decision: string) {
    if (!data || !note.trim() || busy) return; setBusy(true); setError("");
    const path = "/api/manual-up/versions/" + data.record.versionId + "/review", payload = { revision: data.record.revision, decision, note: note.trim() };
    try { await akipResponse(await apiFetch(path, { method: "POST", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "manual-up" }, body: JSON.stringify({ ...payload, requestId: requestIdentity(path, payload) }) })); setNote(""); onChanged(); }
    catch (cause) { setError(message(cause)); } finally { setBusy(false); }
  }
  return <AkipPanel title="Rincian UP manual" onClose={onClose}><div className={styles.detail}><AkipMessage busy={resource.busy && !data} error={outOfScope ? "Rekaman tidak tersedia pada laboratorium yang dipilih." : resource.error} />{data && <>
    <div className={styles.toolbar}><div><h3>{data.record.data.scheme}</h3><p>{data.laboratory.name} · {manualUpLabel(data.record.state)} · versi {data.record.revision}</p></div>{data.laboratory.canEdit && <button type="button" onClick={() => onEdit(data.record)}>Buat koreksi</button>}</div>
    <ManualUpFacts record={data.record} />
    {data.conflicts.length > 0 && <section className={styles.conflicts}><h3>Periksa kecocokan identitas</h3><p>Kecocokan nomor belum membuktikan transaksi yang sama. Data ini ditahan dari penambahan ringkasan.</p><ul>{data.conflicts.map(item => <li key={item.source + item.id}>{item.reason}<small>{item.source} · {item.id}</small></li>)}</ul></section>}
    {data.canReview && data.record.state === "DRAFT" && <form onSubmit={event => { event.preventDefault(); void review("VERIFIED"); }} className={styles.review}><h3>Tinjau versi terbaru</h3><label>Catatan keputusan<textarea required maxLength={2000} value={note} onChange={event => setNote(event.target.value)} /></label><div className={styles.actions}><button className={styles.primary} type="submit" disabled={busy || !note.trim() || data.conflicts.length > 0 && !data.record.data.withdrawn}>{busy ? "Menyimpan…" : "Simpan sebagai ditinjau"}</button><button type="button" disabled={busy || !note.trim()} onClick={() => void review("REJECTED")}>Minta perbaikan</button></div>{error && <p className={styles.error} role="alert">{error}</p>}</form>}
    <h3>Riwayat versi</h3>{data.versions.map(version => <article className={styles.version} key={version.id}><strong>Versi {version.sequence} · {manualUpLabel(version.state)}</strong><p>{version.data.sourceReference}</p>{version.note && <p>Catatan tinjauan: {version.note}</p>}<small>Dicatat {version.recordedAt}{version.reviewedAt && ` · ditinjau ${version.reviewedAt}`}</small>{version.sequence !== data.record.revision && <ManualUpFacts record={{ ...data.record, data: version.data }} />}</article>)}
  </>}</div></AkipPanel>;
}

function ManualUpFacts({ record }: { record: ManualUpRecord }) {
  const data = record.data, url = manualUpSafeURL(data.sourceUrl);
  const facts = [["Identitas sumber", record.sourceKey], ["Tahun pencatatan", String(data.sourceYear)], ["Nomor order", data.orderNumber], ["Nomor sertifikat", data.certificateNumber], ["Pelanggan", data.customer], ["Jenis pelanggan", data.customerKind === "INTERNAL" ? "Internal" : data.customerKind === "EXTERNAL" ? "Eksternal" : "Belum diketahui"], ["Tanggal daftar", data.registeredAt], ["Tanggal pengesahan", data.authorizedAt], ["Tagihan sumber", amount(data.billedRupiah)], ["Tanggal bayar sumber", data.paidAt], ["Referensi sumber", data.sourceReference], ["Catatan", data.notes]];
  return <><dl className={styles.facts}>{facts.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value || "Belum diketahui"}</dd></div>)}</dl>{url && <p><a href={url} target="_blank" rel="noopener noreferrer">Buka sumber ↗</a></p>}{data.withdrawn && <p className={styles.warning}>Versi ini mengajukan penarikan dari ringkasan setelah ditinjau.</p>}</>;
}

function ManualUpEditor({ record, laboratories, initialLab, onClose, onSaved }: { record: ManualUpRecord | null; laboratories: ManualUpLaboratory[]; initialLab: string; onClose: () => void; onSaved: (id: string, laboratoryId: string) => void }) {
  const [data, setData] = useState<ManualUpData>(record?.data || manualUpEmpty()), [laboratoryId, setLaboratoryId] = useState(record?.laboratoryId || (laboratories.some(item => item.id === initialLab) ? initialLab : laboratories[0]?.id || "")), [sourceKey, setSourceKey] = useState(record?.sourceKey || ""), [billed, setBilled] = useState(record?.data.billedRupiah?.toString() || ""), [busy, setBusy] = useState(false), [error, setError] = useState(""); const requestIdentity = useAkipRequestIdentity();
  function field(key: keyof ManualUpData, value: string | boolean | number) { setData(previous => ({ ...previous, [key]: value })); }
  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); if (busy) return; setBusy(true); setError("");
    try { const payload = { revision: record?.revision || 0, laboratoryId, sourceKey, data: { ...data, billedRupiah: manualUpMoney(billed) } }, path = record ? "/api/manual-up/records/" + record.id + "/versions" : "/api/manual-up/records"; const result = await akipResponse<{ id: string }>(await apiFetch(path, { method: "POST", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "manual-up" }, body: JSON.stringify({ ...payload, requestId: requestIdentity(path, payload) }) })); onSaved(result.id, laboratoryId); }
    catch (cause) { setError(message(cause)); } finally { setBusy(false); }
  }
  return <AkipPanel title={record ? "Koreksi UP manual" : "Tambah transaksi UP"} subtitle="Satu isian untuk satu transaksi individual. Kosongkan tanggal atau nilai yang belum diketahui." onClose={onClose}><form className={styles.editor} onSubmit={event => void save(event)}>
    <fieldset disabled={busy}><legend>Identitas dan sumber</legend><div className={styles.formGrid}><label>Laboratorium<select required disabled={!!record} value={laboratoryId} onChange={event => setLaboratoryId(event.target.value)}>{laboratories.map(lab => <option value={lab.id} key={lab.id}>{lab.name}</option>)}</select></label><label>Tahun pencatatan<input required type="number" min={2000} max={2100} value={data.sourceYear} onChange={event => field("sourceYear", Number(event.target.value))} /></label><label>Identitas tetap sumber<input required disabled={!!record} maxLength={160} value={sourceKey} onChange={event => setSourceKey(event.target.value)} placeholder="Contoh: buku UP / nomor transaksi" /></label><label>Skema / bahan uji<input required minLength={2} maxLength={500} value={data.scheme} onChange={event => field("scheme", event.target.value)} /></label><label className={styles.full}>Referensi sumber<input required minLength={3} maxLength={2000} value={data.sourceReference} onChange={event => field("sourceReference", event.target.value)} placeholder="Nama dokumen, sheet dan baris / nomor halaman" /></label><label className={styles.full}>Tautan sumber<input type="url" maxLength={2000} value={data.sourceUrl} onChange={event => field("sourceUrl", event.target.value)} placeholder="https://… (opsional)" /></label></div></fieldset>
    <fieldset disabled={busy}><legend>Transaksi individual</legend><p className={styles.muted}>Isi setidaknya nomor order atau nomor sertifikat. Jumlah rekap bulanan tidak menjadi transaksi individual.</p><div className={styles.formGrid}><label>Nomor order<input maxLength={128} value={data.orderNumber} onChange={event => field("orderNumber", event.target.value)} /></label><label>Nomor sertifikat<input maxLength={128} value={data.certificateNumber} onChange={event => field("certificateNumber", event.target.value)} /></label><label>Pelanggan<input maxLength={500} value={data.customer} onChange={event => field("customer", event.target.value)} /></label><label>Jenis pelanggan<select value={data.customerKind} onChange={event => field("customerKind", event.target.value)}><option value="UNKNOWN">Belum diketahui</option><option value="INTERNAL">Internal</option><option value="EXTERNAL">Eksternal</option></select></label><label>Tanggal pendaftaran<input type="date" value={data.registeredAt} onChange={event => field("registeredAt", event.target.value)} /></label><label>Tanggal pengesahan<input type="date" value={data.authorizedAt} onChange={event => field("authorizedAt", event.target.value)} /></label><label>Tagihan sumber (rupiah)<input inputMode="numeric" value={billed} onChange={event => setBilled(event.target.value)} placeholder="Kosong = belum diketahui" /></label><label>Tanggal bayar pada sumber<input type="date" value={data.paidAt} onChange={event => field("paidAt", event.target.value)} /></label><label className={styles.full}>Catatan<textarea maxLength={4000} value={data.notes} onChange={event => field("notes", event.target.value)} /></label>{record && <label className={styles.check}><input type="checkbox" checked={data.withdrawn} onChange={event => field("withdrawn", event.target.checked)} />Ajukan penarikan dari ringkasan (alasan wajib pada catatan)</label>}</div></fieldset>
    {error && <p role="alert" className={styles.error}>{error}</p>}<div className={styles.actions}><button type="button" disabled={busy} onClick={onClose}>Batal</button><button type="submit" className={styles.primary} disabled={busy || !laboratoryId}>{busy ? "Menyimpan…" : "Simpan draf"}</button></div>
  </form></AkipPanel>;
}

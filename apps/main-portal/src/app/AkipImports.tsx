"use client";

import { useRef, useState, type FormEvent, type ReactNode } from "react";
import { ArrowLeft, ArrowRight, FileSpreadsheet, RefreshCw, Upload } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { akipDownload, akipMutation, akipResponse } from "../lib/akip-api";
import { akipCanSelectRow, akipChangeFields, akipDate, akipFileError, akipReviewState, akipScopeLabel, type AkipAccess, type AkipAccessResponse, type AkipBatch, type AkipBatchList, type AkipFilters, type AkipImportDetail, type AkipImportRow, type AkipKind } from "../lib/akip";
import { AkipDataFacts, AkipMessage, AkipPagination, AkipPanel, AkipStatus, useAkipRequestIdentity, useAkipResource } from "./AkipShared";
import { WorkspaceRegister } from "./WorkspaceLayout";
import styles from "./akip.module.css";

const countLabels: [keyof AkipBatch["counts"], string][] = [["new", "Baru"], ["changed", "Berubah"], ["same", "Sama"], ["conflict", "Konflik"], ["invalid", "Tidak valid"], ["skipped", "Dilewati"], ["applied", "Diterapkan"]];
function BatchCounts({ batch, status, disabled, onSelect }: { batch: AkipBatch; status: string; disabled: boolean; onSelect: (status: string) => void }) {
  return <div className={styles.importFilters} role="group" aria-label="Filter hasil pemeriksaan"><button type="button" aria-pressed={!status} disabled={disabled} onClick={() => onSelect("")}>Semua hasil</button>{countLabels.map(([key, label]) => <button type="button" key={key} data-state={key.toUpperCase()} aria-pressed={status === key.toUpperCase()} disabled={disabled} onClick={() => onSelect(status === key.toUpperCase() ? "" : key.toUpperCase())}>{label} <strong>{batch.counts[key].toLocaleString("id-ID")}</strong></button>)}</div>;
}

function ImportRowDetails({ row, onClose }: { row: AkipImportRow; onClose: () => void }) {
  const fields = akipChangeFields(row.before, row.after);
  return <AkipPanel title={row.title || "Rincian baris impor"} subtitle={`${akipScopeLabel(row.scope)} · ${row.period || row.year} · ${row.sheet} baris ${row.row}`} onClose={onClose}>
    <AkipStatus value={row.status} />
    {!!row.errors.length && <div className={styles.error}><strong>Perlu diperbaiki</strong><ul>{row.errors.map((message, index) => <li key={index}>{message}</li>)}</ul></div>}
    {!!row.warnings.length && <div className={styles.notice}><strong>Catatan pemeriksaan</strong><ul>{row.warnings.map((message, index) => <li key={index}>{message}</li>)}</ul></div>}
    {fields.length ? <><div className={styles.sectionHead}><h3>{row.before ? "Perubahan yang diusulkan" : "Data yang diusulkan"}</h3></div><div className={styles.tableWrap}><table className={styles.table}><thead><tr><th scope="col">Isian</th><th scope="col">Tersimpan</th><th scope="col">Dari unggahan</th></tr></thead><tbody>{fields.map(field => <tr key={field.key}><th scope="row">{field.label}</th><td className={styles.fieldDiff} data-variant="before">{field.before}</td><td className={styles.fieldDiff} data-variant="after">{field.after}</td></tr>)}</tbody></table></div></> : <p className={styles.comment}>Tidak ada perbedaan nilai yang dapat ditampilkan pada baris ini.</p>}
    {row.after && <><div className={styles.sectionHead}><h3>Rincian dan bukti sumber</h3></div><AkipDataFacts data={row.after} /></>}
    <p className={styles.sourceNote}>Kunci pencocokan: {row.key || "Belum ditentukan"}{row.recordId ? ` · revisi tersimpan ${row.baseRevision}` : ""}. Baris sumber digunakan untuk penelusuran; tidak menjadi ID teknis permohonan SPARTA.</p>
  </AkipPanel>;
}

function ImportPreview({ id, kinds, refresh, onClose, onChanged }: { id: string; kinds: AkipKind[]; refresh: number; onClose: () => void; onChanged: () => void }) {
  const [page, setPage] = useState(1), [status, setStatus] = useState(""), [selection, setSelection] = useState<{ revision: number | null; ids: Set<string> }>({ revision: null, ids: new Set() }), [viewRow, setViewRow] = useState<AkipImportRow | null>(null), [busy, setBusy] = useState(false), [error, setError] = useState(""), [message, setMessage] = useState(""), [localRefresh, setLocalRefresh] = useState(0);
  const requestIdentity = useAkipRequestIdentity();
  const resource = useAkipResource<AkipImportDetail>(`/api/akip/imports/${id}?` + new URLSearchParams({ page: String(page), status }), refresh + localRefresh), data = resource.data;
  const selected = data && selection.revision === data.batch.revision ? selection.ids : new Set<string>();
  const eligible = data?.rows.filter(akipCanSelectRow) || [], allPageSelected = eligible.length > 0 && eligible.every(row => selected.has(row.id));
  function clearSelection() { setSelection({ revision: null, ids: new Set() }); }
  function toggle(id: string, checked: boolean) { if (!data) return; setSelection(previous => { const next = new Set(previous.revision === data.batch.revision ? previous.ids : []); if (checked) next.add(id); else next.delete(id); return { revision: data.batch.revision, ids: next }; }); }
  function selectPage() { if (!data) return; setSelection(previous => { const next = new Set(previous.revision === data.batch.revision ? previous.ids : []); for (const row of eligible) { if (allPageSelected) next.delete(row.id); else next.add(row.id); } return { revision: data.batch.revision, ids: next }; }); }
  async function downloadSource() {
    if (!data || busy) return;
    setBusy(true); setError("");
    try { await akipDownload(`/api/akip/imports/${id}/file`, data.batch.fileName || "sumber-AKIP.xlsx"); }
    catch (cause) { setError(cause instanceof Error ? cause.message : "Sumber belum dapat diunduh."); }
    finally { setBusy(false); }
  }
  async function apply() {
    if (!data || busy || !selected.size || !data.access.canEdit) return;
    setBusy(true); setError(""); setMessage("");
    try {
      const path = `/api/akip/imports/${id}/apply`, payload = { revision: data.batch.revision, selectedRows: [...selected].sort() };
      const result = await akipMutation<{ applied: number; replayed: boolean }>(path, { ...payload, requestId: requestIdentity(path, payload) });
      clearSelection(); setLocalRefresh(value => value + 1); onChanged();
      setMessage(`${result.applied.toLocaleString("id-ID")} baris diterapkan sebagai draf${result.replayed ? " dari permintaan yang sudah diproses" : ""}. Review dan publikasi dilakukan dari rekaman terkait.`);
    } catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) { setError(cause instanceof Error ? cause.message : "Impor belum dapat diterapkan."); clearSelection(); setLocalRefresh(value => value + 1); } }
    finally { setBusy(false); }
  }
  return <section className={styles.preview} aria-label="Pratinjau impor" aria-busy={resource.busy || busy}>
    <button type="button" className={styles.backButton} disabled={busy} onClick={onClose}><ArrowLeft size={15} aria-hidden="true" />Kembali ke riwayat unggahan</button>
    <div className={styles.previewHead}><div><h3>{data?.batch.fileName || "Pratinjau unggahan"}</h3>{data && <p className={styles.batchInfo}>{akipScopeLabel(data.batch.scope)} · {data.batch.period || data.batch.year} · {akipDate(data.batch.createdAt)}</p>}</div><button type="button" disabled={!data || busy} onClick={() => void downloadSource()}>Unduh file sumber</button></div>
    <AkipMessage busy={resource.busy && !data} error={resource.error} />
    {message && <p className={styles.notice} role="status">{message}</p>}{error && <p className={styles.error} role="alert">{error}</p>}
    {data && <>
      <BatchCounts batch={data.batch} status={status} disabled={busy || resource.busy} onSelect={value => { setStatus(value); setPage(1); clearSelection(); }} />
      {data.batch.warnings.length > 0 && <div className={styles.notice}><strong>Catatan workbook</strong><ul>{data.batch.warnings.map((warning, index) => <li key={index}>{warning}</li>)}</ul></div>}
      <div className={styles.previewTools}><p>{status ? `${akipReviewState(status)} pada unggahan ini` : "Seluruh hasil pemeriksaan unggahan"} · {data.total.toLocaleString("id-ID")} baris</p><button type="button" disabled={busy || resource.busy} onClick={() => { clearSelection(); setLocalRefresh(value => value + 1); }}><RefreshCw size={14} aria-hidden="true" />Periksa ulang</button></div>
      {data.rows.length ? <div className={styles.tableWrap}><table className={styles.table}><caption>Baris baru dan berubah yang valid dapat dipilih. Konflik diperiksa sebelum diterapkan.</caption><thead><tr>{data.access.canEdit && <th className={styles.selectCell} scope="col"><input type="checkbox" aria-label="Pilih baris valid pada halaman ini" disabled={!eligible.length || busy || resource.busy} checked={allPageSelected} onChange={selectPage} /></th>}<th scope="col">Rekaman</th><th scope="col">Sumber</th><th scope="col">Hasil</th><th scope="col">Aksi</th></tr></thead><tbody>{data.rows.map(row => <tr key={row.id}>{data.access.canEdit && <td className={styles.selectCell}><input type="checkbox" aria-label={`Pilih ${row.title || row.sheet + " baris " + row.row}`} disabled={busy || resource.busy || !akipCanSelectRow(row)} checked={selected.has(row.id)} onChange={event => toggle(row.id, event.target.checked)} /></td>}<td className={styles.titleCell}><span className={styles.recordTitle}>{row.title || "Baris sumber"}</span><small>{kinds.find(item => item.code === row.kind)?.label || row.kind}</small></td><td>{row.sheet}<small>Baris {row.row}</small></td><td><AkipStatus value={row.status} />{row.errors.length > 0 && <small>{row.errors.length} masalah validasi</small>}{row.warnings.length > 0 && <small>{row.warnings.length} catatan</small>}</td><td><button type="button" onClick={() => setViewRow(row)}>Lihat perubahan</button></td></tr>)}</tbody></table></div> : <p className={styles.empty}>Tidak ada baris dengan hasil pemeriksaan ini.</p>}
      <AkipPagination page={data.page} pageSize={data.pageSize} total={data.total} busy={busy || resource.busy} onPage={setPage} />
      {data.access.canEdit && <div className={styles.previewActions}><p>{selected.size.toLocaleString("id-ID")} baris dipilih pada hasil pemeriksaan ini.</p><div className={styles.actions}><button type="button" disabled={busy || !selected.size} onClick={clearSelection}>Batalkan pilihan</button><button type="button" className={styles.primary} disabled={busy || resource.busy || !selected.size} onClick={() => void apply()}>{busy ? "Menerapkan…" : "Impor pilihan sebagai draf"}</button></div></div>}
      <p className={styles.sourceNote}>Nilai terlapor belum menjadi capaian resmi. Rekaman lama yang tidak ada pada unggahan tidak dihapus.</p>
      <p className={styles.sourceNote}>Identitas unggahan SHA256: {data.batch.checksum}</p>
    </>}
    {viewRow && <ImportRowDetails row={viewRow} onClose={() => setViewRow(null)} />}
  </section>;
}

export default function AkipImports({ access, filters, templates, kinds, refresh, onChanged, yearControl }: { access: AkipAccess; filters: AkipFilters; templates: AkipAccessResponse["templates"]; kinds: AkipKind[]; refresh: number; onChanged: () => void; yearControl: ReactNode }) {
  const [page, setPage] = useState(1), [selectedBatch, setSelectedBatch] = useState<string | null>(null), [file, setFile] = useState<File | null>(null), [scope, setScope] = useState(filters.scope || access.scopes[0] || ""), [busy, setBusy] = useState(false), [error, setError] = useState(""), [message, setMessage] = useState(""), [showTemplates, setShowTemplates] = useState(false), [showUpload, setShowUpload] = useState(false), [period, setPeriod] = useState(filters.period);
  const input = useRef<HTMLInputElement>(null);
  const resource = useAkipResource<AkipBatchList>(`/api/akip/imports?` + new URLSearchParams({ year: String(filters.year), page: String(page) }), refresh), data = resource.data;
  async function upload(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); if (!file || busy || !access.canEdit) return;
    const invalid = akipFileError(file); if (invalid) { setError(invalid); return; }
    setBusy(true); setError(""); setMessage("");
    try {
      const payload = new FormData(); payload.append("file", file); payload.append("year", String(filters.year)); payload.append("period", period); payload.append("scope", scope);
      const result = await akipResponse<{ batch: AkipBatch; replayed: boolean }>(await apiFetch("/api/akip/imports", { method: "POST", credentials: "same-origin", headers: { "X-SatuSNSU-Request": "akip" }, body: payload }));
      setSelectedBatch(result.batch.id); setShowUpload(false); setPage(1); setFile(null); if (input.current) input.current.value = ""; onChanged();
      setMessage(result.replayed ? "Unggahan yang sama sudah pernah diperiksa. Hasil pemeriksaannya dibuka kembali." : "Workbook selesai diperiksa. Tinjau perubahan sebelum mengimpor pilihan sebagai draf.");
    } catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Workbook belum dapat diunggah."); }
    finally { setBusy(false); }
  }
  return <div>
    {message && <p className={styles.notice} role="status">{message}</p>}
    {selectedBatch ? <ImportPreview key={selectedBatch} id={selectedBatch} kinds={kinds} refresh={refresh} onClose={() => { setSelectedBatch(null); setMessage(""); }} onChanged={onChanged} /> : <>
    <ol className={styles.importSteps} aria-label="Alur impor Excel">
      <li><span>1</span>Unggah workbook</li><li><span>2</span>Periksa perubahan</li><li><span>3</span>Simpan pilihan sebagai draf</li>
    </ol>
    <WorkspaceRegister title="Riwayat unggahan" count={data?.total}
      description="Tinjau hasil pemeriksaan setiap workbook dan status penerapannya."
      actions={<div className={styles.historyActions}>{yearControl}<button type="button" onClick={() => setShowTemplates(true)}><FileSpreadsheet size={14} aria-hidden="true" />Template</button>{access.canEdit && <button type="button" className={styles.primary} onClick={() => { setError(""); setFile(null); setShowUpload(true); }}><Upload size={15} aria-hidden="true" />Unggah Excel</button>}</div>}>
    <AkipMessage busy={resource.busy && !data} error={resource.error} />
    {data && (data.rows.length ? <>
      <div className={styles.tableWrap}><table className={`${styles.table} ${styles.workTable} ${styles.registerTable}`}>
        <thead><tr><th scope="col">Workbook / diunggah</th><th scope="col">Cakupan</th><th scope="col">Hasil pemeriksaan</th><th scope="col">Penerapan</th><th scope="col" className={styles.actionColumn}>Aksi</th></tr></thead>
        <tbody>{data.rows.map(batch => <tr key={batch.id}>
          <td className={styles.titleCell}><strong>{batch.fileName}</strong><small>{akipDate(batch.createdAt)}</small></td>
          <td data-label="Cakupan">{akipScopeLabel(batch.scope)}<small>{batch.period || batch.year}</small></td>
          <td data-label="Hasil pemeriksaan">{batch.counts.new.toLocaleString("id-ID")} baru · {batch.counts.changed.toLocaleString("id-ID")} berubah<small>{batch.counts.conflict.toLocaleString("id-ID")} konflik · {batch.counts.invalid.toLocaleString("id-ID")} tidak valid</small></td>
          <td data-label="Penerapan"><AkipStatus value={batch.status} /><small>{batch.counts.applied.toLocaleString("id-ID")} baris diterapkan</small></td>
          <td><button type="button" disabled={busy} onClick={() => setSelectedBatch(batch.id)}>Tinjau <ArrowRight size={13} aria-hidden="true" /></button></td>
        </tr>)}</tbody>
      </table></div>
      <AkipPagination page={data.page} pageSize={data.pageSize} total={data.total} busy={resource.busy} onPage={setPage} />
    </> : <p className={styles.empty}>Belum ada unggahan pada tahun ini. Pemeriksaan workbook akan muncul di sini beserta hasil dan riwayat penerapannya.</p>)}
    </WorkspaceRegister>
    </>}
    {showUpload && <AkipPanel title="Unggah workbook AKIP" subtitle="File diperiksa terlebih dahulu. Data yang dipilih kemudian disimpan sebagai draf." onClose={() => { if (!busy) setShowUpload(false); }}>
      {error && <p className={styles.error} role="alert">{error}</p>}
      <form onSubmit={upload} aria-busy={busy}><div className={styles.form}>
        <label className={styles.full}>Berkas Excel<input ref={input} type="file" accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" required disabled={busy} onChange={event => { const next = event.target.files?.[0] || null; setFile(next); setError(next ? akipFileError(next) : ""); }} /><small className={styles.subtle}>Format .xlsx · maksimal 16 MiB · tahun {filters.year}</small></label>
        <label>Cakupan unggahan<select value={scope} required disabled={busy} onChange={event => setScope(event.target.value)}>{access.scopes.map(value => <option key={value} value={value}>{akipScopeLabel(value)}</option>)}</select></label>
        <label>Periode laporan<input type="month" value={period} min={`${filters.year}-01`} max={`${filters.year}-12`} disabled={busy} onChange={event => setPeriod(event.target.value)} /><small className={styles.subtle}>Kosongkan bila periode mengikuti isi workbook.</small></label>
      </div><div className={styles.panelFooter}><button type="button" disabled={busy} onClick={() => setShowUpload(false)}>Batal</button><button type="submit" className={styles.primary} disabled={busy || !file || !!akipFileError(file)}><Upload size={15} aria-hidden="true" />{busy ? "Memeriksa workbook…" : "Unggah & periksa"}</button></div></form>
    </AkipPanel>}
    {showTemplates && <AkipPanel title="Template yang dikenali" subtitle="Pemetaan sheet mengikuti jenis rekaman dan sumber yang telah diperiksa." onClose={() => setShowTemplates(false)}>{templates.length ? <div className={styles.tableWrap}><table className={styles.table}><thead><tr><th scope="col">Sheet / template</th><th scope="col">Jenis rekaman</th><th scope="col">Kegunaan</th></tr></thead><tbody>{templates.map((template, index) => <tr key={template.sheet + index}><th scope="row">{template.sheet}</th><td>{kinds.find(item => item.code === template.kind)?.label || template.kind}</td><td>{template.description}</td></tr>)}</tbody></table></div> : <p className={styles.empty}>Belum ada deskripsi template yang tersedia dari server.</p>}<p className={styles.sourceNote}>Formula dan rekap turunan diperiksa sebagai sumber. Nilai cache, data kosong, dan perubahan struktur tidak otomatis menjadi data resmi.</p></AkipPanel>}
  </div>;
}

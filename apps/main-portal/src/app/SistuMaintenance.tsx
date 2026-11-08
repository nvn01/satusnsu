"use client";

import { useState, type FormEvent } from "react";
import { Download, Plus, Upload } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { sistuDownload, useSistuRequest } from "../lib/use-sistu";
import { emptyMaintenance, maintenanceAmount, maintenanceCostKinds, maintenanceStates, type MaintenanceCandidate, type MaintenanceData, type MaintenanceRecord } from "../lib/sistu-maintenance";
import type { LabAsset } from "../lib/sistu";
import SistuModal from "./SistuModal";
import SistuInfo from "./SistuInfo";
import styles from "./sistu.module.css";
import { WorkspaceRegister } from "./WorkspaceLayout";
import layout from "./workspace-layout.module.css";

type List = { items: MaintenanceRecord[]; assets: LabAsset[]; notes: string[] };
type Preview = { items: MaintenanceCandidate[]; checksum: string; counts: Record<string, number>; excludedRows: number; notes: string[] };
async function mutation(path: string, body: unknown, method = "POST") {
  const response = await apiFetch(path, { method, credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify(body) });
  const result = await response.json(); if (!response.ok) throw new Error(result.error || "Perubahan belum dapat diproses."); return result;
}
function fileContent(file: File): Promise<string> { return new Promise((resolve, reject) => { const reader = new FileReader(); reader.onerror = () => reject(new Error("Berkas belum dapat dibaca.")); reader.onload = () => resolve(String(reader.result).split(",")[1]); reader.readAsDataURL(file); }); }

export default function SistuMaintenance({ lab }: { lab: string }) {
  const [kind, setKind] = useState("MAINTENANCE"), [year, setYear] = useState("0"), [q, setQ] = useState(""), [refresh, setRefresh] = useState(0), [notice, setNotice] = useState("");
  const [editor, setEditor] = useState<MaintenanceRecord | "new" | null>(null), [importing, setImporting] = useState(false), [exporting, setExporting] = useState(false), [exportError, setExportError] = useState("");
  const { data, error } = useSistuRequest<List>(lab ? "/api/sistu/maintenance?" + new URLSearchParams({ lab, kind, year, q }) : null, refresh);
  const years = [...new Set((data?.items || []).map(r => r.data.year).filter(Boolean))].sort((a, b) => b - a);
  function changed(message: string) { setNotice(message); setEditor(null); setImporting(false); setRefresh(n => n + 1); }
  async function download() { setExporting(true); setExportError(""); try { await sistuDownload("/api/sistu/maintenance/export?" + new URLSearchParams({ lab, kind, year, q }), "pemeliharaan-rekalibrasi-sistu.xlsx"); } catch (e) { setExportError(e instanceof Error ? e.message : "Ekspor gagal."); } finally { setExporting(false); } }
  return <section className={styles.page} aria-label="Pemeliharaan dan rencana rekalibrasi">
    <div className={`${layout.segmented} ${styles.registerModes}`} role="group" aria-label="Jenis rekaman peralatan">
      {[["MAINTENANCE", "Pemeliharaan"], ["RECALIBRATION_PLAN", "Rencana rekalibrasi"]].map(([value, label]) => <button type="button" className={styles.button} key={value} aria-pressed={kind === value} onClick={() => { setKind(value); setYear("0"); }}>{label}</button>)}
    </div>
    <WorkspaceRegister title={kind === "MAINTENANCE" ? "Rekaman pemeliharaan" : "Rencana rekalibrasi"} count={data?.items.length}
      description="Jadwal, status, dan biaya sebagaimana tercantum pada sumber laboratorium."
      actions={<><button className={styles.button} disabled={exporting} onClick={download}><Download size={15} aria-hidden="true" />{exporting ? "Menyiapkan…" : "Unduh Excel"}</button><button className={styles.button} onClick={() => setImporting(true)}><Upload size={15} aria-hidden="true" />Impor dan review</button><button className={styles.primary} onClick={() => setEditor("new")}><Plus size={15} aria-hidden="true" />Tambah rekaman</button></>}
      filters={<div className={styles.registerFilters}>
        <label className={styles.liveSearch}>Cari rekaman<input type="search" value={q} onChange={event => setQ(event.target.value)} maxLength={200} placeholder="Nama, sumber, atau catatan" /></label>
        <label>Tahun sumber<select value={year} onChange={event => setYear(event.target.value)}><option value="0">Semua tahun</option>{[...new Set([...years, ...(year === "0" ? [] : [Number(year)])])].map(value => <option key={value} value={value}>{value}</option>)}</select></label>
      </div>}>
    {notice && <p className={styles.notice} role="status">{notice}</p>}{(error || exportError) && <p className={styles.error} role="alert">{error || exportError}</p>}
    {!data && !error && <p role="status">Memuat register…</p>}
    {data && <>
      {data.items.length ? <table className={`${styles.table} ${styles.maintenanceRegister}`}>
        <thead><tr><th scope="col">{kind === "MAINTENANCE" ? "Pemeliharaan" : "Standar / rencana rekalibrasi"}</th><th scope="col">Periode sumber</th><th scope="col">Status</th><th scope="col">Biaya tercatat</th><th scope="col">Aksi</th></tr></thead>
        <tbody>{data.items.map(item => <tr key={item.id}>
          <td><strong>{item.data.name}</strong>{item.data.manufacturer && <small>{item.data.manufacturer}</small>}</td>
          <td data-label="Periode sumber">{item.data.period || item.data.year || "Belum tercatat"}</td>
          <td data-label="Status">{maintenanceStates[item.data.state]}</td>
          <td data-label="Biaya tercatat">{maintenanceAmount(item.data.costRupiah)}<small>{maintenanceCostKinds[item.data.costKind]}</small></td>
          <td><button type="button" className={styles.button} onClick={() => setEditor(item)}>Rincian</button></td>
        </tr>)}</tbody>
      </table> : <p className={styles.empty}>Belum ada rekaman pada pilihan ini. Sumber tersimpan dapat diperiksa lewat Impor dan review.</p>}
      {data.notes.length > 0 && <footer>{data.notes.map(note => <p className={styles.note} key={note}>{note}</p>)}</footer>}
    </>}
    </WorkspaceRegister>
    {editor && <MaintenanceEditor item={editor === "new" ? null : editor} lab={lab} kind={kind} assets={data?.assets || []} onClose={() => setEditor(null)} onSaved={() => changed("Versi rekaman tersimpan; sumber dan riwayat sebelumnya tetap tersedia.")} />}
    {importing && <MaintenanceImport lab={lab} kind={kind} onClose={() => setImporting(false)} onSaved={changed} />}
  </section>;
}
function MaintenanceEditor({ item, lab, kind, assets, onClose, onSaved }: { item: MaintenanceRecord | null; lab: string; kind: string; assets: LabAsset[]; onClose: () => void; onSaved: () => void }) {
  const [data, setData] = useState<MaintenanceData>(item?.data || emptyMaintenance()), [reason, setReason] = useState(""), [busy, setBusy] = useState(false), [error, setError] = useState("");
  const history = useSistuRequest<{ history: { revision: number; reason: string; data: MaintenanceData; recordedAt: string }[] }>(item ? "/api/sistu/maintenance/" + item.id : null);
  function field<K extends keyof MaintenanceData>(key: K, value: MaintenanceData[K]) { setData(d => ({ ...d, [key]: value })); }
  async function save(event: FormEvent) { event.preventDefault(); setBusy(true); setError(""); try { await mutation("/api/sistu/maintenance" + (item ? "/" + item.id : ""), { laboratoryId: lab, revision: item?.revision || 0, requestId: crypto.randomUUID(), kind: item?.kind || kind, sourceKey: item?.sourceKey || "manual:" + crypto.randomUUID(), reason, data }, item ? "PUT" : "POST"); onSaved(); } catch (e) { setError(e instanceof Error ? e.message : "Penyimpanan gagal."); } finally { setBusy(false); } }
  return <SistuModal title={item ? "Rincian dan koreksi rekaman" : "Tambah rekaman"} busy={busy} onClose={onClose}><form className={styles.form} onSubmit={save}><div className={styles.formGrid}>
    <label>Nama pemeliharaan / standar<input required maxLength={500} value={data.name} onChange={e => field("name", e.target.value)} /></label><label>Alat terkait, bila diketahui<select value={data.assetId} onChange={e => field("assetId", e.target.value)}><option value="">Sarana / belum dihubungkan ke satu alat</option>{assets.map(a => <option key={a.id} value={a.id}>{a.name} · {a.serial || a.assetCode}</option>)}</select></label>
    <label>Tahun sumber<input type="number" min={1900} max={2200} value={data.year || ""} onChange={e => field("year", Number(e.target.value))} /></label><label>Periode / jadwal menurut sumber<input value={data.period} maxLength={2000} onChange={e => field("period", e.target.value)} /></label>
    <label>Tanggal pelaksanaan, jika pasti<input type="date" value={data.at} onChange={e => field("at", e.target.value)} /></label>
    <label>Status<select value={data.state} onChange={e => field("state", e.target.value)}>{Object.entries(maintenanceStates).map(([key, value]) => <option key={key} value={key}>{value}</option>)}</select></label><label>Jenis biaya<select value={data.costKind} onChange={e => field("costKind", e.target.value)}>{Object.entries(maintenanceCostKinds).map(([key, value]) => <option key={key} value={key}>{value}</option>)}</select></label>
    <label>Biaya rupiah · kosong bila belum diketahui<input type="number" min={0} step={1} value={data.costRupiah ?? ""} onChange={e => field("costRupiah", e.target.value === "" ? null : Number(e.target.value))} /></label><label>Penyedia / NMI<input value={data.provider} maxLength={2000} onChange={e => field("provider", e.target.value)} /></label>
    <label>Jatuh tempo tanggal pasti<input type="date" value={data.dueAt} disabled={!!data.dueYear} onChange={e => field("dueAt", e.target.value)} /></label><label>Atau hanya tahun jatuh tempo<input type="number" min={1900} max={2200} value={data.dueYear || ""} disabled={!!data.dueAt} onChange={e => field("dueYear", Number(e.target.value))} /></label>
    <label>Sumber / bukti<input required value={data.source} maxLength={2000} onChange={e => field("source", e.target.value)} /></label><label>Alasan pencatatan / koreksi<input required value={reason} maxLength={2000} onChange={e => setReason(e.target.value)} /></label>
    <label>Catatan<textarea rows={4} maxLength={6000} value={data.notes} onChange={e => field("notes", e.target.value)} /></label></div>
    {(data.manufacturer || data.specification || data.currencyText || data.foreignFeeText) && <p className={styles.note}>{data.manufacturer} · {data.specification} · Mata uang sumber: {data.currencyText || "belum diketahui"} · Fee sumber: {data.foreignFeeText || "belum tersedia"}</p>}
    {error && <p role="alert" className={styles.error}>{error}</p>}<div className={styles.actions}><button type="button" className={styles.button} disabled={busy} onClick={onClose}>Batal</button><button className={styles.primary} disabled={busy}>{busy ? "Menyimpan…" : "Simpan versi"}</button></div>
    {history.data && <SistuInfo label="Riwayat versi">{history.data.history.map(h => <article className={styles.record} key={h.revision}><strong>Versi {h.revision} · {maintenanceStates[h.data.state]}</strong><p>{h.reason}</p><p>{maintenanceAmount(h.data.costRupiah)} · {maintenanceCostKinds[h.data.costKind]}</p><p className={styles.note}>{h.data.source}</p></article>)}</SistuInfo>}
  </form></SistuModal>;
}
function MaintenanceImport({ lab, kind, onClose, onSaved }: { lab: string; kind: string; onClose: () => void; onSaved: (message: string) => void }) {
  const [file, setFile] = useState<File | null>(null), [stored, setStored] = useState(true), [preview, setPreview] = useState<Preview | null>(null), [content, setContent] = useState(""), [selected, setSelected] = useState<string[]>([]), [reviewed, setReviewed] = useState(false), [busy, setBusy] = useState(false), [error, setError] = useState("");
  async function inspect() { setBusy(true); setError(""); try { if (!stored && (!file || file.size > 8 * 1024 * 1024)) throw new Error("Pilih XLSX sampai 8 MiB."); const bytes = stored ? "" : await fileContent(file!); setContent(bytes); const result: Preview = await mutation("/api/sistu/maintenance/import/preview", { laboratoryId: lab, kind, fileName: file?.name || "", content: bytes, useStored: stored }); setPreview(result); setSelected([]); setReviewed(false); } catch (e) { setError(e instanceof Error ? e.message : "Preview gagal."); } finally { setBusy(false); } }
  async function apply() { setBusy(true); setError(""); try { const result = await mutation("/api/sistu/maintenance/import/apply", { laboratoryId: lab, kind, fileName: file?.name || "", content, useStored: stored, requestId: crypto.randomUUID(), reviewed, expectedChecksum: preview?.checksum, choices: preview!.items.filter(c => selected.includes(c.sourceKey)).map(c => ({ sourceKey: c.sourceKey, revision: c.revision })) }); onSaved(`${result.applied} perubahan diterapkan; ${result.unchanged} baris sama.`); } catch (e) { setError(e instanceof Error ? e.message : "Impor gagal."); } finally { setBusy(false); } }
  return <SistuModal title="Impor sumber dan tinjau perubahan" busy={busy} onClose={onClose}><div className={styles.form}><label>Sumber<select value={stored ? "stored" : "file"} onChange={e => { setStored(e.target.value === "stored"); setPreview(null); }}><option value="stored">Workbook MRB yang sudah tersimpan</option><option value="file">Unggah template XLSX</option></select></label>{!stored && <label>Berkas Excel<input type="file" accept=".xlsx" onChange={e => { setFile(e.target.files?.[0] || null); setPreview(null); }} /></label>}<p className={styles.note}>Template: {kind === "MAINTENANCE" ? "Pemeliharaan SARPRAS" : "Rekal / Rekal_MRB / Rekal_TK"}. Hanya baris lab Anda yang dapat diterapkan.</p><button className={styles.button} disabled={busy} onClick={inspect}>{busy ? "Memeriksa…" : "Buat preview"}</button>
    {preview && <><p>{Object.entries(preview.counts).map(([key, value]) => `${key}: ${value}`).join(" · ")} · {preview.excludedRows} baris di luar pilihan lab.</p><div className={styles.subscopeTableWrap}><table className={styles.subscopeTable}><thead><tr><th>Pilih</th><th>Rekaman / asal</th><th>Perubahan</th></tr></thead><tbody>{preview.items.map((c, i) => <tr key={c.sourceKey + ":" + i}><td><input type="checkbox" aria-label={"Pilih " + c.data.name} disabled={!['NEW', 'CHANGED'].includes(c.status)} checked={selected.includes(c.sourceKey)} onChange={e => setSelected(s => e.target.checked ? [...s, c.sourceKey] : s.filter(k => k !== c.sourceKey))} /></td><th scope="row">{c.data.name}<small>{c.sheet}!{c.row}</small></th><td>{c.status}<small>{c.before ? maintenanceAmount(c.before.costRupiah) + " → " : ""}{maintenanceAmount(c.data.costRupiah)} · {c.data.period || c.data.year || "Tahun belum diketahui"}</small>{c.issues.map(issue => <small key={issue}>{issue}</small>)}</td></tr>)}</tbody></table></div>{preview.notes.map(n => <p className={styles.note} key={n}>{n}</p>)}<label className={styles.orderOption}><input type="checkbox" checked={reviewed} onChange={e => setReviewed(e.target.checked)} /><span>Saya telah memeriksa perubahan, periode dan jenis biaya pada baris yang dipilih.</span></label><button className={styles.primary} disabled={busy || !reviewed || !selected.length} onClick={apply}>Terapkan {selected.length} baris</button></>}{error && <p className={styles.error} role="alert">{error}</p>}
  </div></SistuModal>;
}

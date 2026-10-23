"use client";

import { useEffect, useRef, useState } from "react";
import { apiFetch } from "../lib/portal-api";
import { adminBytes, adminDate, adminErrorMessage, type AdminSystem } from "../lib/admin-data";
import styles from "./admin-data.module.css";

type Settings = { revision: number; retentionDays: number; maxUploadBytes: number; storageQuotaBytes: number; maxFiles: number };
type Mapping = { revision: number; entries: { alias: string; laboratoryId: string }[]; laboratories: { id: string; name: string }[]; observedAliases: string[]; permissions: { maintenance: boolean } };
type Cleanup = { token: string; files: { id: string; bytes: number; modifiedAt: string }[]; bytes: number; candidateIds: string[]; protected: string };

async function read<T>(path: string, signal: AbortSignal): Promise<T> {
  const response = await apiFetch(path, { cache: "no-store", signal }); const body = await response.json();
  if (!response.ok) throw new Error(adminErrorMessage(body.error || "Data belum tersedia.", response.headers.get("X-Request-ID"), body));
  return body as T;
}
function useResource<T>(path: string, refresh: number) {
  const [data, setData] = useState<T | null>(null); const [error, setError] = useState("");
  useEffect(() => { const c = new AbortController(); void read<T>(path, c.signal).then(value => { if (!c.signal.aborted) { setData(value); setError(""); } }).catch(cause => { if (!c.signal.aborted) { setData(null); setError(cause instanceof Error ? cause.message : "Data belum tersedia."); } }); return () => c.abort(); }, [path, refresh]);
  return { data, error };
}
function useMutation() {
  const [busy, setBusy] = useState(false); const [error, setError] = useState(""); const [message, setMessage] = useState("");
  const pending = useRef<AbortController | null>(null); const identity = useRef<{ hash: string; id: string } | null>(null);
  useEffect(() => () => pending.current?.abort(), []);
  async function submit<T>(path: string, value: object): Promise<T | null> {
    if (pending.current) return null;
    const hash = JSON.stringify({ path, value }); if (identity.current?.hash !== hash) identity.current = { hash, id: crypto.randomUUID() };
    const controller = new AbortController(); pending.current = controller; setBusy(true); setError(""); setMessage("");
    try {
      const response = await apiFetch(path, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ ...value, requestId: identity.current.id }), signal: controller.signal }); const body = await response.json();
      if (!response.ok) throw new Error(adminErrorMessage(body.error || "Tindakan belum tersimpan.", response.headers.get("X-Request-ID"), body));
      if (controller.signal.aborted) return null; identity.current = null; return body as T;
    } catch (cause) { if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : "Tindakan belum tersimpan."); return null; }
    finally { if (!controller.signal.aborted) { pending.current = null; setBusy(false); } }
  }
  return { busy, error, message, setMessage, submit };
}
function Feedback({ error, message }: { error: string; message: string }) { return <>{error ? <p role="alert" className={styles.error}>{error}</p> : null}{message ? <p role="status" className={styles.notice}>{message}</p> : null}</>; }

function SettingsForm({ initial, ceiling, onChange }: { initial: Settings; ceiling: number; onChange: () => void }) {
  const [draft, setDraft] = useState(initial); const [reason, setReason] = useState(""); const [preview, setPreview] = useState<{ files: number; bytes: number; exceedsProposedQuota: boolean; effect: string } | null>(null);
  const action = useMutation();
  const value = { expectedRevision: initial.revision, reason, values: draft };
  const change = (key: keyof Settings, value: number) => { setPreview(null); setDraft(old => ({ ...old, [key]: value })); };
  async function review() { const result = await action.submit<NonNullable<typeof preview>>("/api/admin-data/settings/preview", value); if (result) setPreview(result); }
  async function save() { if (!preview) return; const result = await action.submit("/api/admin-data/settings", value); if (result) { action.setMessage("Pengaturan tersimpan."); onChange(); } }
  return <form className={styles.controlBody} onSubmit={event => { event.preventDefault(); void (preview ? save() : review()); }}>
    <Feedback {...action} /><div className={styles.settingsGrid}>
      <label>Retensi teknis (hari)<input type="number" min={7} max={90} value={draft.retentionDays} onChange={e => change("retentionDays", Number(e.target.value))} required /></label>
      <label>Batas file (MiB)<input type="number" min={8} max={ceiling / 1048576} value={draft.maxUploadBytes / 1048576} onChange={e => change("maxUploadBytes", Number(e.target.value) * 1048576)} required /></label>
      <label>Kuota file (MiB)<input type="number" min={256} max={4096} value={draft.storageQuotaBytes / 1048576} onChange={e => change("storageQuotaBytes", Number(e.target.value) * 1048576)} required /></label>
      <label>Jumlah file maksimum<input type="number" min={16} max={256} value={draft.maxFiles} onChange={e => change("maxFiles", Number(e.target.value))} required /></label>
    </div><label>Alasan perubahan<input value={reason} onChange={e => { setReason(e.target.value); setPreview(null); }} minLength={8} maxLength={1000} required /></label>
    {preview ? <div className={styles.notice}><strong>{preview.files} file · {adminBytes(preview.bytes)} saat ini.</strong> {preview.exceedsProposedQuota ? "Pemakaian sudah melampaui kuota usulan; unggahan baru akan ditahan." : "Pemakaian masih dalam kuota usulan."}<p>{preview.effect}</p></div> : null}
    <div className={styles.actions}><button type="submit" disabled={action.busy} className={preview ? styles.primary : undefined}>{action.busy ? "Memproses…" : preview ? "Simpan pengaturan" : "Tinjau perubahan"}</button></div>
  </form>;
}
function MappingForm({ refresh }: { refresh: number }) {
  const [local, setLocal] = useState(0);
  const latest = useResource<Mapping>("/api/admin-data/mapping", refresh + local);
  const data = latest.data;
  return <><Feedback error={latest.error} message="" />{data ? <MappingEditor key={data.revision} data={data} onChange={() => setLocal(v => v + 1)} /> : <p role="status" className={styles.loading}>Memuat mapping…</p>}</>;
}
function MappingEditor({ data, onChange }: { data: Mapping; onChange: () => void }) {
  const [entries, setEntries] = useState(data.entries); const [reason, setReason] = useState(""); const [reviewed, setReviewed] = useState(false); const action = useMutation();
  async function save() { const result = await action.submit("/api/admin-data/mapping", { expectedRevision: data.revision, reason, entries }); if (result) { action.setMessage("Mapping disimpan. Buat pratinjau ulang sebelum menerapkan sumber."); onChange(); } }
  return <form className={styles.controlBody} onSubmit={e => { e.preventDefault(); if (reviewed) void save(); else setReviewed(true); }}>
    <Feedback {...action} /><p className={styles.subtle}>Alias lab sumber · versi {data.revision}. Perubahan berlaku pada pratinjau berikutnya.</p>
    {entries.map((entry, index) => <div className={styles.mappingRow} key={index}><label>Alias sumber<input list="admin-observed-aliases" maxLength={96} value={entry.alias} disabled={!data.permissions.maintenance} onChange={e => { setEntries(old => old.map((v, i) => i === index ? { ...v, alias: e.target.value } : v)); setReviewed(false); }} required /></label><label>Laboratorium<select value={entry.laboratoryId} disabled={!data.permissions.maintenance} onChange={e => { setEntries(old => old.map((v, i) => i === index ? { ...v, laboratoryId: e.target.value } : v)); setReviewed(false); }} required><option value="">Pilih lab</option>{data.laboratories.map(lab => <option key={lab.id} value={lab.id}>{lab.name}</option>)}</select></label>{data.permissions.maintenance ? <button type="button" aria-label={`Hapus alias ${entry.alias || index + 1}`} onClick={() => { setEntries(old => old.filter((_, i) => i !== index)); setReviewed(false); }}>Hapus</button> : null}</div>)}
    <datalist id="admin-observed-aliases">{data.observedAliases.map(alias => <option key={alias} value={alias} />)}</datalist>
    {!entries.length ? <p className={styles.subtle}>Mapping standar lab digunakan. Tambahkan alias hanya jika kode sumber belum dikenali.</p> : null}
    {data.permissions.maintenance ? <><button type="button" disabled={entries.length >= 32} onClick={() => { setEntries(old => [...old, { alias: "", laboratoryId: "" }]); setReviewed(false); }}>Tambah alias</button><label>Alasan perubahan<input value={reason} onChange={e => { setReason(e.target.value); setReviewed(false); }} minLength={8} maxLength={1000} required /></label>{reviewed ? <p className={styles.notice}>{entries.length} alias akan disimpan sebagai versi baru. Pratinjau lama perlu divalidasi ulang. Penerapan ditahan jika kepemilikan data lokal bertentangan.</p> : null}<div className={styles.actions}><button type="submit" disabled={action.busy} className={reviewed ? styles.primary : undefined}>{action.busy ? "Menyimpan…" : reviewed ? "Simpan mapping" : "Tinjau mapping"}</button></div></> : null}
  </form>;
}
function CleanupPanel({ allowed, refresh }: { allowed: boolean; refresh: number }) {
  const [local, setLocal] = useState(0); const resource = useResource<Cleanup>("/api/admin-data/cleanup", refresh + local); const [reason, setReason] = useState(""); const action = useMutation();
  async function save() { if (!resource.data) return; const result = await action.submit<{ filesRemoved: number; candidateArtifactsRemoved: number }>("/api/admin-data/cleanup", { token: resource.data.token, reason }); if (result) { action.setMessage(`${result.filesRemoved} file dan ${result.candidateArtifactsRemoved} artefak pratinjau dibersihkan.`); setReason(""); setLocal(v => v + 1); } }
  return <div className={styles.controlBody}><Feedback error={action.error || resource.error} message={action.message} />{resource.data ? <><p><strong>{resource.data.files.length} file · {adminBytes(resource.data.bytes)}</strong> dan {resource.data.candidateIds.length} artefak pratinjau memenuhi retensi.</p><p className={styles.subtle}>{resource.data.protected}</p>{resource.data.files.slice(0, 10).map(file => <p className={styles.mono} key={file.id}>{file.id.slice(0, 8)} · {adminBytes(file.bytes)} · {adminDate(file.modifiedAt)}</p>)}{allowed && (resource.data.files.length > 0 || resource.data.candidateIds.length > 0) ? <form onSubmit={e => { e.preventDefault(); void save(); }}><label>Alasan pembersihan<input value={reason} onChange={e => setReason(e.target.value)} minLength={8} maxLength={1000} required /></label><div className={styles.actions}><button type="submit" disabled={action.busy}>{action.busy ? "Membersihkan…" : "Bersihkan artefak terpilih"}</button></div></form> : null}</> : !resource.error ? <p role="status">Memeriksa retensi…</p> : null}</div>;
}

export default function AdminSystemControls({ data, refresh, onChange }: { data: AdminSystem; refresh: number; onChange: () => void }) {
  const [tab, setTab] = useState("resources");
  return <section className={styles.panel}><header><h2>Operasional</h2><span className={styles.subtle}>{data.permissions?.maintenance ? "Hak pemeliharaan aktif" : "Pengamatan sistem"}</span></header>
    <div className={`${styles.tabs} ${styles.controlTabs}`} role="group" aria-label="Pengelolaan operasional">{[{ id: "resources", name: "Kapasitas" }, { id: "settings", name: "Batas & retensi" }, { id: "mapping", name: "Mapping lab" }, { id: "cleanup", name: "Pembersihan" }].map(item => <button type="button" key={item.id} aria-pressed={tab === item.id} className={tab === item.id ? styles.selected : ""} onClick={() => setTab(item.id)}>{item.name}</button>)}</div>
    {tab === "resources" ? <div className={styles.controlBody}><dl className={styles.details}><div><dt>Ruang host tersedia</dt><dd>{adminBytes(data.host?.freeDiskBytes)}</dd></div><div><dt>Memori host tersedia</dt><dd>{adminBytes(data.host?.availableMemoryBytes)}</dd></div><div><dt>File pemeriksaan</dt><dd>{data.storageUsage ? `${data.storageUsage.files} file · ${adminBytes(data.storageUsage.bytes)}` : "Belum diketahui"}</dd></div><div><dt>Pengamatan host</dt><dd>{adminDate(data.host?.observedAt)}</dd></div><div><dt>Receipt rilis</dt><dd>{data.host?.release?.version || "Belum terhubung"}</dd></div><div><dt>Backup terverifikasi</dt><dd>{data.host?.backup ? `${data.host.backup.status || "Status belum tersedia"} · ${adminDate(data.host.backup.verifiedAt)}` : "Receipt belum terhubung"}</dd></div></dl><p className={styles.subtle}>Pekerjaan berat memeriksa kapasitas dan koordinasi build sebelum dimulai. Jika receipt host kedaluwarsa, pemrosesan ditahan.</p></div> : tab === "settings" ? data.permissions?.maintenance ? <SettingsForm key={data.limits.revision} initial={data.limits} ceiling={data.serverUploadCeiling} onChange={onChange} /> : <div className={styles.controlBody}><p>{data.limits.retentionDays} hari · {adminBytes(data.limits.storageQuotaBytes)} · maksimum {data.limits.maxFiles} file.</p><p className={styles.subtle}>Perubahan memerlukan hak pemeliharaan.</p></div> : tab === "mapping" ? <MappingForm refresh={refresh} /> : <CleanupPanel allowed={!!data.permissions?.maintenance} refresh={refresh} />}
  </section>;
}

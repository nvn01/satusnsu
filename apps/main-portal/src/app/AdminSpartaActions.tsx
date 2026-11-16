"use client";

import { useEffect, useRef, useState } from "react";
import { apiFetch } from "../lib/portal-api";
import { adminDate, adminErrorMessage, adminStatus, adminTone, spartaCombinedSourceAdapter, spartaV2UpdateAdapter, type AdminCandidate } from "../lib/admin-data";
import styles from "./admin-data.module.css";

type Action = { id: string; action: "PUBLISH" | "ROLLBACK"; state: string; phase: string; createdAt: string; resultPublicationId: string | null; errorMessage: string | null };
type Permissions = { publish: boolean; rollback: boolean; maintenance: boolean };
type Publication = { id: string; fileName: string; checksum: string; v2FileName?: string; action: string; revision: number; active: boolean; sourceDate: string | null; createdAt: string; reason: string };
type History = { items: Publication[]; revision: number; permissions: Permissions; total: number };
const endpoint = "/api/admin-data";

async function result<T>(response: Response): Promise<T> {
  const body = await response.json().catch(() => null);
  if (!response.ok) throw new Error(adminErrorMessage(body?.error || "Tindakan belum dapat diselesaikan.", response.headers.get("X-Request-ID"), body));
  if (!body) throw new Error("Hasil belum tersedia.");
  return body as T;
}
function useData<T>(path: string, refresh = 0) {
  const [state, setState] = useState<{ path: string; data: T | null; error: string }>({ path: "", data: null, error: "" });
  useEffect(() => {
    const controller = new AbortController(); let timeout: ReturnType<typeof setTimeout> | undefined;
    async function load() {
      let denied = false;
      try { const response = await apiFetch(path, { cache: "no-store", signal: controller.signal }); denied = response.status === 403; const data = await result<T>(response); if (!controller.signal.aborted) setState({ path, data, error: "" }); }
      catch (cause) { if (!controller.signal.aborted) setState(old => ({ path, data: !denied && old.path === path ? old.data : null, error: cause instanceof Error ? cause.message : "Data belum tersedia." })); }
      if (!controller.signal.aborted && !denied) timeout = setTimeout(() => { if (document.visibilityState === "hidden") timeout = setTimeout(load, 5000); else void load(); }, 5000);
    }
    void load(); return () => { controller.abort(); clearTimeout(timeout); };
  }, [path, refresh]);
  return state.path === path ? state : { path, data: null, error: "" };
}

function SourceActionForm({ kind, candidate, publication, revision, onAccepted }: { kind: "publish" | "rollback"; candidate?: AdminCandidate; publication?: Publication; revision: number; onAccepted: () => void }) {
  const [reason, setReason] = useState(""); const [sourceDate, setSourceDate] = useState(""); const [acknowledged, setAcknowledged] = useState(false);
  const [busy, setBusy] = useState(false); const [error, setError] = useState(""); const [accepted, setAccepted] = useState(false);
  const request = useRef<{ body: string; id: string } | null>(null); const controller = useRef<AbortController | null>(null);
  useEffect(() => () => controller.current?.abort(), []);
  async function submit() {
    if (controller.current) return;
    const value = { candidateId: kind === "publish" ? candidate?.id || "" : "", targetPublicationId: kind === "rollback" ? publication?.id || "" : "", expectedRevision: revision, reason: reason.trim(), declaredSourceDate: kind === "publish" ? sourceDate : "", acknowledgeUnknownCutoff: acknowledged };
    const serialized = JSON.stringify(value); if (request.current?.body !== serialized) request.current = { body: serialized, id: crypto.randomUUID() };
    const current = new AbortController(); controller.current = current; setBusy(true); setError("");
    try { await result(await apiFetch(`${endpoint}/source/${kind}`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ ...value, requestId: request.current.id }), signal: current.signal })); if (!current.signal.aborted) { setAccepted(true); onAccepted(); } }
    catch (cause) { if (!current.signal.aborted) setError(cause instanceof Error ? cause.message : "Tindakan belum dapat dicatat."); }
    finally { if (!current.signal.aborted) { setBusy(false); controller.current = null; } }
  }
  if (accepted) return <p className={styles.notice} role="status">Tindakan diterima. Hasil akhir diperbarui pada riwayat tindakan di bawah; menutup halaman tidak membatalkan pekerjaan server.</p>;
  let description = "Sumber dan proyeksi layanan mengikuti backup ini setelah pemeriksaan hasil lulus. Data lokal serta cakupan sertifikat workbook dipertahankan.";
  if (kind === "rollback") description = "Sumber SPARTA kembali ke versi terpilih. Konflik dependensi akan menahan pemulihan.";
  else if (candidate?.adapter === spartaV2UpdateAdapter) description = "Data inti historis dan UUID tetap. Insight V2 membaca status, tanggal proses, monitoring dan riwayat dari backup V2 baru; tidak ada penerapan ulang proyeksi V1.";
  else if (candidate?.adapter === spartaCombinedSourceAdapter) description = "Dasbor mengikuti proyeksi backup V1. Bukti V2, monitoring, dan keputusan identitas ikut disimpan pada versi yang sama.";
  return <form className={styles.sourceActionForm} onSubmit={event => { event.preventDefault(); void submit(); }}>
    <h3>{kind === "publish" ? "Perbarui sumber SPARTA" : `Pulihkan versi ${publication?.revision}`}</h3>
    <p className={styles.subtle}>{description}</p>
    {kind === "publish" ? <label>Tanggal sumber yang dinyatakan (opsional)<input type="date" value={sourceDate} onChange={event => setSourceDate(event.target.value)} /><small>Tersimpan sebagai deklarasi operator, bukan cutoff bisnis yang diverifikasi.</small></label> : null}
    <label>Alasan<textarea value={reason} onChange={event => setReason(event.target.value)} required minLength={8} maxLength={1000} rows={2} placeholder="Alasan pembaruan atau pemulihan sumber" /></label>
    {kind === "publish" ? <label className={styles.checkLabel}><input type="checkbox" checked={acknowledged} onChange={event => setAcknowledged(event.target.checked)} required /><span>Saya sudah meninjau perubahan, cakupan dan catatan tanggal sumber.</span></label> : null}
    {error ? <p role="alert" className={styles.error}>{error}</p> : null}
    <div className={styles.actions}><button type="submit" className={styles.primary} disabled={busy || reason.trim().length < 8 || kind === "publish" && (!acknowledged || candidate?.stale || candidate?.state !== "READY")}>{busy ? "Mencatat tindakan…" : kind === "publish" ? "Perbarui data" : "Pulihkan versi sumber"}</button></div>
  </form>;
}

function ActionHistory({ items }: { items: Action[] }) {
  if (!items.length) return <p className={styles.subtle}>Belum ada tindakan penerapan atau pemulihan untuk pilihan ini.</p>;
  return <div className={styles.tableWrap}><table className={`${styles.table} ${styles.eventTable}`}><thead><tr><th>Waktu</th><th>Tindakan</th><th>Hasil</th><th>Receipt</th></tr></thead><tbody>{items.map(item => <tr key={item.id}><td data-label="Waktu">{adminDate(item.createdAt)}</td><td data-label="Tindakan">{item.action === "PUBLISH" ? "Pembaruan" : "Pemulihan"}</td><td data-label="Hasil"><span className={styles.status} data-tone={adminTone(item.state)}>{adminStatus(item.state)}</span>{item.errorMessage ? <small>{item.errorMessage}</small> : null}</td><td data-label="Receipt">{item.resultPublicationId ? <a href={`${endpoint}/receipt/${item.resultPublicationId}`} download>Unduh</a> : "—"}</td></tr>)}</tbody></table></div>;
}

export function CandidateActions({ candidate }: { candidate: AdminCandidate }) {
  const [refresh, setRefresh] = useState(0);
  const resource = useData<{ items: Action[]; permissions: Permissions }>(`${endpoint}/source-actions?candidate=${candidate.id}`, refresh);
  const applied = resource.data?.items.some(item => item.state === "APPLIED");
  const active = resource.data?.items.some(item => item.state === "QUEUED" || item.state === "RUNNING");
  return <section className={styles.previewValidation} aria-label="Penerapan pratinjau">
    {resource.error ? <p className={styles.error} role="alert">{resource.error}</p> : null}
    {applied ? <p className={styles.notice}>Pratinjau ini sudah pernah diterapkan. Versi yang sekarang aktif dapat dilihat pada riwayat versi sumber.</p> : active ? <p className={styles.notice} role="status">Tindakan sedang diproses di server.</p> : candidate.state === "READY" && !candidate.stale && resource.data?.permissions.publish ? <SourceActionForm key={candidate.id} kind="publish" candidate={candidate} revision={candidate.baselineRevision} onAccepted={() => setRefresh(v => v + 1)} /> : candidate.state === "READY" && resource.data && !resource.data.permissions.publish ? <p className={styles.subtle}>Penerapan memerlukan hak khusus pembaruan sumber SPARTA.</p> : null}
    {resource.data ? <><h3>Riwayat tindakan</h3><ActionHistory items={resource.data.items} /></> : null}
  </section>;
}

export default function AdminSpartaHistory() {
  const [refresh, setRefresh] = useState(0); const [target, setTarget] = useState<Publication | null>(null); const [page, setPage] = useState(1); const [actionPage, setActionPage] = useState(1);
  const history = useData<History>(`${endpoint}/publications?pageSize=20&page=${page}`, refresh);
  const actions = useData<{ items: Action[]; permissions: Permissions; total: number }>(`${endpoint}/source-actions?pageSize=20&page=${actionPage}`, refresh);
  const canRollback = history.data?.permissions.rollback === true;
  return <><section className={styles.panel}><header><h2>Versi sumber SPARTA</h2><span className={styles.subtle}>Pemulihan sumber, terpisah dari backup seluruh aplikasi</span></header>
    {history.error ? <p className={styles.error} role="alert">{history.error}</p> : !history.data ? <p role="status" className={styles.loading}>Memuat versi sumber…</p> : history.data.items.length ? <div className={styles.tableWrap}><table className={styles.table}><thead><tr><th>Backup / versi</th><th>Diterapkan</th><th>Tanggal dinyatakan</th><th>Kondisi</th><th>Aksi</th></tr></thead><tbody>{history.data.items.map(item => <tr key={item.id}><td data-label="Backup / versi"><strong>{item.fileName}</strong>{item.v2FileName ? <small>V2 · {item.v2FileName}</small> : null}<small>Versi {item.revision} · {item.action === "ROLLBACK" ? "Pemulihan" : item.action === "BASELINE" ? "Sumber awal" : "Pembaruan"}</small></td><td data-label="Diterapkan">{adminDate(item.createdAt)}</td><td data-label="Tanggal dinyatakan">{item.sourceDate ? item.sourceDate.slice(0, 10) : "Belum diketahui"}</td><td data-label="Kondisi"><span className={styles.status} data-tone={item.active ? "good" : "neutral"}>{item.active ? "Aktif" : "Tersimpan"}</span></td><td data-label="Aksi">{!item.active && canRollback ? <button type="button" className={styles.textButton} onClick={() => setTarget(item)}>Pulihkan</button> : <a href={`${endpoint}/receipt/${item.id}`} download>Receipt</a>}</td></tr>)}</tbody></table></div> : <p className={styles.empty}>Belum ada versi yang diterapkan melalui Admin Data. Sumber lama tetap digunakan.</p>}
    {history.data && history.data.total > 20 ? <div className={styles.pagination}><button type="button" disabled={page === 1} onClick={() => setPage(v => v - 1)}>Sebelumnya</button><span>Hal {page} / {Math.ceil(history.data.total / 20)}</span><button type="button" disabled={page * 20 >= history.data.total} onClick={() => setPage(v => v + 1)}>Berikutnya</button></div> : null}
  </section>{target && history.data?.permissions.rollback ? <section className={styles.panel}><div className={styles.sourceFormWrap}><div className={styles.previewToolbar}><strong>{target.fileName}</strong><button type="button" onClick={() => setTarget(null)}>Tutup pemulihan</button></div><SourceActionForm key={target.id} kind="rollback" publication={target} revision={history.data.revision} onAccepted={() => setRefresh(v => v + 1)} /></div></section> : null}
    <section className={styles.panel}><header><h2>Riwayat tindakan</h2></header>{actions.error ? <p role="alert" className={styles.error}>{actions.error}</p> : actions.data ? <ActionHistory items={actions.data.items} /> : <p role="status" className={styles.loading}>Memuat tindakan…</p>}{actions.data && actions.data.total > 20 ? <div className={styles.pagination}><button type="button" disabled={actionPage === 1} onClick={() => setActionPage(v => v - 1)}>Sebelumnya</button><span>Hal {actionPage} / {Math.ceil(actions.data.total / 20)}</span><button type="button" disabled={actionPage * 20 >= actions.data.total} onClick={() => setActionPage(v => v + 1)}>Berikutnya</button></div> : null}</section>
  </>;
}

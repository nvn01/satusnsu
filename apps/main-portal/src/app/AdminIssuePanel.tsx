"use client";

import { useEffect, useRef, useState } from "react";
import Link from "./PortalRouting";
import { apiFetch } from "../lib/portal-api";
import { adminDate, adminErrorMessage, adminRemedy, adminStatus, type AdminEvent, type AdminIssue } from "../lib/admin-data";
import styles from "./admin-data.module.css";

type Handling = { revision: number; status: string; note: string; verification: string; lastSeenEvent: string; updatedAt: string };
type Detail = { handling: Handling; events: AdminEvent[]; history: { revision: number; status: string; note: string; verification: string; at: string }[]; verificationType: string };
const statuses = [{ value: "new", label: "Baru" }, { value: "in_progress", label: "Ditangani" }, { value: "waiting_source", label: "Menunggu sumber" }, { value: "waiting_developer", label: "Menunggu pengembang" }, { value: "resolved", label: "Selesai" }];

export default function AdminIssuePanel({ issue, onJob }: { issue: AdminIssue; onJob: (id: string) => void }) {
  const [data, setData] = useState<Detail | null>(null); const [error, setError] = useState(""); const [message, setMessage] = useState(""); const [refresh, setRefresh] = useState(0);
  const [draft, setDraft] = useState<Handling | null>(null); const [busy, setBusy] = useState(false); const mutation = useRef<AbortController | null>(null); const request = useRef<{ hash: string; id: string } | null>(null);
  useEffect(() => () => mutation.current?.abort(), []);
  useEffect(() => {
    if (!issue.fingerprint) return;
    const controller = new AbortController(); let timeout: ReturnType<typeof setTimeout> | undefined;
    async function load() {
      let denied = false;
      try {
        const response = await apiFetch(`/api/admin-data/issues/${issue.fingerprint}`, { cache: "no-store", signal: controller.signal }); denied = response.status === 403; const body = await response.json();
        if (!response.ok) throw new Error(adminErrorMessage(body.error || "Rincian masalah belum tersedia.", response.headers.get("X-Request-ID"), body));
        const detail = body as Detail;
        if (!controller.signal.aborted) { setData(detail); setError(""); setDraft(previous => previous || { ...detail.handling, lastSeenEvent: detail.events[0]?.id || "" }); }
      } catch (cause) { if (!controller.signal.aborted) { if (denied) setData(null); setError(cause instanceof Error ? cause.message : "Rincian masalah belum tersedia."); } }
      if (!controller.signal.aborted && !denied) timeout = setTimeout(load, document.visibilityState === "hidden" ? 15000 : 5000);
    }
    void load(); return () => { controller.abort(); clearTimeout(timeout); };
  }, [issue.fingerprint, refresh]);
  async function save() {
    if (!draft || !data?.events.length || mutation.current) return;
    const value = { revision: draft.revision, lastSeenEvent: draft.lastSeenEvent, status: draft.status, note: draft.note, verification: draft.verification };
    const hash = JSON.stringify(value); if (request.current?.hash !== hash) request.current = { hash, id: crypto.randomUUID() };
    const controller = new AbortController(); mutation.current = controller; setBusy(true); setError(""); setMessage("");
    try {
      const response = await apiFetch(`/api/admin-data/issues/${issue.fingerprint}/status`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ ...value, requestId: request.current.id }), signal: controller.signal }); const body = await response.json();
      if (!response.ok) throw new Error(adminErrorMessage(body.error || "Penanganan belum tersimpan.", response.headers.get("X-Request-ID"), body));
      if (!controller.signal.aborted) { setMessage("Penanganan tersimpan. Kejadian baru akan membuka kembali masalah yang selesai."); setDraft(null); setRefresh(v => v + 1); request.current = null; }
    } catch (cause) { if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : "Penanganan belum tersimpan."); }
    finally { if (!controller.signal.aborted) { setBusy(false); mutation.current = null; } }
  }
  return <section aria-label="Penanganan masalah">
    <div className={styles.previewToolbar}><h3>Penanganan</h3><a href={`/api/admin-data/diagnosis?reference=${issue.fingerprint}`} download>Unduh diagnosis</a></div>
    {error ? <p className={styles.error} role="alert">{error}</p> : null}{message ? <p className={styles.notice} role="status">{message}</p> : null}
    <div className={styles.notice}><strong>Langkah pemeriksaan</strong><p>{adminRemedy(issue.code).text}</p>{adminRemedy(issue.code).system ? <Link href="/admin-data/system">Buka Sistem</Link> : null}</div>
    {data ? <><p className={styles.subtle}>Status tersimpan: {adminStatus(data.handling.status)} · revisi {data.handling.revision}. Bukti penyelesaian adalah hasil pemeriksaan yang dilaporkan operator.</p>
      {draft ? <form className={styles.sourceActionForm} onSubmit={event => { event.preventDefault(); void save(); }}>
        {draft.revision !== data.handling.revision || draft.lastSeenEvent !== data.events[0]?.id ? <p className={styles.warnings}>Penanganan atau bukti kejadian sudah berubah. <button type="button" onClick={() => setDraft({ ...data.handling, lastSeenEvent: data.events[0]?.id || "" })}>Gunakan bukti terbaru</button></p> : null}
        <label>Status<select value={draft.status} onChange={event => setDraft({ ...draft, status: event.target.value })}>{statuses.map(s => <option key={s.value} value={s.value}>{s.label}</option>)}</select></label>
        <label>Catatan penanganan<textarea value={draft.note} onChange={event => setDraft({ ...draft, note: event.target.value })} minLength={8} maxLength={2000} rows={2} required /></label>
        {draft.status === "resolved" ? <label>Hasil pemeriksaan / bukti penyelesaian<textarea value={draft.verification} onChange={event => setDraft({ ...draft, verification: event.target.value })} minLength={10} maxLength={2000} rows={2} required placeholder="Apa yang diperiksa dan bagaimana hasilnya" /></label> : null}
        <div className={styles.actions}><button type="submit" className={styles.primary} disabled={busy || draft.note.trim().length < 8 || draft.revision !== data.handling.revision || draft.lastSeenEvent !== data.events[0]?.id || !data.events.length}>{busy ? "Menyimpan…" : "Simpan penanganan"}</button></div>
      </form> : null}
      {data.history?.length ? <details><summary>Riwayat penanganan ({data.history.length})</summary>{data.history.map(item => <div key={item.revision} className={styles.handlingEntry}><strong>{adminStatus(item.status)} · revisi {item.revision}</strong><small>{adminDate(item.at)}</small><p>{item.note}</p>{item.verification ? <p>Hasil pemeriksaan: {item.verification}</p> : null}</div>)}</details> : null}
      <h3>Kejadian terbaru</h3><p className={styles.subtle}>Maksimum 30 kejadian yang masih tersedia pada log.</p>
      <div className={styles.tableWrap}><table className={`${styles.table} ${styles.eventTable}`}><thead><tr><th>Waktu</th><th>Referensi</th><th>Kejadian</th><th>Aksi</th></tr></thead><tbody>{data.events.map(event => <tr key={event.id}><td data-label="Waktu">{adminDate(event.occurredAt)}</td><td data-label="Referensi" className={styles.mono}>{String(event.metadata?.code || event.eventType)}</td><td data-label="Kejadian">{event.message}</td><td data-label="Aksi">{event.jobId ? <button type="button" className={styles.textButton} onClick={() => onJob(event.jobId as string)}>Pekerjaan</button> : "—"}</td></tr>)}</tbody></table></div>
    </> : !error ? <p role="status" className={styles.loading}>Memuat penanganan…</p> : null}
  </section>;
}

"use client";

import { useState } from "react";
import { Check, FileCheck, Pencil, Send, X } from "lucide-react";
import { akipDownload, akipMutation } from "../lib/akip-api";
import { akipDate, akipEventLabel, akipScopeLabel, type AkipIndicator, type AkipRecord, type AkipRecordDetail, akipRecordValues, akipDisplayValue } from "../lib/akip";
import { AkipDataFacts, AkipMessage, AkipPanel, AkipStatus, useAkipRequestIdentity, useAkipResource } from "./AkipShared";
import styles from "./akip.module.css";

export function AkipIndicatorDetails({ item, onClose }: { item: AkipIndicator; onClose: () => void }) {
  const values = akipRecordValues(item);
  return <AkipPanel title={item.code ? `Indikator ${item.code}` : "Rincian indikator"} subtitle={`${akipScopeLabel(item.scope)} · ${item.period || item.year}`} onClose={onClose}>
    <p className={styles.detailTitle}>{item.title}</p>
    <dl className={styles.facts}><div><dt>Target</dt><dd>{akipDisplayValue(item.target ?? item.targetText, item.unit)}</dd></div><div><dt>Satuan</dt><dd>{item.unit || "—"}</dd></div><div><dt>Realisasi dipublikasikan</dt><dd>{values.verified}</dd></div><div><dt>Capaian</dt><dd>{values.achievement}</dd></div><div><dt>Status</dt><dd><AkipStatus value={item.validationState} /></dd></div><div><dt>Cakupan sumber sampai</dt><dd>{akipDate(item.sourceCutoff)}</dd></div><div className={styles.full}><dt>Sumber</dt><dd>{item.source || "Belum dicantumkan"}</dd></div>{item.notes && <div className={styles.full}><dt>Catatan</dt><dd>{item.notes}</dd></div>}</dl>
  </AkipPanel>;
}

export default function AkipRecordDetails({ id, onClose, onEdit, onChanged }: { id: string; onClose: () => void; onEdit: (record: AkipRecord) => void; onChanged: () => void }) {
  const [refresh, setRefresh] = useState(0), [busy, setBusy] = useState(false), [error, setError] = useState(""), [message, setMessage] = useState(""), [note, setNote] = useState(""), [viewVersion, setViewVersion] = useState<string | null>(null), [view, setView] = useState<"data" | "review" | "history">("data");
  const resource = useAkipResource<AkipRecordDetail>(`/api/akip/records/${id}`, refresh), data = resource.data;
  const current = data?.versions.find(version => version.id === data.record.versionId);
  const selected = data?.versions.find(version => version.id === viewVersion);
  const requestIdentity = useAkipRequestIdentity();
  async function downloadSource(path: string, sequence: number) {
    if (busy || !/^\/api\/akip\/imports\/[0-9a-f-]{36}\/file$/.test(path)) return;
    setBusy(true); setError("");
    try { await akipDownload(path, `sumber-AKIP-versi-${sequence}.xlsx`); }
    catch (cause) { setError(cause instanceof Error ? cause.message : "Sumber belum dapat diunduh."); }
    finally { setBusy(false); }
  }
  async function action(decision: "VERIFIED" | "REJECTED" | "PUBLISH" | "SUBMIT") {
    if (!data || !current || busy) return;
    setBusy(true); setError(""); setMessage("");
    try {
      const path = `/api/akip/versions/${current.id}/${decision === "PUBLISH" ? "publish" : decision === "SUBMIT" ? "submit" : "review"}`;
      const payload = { revision: data.record.revision, note: note.trim(), ...(["PUBLISH","SUBMIT"].includes(decision) ? {} : { decision }) };
      await akipMutation(path, { ...payload, requestId: requestIdentity(path, payload) });
      setNote(""); setRefresh(value => value + 1); onChanged();
      setMessage(decision === "SUBMIT" ? "Versi ini telah diajukan untuk review AKIP." : decision === "PUBLISH" ? "Versi terverifikasi sudah dipublikasikan." : decision === "VERIFIED" ? "Hasil review tersimpan sebagai terverifikasi." : "Hasil review tersimpan sebagai ditolak.");
    } catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Tindakan belum dapat diproses."); }
    finally { setBusy(false); }
  }
  const canReview = !!(data?.access.canReview && current && !current.published && current.reviewable !== false && current.reviewState !== "VERIFIED");
  const canPublish = !!(data?.access.canPublish && current?.reviewState === "VERIFIED" && !current.published);
  return <AkipPanel title={data?.record.kind === "INDICATOR" ? `Indikator ${data.record.data.code || "PK / IKU"}` : "Rincian data AKIP"} subtitle={data ? `${akipScopeLabel(data.record.scope)} · ${data.record.period || data.record.year}` : undefined} onClose={onClose}>
    <AkipMessage busy={resource.busy} error={resource.error} />
    {message && <p className={styles.notice} role="status">{message}</p>}{error && <p className={styles.error} role="alert">{error}</p>}
    {data && <>
      <p className={styles.detailTitle}>{data.record.title}</p>
      <div className={styles.toolbar}><AkipStatus value={data.record.state} />{data.access.canEdit && <button type="button" disabled={busy || resource.busy} onClick={() => onEdit(data.record)}><Pencil size={14} aria-hidden="true" />Koreksi / versi baru</button>}</div>
      <nav className={styles.detailNav} aria-label="Bagian rincian rekaman">{([{ code: "data", label: "Data & sumber" }, { code: "review", label: "Review" }, { code: "history", label: "Riwayat" }] as const).map(item => <button type="button" key={item.code} aria-pressed={view === item.code} disabled={busy} onClick={() => setView(item.code)}>{item.label}</button>)}</nav>
      {view === "data" && <><AkipDataFacts data={data.record.data} source={data.record.source} /><div className={styles.panelFooter}>{current?.sourceFileUrl && <button type="button" disabled={busy} onClick={() => void downloadSource(current.sourceFileUrl!, current.sequence)}>Unduh workbook sumber</button>}{data.access.canEdit && data.record.state === "DRAFT" && <button type="button" className={styles.primary} disabled={busy || resource.busy} onClick={() => void action("SUBMIT")}><Send size={14} aria-hidden="true" />Ajukan review</button>}{(canReview || canPublish) && <button type="button" onClick={() => setView("review")}>Buka review</button>}</div>{data.record.state === "PENDING" && <p className={styles.notice}>Menunggu review AKIP. Perubahan isi akan membuat draf versi baru.</p>}{data.record.state === "REJECTED" && <p className={styles.notice}>Periksa catatan review, lalu perbarui rekaman dan ajukan versi baru.</p>}</>}
      {view === "review" && <><div className={styles.reviewContext}><h3>Periksa sebelum menetapkan hasil</h3><p>Pastikan nilai, definisi, periode, dan bukti pada bagian Data & sumber sudah sesuai. Publikasi akan membuat versi terverifikasi tersedia bagi pimpinan.</p><button type="button" onClick={() => setView("data")}>Lihat data & sumber</button></div>
      {(canReview || canPublish) ? <form className={styles.reviewForm} onSubmit={event => { event.preventDefault(); void action(canPublish ? "PUBLISH" : "VERIFIED"); }}>
        <h3>{canPublish ? "Publikasi versi terverifikasi" : "Review versi terkini"}</h3>
        <p className={styles.comment}>{canPublish ? "Publikasi memakai nilai tervalidasi, definisi yang dikonfirmasi dan cakupan sumber pada versi ini." : "Periksa definisi, nilai, periode dan bukti sumber sebelum menetapkan hasil review."}</p>
        <label>Catatan {canPublish ? "publikasi" : "review"}<textarea value={note} onChange={event => setNote(event.target.value)} required minLength={1} maxLength={4000} disabled={busy} /></label>
        <div className={styles.actions}>{canReview && <button type="button" className={styles.danger} disabled={busy || resource.busy || !note.trim()} onClick={event => { if (event.currentTarget.form?.reportValidity()) void action("REJECTED"); }}><X size={14} aria-hidden="true" />Tolak</button>}<button type="submit" className={styles.primary} disabled={busy || resource.busy || !note.trim()}>{canPublish ? <FileCheck size={14} aria-hidden="true" /> : <Check size={14} aria-hidden="true" />}{busy ? "Memproses…" : canPublish ? "Publikasikan" : "Verifikasi"}</button></div>
      </form> : <p className={styles.notice}>{current?.published ? "Versi ini sudah dipublikasikan. Koreksi akan membuat versi baru dan mempertahankan riwayat." : current?.reviewable === false ? "Versi ini belum dapat ditinjau. Periksa kelengkapan dan aturan pemeriksaan sumber." : "Belum ada tindakan review atau publikasi yang tersedia untuk akses akun ini."}</p>}</>}
      {view === "history" && <>
      <div className={styles.sectionHead}><h3>Versi rekaman</h3><span className={styles.subtle}>{data.versions.length} versi</span></div>
      {data.versions.map(version => <section className={styles.version} key={version.id}><div className={styles.versionHead}><div><h3>Versi {version.sequence}</h3><p className={styles.subtle}>{akipDate(version.recordedAt)}{version.submittedBy ? " · " + version.submittedBy : ""}</p></div><div className={styles.actions}><AkipStatus value={version.published ? "PUBLISHED" : version.reviewState} /><button type="button" aria-expanded={viewVersion === version.id} onClick={() => setViewVersion(viewVersion === version.id ? null : version.id)}>{viewVersion === version.id ? "Tutup isi versi" : "Lihat isi versi"}</button></div></div>{selected?.id === version.id && <AkipDataFacts data={version.data} source={version.source} />}</section>)}
      {selected?.sourceFileUrl && <div className={styles.actions}><button type="button" disabled={busy} onClick={() => void downloadSource(selected.sourceFileUrl!, selected.sequence)}>Unduh workbook sumber versi {selected.sequence}</button></div>}
      <div className={styles.sectionHead}><h3>Riwayat tindakan</h3></div>
      {data.history.length ? <ol className={styles.eventList}>{data.history.map(event => <li key={event.id}><strong>{akipEventLabel(event.action)}</strong>{event.note ? " · " + event.note : ""}<span>{akipDate(event.recordedAt)} · {event.actor || "Pelaksana tercatat"}</span></li>)}</ol> : <p className={styles.subtle}>Belum ada tindakan lanjutan yang tercatat.</p>}
      </>}
    </>}
  </AkipPanel>;
}

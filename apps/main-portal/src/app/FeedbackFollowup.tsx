"use client";

import Link from "./PortalRouting";
import { useRouter } from "./PortalRouting";
import { useEffect, useRef, useState, useTransition, type FormEvent } from "react";
import { apiFetch } from "../lib/portal-api";
import { cmcDate, cmcSourceLink } from "../lib/cmc-tracking";
import { feedbackAPIQuery, feedbackLabels, feedbackQuery, validateFeedbackDraft, type FeedbackData, type FeedbackEvent, type FeedbackInitial, type FeedbackItem } from "../lib/feedback-followup";
import { serviceLaboratoryField } from "../lib/service-subscopes";
import type { Directorate } from "../lib/executive-pages";
import { usePortalAccount } from "./PortalAccount";
import styles from "./feedback-followup.module.css";

const number = (n: number) => n.toLocaleString("id-ID");
type Detail = { item: FeedbackItem; history: FeedbackEvent[] };

function Evidence({ text }: { text: string }) {
  const href = cmcSourceLink(text);
  return href ? <a href={href} target="_blank" rel="noopener noreferrer">{text}</a> : <span>{text}</span>;
}
function EventFacts({ event }: { event: FeedbackEvent }) {
  return <dl className={styles.facts}>
    <div><dt>PIC</dt><dd>{event.assignee.name}</dd></div>
    <div><dt>Tanggal kejadian</dt><dd>{event.occurredOn ? cmcDate(event.occurredOn) : "Belum dicantumkan"}</dd></div>
    {event.response && <div className={styles.full}><dt>Tanggapan yang dicatat</dt><dd>{event.response}</dd></div>}
    {event.action && <div className={styles.full}><dt>Tindakan</dt><dd>{event.action}</dd></div>}
    {event.evidence && <div className={styles.full}><dt>Rujukan bukti</dt><dd><Evidence text={event.evidence} /></dd></div>}
    {event.notes && <div className={styles.full}><dt>Catatan / alasan</dt><dd>{event.notes}</dd></div>}
  </dl>;
}

function Editor({ detail, operators, onSaved, onCancel }: { detail: Detail; operators: FeedbackData["operators"]; onSaved: () => void; onCancel: () => void }) {
  const prior = detail.item.latest;
  const [draft, setDraft] = useState({ status: prior?.status ?? "OPEN", response: prior?.response ?? "", action: prior?.action ?? "", evidence: prior?.evidence ?? "", notes: "", occurredOn: "", assigneeId: prior?.assignee.id ?? operators[0]?.id ?? "" });
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const [conflict, setConflict] = useState(false);
  const request = useRef({ id: "", body: "" });
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => { heading.current?.focus(); }, []);
  async function save(event: FormEvent) {
    event.preventDefault(); if (saving || conflict) return;
    const invalid = validateFeedbackDraft(draft); if (invalid) { setError(invalid); return; }
    const body = JSON.stringify({ ...draft, revision: detail.item.revision });
    // Reuse a request ID after an uncertain network result, until the payload changes.
    if (request.current.body !== body) request.current = { id: crypto.randomUUID(), body };
    setSaving(true); setError("");
    try {
      const response = await apiFetch(`/api/feedback-followup/${detail.item.key}/events`, { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "feedback-followup" }, body: JSON.stringify({ ...draft, revision: detail.item.revision, requestId: request.current.id }) });
      const result = await response.json();
      if (!response.ok) { if (response.status === 409) setConflict(true); throw new Error(result.error ?? "Catatan belum tersimpan."); }
      onSaved();
    } catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Catatan belum tersimpan. Coba lagi dengan isian yang sama."); }
    finally { setSaving(false); }
  }
  const update = (name: keyof typeof draft, value: string) => setDraft(current => ({ ...current, [name]: value }));
  return <form className={styles.editor} onSubmit={save}>
    <h3 ref={heading} tabIndex={-1}>Catat perkembangan tindak lanjut</h3>
    <p>Tanggapan dicatat di portal ini. Riwayat lama tetap tersimpan; penyimpanan ini tidak mengirim pesan kepada pelanggan.</p>
    <fieldset disabled={saving || conflict}>
      <div className={styles.formGrid}>
        <label>Status catatan<select value={draft.status} onChange={e => update("status", e.target.value)}>{Object.entries(feedbackLabels).filter(([code]) => code !== "UNTRACKED").map(([code, label]) => <option key={code} value={code}>{label}</option>)}</select></label>
        <label>PIC Tim Layanan<select required value={draft.assigneeId} onChange={e => update("assigneeId", e.target.value)}><option value="">Pilih PIC</option>{operators.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}</select></label>
        <label>Tanggal kejadian <small>Opsional; kosong jika belum diketahui</small><input type="date" value={draft.occurredOn} onChange={e => update("occurredOn", e.target.value)} /></label>
      </div>
      <label>Tanggapan yang telah diberikan<textarea rows={3} maxLength={4000} required={draft.status === "RESPONDED"} value={draft.response} onChange={e => update("response", e.target.value)} /></label>
      <label>Tindakan<textarea rows={3} maxLength={4000} required={["IN_PROGRESS", "DONE"].includes(draft.status)} value={draft.action} onChange={e => update("action", e.target.value)} /></label>
      <label>Rujukan bukti {draft.status === "DONE" ? "· wajib untuk selesai" : "· opsional"}<textarea rows={2} maxLength={4000} required={draft.status === "DONE"} placeholder="Nomor dokumen, lokasi bukti, atau tautan" value={draft.evidence} onChange={e => update("evidence", e.target.value)} /></label>
      <label>Catatan / alasan { ["OPEN", "NO_ACTION"].includes(draft.status) ? "· wajib" : "· opsional"}<textarea rows={2} maxLength={4000} required={["OPEN", "NO_ACTION"].includes(draft.status)} value={draft.notes} onChange={e => update("notes", e.target.value)} /></label>
    </fieldset>
    {error && <p role="alert" className={styles.error}>{error}</p>}
    <div className={styles.actions}><button type="button" onClick={onCancel} disabled={saving}>{conflict ? "Muat ulang rincian" : "Batal"}</button><button className={styles.primary} type="submit" disabled={saving || conflict}>{saving ? "Menyimpan…" : "Simpan catatan"}</button></div>
  </form>;
}

export default function FeedbackFollowup({ scope, initial, unifiedYear = false }: { scope: Directorate; initial: FeedbackInitial; unifiedYear?: boolean }) {
  const router = useRouter();
  const { user } = usePortalAccount();
  const [data, setData] = useState<FeedbackData | null>(null);
  const [detail, setDetail] = useState<Detail | null>(null);
  const [error, setError] = useState("");
  const [detailError, setDetailError] = useState("");
  const [search, setSearch] = useState(initial.q ?? "");
  const [editing, setEditing] = useState(false);
  const [refresh, setRefresh] = useState(0);
  const [notice, setNotice] = useState("");
  const [downloading, setDownloading] = useState(false);
  const [navigating, startNavigation] = useTransition();
  const selected = initial.feedback ?? "";
  const showList = user?.profile === "service" || initial.explore === "register" || !!initial.status || !!initial.q;
  const pic = user?.profile === "lab";
  const workspaceLab = pic ? user.laboratories?.find(lab => lab.id === initial.lab) : undefined;
  const workspaceField = workspaceLab && serviceLaboratoryField(workspaceLab.code);
  const scopeUnavailable = pic && !workspaceField;
  const apiQuery = feedbackAPIQuery(feedbackQuery({ ...initial, lab: workspaceField || initial.lab }, scope)).toString();
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => { if (detail && !editing) heading.current?.focus(); }, [detail, editing]);
  useEffect(() => {
    if (scopeUnavailable) return;
    const abort = new AbortController();
    apiFetch(`/api/feedback-followup?${apiQuery}`, { credentials: "same-origin", cache: "no-store", signal: abort.signal }).then(async response => {
      const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Masukan belum dapat dimuat."); if (!abort.signal.aborted) { setData(body); setError(""); }
    }).catch(cause => { if (!abort.signal.aborted && cause.name !== "AbortError") setError(cause.message); });
    return () => abort.abort();
  }, [apiQuery, refresh, scopeUnavailable]);
  useEffect(() => {
    if (!selected || scopeUnavailable) return;
    const abort = new AbortController();
    const access = new URLSearchParams();
    if (scope) access.set("directorate", scope);
    if (workspaceField) access.set("field", workspaceField);
    apiFetch(`/api/feedback-followup/${selected}${access.size ? "?" + access : ""}`, { credentials: "same-origin", cache: "no-store", signal: abort.signal }).then(async response => {
      const body = await response.json();
      if (!response.ok) throw new Error(body.error ?? "Rincian belum dapat dimuat.");
      // The detail API checks all lab grants. This workspace has one selected laboratory.
      if (workspaceField && (body.item?.key !== selected || body.item.field !== workspaceField)) throw new Error("Masukan tidak tersedia dalam laboratorium ini.");
      if (!abort.signal.aborted) { setDetail(body); setDetailError(""); heading.current?.focus(); }
    }).catch(cause => { if (!abort.signal.aborted && cause.name !== "AbortError") setDetailError(cause.message); });
    return () => abort.abort();
  }, [selected, scope, refresh, scopeUnavailable, workspaceField]);
  function navigate(changes: Record<string, string>, push = false) {
    if (navigating) return;
    startNavigation(() => { const href = `/services/feedback-followup?${feedbackQuery(initial, scope, changes)}`; if (push) router.push(href, { scroll: false }); else router.replace(href, { scroll: false }); });
  }
  function openStatus(status: string) { navigate({ status, p: "1", feedback: "", explore: "register" }); }
  async function download() {
    if (scopeUnavailable) return;
    setDownloading(true); setError("");
    try {
      const response = await apiFetch(`/api/feedback-followup/export?${apiQuery}`, { credentials: "same-origin", cache: "no-store" });
      if (!response.ok) { const body = await response.json(); throw new Error(body.error ?? "Ekspor belum tersedia."); }
      const url = URL.createObjectURL(await response.blob()); const link = document.createElement("a"); link.href = url; link.download = "tindak-lanjut-masukan.xlsx"; document.body.append(link); link.click(); link.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000); setNotice("Unduhan Excel telah dimulai, sesuai filter aktif.");
    } catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Ekspor belum tersedia."); }
    finally { setDownloading(false); }
  }
  const service = user?.profile === "service";
  if (scopeUnavailable) return <p className={styles.error} role="alert">Cakupan survei SPARTA untuk laboratorium ini belum tersedia.</p>;
  const tracked = data ? data.cohortTotal - (data.statuses.find(s => s.code === "UNTRACKED")?.count ?? 0) : 0;
  const max = Math.max(1, ...(data?.statuses.map(s => s.count) ?? []));
  return <section className={styles.page} aria-label="Tindak lanjut masukan layanan" aria-busy={navigating}>
    <header className={styles.heading}><div><h2>{service ? "Ruang kerja Tim Layanan" : "Apa tindak lanjut masukan layanan?"}</h2><p>{user?.profile === "lab" ? "Masukan laboratorium Anda · catatan diperbarui oleh Tim Layanan." : "Dari masukan pelanggan ke tanggapan, tindakan, dan bukti penyelesaian."}</p></div>{user?.profile === "mrb" && <Link href="/services/satisfaction-score">Lihat skor survei →</Link>}</header>
    {!selected && <div className={styles.filters}>
      {user?.profile === "deputy" && !unifiedYear && <label>Direktorat<select disabled={navigating} value={scope} onChange={e => navigate({ directorate: e.target.value, lab: "", p: "1" })}><option value="">Seluruh SNSU</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label>}
      {user?.profile !== "mrb" && !unifiedYear && <label>Tahun survei<select disabled={navigating} value={initial.year || "2026"} onChange={e => navigate({ year: e.target.value, p: "1" })}><option value="0">Semua tahun</option>{[...new Set(["2026", ...(data?.years ?? [])])].map(y => <option key={y} value={y}>{y}</option>)}</select></label>}
      {workspaceLab ? <p className={styles.note}>{workspaceLab.name}</p> : <label>Laboratorium<select disabled={navigating} value={initial.lab} onChange={e => navigate({ lab: e.target.value, p: "1" })}><option value="">Semua dalam akses akun</option>{data?.laboratories.map(l => <option key={l.id} value={l.field}>{l.name}</option>)}</select></label>}
      <p className={styles.note}>{scope === "mrb" ? "SNSU MRB" : scope === "tk" ? "SNSU TK" : user?.profile === "lab" ? "Cakupan sesuai keanggotaan lab" : "SNSU MRB dan TK"} · sumber survei SPARTA</p>
    </div>}
    {error && <p className={styles.error} role="alert">{error} <button type="button" onClick={() => setRefresh(n => n + 1)}>Coba lagi</button></p>}
    <p className={styles.notice} role="status" aria-live="polite">{navigating ? "Memperbarui filter…" : notice}</p>
    {!data && !error && <p role="status">Memuat masukan dan catatan tindak lanjut…</p>}
    {data && !selected && <>
      {!service && <>
        <div className={styles.statement}><h3>{number(tracked)} dari {number(data.cohortTotal)} masukan memiliki catatan tindak lanjut</h3><p>“Belum ada catatan” berarti riwayat penanganannya belum dicatat di portal. Ini tidak membuktikan bahwa pelanggan belum ditanggapi.</p></div>
        <div className={styles.plots}>
          <section><h3>Perkembangan yang tercatat</h3><p className={styles.note}>Jumlah masukan · klik status untuk membuka daftarnya</p><div className={styles.statusPlot}>{data.statuses.map(s => <button type="button" key={s.code} disabled={navigating} className={styles.barRow} onClick={() => openStatus(s.code)} aria-label={`${s.label}: ${s.count} masukan`}><span>{s.label}</span><span className={styles.track} aria-hidden="true"><i className={s.code === "UNTRACKED" ? styles.unknown : s.code === "DONE" ? styles.done : undefined} style={{ width: `${s.count / max * 100}%` }} /></span><strong>{number(s.count)}</strong></button>)}</div></section>
          <section><h3>Catatan menurut laboratorium</h3><p className={styles.note}>Masukan dengan catatan / seluruh masukan dalam filter</p><div className={styles.labPlot}>{data.laboratories.filter(l => workspaceLab ? l.id === workspaceLab.id : !initial.lab || l.field === initial.lab).map(l => <button type="button" key={l.id} disabled={navigating} className={styles.labRow} onClick={() => navigate({ lab: workspaceLab?.id || l.field, p: "1", status: "", explore: "register" })}><span>{l.name}</span><strong>{number(l.tracked)} / {number(l.count)}</strong></button>)}</div><p className={styles.note}>Tanggapan berbeda dari penyelesaian tindakan. Masukan yang tidak memerlukan tindakan dicatat beserta alasannya.</p></section>
        </div>
      </>}
      <div className={styles.listHeading}><h3>{service ? "Daftar kerja Tim Layanan" : "Telusuri masukan dan riwayatnya"}</h3><div className={styles.actions}>{!showList && <button type="button" disabled={navigating} onClick={() => navigate({ explore: "register" }, true)}>Buka daftar masukan ({number(data.total)})</button>}<button type="button" onClick={download} disabled={downloading || navigating}>{downloading ? "Menyiapkan…" : "Unduh Excel"}</button></div></div>
      {service && <p className={styles.note}>“Belum ada catatan” berarti riwayat penanganan belum dicatat di portal, bukan bukti belum ditanggapi. Buka masukan untuk mencatat telaah, tanggapan, atau tindakan.</p>}
      {showList && <>
        <form className={styles.filters} onSubmit={e => { e.preventDefault(); navigate({ q: search.trim(), p: "1", explore: "register" }); }}><label>Status catatan<select disabled={navigating} value={initial.status ?? ""} onChange={e => openStatus(e.target.value)}><option value="">Semua status</option>{data.statuses.map(s => <option key={s.code} value={s.code}>{s.label}</option>)}</select></label><label className={styles.search}>Cari masukan, order atau PIC<input disabled={navigating} type="search" maxLength={200} value={search} onChange={e => setSearch(e.target.value)} /></label><button disabled={navigating} type="submit">Cari</button>{(initial.q || initial.status) && <button type="button" disabled={navigating} onClick={() => navigate({ q: "", status: "", p: "1", explore: "register" })}>Hapus pencarian dan status</button>}</form>
        <p className={styles.note}>{number(data.total)} masukan sesuai filter. Tahun mengikuti survei, bukan tahun pencatatan tindak lanjut.</p>
        <div className={styles.register}>{data.items.map(v => <article key={v.key}><div><span className={styles.eyebrow}>{v.lab} · {cmcDate(v.date)}</span><p className={styles.comment}>{v.comment}</p><small>Order {v.order} · Registrasi {v.registration}</small></div><div><strong>{feedbackLabels[v.status]}</strong><small>{v.latest ? `PIC: ${v.latest.assignee.name}` : "PIC belum dicatat"}</small><Link href={`/services/feedback-followup?${feedbackQuery(initial, scope, { feedback: v.key, explore: "register" })}`}>Buka rincian dan riwayat →</Link></div></article>)}</div>
        {data.total === 0 && <p className={styles.empty}>Belum ada masukan pada filter ini. Coba tahun, laboratorium, atau status lain.</p>}
        {data.pages > 1 && <nav className={styles.pagination} aria-label="Halaman daftar masukan"><button disabled={navigating || data.page <= 1} onClick={() => navigate({ p: String(data.page - 1), explore: "register" })}>Sebelumnya</button><span>Halaman {data.page} / {data.pages}</span><button disabled={navigating || data.page >= data.pages} onClick={() => navigate({ p: String(data.page + 1), explore: "register" })}>Berikutnya</button></nav>}
      </>}
    </>}
    {selected && <div className={styles.detail}>
      {!editing && <Link className={styles.back} style={user?.profile === "lab" ? { display: "flex", width: "fit-content", alignItems: "center", minHeight: 40, marginBottom: 12 } : undefined} href={`/services/feedback-followup?${feedbackQuery(initial, scope, { feedback: "", explore: "register" })}`}>← Kembali ke daftar masukan</Link>}
      {detailError ? <p role="alert" className={styles.error}>{detailError}<button onClick={() => setRefresh(n => n + 1)}>Coba lagi</button></p> : !detail ? <p role="status">Memuat rincian…</p> : <>
        <span className={styles.eyebrow}>{detail.item.lab} · Survei {detail.item.year}</span><h3 ref={heading} tabIndex={-1}>Masukan pelanggan</h3><blockquote className={styles.sourceComment}>{detail.item.comment}</blockquote>
        <p className={styles.note}>Tanggal survei {cmcDate(detail.item.date)} · Order {detail.item.order} · Registrasi {detail.item.registration}</p>
        {!editing && <section className={styles.current}><div className={styles.listHeading}><h3>{feedbackLabels[detail.item.status]}</h3>{data?.canEdit && <button className={styles.primary} onClick={() => setEditing(true)}>Catat perkembangan</button>}</div>{detail.item.latest ? <EventFacts event={detail.item.latest} /> : <p>Belum ada riwayat tindak lanjut pada sumber survei maupun catatan portal. Penanganan sebelumnya belum diketahui.</p>}{!data?.canEdit && <p className={styles.note}>Catatan dikelola Tim Layanan. Akun ini memiliki akses baca.</p>}</section>}
        {editing && data?.canEdit && <Editor key={detail.item.revision} detail={detail} operators={data.operators} onCancel={() => { setEditing(false); setRefresh(n => n + 1); }} onSaved={() => { setEditing(false); setNotice("Catatan tersimpan. Riwayat sebelumnya tetap tersedia."); setRefresh(n => n + 1); }} />}
        <section className={styles.history}><h3>Riwayat catatan</h3>{detail.history.length === 0 ? <p className={styles.note}>Belum ada peristiwa yang dicatat.</p> : <ol>{detail.history.map(h => <li key={h.id}><details><summary><strong>{feedbackLabels[h.status]}</strong><span>Dicatat {cmcDate(h.recordedAt, true)} · {h.actor.name} · revisi {h.revision}</span></summary><EventFacts event={h} /></details></li>)}</ol>}</section>
        <details className={styles.source}><summary>Hubungan ke masukan asli</summary><p>SPARTA · tb_umpanbalik. Teks masukan berasal dari impor, bukan salinan data tindak lanjut.</p><ul>{detail.item.sources.map(s => <li key={s.sourceId}>ID sumber {s.sourceId} · Baris impor {s.rowId}</li>)}</ul></details>
      </>}
    </div>}
  </section>;
}

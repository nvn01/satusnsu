"use client";
import Link from "./PortalRouting";
import { useSearchParams } from "./PortalRouting";
import { useRef, useState, type FormEvent } from "react";
import { apiFetch } from "../lib/portal-api";
import { sistuDate, sourceHref, stateLabels } from "../lib/sistu";
import { evidenceDestination, evidenceLabels, type Capability, type CapabilityEvidence, type CmcEvidenceDetail, type EvidenceOption } from "../lib/sistu-capabilities";
import { useSistuRequest } from "../lib/use-sistu";
import SistuModal from "./SistuModal";
import styles from "./sistu.module.css";
import SistuInfo from "./SistuInfo";
import { preserveSubscopeHref } from "../lib/sistu-subscopes";
import { evidenceVersionLabel } from "../lib/document-presentation";
import { RequiredField, useSistuFormGuard } from "./SistuFormSection";

export function CmcSistuEvidence({ cmcId }: { cmcId: string }) {
 const [refresh, setRefresh] = useState(0);
 const { data, error } = useSistuRequest<CmcEvidenceDetail>("/api/sistu/cmc/" + cmcId + "/evidence", refresh);
 return error ? <p className={styles.error} role="alert">{error}</p> : !data ? <p role="status">Memuat paket bukti laboratorium…</p> : <SistuEvidence owner={data.item} versionId="" evidence={data.evidence} cmcId={cmcId} onChanged={() => setRefresh(n => n + 1)} />;
}
export default function SistuEvidence({ owner, versionId, evidence, cmcId, onChanged }: { owner: Capability; versionId: string; evidence: CapabilityEvidence[]; cmcId?: string; onChanged: () => void }) {
 const params = useSearchParams();
 const [adding, setAdding] = useState(false), [cancel, setCancel] = useState<CapabilityEvidence>(), [notice, setNotice] = useState("");
 const items = evidence.filter(b => b.ownerVersionId === versionId), active = items.filter(b => !b.cancelledAt), cancelled = items.filter(b => b.cancelledAt);
 const row = (b: CapabilityEvidence) => <article key={b.id} className={styles.record}><div className={styles.sectionHead}><div><strong>{b.target.title}</strong><p className={styles.note}>{evidenceLabels[b.target.kind]} · {b.target.label}</p></div>{!b.cancelledAt && <button className={styles.quiet} onClick={() => setCancel(b)}>Batalkan tautan</button>}</div><p>{b.purpose}</p>{b.section && <p className={styles.source}>{b.section}</p>}<p className={styles.note}>{stateLabels[b.target.state] || b.target.state} saat ditautkan · {sistuDate(b.recordedAt)}</p><div className={styles.actions}><Link href={preserveSubscopeHref(evidenceDestination(b.target, owner.laboratoryId), params)}>Buka rekaman sumber →</Link>{b.target.kind === "DOCUMENT" && (b.target.hasFile ? <a href={"/api/sistu/documents/" + b.target.parentId + "/versions/" + b.target.id + "/file"} download>Unduh versi bukti</a> : sourceHref(b.target.sourceUrl) && <a href={sourceHref(b.target.sourceUrl)} target="_blank" rel="noopener noreferrer">Buka sumber versi ↗</a>)}</div><SistuInfo label="Sumber dan versi yang ditautkan"><p>{b.target.source}</p><p>Revisi rekaman saat ditautkan: {b.target.revision}</p>{b.target.checksum && <p className={styles.checksum}>SHA256 {b.target.checksum}</p>}</SistuInfo>{b.cancelledAt && <p className={styles.sourceNote}>Dibatalkan {sistuDate(b.cancelledAt)}: {b.reason}</p>}</article>;
 return <section className={styles.section} aria-label="Bukti terkait"><div className={styles.sectionHead}><div><h3>{cmcId ? "Paket bukti Sistu untuk CMC ini" : "Bukti pada versi terpilih"}</h3><p className={styles.note}>{active.length} tautan aktif · {cmcId ? "status pengajuan tetap dikelola pada riwayat CMC" : "versi sebelumnya mempunyai tautan tersendiri"}</p></div>{owner.latest?.state !== "ARCHIVED" && <button className={styles.button} onClick={() => setAdding(true)}>Tautkan bukti</button>}</div>{notice && <p role="status">{notice}</p>}
  {active.length ? active.map(row) : <p className={styles.empty}>Belum ada bukti pada {cmcId ? "paket ini" : "versi ini"}. Pilih rekaman yang sudah ada di Sistu.</p>}
  {!!cancelled.length && <SistuInfo label={cancelled.length + " tautan dibatalkan"}>{cancelled.map(row)}</SistuInfo>}
  <p className={styles.sourceNote}>Versi dokumen, metode dan hasil dipertahankan sesuai pilihan saat ditautkan. Untuk alat dan seri lingkungan, identitas/revisi saat ditautkan ikut disimpan. Tautan baru tidak menyatakan bukti sudah disahkan.</p>
  {(adding || cancel) && <EvidenceForm key={cancel?.id || "add"} owner={owner} versionId={versionId} cmcId={cmcId} cancel={cancel} onClose={() => { setAdding(false); setCancel(undefined); }} onSaved={() => { setAdding(false); setCancel(undefined); setNotice(cancel ? "Pembatalan dicatat; bukti asal tetap tersimpan." : "Bukti ditautkan ke versi yang dipilih."); onChanged(); }} />}
 </section>;
}
function EvidenceForm({ owner, versionId, cmcId, cancel, onClose, onSaved }: { owner: Capability; versionId: string; cmcId?: string; cancel?: CapabilityEvidence; onClose: () => void; onSaved: () => void }) {
 const [busy, setBusy] = useState(false), [error, setError] = useState(""), [kind, setKind] = useState("DOCUMENT"), [q, setQ] = useState(""), [selected, setSelected] = useState<EvidenceOption>();
 const retry = useRef({ body: "", id: crypto.randomUUID() });
 const [search, setSearch] = useState("");
 const { markChanged, requestClose } = useSistuFormGuard(onClose, !!selected);
 const query = new URLSearchParams({ lab: owner.laboratoryId, kind, q });
 const options = useSistuRequest<{ items: EvidenceOption[]; more: boolean }>(!cancel ? "/api/sistu/evidence/options?" + query : null);
 const matches = options.data?.items.filter(item => item.parentId !== owner.id) || [];
 const choices = selected && !matches.some(item => item.id === selected.id) ? [selected, ...matches] : matches;
 async function submit(e: FormEvent<HTMLFormElement>) {
  e.preventDefault(); if (busy) return; const f = new FormData(e.currentTarget), get = (k: string) => String(f.get(k) || "").trim();
  if (!cancel && !selected) { setError("Pilih versi bukti terlebih dahulu."); return; }
  const input: Record<string, unknown> = { laboratoryId: owner.laboratoryId, revision: owner.revision, ...(cancel ? { reason: get("reason") } : { ownerVersionId: versionId, targetKind: kind, targetId: selected!.id, purpose: get("purpose"), section: get("section") }) };
  const signature = JSON.stringify(input); if (retry.current.body !== signature) retry.current = { body: signature, id: crypto.randomUUID() }; input.requestId = retry.current.id;
  const path = cancel ? "/api/sistu/capabilities/" + owner.id + "/evidence/" + cancel.id + "/cancel" : cmcId ? "/api/sistu/cmc/" + cmcId + "/evidence" : "/api/sistu/capabilities/" + owner.id + "/evidence";
  setBusy(true); setError(""); try { const r = await apiFetch(path, { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify(input) }); const data = await r.json(); if (!r.ok) throw new Error(data.error || "Tautan belum dapat disimpan."); onSaved(); } catch (e) { setError(e instanceof Error ? e.message : "Penyimpanan gagal."); } finally { setBusy(false); }
 }
 return <SistuModal title={cancel ? "Batalkan tautan bukti" : "Tautkan bukti yang sudah ada"} busy={busy} onClose={requestClose} className={styles.editorDialog}>
  <form className={`${styles.form} ${styles.editorForm}`} onSubmit={submit} onChangeCapture={markChanged}>
   <div className={styles.editorFields} data-editor-scroll><fieldset className={styles.editorControls} disabled={busy}>
    {!cancel && <div className={styles.formGrid}>
     <label>Jenis bukti<select value={kind} onChange={e => { setKind(e.target.value); setSelected(undefined); setQ(""); setSearch(""); }}>{Object.entries(evidenceLabels).map(([k, label]) => <option key={k} value={k}>{label}</option>)}</select></label>
     <div className={styles.evidenceSearch}><label>Cari pada sumber<input name="search" value={search} maxLength={200} type="search" placeholder="Judul, kode, serial atau sumber" onChange={e => setSearch(e.target.value)} onKeyDown={e => { if (e.key === "Enter") { e.preventDefault(); setQ(search.trim()); } }} /></label><button className={styles.button} type="button" onClick={() => setQ(search.trim())}>Cari</button></div>
     <label className={styles.spanAll}>Pilih rekaman / versi<select value={selected?.id || ""} onChange={e => setSelected(choices.find(i => i.id === e.target.value))}><option value="">{options.data ? "Pilih bukti" : "Memuat pilihan…"}</option>{choices.map(i => <option key={i.id} value={i.id}>{i.title} · {i.kind === "DOCUMENT" ? evidenceVersionLabel(i.label) : i.label}{i.kind === "DOCUMENT" && choices.some(other => other.id !== i.id && other.title === i.title && evidenceVersionLabel(other.label) === evidenceVersionLabel(i.label)) ? " · #" + i.id.slice(-6) : ""} · {stateLabels[i.state] || i.state}</option>)}</select></label>
     {options.data && !options.data.items.length && <p className={styles.pickerFeedback} role="status">Tidak ada rekaman yang cocok. Coba kata lain atau jenis bukti lain.</p>}
     {options.data?.more && <p className={styles.note}>Hasil dibatasi 100 pilihan. Gunakan pencarian agar versi yang diperlukan muncul.</p>}{options.error && <p className={styles.error} role="alert">{options.error}</p>}
     {selected && <details className={`${styles.spanAll} ${styles.evidenceSource}`}><summary>Asal rekaman yang dipilih</summary><p>{selected.label} — {selected.source}</p></details>}
    </div>}
    <div className={styles.formGrid} style={{ marginTop: cancel ? 0 : 20 }}>{cancel ? <label className={styles.spanAll}>Alasan pembatalan<textarea name="reason" maxLength={2000} required /></label> : <><label className={styles.spanAll}><span>Kegunaan bukti<RequiredField /></span><input name="purpose" placeholder="Contoh: acuan metode atau hasil pemeriksaan" maxLength={240} required /></label><label className={styles.spanAll}>Bagian / halaman / sel yang relevan<textarea name="section" maxLength={2000} rows={2} /></label></>}</div>
   </fieldset></div>
   <div className={styles.editorFooter} data-editor-footer>{error && <p className={styles.error} role="alert">{error}</p>}<div className={styles.formFooter}><button type="button" className={styles.button} onClick={requestClose} disabled={busy}>Batal</button><button className={styles.primary} disabled={busy || !cancel && !selected}>{busy ? "Menyimpan…" : cancel ? "Catat pembatalan" : "Tautkan bukti"}</button></div></div>
  </form>
 </SistuModal>;
}

"use client";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useRef, useState, type FormEvent } from "react";
import { apiFetch } from "../lib/portal-api";
import { sistuDate, sourceHref, stateLabels } from "../lib/sistu";
import { evidenceDestination, evidenceLabels, type Capability, type CapabilityEvidence, type CmcEvidenceDetail, type EvidenceOption } from "../lib/sistu-capabilities";
import { useSistuRequest } from "../lib/use-sistu";
import SistuModal from "./SistuModal";
import styles from "./sistu.module.css";
import { preserveSubscopeHref } from "../lib/sistu-subscopes";

export function CmcSistuEvidence({ cmcId }: { cmcId: string }) {
 const [refresh, setRefresh] = useState(0);
 const { data, error } = useSistuRequest<CmcEvidenceDetail>("/api/sistu/cmc/" + cmcId + "/evidence", refresh);
 return error ? <p className={styles.error} role="alert">{error}</p> : !data ? <p role="status">Memuat paket bukti laboratorium…</p> : <SistuEvidence owner={data.item} versionId="" evidence={data.evidence} cmcId={cmcId} onChanged={() => setRefresh(n => n + 1)} />;
}
export default function SistuEvidence({ owner, versionId, evidence, cmcId, onChanged }: { owner: Capability; versionId: string; evidence: CapabilityEvidence[]; cmcId?: string; onChanged: () => void }) {
 const params = useSearchParams();
 const [adding, setAdding] = useState(false), [cancel, setCancel] = useState<CapabilityEvidence>(), [notice, setNotice] = useState("");
 const items = evidence.filter(b => b.ownerVersionId === versionId), active = items.filter(b => !b.cancelledAt), cancelled = items.filter(b => b.cancelledAt);
 const row = (b: CapabilityEvidence) => <article key={b.id} className={styles.record}><div className={styles.sectionHead}><div><strong>{b.target.title}</strong><p className={styles.note}>{evidenceLabels[b.target.kind]} · {b.target.label}</p></div>{!b.cancelledAt && <button className={styles.quiet} onClick={() => setCancel(b)}>Batalkan tautan</button>}</div><p>{b.purpose}</p>{b.section && <p className={styles.source}>{b.section}</p>}<p className={styles.note}>{stateLabels[b.target.state] || b.target.state} saat ditautkan · {sistuDate(b.recordedAt)}</p><div className={styles.actions}><Link href={preserveSubscopeHref(evidenceDestination(b.target, owner.laboratoryId), params)}>Buka rekaman sumber →</Link>{b.target.kind === "DOCUMENT" && (b.target.hasFile ? <a href={"/api/sistu/documents/" + b.target.parentId + "/versions/" + b.target.id + "/file"} download>Unduh versi bukti</a> : sourceHref(b.target.sourceUrl) && <a href={sourceHref(b.target.sourceUrl)} target="_blank" rel="noopener noreferrer">Buka sumber versi ↗</a>)}</div><details className={styles.source}><summary>Sumber dan versi yang ditautkan</summary><p>{b.target.source}</p><p>Revisi rekaman saat ditautkan: {b.target.revision}</p>{b.target.checksum && <p className={styles.checksum}>SHA256 {b.target.checksum}</p>}</details>{b.cancelledAt && <p className={styles.sourceNote}>Dibatalkan {sistuDate(b.cancelledAt)}: {b.reason}</p>}</article>;
 return <section className={styles.section} aria-label="Bukti terkait"><div className={styles.sectionHead}><div><h3>{cmcId ? "Paket bukti Sistu untuk CMC ini" : "Bukti pada versi terpilih"}</h3><p className={styles.note}>{active.length} tautan aktif · {cmcId ? "status pengajuan tetap dikelola pada riwayat CMC" : "versi sebelumnya mempunyai tautan tersendiri"}</p></div>{owner.latest?.state !== "ARCHIVED" && <button className={styles.button} onClick={() => setAdding(true)}>Tautkan bukti</button>}</div>{notice && <p role="status">{notice}</p>}
  {active.length ? active.map(row) : <p className={styles.empty}>Belum ada bukti pada {cmcId ? "paket ini" : "versi ini"}. Pilih rekaman yang sudah ada di Sistu.</p>}
  {!!cancelled.length && <details className={styles.source}><summary>{cancelled.length} tautan dibatalkan</summary>{cancelled.map(row)}</details>}
  <p className={styles.sourceNote}>Versi dokumen, metode dan hasil dipertahankan sesuai pilihan saat ditautkan. Untuk alat dan seri lingkungan, identitas/revisi saat ditautkan ikut disimpan. Tautan baru tidak menyatakan bukti sudah disahkan.</p>
  {(adding || cancel) && <EvidenceForm key={cancel?.id || "add"} owner={owner} versionId={versionId} cmcId={cmcId} cancel={cancel} onClose={() => { setAdding(false); setCancel(undefined); }} onSaved={() => { setAdding(false); setCancel(undefined); setNotice(cancel ? "Pembatalan dicatat; bukti asal tetap tersimpan." : "Bukti ditautkan ke versi yang dipilih."); onChanged(); }} />}
 </section>;
}
function EvidenceForm({ owner, versionId, cmcId, cancel, onClose, onSaved }: { owner: Capability; versionId: string; cmcId?: string; cancel?: CapabilityEvidence; onClose: () => void; onSaved: () => void }) {
 const [busy, setBusy] = useState(false), [error, setError] = useState(""), [kind, setKind] = useState("DOCUMENT"), [q, setQ] = useState(""), [selected, setSelected] = useState<EvidenceOption>();
 const retry = useRef({ body: "", id: crypto.randomUUID() });
 const query = new URLSearchParams({ lab: owner.laboratoryId, kind, q });
 const options = useSistuRequest<{ items: EvidenceOption[]; more: boolean }>(!cancel ? "/api/sistu/evidence/options?" + query : null);
 async function submit(e: FormEvent<HTMLFormElement>) {
  e.preventDefault(); if (busy) return; const f = new FormData(e.currentTarget), get = (k: string) => String(f.get(k) || "").trim();
  if (!cancel && !selected) { setError("Pilih versi bukti terlebih dahulu."); return; }
  const input: Record<string, unknown> = { laboratoryId: owner.laboratoryId, revision: owner.revision, ...(cancel ? { reason: get("reason") } : { ownerVersionId: versionId, targetKind: kind, targetId: selected!.id, purpose: get("purpose"), section: get("section") }) };
  const signature = JSON.stringify(input); if (retry.current.body !== signature) retry.current = { body: signature, id: crypto.randomUUID() }; input.requestId = retry.current.id;
  const path = cancel ? "/api/sistu/capabilities/" + owner.id + "/evidence/" + cancel.id + "/cancel" : cmcId ? "/api/sistu/cmc/" + cmcId + "/evidence" : "/api/sistu/capabilities/" + owner.id + "/evidence";
  setBusy(true); setError(""); try { const r = await apiFetch(path, { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify(input) }); const data = await r.json(); if (!r.ok) throw new Error(data.error || "Tautan belum dapat disimpan."); onSaved(); } catch (e) { setError(e instanceof Error ? e.message : "Penyimpanan gagal."); } finally { setBusy(false); }
 }
 return <SistuModal title={cancel ? "Batalkan tautan bukti" : "Tautkan bukti yang sudah ada"} busy={busy} onClose={onClose}><div className={styles.form}>
  {!cancel && <div className={styles.formGrid}><label>Jenis bukti<select value={kind} onChange={e => { setKind(e.target.value); setSelected(undefined); setQ(""); }}>{Object.entries(evidenceLabels).map(([k, label]) => <option key={k} value={k}>{label}</option>)}</select></label><form onSubmit={e => { e.preventDefault(); setQ(String(new FormData(e.currentTarget).get("search") || "").trim()); }} className={styles.evidenceSearch}><label>Cari pada sumber<input key={kind} name="search" maxLength={200} type="search" placeholder="Judul, kode, serial atau sumber" /></label><button className={styles.button}>Cari</button></form><label className={styles.spanAll}>Pilih rekaman / versi<select value={selected?.id || ""} onChange={e => setSelected(options.data?.items.find(i => i.id === e.target.value))}><option value="">{options.data ? "Pilih bukti" : "Memuat pilihan…"}</option>{options.data?.items.filter(i => i.parentId !== owner.id).map(i => <option key={i.id} value={i.id}>{i.title} · {i.label} · {stateLabels[i.state] || i.state}</option>)}</select></label>{options.data?.more && <p className={styles.note}>Hasil dibatasi 100 pilihan. Gunakan pencarian agar versi yang diperlukan muncul.</p>}{options.error && <p className={styles.error} role="alert">{options.error}</p>}{selected && <p className={styles.source}>{selected.source}</p>}</div>}
  <form onSubmit={submit}><div className={styles.formGrid}>{cancel ? <label className={styles.spanAll}>Alasan pembatalan<textarea name="reason" maxLength={2000} required /></label> : <><label className={styles.spanAll}>Kegunaan bukti<input name="purpose" placeholder="Contoh: uncertainty budget pendukung rentang ini" maxLength={240} required /></label><label className={styles.spanAll}>Bagian / halaman / sel yang relevan<textarea name="section" maxLength={2000} /></label></>}</div>{error && <p className={styles.error} role="alert">{error}</p>}<div className={styles.formFooter}><button type="button" className={styles.button} onClick={onClose} disabled={busy}>Batal</button><button className={styles.primary} disabled={busy || !cancel && !selected}>{busy ? "Menyimpan…" : cancel ? "Catat pembatalan" : "Tautkan bukti"}</button></div></form>
 </div></SistuModal>;
}

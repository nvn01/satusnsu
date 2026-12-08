"use client";

import Link from "./PortalRouting";
import { useEffect, useId, useRef, useState } from "react";
import { apiFetch } from "../lib/portal-api";
import type { DocumentDetail } from "../lib/sistu";
import { sistuDocumentEvidence } from "../lib/sistu-documents";
import { evidenceVersionLabel } from "../lib/document-presentation";
import { evidenceDestination, type EvidenceOption } from "../lib/sistu-capabilities";
import type { RecalibrationProof, WorkflowEvidence } from "../lib/sistu-calibration-workflow";
import { useSistuRequest } from "../lib/use-sistu";
import SistuDocumentUpload from "./SistuDocumentUpload";
import styles from "./sistu.module.css";

type Props = { lab: string; proofs: RecalibrationProof[]; evidence: WorkflowEvidence[]; disabled?: boolean; initiallyAdding?: boolean; initialPurpose?: RecalibrationProof["purpose"]; saveLabel?: string; onChange: (proofs: RecalibrationProof[], added?: WorkflowEvidence) => void; onBusy: (busy: boolean) => void };
export default function SistuCalibrationProofs({ lab, proofs, evidence, disabled = false, initiallyAdding = false, initialPurpose = "QUOTATION", saveLabel = "Simpan proses", onChange, onBusy }: Props) {
  const prefix = "calibration-proof-" + useId() + "-";
  const upload = useRef<HTMLFieldSetElement>(null);
  const addButton = useRef<HTMLButtonElement>(null);
  const returnFocus = useRef(false);
  const attempt = useRef<{ key: string; requestId: string; documentId?: string } | null>(null);
  const [adding, setAdding] = useState(initiallyAdding), [mode, setMode] = useState("upload"), [purpose, setPurpose] = useState<RecalibrationProof["purpose"]>(initialPurpose);
  const [originalProofKeys] = useState(() => new Set(proofs.map(proof => proof.purpose + ":" + proof.documentVersionId)));
  const [query, setQuery] = useState(""), [selected, setSelected] = useState(""), [section, setSection] = useState("");
  const [busy, setBusy] = useState(false), [error, setError] = useState(""), [notice, setNotice] = useState("");
  const locked = busy || disabled;
  const options = useSistuRequest<{ items: EvidenceOption[]; more: boolean }>(adding && mode === "existing" ? "/api/sistu/evidence/options?" + new URLSearchParams({ lab, kind: "DOCUMENT", q: query }) : null);
  const selectedVersion = options.data?.items.find(item => item.id === selected);
  const purposeLabel = (value: string) => value === "QUOTATION" ? "Penawaran" : "Sertifikat";
  useEffect(() => {
    if (!returnFocus.current || adding || locked) return;
    const button = addButton.current;
    if (button?.isConnected && !button.disabled) {
      button.focus({ preventScroll: true });
      if (document.activeElement === button) returnFocus.current = false;
    }
  }, [adding, locked, proofs.length]);
  function closeAdding() { returnFocus.current = true; setAdding(false); }
  function append(target: EvidenceOption) {
    if (disabled) return;
    if (proofs.length >= 20) throw new Error("Maksimal 20 versi bukti pada satu rencana.");
    if (proofs.some(proof => proof.purpose === purpose && proof.documentVersionId === target.id)) throw new Error("Versi bukti ini sudah ditautkan untuk kegunaan yang sama.");
    const proof: RecalibrationProof = { purpose, documentVersionId: target.id, ...(section.trim() ? { section: section.trim() } : {}) };
    onChange([...proofs, proof], { ...proof, target });
    setNotice((mode === "upload" ? "Berkas sudah tersimpan di Dokumen lab." : "Bukti sudah dipilih.") + " Tautan ke rencana belum disimpan. Tekan " + saveLabel + " untuk menyimpan tautannya."); closeAdding(); setSelected(""); setSection("");
  }
  async function storeFile() {
    if (locked || !upload.current) return;
    setError(""); setNotice(""); setBusy(true); onBusy(true);
    try {
      const form = upload.current.closest("form");
      if (!form) throw new Error("Formulir bukti belum tersedia.");
      const data = new FormData(form), file = data.get(prefix + "file");
      if (!(file instanceof File) || !file.size) throw new Error("Pilih berkas yang akan disimpan.");
      if (!Array.from(upload.current.querySelectorAll("input")).every(input => input.reportValidity())) return;
      const title = String(data.get(prefix + "title") || "").trim();
      if (!title) throw new Error("Isi judul dokumen.");
      const proofData = await sistuDocumentEvidence(data, prefix);
      if (!proofData.source) throw new Error("Isi keterangan sumber dokumen.");
      const checksum = Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256", await file.arrayBuffer()))).map(value => value.toString(16).padStart(2, "0")).join("");
      const payload = { laboratoryId: lab, revision: 0, title, code: "", kind: "RECORD", state: "DRAFT", notes: "", fields: [], ...proofData };
      const key = JSON.stringify({ ...payload, content: checksum });
      if (attempt.current?.key !== key) attempt.current = { key, requestId: crypto.randomUUID() };
      if (!attempt.current.documentId) {
        const response = await apiFetch("/api/sistu/documents", { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify({ ...payload, requestId: attempt.current.requestId }) });
        const result = await response.json();
        if (!response.ok && !(response.status === 409 && result.existingId)) throw new Error(result.error || "Berkas belum dapat disimpan.");
        attempt.current.documentId = response.ok ? result.id : result.existingId;
      }
      const response = await apiFetch("/api/sistu/documents/" + encodeURIComponent(attempt.current.documentId!) + "?" + new URLSearchParams({ lab }), { credentials: "same-origin", cache: "no-store" });
      const detail: DocumentDetail & { error?: string } = await response.json();
      if (!response.ok) throw new Error(detail.error || "Versi berkas tersimpan belum dapat dibaca. Coba kembali untuk mengambil versi yang sama.");
      if (detail.item.laboratoryId !== lab) throw new Error("Bukti harus berasal dari laboratorium yang sama.");
      if (detail.item.state === "ARCHIVED") throw new Error("Berkas identik berada pada dokumen diarsipkan. Pilih bukti aktif atau tinjau dokumen sumber terlebih dahulu.");
      const version = detail.versions.find(item => item.hasFile && item.checksum === checksum);
      if (!version) throw new Error("Versi berkas yang sama belum ditemukan. Pilih versi tersimpan secara eksplisit.");
      append({ id: version.id, kind: "DOCUMENT", title: detail.item.title, label: version.label || "Versi " + version.sequence,
        parentId: detail.item.id, source: version.source, state: detail.item.state, revision: detail.item.revision,
        checksum: version.checksum, sourceUrl: version.sourceUrl, hasFile: version.hasFile });
    } catch (cause) { setError(cause instanceof Error ? cause.message : "Bukti belum dapat disimpan."); }
    finally { setBusy(false); onBusy(false); }
  }
  return <div aria-label="Bukti penawaran dan sertifikat">
    {proofs.length ? <ul className={styles.reviewList}>{proofs.map(proof => {
      const target = evidence.find(item => item.purpose === proof.purpose && item.documentVersionId === proof.documentVersionId)?.target;
      return <li key={proof.purpose + ":" + proof.documentVersionId}><div><strong>{purposeLabel(proof.purpose)} · {target?.title || "Versi bukti tersimpan"}</strong>
        <p>{target ? evidenceVersionLabel(target.label) : "Versi bukti tersimpan"}{proof.section && " · " + proof.section}</p>
        {!originalProofKeys.has(proof.purpose + ":" + proof.documentVersionId) && <p className={styles.pendingProof}>Tautan ke rencana belum disimpan.</p>}
        <details className={styles.evidenceSource}><summary>Rincian sumber bukti</summary><p>{target?.label || proof.documentVersionId}{target?.source && " — " + target.source}</p></details>
        <div className={`${styles.actions} ${styles.calibrationProofActions}`}>
        {target && <Link href={evidenceDestination(target, lab)} target="_blank" rel="noopener noreferrer">Buka versi bukti ↗</Link>}
        <button type="button" className={styles.quiet} disabled={locked} aria-label={"Lepas " + purposeLabel(proof.purpose) + " " + (target?.title || proof.documentVersionId)} onClick={() => onChange(proofs.filter(item => item !== proof))}>Lepas tautan</button>
        </div>
      </div></li>;
    })}</ul> : <p className={styles.note}>Belum ada versi bukti yang ditautkan.</p>}
    {(adding || !proofs.length) && <ol className={styles.proofSteps}><li>Unggah berkas atau pilih versi yang sudah tersimpan.</li><li>Tekan <strong>{saveLabel}</strong> untuk menyimpan tautannya pada rencana.</li></ol>}
    <button ref={addButton} type="button" className={styles.button} disabled={locked || proofs.length >= 20} aria-expanded={adding} onClick={() => { setAdding(!adding); setError(""); }}>Tambah bukti</button>
    {adding && <fieldset ref={upload} className={`${styles.fields} ${styles.record}`} disabled={locked}>
      <legend>Tambahkan versi bukti</legend><div className={styles.formGrid}>
        <label>Kegunaan bukti<select value={purpose} onChange={event => setPurpose(event.target.value as RecalibrationProof["purpose"])}><option value="QUOTATION">Penawaran</option><option value="CERTIFICATE">Sertifikat</option></select></label>
        <label>Sumber bukti<select value={mode} onChange={event => { setMode(event.target.value); setError(""); }}><option value="upload">Unggah berkas</option><option value="existing">Pilih versi tersimpan</option></select></label>
      </div>
      {mode === "upload" ? <>
        <div className={styles.formGrid}><label className={styles.spanAll}>Judul dokumen<input name={prefix + "title"} maxLength={240} /></label></div>
        <SistuDocumentUpload prefix={prefix} required={false} />
        <p className={styles.note}>Berkas yang sudah diunggah tetap tersimpan di Dokumen lab meskipun formulir ini ditutup.</p>
      </> : <div className={styles.formGrid}>
        <label className={styles.spanAll}>Cari versi dokumen<input type="search" value={query} maxLength={200} placeholder="Judul, versi, atau sumber" onChange={event => setQuery(event.target.value)} /></label>
        <label className={styles.spanAll}>Versi dokumen tersimpan<select value={selected} onChange={event => setSelected(event.target.value)}><option value="">Pilih versi bukti</option>{options.data?.items.filter(item => item.hasFile && item.state !== "ARCHIVED").map(item => <option key={item.id} value={item.id}>{item.title} · {evidenceVersionLabel(item.label)} · #{item.id.slice(-6)}</option>)}</select></label>
        {selectedVersion && <div className={`${styles.spanAll} ${styles.selectedProof}`} role="status"><small>Versi terpilih</small><strong>{selectedVersion.title}</strong><span>{evidenceVersionLabel(selectedVersion.label)} · #{selectedVersion.id.slice(-6)}</span></div>}
        {selected && <details className={`${styles.spanAll} ${styles.evidenceSource}`}><summary>Asal versi yang dipilih</summary><p>{options.data?.items.find(item => item.id === selected)?.source || "Sumber belum tercatat"}</p></details>}
        {options.data?.more && <p className={styles.note}>Hasil dibatasi 100 versi. Persempit pencarian untuk menemukan bukti.</p>}
        {options.error && <p className={styles.error} role="alert">{options.error}</p>}
      </div>}
      <div className={styles.formGrid}><label className={styles.spanAll}>Bagian / halaman bukti (opsional)<input maxLength={2000} value={section} onChange={event => setSection(event.target.value)} /></label></div>
      <p className={styles.note}>Berkas disimpan pada Dokumen lab. Tautan memakai versi yang dipilih; versi lain tidak menggantikannya.</p>
      <div className={styles.actions}><button type="button" className={styles.primary} disabled={locked || mode === "existing" && !selected} onClick={() => {
        if (mode === "upload") { void storeFile(); return; }
        try { const target = options.data?.items.find(item => item.id === selected && item.hasFile && item.state !== "ARCHIVED"); if (!target) throw new Error("Pilih versi bukti dengan berkas tersimpan terlebih dahulu."); append(target); setError(""); }
        catch (cause) { setError(cause instanceof Error ? cause.message : "Bukti belum dapat ditautkan."); }
      }}>{busy ? "Menyimpan berkas…" : mode === "upload" ? "Simpan berkas dan pilih versi" : "Pilih versi bukti"}</button><button type="button" className={styles.button} disabled={locked} onClick={closeAdding}>Batal tambah bukti</button></div>
    </fieldset>}
    {error && <p className={styles.error} role="alert">{error}</p>}{notice && <p className={styles.notice} role="status">{notice}</p>}
  </div>;
}

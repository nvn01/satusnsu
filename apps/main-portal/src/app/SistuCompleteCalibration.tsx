"use client";

import Link from "./PortalRouting";
import { useEffect, useRef, useState, type FormEvent } from "react";
import { apiFetch } from "../lib/portal-api";
import { sistuDate, type AssetDetail, type LabAsset } from "../lib/sistu";
import type { MaintenanceRecord } from "../lib/sistu-maintenance";
import { completionEligibility, completionFunctions, completionLatestDate, completionProblems, initialCompletionRecords, type CalibrationCompletion, type CompletionRecordInput, type CompletionResponse } from "../lib/sistu-completion";
import { evidenceDestination } from "../lib/sistu-capabilities";
import { sistuScopeHref } from "../lib/sistu-subscopes";
import { useSistuRequest } from "../lib/use-sistu";
import { externalCalibrationStageLabel, type WorkflowEvidence } from "../lib/sistu-calibration-workflow";
import SistuModal from "./SistuModal";
import SistuExternalCalibrationHistory from "./SistuExternalCalibrationHistory";
import styles from "./sistu.module.css";

type Props = { item: MaintenanceRecord; assets: LabAsset[]; onClose: () => void; onBack: () => void; onReload: () => void; onCompleted: (completion: CalibrationCompletion) => void };
type Draft = CompletionRecordInput & { key: string; choice: string };
export default function SistuCompleteCalibration({ item, assets, onClose, onBack, onReload, onCompleted }: Props) {
  const eligibility = completionEligibility(item), assetKey = eligibility.assetIds.join(",");
  const [resource, setResource] = useState<{ key: string; details?: AssetDetail[]; error?: string }>({ key: "" }), [reload, setReload] = useState(0);
  const [receipt, setReceipt] = useState<CalibrationCompletion | null>(item.completion || null);
  const history = useSistuRequest<{ history: { revision: number; reason: string; data: MaintenanceRecord["data"]; workflowEvidence?: WorkflowEvidence[] }[] }>(receipt ? "/api/sistu/maintenance/" + item.id : null);
  useEffect(() => {
    if (receipt || eligibility.issues.length) return;
    const controller = new AbortController();
    void (async () => {
      try {
        const ids = assetKey.split(",").filter(Boolean), details: AssetDetail[] = [];
        let next = 0;
        async function worker() {
          while (next < ids.length && !controller.signal.aborted) {
            const id = ids[next++];
            const response = await apiFetch("/api/sistu/assets/" + encodeURIComponent(id) + "?" + new URLSearchParams({ lab: item.laboratoryId }), { credentials: "same-origin", cache: "no-store", signal: controller.signal });
            const body = await response.json();
            if (!response.ok) throw new Error(body.error || "Rincian alat belum dapat dimuat.");
            if (body.item?.id !== id || body.item?.laboratoryId !== item.laboratoryId) throw new Error("Rincian alat tidak sesuai laboratorium dan tautan rencana.");
            details.push(body);
          }
        }
        await Promise.all([worker(), worker()]);
        if (!controller.signal.aborted) setResource({ key: assetKey, details: ids.map(id => details.find(detail => detail.item.id === id)!) });
      } catch (cause) {
        if (!controller.signal.aborted) setResource({ key: assetKey, error: cause instanceof Error ? cause.message : "Rincian alat belum dapat dimuat." });
      }
    })();
    return () => controller.abort();
  }, [assetKey, item.laboratoryId, reload, receipt, eligibility.issues.length]);
  if (receipt) return <SistuModal title="Rekalibrasi sudah diselesaikan" busy={false} onClose={onClose}><div className={styles.form} data-completion-receipt>
    <h3>{item.data.name}</h3><p role="status">{receipt.records.length} catatan kalibrasi aktual telah dibuat. Rencana ini sudah ditutup.</p>
    <dl className={styles.facts}><div><dt>Dicatat</dt><dd>{sistuDate(receipt.recordedAt)} · {receipt.actor.name}</dd></div><div><dt>Diterima lab</dt><dd>{sistuDate(receipt.receivedLab)}</dd></div><div><dt>Versi rencana</dt><dd>{receipt.planRevision}</dd></div><div><dt>Alasan</dt><dd>{receipt.reason}</dd></div></dl>
    {receipt.records.map(record => <article className={styles.record} key={record.calibrationId}><strong>{(resource.details?.find(detail => detail.item.id === record.assetId)?.item || assets.find(asset => asset.id === record.assetId))?.serial || record.assetId} · {record.function || "Seluruh alat"}</strong><p>Sertifikat {record.certificate}</p>
      <p>Kalibrasi {sistuDate(record.calibratedAt)} · Jadwal berikutnya {record.dueAt ? sistuDate(record.dueAt) : "belum diketahui"}</p>
      <p>{record.proof.title} · {record.proof.label}</p>
      <div className={styles.actions}><Link href={sistuScopeHref("equipment", new URLSearchParams(), { lab: item.laboratoryId, asset: record.assetId, tab: "calibration" })}>Lihat catatan alat →</Link><Link href={evidenceDestination(record.proof, item.laboratoryId)} target="_blank" rel="noopener noreferrer">Buka versi sertifikat ↗</Link></div>
    </article>)}
    <p className={styles.note}>Biaya, jadwal sumber, dan catatan lama tetap pada rencana. Penyelesaian tidak menggandakan biaya.</p>
    <details className={styles.workSection}><summary>Rencana dan sumber tersimpan</summary><p>{item.data.source}</p><SistuExternalCalibrationHistory lab={item.laboratoryId} value={item.data.externalCalibration} evidence={item.workflowEvidence} /></details>
    <details className={styles.workSection}><summary>Riwayat versi rencana</summary>{history.data?.history.map(version => <article className={styles.record} key={version.revision}><strong>Versi {version.revision} · {externalCalibrationStageLabel(version.data.externalCalibration?.stage)}</strong><p>{version.reason}</p><SistuExternalCalibrationHistory lab={item.laboratoryId} value={version.data.externalCalibration} evidence={version.workflowEvidence} /></article>)}{history.error && <p className={styles.error} role="alert">{history.error}</p>}{!history.data && !history.error && <p role="status">Memuat riwayat…</p>}</details>
    <div className={styles.actions}><button className={styles.primary} type="button" onClick={onClose}>Tutup</button></div>
  </div></SistuModal>;
  if (eligibility.issues.length) return <SistuModal title="Selesaikan dan catat kalibrasi" busy={false} onClose={onClose}><div className={styles.form}><ul>{eligibility.issues.map(issue => <li key={issue}>{issue}</li>)}</ul><button className={styles.button} type="button" onClick={onBack}>Kembali ke rencana</button></div></SistuModal>;
  if (resource.key !== assetKey || !resource.details) return <SistuModal title="Selesaikan dan catat kalibrasi" busy={false} onClose={onClose}><div className={styles.form}>
    {resource.key === assetKey && resource.error ? <><p className={styles.error} role="alert">{resource.error}</p><button className={styles.button} type="button" onClick={() => setReload(value => value + 1)}>Coba muat ulang alat</button></> : <p role="status">Memuat identitas, revisi, dan fungsi alat…</p>}
    <button className={styles.button} type="button" onClick={onBack}>Kembali ke rencana</button>
  </div></SistuModal>;
  return <CompletionForm key={assetKey + ":" + reload} item={item} details={resource.details} onClose={onClose} onBack={onBack} onReload={onReload} onSaved={completion => { setReceipt(completion); onCompleted(completion); }} />;
}

function CompletionForm({ item, details, onClose, onBack, onReload, onSaved }: { item: MaintenanceRecord; details: AssetDetail[]; onClose: () => void; onBack: () => void; onReload: () => void; onSaved: (completion: CalibrationCompletion) => void }) {
  const [rows, setRows] = useState<Draft[]>(() => initialCompletionRecords(item, details).map(record => ({ ...record, key: crypto.randomUUID(), choice: "" })));
  const [confirmed, setConfirmed] = useState(false), [reason, setReason] = useState(""), [busy, setBusy] = useState(false), [error, setError] = useState(""), [conflict, setConflict] = useState(false);
  const pending = useRef(false), attempt = useRef<{ key: string; id: string } | null>(null), errorRef = useRef<HTMLParagraphElement>(null);
  const proofs = completionEligibility(item).proofs;
  useEffect(() => { errorRef.current?.focus(); }, [error]);
  function change(key: string, patch: Partial<Draft>) { setRows(current => current.map(row => row.key === key ? { ...row, ...patch } : row)); setConfirmed(false); }
  function add(detail: AssetDetail) {
    setRows(current => [...current, { ...initialCompletionRecords(item, [detail]).find(record => record.assetId === detail.item.id)!, key: crypto.randomUUID(), choice: "" }]);
    setConfirmed(false);
  }
  async function submit(event: FormEvent) {
    event.preventDefault(); if (pending.current) return;
    const records = rows.map(({ assetId, assetRevision, function: name, calibratedAt, dueAt, certificate, documentVersionId, provider, result, notes }) => ({ assetId, assetRevision, function: name.trim(), calibratedAt, dueAt, certificate: certificate.trim(), documentVersionId, provider: provider.trim(), result: result.trim(), notes: notes.trim() }));
    const issues = completionProblems(item, details, records, confirmed, reason);
    if (rows.some(row => !row.choice)) issues.unshift("Pilih fungsi atau cakupan setiap catatan yang akan dibuat.");
    if (issues.length) { setError(issues[0]); return; }
    pending.current = true; setBusy(true); setError(""); setConflict(false);
    try {
      const body = { laboratoryId: item.laboratoryId, revision: item.revision, confirmed: true, reason: reason.trim(), records };
      const key = JSON.stringify(body);
      if (attempt.current?.key !== key) attempt.current = { key, id: crypto.randomUUID() };
      const response = await apiFetch("/api/sistu/maintenance/" + encodeURIComponent(item.id) + "/complete", { method: "POST", credentials: "same-origin", cache: "no-store", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify({ ...body, requestId: attempt.current.id }) });
      const result: CompletionResponse & { error?: string } = await response.json();
      if (!response.ok) { setConflict(response.status === 409); throw new Error(result.error || "Penyelesaian belum dapat disimpan. Tinjau isian lalu coba kembali."); }
      onSaved(result.completion);
    } catch (cause) { setError(cause instanceof Error ? cause.message : "Penyelesaian belum dapat disimpan."); }
    finally { pending.current = false; setBusy(false); }
  }
  return <SistuModal title="Selesaikan dan catat kalibrasi" busy={busy} onClose={onClose}><form className={styles.form} onSubmit={submit} data-completion-form onInvalidCapture={event => {
    let node = (event.target as HTMLElement).parentElement; while (node) { if (node instanceof HTMLDetailsElement) node.open = true; node = node.parentElement; }
  }}><fieldset className={styles.fields} disabled={busy}>
    <h3>{item.data.name}</h3><p>Rencana versi {item.revision} · diterima lab {sistuDate(item.data.externalCalibration!.dates.receivedLab)}</p>
    <p>Periksa alat dan fungsi pada sertifikat. Tanggal jadwal berikutnya diisi manual; kosong berarti belum diketahui.</p>
    <p className={styles.note}>Isi tanggal kalibrasi sesuai sertifikat, paling lambat {sistuDate(completionLatestDate(item))} berdasarkan tanggal Diterima lab dan Sertifikat terbit yang tersimpan.</p>
    {details.map(detail => <section className={styles.record} key={detail.item.id} data-completion-asset={detail.item.id}><h3>{detail.item.name}</h3>
      <p>{[detail.item.manufacturer, detail.item.model, detail.item.serial && "SN " + detail.item.serial, detail.item.assetCode].filter(Boolean).join(" · ")}</p>
      {rows.filter(row => row.assetId === detail.item.id).map((row, index, sameAsset) => <fieldset className={styles.fields} key={row.key} data-completion-record><legend>Catatan {index + 1}</legend><div className={styles.formGrid}>
        <label>Fungsi yang dikalibrasi<select required value={row.choice} onChange={event => change(row.key, { choice: event.target.value, function: event.target.value.startsWith("known:") ? event.target.value.slice(6) : "" })}>
          <option value="">Pilih fungsi / cakupan</option>{completionFunctions(detail).map(name => <option key={name} value={"known:" + name}>{name}</option>)}
          {!completionFunctions(detail).length && <option value="general">Seluruh alat</option>}<option value="manual">Tulis fungsi / parameter lain</option>
        </select></label>
        {row.choice === "manual" && <label>Fungsi / parameter<input required maxLength={240} value={row.function} onChange={event => change(row.key, { function: event.target.value })} /></label>}
        <label>Tanggal kalibrasi<input type="date" required min="1900-01-01" max={completionLatestDate(item)} value={row.calibratedAt} onChange={event => change(row.key, { calibratedAt: event.target.value })} /></label>
        <label>Jadwal berikutnya · opsional<input type="date" min={row.calibratedAt || "1900-01-01"} max="2200-12-31" value={row.dueAt} onChange={event => change(row.key, { dueAt: event.target.value })} /></label>
        <label>Nomor sertifikat<input required maxLength={240} value={row.certificate} onChange={event => change(row.key, { certificate: event.target.value })} /></label>
        <label className={styles.spanAll}>Versi bukti sertifikat<select required value={row.documentVersionId} onChange={event => change(row.key, { documentVersionId: event.target.value })}><option value="">Pilih versi yang sesuai alat dan fungsi</option>{proofs.map(proof => <option key={proof.documentVersionId} value={proof.documentVersionId}>{proof.target.title} · {proof.target.label}</option>)}</select></label>
      </div>
      {row.documentVersionId && <p className={styles.note}><Link href={evidenceDestination(proofs.find(proof => proof.documentVersionId === row.documentVersionId)!.target, item.laboratoryId)} target="_blank" rel="noopener noreferrer">Buka versi sertifikat terpilih ↗</Link></p>}
      <details className={styles.workSection}><summary>Penyedia, hasil, dan catatan (opsional)</summary><div className={styles.formGrid}>
        <label className={styles.spanAll}>Penyedia<input maxLength={240} value={row.provider} onChange={event => change(row.key, { provider: event.target.value })} /></label>
        <label className={styles.spanAll}>Hasil yang dilaporkan<textarea maxLength={4000} value={row.result} onChange={event => change(row.key, { result: event.target.value })} /></label>
        <label className={styles.spanAll}>Catatan<textarea maxLength={4000} value={row.notes} onChange={event => change(row.key, { notes: event.target.value })} /></label>
      </div></details>
      {sameAsset.length > 1 && <button className={styles.quiet} type="button" onClick={() => { setRows(current => current.filter(record => record.key !== row.key)); setConfirmed(false); }}>Hapus catatan {index + 1}</button>}
      </fieldset>)}
      <button className={styles.button} type="button" onClick={() => add(detail)}>Tambah fungsi untuk alat ini</button>
    </section>)}
    <p className={styles.note}>{rows.length} catatan untuk {details.length} alat. Biaya tetap satu pada rencana; catatan kalibrasi tidak menggandakan biaya. Rencana ditutup setelah diselesaikan.</p>
    <div className={styles.formGrid}><label className={styles.spanAll}>Alasan penyelesaian<input required maxLength={2000} value={reason} onChange={event => { setReason(event.target.value); setConfirmed(false); }} /></label></div>
    <label className={styles.orderOption}><input type="checkbox" required checked={confirmed} onChange={event => setConfirmed(event.target.checked)} /><span>Saya telah memeriksa alat, fungsi, tanggal, nomor sertifikat, dan versi bukti di atas.</span></label>
  </fieldset>
  {error && <p ref={errorRef} tabIndex={-1} className={styles.error} role="alert">{error}</p>}
  {conflict && <button className={styles.button} type="button" disabled={busy} onClick={onReload}>Muat ulang rincian rencana</button>}
  <div className={styles.actions}><button className={styles.button} type="button" disabled={busy} onClick={onBack}>Kembali ke rencana</button><button className={styles.primary} disabled={busy || !confirmed}>{busy ? "Menyimpan…" : "Selesaikan dan catat kalibrasi"}</button></div>
  </form></SistuModal>;
}

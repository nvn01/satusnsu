"use client";

import { useEffect, useId, useRef, useState, type FormEvent } from "react";
import { createPortal } from "react-dom";
import { apiFetch } from "../lib/portal-api";
import { conditionLabels, documentKinds, massaFields, stateLabels, type LabAsset, type LabDocument, type SistuLab } from "../lib/sistu";
import styles from "./sistu.module.css";
import SistuDocumentPicker from "./SistuDocumentPicker";

export type SistuForm = { type: "asset" | "document" | "calibration" | "version" | "link"; asset?: LabAsset; document?: LabDocument; assetId?: string; linked?: string[] };
type Props = { form: SistuForm; lab: SistuLab; documents: LabDocument[]; onClose: () => void; onSaved: (id: string) => void };
const str = (data: FormData, name: string) => String(data.get(name) || "").trim();
const number = (data: FormData, name: string) => Number(str(data, name)) || 0;

function DatePart({ label, name }: { label: string; name: string }) {
  const [precision, setPrecision] = useState("unknown");
  return <div className={styles.formGrid}><label>{label} · ketelitian<select value={precision} onChange={e => setPrecision(e.target.value)}><option value="unknown">Belum diketahui / tidak dicantumkan</option><option value="date">Tanggal lengkap</option><option value="year">Tahun saja</option></select></label>{precision === "date" ? <label>{label}<input type="date" name={name + "At"} min="1900-01-01" max="2200-12-31" required /></label> : precision === "year" ? <label>Tahun<input type="number" inputMode="numeric" name={name + "Year"} min="1900" max="2200" required placeholder="2026" /></label> : <span className={styles.note}>Nilai kosong tetap tidak diketahui.</span>}</div>;
}
function Fields({ lab, initial = [] }: { lab: SistuLab; initial?: string[] }) {
  const choices = [...new Set([...(lab.code === "SNSU-MASSA" ? massaFields : [lab.name.replace(/^Laboratorium SNSU /, "")]), ...initial])];
  return <fieldset className={styles.fields}><legend>Lingkup penggunaan</legend><div className={styles.checkboxes}>{choices.map(field => <label key={field}><input type="checkbox" name="fields" value={field} defaultChecked={initial.includes(field)} />{field}</label>)}</div></fieldset>;
}
function MetadataFields({ form, lab, state, onState }: { form: SistuForm; lab: SistuLab; state: string; onState: (state: string) => void }) {
  const a = form.asset, d = form.document;
  return <>
    <div className={styles.formGrid}>{form.type === "asset" ? <>
      <label className={styles.spanAll}>Nama alat<input name="name" defaultValue={a?.name} required maxLength={240} /></label>
      <label>Pabrikan<input name="manufacturer" defaultValue={a?.manufacturer} maxLength={240} /></label><label>Model<input name="model" defaultValue={a?.model} maxLength={240} /></label>
      <label>Nomor seri<input name="serial" defaultValue={a?.serial} maxLength={240} /></label><label>Lokasi / ruang<input name="location" defaultValue={a?.location} maxLength={240} /></label>
      <label>Kondisi yang tercatat<select name="condition" defaultValue={a?.condition || ""}><option value="">Belum diketahui</option>{Object.entries(conditionLabels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
    </> : <><label className={styles.spanAll}>Judul dokumen<input name="title" defaultValue={d?.title} maxLength={240} required /></label><label>Kode dokumen<input name="code" defaultValue={d?.code} maxLength={120} /></label><label>Jenis dokumen<select name="kind" defaultValue={d?.kind || "RECORD"}>{Object.entries(documentKinds).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label></>}
      <label>Status rekaman<select name="state" value={state} onChange={e => onState(e.target.value)}>{Object.entries(stateLabels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
      <div className={styles.spanAll}><Fields lab={lab} initial={a?.fields ?? d?.fields ?? []} /></div>
    </div>
    {form.type === "asset" && <details open={!!a?.range || !!a?.assetCode}><summary>Spesifikasi dan kode alat</summary><div className={styles.formGrid}><label>Kode alat<input name="assetCode" defaultValue={a?.assetCode} maxLength={64} placeholder="Dibuat otomatis jika kosong" /></label><label>Kategori<input name="category" defaultValue={a?.category} maxLength={128} /></label><label>Rentang pengukuran<input name="range" defaultValue={a?.range} maxLength={240} /></label><label>Satuan<input name="unit" defaultValue={a?.unit} maxLength={64} /></label></div></details>}
    <div className={styles.formGrid} style={{ marginTop: 18 }}>{form.type === "asset" && <label className={styles.spanAll}>Referensi sumber<input name="source" defaultValue={a?.source} maxLength={2000} required={state === "RECORDED"} placeholder="Dokumen, tabel/baris, atau tautan sumber" /></label>}<label className={styles.spanAll}>{state === "ARCHIVED" ? "Catatan dan alasan pengarsipan" : "Catatan"}<textarea name="notes" defaultValue={a?.notes ?? d?.notes} maxLength={4000} required={state === "ARCHIVED"} /></label></div>
    <p className={styles.note}>“Dicatat” adalah status rekaman. Kelayakan, kompetensi dan pengesahan teknis tetap mengikuti buktinya. Pengarsipan mempertahankan riwayat.</p>
  </>;
}
function EvidenceFields() {
  return <><h3>Berkas dan versi dokumen</h3><div className={styles.formGrid}><label className={styles.spanAll}>Unggah berkas<input type="file" name="file" accept=".pdf,.png,.jpg,.jpeg,.doc,.docx,.xls,.xlsx" onChange={event => { const file=event.target.files?.[0],title=event.currentTarget.form?.elements.namedItem("title"); if(file && title instanceof HTMLInputElement && !title.value) title.value=file.name.replace(/\.[^.]+$/,"").slice(0,240); }} /><span className={styles.note}>Berkas tersimpan di aplikasi. PDF, gambar, Word atau Excel · maksimal 8 MB.</span></label><label>Label versi / edisi<input name="versionLabel" maxLength={120} placeholder="Jika tercantum pada dokumen" /></label><label className={styles.spanAll}>Keterangan sumber / bagian yang digunakan<input name="source" required maxLength={2000} defaultValue="Pencatatan langsung di Satu SNSU" placeholder="Nama dokumen, versi, bagian atau halaman" /></label></div><details className={styles.source}><summary>Tautan eksternal tambahan (opsional)</summary><label>Tautan HTTPS<input name="sourceUrl" type="url" maxLength={2000} placeholder="Alamat dokumen pada sumber eksternal" /></label></details><p className={styles.note}>Untuk memperbarui berkas, simpan versi baru. Berkas dan riwayat sebelumnya tetap tersedia.</p><DatePart label="Tanggal dokumen" name="issued" /></>;
}

export default function SistuEditor({ form, lab, documents, onClose, onSaved }: Props) {
  const dialog = useRef<HTMLDialogElement>(null);
  const titleID = useId();
  const [requestID] = useState(() => crypto.randomUUID());
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [existing, setExisting] = useState("");
  const [state, setState] = useState<string>(form.asset?.state || form.document?.state || "DRAFT");
  const title = form.type === "asset" ? form.asset ? "Edit rekaman alat" : "Tambah alat" : form.type === "calibration" ? "Catat kalibrasi" : form.type === "version" ? "Tambah versi dokumen" : form.type === "link" ? "Tautkan dokumen" : form.document ? "Edit identitas dokumen" : "Tambah dokumen";
  const submitLabel = form.type === "link" ? "Tautkan dokumen" : form.type === "version" ? "Simpan versi baru" : form.type === "calibration" ? "Simpan catatan kalibrasi" : "Simpan rekaman";
  useEffect(() => { const el = dialog.current; const overflow = document.body.style.overflow; document.body.style.overflow = "hidden"; el?.showModal(); return () => { el?.close(); document.body.style.overflow = overflow; }; }, []);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); if (busy) return;
    const data = new FormData(event.currentTarget); setBusy(true); setError(""); setExisting("");
    try {
      const common = { laboratoryId: lab.id, revision: form.asset?.revision ?? form.document?.revision ?? 0, requestId: requestID };
      let path = "/api/sistu/"; let method = "POST"; let payload: Record<string, unknown> = { ...common };
      if (form.type === "asset") {
        path += "assets" + (form.asset ? "/" + form.asset.id : ""); method = form.asset ? "PUT" : "POST";
        for (const field of ["assetCode", "name", "manufacturer", "model", "serial", "category", "range", "unit", "location", "condition", "state", "source", "notes"]) payload[field] = str(data, field);
        payload.fields = data.getAll("fields").map(String);
      } else if (form.type === "calibration") {
        path += "assets/" + form.asset!.id + "/calibrations";
        for (const field of ["function", "calibratedAt", "dueAt", "dueText", "certificate", "provider", "result", "source", "notes"]) payload[field] = str(data, field);
        payload.calibratedYear = number(data, "calibratedYear"); payload.dueYear = number(data, "dueYear");
      } else if (form.type === "link") { path += "assets/" + form.asset!.id + "/documents"; payload.documentId = str(data, "documentId"); }
      else {
        const version = form.type === "version";
        path += "documents" + (form.document ? "/" + form.document.id + (version ? "/versions" : "") : "");
        method = form.document && !version ? "PUT" : "POST";
        payload = { ...payload, title: version ? form.document!.title : str(data, "title"), code: version ? form.document!.code : str(data, "code"), kind: version ? form.document!.kind : str(data, "kind"), state: version ? "DRAFT" : str(data, "state"), notes: str(data, "notes"), fields: version ? form.document!.fields : data.getAll("fields").map(String) };
        if (!form.document || version) {
          for (const field of ["versionLabel", "issuedAt", "sourceUrl", "source"]) payload[field] = str(data, field);
          payload.issuedYear = number(data, "issuedYear"); if (form.assetId) payload.assetId = form.assetId;
          const file = data.get("file"); if (file instanceof File && file.size > 0) {
            if (file.size > 8 * 1024 * 1024) throw new Error("Berkas paling banyak 8 MB. Gunakan tautan sumber untuk berkas yang lebih besar.");
            payload.fileName = file.name;
            payload.content = await new Promise<string>((resolve, reject) => { const reader = new FileReader(); reader.onload = () => resolve(String(reader.result).split(",")[1]); reader.onerror = () => reject(new Error("Berkas belum dapat dibaca.")); reader.readAsDataURL(file); });
          }
        }
      }
      const response = await apiFetch(path, { method, credentials: "same-origin", cache: "no-store", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify(payload) });
      const result = await response.json(); if (!response.ok) { if (result.existingId) setExisting(result.existingId); throw new Error(result.error || "Perubahan belum dapat disimpan."); }
      onSaved(result.id);
    } catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Perubahan belum dapat disimpan."); }
    finally { setBusy(false); }
  }
  return createPortal(<dialog ref={dialog} className={styles.dialog} aria-labelledby={titleID} onCancel={e => { if (busy) e.preventDefault(); else onClose(); }}><header className={styles.dialogHeading}><h2 id={titleID}>{title}</h2><button type="button" disabled={busy} onClick={onClose} aria-label="Tutup formulir">Tutup</button></header><form className={styles.form} onSubmit={submit}>
    {form.type === "asset" || form.type === "document" ? <MetadataFields form={form} lab={lab} state={state} onState={setState} /> : null}
    {form.type === "document" && !form.document && <EvidenceFields />}
    {form.type === "version" && <><p>{form.document?.title}</p><p className={styles.sourceNote}>Bukti lama dipertahankan. Versi baru dimulai sebagai draf untuk ditinjau.</p><EvidenceFields /><div className={styles.formGrid} style={{ marginTop: 18 }}><label className={styles.spanAll}>Catatan versi<textarea name="notes" maxLength={4000} /></label></div></>}
    {form.type === "calibration" && <><p>{form.asset?.name} · {form.asset?.serial || form.asset?.assetCode}</p><div className={styles.formGrid}><label className={styles.spanAll}>Fungsi / parameter yang dikalibrasi<input name="function" maxLength={240} placeholder="Misalnya barometer; kosong jika seluruh alat" /></label></div><DatePart label="Kalibrasi" name="calibrated" /><h3>Jadwal berikutnya</h3><DatePart label="Jadwal" name="due" /><div className={styles.formGrid} style={{ marginTop: 18 }}><label className={styles.spanAll}>Keterangan jadwal sumber<input name="dueText" maxLength={240} placeholder="Misalnya tanda –, CNR, atau keterangan pada sumber" /></label><label>Nomor sertifikat<input name="certificate" maxLength={240} /></label><label>Penyedia<input name="provider" maxLength={240} /></label><label className={styles.spanAll}>Hasil yang dilaporkan<textarea name="result" maxLength={4000} /></label><label className={styles.spanAll}>Referensi sumber<input name="source" maxLength={2000} required placeholder="Sertifikat atau rekaman kalibrasi terkait" /></label><label className={styles.spanAll}>Catatan<textarea name="notes" maxLength={4000} /></label></div><p className={styles.note}>Isi tanggal/tahun kalibrasi atau nomor sertifikat yang diketahui. Tanggal, interval dan hasil tidak dihitung otomatis.</p></>}
    {form.type === "link" && <><p>Pilih bukti dari katalog laboratorium yang sama. Berkas tidak diunggah ulang.</p><div className={styles.formGrid}><SistuDocumentPicker label="Dokumen" documents={documents.filter(d => d.laboratoryId === lab.id && d.state !== "ARCHIVED" && !form.linked?.includes(d.id))} required /></div></>}
    {error && <p className={styles.error} role="alert">{error}{existing && <><br /><a href={(form.type === "asset" ? "/sistu/equipment?asset=" : "/sistu/documents?document=") + encodeURIComponent(existing) + "&lab=" + encodeURIComponent(lab.id)}>Buka rekaman yang sudah ada →</a></>}</p>}
    <div className={styles.formFooter}><button type="button" className={styles.button} disabled={busy} onClick={onClose}>Batal</button><button className={styles.primary} disabled={busy}>{busy ? "Menyimpan…" : submitLabel}</button></div>
  </form></dialog>, document.body);
}

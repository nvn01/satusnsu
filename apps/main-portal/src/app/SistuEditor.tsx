"use client";

import { useId, useMemo, useState, type FormEvent } from "react";
import { apiFetch } from "../lib/portal-api";
import { conditionLabels, documentKinds, massaFields, stateLabels, type LabAsset, type LabDocument, type SistuLab } from "../lib/sistu";
import styles from "./sistu.module.css";
import SistuDocumentPicker from "./SistuDocumentPicker";
import SistuDocumentUpload, { SistuDatePart as DatePart } from "./SistuDocumentUpload";
import { sistuDocumentEvidence, type DocumentChoice } from "../lib/sistu-documents";
import { calibrationTypes } from "../lib/sistu-calibration-workflow";
import SistuModal from "./SistuModal";
import { RequiredField, SistuFormSection, useSistuFormGuard } from "./SistuFormSection";

export type SistuForm = { type: "asset" | "document" | "calibration" | "version" | "link"; asset?: LabAsset; document?: LabDocument; assetId?: string; linked?: string[] };
type Props = {
  form: SistuForm;
  lab: SistuLab;
  documents?: DocumentChoice[];
  documentError?: string;
  retryDocuments: () => void;
  onClose: () => void;
  onSaved: (id: string) => void;
};
const str = (data: FormData, name: string) => String(data.get(name) || "").trim();
const number = (data: FormData, name: string) => Number(str(data, name)) || 0;
const submitLabels: Record<SistuForm["type"], string> = {
  asset: "Simpan rekaman",
  document: "Simpan rekaman",
  calibration: "Simpan catatan kalibrasi",
  version: "Simpan versi baru",
  link: "Tautkan dokumen",
};

function formTitle(form: SistuForm) {
  if (form.type === "asset") return form.asset ? "Edit rekaman alat" : "Tambah alat";
  if (form.type === "document") return form.document ? "Edit identitas dokumen" : "Tambah dokumen";
  return { calibration: "Catat kalibrasi", version: "Tambah versi dokumen", link: "Tautkan dokumen" }[form.type];
}

function Fields({ lab, initial = [] }: { lab: SistuLab; initial?: string[] }) {
  const choices = [...new Set([...(lab.code === "SNSU-MASSA" ? massaFields : [lab.name.replace(/^Laboratorium SNSU /, "")]), ...initial])];
  return <fieldset className={styles.fields}><legend>Lingkup penggunaan</legend><div className={styles.checkboxes}>{choices.map(field => <label key={field}><input type="checkbox" name="fields" value={field} defaultChecked={initial.includes(field)} />{field}</label>)}</div></fieldset>;
}
function MetadataFields({ form, lab, state, onState }: { form: SistuForm; lab: SistuLab; state: string; onState: (state: string) => void }) {
  const a = form.asset, d = form.document;
  return <><SistuFormSection title={form.type === "asset" ? "Identitas alat" : "Identitas dokumen"}>
    <div className={styles.formGrid}>{form.type === "asset" ? <>
      <label className={styles.spanAll}><span>Nama alat<RequiredField /></span><input name="name" defaultValue={a?.name} required maxLength={240} /></label>
      <label>Pabrikan<input name="manufacturer" defaultValue={a?.manufacturer} maxLength={240} /></label><label>Model<input name="model" defaultValue={a?.model} maxLength={240} /></label>
      <label>Nomor seri<input name="serial" defaultValue={a?.serial} maxLength={240} /></label><label>Lokasi / ruang<input name="location" defaultValue={a?.location} maxLength={240} /></label>
      <label>Kondisi yang tercatat<select name="condition" defaultValue={a?.condition || ""}><option value="">Belum diketahui</option>{Object.entries(conditionLabels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
    </> : <><label className={styles.spanAll}>Judul dokumen<input name="title" defaultValue={d?.title} maxLength={240} required /></label><label>Kode dokumen<input name="code" defaultValue={d?.code} maxLength={120} /></label><label>Jenis dokumen<select name="kind" defaultValue={d?.kind || "RECORD"}>{Object.entries(documentKinds).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label></>}
      <label>Status rekaman<select name="state" value={state} onChange={e => onState(e.target.value)}>{Object.entries(stateLabels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
      <div className={styles.spanAll}><Fields lab={lab} initial={a?.fields ?? d?.fields ?? []} /></div>
    </div></SistuFormSection>
    {form.type === "asset" && <details open={!!a?.range || !!a?.assetCode}><summary>Spesifikasi dan kode alat</summary><div className={styles.formGrid}><label>Kode alat<input name="assetCode" defaultValue={a?.assetCode} maxLength={64} placeholder="Dibuat otomatis jika kosong" /></label><label>Kategori<input name="category" defaultValue={a?.category} maxLength={128} /></label><label>Rentang pengukuran<input name="range" defaultValue={a?.range} maxLength={240} /></label><label>Satuan<input name="unit" defaultValue={a?.unit} maxLength={64} /></label></div></details>}
    <SistuFormSection title="Sumber dan catatan"><div className={styles.formGrid}>{form.type === "asset" && <label className={styles.spanAll}>Referensi sumber<input name="source" defaultValue={a?.source} maxLength={2000} required={state === "RECORDED"} placeholder="Dokumen, tabel/baris, atau tautan sumber" /></label>}<label className={styles.spanAll}>{state === "ARCHIVED" ? "Catatan dan alasan pengarsipan" : "Catatan"}<textarea name="notes" defaultValue={a?.notes ?? d?.notes} maxLength={4000} required={state === "ARCHIVED"} rows={2} /></label></div><p className={styles.note}>“Dicatat” adalah status rekaman, bukan pengesahan teknis. Pengarsipan tetap menyimpan riwayat.</p></SistuFormSection>
  </>;
}

export default function SistuEditor({ form, lab, documents, documentError, retryDocuments, onClose, onSaved }: Props) {
  const linkOptions = useMemo(() => {
    if (form.type !== "link" || !documents) return;
    const linked = new Set(form.linked);
    return documents.filter(d => d.laboratoryId === lab.id && d.state !== "ARCHIVED" && !linked.has(d.id));
  }, [documents, form.type, form.linked, lab.id]);
  const waitingForChoices = form.type === "link" && !linkOptions;
  const massaPilot = lab.code === "SNSU-MASSA";
  const { markChanged, requestClose } = useSistuFormGuard(onClose);
  const functionsID = useId();
  const sourceHintID = useId();
  const knownFunctions = [...new Set((form.asset?.schedules || []).map(record => record.function || "").filter(name => name.trim()))];
  const [requestID] = useState(() => crypto.randomUUID());
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [existing, setExisting] = useState("");
  const [state, setState] = useState<string>(form.asset?.state || form.document?.state || "DRAFT");
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); if (busy || waitingForChoices) return;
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
        if (massaPilot) payload.calibrationType = str(data, "calibrationType") || "UNKNOWN";
        payload.calibratedYear = number(data, "calibratedYear"); payload.dueYear = number(data, "dueYear");
      } else if (form.type === "link") { path += "assets/" + form.asset!.id + "/documents"; payload.documentId = str(data, "documentId"); }
      else {
        const version = form.type === "version";
        path += "documents" + (form.document ? "/" + form.document.id + (version ? "/versions" : "") : "");
        method = form.document && !version ? "PUT" : "POST";
        payload = { ...payload, title: version ? form.document!.title : str(data, "title"), code: version ? form.document!.code : str(data, "code"), kind: version ? form.document!.kind : str(data, "kind"), state: version ? "DRAFT" : str(data, "state"), notes: str(data, "notes"), fields: version ? form.document!.fields : data.getAll("fields").map(String) };
        if (!form.document || version) {
          payload = { ...payload, ...await sistuDocumentEvidence(data) }; if (form.assetId) payload.assetId = form.assetId;
        }
      }
      const response = await apiFetch(path, { method, credentials: "same-origin", cache: "no-store", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify(payload) });
      const result = await response.json(); if (!response.ok) { if (result.existingId) setExisting(result.existingId); throw new Error(result.error || "Perubahan belum dapat disimpan."); }
      onSaved(result.id);
    } catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Perubahan belum dapat disimpan."); }
    finally { setBusy(false); }
  }
  return <SistuModal title={formTitle(form)} busy={busy} onClose={requestClose} className={styles.editorDialog}><form className={`${styles.form} ${styles.editorForm}`} data-editor-kind={form.type} onSubmit={submit} onChangeCapture={markChanged}>
    <div className={styles.editorFields} data-editor-scroll><fieldset className={styles.editorControls} disabled={busy} aria-label={formTitle(form)}>
    {form.type === "asset" || form.type === "document" ? <MetadataFields form={form} lab={lab} state={state} onState={setState} /> : null}
    {form.type === "document" && !form.document && <SistuDocumentUpload />}
    {form.type === "version" && <><p>{form.document?.title}</p><p className={styles.sourceNote}>Bukti lama dipertahankan. Versi baru dimulai sebagai draf untuk ditinjau.</p><SistuDocumentUpload /><div className={styles.formGrid} style={{ marginTop: 18 }}><label className={styles.spanAll}>Catatan versi<textarea name="notes" maxLength={4000} /></label></div></>}
    {form.type === "calibration" && <>
      <p className={styles.formContext}><strong>{form.asset?.name}</strong> <span>{form.asset?.serial ? "SN " + form.asset.serial : form.asset?.assetCode}</span></p>
      <SistuFormSection title="Kegiatan kalibrasi"><div className={styles.formGrid}>
        {massaPilot && <label>Jenis pelaksanaan kalibrasi<select name="calibrationType" defaultValue="UNKNOWN">{Object.entries(calibrationTypes).map(([value, label]) => <option key={value} value={value}>{label}</option>)}</select></label>}
        <label className={styles.spanAll}>Fungsi / parameter yang dikalibrasi<input name="function" list={functionsID} maxLength={240} placeholder="Pilih atau ketik fungsi" /></label>
        <datalist id={functionsID}>{knownFunctions.map(name => <option key={name} value={name} />)}</datalist>
      </div></SistuFormSection>
      <SistuFormSection title="Tanggal kalibrasi"><DatePart label="Kalibrasi" name="calibrated" /></SistuFormSection>
      <SistuFormSection title="Jadwal berikutnya" description="Isi sesuai jadwal yang diketahui; sistem tidak menentukan interval.">
      <DatePart label="Jadwal" name="due" />
      <div className={styles.formGrid} style={{ marginTop: 12 }}>
        <label className={styles.spanAll}>Keterangan jadwal sumber<input name="dueText" maxLength={240} placeholder="Misalnya tanda –, CNR, atau keterangan pada sumber" /></label>
      </div></SistuFormSection><SistuFormSection title="Sertifikat dan hasil"><div className={styles.formGrid}>
        <label>Nomor sertifikat<input name="certificate" maxLength={240} /></label>
        <label>Penyedia<input name="provider" maxLength={240} /></label>
        <label className={styles.spanAll}>Hasil yang dilaporkan<textarea name="result" maxLength={4000} /></label>
        <label className={styles.spanAll}><span>Referensi bukti<RequiredField /></span><input name="source" maxLength={2000} required aria-label="Referensi bukti" aria-describedby={sourceHintID} placeholder="Nomor sertifikat, dokumen, atau rekaman kalibrasi" /><small id={sourceHintID}>{massaPilot ? "Referensi SPARTA dapat dicantumkan bila tersedia." : "Sertakan sumber catatan kalibrasi ini."}</small></label>
        <label className={styles.spanAll}>Catatan<textarea name="notes" maxLength={4000} /></label>
      </div></SistuFormSection>
      <p className={styles.note}>{massaPilot ? "Referensi dicatat sebagai teks sumber. Isi tanggal/tahun atau nomor sertifikat yang diketahui; jadwal dan hasil tidak dihitung otomatis." : "Isi tanggal/tahun kalibrasi atau nomor sertifikat yang diketahui. Tanggal, interval dan hasil tidak dihitung otomatis."}</p>
    </>}
    {form.type === "link" && <>
      <p>Pilih bukti dari katalog laboratorium yang sama. Berkas tidak diunggah ulang.</p>
      {documentError ? <p className={styles.error} role="alert">{documentError} <button className={styles.quiet} type="button" onClick={retryDocuments}>Coba lagi</button></p>
        : !linkOptions ? <p role="status">Memuat pilihan dokumen…</p>
        : <div className={styles.formGrid}><SistuDocumentPicker label="Dokumen" documents={linkOptions} required /></div>}
    </>}
    </fieldset></div>
    <div className={styles.editorFooter} data-editor-footer>
      {error && <p className={styles.error} role="alert">{error}{existing && <><br /><a href={(form.type === "asset" ? "/sistu/equipment?asset=" : "/sistu/documents?document=") + encodeURIComponent(existing) + "&lab=" + encodeURIComponent(lab.id)}>Buka rekaman yang sudah ada →</a></>}</p>}
      <div className={styles.formFooter}><button type="button" className={styles.button} disabled={busy} onClick={requestClose}>Batal</button><button className={styles.primary} disabled={busy || waitingForChoices}>{busy ? "Menyimpan…" : submitLabels[form.type]}</button></div>
    </div>
  </form></SistuModal>;
}

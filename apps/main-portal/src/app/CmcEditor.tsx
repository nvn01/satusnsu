"use client";
import { useEffect, useRef, useState, type FormEvent } from "react";
import { apiFetch } from "../lib/portal-api";
import { cmcCurrent, cmcStatuses, type CmcLab, type CmcRecord } from "../lib/cmc-tracking";
import styles from "./cmc-insights.module.css";

export default function CmcEditor({ record, laboratories, onCancel, onSaved, onConflict }: {
  record?: CmcRecord; laboratories: CmcLab[]; onCancel: () => void;
  onSaved: (id: string) => void; onConflict: (id: string) => void;
}) {
  const [saving, setSaving] = useState(false), [error, setError] = useState(""), [conflict, setConflict] = useState("");
  const requestId = useRef<string | null>(null), heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => { heading.current?.focus(); }, []);
  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); if (saving) return;
    const values = new FormData(event.currentTarget), get = (key: string) => String(values.get(key) ?? "");
    requestId.current ??= crypto.randomUUID();
    const payload = { requestId: requestId.current, expectedRevision: record?.revision ?? 0,
      laboratoryId: record ? "" : get("laboratoryId"), title: record ? "" : get("title"), identifier: get("identifier"),
      localReference: record ? "" : get("localReference"), submissionKind: record ? "" : get("submissionKind"),
      submissionYear: record ? 0 : Number(get("submissionYear")), submittedAt: record ? "" : get("submittedAt"),
      status: get("status"), statusText: cmcStatuses[get("status")], setsCurrent: !record || values.has("setsCurrent"),
      occurredAt: get("occurredAt"), observedAsOf: get("observedAsOf"), sourceReference: get("sourceReference"), notes: get("notes") };
    setSaving(true); setError(""); setConflict("");
    try {
      const response = await apiFetch(record ? "/api/cmc/" + record.id + "/events" : "/api/cmc", {
        method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "cmc" }, body: JSON.stringify(payload) });
      const body = await response.json();
      if (!response.ok) { setConflict(body.existingId ?? (response.status === 409 ? record?.id ?? "" : "")); throw new Error(body.error ?? "Pembaruan belum tersimpan."); }
      requestId.current = null; onSaved(body.id);
    } catch (cause) { setError(cause instanceof Error ? cause.message : "Pembaruan belum dapat disimpan. Coba lagi dengan isian yang sama."); }
    finally { setSaving(false); }
  }
  return <section className={styles.editor} aria-label="Pencatatan CMC">
    <div className={styles.listHeading}><h2 ref={heading} tabIndex={-1}>{record ? "Perbarui status CMC" : "Catat pengajuan / versi baru"}</h2><button type="button" onClick={onCancel} disabled={saving}>Batal</button></div>
    <p className={styles.note}>{record ? "Tambahkan status dan bukti ke catatan ini. Tahun pengajuan asal tetap dipertahankan." : "Untuk pengajuan yang berlanjut, cari dan buka catatan lama terlebih dahulu. Versi ID resmi yang berbeda dicatat tersendiri."}</p>
    <form onSubmit={save} onChange={() => { requestId.current = null; setError(""); setConflict(""); }}>
      <fieldset disabled={saving}><legend>{record ? "Status dan bukti pembaruan" : "Identitas pengajuan dan bukti awal"}</legend><div className={styles.fields}>
        {!record && <><label>Laboratorium<select name="laboratoryId" required>{laboratories.filter(lab => lab.canEdit).map(lab => <option key={lab.id} value={lab.id}>{lab.name}</option>)}</select></label>
          <label>Judul CMC<input name="title" required maxLength={2000} /></label>
          <label>Tahun pengajuan pada bukti<input name="submissionYear" type="number" required min={1950} max={2100} defaultValue={new Date().getFullYear()} /></label>
          <label>Tanggal pengajuan lengkap, bila diketahui<input name="submittedAt" type="date" /></label>
          <label>Jenis pengajuan<select name="submissionKind" defaultValue="UNKNOWN"><option value="UNKNOWN">Belum dijelaskan sumber</option><option value="NEW">CMC baru</option><option value="REVISION">Revisi / versi lanjutan</option></select></label>
          <label>Nomor referensi pengajuan lokal<input name="localReference" maxLength={256} /><small>Wajib jika ID resmi belum tersedia.</small></label></>}
        <label>ID CMC resmi lengkap, jika tersedia<input name="identifier" defaultValue={record?.identifier ?? ""} readOnly={!!record?.identifier} maxLength={128} placeholder="APMP-M-ID-00000…-1" /><small>{record?.identifier ? "ID yang sudah terhubung dipertahankan." : "Sertakan akhiran versi pada ID."}</small></label>
        <label>Status pada bukti<select name="status" required defaultValue={record ? cmcCurrent(record)?.status ?? "UNKNOWN" : ""}><option value="" disabled>Pilih status</option>{Object.entries(cmcStatuses).map(([value,label]) => <option key={value} value={value}>{label}</option>)}</select></label>
        <label>Tanggal perubahan status, bila diketahui<input name="occurredAt" type="date" /></label><label>Status teramati pada sumber per, bila diketahui<input name="observedAsOf" type="date" /></label>
        <label className={styles.full}>Referensi bukti<input name="sourceReference" required maxLength={2000} placeholder="Nomor dokumen, email, atau URL sumber" /></label><label className={styles.full}>Catatan pembaruan<textarea name="notes" rows={3} maxLength={4000} /></label>
      </div>{record && <label className={styles.check}><input type="checkbox" name="setsCurrent" defaultChecked /> Jadikan status terakhir. Lepaskan centang untuk menambahkan bukti lampau.</label>}
      <p className={styles.note}>Nama pencatat dan waktu penyimpanan dicatat otomatis. Status PIC ditandai sebagai dilaporkan sampai buktinya diverifikasi.</p><button type="submit">{saving ? "Menyimpan…" : record ? "Simpan pembaruan" : "Simpan pengajuan"}</button></fieldset>
    </form>
    {error && <div role="alert"><p>{error}</p>{conflict && <button type="button" onClick={() => onConflict(conflict)}>Buka catatan yang sudah ada / muat ulang</button>}</div>}
  </section>;
}

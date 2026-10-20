"use client";

import { useEffect, useRef, useState, type FormEvent } from "react";
import { apiFetch } from "../lib/portal-api";
import { cooperationKinds, cooperationPeople, cooperationScopes, cooperationStatuses, newCooperationData, type CooperationData, type CooperationKind, type CooperationProof, type CooperationRecord, type CooperationScope } from "../lib/cooperation";
import { usePortalAccount } from "./PortalAccount";
import styles from "./cooperation.module.css";

type StoredFile = { id: string; name: string; checksum: string };
type Props = { record: CooperationRecord | null; kind: CooperationKind; records: CooperationRecord[]; initialScope: string; onClose: () => void; onSaved: () => void };
const requestHeaders = { "Content-Type": "application/json", "X-SatuSNSU-Request": "cooperation" };
async function responseBody(response: Response) {
  const body = await response.json();
  if (!response.ok) throw new Error(body.error ?? "Rekaman belum dapat disimpan");
  return body;
}

export default function CooperationEditor({ record, kind: initialKind, records, initialScope, onClose, onSaved }: Props) {
  const { user } = usePortalAccount();
  const kind = record?.kind ?? initialKind;
  const scopes: CooperationScope[] = user?.role === "cooperation_mrb" ? ["SNSU_MRB"] : user?.role === "cooperation_tk" ? ["SNSU_TK"] : ["SNSU_MRB", "SNSU_TK", "SNSU"];
  const [scope, setScope] = useState<CooperationScope>(record?.scope ?? (scopes.includes(initialScope as CooperationScope) ? initialScope as CooperationScope : kind === "REPRESENTATION" && scopes.includes("SNSU") ? "SNSU" : scopes[0]));
  const [data, setData] = useState<CooperationData>(record?.current.data ?? newCooperationData(kind));
  const [parentId, setParentId] = useState(record?.current.parentId ?? "");
  const [proofs, setProofs] = useState<CooperationProof[]>(record?.current.proofs ?? []);
  const [files, setFiles] = useState<StoredFile[]>([]);
  const [fileId, setFileId] = useState("");
  const [reference, setReference] = useState("");
  const [reason, setReason] = useState("");
  const [busy, setBusy] = useState(false), [uploading, setUploading] = useState(false), [error, setError] = useState("");
  const dialogRef = useRef<HTMLDialogElement>(null), requestId = useRef("");
  const people = cooperationPeople(records, scope);
  const parents = records.filter(r => r.scope === scope && r.kind !== "ACTIVITY" && r.current.data.state !== "ARCHIVED");

  useEffect(() => { const dialog = dialogRef.current; dialog?.showModal(); return () => dialog?.close(); }, []);
  useEffect(() => {
    const controller = new AbortController();
    const query = new URLSearchParams({ directorate: scope === "SNSU_MRB" ? "mrb" : scope === "SNSU_TK" ? "tk" : "snsu" });
    apiFetch("/api/cooperation/files?" + query, { cache: "no-store", signal: controller.signal })
      .then(responseBody).then(body => { if (!controller.signal.aborted) setFiles(body.items); })
      .catch(cause => { if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : "Berkas belum dapat dimuat"); });
    return () => controller.abort();
  }, [scope]);

  function update<K extends keyof CooperationData>(key: K, value: CooperationData[K]) { requestId.current = ""; setData(d => ({ ...d, [key]: value })); }
  function changeScope(value: CooperationScope) {
    requestId.current = ""; setScope(value); setFiles([]); setProofs([]); setFileId(""); setReference(""); setParentId("");
    setData(d => ({ ...d, subjectId: "", person: "" }));
  }
  function addProof() {
    const file = files.find(f => f.id === fileId);
    if (!file || !reference.trim()) { setError("Pilih berkas dan isi rujukan halaman atau sel."); return; }
    if (proofs.some(p => p.id === file.id)) { setError("Berkas ini sudah ditautkan. Gabungkan rujukannya pada satu isian."); return; }
    requestId.current = ""; setProofs(p => [...p, { ...file, reference: reference.trim() }]); setFileId(""); setReference(""); setError("");
  }
  async function upload(file: File | undefined) {
    if (!file) return;
    if (file.size > 8 * 1024 * 1024) { setError("Ukuran berkas maksimal 8 MiB."); return; }
    setUploading(true); setError("");
    try {
      const content = await new Promise<string>((resolve, reject) => { const reader = new FileReader(); reader.onload = () => resolve(String(reader.result).split(",")[1]); reader.onerror = () => reject(new Error("Berkas belum dapat dibaca")); reader.readAsDataURL(file); });
      const body = await responseBody(await apiFetch("/api/cooperation/files", { method: "POST", headers: requestHeaders, body: JSON.stringify({ scope, name: file.name, content }) }));
      setFiles(items => items.some(f => f.id === body.id) ? items : [...items, { id: body.id, name: body.name, checksum: body.checksum }]);
      setFileId(body.id);
    } catch (cause) { setError(cause instanceof Error ? cause.message : "Unggahan belum berhasil"); }
    finally { setUploading(false); }
  }
  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy || uploading) return;
    if (fileId || reference) { setError("Tautkan bukti yang dipilih terlebih dahulu, atau kosongkan pilihan dan rujukannya."); return; }
    setBusy(true); setError("");
    if (!requestId.current) requestId.current = crypto.randomUUID();
    try {
      await responseBody(await apiFetch(record ? `/api/cooperation/records/${record.id}/versions` : "/api/cooperation/records", {
        method: "POST", headers: requestHeaders,
        body: JSON.stringify({ requestId: requestId.current, revision: record?.revision ?? 0, kind, scope, parentId, data: { ...data, title: kind === "REPRESENTATION" ? `${data.person} · ${data.organization} ${data.committee}` : data.title }, proofs, reason, sourceKey: record?.sourceKey ?? "" }),
      }));
      onSaved();
    } catch (cause) { setError(cause instanceof Error ? cause.message : "Penyimpanan belum berhasil"); }
    finally { setBusy(false); }
  }
  const locked = busy || uploading;
  return <dialog ref={dialogRef} className={styles.dialog} onCancel={event => { if (locked) event.preventDefault(); else onClose(); }} aria-labelledby="cooperation-editor-title">
    <div className={styles.dialogHead}><div><p className={styles.subtle}>{record ? `Revisi ${record.revision + 1}` : "Rekaman baru"}</p><h2 id="cooperation-editor-title">{record ? "Edit" : "Tambah"} {cooperationKinds[kind].toLowerCase()}</h2></div><button type="button" disabled={locked} aria-label="Tutup formulir" onClick={onClose}>×</button></div>
    <form onSubmit={save}>
      <fieldset disabled={locked} className={styles.fieldset}>
        <div className={styles.form}>
          <label>Cakupan<select value={scope} disabled={!!record} onChange={e => changeScope(e.target.value as CooperationScope)}>{scopes.map(value => <option key={value} value={value}>{cooperationScopes[value]}</option>)}</select></label>
          <label>Pencatatan<select value={data.state} onChange={e => update("state", e.target.value)}><option value="DRAFT">Draf</option><option value="RECORDED">Dicatat</option>{record ? <option value="ARCHIVED">Diarsipkan</option> : null}</select></label>
          {kind !== "REPRESENTATION" ? <label className={styles.full}>Judul<input required maxLength={1000} value={data.title} onChange={e => update("title", e.target.value)} /></label> : <>
            <label className={styles.full}>Orang<select value={data.subjectId} onChange={e => { const person = people.find(p => p.id === e.target.value); requestId.current = ""; setData(d => ({ ...d, subjectId: person?.id ?? "", person: person?.name ?? "" })); }}><option value="">+ Catat orang baru</option>{people.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}</select></label>
            {!data.subjectId ? <label className={styles.full}>Nama sesuai sumber<input required maxLength={300} value={data.person} onChange={e => update("person", e.target.value)} /></label> : null}
            <label>Organisasi<input required maxLength={200} value={data.organization} onChange={e => update("organization", e.target.value)} placeholder="Contoh: APMP" /></label>
            <label>Komite / peran<input required maxLength={200} value={data.committee} onChange={e => update("committee", e.target.value)} placeholder="Contoh: TCM atau HOD" /></label>
          </>}
          {kind === "AGREEMENT" ? <>
            <label>Mitra<input required maxLength={600} value={data.partner} onChange={e => update("partner", e.target.value)} /></label>
            <label>Jenis kerja sama<select value={data.area} onChange={e => update("area", e.target.value)}><option value="NATIONAL">Nasional</option><option value="INTERNATIONAL">Internasional</option></select></label>
            <label>Nomor SNSU<input maxLength={200} value={data.number} onChange={e => update("number", e.target.value)} /></label>
            <label>Nomor mitra<input maxLength={200} value={data.partnerNumber} onChange={e => update("partnerNumber", e.target.value)} /></label>
          </> : null}
          {kind === "ACTIVITY" ? <>
            <label className={styles.full}>Terkait perjanjian / representasi<select value={parentId} onChange={e => { requestId.current = ""; setParentId(e.target.value); }}><option value="">Belum ditautkan</option>{parents.map(p => <option key={p.id} value={p.id}>{p.current.data.title}</option>)}</select></label>
            <label>PIC kegiatan<input maxLength={300} value={data.pic} onChange={e => update("pic", e.target.value)} /></label>
            <label>Mitra / penyelenggara<input maxLength={600} value={data.partner} onChange={e => update("partner", e.target.value)} /></label>
          </> : null}
          <label>Tahap<select value={data.status} onChange={e => update("status", e.target.value)}>{cooperationStatuses[kind].map(s => <option key={s.value} value={s.value}>{s.label}</option>)}</select></label>
          <label>Tahun sumber<input type="number" min={1900} max={2100} value={data.year || ""} onChange={e => update("year", e.target.value ? Number(e.target.value) : 0)} placeholder="Kosongkan bila belum diketahui" /></label>
          <label>{kind === "AGREEMENT" ? "Tanggal tanda tangan / awal" : "Tanggal mulai"}<input type="date" value={data.startsOn} onChange={e => update("startsOn", e.target.value)} /></label>
          <label>Tanggal akhir / selesai<input type="date" value={data.endsOn} onChange={e => update("endsOn", e.target.value)} /></label>
          {kind === "AGREEMENT" ? <label>Jangka sejak tanggal awal (bulan)<input type="number" min={0} max={1200} value={data.termMonths || ""} onChange={e => update("termMonths", e.target.value ? Number(e.target.value) : 0)} /></label> : null}
          {kind === "REPRESENTATION" ? <label>Tanggal konfirmasi aktif<input type="date" value={data.confirmedOn} onChange={e => update("confirmedOn", e.target.value)} /></label> : null}
          {kind === "ACTIVITY" ? <label className={styles.full}>Hasil kegiatan<textarea maxLength={4000} value={data.result} onChange={e => update("result", e.target.value)} /></label> : null}
          <label className={styles.full}>Sumber<input required maxLength={2000} value={data.source} onChange={e => update("source", e.target.value)} placeholder="Nama berkas, surat atau sumber pencatatan" /></label>
          <label className={styles.full}>Catatan<textarea maxLength={4000} value={data.notes} onChange={e => update("notes", e.target.value)} /></label>
        </div>
        <section className={styles.evidence}><h3>Bukti</h3><p className={styles.subtle}>Tautkan dokumen yang sudah ada atau unggah sekali. Isi halaman atau sel rujukan. PDF, Excel, Word atau gambar; maksimal 8 MiB.</p>
          {proofs.map(p => <div className={styles.proof} key={p.id}><span>{p.name} · {p.reference}</span><button type="button" onClick={() => { requestId.current = ""; setProofs(items => items.filter(item => item.id !== p.id)); }}>Lepas tautan</button></div>)}
          <div className={styles.form}>
            <label className={styles.full}>Berkas tersimpan<select value={fileId} onChange={e => setFileId(e.target.value)}><option value="">Pilih berkas</option>{files.map(f => <option value={f.id} key={f.id}>{f.name}</option>)}</select></label>
            <label className={styles.full}>Atau unggah berkas<input type="file" accept=".pdf,.xlsx,.docx,.png,.jpg,.jpeg" onChange={e => { void upload(e.target.files?.[0]); e.target.value = ""; }} /></label>
            <label className={styles.full}>Rujukan halaman / sel<input maxLength={2000} value={reference} onChange={e => setReference(e.target.value)} placeholder="Contoh: halaman 1, 5 dan 8; SNSU-BSN!C2" /></label>
          </div><div className={styles.actions}><button type="button" onClick={addProof} disabled={proofs.length >= 15}>Tautkan bukti</button></div>
        </section>
        <label>Alasan pencatatan / perubahan<textarea required maxLength={4000} value={reason} onChange={e => { requestId.current = ""; setReason(e.target.value); }} /></label>
      </fieldset>
      {error ? <p role="alert" className={styles.error}>{error}</p> : null}
      {uploading ? <p role="status" className={styles.note}>Mengunggah bukti…</p> : null}
      <div className={styles.actions}><button type="button" disabled={locked} onClick={onClose}>Batal</button><button type="submit" className={styles.primary} disabled={locked}>{busy ? "Menyimpan…" : record ? "Simpan versi" : "Simpan rekaman"}</button></div>
    </form>
  </dialog>;
}

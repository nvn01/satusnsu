"use client";

import { useState, type FormEvent } from "react";
import { Plus, Save, Trash2 } from "lucide-react";
import { akipMutation } from "../lib/akip-api";
import { akipSafeLink, akipScopeLabel, type AkipAccess, type AkipData, type AkipEvidence, type AkipFilters, type AkipKind, type AkipRecord } from "../lib/akip";
import { AkipPanel, useAkipRequestIdentity } from "./AkipShared";
import styles from "./akip.module.css";

const inputNumber = (value?: number | null) => value === null || value === undefined ? "" : String(value);
const numeric = (value: string): number | null => {
  if (!value.trim()) return null;
  const parsed = Number(value);
  if (!Number.isFinite(parsed)) throw new Error("Nilai numerik belum valid.");
  return parsed;
};

export default function AkipEditor({ record, access, kinds, filters, initialKind = "INDICATOR", onClose, onSaved }: {
  record: AkipRecord | null; access: AkipAccess; kinds: AkipKind[]; filters: AkipFilters; initialKind?: string; onClose: () => void; onSaved: (id: string) => void;
}) {
  const source = record?.data;
  const [kind, setKind] = useState(record?.kind || initialKind), [scope, setScope] = useState(record?.scope || filters.scope || access.scopes[0] || ""), [year, setYear] = useState(record?.year || filters.year), [period, setPeriod] = useState(record?.period || filters.period);
  const [title, setTitle] = useState(source?.title || record?.title || ""), [code, setCode] = useState(source?.code || ""), [unit, setUnit] = useState(source?.unit || "");
  const [mode, setMode] = useState(source?.textValue || source?.targetText || source?.reportedTextValue ? "text" : "numeric");
  const [target, setTarget] = useState(inputNumber(source?.target)), [value, setValue] = useState(inputNumber(source?.value)), [targetText, setTargetText] = useState(source?.targetText || ""), [textValue, setTextValue] = useState(source?.textValue || "");
  const [numerator, setNumerator] = useState(inputNumber(source?.numerator)), [denominator, setDenominator] = useState(inputNumber(source?.denominator)), [baseline, setBaseline] = useState(inputNumber(source?.baseline)), [baselineYear, setBaselineYear] = useState(inputNumber(source?.baselineYear));
  const [definition, setDefinition] = useState(source?.definition || ""), [definitionConfirmed, setDefinitionConfirmed] = useState(source?.definitionConfirmed || false), [basis, setBasis] = useState(source?.basis || "");
  const [sourceReference, setSourceReference] = useState(source?.sourceReference || ""), [sourceCutoff, setSourceCutoff] = useState(source?.sourceCutoff || ""), [notes, setNotes] = useState(source?.notes || "");
  const [roCode, setRoCode] = useState(source?.roCode || ""), [componentCode, setComponentCode] = useState(source?.componentCode || ""), [planned, setPlanned] = useState(inputNumber(source?.planned)), [realized, setRealized] = useState(inputNumber(source?.realized));
  const [laboratory, setLaboratory] = useState(source?.laboratory || ""), [status, setStatus] = useState(source?.status || ""), [startDate, setStartDate] = useState(source?.startDate || ""), [endDate, setEndDate] = useState(source?.endDate || "");
  const [evidence, setEvidence] = useState<AkipEvidence[]>(source?.evidence || []), [busy, setBusy] = useState(false), [error, setError] = useState("");
  const requestIdentity = useAkipRequestIdentity();
  const indicator = kind === "INDICATOR", ro = kind.startsWith("RO_");
  function updateEvidence(index: number, key: keyof AkipEvidence, next: string) { setEvidence(rows => rows.map((row, i) => i === index ? { ...row, [key]: next } : row)); }
  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); if (busy || !access.canEdit) return;
    setError(""); setBusy(true);
    try {
      if (period && !period.startsWith(String(year) + "-")) throw new Error("Periode harus berada pada tahun pelaporan yang dipilih.");
      if (evidence.some(item => item.url && !akipSafeLink(item.url))) throw new Error("Tautan bukti harus berupa alamat HTTPS yang valid.");
      const data: AkipData = { ...source, title: title.trim(), code: code.trim(), unit: unit.trim(), sourceReference: sourceReference.trim(), sourceCutoff, notes: notes.trim(), evidence };
      if (indicator) Object.assign(data, { target: mode === "numeric" ? numeric(target) : null, targetText: mode === "text" ? targetText.trim() : "", value: mode === "numeric" ? numeric(value) : null, textValue: mode === "text" ? textValue.trim() : "", numerator: numeric(numerator), denominator: numeric(denominator), baseline: numeric(baseline), baselineYear: numeric(baselineYear), definition: definition.trim(), definitionConfirmed, basis: basis.trim() });
      else Object.assign(data, { roCode: roCode.trim(), componentCode: componentCode.trim(), planned: numeric(planned), realized: numeric(realized), laboratory: laboratory.trim(), status: status.trim(), startDate, endDate });
      const path = record ? `/api/akip/records/${record.id}/versions` : "/api/akip/records";
      const payload = { revision: record?.revision || 0, kind, scope, year, period, ...(record?.sourceKey ? { sourceKey: record.sourceKey } : {}), data };
      const result = await akipMutation<{ id: string }>(path, { ...payload, requestId: requestIdentity(path, payload) });
      onSaved(result.id);
    } catch (cause) { if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Rekaman belum dapat disimpan."); }
    finally { setBusy(false); }
  }
  return <AkipPanel title={record ? "Koreksi rekaman AKIP" : "Tambah rekaman AKIP"} subtitle={record ? "Penyimpanan menambah versi dan mempertahankan bukti sebelumnya." : "Rekaman baru disimpan sebagai draf."} onClose={onClose}>
    {error && <p className={styles.error} role="alert">{error}</p>}
    <form onSubmit={save} aria-busy={busy}>
      <div className={styles.form}>
        <label>Jenis rekaman<select value={kind} disabled={!!record || busy} onChange={event => setKind(event.target.value)} required>{kinds.map(item => <option value={item.code} key={item.code}>{item.label}</option>)}</select></label>
        <label>Cakupan<select value={scope} disabled={!!record || busy} required onChange={event => setScope(event.target.value)}>{access.scopes.map(item => <option value={item} key={item}>{akipScopeLabel(item)}</option>)}</select></label>
        <label>Tahun pelaporan<input type="number" value={year} min={2000} max={2100} required disabled={!!record || busy} onChange={event => setYear(Number(event.target.value))} /></label>
        <label>Periode laporan<input type="month" value={period} min={`${year}-01`} max={`${year}-12`} disabled={!!record || busy} onChange={event => setPeriod(event.target.value)} /><small className={styles.subtle}>Kosong untuk rekaman tahunan.</small></label>
        <label className={styles.full}>{indicator ? "Indikator" : "Judul rekaman"}<textarea value={title} required maxLength={2000} disabled={busy} onChange={event => setTitle(event.target.value)} /></label>
        <label>Kode<input value={code} maxLength={160} disabled={busy} onChange={event => setCode(event.target.value)} placeholder={indicator ? "Kode indikator pada sumber" : "Kode rekaman bila ada"} /></label>
        <label>Satuan<input value={unit} maxLength={100} disabled={busy} onChange={event => { setUnit(event.target.value); setDefinitionConfirmed(false); }} placeholder="%, sertifikat, rupiah, nilai…" /></label>
        {indicator ? <>
          <label className={styles.full}>Bentuk nilai<select value={mode} disabled={busy} onChange={event => { setMode(event.target.value); setDefinitionConfirmed(false); }}><option value="numeric">Angka</option><option value="text">Kategori / tingkat</option></select></label>
          {mode === "numeric" ? <><label>Target<input type="number" step="any" value={target} disabled={busy} onChange={event => setTarget(event.target.value)} /></label><label>Nilai yang telah divalidasi<input type="number" step="any" value={value} disabled={busy} onChange={event => setValue(event.target.value)} /><small className={styles.subtle}>Isi dari pemeriksaan sumber; nilai terlapor tidak disalin otomatis.</small></label></> : <><label>Target kategori<input value={targetText} maxLength={1000} disabled={busy} onChange={event => setTargetText(event.target.value)} placeholder="Contoh: Level 4 Terkelola dan Terukur" /></label><label>Hasil kategori yang divalidasi<input value={textValue} maxLength={1000} disabled={busy} onChange={event => setTextValue(event.target.value)} /></label></>}
          <label>Pembilang<input type="number" step="any" value={numerator} disabled={busy} onChange={event => setNumerator(event.target.value)} /></label><label>Penyebut<input type="number" step="any" value={denominator} disabled={busy} onChange={event => setDenominator(event.target.value)} /></label>
          <label>Baseline<input type="number" step="any" value={baseline} disabled={busy} onChange={event => setBaseline(event.target.value)} /></label><label>Tahun baseline<input type="number" min={1900} max={2100} value={baselineYear} disabled={busy} onChange={event => setBaselineYear(event.target.value)} /></label>
          <label className={styles.full}>Definisi indikator<textarea value={definition} maxLength={10000} disabled={busy} onChange={event => { setDefinition(event.target.value); setDefinitionConfirmed(false); }} /></label>
          <label className={styles.full}>Dasar perhitungan<textarea value={basis} maxLength={10000} disabled={busy} onChange={event => { setBasis(event.target.value); setDefinitionConfirmed(false); }} placeholder="Pembentuk nilai, denominator, jenis layanan dan periode yang digunakan" /></label>
          <label className={`${styles.full} ${styles.checkLabel}`}><input type="checkbox" checked={definitionConfirmed} disabled={busy} onChange={event => setDefinitionConfirmed(event.target.checked)} />Definisi, satuan, dan dasar perhitungan telah dikonfirmasi terhadap sumber yang berlaku.</label>
        </> : <>
          {ro && <><label>Kode RO<input value={roCode} maxLength={160} disabled={busy} onChange={event => setRoCode(event.target.value)} /></label><label>Kode komponen<input value={componentCode} maxLength={160} disabled={busy} onChange={event => setComponentCode(event.target.value)} /></label></>}
          <label>Rencana<input type="number" step="any" value={planned} disabled={busy} onChange={event => setPlanned(event.target.value)} /></label><label>Realisasi<input type="number" step="any" value={realized} disabled={busy} onChange={event => setRealized(event.target.value)} /></label>
          <label>Laboratorium<input value={laboratory} maxLength={200} disabled={busy} onChange={event => setLaboratory(event.target.value)} /></label><label>Status pada sumber<input value={status} maxLength={250} disabled={busy} onChange={event => setStatus(event.target.value)} /></label>
          <label>Tanggal mulai<input type="date" value={startDate} disabled={busy} onChange={event => setStartDate(event.target.value)} /></label><label>Tanggal akhir<input type="date" value={endDate} disabled={busy} onChange={event => setEndDate(event.target.value)} /></label>
        </>}
        <label className={styles.full}>Referensi sumber<textarea value={sourceReference} required maxLength={10000} disabled={busy} onChange={event => setSourceReference(event.target.value)} placeholder="Dokumen, versi, sheet/sel atau halaman yang menjadi dasar rekaman" /></label>
        <label>Cakupan sumber sampai<input type="date" value={sourceCutoff} disabled={busy} onChange={event => setSourceCutoff(event.target.value)} /><small className={styles.subtle}>Tanggal cakupan data, bukan tanggal unggah.</small></label>
        <label className={styles.full}>Catatan<textarea value={notes} maxLength={10000} disabled={busy} onChange={event => setNotes(event.target.value)} /></label>
      </div>
      <div className={styles.sectionHead}><h3>Bukti pendukung</h3><button type="button" disabled={busy || evidence.length >= 30} onClick={() => setEvidence(rows => [...rows, { label: "", reference: "", url: "" }])}><Plus size={14} aria-hidden="true" />Tambah bukti</button></div>
      {!evidence.length && <p className={styles.subtle}>Tautkan bukti bila tersedia; kelengkapan tetap diperiksa sebelum publikasi.</p>}
      {evidence.map((item, index) => <div key={index} className={styles.evidenceEntry}><label>Nama bukti<input value={item.label} maxLength={500} required disabled={busy} onChange={event => updateEvidence(index, "label", event.target.value)} /></label><label>Tautan HTTPS<input type="url" value={item.url || ""} maxLength={2000} disabled={busy} onChange={event => updateEvidence(index, "url", event.target.value)} /></label><label className={styles.full}>Referensi versi / halaman / sel<input value={item.reference} maxLength={2000} required disabled={busy} onChange={event => updateEvidence(index, "reference", event.target.value)} /></label><button type="button" disabled={busy} onClick={() => setEvidence(rows => rows.filter((_, i) => i !== index))}><Trash2 size={14} aria-hidden="true" />Hapus tautan</button></div>)}
      <div className={styles.panelFooter}><button type="button" onClick={onClose} disabled={busy}>Batal</button><button className={styles.primary} type="submit" disabled={busy || !access.canEdit}><Save size={15} aria-hidden="true" />{busy ? "Menyimpan…" : record ? "Simpan versi baru" : "Simpan draf"}</button></div>
    </form>
  </AkipPanel>;
}

"use client";

import { useState } from "react";
import { RequiredField } from "./SistuFormSection";
import styles from "./sistu.module.css";

export function SistuDatePart({ label, name, required = true }: { label: string; name: string; required?: boolean }) {
  const [precision, setPrecision] = useState("unknown");
  const yearLabel = label === "Kalibrasi" ? "Tahun kalibrasi" : label === "Jadwal" ? "Tahun jadwal berikutnya" : "Tahun dokumen";
  const precisionLabel = label === "Kalibrasi" ? "Tanggal kalibrasi yang diketahui" : label === "Jadwal" ? "Jadwal berikutnya yang diketahui" : label + " yang diketahui";
  return <div className={styles.formGrid} role="group" aria-label={precisionLabel}>
    <label>{precisionLabel}
      <select value={precision} onChange={event => setPrecision(event.target.value)}>
        <option value="unknown">Belum diketahui / tidak dicantumkan</option>
        <option value="date">Tanggal lengkap</option><option value="year">Tahun saja</option>
      </select>
    </label>
    {precision === "date" ? <label><span>{label}{required && <RequiredField />}</span><input aria-label={label} type="date" name={name + "At"} min="1900-01-01" max="2200-12-31" required={required} /></label> :
      precision === "year" ? <label><span>{yearLabel}{required && <RequiredField />}</span><input aria-label={yearLabel} type="number" inputMode="numeric" name={name + "Year"} min="1900" max="2200" required={required} placeholder="2026" /></label> : null}
  </div>;
}

export default function SistuDocumentUpload({ prefix = "", required = true }: { prefix?: string; required?: boolean }) {
  return <><h3 tabIndex={-1} data-form-section="Berkas dan versi">Berkas dan versi dokumen</h3><div className={styles.formGrid}>
    <label className={styles.spanAll}>Unggah berkas<input aria-label="Unggah berkas" type="file" name={prefix + "file"} accept=".pdf,.png,.jpg,.jpeg,.doc,.docx,.xls,.xlsx" onChange={event => {
      const file = event.target.files?.[0], title = event.currentTarget.form?.elements.namedItem(prefix + "title");
      if (file && title instanceof HTMLInputElement && !title.value) title.value = file.name.replace(/\.[^.]+$/, "").slice(0, 240);
    }} /><span className={styles.note}>Berkas tersimpan di aplikasi. PDF, gambar, Word atau Excel · maksimal 8 MB.</span></label>
    <label>Label versi / edisi<input name={prefix + "versionLabel"} maxLength={120} placeholder="Jika tercantum pada dokumen" /></label>
    <label className={styles.spanAll}><span>Keterangan sumber / bagian yang digunakan{required && <RequiredField />}</span><input aria-label="Keterangan sumber / bagian yang digunakan" name={prefix + "source"} required={required} maxLength={2000} defaultValue="Pencatatan langsung di Satu SNSU" placeholder="Nama dokumen, versi, bagian atau halaman" /></label>
  </div><details className={styles.source}><summary>Tautan eksternal tambahan (opsional)</summary><label>Tautan HTTPS<input name={prefix + "sourceUrl"} type="url" maxLength={2000} placeholder="Alamat dokumen pada sumber eksternal" /></label></details>
    <p className={styles.note}>Untuk memperbarui berkas, simpan versi baru. Berkas dan riwayat sebelumnya tetap tersedia.</p><SistuDatePart label="Tanggal dokumen" name={prefix + "issued"} required={required} />
  </>;
}

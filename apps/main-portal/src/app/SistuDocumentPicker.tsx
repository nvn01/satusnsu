"use client";
import { useId, useState } from "react";
import type { LabDocument } from "../lib/sistu";
import styles from "./sistu.module.css";

export default function SistuDocumentPicker({ documents, initialValue = "", label = "Bukti yang sudah tersimpan", required = false }: { documents: LabDocument[]; initialValue?: string; label?: string; required?: boolean }) {
  const id = useId(), [query, setQuery] = useState(""), [selected, setSelected] = useState(initialValue);
  const terms = query.trim().toLocaleLowerCase().split(/\s+/).filter(Boolean);
  const available = documents.filter(d => (d.state !== "ARCHIVED" || d.id === selected) && (d.id === selected || terms.every(t => [d.title, d.code, d.latest?.source ?? ""].join(" ").toLocaleLowerCase().includes(t))));
  const chosen = documents.find(d => d.id === selected);
  const repeated = new Set(documents.filter(d => documents.some(other => other.id !== d.id && other.title === d.title)).map(d => d.title));
  return <div className={styles.documentPicker}><label htmlFor={id}>{label}</label>{documents.length > 12 && <input type="search" aria-label="Cari bukti" value={query} onChange={e => setQuery(e.target.value)} placeholder="Cari judul, kode, tahun atau folder sumber" maxLength={200} />}<select id={id} name="documentId" value={selected} required={required} onChange={e => setSelected(e.target.value)}><option value="">Belum ditautkan</option>{available.map(d => { const context = d.latest?.source.split("/").slice(0, -1).slice(-2).join(" / "); return <option key={d.id} value={d.id}>{d.title}{repeated.has(d.title) && context ? " · " + context : ""}</option>; })}</select><small className={styles.note}>{chosen?.latest?.source || `${available.length} dokumen dalam pilihan. Bukti baru ditambahkan melalui menu Dokumen.`}</small></div>;
}

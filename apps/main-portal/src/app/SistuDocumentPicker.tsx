"use client";
import { useId, useState } from "react";
import { ExternalLink, FileCheck2, Search } from "lucide-react";
import Link from "./PortalRouting";
import type { LabDocument } from "../lib/sistu";
import styles from "./sistu.module.css";

function documentContext(document: LabDocument) {
  const source = document.latest?.source || "";
  const sourcePath = source.match(/(?:^|;\s*)sumber:\s*([^;]+)/i)?.[1] || source.split(";")[0];
  return [document.code, document.latest?.issuedYear || document.latest?.issuedAt?.slice(0, 4), sourcePath.split("/").slice(0, -1).slice(-2).join(" / ")].filter(Boolean).join(" / ");
}

export default function SistuDocumentPicker({ documents, initialValue = "", label = "Bukti yang sudah tersimpan", required = false }: { documents: LabDocument[]; initialValue?: string; label?: string; required?: boolean }) {
  const id = useId(), [query, setQuery] = useState(""), [selected, setSelected] = useState(initialValue);
  const terms = query.trim().toLocaleLowerCase().split(/\s+/).filter(Boolean);
  const matches = documents.filter(d => d.state !== "ARCHIVED" && terms.every(t => [d.title, d.code, d.latest?.source ?? ""].join(" ").toLocaleLowerCase().includes(t)));
  const available = documents.filter(d => (d.state !== "ARCHIVED" || d.id === selected) && (d.id === selected || terms.every(t => [d.title, d.code, d.latest?.source ?? ""].join(" ").toLocaleLowerCase().includes(t))));
  const chosen = documents.find(d => d.id === selected);
  const repeated = new Set(documents.filter(d => documents.some(other => other.id !== d.id && other.title === d.title)).map(d => d.title));
  return <div className={styles.documentPicker}>
    <label htmlFor={id}>{label}{required && <small className={styles.requiredHint} aria-hidden="true">Wajib</small>}</label>
    {documents.length > 12 && <div className={styles.pickerSearch}><Search size={16} aria-hidden="true" /><input type="search" aria-label="Cari bukti" value={query} onChange={e => setQuery(e.target.value)} placeholder="Cari judul, kode, atau sumber dokumen" maxLength={200} /></div>}
    <select id={id} name="documentId" value={selected} required={required} onChange={e => setSelected(e.target.value)}>
      <option value="">Belum ditautkan</option>{available.map(d => {
        const context = documentContext(d);
        const ambiguous = documents.some(other => other.id !== d.id && other.title === d.title && documentContext(other) === context);
        return <option key={d.id} value={d.id}>{d.title}{repeated.has(d.title) ? " · " + (ambiguous || !context ? "#" + d.id.slice(-6) : context) : ""}</option>;
      })}
    </select>
    {query && <small className={styles.pickerFeedback} role="status">{matches.length ? `${matches.length} dokumen sesuai pencarian.` : `Tidak ada dokumen yang cocok.${chosen ? " Dokumen yang sedang dipilih tetap terpilih." : " Coba kata lain atau tambahkan bukti melalui Dokumen."}`}</small>}
    {chosen ? <>
      <span className={styles.pickerSelection}><FileCheck2 size={15} aria-hidden="true" />Dokumen terpilih{chosen.latest?.issuedYear ? `, tahun ${chosen.latest.issuedYear}` : chosen.latest?.issuedAt ? `, ${chosen.latest.issuedAt.slice(0, 4)}` : ""}</span>
      <Link className={styles.selectedEvidenceLink} href={"/sistu/documents?" + new URLSearchParams({ lab: chosen.laboratoryId, document: chosen.id, ...(chosen.latest?.id ? { version: chosen.latest.id } : {}) })} target="_blank" rel="noopener noreferrer">Buka dokumen terpilih<ExternalLink size={13} aria-hidden="true" /></Link>
      <details className={styles.evidenceSource}><summary>Lihat asal dokumen</summary><p>{chosen.latest?.source || "Sumber belum tercatat"}</p></details>
    </> : !query && <small className={styles.note}>{available.length} dokumen tersedia. Bukti baru ditambahkan melalui menu Dokumen.</small>}
  </div>;
}

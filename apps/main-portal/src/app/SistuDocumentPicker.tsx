"use client";
import { useId, useMemo, useState } from "react";
import { ExternalLink, FileCheck2, Search } from "lucide-react";
import Link from "./PortalRouting";
import { filterDocumentOptions, indexDocumentOptions, type DocumentChoice } from "../lib/sistu-documents";
import styles from "./sistu.module.css";

export default function SistuDocumentPicker({ documents, initialValue = "", label = "Bukti yang sudah tersimpan", required = false }: { documents: DocumentChoice[]; initialValue?: string; label?: string; required?: boolean }) {
  const id = useId(), [query, setQuery] = useState(""), [selected, setSelected] = useState(initialValue);
  const options = useMemo(() => indexDocumentOptions(documents), [documents]);
  const { matches, available } = filterDocumentOptions(options, query, selected);
  const chosen = documents.find(document => document.id === selected);
  return <div className={styles.documentPicker}>
    <label htmlFor={id}>{label}{required && <small className={styles.requiredHint} aria-hidden="true">Wajib</small>}</label>
    {documents.length > 12 && <div className={styles.pickerSearch}><Search size={16} aria-hidden="true" /><input type="search" aria-label="Cari bukti" value={query} onChange={e => setQuery(e.target.value)} placeholder="Judul, kode, atau sumber" maxLength={200} /></div>}
    <select id={id} name="documentId" value={selected} required={required} onChange={e => setSelected(e.target.value)}>
      <option value="">Belum ditautkan</option>{available.map(({ document, label }) => <option key={document.id} value={document.id}>{label}</option>)}
    </select>
    {query && <small className={styles.pickerFeedback} role="status">{matches ? `${matches} dokumen sesuai pencarian.` : `Tidak ada dokumen yang cocok.${chosen ? " Dokumen yang sedang dipilih tetap terpilih." : " Coba kata lain atau tambahkan bukti melalui Dokumen."}`}</small>}
    {chosen ? <>
      <span className={styles.pickerSelection}><FileCheck2 size={15} aria-hidden="true" />Dokumen terpilih{chosen.latest?.issuedYear ? `, tahun ${chosen.latest.issuedYear}` : chosen.latest?.issuedAt ? `, ${chosen.latest.issuedAt.slice(0, 4)}` : ""}</span>
      <Link className={styles.selectedEvidenceLink} href={"/sistu/documents?" + new URLSearchParams({ lab: chosen.laboratoryId, document: chosen.id, ...(chosen.latest?.id ? { version: chosen.latest.id } : {}) })} target="_blank" rel="noopener noreferrer">Buka dokumen terpilih<ExternalLink size={13} aria-hidden="true" /></Link>
      <details className={styles.evidenceSource}><summary>Lihat asal dokumen</summary><p>{chosen.latest?.source || "Sumber belum tercatat"}</p></details>
    </> : !query && <small className={styles.note}>{available.length} dokumen tersedia. Bukti baru ditambahkan melalui menu Dokumen.</small>}
  </div>;
}

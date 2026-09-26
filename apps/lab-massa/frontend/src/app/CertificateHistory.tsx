"use client";

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import styles from "./certificate-history.module.css";

type Year = { year: number; total: number; external: number; internal: number; interlab: number };
type RecordRow = { certificate: string; order: string; owner: string; authorized: string; relation: string };
type Records = { total: number; pageSize: number; records: RecordRow[] };
const fmt = (n: number) => n.toLocaleString("id-ID");
const relationNames: Record<string, string> = { E: "Eksternal", IL: "Internal lab", AL: "Antarlab" };

export default function CertificateHistory() {
  const [years, setYears] = useState<Year[] | null>(null);
  const [selected, setSelected] = useState<number | null>(null);
  const [records, setRecords] = useState<Records | null>(null);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  useEffect(() => {
    fetch("/api/certificates/history", { cache: "no-store" })
      .then(async response => { if (!response.ok) throw new Error(); setYears((await response.json()).years); })
      .catch(() => setYears([]));
  }, []);
  useEffect(() => {
    if (selected === null) return;
    const controller = new AbortController();
    const timer = window.setTimeout(() => {
      const query = new URLSearchParams({ year: String(selected), page: String(page), q: search.trim() });
      fetch(`/api/certificates/records?${query}`, { cache: "no-store", signal: controller.signal })
        .then(async response => { if (!response.ok) throw new Error(); setRecords(await response.json()); })
        .catch(cause => { if (cause.name !== "AbortError") setRecords(null); });
    }, 200);
    return () => { window.clearTimeout(timer); controller.abort(); };
  }, [selected, page, search]);
  useEffect(() => {
    if (selected === null) return;
    const onKey = (event: KeyboardEvent) => { if (event.key === "Escape") setSelected(null); };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => { document.removeEventListener("keydown", onKey); document.body.style.overflow = ""; };
  }, [selected]);
  if (!years) return <p className={styles.message}>Memuat riwayat sertifikat Massa…</p>;
  if (!years.length) return <p className={styles.message}>Riwayat sertifikat Massa belum tersedia.</p>;
  const max = Math.max(...years.map(item => item.total), 1);
  const total = years.reduce((n, item) => n + item.total, 0);
  const known = years.reduce((n, item) => n + item.external + item.internal + item.interlab, 0);
  function open(year: number) { setSelected(year); setRecords(null); setPage(1); setSearch(""); }
  return <section className={styles.section}><div className={styles.header}><div><span>RIWAYAT LABORATORIUM MASSA</span><h2>Sertifikat 2020–2026</h2><p>Jumlah berdasarkan tanggal pengesahan. Setiap nomor sertifikat dihitung sekali.</p></div><strong>{fmt(total)}<small> sertifikat</small></strong></div>
    <div className={styles.bars}>{years.map(item => <button type="button" key={item.year} onClick={() => open(item.year)} aria-label={`Lihat sertifikat Massa tahun ${item.year}`}><b>{fmt(item.total)}</b><i><em style={{ height: `${item.total / max * 100}%` }} /></i><span>{item.year}</span></button>)}</div>
    <p className={styles.note}>Jenis pelanggan tercatat pada {fmt(known)} sertifikat. Riwayat 2020–Juli 2026 digabung dengan ekspor September 2026; nomor yang sama tidak dijumlahkan ulang.</p>
    {selected !== null && createPortal(<div className={styles.overlay} role="dialog" aria-modal="true" aria-label={`Sertifikat Massa ${selected}`}><header><div><small>LABORATORIUM MASSA</small><h2>Sertifikat tahun {selected}</h2></div><button type="button" onClick={() => setSelected(null)} aria-label="Tutup">×</button></header><div className={styles.body}><div className={styles.toolbar}><strong>{records ? `${fmt(records.total)} sertifikat` : "Memuat daftar…"}</strong><input aria-label="Cari sertifikat, order, atau pemilik" placeholder="Cari sertifikat, order, atau pemilik" value={search} onChange={event => { setSearch(event.target.value); setPage(1); setRecords(null); }}/></div><div className={styles.table}><table><thead><tr><th>No. sertifikat</th><th>No. order</th><th>Nama pemilik</th><th>Jenis pelanggan</th><th>Disahkan</th></tr></thead><tbody>{records?.records.map(row => <tr key={row.certificate}><td><strong>{row.certificate}</strong></td><td>{row.order}</td><td>{row.owner || "–"}</td><td>{relationNames[row.relation] ?? "–"}</td><td>{row.authorized}</td></tr>)}</tbody></table>{records?.records.length === 0 && <p className={styles.message}>Tidak ada data yang cocok.</p>}</div><footer><span>Halaman {page}</span><button type="button" disabled={page === 1} onClick={() => { setPage(page - 1); setRecords(null); }}>Sebelumnya</button><button type="button" disabled={!records || page * records.pageSize >= records.total} onClick={() => { setPage(page + 1); setRecords(null); }}>Berikutnya</button></footer></div></div>, document.body)}
  </section>;
}

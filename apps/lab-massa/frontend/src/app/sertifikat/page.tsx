"use client";

import Image from "next/image";
import Link from "next/link";
import { useEffect, useState } from "react";
import styles from "./sertifikat.module.css";

type User = { displayName: string; jobTitle: string };
type Year = { year: number; total: number };
type Certificate = {
  certificate: string; order: string; owner: string; relation: string;
  authorized: string; registration: string; ownerCity: string;
  requestingLab: string; calibrationLab: string; receivedUpk: string; source: string;
};
type Records = { total: number; page: number; pageSize: number; records: Certificate[] };

const number = (value: number) => value.toLocaleString("id-ID");
const relationNames: Record<string, string> = {
  E: "Eksternal", IL: "Internal laboratorium", AL: "Antarlaboratorium",
};
const sourceNames: Record<string, string> = {
  SPARTA: "Ekspor SPARTA", SPARTA_API: "API SPARTA", WORKBOOK: "Berkas rekap",
};
const sourceName = (source: string) => sourceNames[source] ?? (source || "Belum dicatat");
const shown = (value: string) => value || "—";
const date = (value: string) => value ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" }).format(new Date(`${value}T00:00:00`)) : "—";

export default function CertificatesPage() {
  const [user, setUser] = useState<User | null>(null);
  const [years, setYears] = useState<Year[] | null>(null);
  const [year, setYear] = useState<number | null>(null);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const [data, setData] = useState<Records | null>(null);
  const [selected, setSelected] = useState<Certificate | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    Promise.all([
      fetch("/api/auth/me", { cache: "no-store", signal: controller.signal }),
      fetch("/api/certificates/history", { cache: "no-store", signal: controller.signal }),
    ]).then(async ([auth, history]) => {
      if (auth.status === 401 || history.status === 401) { window.location.replace("/login"); return; }
      if (!auth.ok || !history.ok) throw new Error("Daftar sertifikat belum dapat dimuat.");
      const account = await auth.json() as User;
      const available = (await history.json() as { years: Year[] }).years;
      setUser(account);
      setYears(available);
      const requested = Number(new URLSearchParams(window.location.search).get("tahun"));
      setYear(available.some(item => item.year === requested) ? requested : available.at(-1)?.year ?? null);
    }).catch(cause => {
      if (cause.name !== "AbortError") setError("Daftar sertifikat belum dapat dimuat. Muat ulang halaman.");
    });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    const timer = window.setTimeout(() => { setPage(1); setQuery(search.trim()); }, 300);
    return () => window.clearTimeout(timer);
  }, [search]);

  useEffect(() => {
    if (year === null || !user) return;
    const controller = new AbortController();
    const params = new URLSearchParams({ year: String(year), page: String(page), q: query });
    fetch(`/api/certificates/records?${params}`, { cache: "no-store", signal: controller.signal })
      .then(async response => {
        if (response.status === 401) { window.location.replace("/login"); return; }
        if (!response.ok) throw new Error("Daftar sertifikat belum dapat dimuat.");
        setData(await response.json());
        setError("");
      }).catch(cause => { if (cause.name !== "AbortError") setError("Daftar sertifikat belum dapat dimuat. Coba lagi."); });
    return () => controller.abort();
  }, [year, page, query, user]);

  useEffect(() => {
    if (!selected) return;
    const close = (event: KeyboardEvent) => { if (event.key === "Escape") setSelected(null); };
    document.addEventListener("keydown", close);
    return () => document.removeEventListener("keydown", close);
  }, [selected]);

  const overall = years?.reduce((sum, item) => sum + item.total, 0) ?? 0;
  const selectedYear = years?.find(item => item.year === year);

  return <main className={styles.page}>
    <header className={styles.topbar}>
      <div className={styles.brand}><Image src="/snsu-si-logo.png" alt="Logo SI" width={46} height={46} priority /><div><strong>Laboratorium SNSU Massa</strong><span>Satu SNSU</span></div></div>
      <div className={styles.topRight}><span>{user?.displayName ?? "Data laboratorium"}</span><Link href="/">← Kembali ke dasbor</Link></div>
    </header>
    <div className={styles.content}>
      <div className={styles.pageHead}>
        <div><span>DATA LABORATORIUM</span><h1>Sertifikat kalibrasi</h1><p>Daftar sertifikat Laboratorium Massa berdasarkan nomor sertifikat unik. Pilih tahun untuk meninjau datanya.</p></div>
        <div className={styles.total}><strong>{number(overall)}</strong><span>sertifikat {years?.[0]?.year ?? "—"}–{years?.at(-1)?.year ?? "—"}</span></div>
      </div>
      <section className={styles.panel} aria-label="Daftar sertifikat">
        <div className={styles.panelHead}><div><span>DAFTAR SERTIFIKAT</span><h2>{year === null ? "Memuat data…" : `Tahun ${year}`}</h2><p>{selectedYear ? `${number(selectedYear.total)} sertifikat pada tahun ini` : "Data dari berbagai berkas ditampilkan dalam satu daftar."}</p></div><span className={styles.sourceNote}>Asal data tercatat pada rincian tiap sertifikat</span></div>
        <div className={styles.toolbar}>
          <label><span>Tahun pengesahan</span><select value={year ?? ""} disabled={!years?.length} onChange={event => { setYear(Number(event.target.value)); setPage(1); setData(null); }}><option value="" disabled>Pilih tahun</option>{years?.map(item => <option value={item.year} key={item.year}>{item.year} · {number(item.total)} sertifikat</option>)}</select></label>
          <label className={styles.search}><span>Cari sertifikat</span><input type="search" value={search} onChange={event => { setSearch(event.target.value); setData(null); }} placeholder="Nomor sertifikat, order, atau pemilik" /></label>
        </div>
        {error ? <p className={styles.error} role="alert">{error}</p> : null}
        <div className={styles.tableWrap}><table><thead><tr><th>No. sertifikat</th><th>No. order</th><th>Nama pemilik</th><th>Jenis pelanggan</th><th>Disahkan</th><th><span className={styles.srOnly}>Aksi</span></th></tr></thead><tbody>
          {data?.records.map(row => <tr key={row.certificate}><td><strong>{row.certificate}</strong><small className={styles.sourceText}>{sourceName(row.source)}</small></td><td>{row.order}</td><td>{shown(row.owner)}</td><td>{relationNames[row.relation] ?? "Belum tercatat"}</td><td>{date(row.authorized)}</td><td><button className={styles.rowAction} type="button" onClick={() => setSelected(row)}>Rincian <span aria-hidden="true">↗</span></button></td></tr>)}
        </tbody></table>{!data && !error ? <p className={styles.message}>Memuat sertifikat…</p> : data?.records.length === 0 ? <p className={styles.message}>Tidak ada sertifikat yang cocok. Coba kata kunci lain.</p> : null}</div>
        <footer className={styles.footer}><span>{data ? `${number((page - 1) * data.pageSize + (data.total ? 1 : 0))}–${number(Math.min(page * data.pageSize, data.total))} dari ${number(data.total)}` : "—"}</span><div><button disabled={page <= 1} onClick={() => { setPage(page - 1); setData(null); }}>Sebelumnya</button><span>Halaman {page}</span><button disabled={!data || page * data.pageSize >= data.total} onClick={() => { setPage(page + 1); setData(null); }}>Berikutnya</button></div></footer>
      </section>
    </div>
    {selected ? <div className={styles.overlay} role="presentation" onMouseDown={event => { if (event.target === event.currentTarget) setSelected(null); }}><section className={styles.detail} role="dialog" aria-modal="true" aria-label={`Rincian sertifikat ${selected.certificate}`}><div className={styles.detailHead}><div><span>RINCIAN SERTIFIKAT</span><h2>{selected.certificate}</h2></div><button type="button" onClick={() => setSelected(null)} aria-label="Tutup rincian">×</button></div><div className={styles.detailBody}><dl>
      <div><dt>No. order</dt><dd>{shown(selected.order)}</dd></div><div><dt>No. registrasi</dt><dd>{shown(selected.registration)}</dd></div><div><dt>Nama pemilik</dt><dd>{shown(selected.owner)}</dd></div><div><dt>Kota pemilik</dt><dd>{shown(selected.ownerCity)}</dd></div><div><dt>Jenis pelanggan</dt><dd>{relationNames[selected.relation] ?? "Belum tercatat"}</dd></div><div><dt>Laboratorium pemohon</dt><dd>{shown(selected.requestingLab)}</dd></div><div><dt>Kode laboratorium kalibrasi</dt><dd>{shown(selected.calibrationLab)}</dd></div><div><dt>Diterima UPK</dt><dd>{date(selected.receivedUpk)}</dd></div><div><dt>Disahkan</dt><dd>{date(selected.authorized)}</dd></div><div><dt>Asal data</dt><dd><span className={styles.sourceBadge}>{sourceName(selected.source)}</span></dd></div>
    </dl><p>Perubahan pada data asal tetap dilakukan di sistem atau berkas pengelolanya.</p></div></section></div> : null}
  </main>;
}

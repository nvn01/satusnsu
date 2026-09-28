"use client";

import { useCallback, useEffect, useState } from "react";
import { createPortal } from "react-dom";
import styles from "./validated-activities.module.css";

type Chart = {
  kind: string; label: string; count: number; quarterly: number[];
  people?: { name: string; count: number; quarterly: number[] }[];
  sourceRows: number; linkedRows: number; ambiguous: number; unmatched: number; outsideScope: number; undated: number;
};
type Summary = {
  year: number; through: string; field: string; unit: string; fields: string[];
  source: { sha256: string; file: string; asOf: string; certificateRows: number };
  charts: Chart[];
};
type EventRecord = {
  certificate: string; order: string; field: string; eventDate: string; authorized: string;
  actor: string; reason: string; sourceSheet: string; sourceRow: string;
};
type Records = { total: number; page: number; pageSize: number; records: EventRecord[] };
type Selection = { chart: Chart; quarter: number };

const quarters = ["TW I", "TW II", "TW III", "TW IV"];
const number = (value: number) => value.toLocaleString("id-ID");
const display = (value: string) => value ? value.replaceAll("&", " & ").toUpperCase() : "Semua bidang";

export default function ValidatedActivities() {
  const [field, setField] = useState("");
  const [through, setThrough] = useState("");
  const [summary, setSummary] = useState<Summary | null>(null);
  const [summaryError, setSummaryError] = useState("");
  const [selection, setSelection] = useState<Selection | null>(null);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [records, setRecords] = useState<Records | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    const params = new URLSearchParams();
    if (field) params.set("field", field);
    if (through) params.set("through", through);
    fetch(`/api/analytics/service-activity?${params}`, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { if (!response.ok) throw new Error("unavailable"); setSummary(await response.json()); setSummaryError(""); })
      .catch(error => { if (error.name !== "AbortError") setSummaryError("Analisis aktivitas belum dapat dimuat."); });
    return () => controller.abort();
  }, [field, through]);

  useEffect(() => {
    const timer = window.setTimeout(() => setDebouncedSearch(search.trim()), 280);
    return () => window.clearTimeout(timer);
  }, [search]);

  const close = useCallback(() => setSelection(null), []);
  useEffect(() => {
    if (!selection) return;
    const onKey = (event: KeyboardEvent) => { if (event.key === "Escape") close(); };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => { document.removeEventListener("keydown", onKey); document.body.style.overflow = ""; };
  }, [selection, close]);

  useEffect(() => {
    if (!selection || !summary) return;
    const controller = new AbortController();
    const params = new URLSearchParams({
      kind: selection.chart.kind, quarter: String(selection.quarter), page: String(page),
      field: summary.field, through: summary.through,
    });
    if (debouncedSearch) params.set("q", debouncedSearch);
    fetch(`/api/analytics/service-activity/records?${params}`, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { if (!response.ok) throw new Error("unavailable"); setRecords(await response.json()); })
      .catch(error => { if (error.name !== "AbortError") setDetailError("Baris pembentuk belum dapat dimuat."); })
      .finally(() => { if (!controller.signal.aborted) setDetailLoading(false); });
    return () => controller.abort();
  }, [selection, summary, page, debouncedSearch]);

  function open(chart: Chart, quarter = 0) {
    setSelection({ chart, quarter });
    setPage(1);
    setSearch("");
    setDebouncedSearch("");
    setRecords(null);
    setDetailLoading(true);
    setDetailError("");
  }

  if (summaryError) return <p role="alert" className={styles.message}>{summaryError}</p>;
  if (!summary) return <p className={styles.message}>Memuat analisis aktivitas…</p>;
  const maxThrough = summary.source.asOf.slice(0, 10);
  const ambiguous = summary.charts.reduce((sum, chart) => sum + chart.ambiguous, 0);
  const staffCharts = summary.charts.flatMap(chart => chart.people?.length ? [{ chart, people: chart.people }] : []);

  return <section className={styles.section} aria-labelledby="validated-title">
    <div className={styles.heading}>
      <div><span>AKTIVITAS LAYANAN · SPARTA</span><h2 id="validated-title">Pelaksana, penyelia, perubahan target, dan revisi</h2><p>Unit hitung: kejadian sumber yang tertaut ke sertifikat 2026 yang telah dipublikasikan. Triwulan memakai tanggal kejadian.</p></div>
      <div className={styles.filters}>
        <label>Bidang <select value={field} onChange={event => { setField(event.target.value); setSummary(null); setSummaryError(""); close(); }}><option value="">Semua bidang</option>{(summary.fields ?? []).map(value => <option key={value} value={value}>{display(value)}</option>)}</select></label>
        <label>Cutoff <input type="date" min="2026-01-01" max={maxThrough} value={through || summary.through} onChange={event => { setThrough(event.target.value); setSummary(null); setSummaryError(""); close(); }} /></label>
      </div>
    </div>
    <div className={styles.grid}>{summary.charts.map(chart => {
      const max = Math.max(...chart.quarterly, 1);
      return <article className={styles.card} key={chart.kind}>
        <button type="button" className={styles.cardTitle} onClick={() => open(chart)}><span>{chart.label}</span><b aria-hidden="true">↗</b></button>
        <strong>{number(chart.count)}</strong><small>kejadian bertanggal sampai {summary.through}</small>
        <div className={styles.bars} role="group" aria-label={`${chart.label} menurut triwulan`}>{chart.quarterly.map((count, index) => <button type="button" key={quarters[index]} onClick={() => open(chart, index + 1)} aria-label={`${chart.label} ${quarters[index]}: ${number(count)} catatan`} title={`${quarters[index]}: ${number(count)}`}><span className={styles.barTrack}><i style={{ height: `${count / max * 100}%` }} /></span><span>{quarters[index]}</span><b>{number(count)}</b></button>)}</div>
        <p>{number(chart.linkedRows)} dari {number(chart.sourceRows)} kejadian terkait sertifikat 2026 terbit; {number(chart.outsideScope)} di luar cakupan sertifikat, {number(chart.unmatched)} tanpa permohonan.</p>
      </article>;
    })}</div>
    {staffCharts.length ? <div className={styles.staffGrid}>{staffCharts.map(({ chart, people }) => <article className={styles.staffCard} key={chart.kind}><div><span>RINCIAN PETUGAS</span><h3>{chart.label} menurut petugas</h3><p>Jumlah catatan bertanggal sampai {summary.through}; urutan angka: TW I / II / III / IV.</p></div><ol>{people.slice(0, 5).map(person => <li key={person.name}><span>{person.name}</span><b>{number(person.count)}</b><small>{person.quarterly.map(number).join(" / ")}</small></li>)}</ol>{people.length > 5 ? <p>{number(people.length - 5)} petugas lainnya; cari nama di rincian catatan.</p> : null}</article>)}</div> : null}
    <p className={styles.note}>Sumber kejadian: {summary.source.file}, SHA-256 {summary.source.sha256.slice(0, 12)}… · {number(summary.source.certificateRows)} sertifikat 2026 yang sudah dipublikasikan hingga {maxThrough}. Grafik memakai cutoff {summary.through}; kejadian dan pengesahan sertifikat harus berada pada atau sebelum tanggal itu. {ambiguous ? `${number(ambiguous)} baris dengan relasi ambigu dikecualikan.` : "Relasi kejadian memakai ID permohonan sumber."} Baris tagihan bukan realisasi PNBP.</p>

    {selection && typeof document !== "undefined" ? createPortal(<div className={styles.overlay} role="dialog" aria-modal="true" aria-labelledby="validated-detail-title">
      <div className={styles.modalHeader}><div><small>BARIS PEMBENTUK · {summary.through}</small><h2 id="validated-detail-title">{selection.chart.label}{selection.quarter ? ` · ${quarters[selection.quarter - 1]}` : " · 2026"}</h2></div><button type="button" onClick={close} aria-label="Tutup rincian">×</button></div>
      <div className={styles.modalBody}>
        <p>Setiap baris di bawah terhubung ke satu sertifikat yang sudah dipublikasikan. Nama dan alasan mengikuti teks sumber.</p>
        <label className={styles.search}>Cari sertifikat, order, petugas, atau alasan<input type="search" value={search} onChange={event => { setSearch(event.target.value); setPage(1); setRecords(null); setDetailLoading(true); setDetailError(""); }} placeholder="Cari dalam triwulan ini…" /></label>
        {detailError ? <p role="alert" className={styles.message}>{detailError}</p> : null}
        <div className={styles.tableWrap}><table><thead><tr><th>Sertifikat</th><th>Order</th><th>Bidang</th><th>Tanggal kejadian</th><th>Petugas / alasan</th><th>ID sumber</th></tr></thead><tbody>{records?.records.map(row => <tr key={`${row.sourceSheet}-${row.sourceRow}`}><td><strong>{row.certificate}</strong><small>Disahkan {row.authorized}</small></td><td>{row.order}</td><td>{display(row.field)}</td><td>{row.eventDate}</td><td>{row.actor || row.reason || "–"}</td><td>{row.sourceSheet} · {row.sourceRow}</td></tr>)}</tbody></table>{detailLoading ? <p className={styles.message}>Memuat baris…</p> : !records?.records.length ? <p className={styles.message}>Tidak ada baris untuk filter ini.</p> : null}</div>
        <div className={styles.pager}><span>{number(records?.total ?? 0)} baris sesuai filter</span><div><button type="button" disabled={page <= 1 || detailLoading} onClick={() => { setPage(page - 1); setDetailLoading(true); }}>← Sebelumnya</button><span>Halaman {page}</span><button type="button" disabled={!records || page * records.pageSize >= records.total || detailLoading} onClick={() => { setPage(page + 1); setDetailLoading(true); }}>Berikutnya →</button></div></div>
      </div>
    </div>, document.body) : null}
  </section>;
}

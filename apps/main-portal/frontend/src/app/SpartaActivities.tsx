"use client";

import { useCallback, useEffect, useState } from "react";
import { createPortal } from "react-dom";
import styles from "./sparta-analytics.module.css";

type Activity = { kind: string; title: string; count: number; monthly: number[]; undated: number; paymentDateFilled?: number };
type ActivityRow = { sourceRow: number; fields: Record<string, string | number | null> };
type ActivityRecords = { columns: string[]; total: number; page: number; pageSize: number; records: ActivityRow[] };
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
const activityAccents: Record<string, string> = {
  executor: "#1386cf",
  supervisor: "#2ea89c",
  target_completion: "#df9228",
  target_receipt: "#df9228",
  revision: "#5674b8",
  billing: "#1386cf",
};
const fallbackAccents = ["#1386cf", "#2ea89c", "#df9228", "#df9228", "#5674b8", "#1386cf"];
const number = (value: number) => value.toLocaleString("id-ID");
const show = (value: string | number | null | undefined) => value == null || value === "" ? "–" : String(value);

export default function SpartaActivities() {
  const [activities, setActivities] = useState<Activity[]>([]);
  const [error, setError] = useState("");
  const [active, setActive] = useState<{ activity: Activity; month: number } | null>(null);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [data, setData] = useState<ActivityRecords | null>(null);
  const [loading, setLoading] = useState(false);
  const [selected, setSelected] = useState<ActivityRow | null>(null);
  const [detailError, setDetailError] = useState("");
  useEffect(() => {
    fetch("/api/sparta/activities", { credentials: "same-origin", cache: "no-store" })
      .then(async response => { if (!response.ok) throw new Error("unavailable"); const body = await response.json(); setActivities(body.activities); })
      .catch(() => setError("Riwayat proses belum dapat dimuat."));
  }, []);
  useEffect(() => {
    const timer = window.setTimeout(() => setDebouncedSearch(search.trim()), 280);
    return () => window.clearTimeout(timer);
  }, [search]);
  const close = useCallback(() => { setActive(null); setSelected(null); }, []);
  useEffect(() => {
    if (!active) return;
    const onKey = (event: KeyboardEvent) => { if (event.key === "Escape") close(); };
    document.addEventListener("keydown", onKey);
    document.body.style.overflow = "hidden";
    return () => { document.removeEventListener("keydown", onKey); document.body.style.overflow = ""; };
  }, [active, close]);
  useEffect(() => {
    if (!active) return;
    const controller = new AbortController();
    const params = new URLSearchParams({ kind: active.activity.kind, month: String(active.month), page: String(page) });
    if (debouncedSearch) params.set("q", debouncedSearch);
    fetch(`/api/sparta/activity-records?${params}`, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { if (!response.ok) throw new Error("unavailable"); setData(await response.json()); })
      .catch(cause => { if (cause.name !== "AbortError") setDetailError("Rincian belum dapat dimuat."); })
      .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => controller.abort();
  }, [active, page, debouncedSearch]);
  function open(activity: Activity, month = 0) {
    setActive({ activity, month }); setPage(1); setSearch(""); setDebouncedSearch("");
    setData(null); setSelected(null); setDetailError(""); setLoading(true);
  }
  return <section className={styles.activitiesSection}>
    <div className={styles.sectionHeading}><div><span>RIWAYAT PROSES PADA EKSPOR</span><h2>Perubahan dan catatan layanan</h2></div><p>Angka di sini menghitung baris kejadian, bukan jumlah order atau PNBP.</p></div>
    {error ? <p role="alert" className={styles.loadState}>{error}</p> : !activities.length ? <p className={styles.loadState}>Memuat riwayat proses…</p> : <div className={styles.activityGrid}>{activities.map((activity, cardIdx) => {
      const max = Math.max(...activity.monthly, 1);
      const accent = activityAccents[activity.kind] ?? fallbackAccents[cardIdx % fallbackAccents.length];
      return <article className={styles.activityCard} key={activity.kind} style={{ borderTop: `3px solid ${accent}` }}>
        <button type="button" className={styles.activityTitle} onClick={() => open(activity)}><span>{activity.title}</span><b style={{ color: accent }}>↗</b></button>
        <strong style={{ color: accent }}>{number(activity.count)}</strong><small>{activity.kind === "billing" ? `${number(activity.paymentDateFilled ?? 0)} memiliki tanggal bayar` : activity.undated ? `${number(activity.undated)} tanpa tanggal untuk grafik bulanan` : "catatan pada ekspor 2026"}</small>
        <div className={styles.activityBars} role="group" aria-label={`${activity.title} per bulan`}>{activity.monthly.map((count, index) => <button key={months[index]} type="button" onClick={() => open(activity, index + 1)} title={`${months[index]}: ${number(count)} catatan`} aria-label={`${activity.title} ${months[index]}: ${number(count)} catatan`}><i style={{ height: `${count / max * 100}%`, background: accent, opacity: count === max ? 1 : 0.68 }} /></button>)}</div>
        <div className={styles.activityMonths}><span>Jan</span><span>Jun</span><span>Des</span></div>
      </article>;
    })}</div>}
    {active && typeof document !== "undefined" ? createPortal(<div className={styles.detailOverlay} role="dialog" aria-modal="true" aria-labelledby="activity-title">
      <div className={styles.detailTop}><div><small>RIWAYAT SPARTA · 2026</small><h2 id="activity-title">{active.activity.title}{active.month ? ` · ${months[active.month - 1]}` : ""}</h2></div><button type="button" onClick={close} aria-label="Tutup rincian">×</button></div>
      <div className={styles.detailBody}><div className={styles.detailIntro}><p>Catatan yang membentuk angka pada grafik. Data sumber tetap dikelola di SPARTA.</p><span>{number(data?.total ?? 0)} catatan sesuai filter</span></div>
        <div className={styles.toolbar}><label><span>Cari dalam catatan</span><input type="search" value={search} onChange={event => { setSearch(event.target.value); setPage(1); setSelected(null); setLoading(true); setDetailError(""); }} placeholder="Cari nomor, tanggal, atau alasan…" /></label><div className={styles.filterBadge}>{active.month ? months[active.month - 1] : "Seluruh bulan"}</div></div>
        {detailError ? <p role="alert" className={styles.detailMessage}>{detailError}</p> : null}
        <div className={styles.tableShell}><div className={styles.tableScroll}><table><thead><tr>{data?.columns.map(column => <th key={column}>{column}</th>)}<th>Tindakan</th></tr></thead><tbody>{data?.records.map(row => <tr key={row.sourceRow}>{data.columns.map(column => <td key={column}>{show(row.fields[column])}</td>)}<td><button type="button" className={styles.rowAction} onClick={() => setSelected(row)}>Rincian ↗</button></td></tr>)}</tbody></table>{loading ? <div className={styles.detailMessage}>Memuat rincian…</div> : !data?.records.length ? <div className={styles.detailMessage}>Tidak ada catatan untuk pencarian ini.</div> : null}</div>
          <div className={styles.tableFooter}><span>{data ? `${number((page - 1) * data.pageSize + (data.records.length ? 1 : 0))}–${number((page - 1) * data.pageSize + data.records.length)} dari ${number(data.total)}` : "Memuat…"}</span><div><button type="button" disabled={page <= 1 || loading} onClick={() => { setPage(page - 1); setSelected(null); setLoading(true); }}>← Sebelumnya</button><span>Halaman {page}</span><button type="button" disabled={!data || page * data.pageSize >= data.total || loading} onClick={() => { setPage(page + 1); setSelected(null); setLoading(true); }}>Berikutnya →</button></div></div>
        </div>
        {selected ? <section className={styles.recordDetail}><div><span>BARIS SUMBER {selected.sourceRow}</span><h3>{active.activity.title}</h3></div><button type="button" onClick={() => setSelected(null)} aria-label="Tutup rincian baris">×</button><dl>{data?.columns.map(column => <div key={column}><dt>{column}</dt><dd>{show(selected.fields[column])}</dd></div>)}</dl></section> : null}
      </div>
    </div>, document.body) : null}
  </section>;
}

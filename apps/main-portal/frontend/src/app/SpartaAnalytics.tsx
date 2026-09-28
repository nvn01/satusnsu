"use client";

import { useCallback, useEffect, useState } from "react";
import { createPortal } from "react-dom";
import styles from "./sparta-analytics.module.css";
import SpartaActivities from "./SpartaActivities";
import ValidatedActivities from "./ValidatedActivities";

type Item = { name: string; count: number };
type TargetDivision = { name: string; total: number; known: number; onTime: number };
type Insights = {
  total: number; monthly: number[]; divisions: Item[]; distinctCustomers: number;
  distinctInstruments: number; topCustomers: Item[]; topInstruments: Item[];
  statuses: Item[]; durationBuckets: Item[]; medianDays: number;
  targetKnown: number; onTime: number; late: number; targetByDivision: TargetDivision[];
  surveyFilled: number; sourceAsOf: string | null;
};
type Drilldown = { dimension: string; value: string; title: string; description: string };
type RecordRow = {
  certificate: string; order: string; division: string; customer: string;
  instrument: string; brand: string; model: string; registered: string;
  authorized: string; target: string | null; status: string; sourceRow: number;
  durationDays: number;
};
type RecordResponse = { total: number; page: number; pageSize: number; records: RecordRow[] };
const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
const rankColor = (idx: number) => (idx === 0 ? "#1386cf" : idx === 1 ? "#49bfac" : idx === 2 ? "#f0a335" : "#6b9ac4");
const divisionNames: Record<string, string> = {
  massa: "Massa", panjang: "Panjang", suhu: "Suhu", akustik: "Akustik dan Vibrasi",
  "waktu&frekuensi": "Waktu dan Frekuensi", kelistrikan: "Kelistrikan",
  radiasipengion: "Radiasi Pengion", pr: "PR", metkim: "Metkim",
};
const displayDivision = (value: string) => divisionNames[value] ?? value;
const number = (value: number) => value.toLocaleString("id-ID");
const date = (value: string | null) => value ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(value)) : "–";

function Panel({ title, kicker, note, onOpen, children, className = "" }: {
  title: string; kicker: string; note?: string; onOpen: () => void;
  children: React.ReactNode; className?: string;
}) {
  return <article className={`${styles.panel} ${className}`}>
    <header className={styles.panelHeader}><div><span>{kicker}</span><h3>{title}</h3></div><button type="button" onClick={onOpen} aria-label={`Lihat data ${title}`}>Lihat data <span aria-hidden="true">↗</span></button></header>
    {children}{note ? <p className={styles.panelNote}>{note}</p> : null}
  </article>;
}

function RankedBars({ items, total, onSelect, label }: { items: Item[]; total: number; onSelect: (item: Item) => void; label?: (name: string) => string }) {
  const max = Math.max(...items.map(item => item.count), 1);
  return <div className={styles.rankedBars}>{items.map((item, idx) => <button className={styles.rankRow} key={item.name} type="button" onClick={() => onSelect(item)} title={`Lihat ${item.name}`}>
    <span className={styles.rankLabel}>{label ? label(item.name) : item.name}</span><span className={styles.rankTrack}><i style={{ width: `${item.count / max * 100}%`, background: rankColor(idx) }} /></span><strong>{number(item.count)}</strong><small>{Math.round(item.count / Math.max(total, 1) * 100)}%</small>
  </button>)}</div>;
}

export default function SpartaAnalytics() {
  const [data, setData] = useState<Insights | null>(null);
  const [error, setError] = useState("");
  const [active, setActive] = useState<Drilldown | null>(null);
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [detail, setDetail] = useState<RecordResponse | null>(null);
  const [detailError, setDetailError] = useState("");
  const [detailLoading, setDetailLoading] = useState(false);
  const [selected, setSelected] = useState<RecordRow | null>(null);

  useEffect(() => {
    fetch("/api/sparta/insights", { credentials: "same-origin", cache: "no-store" })
      .then(async response => { if (!response.ok) throw new Error("Data belum tersedia."); setData(await response.json()); })
      .catch(() => setError("Data SPARTA belum dapat dimuat. Coba muat ulang halaman."));
  }, []);
  useEffect(() => {
    const timer = window.setTimeout(() => setDebouncedSearch(search.trim()), 280);
    return () => window.clearTimeout(timer);
  }, [search]);
  const open = useCallback((dimension: string, value: string, title: string, description: string) => {
    setActive({ dimension, value, title, description });
    setPage(1); setSearch(""); setDebouncedSearch(""); setDetail(null); setSelected(null);
    setDetailLoading(true); setDetailError("");
  }, []);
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
    const params = new URLSearchParams({ dimension: active.dimension, value: active.value, page: String(page) });
    if (debouncedSearch) params.set("q", debouncedSearch);
    fetch(`/api/sparta/insight-records?${params}`, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { if (!response.ok) throw new Error("Rincian belum dapat dimuat."); setDetail(await response.json()); })
      .catch(cause => { if (cause.name !== "AbortError") setDetailError("Rincian belum dapat dimuat."); })
      .finally(() => { if (!controller.signal.aborted) setDetailLoading(false); });
    return () => controller.abort();
  }, [active, page, debouncedSearch]);

  const maxMonth = Math.max(...(data?.monthly ?? [1]), 1);
  const onTimePct = data && data.targetKnown ? data.onTime / data.targetKnown * 100 : 0;
  const sourceDate = data?.sourceAsOf ? date(data.sourceAsOf) : "18 Sep 2026";
  const showAll = () => open("all", "", "Semua sertifikat pada ekspor", "Seluruh baris sertifikat yang membentuk angka pada dasbor.");

  if (error) return <div role="alert" className={styles.loadState}>{error}</div>;
  if (!data) return <div className={styles.loadState}>Memuat ringkasan SPARTA…</div>;
  return <>
    <div className={styles.sourceLine}><span><i /> DATA SERTIFIKAT · 2026</span><span>Sumber: ekspor SPARTA, {sourceDate} · klik grafik untuk melihat baris pembentuknya</span></div>
    <div className={styles.kpiGrid}>
      <button type="button" className={`${styles.kpi} ${styles.kpiPrimary}`} onClick={showAll}><span>Sertifikat disahkan</span><strong>{number(data.total)}</strong><small>Seluruh bidang pada ekspor <b>↗</b></small></button>
      <button type="button" className={styles.kpi} style={{ borderTop: "3px solid #49bfac" }} onClick={() => open("division", "massa", "Sertifikat bidang Massa", "Sertifikat Massa pada ekspor 2026.")}><span>Bidang Massa</span><strong style={{ color: "#2d9f8c" }}>{number(data.divisions.find(item => item.name === "massa")?.count ?? 0)}</strong><small>Bagian dari {number(data.total)} sertifikat <b>↗</b></small></button>
      <button type="button" className={styles.kpi} style={{ borderTop: "3px solid #f0a335" }} onClick={showAll}><span>Kantor pelanggan</span><strong style={{ color: "#d98922" }}>{number(data.distinctCustomers)}</strong><small>Nama kantor berbeda pada ekspor <b>↗</b></small></button>
      <button type="button" className={styles.kpi} style={{ borderTop: "3px solid #1386cf" }} onClick={() => open("target", "tepat", "Sertifikat sesuai target", "Tanggal pengesahan tidak melewati target selesai yang tercatat pada ekspor.")}><span>Sesuai target selesai</span><strong style={{ color: "#1386cf" }}>{onTimePct.toLocaleString("id-ID", { maximumFractionDigits: 1 })}%</strong><small>{number(data.onTime)} dari {number(data.targetKnown)} sertifikat <b>↗</b></small></button>
    </div>

    <div className={styles.sectionHeading}><div><span>VOLUME LAYANAN</span><h2>Bagaimana sertifikat tersebar?</h2></div><p>Hitungan berdasarkan tanggal pengesahan, bukan jumlah permohonan masuk.</p></div>
    <div className={styles.heroGrid}>
      <Panel title="Sertifikat per bulan" kicker="TREN 2026" onOpen={showAll} note="Pilih batang untuk membuka sertifikat bulan tersebut.">
        <div className={styles.monthChart} role="group" aria-label="Jumlah sertifikat per bulan">{data.monthly.map((count, index) => <button key={months[index]} type="button" className={styles.monthCell} onClick={() => open("month", String(index + 1), `Sertifikat ${months[index]} 2026`, `Sertifikat yang disahkan pada bulan ${months[index]} 2026.`)}><strong>{count ? number(count) : "–"}</strong><span className={styles.monthTrack}><i style={{ height: `${count / maxMonth * 100}%`, background: count === maxMonth ? "#49bfac" : "#1386cf" }} /></span><small>{months[index]}</small></button>)}</div>
      </Panel>
      <Panel title="Menurut bidang SNSU" kicker="SEBARAN BIDANG" onOpen={showAll} note="Nama bidang mengikuti nilai pada ekspor SPARTA.">
        <RankedBars items={data.divisions} total={data.total} label={displayDivision} onSelect={item => open("division", item.name, `Sertifikat ${displayDivision(item.name)}`, `Sertifikat bidang ${displayDivision(item.name)} pada ekspor 2026.`)} />
      </Panel>
    </div>

    <div className={styles.sectionHeading}><div><span>PELANGGAN & ALAT</span><h2>Siapa dan apa yang paling sering dilayani?</h2></div><p>Satu sertifikat dihitung satu kali; nama mengikuti penulisan sumber.</p></div>
    <div className={styles.twoGrid}>
      <Panel title="Alat pelanggan terbanyak" kicker={`${number(data.distinctInstruments)} JENIS NAMA ALAT`} onOpen={showAll} note="Daftar menunjukkan 8 nama alat teratas.">
        <RankedBars items={data.topInstruments} total={data.total} onSelect={item => open("instrument", item.name, item.name, "Sertifikat untuk nama alat ini pada ekspor SPARTA.")} />
      </Panel>
      <Panel title="Kantor pelanggan terbanyak" kicker={`${number(data.distinctCustomers)} NAMA KANTOR`} onOpen={showAll} note="Perbedaan ejaan kantor pada SPARTA belum digabungkan.">
        <RankedBars items={data.topCustomers} total={data.total} onSelect={item => open("customer", item.name, item.name, "Sertifikat dari kantor pelanggan ini pada ekspor SPARTA.")} />
      </Panel>
    </div>

    <div className={styles.sectionHeading}><div><span>PROSES KALIBRASI</span><h2>Berapa lama sampai sertifikat disahkan?</h2></div><p>Dihitung dari tanggal daftar sampai tanggal pengesahan.</p></div>
    <div className={styles.processGrid}>
      <Panel title="Durasi penyelesaian" kicker="DARI PENDAFTARAN" onOpen={showAll} note="Median untuk sertifikat pada ekspor, bukan seluruh permohonan masuk.">
        <div className={styles.median}><strong>{number(data.medianDays)}</strong><span>hari median</span></div>
        <RankedBars items={data.durationBuckets} total={data.total} onSelect={item => open("duration", item.name, `Durasi ${item.name}`, "Rentang waktu dari pendaftaran hingga pengesahan sertifikat.")} />
      </Panel>
      <Panel title="Target selesai pada ekspor" kicker="TEPAT WAKTU" onOpen={() => open("target", "tepat", "Sertifikat sesuai target", "Tanggal pengesahan tidak melewati target selesai yang tercatat pada ekspor.")} note="Target dapat berubah di SPARTA; perbandingan memakai target yang ada pada snapshot ini.">
        <div className={styles.targetSplit}>
          <button type="button" onClick={() => open("target", "tepat", "Sesuai target selesai", "Tanggal pengesahan tidak melewati target selesai pada ekspor.")}><strong>{number(data.onTime)}</strong><span>Sesuai target</span></button>
          <button type="button" onClick={() => open("target", "lewat", "Melewati target selesai", "Tanggal pengesahan melewati target selesai pada ekspor.")}><strong>{number(data.late)}</strong><span>Melewati target</span></button>
        </div>
        <div className={styles.stackedBar}><span style={{ width: `${onTimePct}%` }} /></div>
        <h4>Menurut bidang</h4>
        <div className={styles.targetList}>{data.targetByDivision.map(item => {
          const pct = Math.round(item.onTime / Math.max(item.known, 1) * 100);
          const barColor = pct >= 98 ? "#49bfac" : pct >= 90 ? "#1386cf" : "#f0a335";
          return <button type="button" key={item.name} onClick={() => open("division", item.name, `Sertifikat ${displayDivision(item.name)}`, "Daftar sertifikat bidang ini, termasuk tanggal target dan pengesahan.")}><span>{displayDivision(item.name)}</span><i><b style={{ width: `${item.onTime / Math.max(item.known, 1) * 100}%`, background: barColor }} /></i><strong>{pct}%</strong></button>;
        })}</div>
      </Panel>
    </div>

    <div className={styles.twoGrid}>
      <Panel title="Status pada sertifikat" kicker="STATUS DI SPARTA" onOpen={showAll} note="Status ini hanya untuk baris yang memiliki sertifikat disahkan.">
        <RankedBars items={data.statuses} total={data.total} onSelect={item => open("status", item.name, item.name, "Sertifikat dengan status ini pada snapshot SPARTA.")} />
      </Panel>
      <Panel title="Tanggal survei terisi" kicker="KELENGKAPAN DATA" onOpen={() => open("survey", "terisi", "Tanggal survei terisi", "Baris sertifikat yang memiliki tanggal pengisian survei.")} note="Ini menghitung tanggal yang terisi, bukan skor kepuasan.">
        <div className={styles.surveyNumber}><strong>{number(data.surveyFilled)}</strong><span>dari {number(data.total)} sertifikat</span></div>
        <div className={styles.stackedBar}><span style={{ width: `${data.surveyFilled / Math.max(data.total, 1) * 100}%` }} /></div>
        <div className={styles.surveyActions}><button type="button" onClick={() => open("survey", "terisi", "Tanggal survei terisi", "Baris sertifikat dengan tanggal survei.")}>Lihat yang terisi ↗</button><button type="button" onClick={() => open("survey", "belum", "Tanggal survei belum terisi", "Baris sertifikat tanpa tanggal survei pada ekspor.")}>Lihat yang belum ↗</button></div>
      </Panel>
    </div>
    <ValidatedActivities />
    <SpartaActivities />
    <p className={styles.sourceNote}>Ringkasan sertifikat di atas berasal dari ekspor per 18 September 2026. Diagram MRQ di bawah memakai permohonan dan aktivitas yang juga sudah tersimpan di database; setiap kelompok menyebutkan cakupan serta batas perhitungannya.</p>

    {active && typeof document !== "undefined" ? createPortal(<div className={styles.detailOverlay} role="dialog" aria-modal="true" aria-labelledby="detail-title">
      <div className={styles.detailTop}><div><small>RINCIAN GRAFIK · SPARTA 2026</small><h2 id="detail-title">{active.title}</h2></div><button type="button" onClick={close} aria-label="Tutup rincian">×</button></div>
      <div className={styles.detailBody}><div className={styles.detailIntro}><p>{active.description}</p><span>{number(detail?.total ?? 0)} sertifikat sesuai filter</span></div>
        <div className={styles.toolbar}><label><span>Cari sertifikat, order, kantor, atau alat</span><input type="search" value={search} onChange={event => { setSearch(event.target.value); setPage(1); setSelected(null); setDetailLoading(true); setDetailError(""); }} placeholder="Cari dalam rincian ini…" /></label><div className={styles.filterBadge}>Filter: {active.title}</div></div>
        {detailError ? <p role="alert" className={styles.detailMessage}>{detailError}</p> : null}
        <div className={styles.tableShell}><div className={styles.tableScroll}><table><thead><tr><th>No. sertifikat</th><th>No. order</th><th>Bidang</th><th>Kantor pelanggan</th><th>Alat pelanggan</th><th>Tgl pengesahan</th><th>Durasi</th><th>Tindakan</th></tr></thead><tbody>
          {detail?.records.map(row => <tr key={row.certificate}><td><strong>{row.certificate}</strong></td><td>{row.order}</td><td>{displayDivision(row.division)}</td><td>{row.customer || "–"}</td><td>{row.instrument || "–"}</td><td>{date(row.authorized)}</td><td>{number(row.durationDays)} hari</td><td><button type="button" className={styles.rowAction} onClick={() => setSelected(row)}>Rincian ↗</button></td></tr>)}
        </tbody></table>{detailLoading ? <div className={styles.detailMessage}>Memuat rincian…</div> : !detail?.records.length ? <div className={styles.detailMessage}>Tidak ada sertifikat untuk pencarian ini.</div> : null}</div>
          <div className={styles.tableFooter}><span>{detail ? `${number((page - 1) * detail.pageSize + (detail.records.length ? 1 : 0))}–${number((page - 1) * detail.pageSize + detail.records.length)} dari ${number(detail.total)}` : "Memuat…"}</span><div><button type="button" disabled={page <= 1 || detailLoading} onClick={() => { setPage(page - 1); setSelected(null); setDetailLoading(true); }}>← Sebelumnya</button><span>Halaman {page}</span><button type="button" disabled={!detail || page * detail.pageSize >= detail.total || detailLoading} onClick={() => { setPage(page + 1); setSelected(null); setDetailLoading(true); }}>Berikutnya →</button></div></div>
        </div>
        {selected ? <section className={styles.recordDetail}><div><span>RINCIAN SERTIFIKAT</span><h3>{selected.certificate}</h3></div><button type="button" onClick={() => setSelected(null)} aria-label="Tutup rincian sertifikat">×</button><dl><div><dt>No. order</dt><dd>{selected.order}</dd></div><div><dt>Bidang</dt><dd>{displayDivision(selected.division)}</dd></div><div><dt>Kantor pelanggan</dt><dd>{selected.customer || "–"}</dd></div><div><dt>Alat</dt><dd>{selected.instrument || "–"}</dd></div><div><dt>Merk / model</dt><dd>{selected.brand || "–"} / {selected.model || "–"}</dd></div><div><dt>Tanggal daftar</dt><dd>{date(selected.registered)}</dd></div><div><dt>Target selesai</dt><dd>{date(selected.target)}</dd></div><div><dt>Tanggal pengesahan</dt><dd>{date(selected.authorized)}</dd></div><div><dt>Status SPARTA</dt><dd>{selected.status}</dd></div></dl><small>Baris {selected.sourceRow} pada lembar Daftar Order · perubahan data dilakukan di SPARTA.</small></section> : null}
      </div>
    </div>, document.body) : null}
  </>;
}

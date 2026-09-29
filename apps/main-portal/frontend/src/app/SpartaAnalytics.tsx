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
    {children}{note ? <p className={styles.panelNote}>* {note}</p> : null}
  </article>;
}

function RankedBars({ items, total, onSelect, label, color = "#dc5b41" }: { items: Item[]; total: number; onSelect: (item: Item) => void; label?: (name: string) => string; color?: string }) {
  const max = Math.max(...items.map(item => item.count), 1);
  return <div className={styles.rankedBars}>{items.map(item => <button className={styles.rankRow} key={item.name} type="button" onClick={() => onSelect(item)} title={`Lihat ${item.name}`}>
    <span className={styles.rankLabel}>{label ? label(item.name) : item.name}</span><span className={styles.rankTrack}><i style={{ width: `${Math.max(item.count / max * 100, item.count ? 1.5 : 0)}%`, background: color }} /></span><strong>{number(item.count)}</strong><small>{Math.round(item.count / Math.max(total, 1) * 100)}%</small>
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
    <div className={styles.kpiTray}>
      <div className={styles.kpiGrid}>
        <button type="button" className={styles.kpi} onClick={showAll}>
          <svg className={styles.kpiIcon} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
            <polyline points="14 2 14 8 20 8" />
            <path d="m9 15 2 2 4-4" />
          </svg>
          <div><span>Sertifikat disahkan</span><strong>{number(data.total)}</strong><small>Seluruh bidang pada ekspor ↗</small></div>
        </button>
        <button type="button" className={styles.kpi} onClick={() => open("division", "massa", "Sertifikat bidang Massa", "Sertifikat Massa pada ekspor 2026.")}>
          <svg className={styles.kpiIcon} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M12 3a3 3 0 0 0-3 3h6a3 3 0 0 0-3-3Z" />
            <path d="M6.5 6h11L20 20H4L6.5 6Z" />
            <path d="M9.5 13h5" />
          </svg>
          <div><span>Bidang Massa</span><strong>{number(data.divisions.find(item => item.name === "massa")?.count ?? 0)}</strong><small>Bagian dari {number(data.total)} sertifikat ↗</small></div>
        </button>
        <button type="button" className={styles.kpi} onClick={showAll}>
          <svg className={styles.kpiIcon} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <rect x="4" y="2" width="16" height="20" rx="2" />
            <path d="M9 22v-4h6v4" />
            <path d="M8 6h.01M16 6h.01M12 6h.01M12 10h.01M12 14h.01M16 10h.01M16 14h.01M8 10h.01M8 14h.01" />
          </svg>
          <div><span>Kantor pelanggan</span><strong>{number(data.distinctCustomers)}</strong><small>Nama kantor berbeda pada ekspor ↗</small></div>
        </button>
        <button type="button" className={styles.kpi} onClick={() => open("target", "tepat", "Sertifikat sesuai target", "Tanggal pengesahan tidak melewati target selesai yang tercatat pada ekspor.")}>
          <svg className={styles.kpiIcon} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <rect x="3" y="4" width="18" height="18" rx="2" />
            <line x1="16" y1="2" x2="16" y2="6" />
            <line x1="8" y1="2" x2="8" y2="6" />
            <line x1="3" y1="10" x2="21" y2="10" />
            <path d="m9 16 2 2 4-4" />
          </svg>
          <div><span>Sesuai target selesai</span><strong>{onTimePct.toLocaleString("id-ID", { maximumFractionDigits: 1 })}%</strong><small>{number(data.onTime)} dari {number(data.targetKnown)} sertifikat ↗</small></div>
        </button>
      </div>
      <div className={styles.kpiFootnote}>* Sumber: ekspor SPARTA ({sourceDate}) · klik kartu atau grafik untuk membuka tabel baris pembentuk</div>
    </div>

    <div className={styles.sectionHeading}><div><span>VOLUME LAYANAN</span><h2>Bagaimana sertifikat tersebar?</h2></div><p>Hitungan berdasarkan tanggal pengesahan, bukan jumlah permohonan masuk.</p></div>
    <div className={styles.heroGrid}>
      <Panel title="Sertifikat per bulan" kicker="TREN 2026" onOpen={showAll} note="Pilih batang untuk membuka sertifikat bulan tersebut.">
        <div className={styles.monthChart} role="group" aria-label="Jumlah sertifikat per bulan">{data.monthly.map((count, index) => <button key={months[index]} type="button" className={styles.monthCell} onClick={() => open("month", String(index + 1), `Sertifikat ${months[index]} 2026`, `Sertifikat yang disahkan pada bulan ${months[index]} 2026.`)}><span className={styles.monthTrack}>{count ? <strong style={{ bottom: `calc(${count / maxMonth * 100}% + 3px)` }}>{number(count)}</strong> : null}<i style={{ height: `${count / maxMonth * 100}%` }} /></span><small>{months[index]}</small></button>)}</div>
      </Panel>
      <Panel title="Menurut bidang SNSU" kicker="SEBARAN BIDANG" onOpen={showAll} note="Nama bidang mengikuti nilai pada ekspor SPARTA.">
        <RankedBars items={data.divisions} total={data.total} color="#dc5b41" label={displayDivision} onSelect={item => open("division", item.name, `Sertifikat ${displayDivision(item.name)}`, `Sertifikat bidang ${displayDivision(item.name)} pada ekspor 2026.`)} />
      </Panel>
    </div>

    <div className={styles.sectionHeading}><div><span>PELANGGAN & ALAT</span><h2>Siapa dan apa yang paling sering dilayani?</h2></div><p>Satu sertifikat dihitung satu kali; nama mengikuti penulisan sumber.</p></div>
    <div className={styles.twoGrid}>
      <Panel title="Alat pelanggan terbanyak" kicker={`${number(data.distinctInstruments)} JENIS NAMA ALAT`} onOpen={showAll} note="Daftar menunjukkan 8 nama alat teratas.">
        <RankedBars items={data.topInstruments} total={data.total} color="#056992" onSelect={item => open("instrument", item.name, item.name, "Sertifikat untuk nama alat ini pada ekspor SPARTA.")} />
      </Panel>
      <Panel title="Kantor pelanggan terbanyak" kicker={`${number(data.distinctCustomers)} NAMA KANTOR`} onOpen={showAll} note="Perbedaan ejaan kantor pada SPARTA belum digabungkan.">
        <RankedBars items={data.topCustomers} total={data.total} color="#4f86a6" onSelect={item => open("customer", item.name, item.name, "Sertifikat dari kantor pelanggan ini pada ekspor SPARTA.")} />
      </Panel>
    </div>

    <div className={styles.sectionHeading}><div><span>PROSES KALIBRASI</span><h2>Berapa lama sampai sertifikat disahkan?</h2></div><p>Dihitung dari tanggal daftar sampai tanggal pengesahan.</p></div>
    <div className={styles.processGrid}>
      <Panel title="Durasi penyelesaian" kicker="DARI PENDAFTARAN" onOpen={showAll} note="Median untuk sertifikat pada ekspor, bukan seluruh permohonan masuk.">
        <div className={styles.median}><strong>{number(data.medianDays)}</strong><span>hari median</span></div>
        <RankedBars items={data.durationBuckets} total={data.total} color="#e09132" onSelect={item => open("duration", item.name, `Durasi ${item.name}`, "Rentang waktu dari pendaftaran hingga pengesahan sertifikat.")} />
      </Panel>
      <Panel title="Target selesai pada ekspor" kicker="TEPAT WAKTU" onOpen={() => open("target", "tepat", "Sertifikat sesuai target", "Tanggal pengesahan tidak melewati target selesai yang tercatat pada ekspor.")} note="Target dapat berubah di SPARTA; perbandingan memakai target yang ada pada snapshot ini.">
        <div className={styles.targetSplit}>
          <button type="button" onClick={() => open("target", "tepat", "Sesuai target selesai", "Tanggal pengesahan tidak melewati target selesai pada ekspor.")}><span>Sesuai target</span><strong>{number(data.onTime)}</strong></button>
          <button type="button" onClick={() => open("target", "lewat", "Melewati target selesai", "Tanggal pengesahan melewati target selesai pada ekspor.")}><span>Melewati target</span><strong>{number(data.late)}</strong></button>
        </div>
        <div className={styles.stackedBar}><span style={{ width: `${onTimePct}%` }} /></div>
        <h4>Menurut bidang</h4>
        <div className={styles.targetList}>{data.targetByDivision.map(item => {
          const pct = Math.round(item.onTime / Math.max(item.known, 1) * 100);
          return <button type="button" key={item.name} onClick={() => open("division", item.name, `Sertifikat ${displayDivision(item.name)}`, "Daftar sertifikat bidang ini, termasuk tanggal target dan pengesahan.")}><span>{displayDivision(item.name)}</span><i><b style={{ width: `${item.onTime / Math.max(item.known, 1) * 100}%` }} /></i><strong>{pct}%</strong></button>;
        })}</div>
      </Panel>
    </div>

    <div className={styles.twoGrid}>
      <Panel title="Status pada sertifikat" kicker="STATUS DI SPARTA" onOpen={showAll} note="Status ini hanya untuk baris yang memiliki sertifikat disahkan.">
        <RankedBars items={data.statuses} total={data.total} color="#056992" onSelect={item => open("status", item.name, item.name, "Sertifikat dengan status ini pada snapshot SPARTA.")} />
      </Panel>
      <Panel title="Tanggal survei terisi" kicker="KELENGKAPAN DATA" onOpen={() => open("survey", "terisi", "Tanggal survei terisi", "Baris sertifikat yang memiliki tanggal pengisian survei.")} note="Ini menghitung tanggal yang terisi, bukan skor kepuasan.">
        <div className={styles.surveyNumber}><strong>{number(data.surveyFilled)}</strong><span>dari {number(data.total)} sertifikat</span></div>
        <div className={styles.stackedBar}><span style={{ width: `${data.surveyFilled / Math.max(data.total, 1) * 100}%`, background: "#119cd9" }} /></div>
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

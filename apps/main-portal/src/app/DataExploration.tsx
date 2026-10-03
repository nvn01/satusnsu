"use client";

import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { Download, Table2, X } from "lucide-react";
import RecordTable from "./RecordTable";
import styles from "./data-exploration.module.css";

type Source = { mode?: string; label: string; cutoff: string; sourceRows: number; unclassified: number; notes: string[] };
type Point = { label: string; count: number; amount?: number };
type Annual = { year: number; certificates: number; customers: number; repeatCustomers: number; amount: number };
type Recap = { source: Source; summary: Annual; annual: Annual[]; frequency: Point[]; contribution: Point[]; prices: Point[]; government: { name: string; category: string; certificates: number; customers: number; amount: number }[]; topCustomers: Point[]; topTenAmount: number };
type Services = { source: Source; total: number; dated: number; parameters: number; queueTotal: number; kinds: Point[]; labs: Point[]; statuses: Point[]; queueLabs: Point[]; queueAge: Point[]; upTrend: Point[]; upMaterials: Point[]; materials: Point[]; measurement: { label: string; count: number; median: number }[] };
type Drill = { title: string; description: string; source: Record<string, string | number>; group: string };
const fields = [["", "SNSU keseluruhan"], ["massa", "Massa"], ["panjang", "Panjang"], ["akustik", "Akustik dan Vibrasi"], ["pr", "Fotometri dan Radiometri"], ["kelistrikan", "Kelistrikan"], ["waktu&frekuensi", "Waktu dan Frekuensi"], ["suhu", "Suhu"], ["radiasipengion", "Radiasi Pengion"], ["metkim", "Kimia"], ["biologi", "Biologi"]];
const count = (n: number) => n.toLocaleString("id-ID", { maximumFractionDigits: 1 });
const money = (n: number) => `Rp${n.toLocaleString("id-ID")}`;
const compactMoney = (n: number) => `Rp${new Intl.NumberFormat("id-ID", { notation: "compact", maximumFractionDigits: 1 }).format(n)}`;
const percent = (n: number, d: number) => d ? `${count(n / d * 100)}%` : "–";

function Chart({ title, note, points, currency = false, onOpen, onPoint }: { title: string; note: string; points: Point[]; currency?: boolean; onOpen: () => void; onPoint: (point: Point) => void }) {
  const max = Math.max(1, ...points.map(p => currency ? p.amount ?? 0 : p.count));
  return <article className={styles.panel}><header><h3>{title}</h3><button type="button" onClick={onOpen}><Table2 size={15} aria-hidden="true" />Lihat data</button></header>
    {points.length ? <div className={styles.bars}>{points.map(p => { const value = currency ? p.amount ?? 0 : p.count; return <button type="button" className={styles.barRow} key={p.label} disabled={p.count === 0} onClick={() => onPoint(p)} title={`${p.label}: ${currency ? money(value) : count(value)}`}><span className={styles.barLabel}>{p.label}</span><span className={styles.track}><i style={{ width: `${value / max * 100}%`, background: currency ? "#dc5b41" : "#056992" }} /></span><strong>{currency ? compactMoney(value) : count(value)}</strong></button>; })}</div> : <p className={styles.empty}>Tidak ada catatan dalam pilihan ini.</p>}
    <p className={styles.note}>{note}</p></article>;
}

export default function DataExploration({ kind }: { kind: "recap" | "services" }) {
  const [year, setYear] = useState(2026);
  const [field, setField] = useState("");
  const [snapshot, setSnapshot] = useState("july");
  const [recap, setRecap] = useState<Recap | null>(null);
  const [services, setServices] = useState<Services | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [exporting, setExporting] = useState(false);
  const [active, setActive] = useState<Drill | null>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    const controller = new AbortController();
    const query = new URLSearchParams({ year: String(year), field, ...(kind === "recap" ? { snapshot } : {}) });
    fetch(`/api/analytics/${kind === "recap" ? "certificate-recap" : "services"}?${query}`, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Data belum tersedia"); if (kind === "recap") setRecap(body as Recap); else setServices(body as Services); })
      .catch(cause => { if (cause.name !== "AbortError") setError(cause.message); })
      .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => controller.abort();
  }, [kind, year, field, snapshot]);
  function resetForFilter() { setLoading(true); setError(""); setRecap(null); setServices(null); }
  useEffect(() => {
    if (!active) return;
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const overflow = document.body.style.overflow;
    document.body.style.overflow = "hidden"; closeRef.current?.focus();
    const key = (event: KeyboardEvent) => {
      if (event.key === "Escape") setActive(null);
      if (event.key === "Tab") {
        const buttons = document.querySelectorAll<HTMLElement>("[data-exploration-dialog] button:not(:disabled), [data-exploration-dialog] input:not(:disabled), [data-exploration-dialog] select:not(:disabled), [data-exploration-dialog] a[href]");
        const first = buttons[0], last = buttons[buttons.length - 1];
        if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last?.focus(); }
        else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first?.focus(); }
      }
    };
    document.addEventListener("keydown", key);
    return () => { document.body.style.overflow = overflow; document.removeEventListener("keydown", key); previous?.focus(); };
  }, [active]);

  function open(metric: string, group: string, title: string, description: string, label?: string, currency = false, overrideYear?: number, extraFilters?: Record<string, string[]>) {
    const scopedFilters = { ...(extraFilters ?? {}) };
    const serviceKind = scopedFilters["Jenis Layanan"]?.[0] === "Kalibrasi" ? "kalibrasi" : scopedFilters["Jenis Layanan"]?.[0] === "Uji profisiensi" ? "uji_profisiensi" : "";
    if (serviceKind) delete scopedFilters["Jenis Layanan"];
    const filters = { ...scopedFilters, ...(label ? { [group]: [label] } : {}) };
    setActive({ title, description, group, source: { view: kind, metric, year: overrideYear ?? year, field, value: currency ? "amount" : "count", ...(kind === "recap" ? { snapshot } : {}), ...(serviceKind ? { kind: serviceKind } : {}), ...(Object.keys(filters).length ? { filters: JSON.stringify(filters) } : {}) } });
  }
  function chart(metric: string, group: string, title: string, note: string, points: Point[], currency = false, overrideYear?: number, extraFilters?: Record<string, string[]>) {
    return <Chart key={`${metric}-${group}-${currency}`} title={title} note={note} points={points} currency={currency} onOpen={() => open(metric, group, title, note, undefined, currency, overrideYear, extraFilters)} onPoint={p => open(metric, group, title, note, p.label, currency, overrideYear, extraFilters)} />;
  }
  async function exportRecap() {
    setExporting(true); setError("");
    try {
      const response = await fetch(`/api/analytics/certificate-recap/export?snapshot=${snapshot}`, { credentials: "same-origin", cache: "no-store" });
      if (!response.ok) throw new Error((await response.json()).error ?? "Ekspor belum berhasil");
      const link = document.createElement("a"), url = URL.createObjectURL(await response.blob());
      link.href = url; link.download = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? "Rekap2-SNSU.xlsx";
      document.body.append(link); link.click(); link.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (cause) { setError(cause instanceof Error ? cause.message : "Ekspor belum berhasil"); }
    finally { setExporting(false); }
  }
  const source = recap?.source ?? services?.source;
  return <section className={styles.section} aria-label={kind === "recap" ? "Rekap2 pelanggan dan tagihan" : "Layanan lintas laboratorium"}>
    <header className={styles.heading}><div><span>{kind === "recap" ? "REKAP2 · PELANGGAN EKSTERNAL" : "SPARTA · LAYANAN LINTAS LAB"}</span><h2>{kind === "recap" ? "Pelanggan dan tagihan sertifikat" : "Permohonan dan aktivitas laboratorium"}</h2><p>{kind === "recap" ? "Empat kelompok rekap Excel, dihitung kembali dari baris sertifikat sumber." : "Kalibrasi, bahan acuan, uji profisiensi, dan pelatihan sesuai cakupan data yang tersedia."}</p></div>
      {kind === "recap" && <div className={styles.export}><button type="button" onClick={exportRecap} disabled={loading || exporting || !recap}><Download size={16} aria-hidden="true" />{exporting ? "Menyiapkan Excel…" : "Excel Rekap2 lengkap"}</button><small>Semua lab · 2021–2026 · snapshot terpilih</small></div>}</header>
    <div className={styles.filters}>
      <label>Tahun<select value={year} disabled={loading || exporting} onChange={event => { resetForFilter(); setYear(Number(event.target.value)); }}>{kind === "services" && <option value={0}>Semua tahun sumber</option>}{Array.from({ length: kind === "recap" ? 6 : 10 }, (_, i) => 2026 - i).map(y => <option key={y} value={y}>{y}</option>)}</select></label>
      <label>Laboratorium<select value={field} disabled={loading || exporting} onChange={event => { resetForFilter(); setField(event.target.value); }}>{fields.map(([code, name]) => <option value={code} key={code}>{name}</option>)}</select></label>
      {kind === "recap" && <label>Snapshot<select value={snapshot} disabled={loading || exporting} onChange={event => { resetForFilter(); setSnapshot(event.target.value); }}><option value="july">Juli 2026 · sumber asli Rekap2</option><option value="latest">September 2026 · publikasi terbaru</option></select></label>}
    </div>
    {error && <p className={styles.error} role="alert">{error}</p>}
    {loading && <p className={styles.empty} role="status">Memuat data sumber…</p>}
    {recap && <>
      <div className={styles.kpis}><article><span>Sertifikat eksternal</span><strong>{count(recap.summary.certificates)}</strong><small>Awalan nomor S.{String(year).slice(2)}</small></article><article><span>Pelanggan berbeda</span><strong>{count(recap.summary.customers)}</strong><small>Nama / unit kerja dalam tahun terpilih</small></article><article><span>Tagihan sertifikat</span><strong className={styles.money}>{compactMoney(recap.summary.amount)}</strong><small title={money(recap.summary.amount)}>{money(recap.summary.amount)}</small></article><article><span>Pelanggan berulang</span><strong>{percent(recap.summary.repeatCustomers, recap.summary.customers)}</strong><small>{count(recap.summary.repeatCustomers)} pelanggan dengan ≥2 sertifikat</small></article></div>
      <p className={styles.insight}>Sepuluh pelanggan dengan tagihan terbesar membentuk <strong>{percent(recap.topTenAmount, recap.summary.amount)}</strong> dari tagihan dalam pilihan ini. Perbandingan tahun 2026 mencakup sebagian tahun sampai cutoff snapshot.</p>
      <div className={styles.grid}>
        {chart("frequency", "Kelompok Pelanggan", "Frekuensi layanan per pelanggan", "Satu pelanggan dihitung sekali menurut jumlah sertifikat eksternal dalam tahun dan lab terpilih.", recap.frequency)}
        {chart("contribution", "Kelompok Pelanggan", "Pelanggan menurut kontribusi tagihan", "Kelompok ditentukan oleh jumlah tagihan tahunan per pelanggan. Nilai nol tidak masuk kelompok kontribusi positif.", recap.contribution)}
        {chart("contribution", "Kelompok Pelanggan", "Tagihan menurut kelompok pelanggan", "Jumlah tagihan pelanggan dalam setiap rentang kontribusi; bukan penerimaan kas PNBP.", recap.contribution, true)}
        {chart("price", "Rentang Tagihan", "Sertifikat menurut rentang tagihan", "Grain sertifikat; batas atas termasuk, batas bawah tidak termasuk, kecuali rentang Rp0–1 juta.", recap.prices)}
        {chart("price", "Rentang Tagihan", "Nilai tagihan per rentang sertifikat", "Jumlah tagihan sertifikat dalam tiap rentang biaya.", recap.prices, true)}
        {chart("government", "Instansi", "Layanan untuk instansi pemerintah dan PTN", "12 instansi dengan sertifikat terbanyak ditampilkan. Tabel mencakup instansi Rekap2 serta kategori PP, PD, dan TN yang tersedia.", recap.government.slice(0, 12).map(g => ({ label: g.name, count: g.certificates, amount: g.amount })))}
        {chart("government", "Instansi", "Tagihan instansi pemerintah dan PTN", "12 instansi dengan tagihan terbesar ditampilkan; seluruh instansi tersedia di tabel dan ekspor.", [...recap.government].sort((a, b) => b.amount - a.amount).slice(0, 12).map(g => ({ label: g.name, count: g.certificates, amount: g.amount })), true)}
        {chart("customers", "Nama Pemilik", "Pelanggan dengan tagihan terbesar", "Sepuluh nama dengan kontribusi terbesar; rincian setiap pelanggan mencantumkan sertifikat pembentuk.", recap.topCustomers, true)}
      </div>
      <article className={styles.panel}><header><h3>Perkembangan pelanggan 2021–2026</h3></header><div className={styles.tableScroll}><table><thead><tr><th>Tahun</th><th>Sertifikat E</th><th>Pelanggan</th><th>Berulang ≥2</th><th>Tagihan sertifikat</th></tr></thead><tbody>{recap.annual.map(a => <tr key={a.year}><th>{a.year}{a.year === 2026 ? " (sebagian tahun)" : ""}</th><td>{count(a.certificates)}</td><td>{count(a.customers)}</td><td>{count(a.repeatCustomers)} ({percent(a.repeatCustomers, a.customers)})</td><td>{money(a.amount)}</td></tr>)}</tbody></table></div><p className={styles.note}>Pelanggan dihitung ulang per tahun. Jumlah pelanggan antar tahun tidak boleh dijumlahkan sebagai pelanggan unik keseluruhan.</p></article>
    </>}
    {services && <>
      <div className={styles.kpis}><article><span>Permohonan layanan</span><strong>{count(services.total)}</strong><small>ID sumber; baris dihapus dikecualikan</small></article><article><span>Tanggal daftar tersedia</span><strong>{count(services.dated)}</strong><small>{percent(services.dated, services.total)} dari permohonan terpilih</small></article><article><span>Parameter / skema terisi</span><strong>{count(services.parameters)}</strong><small>Teks pada permohonan, bukan jumlah parameter unik</small></article><article><span>Kalibrasi masih diproses</span><strong>{count(services.queueTotal)}</strong><small>Dalam cohort tahun daftar terpilih</small></article></div>
      <div className={styles.grid}>
        {chart("requests", "Jenis Layanan", "Portofolio layanan", "Satu ID permohonan per layanan. Pelatihan pada sumber hanya memiliki data tahun 2018.", services.kinds)}
        {chart("requests", "Bidang", "Permohonan menurut laboratorium", "Kalibrasi dan bahan acuan mengikuti tahun tanggal daftar; UP dan pelatihan mengikuti tahun sumber.", services.labs)}
        {chart("requests", "Status Analitik", "Status permohonan kalibrasi", "Status dari SPARTA; bersertifikat menurut SPARTA bisa berbeda dari sertifikat terpublikasi di dashboard.", services.statuses, false, undefined, { "Jenis Layanan": ["Kalibrasi"] })}
        {chart("queue", "Bidang", "Antrean kalibrasi per lab", "Hanya status diproses; dibatalkan dan ditolak tidak masuk antrean.", services.queueLabs)}
        {chart("queue", "Kelompok Umur", "Umur permohonan dalam antrean", `Selisih tanggal daftar sampai ${services.source.cutoff}, tanggal kejadian terakhir tercatat. Cutoff dump belum diketahui.`, services.queueAge)}
        {chart("up", "Tahun Sumber", "Pendaftaran uji profisiensi 2017–2026", "Seluruh tahun UP pada lab terpilih, terlepas dari filter tahun di atas. Jumlah pendaftaran bukan peserta unik atau hasil uji.", services.upTrend, false, 0)}
        {chart("requests", "Alat / Skema", "Bahan uji yang didaftarkan untuk UP", "Teks bahan uji dari permohonan UP pada tahun terpilih. Hubungan detail parameter yang belum terbukti tidak digabungkan.", services.upMaterials.slice(0, 12), false, undefined, { "Jenis Layanan": ["Uji profisiensi"] })}
        {chart("materials", "Produk BA", "Produk pada pesanan bahan acuan", "Jumlah baris rincian yang memiliki induk pesanan tervalidasi. Kuantitas barang tersedia di tabel; lima rincian tanpa induk tidak digabungkan.", services.materials)}
        {chart("materials", "Produk BA", "Subtotal pesanan bahan acuan", "Subtotal rincian pesanan bahan acuan, termasuk status yang terlihat di tabel; bukan penerimaan kas atau pesanan pasti selesai.", services.materials, true)}
        <article className={styles.panel}><header><h3>Lama pengukuran per lab</h3><button type="button" onClick={() => open("measurement", "Bidang", "Observasi lama pengukuran", "Pasangan tanggal mulai–selesai yang valid. Nilai adalah hari kalender, termasuk 0 hari; bukan SLA atau TAT menyeluruh.")}><Table2 size={15} aria-hidden="true" />Lihat observasi</button></header><div className={styles.tableScroll}><table><thead><tr><th>Laboratorium</th><th>Pasangan valid</th><th>Median hari</th></tr></thead><tbody>{services.measurement.map(m => <tr key={m.label}><th>{m.label}</th><td>{count(m.count)}</td><td>{count(m.median)}</td></tr>)}</tbody></table></div>{!services.measurement.length && <p className={styles.empty}>Belum ada pasangan tanggal valid dalam pilihan ini.</p>}<p className={styles.note}>Median memakai tanggal mulai dan selesai pengukuran; ukuran sampel ditampilkan agar cakupannya terlihat.</p></article>
      </div>
    </>}
    {source && <aside className={styles.source}><strong>{source.label} · acuan {source.cutoff}</strong><span>{count(source.sourceRows)} baris dalam sumber analisis{source.unclassified ? ` · ${count(source.unclassified)} sertifikat tanpa klasifikasi pelanggan dikecualikan dari analisis eksternal` : ""}</span>{source.notes.map(note => <p key={note}>{note}</p>)}</aside>}
    {active && createPortal(<div className={styles.overlay} role="dialog" aria-modal="true" aria-labelledby="exploration-detail-title" data-exploration-dialog><header className={styles.detailTop}><h2 id="exploration-detail-title">{active.title}</h2><button ref={closeRef} type="button" onClick={() => setActive(null)} aria-label="Tutup rincian analisis"><X aria-hidden="true" /></button></header><div className={styles.detailBody}><RecordTable source={active.source} description={active.description} initialGroup={active.group} /></div></div>, document.body)}
  </section>;
}

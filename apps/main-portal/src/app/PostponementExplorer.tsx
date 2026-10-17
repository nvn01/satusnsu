"use client";

import { useEffect, useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowRight, ChevronLeft, ChevronRight, RotateCcw, Table2, X } from "lucide-react";
import { analysisDetailPath, analysisPath, analysisSource, type AnalysisPage } from "../lib/analysis-pages";
import { analysisPeriodTitle, type AnalysisPeriodData } from "../lib/analysis-period";
import { apiFetch } from "../lib/portal-api";
import { emptyPostponementSelection, hasPostponementFilters, hasPostponementSelection, postponementOrderKinds, postponementQuery, postponementSorts, readPostponementSelection, unrecordedExecutor, type PostponementSelection } from "../lib/postponement-selection";
import PostponementRegister from "./PostponementRegister";
import type { RecordRow } from "./RecordDrawer";
import type { Chart } from "./RecordTable";
import type { Facet } from "./TableFilters";
import styles from "./postponement-explorer.module.css";

type Result = { records: RecordRow[]; total: number; sourceTotal: number; page: number; pageSize: number; metrics: { label: string; value: number }[]; chart: Chart; facets: Facet[]; period?: AnalysisPeriodData; postponementReview?: { events: number; instruments: number; repeatedInstruments: number; frequency: { events: number; instruments: number }[] } };
type ResponseState = { key: string; baseKey?: string; data?: Result; error?: string };
const count = (value: number) => value.toLocaleString("id-ID");
const executorGroup = "Pelaksana tercatat pada alat";

async function load(query: string, signal: AbortSignal): Promise<Result> {
  const response = await apiFetch("/api/table-view?" + query, { credentials: "same-origin", cache: "no-store", signal });
  const body = await response.json();
  if (!response.ok) throw new Error(body.error ?? "Kejadian belum dapat dimuat.");
  return body;
}

function Bars({ chart, selected, onChoose }: { chart: Chart; selected?: string; onChoose: (value: string) => void }) {
  const named = chart.points.filter(point => !point.remainder);
  const remainder = chart.points.find(point => point.remainder);
  const max = Math.max(1, ...named.map(point => point.value));
  return <>
    <div className={styles.bars}>{named.map(point => <button type="button" key={point.label} className={styles.bar} title={point.label + ": " + count(point.value) + " kejadian"} aria-pressed={selected === point.label} data-filter-group={chart.group} data-filter-value={point.label} onClick={() => onChoose(point.label)}>
      <span className={styles.barLabel}>{point.label}</span><span className={styles.track} aria-hidden="true"><i style={{ width: point.value / max * 100 + "%", background: "#" + (point.color ?? "B77916") }} /></span><strong>{count(point.value)}</strong>
    </button>)}</div>
    {remainder && <p className={styles.remainder}>{named.length} kelompok terbesar · {remainder.label}: <strong>{count(remainder.value)} kejadian</strong>. {chart.group === executorGroup ? "Cari nama untuk melihat pelaksana lainnya." : "Seluruh kejadian tetap tersedia di daftar."}</p>}
  </>;
}

export default function PostponementExplorer({ page, lab, year, initialSelection, onChooseLab }: { page: AnalysisPage; lab: string; year: string; initialSelection?: string; onChooseLab: (field: string) => void }) {
  const router = useRouter();
  const registerOption = page.charts.find(option => option.preview === "postponement-register")!;
  const [applied, setApplied] = useState(() => readPostponementSelection(initialSelection));
  const [draft, setDraft] = useState(applied);
  const [number, setNumber] = useState(1);
  const [size, setSize] = useState(10);
  const [revision, setRevision] = useState(0);
  const [result, setResult] = useState<ResponseState>({ key: "" });
  const [comparisons, setComparisons] = useState<{ key: string; data?: Result[]; error?: string }>({ key: "" });
  const query = new URLSearchParams(Object.entries(analysisSource(registerOption, lab, year)).map(([key, value]) => [key, String(value)]));
  postponementQuery(applied).forEach((value, key) => query.set(key, value));
  const baseQuery = query.toString();
  query.set("group", executorGroup); query.set("page", String(number)); query.set("pageSize", String(size));
  const recordQuery = query.toString();
  useEffect(() => {
    const controller = new AbortController();
    load(recordQuery, controller.signal).then(data => { if (!controller.signal.aborted) setResult({ key: recordQuery, baseKey: baseQuery, data }); }).catch(cause => { if (!controller.signal.aborted) setResult({ key: recordQuery, error: cause.message }); });
    return () => controller.abort();
  }, [baseQuery, recordQuery, revision]);
  useEffect(() => {
    const controller = new AbortController();
    Promise.all(["Bidang", "Kelompok Alasan"].map(group => { const request = new URLSearchParams(baseQuery); request.set("group", group); request.set("pageSize", "5"); return load(request.toString(), controller.signal); }))
      .then(data => { if (!controller.signal.aborted) setComparisons({ key: baseQuery, data }); }).catch(cause => { if (!controller.signal.aborted) setComparisons({ key: baseQuery, error: cause.message }); });
    return () => controller.abort();
  }, [baseQuery, revision]);
  const current = result.key === recordQuery ? result : undefined;
  const data = current?.data;
  const cohortData = result.baseKey === baseQuery ? result.data : undefined;
  const listData = data ?? cohortData;
  const charts = comparisons.key === baseQuery ? comparisons : undefined;
  const options = (label: string) => result.data?.facets.find(facet => facet.label === label)?.options ?? [];
  const choose = (selection: PostponementSelection) => {
    setDraft(selection); setApplied(selection); setNumber(1);
    const next = new URLSearchParams({ year });
    if (lab) next.set("lab", lab);
    if (registerOption.source.directorate !== undefined) next.set("directorate", String(registerOption.source.directorate));
    if (hasPostponementSelection(selection)) next.set("explore", JSON.stringify(selection));
    router.replace(analysisPath(page) + "?" + next, { scroll: false });
  };
  const apply = (event: FormEvent) => {
    event.preventDefault();
    choose({ ...draft, name: draft.name.trim() });
  };
  const href = (group: string) => {
    const option = page.charts.find(item => item.source.direction === "postponed" && item.group === group) ?? registerOption;
    const path = analysisDetailPath(page, option, lab, year);
    return path + (hasPostponementSelection(applied) ? "&explore=" + encodeURIComponent(JSON.stringify(applied)) : "");
  };
  const busy = !current;
  const pagination = cohortData && <nav className={styles.pagination} aria-label="Halaman kejadian pengunduran">
    <label>Baris per halaman<select value={size} onChange={event => { setSize(Number(event.target.value)); setNumber(1); }}><option value="10">10</option><option value="25">25</option><option value="50">50</option></select></label>
    <span role="status">{busy ? "Memuat halaman…" : (cohortData.total ? count((cohortData.page - 1) * cohortData.pageSize + 1) + "–" + count(Math.min(cohortData.page * cohortData.pageSize, cohortData.total)) : "0") + " dari " + count(cohortData.total) + " kejadian"}</span>
    <div><button type="button" aria-label="Halaman kejadian sebelumnya" disabled={cohortData.page <= 1 || busy} onClick={() => setNumber(cohortData.page - 1)}><ChevronLeft size={16} /></button><label>Halaman<select aria-label="Halaman kejadian" value={cohortData.page} disabled={busy} onChange={event => setNumber(Number(event.target.value))}>{Array.from({ length: Math.max(1, Math.ceil(cohortData.total / cohortData.pageSize)) }, (_, i) => <option key={i + 1} value={i + 1}>{i + 1}</option>)}</select></label><span>/ {Math.max(1, Math.ceil(cohortData.total / cohortData.pageSize))}</span><button type="button" aria-label="Halaman kejadian berikutnya" disabled={cohortData.page * cohortData.pageSize >= cohortData.total || busy} onClick={() => setNumber(cohortData.page + 1)}><ChevronRight size={16} /></button></div>
  </nav>;
  const footer = (group: string) => <Link className={styles.footer} href={href(group)}><Table2 size={15} aria-hidden="true" />Lihat data<ArrowRight size={14} aria-hidden="true" /></Link>;
  const card = (group: string, title: string, response?: Result, error?: string) => <article className={styles.card + (group === executorGroup ? " " + styles.wide : "")} data-chart={group === executorGroup ? "postponed-executors" : "postponed-" + group} aria-busy={!response && !error} aria-label={title}>
    <h3>{analysisPeriodTitle(title, response?.period, year)}</h3>
    <div className={styles.visual}>{error ? <p role="alert">{error}</p> : !response ? <p role="status">Memuat grafik…</p> : response.total === 0 ? <p>Tidak ada kejadian sesuai filter.</p> : <Bars chart={response.chart} selected={group === executorGroup ? applied.executor === unrecordedExecutor ? "Tidak tercatat" : applied.executor : group === "Kelompok Alasan" ? applied.reason : undefined} onChoose={value => {
      if (group === "Bidang") {
        const fields: Record<string, string> = { "Massa": "massa", "Panjang": "panjang", "Akustik dan Vibrasi": "akustik", "Radiasi Pengion": "radiasipengion", "Biologi": "biologi", "Suhu": "suhu", "Kelistrikan": "kelistrikan", "Waktu dan Frekuensi": "waktu&frekuensi", "PR": "pr", "Metkim": "metkim" };
        if (fields[value]) onChooseLab(fields[value]);
      } else {
        const key = group === executorGroup ? "executor" : "reason";
        const chosen = value === "Tidak tercatat" ? unrecordedExecutor : value;
        choose({ ...applied, [key]: applied[key] === chosen ? "" : chosen, ...(key === "executor" ? { name: "" } : {}) });
      }
    }} />}</div>
    {group === "Kelompok Alasan" && <p className={styles.note}>Kelompok merupakan olahan kata kunci; teks alasan asli ada pada rincian kejadian.</p>}
    {group === executorGroup && <p className={styles.note}>Satu kelompok dapat berisi beberapa nama yang tercatat pada alat yang sama. Nama pengubah target belum tersedia.</p>}
    {footer(group)}
  </article>;
  return <section className={styles.explorer} aria-label="Jelajahi pengunduran target selesai">
    <p className={styles.selectionNote}>Snapshot tersimpan · tahun tanggal perubahan. Selisih memakai hari kalender; cutoff resmi belum tersedia. Filter jenis order, pelaksana dan alasan di bawah hanya menyaring kejadian pengunduran.</p>
    <form className={styles.filters} onSubmit={apply}>
      <div className={styles.mainFilters}>
        <label>Jenis order<select value={draft.orderKind} onChange={event => choose({ ...draft, orderKind: event.target.value })}><option value="">Semua order</option>{postponementOrderKinds.filter(kind => kind === draft.orderKind || options("Jenis Order").some(option => option.value === kind)).map(kind => <option key={kind} value={kind}>{kind}</option>)}</select></label>
        <label>Cari nama pelaksana<input type="search" value={draft.name} maxLength={120} placeholder="Ketik sebagian nama…" onChange={event => setDraft({ ...draft, name: event.target.value, executor: "" })} /></label>
        <label>Urutkan<select value={draft.sort} onChange={event => choose({ ...draft, sort: event.target.value })}>{postponementSorts.map(item => <option key={item.value} value={item.value}>{item.label}</option>)}</select></label>
        <div className={styles.actions}><button type="submit">Cari</button><button type="button" aria-label="Reset filter kejadian" onClick={() => choose({ ...emptyPostponementSelection })}><RotateCcw size={15} aria-hidden="true" />Reset</button></div>
      </div>
      {(applied.executor || applied.reason) && <div className={styles.chartFilters} aria-label="Pilihan dari grafik">{(["executor", "reason"] as const).filter(key => applied[key]).map(key => <button type="button" key={key} aria-label={"Hapus pilihan " + (key === "executor" ? "pelaksana" : "alasan")} onClick={() => choose({ ...applied, [key]: "" })}>{key === "executor" ? "Pelaksana: " : "Alasan: "}{applied[key] === unrecordedExecutor ? "Tidak tercatat" : applied[key]}<X size={14} aria-hidden="true" /></button>)}</div>}
    </form>
    <div aria-live="polite" aria-atomic="true"><dl className={styles.metrics}>{(cohortData?.metrics ?? [{ label: "Kejadian pengunduran target" }, { label: "Alat terdampak" }, { label: "Alasan belum rinci" }, { label: "Alasan umum" }]).map(metric => <div key={metric.label}><dt>{metric.label}</dt><dd>{"value" in metric ? count(metric.value as number) : "…"}</dd></div>)}</dl><p className={styles.selectionNote}>{cohortData ? hasPostponementFilters(applied) ? count(cohortData.total) + " dari " + count(cohortData.sourceTotal) + " kejadian sesuai filter. Grafik dan daftar menggunakan pilihan yang sama." : "Klik bar untuk menyaring kejadian, atau gunakan filter di atas." : current?.error ?? "Memuat kejadian…"}</p></div>
    {current?.error && <p role="alert" className={styles.notice}>{current.error} <button type="button" onClick={() => { setResult({ key: "" }); setComparisons({ key: "" }); setRevision(revision + 1); }}>Coba lagi</button></p>}
    <div className={styles.grid}>
      {card("Bidang", "Kejadian pengunduran target menurut laboratorium", charts?.data?.[0], charts?.error)}
      {card("Kelompok Alasan", "Kelompok alasan pengunduran target (olahan)", charts?.data?.[1], charts?.error)}
      {card(executorGroup, "Pengunduran target menurut pelaksana terkait alat", cohortData, current?.error)}
    </div>
    {cohortData?.postponementReview && <article className={styles.card + " " + styles.lead} data-chart="postponed-frequency" aria-label="Frekuensi pengunduran per alat dalam hasil filter">
      <h3>Frekuensi pengunduran per alat · hasil filter</h3>
      <p className={styles.note}><strong>{count(cohortData.postponementReview.instruments)} alat pada permohonan</strong> · {count(cohortData.postponementReview.repeatedInstruments)} mengalami lebih dari satu pengunduran dalam hasil ini.</p>
      <div className={styles.visual}><div className={styles.bars}>{cohortData.postponementReview.frequency.length ? cohortData.postponementReview.frequency.map(bin => <div className={styles.bar + " " + styles.frequencyBar} key={bin.events} title={`${bin.events} kejadian per alat: ${count(bin.instruments)} alat`}>
        <span>{count(bin.events)} kali</span><span className={styles.track} aria-hidden="true"><i style={{ width: `${bin.instruments / Math.max(1, ...cohortData.postponementReview!.frequency.map(value => value.instruments)) * 100}%`, background: "#056992" }} /></span><strong>{count(bin.instruments)}</strong>
      </div>) : <p>Tidak ada kejadian sesuai filter.</p>}</div></div>
      <p className={styles.note}>Angka batang adalah jumlah entri alat pada satu permohonan, bukan alat fisik unik atau nomor order. Frekuensi mencakup semua hasil filter, termasuk halaman lain; memilih alasan/pelaksana dapat mengurangi hitungan ini. Frekuensi seluruh riwayat tersimpan tersedia terpisah pada Rincian. Penambahan target tidak dijumlahkan sebagai keterlambatan aktual.</p>
      {footer(executorGroup)}
    </article>}
    <article className={styles.card + " " + styles.lead} data-chart={registerOption.id} data-visual-type="register" aria-busy={busy}>
      <h3>{analysisPeriodTitle(registerOption.title, cohortData?.period, year)}</h3>
      <div className={styles.register} aria-busy={busy} inert={busy}>{listData ? <PostponementRegister key={data ? recordQuery : result.key} rows={listData.records} total={listData.total} start={(listData.page - 1) * listData.pageSize} /> : <p role={current?.error ? "alert" : "status"}>{current?.error ?? "Memuat daftar kejadian…"}</p>}</div>
      {pagination}
      {cohortData?.period?.lastDate && <p className={styles.note}>Sumber: snapshot SPARTA · tanggal perubahan terakhir yang teramati {new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(cohortData.period.lastDate + "T00:00:00Z"))}; bukan cutoff resmi sumber.</p>}
      {footer(executorGroup)}
    </article>
  </section>;
}

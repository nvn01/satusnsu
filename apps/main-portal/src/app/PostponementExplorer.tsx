"use client";

import { useEffect, useState, type FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowRight, ChevronLeft, ChevronRight, RotateCcw, Table2, X } from "lucide-react";
import { analysisDetailPath, analysisPath, analysisSource, type AnalysisPage } from "../lib/analysis-pages";
import { analysisPeriodTitle, type AnalysisPeriodData } from "../lib/analysis-period";
import { apiFetch } from "../lib/portal-api";
import { emptyPostponementSelection, hasPostponementFilters, hasPostponementSelection, postponementOrderKinds, postponementQuery, postponementSorts, readPostponementSelection, unrecordedExecutor, type PostponementSelection } from "../lib/postponement-selection";
import type { PostponementPersonCount, PostponementReview } from "../lib/postponement-types";
import PostponementRegister from "./PostponementRegister";
import type { RecordRow } from "./RecordDrawer";
import type { Facet } from "./TableFilters";
import styles from "./postponement-explorer.module.css";

type Result = { records: RecordRow[]; total: number; sourceTotal: number; page: number; pageSize: number; facets: Facet[]; period?: AnalysisPeriodData; postponementReview?: PostponementReview; postponementExecutors?: PostponementPersonCount[] };
type ResponseState = { key: string; baseKey?: string; data?: Result; error?: string };
const count = (value: number) => value.toLocaleString("id-ID");
const personGroup = "Pelaksana individu", stageGroup = "Indikasi tahap saat pengunduran";

async function load(query: string, signal: AbortSignal): Promise<Result> {
  const response = await apiFetch("/api/table-view?" + query, { credentials: "same-origin", cache: "no-store", signal });
  const body = await response.json();
  if (!response.ok) throw new Error(body.error ?? "Kejadian belum dapat dimuat.");
  return body;
}

function Bars({ rows, selected, maximum, onChoose }: { rows: { id: string; label: string; value: number; uncertain?: boolean }[]; selected: string; maximum?: number; onChoose: (id: string) => void }) {
  const max = maximum ?? Math.max(1, ...rows.map(row => row.value));
  return <div className={styles.bars}>{rows.map(row => <button type="button" key={row.id} className={styles.bar} aria-label={row.label + ": " + count(row.value) + " kejadian"} aria-pressed={selected === row.id} data-filter-value={row.id} data-uncertain={row.uncertain || undefined} onClick={() => onChoose(row.id)}>
    <span className={styles.barLabel}>{row.label}</span><span className={styles.track} aria-hidden="true"><i style={{ width: row.value / max * 100 + "%" }} /></span><strong>{count(row.value)}</strong>
  </button>)}</div>;
}

export default function PostponementExplorer({ page, lab, year, initialSelection }: { page: AnalysisPage; lab: string; year: string; initialSelection?: string }) {
  const router = useRouter();
  const registerOption = page.charts.find(option => option.preview === "postponement-register")!;
  const [applied, setApplied] = useState(() => readPostponementSelection(initialSelection));
  const [draft, setDraft] = useState(applied);
  const [number, setNumber] = useState(1), [size, setSize] = useState(10), [revision, setRevision] = useState(0);
  const [showPeople, setShowPeople] = useState(false);
  const [result, setResult] = useState<ResponseState>({ key: "" });
  const query = new URLSearchParams(Object.entries(analysisSource(registerOption, lab, year)).map(([key, value]) => [key, String(value)]));
  postponementQuery(applied).forEach((value, key) => query.set(key, value));
  const baseQuery = query.toString();
  query.set("group", personGroup); query.set("page", String(number)); query.set("pageSize", String(size));
  const recordQuery = query.toString();
  useEffect(() => {
    const controller = new AbortController();
    load(recordQuery, controller.signal).then(data => { if (!controller.signal.aborted) setResult({ key: recordQuery, baseKey: baseQuery, data }); }).catch(cause => { if (!controller.signal.aborted) setResult({ key: recordQuery, error: cause.message }); });
    return () => controller.abort();
  }, [baseQuery, recordQuery, revision]);
  const current = result.key === recordQuery ? result : undefined;
  const data = current?.data, cohortData = result.baseKey === baseQuery ? result.data : undefined;
  const listData = data ?? cohortData, review = cohortData?.postponementReview;
  const peopleOptions = result.data?.postponementExecutors ?? [];
  const options = (label: string) => result.data?.facets.find(facet => facet.label === label)?.options ?? [];
  const choose = (selection: PostponementSelection) => {
    setDraft(selection); setApplied(selection); setNumber(1);
    const next = new URLSearchParams({ year });
    if (lab) next.set("lab", lab);
    if (registerOption.source.directorate !== undefined) next.set("directorate", String(registerOption.source.directorate));
    if (hasPostponementSelection(selection)) next.set("explore", JSON.stringify(selection));
    router.replace(analysisPath(page) + "?" + next, { scroll: false });
  };
  const apply = (event: FormEvent) => { event.preventDefault(); choose({ ...draft, name: draft.name.trim(), query: draft.query.trim() }); };
  const href = (group: string) => {
    const option = page.charts.find(item => item.source.direction === "postponed" && item.group === group) ?? registerOption;
    return analysisDetailPath(page, option, lab, year) + (hasPostponementSelection(applied) ? "&explore=" + encodeURIComponent(JSON.stringify(applied)) : "");
  };
  const footer = (group: string) => <Link className={styles.footer} href={href(group)}><Table2 size={15} aria-hidden="true" />Lihat data & ekspor<ArrowRight size={14} aria-hidden="true" /></Link>;
  const busy = !current;
  const selectedName = applied.person === unrecordedExecutor ? "Identitas belum tersedia" : peopleOptions.find(person => person.id === applied.person)?.name ?? applied.person;
  const people = review?.executors ?? [], visiblePeople = showPeople ? people : people.slice(0, 8);
  const stages = review?.stages ?? [], stageMax = Math.max(1, ...stages.map(stage => stage.events));
  const knownStages = stages.filter(stage => stage.certain), uncertainStages = stages.filter(stage => !stage.certain);
  const stageRows = (values: typeof stages) => values.map(stage => ({ id: stage.code, label: stage.label, value: stage.events, uncertain: !stage.certain }));
  const stageName = stages.find(stage => stage.code === applied.stage)?.label ?? applied.stage;
  const choosePerson = (person: string) => choose({ ...applied, person: applied.person === person ? "" : person, executor: "", name: "" });
  const chooseStage = (stage: string) => choose({ ...applied, stage: applied.stage === stage ? "" : stage });
  const noData = <p className={styles.empty}>Tidak ada kejadian sesuai filter.</p>;
  return <section className={styles.explorer} aria-label="Jelajahi pengunduran target selesai">
    <p className={styles.selectionNote}>Jumlah kejadian target dimundurkan · tahun tanggal perubahan · snapshot SPARTA tersimpan. Relasi pelaksana adalah penugasan pada permohonan, bukan bukti siapa yang mengubah target.</p>
    <form className={styles.filters} onSubmit={apply}>
      <div className={styles.mainFilters}>
        <label>Pelaksana individu<select value={draft.person} onChange={event => choose({ ...draft, person: event.target.value, executor: "", name: "" })}><option value="">Semua pelaksana</option>{peopleOptions.map(person => <option key={person.id} value={person.id}>{person.name}</option>)}<option value={unrecordedExecutor}>Identitas pelaksana belum tersedia</option></select></label>
        <label>Cari kejadian<input type="search" value={draft.query} maxLength={120} placeholder="Order, alat, alasan, atau field sumber…" onChange={event => setDraft({ ...draft, query: event.target.value })} /></label>
        <div className={styles.actions}><button type="submit">Cari</button><button type="button" aria-label="Reset filter kejadian" onClick={() => choose({ ...emptyPostponementSelection })}><RotateCcw size={15} aria-hidden="true" />Reset</button></div>
      </div>
      <details className={styles.advanced}><summary>Filter lanjutan</summary><div>
        <label>Jenis order<select value={draft.orderKind} onChange={event => choose({ ...draft, orderKind: event.target.value })}><option value="">Semua order</option>{postponementOrderKinds.map(kind => <option key={kind} value={kind}>{kind}</option>)}</select></label>
        <label>Kelompok alasan (olahan)<select value={draft.reason} onChange={event => choose({ ...draft, reason: event.target.value })}><option value="">Semua alasan</option>{options("Kelompok Alasan").map(option => <option key={option.value} value={option.value}>{option.value || "Belum diisi"}</option>)}</select></label>
        <label>Cari nama pelaksana<input type="search" value={draft.name} maxLength={120} placeholder="Sebagian nama…" onChange={event => setDraft({ ...draft, name: event.target.value, person: "", executor: "" })} /></label>
        <label>Urutkan kejadian<select value={draft.sort} onChange={event => choose({ ...draft, sort: event.target.value })}>{postponementSorts.map(item => <option key={item.value} value={item.value}>{item.label}</option>)}</select></label>
      </div></details>
      {(applied.person || applied.stage || applied.executor || applied.reason) && <div className={styles.chartFilters} aria-label="Pilihan aktif">{(["person", "stage", "executor", "reason"] as const).filter(key => applied[key]).map(key => <button type="button" key={key} aria-label={"Hapus pilihan " + ({ person: "pelaksana", stage: "tahap", executor: "kelompok pelaksana lama", reason: "alasan" }[key])} onClick={() => choose({ ...applied, [key]: "" })}>{key === "person" ? "Pelaksana: " + selectedName : key === "stage" ? "Tahap: " + stageName : key === "reason" ? "Alasan: " + applied.reason : "Kelompok lama: " + applied.executor}<X size={14} aria-hidden="true" /></button>)}</div>}
    </form>
    <div aria-live="polite" aria-atomic="true">
      <dl className={styles.metrics}><div><dt>Kejadian pengunduran target</dt><dd>{review ? count(review.events) : "…"}</dd></div><div><dt>Entri alat pada permohonan</dt><dd>{review ? count(review.instruments) : "…"}</dd></div></dl>
      <p className={styles.selectionNote}>{review ? <>{count(review.executors.length)} pelaksana terkait · {count(review.sharedEvents)} kejadian bersama · indikasi satu tahap pada {count(review.boundedStageEvents)} dari {count(review.events)} kejadian.{hasPostponementFilters(applied) && <> Hasil disaring dari {count(cohortData!.sourceTotal)} kejadian dalam tahun/lab ini.</>}</> : current?.error ?? "Memuat kejadian…"}</p>
    </div>
    {current?.error && <p role="alert" className={styles.notice}>{current.error} <button type="button" onClick={() => { setResult({ key: "" }); setRevision(revision + 1); }}>Coba lagi</button></p>}
    <div className={styles.grid}>
      <article className={styles.card} data-chart="postponed-executors" aria-label="Kejadian pengunduran per pelaksana individu" aria-busy={!cohortData && !current?.error}>
        <h3>{analysisPeriodTitle("Pengunduran per pelaksana individu", cohortData?.period, year)}</h3>
        <p className={styles.note}>Jumlah kejadian pada pekerjaan terkait setiap orang. Klik nama untuk melihat tahap dan kejadian pembentuknya.</p>
        <div className={styles.visual}>{!review ? <p role="status">{current?.error ?? "Memuat grafik…"}</p> : !review.events ? noData : <>
          <Bars rows={visiblePeople.map(person => ({ id: person.id, label: person.name, value: person.events }))} selected={applied.person} onChoose={choosePerson} />
          {people.length > 8 && <button type="button" className={styles.showMore} aria-expanded={showPeople} onClick={() => setShowPeople(!showPeople)}>{showPeople ? "Tampilkan 8 teratas" : "Tampilkan semua " + count(people.length) + " pelaksana"}</button>}
          {review.unidentifiedEvents > 0 && <Bars rows={[{ id: unrecordedExecutor, label: "Identitas pelaksana belum tersedia", value: review.unidentifiedEvents, uncertain: true }]} maximum={Math.max(1, ...people.map(person => person.events), review.unidentifiedEvents)} selected={applied.person} onChoose={choosePerson} />}
        </>}</div>
        <p className={styles.note}>{review ? <>{count(review.sharedEvents)} kejadian terkait beberapa pelaksana; {count(review.personEventPairs)} pasangan kejadian–pelaksana. </> : null}Satu kejadian dihitung sekali per ID pelaksana. Jumlah antarbatang tidak boleh dijumlahkan sebagai kejadian unik.</p>
        {footer(personGroup)}
      </article>
      <article className={styles.card} data-chart="postponed-stages" aria-label="Indikasi tahap saat target dimundurkan" aria-busy={!cohortData && !current?.error}>
        <h3>Indikasi tahap saat target dimundurkan</h3>
        <p className={styles.note}>Dari tanggal perubahan di antara dua milestone bertetangga pada snapshot. Bukan status telat resmi atau bukti penyebab.</p>
        <div className={styles.visual}>{!review ? <p role="status">{current?.error ?? "Memuat grafik…"}</p> : !review.events ? noData : <>
          <Bars rows={stageRows(knownStages)} maximum={stageMax} selected={applied.stage} onChoose={chooseStage} />
          {uncertainStages.length > 0 && <div className={styles.uncertain}><h4>Tahap belum dapat dipastikan · {count(review.events - review.boundedStageEvents)} kejadian</h4><Bars rows={stageRows(uncertainStages)} maximum={stageMax} selected={applied.stage} onChoose={chooseStage} /></div>}
        </>}</div>
        <p className={styles.note}>Registrasi/konfirmasi sebelum penerimaan lab belum dapat dipilah pasti. Tanggal sama tidak menyediakan jam; tanggal kosong tidak dianggap nol. Dasar tanggal dan pemetaan peran sementara ada di Rincian.</p>
        {footer(stageGroup)}
      </article>
    </div>
    <article className={styles.card + " " + styles.lead} data-chart={registerOption.id} data-visual-type="register" aria-busy={busy}>
      <h3>{analysisPeriodTitle("Kejadian pengunduran target", cohortData?.period, year)}</h3>
      <div className={styles.register} aria-busy={busy} inert={busy}>{listData ? <PostponementRegister key={data ? recordQuery : result.key} rows={listData.records} total={listData.total} start={(listData.page - 1) * listData.pageSize} /> : <p role={current?.error ? "alert" : "status"}>{current?.error ?? "Memuat daftar kejadian…"}</p>}</div>
      {cohortData && <nav className={styles.pagination} aria-label="Halaman kejadian pengunduran">
        <label>Baris per halaman<select value={size} onChange={event => { setSize(Number(event.target.value)); setNumber(1); }}><option value="10">10</option><option value="25">25</option><option value="50">50</option></select></label>
        <span role="status">{busy ? "Memuat halaman…" : (cohortData.total ? count((cohortData.page - 1) * cohortData.pageSize + 1) + "–" + count(Math.min(cohortData.page * cohortData.pageSize, cohortData.total)) : "0") + " dari " + count(cohortData.total) + " kejadian"}</span>
        <div><button type="button" aria-label="Halaman kejadian sebelumnya" disabled={cohortData.page <= 1 || busy} onClick={() => setNumber(cohortData.page - 1)}><ChevronLeft size={16} /></button><label>Halaman<select aria-label="Halaman kejadian" value={cohortData.page} disabled={busy} onChange={event => setNumber(Number(event.target.value))}>{Array.from({ length: Math.max(1, Math.ceil(cohortData.total / cohortData.pageSize)) }, (_, i) => <option key={i + 1} value={i + 1}>{i + 1}</option>)}</select></label><span>/ {Math.max(1, Math.ceil(cohortData.total / cohortData.pageSize))}</span><button type="button" aria-label="Halaman kejadian berikutnya" disabled={cohortData.page * cohortData.pageSize >= cohortData.total || busy} onClick={() => setNumber(cohortData.page + 1)}><ChevronRight size={16} /></button></div>
      </nav>}
      {cohortData?.period?.lastDate && <p className={styles.note}>Sumber: snapshot SPARTA · tanggal perubahan terakhir yang teramati {new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(cohortData.period.lastDate + "T00:00:00Z"))}; bukan cutoff resmi sumber. Selisih memakai hari kalender.</p>}
      {footer(personGroup)}
    </article>
    <details className={styles.supporting} data-chart="postponed-frequency"><summary>Analisis pendukung · frekuensi per alat</summary>
      {review && <><p><strong>{count(review.instruments)} entri alat</strong> · {count(review.repeatedInstruments)} mengalami lebih dari satu pengunduran dalam hasil filter.</p><div className={styles.frequency}>{review.frequency.map(bin => <span key={bin.events}><strong>{count(bin.events)} kali</strong> · {count(bin.instruments)} entri alat</span>)}</div><p>Seluruh hasil filter, termasuk halaman lain. Frekuensi sepanjang riwayat tersimpan tersedia terpisah pada Rincian; bukan alat fisik unik lintas pendaftaran.</p></>}
    </details>
  </section>;
}

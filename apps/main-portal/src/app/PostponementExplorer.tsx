"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArrowUpRight, RotateCcw, X } from "lucide-react";
import { analysisDetailPath, analysisPath, analysisSource, type AnalysisPage } from "../lib/analysis-pages";
import { apiFetch } from "../lib/portal-api";
import { emptyPostponementSelection, hasPostponementSelection, postponementFilterChips, postponementQuery, readPostponementSelection, unrecordedExecutor, type PostponementSelection } from "../lib/postponement-selection";
import { insightNumber as count, medianInsight, monthLabel, monthlyInsight, personInsight, stageInsight, stageLabels } from "../lib/postponement-insights";
import type { PostponementPersonCount, PostponementReview } from "../lib/postponement-types";
import { ExtensionPlot, MonthlyPlot, PeoplePlot, StageComposition, StagePlot } from "./PostponementCharts";
import styles from "./postponement-explorer.module.css";

type Result = { sourceTotal: number; postponementReview?: PostponementReview; postponementExecutors?: PostponementPersonCount[] };
type ResponseState = { key: string; data?: Result; error?: string };
const dateLabel = (value: string) => new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(value + "T00:00:00Z"));

export default function PostponementExplorer({ page, lab, year, initialSelection, laboratories, years, onScopeChange }: {
  page: AnalysisPage; lab: string; year: string; initialSelection?: string;
  laboratories: readonly { field: string; label: string }[]; years: string[];
  onScopeChange: (lab: string, year: string) => void;
}) {
  const router = useRouter();
  const registerOption = page.charts.find(option => option.preview === "postponement-register")!;
  const [applied, setApplied] = useState(() => readPostponementSelection(initialSelection));
  const [showPeople, setShowPeople] = useState(false), [revision, setRevision] = useState(0);
  const [result, setResult] = useState<ResponseState>({ key: "" });
  const query = new URLSearchParams(Object.entries(analysisSource(registerOption, lab, year)).map(([key, value]) => [key, String(value)]));
  postponementQuery(applied).forEach((value, key) => query.set(key, value));
  query.set("group", "Pelaksana individu"); query.set("pageSize", "5");
  const queryString = query.toString();
  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/table-view?" + queryString, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Insight belum dapat dimuat."); return body as Result; })
      .then(data => { if (!controller.signal.aborted) setResult({ key: queryString, data }); })
      .catch(cause => { if (!controller.signal.aborted) setResult({ key: queryString, error: cause.message }); });
    return () => controller.abort();
  }, [queryString, revision]);
  const current = result.key === queryString ? result : undefined, review = current?.data?.postponementReview;
  const peopleOptions = current?.data?.postponementExecutors ?? [];
  const choose = (selection: PostponementSelection, nextLab = lab, nextYear = year) => {
    setApplied(selection); onScopeChange(nextLab, nextYear);
    const next = new URLSearchParams({ year: nextYear });
    if (nextLab) next.set("lab", nextLab);
    if (registerOption.source.directorate !== undefined) next.set("directorate", String(registerOption.source.directorate));
    if (hasPostponementSelection(selection)) next.set("explore", JSON.stringify(selection));
    router.replace(analysisPath(page) + "?" + next, { scroll: false });
  };
  const detailHref = analysisDetailPath(page, registerOption, lab, year) + (hasPostponementSelection(applied) ? "&explore=" + encodeURIComponent(JSON.stringify(applied)) : "");
  const selectedPerson = peopleOptions.find(person => person.id === applied.person);
  const chips = postponementFilterChips(applied, selectedPerson?.name ?? "", stageLabels[applied.stage]);
  const people = review?.executors ?? [], visiblePeople = showPeople ? people : people.slice(0, 8);
  const empty = <p className={styles.empty}>{current?.error ? "Grafik belum dapat dimuat." : review ? "Tidak ada kejadian sesuai filter." : "Memuat insight…"}</p>;
  const repeatedPercent = review?.instruments ? review.repeatedInstruments / review.instruments * 100 : null;
  const period = review?.firstDate && review.lastDate ? "Catatan " + dateLabel(review.firstDate) + "–" + dateLabel(review.lastDate) : review ? review.events ? "Tanggal kejadian belum tersedia" : "Tidak ada catatan pada filter ini" : "Memuat periode catatan…";
  return <section className={styles.explorer} data-tat-executive="v2" aria-label="Insight pengunduran target layanan">
    <header className={styles.heading}><div><h1>Pengunduran target layanan</h1><p>{period}</p></div><Link className={styles.detailLink} href={detailHref}>Detail data &amp; ekspor<ArrowUpRight size={16} aria-hidden="true" /></Link></header>
    <div className={styles.controls} aria-label="Filter insight">
      <label>Tahun<select aria-label="Tahun ringkasan" value={year} onChange={event => choose(applied, lab, event.target.value)}><option value="0">Semua tahun</option>{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label>
      <label>Laboratorium<select aria-label="Laboratorium SNSU" value={lab} onChange={event => choose(applied, event.target.value)}><option value="">Semua laboratorium</option>{laboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>
      <label>Pelaksana<select aria-label="Pelaksana individu" value={applied.person} disabled={!review} onChange={event => choose({ ...applied, person: event.target.value, executor: "", name: "" })}><option value="">Semua pelaksana</option>{peopleOptions.map(person => <option key={person.id} value={person.id}>{person.name}</option>)}{applied.person && applied.person !== unrecordedExecutor && !selectedPerson && <option value={applied.person}>ID {applied.person}</option>}<option value={unrecordedExecutor}>Identitas belum tersedia</option></select></label>
    </div>
    {chips.length > 0 && <div className={styles.chips} aria-label="Pilihan aktif">{chips.map(chip => <button type="button" key={chip.key} aria-label={"Hapus " + chip.label} onClick={() => choose({ ...applied, [chip.key]: emptyPostponementSelection[chip.key] })}>{chip.label}<X size={14} aria-hidden="true" /></button>)}<button type="button" className={styles.reset} onClick={() => choose({ ...emptyPostponementSelection })}><RotateCcw size={14} aria-hidden="true" />Reset semua</button></div>}
    {current?.error && <p role="alert" className={styles.notice}>{current.error} <button type="button" onClick={() => setRevision(revision + 1)}>Coba lagi</button></p>}
    <dl className={styles.metrics} aria-live="polite" aria-atomic="true">
      <div><dt>Kejadian pengunduran</dt><dd>{review ? count(review.events) : "…"}</dd></div>
      <div><dt>Entri alat terdampak</dt><dd>{review ? count(review.instruments) : "…"}</dd></div>
      <div><dt>Entri berulang{repeatedPercent !== null && <span> · {count(repeatedPercent)}%</span>}</dt><dd>{review ? count(review.repeatedInstruments) : "…"}</dd></div>
      <div><dt>Median tambahan target</dt><dd>{!review ? "…" : review.medianExtensionDays == null ? "—" : "+" + count(review.medianExtensionDays) + " hari"}</dd></div>
    </dl>
    <div className={styles.canvas}>
      <article className={styles.panel} data-chart="postponed-stages"><h2>{review ? stageInsight(review) : "Indikasi tahap"}</h2>{review?.events ? <><StagePlot stages={review.stages} selected={applied.stage} onChoose={stage => choose({ ...applied, stage: applied.stage === stage ? "" : stage })} /><StageComposition review={review} /></> : empty}</article>
      <article className={styles.panel} data-chart="postponed-executors"><h2>{review ? personInsight(people) : "Pelaksana terkait"}</h2>{people.length ? <><PeoplePlot people={visiblePeople} selected={applied.person} onChoose={person => choose({ ...applied, person: applied.person === person ? "" : person, executor: "", name: "" })} /><div className={styles.peopleFoot}><span>{count(visiblePeople.length)} dari {count(people.length)} pelaksana</span>{people.length > 8 && <button type="button" aria-expanded={showPeople} onClick={() => setShowPeople(!showPeople)}>{showPeople ? "Tampilkan 8 teratas" : "Lihat semua " + count(people.length)}</button>}</div><p className={styles.note}>Satu kejadian bisa terkait beberapa orang; jumlah per orang bisa bertumpang tindih.</p></> : review?.events ? <p className={styles.empty}>Identitas pelaksana belum tersedia.</p> : empty}{!!review?.unidentifiedEvents && <p className={styles.note}>{count(review.unidentifiedEvents)} kejadian tanpa identitas pelaksana.</p>}</article>
      <article className={styles.panel} data-chart="postponed-monthly"><h2>{review ? monthlyInsight(review) : "Tren bulanan"}</h2>{review?.monthly?.length ? <><MonthlyPlot review={review} /><p className={styles.note}>{review.lastMonthPartial ? <>{monthLabel(review.lastDate.slice(0, 7), true)}: catatan sampai {dateLabel(review.lastDate)}; belum merupakan bulan lengkap.</> : "Bulan mengikuti tanggal perubahan target pada catatan tersimpan."}{!!review.undatedEvents && <> {count(review.undatedEvents)} kejadian tanpa tanggal valid.</>}</p></> : review?.events ? <p className={styles.empty}>Tanggal kejadian belum tersedia untuk grafik bulanan.</p> : empty}</article>
      <article className={styles.panel} data-chart="postponed-extension"><h2>{review ? medianInsight(review) : "Besar pengunduran"}</h2>{review?.extensionEvents ? <><ExtensionPlot review={review} /><p className={styles.axisCaption}>Tambahan hari kalender · kelompok rentang</p><p className={styles.note}>Pergeseran target, bukan lama layanan atau pelanggaran SLA.{review.extensionEvents < review.events && <> {count(review.events - review.extensionEvents)} kejadian tanpa selisih positif valid.</>}</p></> : review?.events ? <p className={styles.empty}>Selisih target positif yang valid belum tersedia.</p> : empty}</article>
    </div>
    <footer className={styles.source}><p>Snapshot SPARTA · batas catatan teramati, bukan cutoff resmi sumber.</p><details><summary>Metode &amp; analisis lainnya</summary><div><p>Indikasi tahap berasal dari dua tanggal tahapan berurutan yang membatasi tanggal perubahan. Tanggal sama, kosong atau tidak urut tetap belum pasti. Relasi pelaksana adalah penugasan tersimpan, bukan identitas pengubah atau bukti penyebab.</p><p>Entri berulang dihitung dari entri alat terdampak dalam hasil filter. Median memakai selisih target positif yang valid, dalam hari kalender. Pemetaan sementara verifikasi → penyelia, persetujuan → kepala lab, pengesahan → direktur tersedia bersama bukti tanggal di Detail data.</p>{page.charts.filter(option => option.source.view === "delays").map(option => <Link key={option.id} href={analysisDetailPath(page, option, lab, year)}>{option.title}<ArrowUpRight size={13} aria-hidden="true" /></Link>)}</div></details></footer>
  </section>;
}

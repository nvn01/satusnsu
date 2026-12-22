"use client";
import { WidgetTile } from "./DashboardSettings";

import { useEffect, useState } from "react";
import { useRouter, useSearchParams } from "./PortalRouting";
import { RotateCcw, X } from "lucide-react";
import { analysisPath, analysisSource, type AnalysisPage } from "../lib/analysis-pages";
import { directorAnalysisSource } from "../lib/director-period";
import { analysisCohortContext } from "../lib/customer-type";
import { withServiceContext } from "../lib/service-subscopes";
import { apiFetch } from "../lib/portal-api";
import { emptyPostponementSelection, hasPostponementSelection, postponementFilterChips, postponementQuery, readPostponementSelection, unrecordedExecutor, type PostponementSelection } from "../lib/postponement-selection";
import { insightNumber as count } from "../lib/postponement-insights";
import type { PostponementPersonCount, PostponementReview } from "../lib/postponement-types";
import InsightWidget from "./InsightWidget";
import OverviewBars from "./OverviewBars";
import shared from "./analysis-detail.module.css";
import ServiceStandardDelayInsight from "./ServiceStandardDelayInsight";
import type { RenderScopeFilters } from "./ServiceSubscopes";
import styles from "./postponement-explorer.module.css";

type Result = { sourceTotal: number; postponementReview?: PostponementReview; postponementExecutors?: PostponementPersonCount[] };
type ResponseState = { key: string; data?: Result; error?: string };

export default function PostponementExplorer({ page, lab, year, initialSelection, laboratories, years, widgets, before, onScopeChange, unifiedYear = false, serviceContext, subscopeFilter = false, renderScopeFilters }: {
  page: AnalysisPage; lab: string; year: string; initialSelection?: string; widgets: string[]; before: React.ReactNode;
  laboratories: readonly { field: string; label: string }[]; years: string[]; unifiedYear?: boolean;
  serviceContext?: Record<string, string>; subscopeFilter?: boolean; renderScopeFilters?: RenderScopeFilters;
  onScopeChange: (lab: string, year: string) => void;
}) {
  const router = useRouter();
  const params = useSearchParams();
  const registerOption = page.charts.find(option => option.preview === "postponement-register")!;
  const [applied, setApplied] = useState(() => readPostponementSelection(initialSelection));
  const [showPeople, setShowPeople] = useState(false), [revision, setRevision] = useState(0);
  const [result, setResult] = useState<ResponseState>({ key: "" });
  const source = unifiedYear ? directorAnalysisSource(registerOption, lab, year) : analysisSource(registerOption, lab, year);
  const context = analysisCohortContext(registerOption.source, serviceContext);
  const query = new URLSearchParams(Object.entries({ ...source, ...context }).map(([key, value]) => [key, String(value)]));
  postponementQuery(applied).forEach((value, key) => query.set(key, value));
  query.set("group", "Pelaksana individu"); query.set("pageSize", "5");
  const queryString = query.toString();
  const showExecutors = widgets.includes("executors");
  useEffect(() => {
    if (!showExecutors) return;
    const controller = new AbortController();
    apiFetch("/api/table-view?" + queryString, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Insight belum dapat dimuat."); return body as Result; })
      .then(data => { if (!controller.signal.aborted) setResult({ key: queryString, data }); })
      .catch(cause => { if (!controller.signal.aborted) setResult({ key: queryString, error: cause.message }); });
    return () => controller.abort();
  }, [queryString, revision, showExecutors]);
  const current = result.key === queryString ? result : undefined, review = current?.data?.postponementReview;
  const peopleOptions = current?.data?.postponementExecutors ?? [];
  const choose = (selection: PostponementSelection, nextLab = lab, nextYear = year) => {
    setApplied(selection); onScopeChange(nextLab, nextYear);
    const next = new URLSearchParams({ year: nextYear });
    if (params.get("tat")) next.set("tat", "targets");
    if (nextLab) next.set("lab", nextLab);
    if (registerOption.source.directorate !== undefined) next.set("directorate", String(registerOption.source.directorate));
    if (hasPostponementSelection(selection)) next.set("explore", JSON.stringify(selection));
    router.replace(withServiceContext(analysisPath(page) + "?" + next, nextLab === lab ? context : undefined), { scroll: false });
  };
  const selectedPerson = peopleOptions.find(person => person.id === applied.person);
  const chips = postponementFilterChips(applied, selectedPerson?.name ?? "", "");
  const detail = (group: string) => {
    const option = page.charts.find(chart => chart.source.direction === "postponed" && chart.group === group)!;
    const query = new URLSearchParams({ chart: option.id,year,...(lab ? { lab } : {}) });
    if (option.source.directorate !== undefined) query.set("directorate", String(option.source.directorate));
    if (hasPostponementSelection(applied)) query.set("explore",JSON.stringify(applied));
    return withServiceContext(analysisPath(page) + "?" + query, context);
  };
  const people = review?.executors ?? [], visiblePeople = showPeople ? people : people.slice(0, 8);
  const empty = <p className={styles.empty}>{current?.error ? "Grafik belum dapat dimuat." : review ? "Tidak ada kejadian sesuai filter." : "Memuat insight…"}</p>;
  const hasMonitoring = page.charts.some(option => option.source.metric === "service-standards");
  const peopleTitle = "Pengunduran menurut pelaksana · " + (year === "0" ? "Semua tahun" : year);
  const personLabel = (person: PostponementPersonCount) => people.filter(item => item.name === person.name).length > 1 ? `${person.name} (ID ${person.id})` : person.name;
  const peoplePoints = visiblePeople.map(person => ({ id: person.id, label: personLabel(person), value: person.events }));
  const yearFilter = !unifiedYear && <label className={styles.yearFilter}>Tahun<select aria-label="Tahun ringkasan" value={year} onChange={event => choose(applied, lab, event.target.value)}><option value="0">Semua tahun</option>{years.map(value => <option key={value} value={value}>{value}</option>)}</select></label>;
  const personFilter = showExecutors && <label className={styles.personFilter}>Pelaksana<select aria-label="Pelaksana individu" value={applied.person} disabled={!review} onChange={event => choose({ ...applied, person: event.target.value, executor: "", name: "" })}><option value="">Semua pelaksana</option>{peopleOptions.map(person => <option key={person.id} value={person.id}>{person.name}</option>)}{applied.person && applied.person !== unrecordedExecutor && !selectedPerson && <option value={applied.person}>ID {applied.person}</option>}<option value={unrecordedExecutor}>Identitas belum tersedia</option></select></label>;
  return <section className={styles.explorer} data-tat-executive="widgets" aria-label="Insight pengunduran target layanan">
    {!unifiedYear && <header className={styles.heading}><h1>Pengunduran target layanan</h1></header>}
    {renderScopeFilters ? renderScopeFilters(<>{personFilter}{yearFilter}</>) : <div className={styles.controls} aria-label="Filter insight">
      {yearFilter}
      {!subscopeFilter && <label className={styles.labFilter}>Laboratorium<select aria-label="Laboratorium SNSU" value={lab} onChange={event => choose(applied, event.target.value)}><option value="">Semua laboratorium</option>{laboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>}
      {personFilter}
    </div>}
    {chips.length > 0 && <div className={styles.chips} aria-label="Pilihan aktif">{chips.map(chip => <button type="button" key={chip.key} aria-label={"Hapus " + chip.label} onClick={() => choose({ ...applied, [chip.key]: emptyPostponementSelection[chip.key] })}>{chip.label}<X size={14} aria-hidden="true" /></button>)}<button type="button" className={styles.reset} onClick={() => choose({ ...emptyPostponementSelection })}><RotateCcw size={14} aria-hidden="true" />Reset semua</button></div>}
    {before}
    {showExecutors && current?.error && <p role="alert" className={styles.notice}>{current.error} <button type="button" onClick={() => setRevision(revision + 1)}>Coba lagi</button></p>}
    {widgets.length > 0 && <section className={shared.overviewGroup} aria-label="Monitoring dan perubahan target">
    <h2>Monitoring dan perubahan target</h2>
    <div className={`${shared.overviewGrid} ${shared.smallGrid}`}>
      {widgets.map(id => id === "standards" && !hasMonitoring ? null : <WidgetTile key={id} id={id}>{id === "standards" ? <ServiceStandardDelayInsight key={queryString} year={year} lab={lab}
        blocked={hasPostponementSelection(applied) ? "Monitoring belum mendukung pilihan pengunduran atau pelaksana ini." : context.customerType ? "Monitoring belum mendukung filter pelanggan ini." : ""} /> :
      <InsightWidget key={id} title={peopleTitle} href={detail("Pelaksana individu")} chart="postponed-executors" interactive>
        {people.length ? <><OverviewBars title={peopleTitle} points={peoplePoints} selected={applied.person} onChoose={id => choose({ ...applied, person: applied.person === id ? "" : id, executor: "", name: "" })} />
          <div className={styles.peopleFoot}><span>{count(visiblePeople.length)} dari {count(people.length)} pelaksana</span>{people.length > 8 && <button type="button" aria-expanded={showPeople} onClick={() => setShowPeople(!showPeople)}>{showPeople ? "Tampilkan 8 teratas" : "Lihat semua " + count(people.length)}</button>}</div>
        </> : review?.events ? <p className={styles.empty}>Identitas pelaksana belum tersedia.</p> : empty}
        {review && <><p className={styles.note} data-target-history-summary={review.events}><strong>{count(review.events)} kejadian</strong> pada {count(review.instruments)} entri alat; {count(review.repeatedInstruments)} entri berulang. Menurut tahun perubahan{year === "0" ? " (semua tahun)" : ` ${year}`}.</p>
          <p className={styles.note}>Satu kejadian dapat terkait beberapa pelaksana. Penugasan tidak menetapkan penyebab pengunduran.</p></>}
        {!!review?.unidentifiedEvents && <p className={styles.note}>{count(review.unidentifiedEvents)} kejadian tanpa identitas pelaksana.</p>}
      </InsightWidget>}</WidgetTile>)}
    </div>
    </section>}
  </section>;
}

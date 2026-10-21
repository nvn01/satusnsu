"use client";

import { useState } from "react";
import Link from "next/link";
import { ArrowLeft, ArrowRight } from "lucide-react";
import { laboratoriesFor, scopeLabel, type Directorate } from "../lib/executive-pages";
import { REQUEST_OUTCOME_CHART, type RequestOutcomeContext } from "../lib/request-outcomes";
import RecordTable from "./RecordTable";
import styles from "./request-outcomes.module.css";
import { directorYear, directorPeriodSource } from "../lib/director-period";

export default function RequestOutcomes({ scope, initialYear = "2026", initialLab = "", initialForm = "", detail = false, unifiedYear = false }: { scope: Directorate; initialYear?: string; initialLab?: string; initialForm?: string; detail?: boolean; unifiedYear?: boolean }) {
  const laboratories = laboratoriesFor(scope);
  const [lab, setLab] = useState(laboratories.some(item => item.field === initialLab) ? initialLab : "");
  const [year, setYear] = useState(directorYear(initialYear));
  const [group, setGroup] = useState(initialForm === "reasons" ? "Kelompok alasan sementara" : "Status sumber");
  const [context, setContext] = useState<RequestOutcomeContext>();
  const years = context?.years.map(String) ?? (year === "0" ? [] : [year]);
  const source = { view: "services", metric: "request-outcomes", kind: "kalibrasi", chartType: "bar", directorate: scope, ...directorPeriodSource(year), ...(lab ? { field: lab } : {}) };
  const query = new URLSearchParams({ chart: REQUEST_OUTCOME_CHART, year, ...(scope ? { directorate: scope } : {}), ...(lab ? { lab } : {}), ...(group === "Kelompok alasan sementara" ? { form: "reasons" } : {}) });
  const overviewQuery = new URLSearchParams(query);
  overviewQuery.delete("chart");
  const availableLabs = context ? laboratories.filter(item => context.labs.includes(item.field)) : laboratories;
  return <section className={styles.explorer} aria-label="Penolakan dan pembatalan kalibrasi">
    {detail && <Link className={styles.detailLink} href={`/services/rejections?${overviewQuery}`}><ArrowLeft size={16} aria-hidden="true" />Ringkasan penolakan & pembatalan</Link>}
    <div className={styles.heading}><h2>Penolakan dan pembatalan kalibrasi</h2>{!detail && <Link className={styles.detailLink} href={`/services/rejections?${query}`}>Lihat data <ArrowRight size={16} aria-hidden="true" /></Link>}</div>
    <p className={styles.intro}>Tinjau status sumber dan alasan yang dicatat untuk setiap pendaftaran. Alasan administratif, pelanggan, kapasitas, alat dan kemampuan lab dibedakan.</p>
    <div className={styles.controls}>
      {!unifiedYear && <label>Tahun pendaftaran<select aria-label="Tahun pendaftaran" value={year} onChange={event => setYear(event.target.value)}><option value="0">Semua tahun tersedia</option>{years.map(y => <option key={y} value={y}>{y}</option>)}</select></label>}
      <label>Laboratorium<select aria-label="Laboratorium penolakan dan pembatalan" value={lab} onChange={event => setLab(event.target.value)}><option value="">Semua laboratorium · {scopeLabel(scope)}</option>{availableLabs.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>
      <label>Ringkas menurut<select aria-label="Ringkas penolakan dan pembatalan menurut" value={group} onChange={event => setGroup(event.target.value)}><option value="Status sumber">Status sumber</option><option value="Kelompok alasan sementara">Kelompok alasan sementara</option></select></label>
    </div>
    <RecordTable key={JSON.stringify(source) + group} source={source} initialGroup={group} description="Penolakan dan pembatalan kalibrasi" onOutcomeContextChange={setContext} explorable />
  </section>;
}

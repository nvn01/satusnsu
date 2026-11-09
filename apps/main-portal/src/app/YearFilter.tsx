"use client";

import { useState } from "react";
import { ChevronDown } from "lucide-react";
import { directorPeriodLabel, directorYear, directorYearOptions } from "../lib/director-period";
import { useDismissibleDetails } from "../lib/use-dismissible-details";
import styles from "./director-period.module.css";

export default function YearFilter({ value, years, onChange, disabled = false, multiple = false, label }: { value: string; years: (string | number)[]; onChange: (year: string) => void; disabled?: boolean; multiple?: boolean; label?: string }) {
  const ref = useDismissibleDetails();
  const [draft, setDraft] = useState<string[]>([]);
  const options = directorYearOptions([...years, ...value.split(",")]);
  if (!multiple) return <label>{label ?? "Tahun"}<select aria-label={label ?? "Tahun ringkasan"} value={value} disabled={disabled} onChange={event => onChange(event.target.value)}><option value="0">Semua tahun</option>{options.map(year => <option key={year} value={year}>{year}</option>)}</select></label>;
  function apply(year: string) {
    if (ref.current) { ref.current.open = false; ref.current.querySelector("summary")?.focus(); }
    onChange(year);
  }
  return <div className={styles.multiYear}><span>Tahun</span><details ref={ref} onToggle={event => { if (event.currentTarget.open) setDraft(value === "0" ? options : value.split(",")); }}>
    <summary aria-label={"Tahun ringkasan: " + directorPeriodLabel(value)} aria-disabled={disabled} onClick={event => { if (disabled) event.preventDefault(); }} title={directorPeriodLabel(value)}><span>{value === "0" ? "Semua tahun" : value.includes(",") ? value.split(",").length + " tahun dipilih" : value}</span><ChevronDown size={15} aria-hidden="true" /></summary>
    <div className={styles.yearMenu}><fieldset disabled={disabled}><legend>Pilih tahun perbandingan</legend><button type="button" className={styles.allYears} onClick={() => apply("0")}>Semua tahun</button><div className={styles.yearOptions}>{options.map(year => <label key={year}><input type="checkbox" checked={draft.includes(year)} onChange={event => setDraft(current => event.target.checked ? [...current, year] : current.filter(item => item !== year))} />{year}</label>)}</div><div className={styles.yearActions}><button type="button" onClick={() => { setDraft(["2026"]); apply("2026"); }}>2026</button><button type="button" disabled={!draft.length} onClick={() => apply(directorYear(draft.join(",")))}>Terapkan</button></div></fieldset></div>
  </details></div>;
}

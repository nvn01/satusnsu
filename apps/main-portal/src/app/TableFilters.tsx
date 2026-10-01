"use client";

import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { Filter, Search, X } from "lucide-react";
import styles from "./record-table.module.css";

export type Facet = { label: string; options: { value: string; count: number }[] };
export type NumericFilter = { label: string; type: string; min: number; max: number };
export type FilterValues = Record<string, string[]>;
export type BoundsValues = Record<string, { min: string; max: string }>;
type Range = { from: string; to: string };

function FacetChoices({ facet, selected, onChange }: { facet: Facet; selected: string[]; onChange: (values: string[]) => void }) {
  const [search, setSearch] = useState("");
  const visible = facet.options.filter(option => (option.value || "Belum diisi").toLocaleLowerCase("id").includes(search.trim().toLocaleLowerCase("id")));
  return <fieldset className={styles.filterSection}>
    <legend>{facet.label}</legend>
    <div className={styles.filterSectionHint}><span>Pilih beberapa{selected.length ? ` · ${selected.length} dipilih` : ""}</span>{selected.length > 0 && <button type="button" onClick={() => onChange([])}>Hapus</button>}</div>
    {facet.options.length > 10 && <label className={styles.optionSearch}><Search size={15} aria-hidden="true" /><input type="search" value={search} aria-label={`Cari pilihan ${facet.label.toLowerCase()}`} placeholder={`Cari ${facet.label.toLowerCase()}…`} onChange={event => setSearch(event.target.value)} /></label>}
    <div className={styles.filterChoices}>
      {visible.map(option => <label key={option.value} className={styles.filterChoice} data-checked={selected.includes(option.value)}>
        <input type="checkbox" checked={selected.includes(option.value)} disabled={selected.length >= 100 && !selected.includes(option.value)} onChange={() => onChange(selected.includes(option.value) ? selected.filter(value => value !== option.value) : [...selected, option.value])} />
        <span>{option.value || "Belum diisi"}</span><small>{option.count.toLocaleString("id-ID")}</small>
      </label>)}
      {visible.length === 0 && <p className={styles.filterEmpty}>Tidak ada pilihan yang cocok.</p>}
    </div>
  </fieldset>;
}

export default function TableFilters({ facets, numeric, value, bounds, range, disabled, dateLabel, onApply, renderDates }: {
  facets: Facet[]; numeric: NumericFilter[]; value: FilterValues; bounds: BoundsValues; range: Range;
  disabled: boolean; dateLabel: string;
  onApply: (choices: FilterValues, bounds: BoundsValues, range: Range) => void;
  renderDates: (value: Range, onChange: (range: Range) => void) => ReactNode;
}) {
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState<FilterValues>({});
  const [draftBounds, setDraftBounds] = useState<BoundsValues>({});
  const [draftRange, setDraftRange] = useState<Range>({ from: "", to: "" });
  const root = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const closeButton = useRef<HTMLButtonElement>(null);
  const panelId = useId();
  const activeCount = Object.keys(value).length + Object.keys(bounds).length + (range.from || range.to ? 1 : 0);
  const invalid = Object.entries(draftBounds).find(([, limit]) =>
    limit.min !== "" && !Number.isFinite(Number(limit.min)) || limit.max !== "" && !Number.isFinite(Number(limit.max)) ||
    limit.min !== "" && limit.max !== "" && Number(limit.min) > Number(limit.max));

  function close() { setOpen(false); trigger.current?.focus(); }
  useEffect(() => {
    if (!open) return;
    closeButton.current?.focus();
    const outside = (event: PointerEvent) => { if (!root.current?.contains(event.target as Node)) setOpen(false); };
    const escape = (event: KeyboardEvent) => {
      if (event.key === "Escape") { event.stopPropagation(); setOpen(false); trigger.current?.focus(); }
    };
    const node = root.current;
    document.addEventListener("pointerdown", outside);
    node?.addEventListener("keydown", escape);
    return () => { document.removeEventListener("pointerdown", outside); node?.removeEventListener("keydown", escape); };
  }, [open]);

  return <div className={styles.filterControl} ref={root}>
    <button type="button" ref={trigger} className={styles.controlButton} disabled={disabled} aria-haspopup="dialog" aria-expanded={open} aria-controls={open ? panelId : undefined} aria-label={`Filter tabel${activeCount ? `, ${activeCount} kelompok aktif` : ""}`} onClick={() => {
      if (open) { close(); return; }
      setDraft(value); setDraftBounds(bounds); setDraftRange(range); setOpen(true);
    }}><Filter aria-hidden="true" /><span>Filter</span>{activeCount > 0 && <span className={styles.filterCount}>{activeCount}</span>}</button>
    {open && <section id={panelId} className={styles.filterPanel} role="dialog" aria-modal="false" aria-labelledby={`${panelId}-title`}>
      <header className={styles.filterHeader}><h3 id={`${panelId}-title`}>Filter data</h3><button type="button" ref={closeButton} aria-label="Tutup filter" onClick={close}><X size={20} aria-hidden="true" /></button></header>
      <div className={styles.filterBody}>
        <fieldset className={`${styles.filterSection} ${styles.filterDates}`}><legend>{dateLabel}</legend><div className={styles.filterSectionHint}><span>Tanggal mulai dan akhir dapat dipilih terpisah.</span></div>{renderDates(draftRange, setDraftRange)}</fieldset>
        {facets.filter(facet => facet.options.length > 1 || draft[facet.label]?.length).map(facet => <FacetChoices key={facet.label} facet={facet} selected={draft[facet.label] ?? []} onChange={values => setDraft(previous => {
          const next = { ...previous }; if (values.length) next[facet.label] = values; else delete next[facet.label]; return next;
        })} />)}
        {numeric.map(field => <fieldset className={styles.filterSection} key={field.label}>
          <legend>{field.label}</legend><div className={styles.filterSectionHint}><span>{field.type === "currency" ? "Rupiah" : "Rentang nilai"}</span></div>
          <div className={styles.filterBounds}>{(["min", "max"] as const).map(key => <label key={key}><span>{key === "min" ? "Terendah" : "Tertinggi"}</span><input type="number" step="any" value={draftBounds[field.label]?.[key] ?? ""} aria-label={`${field.label} ${key === "min" ? "terendah" : "tertinggi"}`} aria-invalid={invalid?.[0] === field.label} placeholder={key === "min" ? field.min.toLocaleString("id-ID") : "Tanpa batas"} onChange={event => setDraftBounds(previous => ({ ...previous, [field.label]: { min: previous[field.label]?.min ?? "", max: previous[field.label]?.max ?? "", [key]: event.target.value } }))} /></label>)}</div>
          {invalid?.[0] === field.label && <p className={styles.filterValidation} role="alert">Nilai terendah tidak boleh melebihi nilai tertinggi.</p>}
        </fieldset>)}
      </div>
      <footer className={styles.filterFooter}>
        <button type="button" className={styles.controlButton} onClick={() => { setDraft({}); setDraftBounds({}); setDraftRange({ from: "", to: "" }); }}>Atur ulang</button>
        <button type="button" className={`${styles.controlButton} ${styles.applyFilters}`} disabled={!!invalid} onClick={() => {
          const nextBounds = Object.fromEntries(Object.entries(draftBounds).filter(([, limit]) => limit.min !== "" || limit.max !== "").map(([label, limit]) => [label, { min: limit.min === "" ? "" : String(Number(limit.min)), max: limit.max === "" ? "" : String(Number(limit.max)) }]));
          onApply(draft, nextBounds, draftRange); close();
        }}>Terapkan filter</button>
      </footer>
    </section>}
  </div>;
}

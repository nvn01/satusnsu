"use client";

import { useEffect, useId, useRef, useState } from "react";
import { CalendarDays, ChevronLeft, ChevronRight } from "lucide-react";
import type { Range } from "./record-table-types";
import { DayPicker, useNavigation, type CaptionProps } from "react-day-picker";
import { format } from "date-fns";
import { id as indonesian } from "date-fns/locale";
import styles from "./record-table.module.css";
import { serviceStandardDate } from "../lib/service-standards";

const dateLabel = (value: string) => value ? serviceStandardDate(value) : "";
const dayKey = (day: Date) => `${day.getFullYear()}-${String(day.getMonth() + 1).padStart(2, "0")}-${String(day.getDate()).padStart(2, "0")}`;
export const rangeLabel = (range: Range) => range.from && range.to ? `${dateLabel(range.from)} – ${dateLabel(range.to)}` : range.from ? `mulai ${dateLabel(range.from)}` : range.to ? `sampai ${dateLabel(range.to)}` : "semua tanggal";

function CalendarCaption({ id, displayMonth }: CaptionProps) {
  const { goToMonth, previousMonth, nextMonth } = useNavigation();
  return <div className={styles.monthCaption}>
    <button type="button" className={styles.monthNavigationButton} disabled={!previousMonth} aria-label="Bulan sebelumnya" onClick={() => previousMonth && goToMonth(previousMonth)}><ChevronLeft size={16} aria-hidden="true" /></button>
    <span id={id} className={styles.monthName}>{format(displayMonth, "MMMM yyyy", { locale: indonesian })}</span>
    <div className={styles.monthSelectors}>
      <select aria-label="Bulan" value={displayMonth.getMonth()} onChange={event => goToMonth(new Date(displayMonth.getFullYear(), Number(event.target.value), 1))}>{Array.from({ length: 12 }, (_, month) => <option key={month} value={month}>{format(new Date(2026, month, 1), "MMMM", { locale: indonesian })}</option>)}</select>
      <input key={displayMonth.getFullYear()} type="number" aria-label="Tahun" min={1000} max={9999} defaultValue={displayMonth.getFullYear()} onChange={event => { const year = Number(event.target.value); if (year >= 1000 && year <= 9999) goToMonth(new Date(year, displayMonth.getMonth(), 1)); }} onBlur={event => { event.target.value = String(displayMonth.getFullYear()); }} onKeyDown={event => { if (event.key === "Enter") { event.preventDefault(); event.currentTarget.blur(); } }} />
    </div>
    <button type="button" className={styles.monthNavigationButton} disabled={!nextMonth} aria-label="Bulan berikutnya" onClick={() => nextMonth && goToMonth(nextMonth)}><ChevronRight size={16} aria-hidden="true" /></button>
  </div>;
}

export default function DateRangePicker({ value, label, disabled, onApply }: { value: Range; label: string; disabled: boolean; onApply: (range: Range) => void }) {
  const [open, setOpen] = useState<"from" | "to" | null>(null);
  const selectedValue = open ? value[open] : "";
  const selected = selectedValue ? new Date(`${selectedValue}T12:00:00`) : undefined;
  const opposite = open === "from" ? value.to : value.from;
  const oppositeDate = opposite ? new Date(`${opposite}T12:00:00`) : undefined;
  const fieldLabel = open === "from" ? "Tanggal Mulai" : "Tanggal Akhir";
  const root = useRef<HTMLDivElement>(null);
  const startButton = useRef<HTMLButtonElement>(null);
  const endButton = useRef<HTMLButtonElement>(null);
  const id = useId();
  function close(restoreFocus = false) {
    if (restoreFocus) (open === "from" ? startButton : endButton).current?.focus();
    setOpen(null);
  }
  useEffect(() => {
    if (!open) return;
    const outside = (event: PointerEvent) => { if (!root.current?.contains(event.target as Node)) setOpen(null); };
    const escape = (event: KeyboardEvent) => { if (event.key === "Escape") { event.stopPropagation(); (open === "from" ? startButton : endButton).current?.focus(); setOpen(null); } };
    document.addEventListener("pointerdown", outside);
    root.current?.addEventListener("keydown", escape);
    const node = root.current;
    return () => { document.removeEventListener("pointerdown", outside); node?.removeEventListener("keydown", escape); };
  }, [open]);
  return <div className={styles.datePicker} ref={root}>
    {(["from", "to"] as const).map(field => <button key={field} ref={field === "from" ? startButton : endButton} type="button" className={styles.controlButton} disabled={disabled} aria-label={`${field === "from" ? "Tanggal Mulai" : "Tanggal Akhir"}${value[field] ? `: ${format(new Date(`${value[field]}T12:00:00`), "dd/MM/yyyy")}` : ""}`} aria-haspopup="dialog" aria-expanded={open === field} aria-controls={open === field ? id : undefined} onClick={() => setOpen(open === field ? null : field)}>
      <CalendarDays aria-hidden="true" />
      {field === "from" ? "Tanggal Mulai" : "Tanggal Akhir"}{value[field] ? `: ${format(new Date(`${value[field]}T12:00:00`), "dd/MM/yyyy")}` : ""}
    </button>)}
    {open && <div className={`${styles.calendarPopover} ${open === "to" ? styles.endCalendar : ""}`} id={id} role="dialog" aria-label={`Pilih ${fieldLabel.toLowerCase()}`}>
      <p className={styles.calendarHint}>{fieldLabel} · {label}</p>
      <DayPicker key={open} initialFocus mode="single" required fromYear={1000} toYear={9999} defaultMonth={selected ?? oppositeDate} selected={selected}
        disabled={oppositeDate ? open === "from" ? { after: oppositeDate } : { before: oppositeDate } : undefined}
        onSelect={next => { if (next && open) { onApply({ ...value, [open]: dayKey(next) }); close(true); } }}
        showOutsideDays weekStartsOn={0} locale={indonesian}
        components={{ Caption: CalendarCaption }}
        classNames={{ root: styles.calendar, months: styles.months, month: styles.month, caption: styles.monthCaption,
          table: styles.calendarTable, head_row: styles.week, head_cell: styles.weekday, row: styles.week, cell: styles.dayCell, day: styles.day,
          day_selected: styles.selectedDay, day_outside: styles.outsideDay, day_disabled: styles.disabledDay, day_today: styles.today, day_hidden: styles.hiddenDay }} />
      <div className={styles.calendarFooter}>
        {opposite && <p className={styles.calendarHint}>{open === "from" ? `Paling akhir ${dateLabel(opposite)}` : `Paling awal ${dateLabel(opposite)}`}</p>}
        <div className={styles.calendarActions}>{selected && <button type="button" onClick={() => { if (open) onApply({ ...value, [open]: "" }); close(true); }}>Hapus tanggal</button>}<button type="button" className={styles.primaryButton} onClick={() => close(true)}>Tutup</button></div>
      </div>
    </div>}
  </div>;
}

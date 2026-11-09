"use client";

import { useId, useRef, useState, type KeyboardEvent } from "react";
import { ArrowDown, ArrowRight, CalendarDays, ChevronLeft, ChevronRight, Search } from "lucide-react";
import { useSistuRequest } from "../lib/use-sistu";
import { sistuDate } from "../lib/sistu";
import { maintenanceCostKinds } from "../lib/sistu-maintenance";
import {
  dateMonth, jakartaCalendarDate, monthStart, monthWeeks, recalibrationStatuses, scheduleCost,
  scheduleMonths, schedulePeriod, shiftCalendarDay, shiftCalendarMonth, upcomingRecalibrations, visibleSchedules,
  type CalendarMonth, type RecalibrationSchedule,
} from "../lib/recalibration-calendar";
import SistuModal from "./SistuModal";
import styles from "./recalibration-calendar.module.css";

type CalendarResponse = { labs: { id: string; name: string }[]; items: RecalibrationSchedule[] };
type Agenda = { kind: "upcoming" | "month" } | { kind: "day"; date: string };
type ScheduleList = { title: string; items: RecalibrationSchedule[] };
type ScheduleDialog = { kind: "item"; item: RecalibrationSchedule } | { kind: "list"; list: ScheduleList };
type OpenSchedule = (item: RecalibrationSchedule, button: HTMLButtonElement) => void;

const weekdays = [["Sen", "Senin"], ["Sel", "Selasa"], ["Rab", "Rabu"], ["Kam", "Kamis"], ["Jum", "Jumat"], ["Sab", "Sabtu"], ["Min", "Minggu"]];
const firstDate = "1900-01-01";
const lastDate = "2200-12-31";

function monthLabel({ year, month }: CalendarMonth) {
  return scheduleMonths[month - 1] + " " + year;
}

function ScheduleBadge({ state }: { state: string }) {
  return <span className={styles.badge} data-state={state}>{recalibrationStatuses[state] ?? "Status belum tercatat"}</span>;
}

function ScheduleRows({ items, onOpen, hidePeriod = false }: { items: RecalibrationSchedule[]; onOpen: OpenSchedule; hidePeriod?: boolean }) {
  return <ul className={styles.rows}>{items.map(item =>
    <li key={item.id}>
      <button type="button" className={styles.row} aria-haspopup="dialog" onClick={event => onOpen(item, event.currentTarget)}>
        <span className={styles.rowInfo}>
          <strong>{item.name}</strong>
          <span className={styles.meta}>{!hidePeriod && schedulePeriod(item) + " · "}{item.labName}{item.members.length > 1 && " · " + item.members.length + " baris alat"}</span>
        </span>
        <span className={styles.rowEnd}><ScheduleBadge state={item.state} /><ChevronRight size={14} aria-hidden="true" /></span>
      </button>
    </li>,
  )}</ul>;
}

function ScheduleDetail({ item, onClose }: { item: RecalibrationSchedule; onClose: () => void }) {
  return <SistuModal title={item.name} busy={false} onClose={onClose} closeLabel="Tutup rincian jadwal">
    <div className={styles.detail}>
      <div className={styles.detailIntro}><span>{item.labName}</span><ScheduleBadge state={item.state} /></div>
      <dl>
        <div><dt>Rencana jadwal</dt><dd>{schedulePeriod(item)}</dd></div>
        <div><dt>Tanggal realisasi</dt><dd>{sistuDate(item.actualAt)}</dd></div>
        <div><dt>NMI / penyedia</dt><dd>{item.provider || "Belum tercatat"}</dd></div>
        <div><dt>Biaya tercatat</dt><dd>{scheduleCost(item.costRupiah)}{item.costRupiah !== null && <small>{maintenanceCostKinds[item.costKind]}</small>}</dd></div>
        {item.specification && item.members.length === 0 && <div><dt>Spesifikasi</dt><dd>{item.specification}</dd></div>}
      </dl>
      {item.members.length > 1 && <div className={styles.members}>
        <h3>Alat dalam satu jadwal</h3>
        <ul>{item.members.map((member, index) => <li key={index}>{member.name}{member.specification && <small>{member.specification}</small>}</li>)}</ul>
      </div>}
    </div>
  </SistuModal>;
}

export default function RecalibrationCalendar() {
  const title = useId();
  const [today] = useState(jakartaCalendarDate);
  const [period, setPeriod] = useState(() => dateMonth(today));
  const [focusDate, setFocusDate] = useState(today);
  const [agenda, setAgenda] = useState<Agenda>({ kind: "upcoming" });
  const [lab, setLab] = useState("");
  const [state, setState] = useState("");
  const [query, setQuery] = useState("");
  const [refresh, setRefresh] = useState(0);
  const [dialog, setDialog] = useState<ScheduleDialog | null>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const agendaHeading = useRef<HTMLHeadingElement>(null);
  const dayButtons = useRef(new Map<string, HTMLButtonElement>());
  const request = useSistuRequest<CalendarResponse>("/api/analytics/recalibration-calendar", refresh);
  const allItems = request.data?.items ?? [];
  const years = [...new Set([period.year, dateMonth(today).year, ...allItems.map(item => item.dueAt ? dateMonth(item.dueAt).year : item.dueYear).filter(Boolean)])].sort((a, b) => a - b);
  const items = visibleSchedules(lab ? allItems.filter(item => item.laboratoryId === lab) : allItems, state, query);
  const filtered = !!(lab || state || query.trim());
  const month = monthLabel(period);
  const monthKey = monthStart(period).slice(0, 7);
  const dated = items.filter(item => item.dueAt.startsWith(monthKey));
  const counts = new Map<string, number>();
  for (const item of dated) counts.set(item.dueAt, (counts.get(item.dueAt) ?? 0) + 1);
  const pendingMonth = items.filter(item => !item.dueAt && item.dueYear === period.year && item.month === period.month);
  const pendingYear = items.filter(item => !item.dueAt && item.dueYear === period.year && !item.month);
  const unscheduled = items.filter(item => !item.dueAt && !item.dueYear);
  const isUpcoming = agenda.kind === "upcoming";
  const upcoming = upcomingRecalibrations(items, today);
  const yearPreview = isUpcoming && upcoming.length === 0 && pendingYear.length > 0;
  const agendaTitle = yearPreview ? "Bulan belum tercatat" : isUpcoming ? "Jadwal terdekat" : agenda.kind === "day" ? "Agenda " + sistuDate(agenda.date) : "Agenda " + month;
  const agendaItems = yearPreview ? pendingYear : isUpcoming ? upcoming : agenda.kind === "day" ? dated.filter(item => item.dueAt === agenda.date) : dated;
  const previewLimit = yearPreview ? 2 : 3;
  const precisionLists = [
    { title: "Tanggal belum tercatat", period: month, items: pendingMonth },
    { title: "Bulan belum tercatat", period: String(period.year), items: yearPreview ? [] : pendingYear },
    { title: "Periode belum tercatat", period: "", items: unscheduled },
  ].filter(list => list.items.length > 0);
  const agendaShortcut = yearPreview ? pendingYear.length + " jadwal " + period.year + " · bulan belum tercatat" :
    isUpcoming && upcoming.length > 0 ? upcoming.length + " jadwal terdekat" : isUpcoming ? "" : agendaTitle;
  const agendaEmpty = filtered && items.length === 0 ? "Tidak ada jadwal yang cocok dengan filter." :
    isUpcoming ? "Belum ada rencana atau proses dengan tanggal mendatang." :
    agenda.kind === "day" ? "Belum ada jadwal pada tanggal ini." : "Belum ada jadwal bertanggal pada bulan ini.";

  function changeMonth(next: CalendarMonth, date = monthStart(next)) {
    setPeriod(next);
    setFocusDate(date);
    setAgenda({ kind: "month" });
  }
  function goToToday() {
    setPeriod(dateMonth(today));
    setFocusDate(today);
    setAgenda({ kind: "upcoming" });
  }
  function onDayKey(event: KeyboardEvent<HTMLButtonElement>, date: string) {
    const weekday = (new Date(date + "T00:00:00Z").getUTCDay() + 6) % 7;
    const offsets: Record<string, number> = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7, Home: -weekday, End: 6 - weekday };
    const offset = offsets[event.key];
    if (offset === undefined) return;
    event.preventDefault();
    const next = shiftCalendarDay(date, offset);
    if (next < firstDate || next > lastDate) return;
    if (!next.startsWith(monthKey)) changeMonth(dateMonth(next), next);
    else setFocusDate(next);
    requestAnimationFrame(() => dayButtons.current.get(next)?.focus({ preventScroll: true }));
  }
  function openItem(item: RecalibrationSchedule, button: HTMLButtonElement) {
    if (dialog?.kind !== "list") trigger.current = button;
    setDialog({ kind: "item", item });
  }
  function openList(list: ScheduleList, button: HTMLButtonElement) {
    trigger.current = button;
    setDialog({ kind: "list", list });
  }
  function closeDialog() {
    setDialog(null);
    requestAnimationFrame(() => trigger.current?.focus({ preventScroll: true }));
  }

  return <section className={styles.panel} aria-labelledby={title}>
    <header className={styles.heading}>
      <span className={styles.headingIcon}><CalendarDays size={20} aria-hidden="true" /></span>
      <div>
        <h2 id={title}>Jadwal Rekalibrasi</h2>
        <p>Kalender rencana dan status alat standar MRB.</p>
      </div>
    </header>
    <div className={styles.filters}>
      <label>Laboratorium<select aria-label="Laboratorium" value={lab} onChange={event => setLab(event.target.value)}>
        <option value="">Semua lab MRB</option>
        {request.data?.labs.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </select></label>
      <label>Status<select aria-label="Status jadwal" value={state} onChange={event => setState(event.target.value)}>
        <option value="">Semua status</option>
        {Object.entries(recalibrationStatuses).filter(([key]) => key !== "ARCHIVED").map(([key, value]) => <option key={key} value={key}>{value}</option>)}
      </select></label>
      <label className={styles.search}>Cari alat<span><Search size={15} aria-hidden="true" /><input type="search" maxLength={200} value={query} onChange={event => setQuery(event.target.value)} placeholder="Nama alat" /></span></label>
    </div>
    <div className={styles.body} aria-busy={!request.data && !request.error}>
      {request.error && <div className={styles.notice} role="alert"><span>{request.error}</span><button type="button" className={styles.textButton} onClick={() => setRefresh(value => value + 1)}>Muat ulang</button></div>}
      {!request.data && !request.error && <p className={styles.empty} role="status">Memuat jadwal rekalibrasi…</p>}
      {request.data && <>
      {agendaShortcut && <button type="button" className={styles.agendaShortcut} data-desktop={yearPreview || undefined}
        onClick={() => { agendaHeading.current?.focus({ preventScroll: true }); agendaHeading.current?.scrollIntoView({ block: "start" }); }}>
        {agendaShortcut} <ArrowDown size={14} aria-hidden="true" />
      </button>}
      <div className={styles.content}>
        <section className={styles.calendar} aria-label="Kalender bulanan">
          <div className={styles.monthControls}>
            <div className={styles.monthPicker}>
              <button type="button" aria-label="Bulan sebelumnya" disabled={monthStart(period) === firstDate} onClick={() => changeMonth(shiftCalendarMonth(period, -1))}><ChevronLeft size={17} aria-hidden="true" /></button>
              <select aria-label="Bulan kalender" value={period.month} onChange={event => changeMonth({ ...period, month: Number(event.target.value) })}>
                {scheduleMonths.map((label, i) => <option key={label} value={i + 1}>{label}</option>)}
              </select>
              <select aria-label="Tahun kalender" value={period.year} onChange={event => changeMonth({ ...period, year: Number(event.target.value) })}>
                {years.map(year => <option key={year} value={year}>{year}</option>)}
              </select>
              <button type="button" aria-label="Bulan berikutnya" disabled={period.year === 2200 && period.month === 12} onClick={() => changeMonth(shiftCalendarMonth(period, 1))}><ChevronRight size={17} aria-hidden="true" /></button>
            </div>
            <button type="button" className={styles.today} onClick={goToToday}>Hari ini</button>
          </div>
          <table className={styles.grid} role="grid" aria-label={"Kalender " + month}>
            <thead><tr>{weekdays.map(([short, full]) => <th key={short} scope="col" aria-label={full}>{short}</th>)}</tr></thead>
            <tbody>{monthWeeks(period).map((week, index) => <tr key={index}>{week.map((date, day) => {
              if (!date) return <td key={day} className={styles.blank} aria-hidden="true" />;
              const count = counts.get(date) ?? 0;
              const selected = agenda.kind === "day" && agenda.date === date;
              return <td key={day} aria-selected={selected}>
                <button type="button" className={styles.day} data-current={date === today || undefined} data-selected={selected || undefined}
                  data-has-schedule={count > 0 || undefined}
                  aria-current={date === today ? "date" : undefined}
                  aria-label={sistuDate(date) + (count ? ", " + count + " jadwal" : ", belum ada jadwal")}
                  tabIndex={date === focusDate ? 0 : -1}
                  ref={button => { if (button) dayButtons.current.set(date, button); else dayButtons.current.delete(date); }}
                  onFocus={() => setFocusDate(date)}
                  onKeyDown={event => onDayKey(event, date)}
                  onClick={() => setAgenda({ kind: "day", date })}>
                  <span>{Number(date.slice(8))}</span>{count > 0 && <small aria-hidden="true">{count}</small>}
                </button>
              </td>;
            })}</tr>)}</tbody>
          </table>
          <footer className={styles.calendarFooter}>
            <span aria-live="polite">{dated.length ? dated.length + " jadwal bertanggal" : "Belum ada tanggal tercatat"}</span>
            <button type="button" className={styles.textButton} onClick={() => setAgenda({ kind: "month" })}>Agenda bulan <ArrowRight size={14} aria-hidden="true" /></button>
          </footer>
        </section>
        <section className={styles.agenda} aria-labelledby={title + "-agenda"}>
          <div className={styles.agendaHeading}>
            <div>
              <h3 id={title + "-agenda"} ref={agendaHeading} tabIndex={-1} aria-live="polite">{agendaTitle}</h3>
              <p>{yearPreview ? pendingYear.length + " jadwal tahun " + period.year :
                isUpcoming ? "Rencana dan proses mulai " + sistuDate(today) + " · lintas bulan" : "Status sesuai register lab"}</p>
            </div>
            {!isUpcoming && <button type="button" className={styles.textButton} onClick={() => setAgenda({ kind: "upcoming" })}>Terdekat</button>}
          </div>
          {agendaItems.length > 0 ? <ScheduleRows items={agendaItems.slice(0, previewLimit)} onOpen={openItem} hidePeriod={yearPreview} /> : <p className={styles.empty}>{agendaEmpty}</p>}
          {agendaItems.length > previewLimit && <button type="button" className={styles.textButton} onClick={event => openList({ title: yearPreview ? agendaTitle + " · " + period.year : agendaTitle, items: agendaItems }, event.currentTarget)}>Lihat semua {agendaItems.length} jadwal <ArrowRight size={14} aria-hidden="true" /></button>}
          {yearPreview && <p className={styles.precisionNote}>Jadwal terdekat diurutkan saat tanggal lengkap tersedia.</p>}
          {precisionLists.length > 0 && <section className={styles.precision} aria-label="Periode belum lengkap">
            <h4>Periode belum lengkap</h4>
            {precisionLists.map(list => <button type="button" key={list.title} className={styles.precisionRow}
              aria-haspopup="dialog" aria-label={[list.title, list.period, list.items.length + " jadwal"].filter(Boolean).join(" · ")}
              onClick={event => openList({ title: list.period ? list.title + " · " + list.period : list.title, items: list.items }, event.currentTarget)}>
              <span><strong>{list.title}</strong>{list.period && <small>{list.period}</small>}</span>
              <span className={styles.precisionCount}>{list.items.length}<ChevronRight size={14} aria-hidden="true" /></span>
            </button>)}
          </section>}
        </section>
      </div></>}
    </div>
    {dialog?.kind === "item" && <ScheduleDetail item={dialog.item} onClose={closeDialog} />}
    {dialog?.kind === "list" && <SistuModal title={dialog.list.title} busy={false} onClose={closeDialog} closeLabel="Tutup daftar jadwal">
      <div className={styles.detail}><ScheduleRows items={dialog.list.items} onOpen={openItem} /></div>
    </SistuModal>}
  </section>;
}

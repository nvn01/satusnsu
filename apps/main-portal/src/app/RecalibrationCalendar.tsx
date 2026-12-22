"use client";
import { WidgetTile } from "./DashboardSettings";

import { useId, useRef, useState } from "react";
import { CalendarRange, ChevronRight, Search, X } from "lucide-react";
import { useSistuRequest } from "../lib/use-sistu";
import { sistuDate } from "../lib/sistu";
import { maintenanceCostKinds } from "../lib/sistu-maintenance";
import {
  annualLabGroups, annualSchedulePeriod, annualYears, jakartaCalendarDate, recalibrationStage, recalibrationStageStatuses,
  scheduleCost, scheduledYear, visibleSchedules, type RecalibrationSchedule,
} from "../lib/recalibration-calendar";
import SistuModal from "./SistuModal";
import RecalibrationCostSummary from "./RecalibrationCostSummary";
import styles from "./recalibration-calendar.module.css";

type CalendarResponse = { labs: { id: string; name: string }[]; items: RecalibrationSchedule[] };
const statusOrder = Object.keys(recalibrationStageStatuses);

function ScheduleBadge({ state, count }: { state: string; count?: number }) {
  return <span className={styles.badge} data-state={state}>{count !== undefined ? count + " " : ""}{recalibrationStageStatuses[state] ?? "Tahap belum diketahui"}</span>;
}

function equipmentName(item: RecalibrationSchedule) {
  return item.members.length > 1 && item.members.some(member => member.name === item.name)
    ? [...new Set(item.members.map(member => member.name))].join(" / ") : item.name;
}

function equipmentSpecification(item: RecalibrationSchedule) {
  return item.members.length > 1 ? [...new Set(item.members.map(member => member.specification).filter(Boolean))].join(" · ") : item.specification;
}

function ScheduleDetail({ item, onClose }: { item: RecalibrationSchedule; onClose: () => void }) {
  return <SistuModal title={equipmentName(item)} busy={false} onClose={onClose} closeLabel="Tutup rincian jadwal">
    <div className={styles.detail}>
      <div className={styles.detailIntro}><span>{item.labName}</span><ScheduleBadge state={recalibrationStage(item)} /></div>
      <dl>
        <div><dt>Rencana jadwal</dt><dd>{annualSchedulePeriod(item)}</dd></div>
        <div><dt>Tanggal realisasi</dt><dd>{sistuDate(item.actualAt)}</dd></div>
        <div><dt>NMI / penyedia</dt><dd>{item.provider || "Belum tercatat"}</dd></div>
        <div><dt>Biaya tercatat</dt><dd>{scheduleCost(item.costRupiah)}{item.costRupiah !== null && <small>{maintenanceCostKinds[item.costKind]}</small>}</dd></div>
        {item.specification && item.members.length === 0 && <div><dt>Spesifikasi</dt><dd>{item.specification}</dd></div>}
      </dl>
      {item.members.length > 1 && <div className={styles.members}>
        <h3>Alat dalam satu jadwal</h3>
        <p>Satu nominal biaya mencakup seluruh kelompok ini.</p>
        <ul>{item.members.map((member, index) => <li key={index}>{member.name}{member.specification && <small>{member.specification}</small>}</li>)}</ul>
      </div>}
    </div>
  </SistuModal>;
}

export default function RecalibrationCalendar({ widgets }: { widgets: string[] }) {
  const title = useId();
  const [currentYear] = useState(() => Number(jakartaCalendarDate().slice(0, 4)));
  const [year, setYear] = useState(currentYear);
  const [lab, setLab] = useState("");
  const [state, setState] = useState("");
  const [query, setQuery] = useState("");
  const [refresh, setRefresh] = useState(0);
  const [detail, setDetail] = useState<RecalibrationSchedule | null>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const request = useSistuRequest<CalendarResponse>("/api/analytics/recalibration-calendar", refresh);
  const allItems = request.data?.items ?? [];
  const years = annualYears(allItems, currentYear);
  const items = visibleSchedules(lab ? allItems.filter(item => item.laboratoryId === lab) : allItems, state, query);
  const groups = widgets.includes("schedule") ? annualLabGroups(items, year) : [];
  const selectedItems = groups.flatMap(group => group.items);
  const counts = new Map<number, number>();
  for (const item of items) counts.set(scheduledYear(item), (counts.get(scheduledYear(item)) ?? 0) + 1);
  const filtered = !!(lab || state || query.trim());
  const hasUnscheduled = allItems.some(item => !scheduledYear(item));
  const otherYearsAvailable = years.some(value => value !== year && (counts.get(value) ?? 0) > 0);
  function clearFilters() { setLab(""); setState(""); setQuery(""); }
  function open(item: RecalibrationSchedule, button: HTMLButtonElement) { trigger.current = button; setDetail(item); }
  function close() { setDetail(null); requestAnimationFrame(() => trigger.current?.focus({ preventScroll: true })); }

  return <section className={styles.panel} aria-labelledby={title}>
    <header className={styles.heading}>
      <span className={styles.headingIcon}><CalendarRange size={21} aria-hidden="true" /></span>
      <div><h2 id={title}>Jadwal Rekalibrasi</h2><p>Rencana dan status alat standar MRB per tahun.</p></div>
      <span className={styles.range}>{years.length > 1 ? years[0] + "–" + years.at(-1) : currentYear}</span>
    </header>
    <div className={styles.filters}>
      <label>Laboratorium<select aria-label="Laboratorium" value={lab} onChange={event => setLab(event.target.value)}>
        <option value="">Semua lab MRB</option>{request.data?.labs.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </select></label>
      <label>Status<select aria-label="Status jadwal" value={state} onChange={event => setState(event.target.value)}>
        <option value="">Semua tahap</option>{Object.entries(recalibrationStageStatuses).map(([key, value]) => <option key={key} value={key}>{value}</option>)}
      </select></label>
      <label className={styles.search}>Cari alat<span><Search size={15} aria-hidden="true" /><input type="search" maxLength={200} value={query} onChange={event => setQuery(event.target.value)} placeholder="Nama alat atau spesifikasi" /></span></label>
      {filtered && <button type="button" className={styles.clear} onClick={clearFilters}><X size={14} aria-hidden="true" />Hapus filter</button>}
    </div>
    <div className={styles.body} aria-busy={!request.data && !request.error}>
      {request.error && <div className={styles.notice} role="alert"><span>{request.error}</span><button type="button" className={styles.clear} onClick={() => setRefresh(value => value + 1)}>Muat ulang</button></div>}
      {!request.data && !request.error && <p className={styles.empty} role="status">Memuat jadwal rekalibrasi…</p>}
      {request.data && <>
        <div className={styles.years} role="group" aria-label="Tahun jadwal">
          {years.map(value => <button type="button" key={value} aria-pressed={year === value} aria-label={value + ", " + (counts.get(value) ?? 0) + " jadwal"}
            data-current={value === currentYear || undefined} onClick={() => setYear(value)}>
            <strong>{value}</strong><span>{counts.get(value) ?? 0} jadwal</span>{value === currentYear && <small>Tahun ini</small>}
          </button>)}
        </div>
        {hasUnscheduled && <button type="button" className={styles.unassigned} aria-pressed={year === 0} onClick={() => setYear(0)}>Periode belum tercatat <strong>{counts.get(0) ?? 0}</strong><ChevronRight size={14} aria-hidden="true" /></button>}
        {widgets.map(widget => <WidgetTile key={widget} id={widget} separate>{widget === "costs"
          ? <RecalibrationCostSummary key={widget} items={items} year={year} />
          : <section className={styles.register} key={widget} aria-labelledby={title + "-year"}>
          <header className={styles.yearHeading}>
            <div className={styles.yearTitle} aria-live="polite"><h3 id={title + "-year"}>{year ? "Jadwal " + year : "Periode belum tercatat"}</h3><span>{selectedItems.length} jadwal{groups.length ? " · " + groups.length + " lab" : ""}</span></div>
            {selectedItems.length > 0 && <div className={styles.statusSummary} aria-label="Ringkasan status">{statusOrder.map(value => {
              const count = selectedItems.filter(item => recalibrationStage(item) === value).length;
              return count ? <ScheduleBadge key={value} state={value} count={count} /> : null;
            })}</div>}
          </header>
          {selectedItems.length > 0 ? <>
            <div className={styles.columns} aria-hidden="true"><span>Alat / standar</span><span>Periode</span><span>Status</span><span /></div>
            {groups.map(group => <section className={styles.labGroup} key={group.laboratoryId} aria-labelledby={title + "-" + group.laboratoryId}>
              <header><h4 id={title + "-" + group.laboratoryId}>{group.labName.replace(/^Laboratorium(?: SNSU)?\s+/, "")}</h4><span>{group.items.length} jadwal</span></header>
              <ul aria-label={"Jadwal " + group.labName}>{group.items.map(item => <li key={item.id}>
                <button type="button" className={styles.row} aria-haspopup="dialog" onClick={event => open(item, event.currentTarget)}>
                  <span className={styles.equipment}><strong>{equipmentName(item)}</strong>{equipmentSpecification(item) && <span className={styles.specification}>{equipmentSpecification(item)}</span>}{item.members.length > 1 && <small>{item.members.length} baris alat · 1 jadwal</small>}</span>
                  <span className={styles.period}><small>Periode</small>{annualSchedulePeriod(item)}</span>
                  <span className={styles.rowStatus}><ScheduleBadge state={recalibrationStage(item)} /></span>
                  <ChevronRight className={styles.rowArrow} size={16} aria-hidden="true" />
                </button>
              </li>)}</ul>
            </section>)}
          </> : <div className={styles.empty}><strong>{filtered ? "Tidak ada jadwal yang cocok dengan filter." : year ? "Belum ada jadwal tercatat untuk " + year + "." : "Belum ada jadwal dengan periode kosong."}</strong><p>{filtered ? "Ubah pilihan lab, status, atau pencarian untuk melihat jadwal lainnya." : otherYearsAvailable ? "Pilih tahun lain untuk melihat rencana yang sudah tercatat." : "Jadwal akan tampil setelah rencana dicatat melalui register lab."}</p></div>}
          <footer className={styles.footer}>Periode ditampilkan sesuai catatan lab: tahun, bulan, atau tanggal jika tersedia.</footer>
        </section>}</WidgetTile>)}
      </>}
    </div>
    {detail && <ScheduleDetail item={detail} onClose={close} />}
  </section>;
}

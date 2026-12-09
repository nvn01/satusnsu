import { sistuDate } from "./sistu.ts";
import { externalCalibrationStages } from "./sistu-calibration-workflow.ts";

export type SchedulePeriod = { dueAt: string; dueYear: number; month?: number };
export type CalendarMonth = { year: number; month: number };

export type RecalibrationSchedule = SchedulePeriod & {
  id: string;
  laboratoryId: string;
  labName: string;
  name: string;
  specification: string;
  state: string;
  provider: string;
  actualAt: string;
  costKind: string;
  costRupiah: number | null;
  members: { name: string; specification: string }[];
  stage?: string;
  actualCosts?: { calibration: number | null; outboundShipping: number | null; returnShipping: number | null };
};

export const recalibrationStageStatuses: Record<string, string> = {
  UNKNOWN: "Tahap belum diketahui",
  ...Object.fromEntries(externalCalibrationStages.map(stage => [stage.code, stage.label])),
  CANCELLED: "Dibatalkan",
};

export function recalibrationStage(item: Pick<RecalibrationSchedule, "state" | "stage">) {
  if (item.state === "CANCELLED" || item.state === "ARCHIVED") return item.state;
  return item.stage && recalibrationStageStatuses[item.stage] ? item.stage : "UNKNOWN";
}

export const recalibrationStatuses: Record<string, string> = {
  PLANNED: "Rencana",
  IN_PROGRESS: "Proses",
  REALIZATION_REPORTED: "Realisasi tercatat",
  REPORTED: "Dilaporkan",
  COMPLETED: "Selesai berdasarkan bukti",
  CANCELLED: "Dibatalkan",
  ARCHIVED: "Diarsipkan",
};

export const scheduleMonths = Array.from({ length: 12 }, (_, index) =>
  new Intl.DateTimeFormat("id-ID", { month: "long", timeZone: "UTC" }).format(new Date(Date.UTC(2026, index, 1))),
);

export function scheduledYear(schedule: SchedulePeriod) {
  return schedule.dueAt ? Number(schedule.dueAt.slice(0, 4)) : schedule.dueYear;
}

export function schedulePeriod(schedule: SchedulePeriod) {
  if (schedule.dueAt) return sistuDate(schedule.dueAt);
  if (!schedule.dueYear) return "Periode belum tercatat";
  return schedule.month ? `${scheduleMonths[schedule.month - 1]} ${schedule.dueYear}` : `${schedule.dueYear} · Bulan belum tercatat`;
}

export function annualSchedulePeriod(schedule: SchedulePeriod) {
  return schedule.dueYear && !schedule.dueAt && !schedule.month ? String(schedule.dueYear) : schedulePeriod(schedule);
}

export function annualYears(items: RecalibrationSchedule[], currentYear: number) {
  return [...new Set([currentYear, ...items.map(scheduledYear).filter(Boolean)])].sort((a, b) => a - b);
}

export function annualLabGroups(items: RecalibrationSchedule[], year: number) {
  const groups = new Map<string, { laboratoryId: string; labName: string; items: RecalibrationSchedule[] }>();
  for (const item of items) {
    if (scheduledYear(item) !== year) continue;
    const group = groups.get(item.laboratoryId) ?? { laboratoryId: item.laboratoryId, labName: item.labName, items: [] };
    group.items.push(item);
    groups.set(item.laboratoryId, group);
  }
  return [...groups.values()].sort((a, b) => a.labName.localeCompare(b.labName, "id-ID"));
}

export function scheduleCost(amount: number | null) {
  if (amount === null) return "Belum tercatat";
  if (amount === 0) return "Rp0";
  return amount.toLocaleString("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 });
}

function scheduleOrder(schedule: SchedulePeriod) {
  if (schedule.dueAt) return schedule.dueAt;
  if (schedule.dueYear) return `${schedule.dueYear}-${String(schedule.month || 13).padStart(2, "0")}-32`;
  return "9999";
}

export function visibleSchedules(items: RecalibrationSchedule[], state: string, query: string) {
  const search = query.trim().toLocaleLowerCase("id-ID");
  return items.filter(item => (!state || recalibrationStage(item) === state) &&
    (!search || [item.name, item.specification, ...item.members.flatMap(member => [member.name, member.specification || ""])].some(value => value.toLocaleLowerCase("id-ID").includes(search))))
    .sort((a, b) => scheduleOrder(a).localeCompare(scheduleOrder(b)) ||
      a.labName.localeCompare(b.labName, "id-ID") || a.name.localeCompare(b.name, "id-ID") || a.id.localeCompare(b.id));
}

const jakartaDate = new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Jakarta", year: "numeric", month: "2-digit", day: "2-digit" });
export function jakartaCalendarDate(date = new Date()) {
  const parts = Object.fromEntries(jakartaDate.formatToParts(date).map(part => [part.type, part.value]));
  return `${parts.year}-${parts.month}-${parts.day}`;
}

export function dateMonth(date: string): CalendarMonth {
  return { year: Number(date.slice(0, 4)), month: Number(date.slice(5, 7)) };
}

export function monthStart({ year, month }: CalendarMonth) {
  return `${year}-${String(month).padStart(2, "0")}-01`;
}

export function shiftCalendarDay(value: string, offset: number) {
  const date = new Date(value + "T00:00:00Z");
  date.setUTCDate(date.getUTCDate() + offset);
  return date.toISOString().slice(0, 10);
}

export function shiftCalendarMonth({ year, month }: CalendarMonth, offset: number): CalendarMonth {
  const date = new Date(Date.UTC(year, month - 1 + offset, 1));
  return { year: date.getUTCFullYear(), month: date.getUTCMonth() + 1 };
}

export function monthWeeks(period: CalendarMonth) {
  const first = new Date(monthStart(period) + "T00:00:00Z");
  const offset = (first.getUTCDay() + 6) % 7;
  const length = new Date(Date.UTC(period.year, period.month, 0)).getUTCDate();
  return Array.from({ length: Math.ceil((offset + length) / 7) }, (_, week) => Array.from({ length: 7 }, (_, weekday) => {
    const day = week * 7 + weekday - offset + 1;
    return day >= 1 && day <= length ? shiftCalendarDay(monthStart(period), day - 1) : null;
  }));
}

export function upcomingRecalibrations(items: RecalibrationSchedule[], today: string) {
  return items.filter(item => item.dueAt >= today && (item.state === "PLANNED" || item.state === "IN_PROGRESS"))
    .sort((a, b) => a.dueAt.localeCompare(b.dueAt));
}

import type { PostponementPersonCount, PostponementReview } from "./postponement-types";

export const insightNumber = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });
export const stageLabels: Record<string, string> = {
  "waiting-measurement": "Menunggu pengukuran", measurement: "Pengukuran", report: "Penyusunan laporan", verification: "Verifikasi", approval: "Persetujuan", authorization: "Pengesahan",
  "same-day": "Peralihan tahap pada tanggal sama", insufficient: "Tanggal belum cukup untuk satu tahap", "before-lab": "Sebelum penerimaan lab", "date-order": "Urutan tanggal perlu diperiksa", "after-authorization": "Sesudah pengesahan tersimpan",
};

export function axisTicks(maximum: number, target = 4) {
  const raw = Math.max(1, maximum) / target, power = 10 ** Math.floor(Math.log10(raw));
  const step = Math.max(1, ([1, 2, 3, 5, 10].find(value => value * power >= raw) ?? 10) * power);
  return Array.from({ length: Math.ceil(Math.max(1, maximum) / step) + 1 }, (_, i) => i * step);
}

export function wrapInsightLabel(value: string, limit = 18) {
  const lines: string[] = [];
  for (const word of value.split(/\s+/)) {
    if (lines.length && (lines[lines.length - 1] + " " + word).length <= limit) lines[lines.length - 1] += " " + word;
    else lines.push(word);
  }
  return lines;
}

function leaders<T extends { events: number }>(rows: T[]) {
  const maximum = Math.max(0, ...rows.map(row => row.events));
  return maximum > 0 ? rows.filter(row => row.events === maximum) : [];
}

export function stageInsight(review?: PostponementReview) {
  if (!review?.events) return "Belum ada kejadian pengunduran";
  const top = leaders(review.stages.filter(stage => stage.certain));
  return !top.length ? "Tahap belum dapat dipetakan" : top.length === 1 ? top[0].label + " paling sering terindikasi" : `${insightNumber(top.length)} tahap sama sering terindikasi`;
}

export function personInsight(people: PostponementPersonCount[]) {
  return people.some(person => person.events > 0) ? "Kejadian pengunduran per pelaksana" : "Belum ada pelaksana teridentifikasi";
}

export function monthTickIndices(length: number, plotWidth: number) {
  if (length <= 12) return Array.from({ length }, (_, i) => i);
  const count = Math.min(6, Math.max(2, Math.floor(plotWidth / 48)));
  return Array.from({ length: count }, (_, i) => Math.round(i * (length - 1) / (count - 1)));
}

export function monthLabel(month: string, long = false, withYear = false) {
  const [year, number] = month.split("-").map(Number);
  if (!year || !number || number > 12) return month;
  return new Intl.DateTimeFormat("id-ID", { month: long ? "long" : "short", ...(withYear ? { year: "numeric" as const } : {}), timeZone: "UTC" }).format(new Date(Date.UTC(year, number - 1, 1)));
}

export function monthlyInsight(review?: PostponementReview) {
  const top = leaders(review?.monthly ?? []);
  const multipleYears = new Set(review?.monthly?.map(row => row.month.slice(0, 4))).size > 1;
  return !top.length ? "Belum ada catatan bulanan" : top.length === 1 ? `Puncak catatan pada ${monthLabel(top[0].month, true, multipleYears)}: ${insightNumber(top[0].events)} pengunduran` : `${insightNumber(top.length)} bulan mencatat puncak ${insightNumber(top[0].events)} pengunduran`;
}

export function medianInsight(review?: PostponementReview) {
  return review?.medianExtensionDays == null ? "Belum ada selisih target valid" : `Median target mundur ${insightNumber(review.medianExtensionDays)} hari per kejadian`;
}

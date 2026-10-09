export type ChartInsight = { headline: string; detail: string; action?: string };
type Point = { label: string; value: number; missing?: boolean; remainder?: boolean };
type Series = { label: string; values: (number | null)[]; missing?: boolean[] };
export type InsightChart = { title: string; type: string; valueLabel: string; group?: string; currency?: boolean; percentage?: boolean; points: Point[]; series?: Series[] };
type InsightPlot = { title: string; type: string; unit: string; categories: string[]; series: Series[]; note?: string };

const number = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });
const money = (value: number) => "Rp " + value.toLocaleString("id-ID", { maximumFractionDigits: 0 });
const short = (label: string) => label.length > 68 ? label.slice(0, 65).replace(/\s+\S*$/, "") + "…" : label;
const known = (value: number | null | undefined): value is number => typeof value === "number" && Number.isFinite(value);
const valueAt = (series: Series, index: number) => series.missing?.[index] ? null : series.values[index];
const year = (label: string) => /^20\d{2}$/.test(label.trim()) ? Number(label) : 0;

export function insightFromPlot(plot: InsightPlot): ChartInsight | undefined {
  return chartInsight({ ...plot, valueLabel: plot.unit, currency: plot.unit === "IDR", percentage: plot.unit === "% target", points: plot.categories.map((label, i) => ({ label, value: plot.series[0]?.values[i] ?? 0, missing: !known(plot.series[0]?.values[i]) })) }, plot.note);
}

// Only describe supplied chart aggregates. Never infer causes, subscopes, or
// growth between a partial year and a full year; never sum unlike percentages.
export function chartInsight(chart: InsightChart, sourceNote = ""): ChartInsight | undefined {
  const insight = describeChart(chart);
  const partial = sourceNote.match(/[^.;]*20\d{2}[^.;]*(?:parsial|baru(?: tersedia)? sampai)[^.;]*/i)?.[0].trim();
  const partialYear = partial?.match(/20\d{2}/)?.[0];
  const scope = sourceNote.match(/Lingkup seluruh SNSU/i)?.[0];
  return insight ? { ...insight, detail: insight.detail + (partial && partialYear && insight.headline.includes(partialYear) ? " " + partial + "." : "") + (scope ? " " + scope + "." : "") } : undefined;
}

function describeChart(chart: InsightChart): ChartInsight | undefined {
  if (!chart.points.length) return undefined;
  const series = chart.series ?? [{ label: "", values: chart.points.map(point => point.missing ? null : point.value) }];
  const sourceUnit = chart.valueLabel.replace(/^jumlah\s+/i, "");
  const plainUnit = /^[A-Z]{2,8}$/.test(sourceUnit) ? sourceUnit : sourceUnit.toLowerCase();
  const unit = chart.currency ? "" : /^(jumlah|count|nilai|% target)$/i.test(plainUnit) ? "" : plainUnit === "baris" ? "catatan" : plainUnit;
  const format = (value: number) => chart.currency ? money(value) : number(value) + (chart.percentage ? "%" : unit ? " " + unit : "");
  if (series.length === 2 && series.every(item => /laki-laki|perempuan/i.test(item.label) && chart.points.every((_, i) => known(valueAt(item, i))))) {
    const totals = series.map(item => item.values.reduce<number>((sum, value) => sum + (value ?? 0), 0));
    const total = totals[0] + totals[1];
    if (total > 0) {
      const top = totals[0] >= totals[1] ? 0 : 1;
      return { headline: totals[0] === totals[1] ? "Komposisi gender seimbang, masing-masing 50%" : `${series[top].label} mencakup ${number(totals[top] / total * 100)}% personel`, detail: `${number(totals[0])} ${series[0].label.toLowerCase()} dan ${number(totals[1])} ${series[1].label.toLowerCase()} dari ${number(total)} personel dalam rekap.`, action: "Tinjau komposisi per tim saat merencanakan pengembangan SDM." };
    }
  }
  const target = series.find(item => /^(target|pagu)$/i.test(item.label));
  const actual = series.find(item => /^(capaian|realisasi|penggunaan)$/i.test(item.label));
  if (target && actual) {
    const pairs = chart.points.flatMap((point, i) => {
      const goal = valueAt(target, i), achieved = valueAt(actual, i);
      return known(goal) && goal > 0 && known(achieved) && achieved >= 0 ? [{ label: point.label, goal, achieved, i }] : [];
    });
    const current = pairs.at(-1);
    if (current) return {
      headline: `${actual.label} ${short(current.label)} mencapai ${number(current.achieved / current.goal * 100)}% ${target.label.toLowerCase()}`,
      detail: `${format(current.achieved)} dari ${target.label.toLowerCase()} ${format(current.goal)}. Selisih ${format(Math.abs(current.goal - current.achieved))} ${current.achieved < current.goal ? "di bawah" : "di atas"} target.`,
      action: "Periksa periode pelaporan sebelum membandingkan dengan tahun penuh.",
    };
  }
  if (["progress", "target"].includes(chart.type) && series.length === 2) {
    const totals = series.map(item => item.values.reduce<number>((sum, value, i) => sum + (known(valueAt(item, i)) ? value! : 0), 0));
    const total = totals[0] + totals[1];
    if (total > 0) return {
      headline: `${number(totals[0] / total * 100)}% sertifikat ${series[0].label.toLowerCase()}`,
      detail: `${number(totals[0])} dari ${number(total)} sertifikat. ${series[1].label}: ${number(totals[1])}.`,
      action: totals[1] ? "Tinjau sertifikat yang melewati target dan riwayat perubahan tenggatnya." : "Pantau order yang masih berjalan sebelum tenggatnya terlewati.",
    };
  }
  const annual = series.filter(item => year(item.label)).sort((a, b) => year(b.label) - year(a.label));
  const selected = annual.find(item => item.values.some((_, i) => known(valueAt(item, i)))) ?? series[0];
  if (!selected) return undefined;
  if (selected.values.some((_, i) => known(valueAt(selected, i)) && valueAt(selected, i)! < 0)) return undefined;
  const values = chart.points.flatMap((point, i) => {
    const value = valueAt(selected, i);
    return known(value) && value >= 0 ? [{ ...point, value }] : [];
  });
  if (!values.length) return undefined;
  const suffix = year(selected.label) ? ` · ${selected.label}` : series.length > 1 ? ` · ${selected.label}` : "";
  if (chart.type === "bullet") {
    const met = values.filter(point => point.value >= 100).length;
    const missing = chart.points.length - values.length;
    const laterEmpty = annual.find(item => year(item.label) > year(selected.label) && !item.values.some((_, i) => known(valueAt(item, i))));
    return { headline: `${met} dari ${values.length} indikator terisi mencapai target${suffix}`, detail: `Setiap indikator dibandingkan dengan targetnya sendiri.${missing ? ` ${missing} indikator belum memiliki realisasi.` : ""}`, action: laterEmpty ? `Lengkapi realisasi ${laterEmpty.label} untuk memantau capaian terbaru.` : "Tinjau indikator yang belum mencapai target pada rincian." };
  }
  const total = values.reduce((sum, point) => sum + point.value, 0);
  if (!total) return { headline: "Seluruh nilai yang terisi masih 0" + suffix, detail: `${values.length} kategori memiliki nilai 0.${chart.points.length > values.length ? " Kategori lainnya belum terisi." : ""}` };
  const ranked = values.filter(point => !point.remainder && !/^kelompok lain\b/i.test(point.label)).sort((a, b) => b.value - a.value);
  const top = ranked[0];
  if (!top) return undefined;
  const tied = ranked.filter(point => point.value === top.value);
  const lead = tied.length > 1 ? tied.length === 2 ? `${short(tied[0].label)} dan ${short(tied[1].label)}` : `${tied.length} kategori` : short(top.label);
  const period = /bulan|tahun|triwulan/i.test(chart.group ?? "") || values.every(point => /^20\d{2}(-\d{2})?$|^(Jan|Feb|Mar|Apr|Mei|Jun|Jul|Agu|Sep|Okt|Nov|Des|TW\s*[1-4])\b/i.test(point.label));
  const remainder = values.some(point => point.remainder || /^kelompok lain\b/i.test(point.label));
  const incomplete = chart.points.length - values.length;
  const nonAdditive = chart.percentage || /hari|median|rata-rata/i.test(chart.valueLabel);
  const context = chart.title + " " + (chart.group ?? "");
  let action: string | undefined;
  if (/perubahan.*tenggat|tracking.*target/i.test(context)) action = /alasan/i.test(context) ? "Tinjau alasan dan order terkait untuk menentukan tindak lanjut." : "Periksa alasan perubahan dan order yang targetnya dimundurkan.";
  else if (/revisi|akurasi/i.test(context)) action = "Tinjau jenis revisi dan sertifikat terkait untuk menemukan perbaikan proses.";
  else if (/personel|gender|pendidikan|jabatan/i.test(context)) action = "Bandingkan komposisi tim dengan beban layanan sebelum mengatur penugasan.";
  else if (/antrean|umur permohonan|backlog/i.test(context)) action = "Tinjau order tertua yang masih diproses untuk menentukan prioritas.";
  else if (/provinsi|pelanggan|kantor/i.test(context)) action = "Gunakan rincian pelanggan untuk meninjau kebutuhan layanan di wilayah ini.";
  else if (/sertifikat/i.test(context) && period) action = "Gunakan pola volume untuk merencanakan kapasitas layanan; cek cakupan periode di rincian.";
  else if (/CMC/i.test(context)) action = "Tinjau kemampuan setiap laboratorium secara terpisah pada rincian.";
  else if (/panduan/i.test(context)) action = "Tinjau kebutuhan pembaruan panduan pada setiap laboratorium.";
  else if (/ILC|perbandingan/i.test(context)) action = "Tinjau status kegiatan dan hasil perbandingan pada rincian.";
  else if (/pengembangan/i.test(context)) action = "Tinjau status topik pengembangan sebelum merencanakan layanan baru.";
  return {
    headline: nonAdditive || period ? `${lead}${tied.length > 1 ? " sama-sama" : ""} tertinggi: ${format(top.value)}${suffix}` : tied.length > 1 ? `${lead} sama-sama mencatat ${format(top.value)}${suffix}` : `${lead} menyumbang ${number(top.value / total * 100)}%${remainder ? " nilai yang ditampilkan" : " dari total"}${suffix}`,
    detail: nonAdditive ? `${format(top.value)} pada ${top.label}.${incomplete ? ` ${incomplete} kategori belum terisi.` : ""}` : `${format(top.value)} dari total ${format(total)}${series.length > 1 ? ` pada seri ${selected.label}` : " pada grafik"}.${remainder ? " Sebagian kategori dirangkum sebagai kelompok lain." : ""}${incomplete ? ` ${incomplete} kategori belum terisi.` : ""}`,
    action,
  };
}

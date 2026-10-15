const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
const monthWords = ["JANUARI", "FEBRUARI", "MARET", "APRIL", "MEI", "JUNI", "JULI", "AGUSTUS", "SEPTEMBER", "OKTOBER", "NOVEMBER", "DESEMBER"];

function calendarPoint(label: string) {
  if (/^20\d{2}$/.test(label)) return { kind: "year", value: Number(label), label };
  if (/^20\d{2}-(0[1-9]|1[0-2])$/.test(label)) {
    const month = Number(label.slice(-2)) - 1;
    return { kind: "date", value: Number(label.slice(0, 4)) * 12 + month, label: months[month] };
  }
  const quarter = label.match(/^TW\s*(IV|III|II|I|[1-4])$/i)?.[1]?.toUpperCase();
  if (quarter) return { kind: "quarter", value: ["I", "II", "III", "IV"].includes(quarter) ? ["I", "II", "III", "IV"].indexOf(quarter) : Number(quarter) - 1, label };
  const month = monthWords.findIndex((word, i) => word === label.toUpperCase() || months[i].toUpperCase() === label.toUpperCase());
  return month < 0 ? null : { kind: "month", value: month, label: months[month] };
}

// Positions retain real calendar gaps; ticks stay horizontal and never shrink
// to fit a long timeline. The first and most recent period always remain visible.
export function lineAxis(categories: string[], width: number, fontSize: number) {
  const calendar = categories.map(calendarPoint);
  const temporal = calendar.length > 0 && calendar.every(point => point && point.kind === calendar[0]?.kind);
  const values = temporal ? calendar.map(point => point!.value) : categories.map((_, i) => i);
  const min = Math.min(...values), max = Math.max(...values);
  const positions = values.map(value => max === min ? .5 : (value - min) / (max - min));
  const multipleYears = temporal && calendar[0]?.kind === "date" && new Set(categories.map(label => label.slice(0, 4))).size > 1;
  const labels = categories.map((label, i) => temporal ? calendar[i]!.label + (multipleYears ? "\n" + label.slice(0, 4) : "") : label);
  const gap = Math.max(1, ...labels.flatMap(label => label.split("\n").map(part => part.length))) * fontSize * .58 + 14;
  const last = categories.length - 1;
  const ticks: number[] = categories.length ? [0] : [];
  for (let i = 1; i < last; i++) {
    // Long monthly histories use year boundaries rather than repeated month names.
    if (multipleYears && categories.length > 12 && !categories[i].endsWith("-01")) continue;
    if ((positions[i] - positions[ticks[ticks.length - 1]]) * width >= gap && (positions[last] - positions[i]) * width >= gap) ticks.push(i);
  }
  if (last > 0) ticks.push(last);
  return { positions, ticks: ticks.map(index => ({ index, label: labels[index] })) };
}

// Missing observations split a line; an observed zero remains a real point.
export function lineSegments(values: (number | null)[]) {
  const segments: number[][] = [];
  let current: number[] = [];
  values.forEach((value, index) => {
    if (value === null || !Number.isFinite(value)) {
      if (current.length) segments.push(current);
      current = [];
    } else current.push(index);
  });
  if (current.length) segments.push(current);
  return segments;
}

// Keep direct values useful on small screens without squeezing their text.
// Dense plots label the latest observation; individual points retain all values.
export function lineValueLabelIndices(labels: (string | null)[], positions: number[], width: number, fontSize: number) {
  const known = labels.flatMap((label, index) => label === null ? [] : [index]);
  if (!known.length) return [];
  const latest = known[known.length - 1];
  if (labels.length > 8) return [latest];
  for (let i = 1; i < known.length; i++) {
    const previous = known[i - 1], current = known[i];
    const gap = (labels[previous]!.length + labels[current]!.length) * fontSize * .58 / 2 + 8;
    if (Math.abs(positions[current] - positions[previous]) * width < gap) return [latest];
  }
  return known;
}

export function coveredMonthlyValues(values: number[], cutoff: string | null, year: number) {
  const month = cutoff && /^20\d{2}-(0[1-9]|1[0-2])-/.test(cutoff) ? (Number(cutoff.slice(0, 4)) - year) * 12 + Number(cutoff.slice(5, 7)) - 1 : values.findLastIndex(value => value > 0);
  return values.map((value, index) => index > month && value === 0 ? null : value);
}

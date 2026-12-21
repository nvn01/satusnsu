// Deliberately representative canonical requests for frontend behavior checks.
// These are synthetic CI records, not production totals or an export snapshot.
export const timingRequests = [
  { id: "710001", field: "massa", subscope: "gaya-torsi", measurement: "torsi", registered: "2025-12-20", authorized: "2026-01-20", target: "2026-01-20", started: "2025-12-22", finished: "2026-01-02" },
  { id: "710002", field: "massa", subscope: "gaya-torsi", measurement: "torsi", registered: "2026-01-04", authorized: "2026-01-10", target: "2026-01-09", started: "2026-01-05", finished: "2026-01-06" },
  { id: "710003", field: "massa", subscope: "gaya-torsi", measurement: "gaya", registered: "2026-01-12", authorized: "2026-01-12", target: "", started: "", finished: "" },
  { id: "710004", field: "massa", subscope: "tekanan", measurement: "", registered: "2026-01-10", authorized: "2026-01-08", target: "tanggal tidak valid", started: "2026-01-09", finished: "2026-01-08" },
  { id: "710005", field: "massa", subscope: "unmapped", measurement: "", registered: "", authorized: "2026-03-01", target: "2026-03-01", started: "", finished: "" },
  { id: "710006", field: "panjang", subscope: "dimensi", measurement: "", registered: "2026-01-01", authorized: "2026-01-21", target: "2026-01-19", started: "2026-01-02", finished: "2026-01-03" },
  { id: "710007", field: "biologi", subscope: "biologi", measurement: "", registered: "2026-04-01", authorized: "2026-04-01", target: "2026-04-01", started: "2026-04-01", finished: "2026-04-01" },
  { id: "710008", field: "massa", subscope: "gaya-torsi", measurement: "torsi", registered: "2025-07-01", authorized: "2025-08-01", target: "2025-08-01", started: "2025-07-02", finished: "2025-07-02" },
  { id: "710009", field: "kelistrikan", subscope: "kelistrikan", measurement: "", registered: "2026-01-01", authorized: "2026-01-02", target: "2026-01-02", started: "2026-01-01", finished: "2026-01-02" },
  { id: "710010", field: "massa", subscope: "gaya-torsi", measurement: "torsi", registered: "2026-02-01", authorized: "", target: "2026-02-08", started: "2026-02-02", finished: "" },
];

export const timingKinds = ["duration", "target", "measurement"];
const laboratoryNames = { massa: "Massa", panjang: "Panjang", biologi: "Biologi", kelistrikan: "Kelistrikan", akustik: "Akustik dan Vibrasi", radiasipengion: "Radiasi Pengion" };
const durationBands = ["0–30 hari", "31–60 hari", "61–90 hari", "91–180 hari", ">180 hari"];
const titles = { duration: "Durasi daftar sampai pengesahan", target: "Pengesahan dibanding target selesai", measurement: "Observasi lama pengukuran" };
const day = value => {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return null;
  const date = new Date(value + "T00:00:00Z");
  return Number.isFinite(date.valueOf()) && date.toISOString().slice(0, 10) === value ? date.valueOf() / 86400000 : null;
};
function pair(row, timing) {
  const [start, finish] = timing === "duration" ? [row.registered, row.authorized]
    : timing === "target" ? [row.target, row.authorized] : [row.started, row.finished];
  if (!start || !finish) return { status: "missing", days: null };
  const from = day(start), until = day(finish);
  if (from === null || until === null || timing !== "target" && until < from) return { status: "invalid", days: null };
  return { status: "valid", days: until - from };
}
function metricsFor(review) {
  return [{ label: "Permohonan sesuai kohort", value: review.requests },
    { label: "Pasangan tanggal valid", value: review.valid },
    { label: "Tanggal belum lengkap", value: review.missing },
    { label: "Tanggal invalid / terbalik", value: review.invalid },
    ...(review.timing === "target" ? [{ label: "Sesuai target", value: review.within }, { label: "Melewati target", value: review.late }]
      : review.medianDays === undefined ? [] : [{ label: "Median durasi valid", value: review.medianDays, unit: "hari kalender" }])];
}

export function serviceTimingResult(input = {}) {
  const q = input instanceof URLSearchParams ? input : new URLSearchParams(input);
  const timing = q.get("timing");
  if (!timingKinds.includes(timing)) throw new Error("Timing fixture requires an explicit supported timing kind.");
  const field = (q.get("field") || "").replace(/^SNSU-/, "").toLowerCase();
  const scope = q.get("directorate") || "mrb";
  const requestedYears = (q.get("years") || q.get("year") || "0").split(",").filter(value => value !== "0");
  const basis = timing === "measurement" ? "registered" : "authorized";
  const selected = timingRequests.filter(row => (scope === "tk" ? row.field === "kelistrikan" : scope === "mrb" ? row.field !== "kelistrikan" : true)
    && (!field || row.field === field)
    && (!q.get("subscope") || row.subscope === q.get("subscope"))
    && (!q.get("measurement") || row.measurement === q.get("measurement"))
    && (!requestedYears.length || requestedYears.includes(row[basis].slice(0, 4))));
  const observations = selected.map(row => ({ row, ...pair(row, timing) }));
  const valid = observations.filter(item => item.status === "valid");
  const yearBasis = timing === "measurement" ? "Tahun pendaftaran" : "Tahun pengesahan";
  const review = {
    requests: selected.length, valid: valid.length,
    missing: observations.filter(item => item.status === "missing").length,
    invalid: observations.filter(item => item.status === "invalid").length,
    within: timing === "target" ? valid.filter(item => item.days <= 0).length : 0,
    late: timing === "target" ? valid.filter(item => item.days > 0).length : 0,
    timing, unit: "order", yearBasis, durationUnit: "hari kalender",
  };
  if (timing !== "target" && valid.length) {
    const days = valid.map(item => item.days).sort((a, b) => a - b), middle = Math.floor(days.length / 2);
    review.medianDays = days.length % 2 ? days[middle] : (days[middle - 1] + days[middle]) / 2;
  }
  const group = timing === "duration" ? "Rentang durasi" : "Bidang";
  const labs = [...new Set(selected.map(row => row.field))];
  let points, series;
  if (timing === "duration") {
    points = durationBands.map((label, index) => ({ label, value: valid.filter(item => [30, 60, 90, 180, Infinity].findIndex(limit => item.days <= limit) === index).length, missing: valid.length === 0 }));
  } else if (timing === "target") {
    series = [{ label: "Sesuai target", color: "056992", values: labs.map(lab => valid.filter(item => item.row.field === lab && item.days <= 0).length) },
      { label: "Melewati target", color: "DC5B41", values: labs.map(lab => valid.filter(item => item.row.field === lab && item.days > 0).length) }];
    points = labs.map((lab, index) => ({ label: laboratoryNames[lab], value: series[0].values[index] + series[1].values[index],
      missing: series[0].values[index] + series[1].values[index] === 0 }));
    for (const item of series) item.missing = points.map(point => point.missing);
  } else points = labs.map(lab => ({ label: laboratoryNames[lab], value: valid.filter(item => item.row.field === lab).length, missing: !valid.some(item => item.row.field === lab) }));
  const columns = ["No. Order", "Bidang", "Tanggal Daftar", "Tanggal Pengesahan", "Target Selesai", "Mulai Pengukuran", "Selesai Pengukuran", "Durasi (hari)", "Lama Pengukuran (hari)", "Hasil target akhir"];
  const records = selected.map(row => {
    const outcome = pair(row, "target");
    const cells = ["CI-TIMING-" + row.id, laboratoryNames[row.field], row.registered, row.authorized, row.target, row.started, row.finished,
      pair(row, "duration").days, pair(row, "measurement").days,
      outcome.status === "valid" ? outcome.days <= 0 ? "Sesuai target" : "Melewati target" : outcome.status === "missing" ? "Belum lengkap" : "Perlu diperiksa"];
    return { id: "timing:" + row.id, sourceTable: "permohonan_layanan", sourceId: row.id, cells,
      details: [...columns.map((label, index) => ({ label, value: cells[index] === null ? "" : String(cells[index]) })), { label: "Identitas kanonis", value: row.id }] };
  });
  const page = Number(q.get("page") || 1), pageSize = Number(q.get("pageSize") || 10);
  return {
    title: titles[timing], sourceLabel: "Fixture CI representatif · layanan terpadu; bukan hitungan produksi", dateLabel: yearBasis,
    columns: columns.map(label => ({ label, type: label.includes("hari") ? "number" : /Tanggal|Mulai|Selesai/.test(label) && label !== "Hasil target akhir" ? "date" : "text" })),
    records: records.slice((page - 1) * pageSize, page * pageSize), total: records.length, sourceTotal: records.length,
    page, pageSize, undated: selected.filter(row => !row[basis]).length, groups: [group], facets: [], numericFilters: [], metrics: metricsFor(review),
    serviceTimingReview: review,
    period: { label: yearBasis + (requestedYears.length ? " " + requestedYears.join(", ") : " · semua tahun"), basis: yearBasis,
      years: ["2025", "2026"], selectedYears: requestedYears },
    chart: { title: titles[timing], group, groupLabel: group, type: q.get("presentation") || (timing === "target" ? "target" : "bar"),
      currency: false, valueLabel: "Order", recordUnit: "order", percentage: timing === "target", points,
      ...(series ? { series, seriesGroup: "Hasil target akhir" } : {}) },
  };
}

// Production screenshot mode carries exact verified aggregate values only.
// No synthetic record is presented as evidence for those production totals.
export function productionServiceTimingResult(input, aggregates) {
  const q = input instanceof URLSearchParams ? input : new URLSearchParams(input);
  const scope = q.get("field") || "mrb", timing = q.get("timing");
  const aggregate = aggregates[scope + "-" + timing];
  if (!aggregate || q.get("year") !== "2026" || q.get("subscope") || q.get("measurement")) return serviceTimingResult(q);
  const response = serviceTimingResult(q);
  const groups = Object.entries(aggregate.groups);
  if (timing !== "duration") groups.sort(([a, first], [b, second]) =>
    (timing === "target" ? second.within + second.late - first.within - first.late : second - first) || laboratoryNames[a].localeCompare(laboratoryNames[b]));
  const points = groups.map(([key, value]) => ({ label: laboratoryNames[key] || key, value: timing === "target" ? value.within + value.late : value }));
  const series = timing === "target" ? [
    { label: "Sesuai target", color: "056992", values: groups.map(([, value]) => value.within) },
    { label: "Melewati target", color: "DC5B41", values: groups.map(([, value]) => value.late) },
  ] : undefined;
  const review = { ...aggregate.counts, timing, unit: "order", yearBasis: response.serviceTimingReview.yearBasis, durationUnit: "hari kalender" };
  return { ...response,
    sourceLabel: "Agregat order kanonis produksi · diverifikasi 24 November 2026; tanpa identitas pribadi",
    records: [], total: aggregate.counts.requests, sourceTotal: aggregate.counts.requests,
    serviceTimingReview: review, metrics: metricsFor(review),
    period: { ...response.period, label: response.serviceTimingReview.yearBasis + " 2026", selectedYears: ["2026"], years: ["2026"] },
    chart: { ...response.chart, points, ...(series ? { series } : {}) },
  };
}

export function timingOverview(query, aggregates) {
  return Object.fromEntries(timingKinds.map(timing => {
    const q = new URLSearchParams(query);
    q.set("timing", timing);
    const { chart, period, total, serviceTimingReview } = aggregates ? productionServiceTimingResult(q, aggregates) : serviceTimingResult(q);
    return [timing, { chart, period, total, serviceTimingReview }];
  }));
}

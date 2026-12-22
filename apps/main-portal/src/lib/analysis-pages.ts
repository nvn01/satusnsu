import { pageDataNotes } from "./analysis-notes.ts";
import { REQUEST_OUTCOME_CHART } from "./request-outcomes.ts";
import { servicePhaseDefinitions } from "./service-stages.ts";
import { serviceStandardOptions } from "./service-standards.ts";
import { serviceTimingOptions } from "./service-timing.ts";
import { backlogAgeOption, backlogStatusOption } from "./service-backlog.ts";

export type AnalysisOption = {
  id: string;
  title: string;
  source: Record<string, string | number>;
  group: string;
  labs?: boolean;
  years?: boolean;
  fixedLab?: string;
  overview?: boolean;
  currentOnly?: boolean;
  overviewTitle?: string;
  combinedOnly?: boolean;
  preview?: "comparison-register" | "postponement-register";
};
export type AnalysisPage = {
  section: string;
  slug: string;
  label: string;
  charts: AnalysisOption[];
  note?: string;
  pending?: string;
  labEntry?: boolean;
  labFilter?: boolean;
  periodYears?: string[];
  related?: { label: string; href: string };
};
export const mrbLaboratories = [
  { field: "massa", label: "Massa" },
  { field: "panjang", label: "Panjang" },
  { field: "akustik", label: "Akustik dan Vibrasi" },
  { field: "radiasipengion", label: "Radiasi Pengion" },
  { field: "biologi", label: "Biologi" },
];
const mrb = (id: string, title: string, type: string, labs = true): AnalysisOption => ({ id: "mrb-" + id, title, source: { view: "mrb", metric: id, chartType: type }, group: "Kategori", labs, years: !["personnel", "gender", "education", "positions", "cmc-count", "guidelines", "ilc"].includes(id) });
const sparta = (id: string, title: string): AnalysisOption => ({ id, title, source: { view: "sparta", chartId: id, dimension: "all" }, group: "", labs: true });
const survey = (metric: string, group: string, title: string, form = ""): AnalysisOption => ({ id: "survey-" + metric + (form ? "-" + form : ""), title, source: { view: "survey", metric, year: 0, chartType: "bar", ...(form ? { form } : {}) }, group, labs: true, years: true });
const mrq = (id: string, title: string, metric: string): AnalysisOption => ({ id, title, source: { view: "mrq", chartId: id, metric }, group: "", fixedLab: "massa" });
const issuedHistory = (id: string, title: string, group: string, source: Record<string, string | number>): AnalysisOption => ({ id, title, group, source: { view: "history", ...source }, labs: true, years: true });
export const quarterlyCertificates = issuedHistory("history-quarter-issued", "Sertifikat per triwulan", "Triwulan", { chartId: "history-quarters", chartType: "column" });
export const customerComposition = issuedHistory("history-customer-relations", "Asal pelanggan pada sertifikat", "Jenis Pelanggan", { chartType: "pie" });
const massaBilling = [mrq("mrq-pnbp", "Massa · tagihan bertanggal bayar per sublingkup", "pnbp"), mrq("mrq-pnbp-scope", "Massa · tagihan per sublingkup", "pnbp"), mrq("mrq-grand-total", "Massa · ringkasan tagihan", "pnbp"), mrq("mrq-paid-customers", "Massa · pelanggan dengan tagihan dibayar terbesar", "pnbp")];
const service = (metric: string, group: string, title: string, extra: Record<string, string | number> = {}): AnalysisOption => ({ id: "services-" + metric + "-" + group + "-" + (extra.value ?? "count") + "-" + (extra.kind ?? ""), title, source: { view: "services", metric, year: 2026, value: "count", ...extra }, group, labs: true, years: true });
export const requestOutcomeOption: AnalysisOption = { id: REQUEST_OUTCOME_CHART, title: "Penolakan dan pembatalan kalibrasi", source: { view: "services", metric: "request-outcomes", year: 2026, kind: "kalibrasi", chartType: "bar" }, group: "Status sumber", labs: true, years: true, overview: false };
const recap = (metric: string, group: string, title: string, currency = false): AnalysisOption => ({ id: "recap-" + metric + "-" + (currency ? "amount" : "count"), title, source: { view: "recap", metric, year: 2026, snapshot: "july", value: currency ? "amount" : "count" }, group, labs: true, years: true });
const activity = (kind: string, title: string, validated = true): AnalysisOption => ({ id: (validated ? "validated-" : "activities-") + kind, title, source: { view: validated ? "validated" : "activities", kind, chartId: validated ? "validated-quarters" : "activity-months", quarter: 0, month: 0 }, group: validated ? "Triwulan" : "Bulan", labs: validated });
const massaOperationCharts: AnalysisOption[] = [
  ...[["measurement-start", "Mulai pengukuran"], ["measurement-finish", "Selesai pengukuran"], ["report", "Selesai laporan"], ["supervision", "Penyeliaan"], ["authorization", "Pengesahan"], ["handover", "Serah alat"]].map(([phase, label]) => ({ id: "operations-massa-"+phase, title: label+" per bulan", source: {view:"services",metric:"operations",field:"massa",phase,chartType:"bar"}, group:"Bulan",labs:true,fixedLab:"massa",years:true,overview:false })),
  { id:"massa-parameters",title:"Parameter kalibrasi Massa",source:{view:"services",metric:"service-parameters",field:"massa",kind:"kalibrasi",chartType:"bar"},group:"Kaitan tarif",fixedLab:"massa",labs:true,years:true,overview:false },
];
const revisionsByLab: AnalysisOption = { id: "validated-revisi-lab", title: "Revisi sertifikat menurut laboratorium", source: { view: "validated", kind: "revisi", quarter: 0, chartType: "bar" }, group: "Bidang", labs: true };
export const customerProvinceMap: AnalysisOption = { ...service("locations", "Provinsi", "Sebaran permohonan pelanggan per provinsi"), id: "customer-province-map", overview: false, source: { view: "services", metric: "locations", year: 2026, chartType: "map" } };
export const customerOrders: AnalysisOption = { id: "customer-orders", title: "Pemilik dengan permohonan terbanyak", source: { view: "services", metric: "customer-orders", field: "massa", year: 2026, chartType: "bar" }, group: "Nama Pemilik", labs: true, years: true, fixedLab: "massa", overview: false };
const deadline = (group: string, title: string): AnalysisOption => ({ id: "deadlines-" + group, title, source: { view: "deadlines", year: 2026, kind: "target_selesai", chartType: "bar" }, group, labs: true, years: true });
const postponed = (group: string, title: string): AnalysisOption => ({ ...deadline(group, title), id: "postponed-" + group, source: { view: "deadlines", year: 0, kind: "target_selesai", direction: "postponed", chartType: "bar" } });
const delayed = (group: string, title: string): AnalysisOption => ({ id: "delays-" + group, title, source: { view: "delays", year: 0, chartType: group === "Bulan" ? "column" : "bar" }, group, labs: true, years: true });
const massaDetails = [mrq("mrq-certificates", "Massa · sertifikat per sublingkup", "certificates"), mrq("mrq-customer-split", "Massa · internal dan eksternal", "certificates"), mrq("mrq-cert-months", "Massa · sertifikat per bulan", "certificates"), mrq("mrq-scope-months", "Massa · sertifikat per bulan dan sublingkup", "certificates"), mrq("mrq-order", "Massa · status order", "requests"), mrq("mrq-requests-scope", "Massa · permohonan per sublingkup", "requests"), mrq("mrq-request-months", "Massa · pendaftaran per bulan", "requests"), mrq("mrq-executor", "Massa · pelaksanaan", "executor"), mrq("mrq-supervisor", "Massa · penyeliaan", "supervisor"), mrq("mrq-order-customers", "Massa · permohonan pelanggan eksternal terbanyak", "requests")];
const laboratoryCharts: AnalysisOption[] = [
  { ...service("requests", "Bidang", "Permohonan menurut laboratorium"), combinedOnly: true },
  service("requests", "Jenis Layanan", "Jenis permohonan layanan"),
  service("requests", "Status Analitik", "Status permohonan"),
  service("queue", "Kelompok Umur", "Umur permohonan dalam antrean"),
  service("measurement", "Bidang", "Alat dengan tanggal pengukuran lengkap"),
  { id: "history-year", title: "Sertifikat menurut tahun", source: { view: "history", chartId: "history-year", year: 0 }, group: "Tahun", labs: true, years: true },
  sparta("sparta-months", "Sertifikat disahkan per bulan · 2026"),
  sparta("sparta-customers", "Kantor pelanggan eksternal terbanyak · 2026"),
  service("locations", "Provinsi", "Provinsi pelanggan · 10 terbesar"),
  service("locations", "Penanda Insitu", "Insitu pada permohonan kalibrasi"),
  recap("price", "Rentang Tagihan", "Nilai tagihan sertifikat per rentang", true),
  ...massaDetails.map(chart => ({ ...chart, overview: false })),
  // Keep named MRQ links valid, but do not present their Massa-only source as
  // extra common indicators inside one laboratory's overview.
  ...[mrq("mrq-comparison", "Massa · daftar vs sertifikat", "comparison"), mrq("mrq-provinces", "Massa · order per provinsi", "requests"), mrq("mrq-province-map", "Massa · peta order", "requests"), mrq("mrq-insitu", "Massa · insitu per sublingkup", "insitu"), ...massaBilling].map(chart => ({ ...chart, overview: false })),
];

// Navigation and dashboard shortcuts use the same source catalogue. Source
// cohorts are never inferred from a display title or a clicked point.
export const analysisPages: AnalysisPage[] = [
  { section: "scientific", slug: "cmc", label: "CMC", charts: [mrb("cmc-count", "Jumlah CMC MRB", "column"), { id:"cmc-published", title:"ID CMC terbit di KCDB", source:{view:"cmc",metric:"inventory",chartType:"bar"}, group:"Laboratorium", labs:true, overview:false }, { id:"cmc-submissions", title:"Status pengajuan CMC", source:{view:"cmc",metric:"submissions",chartType:"bar"}, group:"Status", labs:true, years:true, overview:false }], note: "Stok kemampuan, snapshot ID terbit dan pengajuan adalah tiga jenis catatan berbeda. Riwayat tetap terhubung pada ID resmi lengkap yang sama." },
  { section: "scientific", slug: "key-comparison", label: "Key Comparison", charts: [mrb("ilc", "Partisipasi perbandingan menurut jenis dan laboratorium", "heatmap"), { ...mrb("ilc", "Status kegiatan perbandingan", "bar"), id: "mrb-ilc-status", group: "Status / Keterangan", preview: "comparison-register" as const }, { ...mrb("ilc", "Partisipasi per laboratorium", "column"), id: "mrb-ilc-lab", group: "Laboratorium", overview: false }], note: "Status dan nama perbandingan mengikuti catatan sumber; pengukuran selesai belum berarti hasil akhir terbit." },
  { section: "scientific", slug: "peer-review", label: "Peer Review", charts: [], pending: "Catatan peer review MRB belum tersedia di sumber yang sudah diimpor." },
  { section: "scientific", slug: "new-development", label: "New Development", charts: [mrb("development", "Pengembangan kemampuan · status catatan", "stacked-column"), { ...mrb("development", "Topik pengembangan menurut laboratorium", "column"), id: "mrb-development-lab", group: "Laboratorium" }], note: "Topik pengembangan belum dapat dihitung sebagai layanan baru yang sudah tersedia. Target PK dan tanggal layanan mulai tersedia perlu dilengkapi." },
  { section: "scientific", slug: "recalibration", label: "Recalibration", charts: [mrb("recalibration", "Rekalibrasi · tahap pelaksanaan", "stacked-column"), { ...mrb("recalibration", "Catatan rekalibrasi per lab", "column"), id: "mrb-recalibration-lab", group: "Laboratorium" }] },
  { section: "scientific", slug: "snsu-guideline", label: "SNSU Guideline", charts: [mrb("guidelines", "Panduan SNSU yang telah diterbitkan", "column")], note: "Sumber sekarang memuat stok panduan dan catatan rencana review per lab; belum ada daftar lengkap judul dan berkas setiap panduan." },
  { section: "scientific", slug: "scientific-paper", label: "Karya ilmiah", charts: [mrb("papers", "Catatan karya ilmiah per lab dan tahun", "grouped-column"), { ...mrb("papers", "Status karya ilmiah", "bar"), id: "mrb-papers-status", group: "Status / Keterangan" }], note: "Judul, penulis, dan status tersedia pada Rincian. Catatan karya ilmiah mencakup yang terbit, dipresentasikan, dan status yang belum diisi." },
  { section: "scientific", slug: "sni", label: "Dukungan SNI", charts: [mrb("sni", "Dukungan perumusan SNI", "column")] },
  { section: "qms", slug: "compliance", label: "Compliance", charts: [], pending: "Sumber QMS compliance belum memuat hasil penilaian. Persentase compliance belum dapat dihitung." },
  { section: "qms", slug: "human-resources", label: "Human Resources", charts: [mrb("personnel", "Jumlah personel per tim", "column"), mrb("gender", "Gender per tim", "grouped-column"), mrb("education", "Kualifikasi pendidikan", "pie"), mrb("positions", "Jabatan fungsional", "column", false), mrb("training", "Pengembangan kompetensi SDM", "column", false)] },
  { section: "services", slug: "laboratories", label: "Laboratorium", labEntry: true, charts: laboratoryCharts, note: "Permohonan dan lokasi memakai seluruh tahun sumber SPARTA; sertifikat bulanan memakai ekspor 2026. Riwayat sertifikat dan nilai tagihan memakai sumber serta cutoff masing-masing, yang dapat diperiksa lewat Lihat data. Nilai tagihan belum otomatis menjadi penerimaan kas. Data yang belum tersedia tidak diganti dengan angka perkiraan." },
  { section: "services", slug: "certificate-issued", label: "Sertifikat & penyelesaian", labFilter: true, periodYears: ["2026", "2025", "2024", "2023", "2022", "2021", "2020"], charts: [quarterlyCertificates, issuedHistory("history-month-issued", "Sertifikat disahkan per bulan", "Bulan", { chartType: "line" }), issuedHistory("history-labs-issued", "Sertifikat menurut laboratorium", "Bidang", { chartType: "bar" }), issuedHistory("history-year-issued", "Riwayat sertifikat database", "Tahun", { chartId: "history-year", year: 0 }), { ...mrb("certificates", "Sertifikat yang dilaporkan MRB · 2021–2025", "grouped-column"), overview: false }, ...[sparta("sparta-months", "Sertifikat disahkan per bulan · ekspor 2026"), sparta("sparta-divisions", "Sertifikat menurut bidang MRB · ekspor 2026"), sparta("sparta-instruments", "Sertifikat menurut alat pelanggan · ekspor 2026"), sparta("sparta-status", "Status pada sertifikat · ekspor 2026")].map(chart => ({ ...chart, overview: false }))] },
  { section: "services", slug: "turnaround-time", label: "Turnaround Time", labFilter: true, charts: [
    ...serviceStandardOptions,
    ...serviceTimingOptions,
    ...servicePhaseDefinitions.map(phase => ({ id: "stage-" + phase.code, title: phase.label, source: { view: "services", metric: "service-stages", phase: phase.code, chartType: "bar", year: 0 }, group: "Kelengkapan tanggal", labs: true, years: true, overview: phase.code === "lab-total" })),
    { ...postponed("Pelaksana individu", "Perubahan target pada penugasan tercatat"), overview: false },
    { ...postponed("Bidang", "Kejadian pengunduran target menurut laboratorium"), overview: false },
    { ...postponed("Pelaksana tercatat pada alat", "Pengunduran target · pelaksana dan alasan"), preview: "postponement-register" as const, overview: false },
    { ...postponed("Alasan", "Alasan asli pengunduran target"), overview: false },
    { ...postponed("Bulan", "Kejadian pengunduran per bulan"), overview: false },
    { ...postponed("Kelompok tambahan target", "Besar pengunduran target"), overview: false },
    { ...sparta("sparta-duration", "Durasi daftar sampai pengesahan · 2026"), overview: false },
    { ...delayed("Bidang", "Pengesahan lewat target menurut laboratorium"), overview: false },
    { ...delayed("Lama Keterlambatan", "Lama keterlambatan pengesahan"), overview: false },
    { ...delayed("Bulan", "Pengesahan lewat target menurut bulan"), overview: false },
    { ...delayed("Pola tanggal snapshot", "Pola tanggal pengukuran dan pengesahan pada alat terlambat"), overview: false },
    { ...deadline("Bidang", "Kejadian perubahan target menurut laboratorium"), overview: false }, { ...deadline("Alasan", "Alasan perubahan target selesai"), overview: false },
  ], note: "Riwayat target menghitung kejadian perubahan tenggat, termasuk permohonan yang belum menerbitkan sertifikat. Rincian memuat order, alat, target lama–baru, selisih hari, alasan sumber, dan pengesahan yang dapat dicocokkan. Satu order dapat memiliki beberapa alat dan perubahan; perubahan target tidak otomatis membuktikan penyebab keterlambatan. Target snapshot belum menjadi SLA resmi pada PK." },
  { section: "services", slug: "backlog-rate", label: "Backlog Rate", charts: [service("queue", "Bidang", "Antrean kalibrasi per lab"), service("queue", "Kelompok Umur", "Umur permohonan dalam antrean"), backlogStatusOption, backlogAgeOption], note: "Antrean mengikuti status diproses pada snapshot sumber. Belum tersedia denominator dan definisi resmi backlog rate." },
  { section: "services", slug: "satisfaction-score", label: "Satisfaction Score", labFilter: true, charts: [
    ...(["p19", "p10", "p9"] as const).map(form => ({ ...survey("scores", "Pertanyaan", "Skor setiap pertanyaan · " + ({ p19: "P1–P19", p10: "P1–P10", p9: "P1–P9" }[form]), form), overview: form === "p19", source: { view: "survey", metric: "scores", year: 0, form, chartType: "likert" } })),
    { ...survey("topics", "Topik", "Ketersediaan kategori masukan pada sumber"), overview: false },
    { ...survey("responses", "Bidang", "Isian survei menurut laboratorium"), overview: false },
    { ...survey("comments", "Bidang", "Masukan pelanggan"), overviewTitle: "Cuplikan masukan pelanggan", overview: false },
    { ...survey("answers", "Nilai Jawaban", "Nilai jawaban pada isian P1–P10", "p10"), overview: false },
    { ...survey("answers", "Nilai Jawaban", "Nilai jawaban pada isian P1–P9", "p9"), overview: false },
    { ...survey("answers", "Nilai Jawaban", "Nilai jawaban pada isian P1–P19", "p19"), overview: false },
    { ...survey("answers", "Nilai Jawaban", "Jawaban P1–P9 lintas pola isian"), overview: false },
    { ...sparta("sparta-survey", "Kelengkapan tanggal pengisian survei · ekspor 2026"), overview: false },
  ] },
  { section: "services", slug: "certificate-accuracy", label: "Certificate Accuracy", labFilter: true, charts: [revisionsByLab, activity("revisi", "Revisi sertifikat · aktivitas bertanggal"), { ...activity("revisi", "Revisi pada ekspor sumber · seluruh MRB", false), combinedOnly: true }], note: "Rincian per lab memakai tahun aktivitas revisi dan mempertahankan tanggal pengesahan sertifikat asal, termasuk tahun sebelumnya atau yang belum diketahui. Catatan revisi ekspor sumber memiliki kohort berbeda dan tidak dijumlahkan dengan aktivitas tervalidasi. Revisi belum dapat disamakan dengan sertifikat tidak akurat tanpa klasifikasi alasan dan definisi indikator." },
  { section: "services", slug: "customers", label: "Pelanggan & instansi", labFilter: true, periodYears: ["2026", "2025", "2024", "2023", "2022", "2021", "2020"], charts: [customerComposition, customerProvinceMap, sparta("sparta-customers", "Kantor pelanggan eksternal terbanyak"), recap("frequency", "Kelompok Pelanggan", "Frekuensi layanan per pelanggan"), recap("contribution", "Kelompok Pelanggan", "Pelanggan menurut kontribusi tagihan"), recap("contribution", "Kelompok Pelanggan", "Tagihan menurut kelompok pelanggan", true), recap("price", "Rentang Tagihan", "Sertifikat menurut rentang tagihan"), recap("price", "Rentang Tagihan", "Nilai tagihan per rentang sertifikat", true), recap("government", "Instansi", "Layanan instansi pemerintah dan PTN"), recap("government", "Instansi", "Tagihan instansi pemerintah dan PTN", true), recap("customers", "Nama Pemilik", "Pelanggan dengan tagihan terbesar", true)], note: "Peta menghitung permohonan kalibrasi berdasarkan alamat pelanggan, bukan pelanggan unik. Rekap pelanggan dan tagihan mengikuti tahun serta snapshot masing-masing; tagihan bukan penerimaan kas PNBP." },
  { section: "services", slug: "crm", label: "CRM", charts: [], pending: "CRM adalah Certified Reference Material (Bahan Acuan Tersertifikasi). Sesuai konfirmasi mentor, MRB belum menjalankan layanan CRM, termasuk Biologi. Data MRB belum tersedia; layanan CRM yang sudah berjalan berada di TK melalui laboratorium Kimia." },
  { section: "services", slug: "pt", label: "PT", charts: [service("up", "Tahun Sumber", "Pendaftaran uji profisiensi menurut tahun", { year: 0 }), service("requests", "Alat / Skema", "Bahan uji yang didaftarkan untuk UP", { kind: "uji_profisiensi" })], note: "Jumlah pendaftaran UP bukan jumlah peserta unik atau hasil uji. Rincian parameter yang relasinya belum tervalidasi tidak digabungkan." },
  { section: "services", slug: "operations", label: "Operasional layanan", charts: [service("requests", "Jenis Layanan", "Jenis permohonan layanan"), service("requests", "Bidang", "Permohonan layanan per lab"), service("requests", "Status Analitik", "Status seluruh permohonan"), service("requests", "Status Analitik", "Status permohonan kalibrasi", { kind: "kalibrasi" }), service("requests", "Bidang", "Permohonan kalibrasi per lab", { kind: "kalibrasi" }), ...massaOperationCharts, ...["pelaksana", "penyelia", "billing"].flatMap((kind, index) => [activity(kind, ["Pelaksana", "Penyelia", "Catatan tagihan"][index]), activity(kind, ["Pelaksana", "Penyelia", "Catatan tagihan"][index] + " · ekspor sumber", false)])] },
  { section: "services", slug: "rejections", label: "Penolakan & pembatalan", charts: [requestOutcomeOption] },
  { section: "cooperation", slug: "international-representation", label: "Representasi internasional", charts: [] },
  { section: "cooperation", slug: "national-cooperation", label: "Kerja sama nasional", charts: [] },
  { section: "cooperation", slug: "international-cooperation", label: "Kerja sama internasional", charts: [] },
  { section: "financial", slug: "performance", label: "Perjanjian Kinerja & IKU", charts: [mrb("iku", "Capaian IKU terhadap target", "bullet", false)], note: "Target dan realisasi mengikuti enam indikator pada Renstra & IKU. Pemetaan lima IKU PK yang diminta Pak Ian masih perlu konfirmasi; nilai yang belum diisi tetap kosong." },
  { section: "financial", slug: "budget", label: "Anggaran", periodYears: ["2026", "2025", "2024", "2023", "2022"], charts: [mrb("budget", "Anggaran PNBP MRB · pagu dan penggunaan", "grouped-column", false), { id:"budget-ro", title:"Serapan dan output per RO", source:{view:"budget-outputs",chartType:"bar"},group:"Rincian Output",years:true,overview:false }], note: "Pagu dan penggunaan pada rekap PNBP adalah anggaran bersumber PNBP. Angka ini belum mewakili seluruh anggaran direktorat." },
  { section: "financial", slug: "pnbp", label: "PNBP", periodYears: ["2026", "2025", "2024", "2023", "2022", "2021", "2020"], charts: [mrb("pnbp-quarterly", "PNBP MRB per triwulan", "grouped-column", false), mrb("pnbp-monthly", "PNBP MRB per bulan", "line", false), mrb("pnbp", "PNBP dilaporkan · target dan capaian", "grouped-column", false)], note: "Rekap ini mencakup Direktorat MRB. Capaian bulanan menjumlahkan Massa, Panjang, Akustik dan Vibrasi, Radiasi Pengion, serta Biologi. Tagihan SPARTA belum otomatis menjadi penerimaan kas." },
  { section: "financial", slug: "grant", label: "Hibah", charts: [], pending: "Data hibah MRB belum tersedia dalam sumber yang diimpor." },
  { section: "financial", slug: "maintenance", label: "Pemeliharaan", periodYears: ["2026", "2025"], charts: [mrb("maintenance", "Status pemeliharaan sarana dan prasarana", "stacked-column", false), mrb("maintenance-estimates", "Estimasi biaya pemeliharaan", "bar", false)] },
].map(page => ({ ...page, ...(page.section === "services" && page.slug === "customers" ? { charts: [customerOrders, ...page.charts] } : {}), note: pageDataNotes[page.slug] ?? page.note }));

export const navigationGroups = [
  { label: "Ilmiah", section: "scientific", icon: "science" },
  { label: "Sistem mutu", section: "qms", icon: "qms" },
  { label: "Layanan", section: "services", icon: "service" },
  { label: "Kerja sama", section: "cooperation", icon: "cooperation" },
  { label: "Keuangan", section: "financial", icon: "financial" },
] as const;
export const analysisPath = (page: AnalysisPage) => "/" + page.section + "/" + page.slug;
export const findAnalysisPage = (section: string, slug: string) => analysisPages.find(page => page.section === section && page.slug === slug);
export function analysisRoutePage(pages: AnalysisPage[], section: string, slug: string) {
  return pages.find(page => page.section === section && page.slug === slug)
    ?? (section === "services" && slug === "certificates" ? pages.find(page => page.section === section && page.slug === "certificate-issued") : undefined);
}

export function analysisYears(chart: AnalysisOption) {
  if (chart.source.view === "mrb" && ["maintenance", "maintenance-estimates"].includes(String(chart.source.metric))) return ["2026", "2025"];
  if (chart.source.view === "mrb" && chart.source.metric === "budget") return ["2026", "2025", "2024", "2023", "2022"];
  if (["history-month-issued", "history-labs-issued", "history-year-issued"].includes(chart.id)) return ["2026", "2025", "2024", "2023", "2022", "2021", "2020"];
  const minimum = chart.source.view === "survey" || chart.source.view === "recap" ? 2021 : chart.source.view === "mrb" ? 2020 : 2017;
  return Array.from({ length: 2026 - minimum + 1 }, (_, index) => String(2026 - index));
}

export function analysisSource(chart: AnalysisOption, lab = "", year = "0", snapshot = String(chart.source.snapshot ?? "july")) {
  const revisions = lab === "massa" && chart.source.view === "validated" && chart.source.kind === "revisi";
  return { directorate: "mrb", ...chart.source, ...(chart.labs && lab ? { field: lab } : {}), ...(chart.years || revisions ? { year } : {}), ...(chart.source.view === "recap" ? { snapshot } : {}) };
}

export const serviceCertificateMetric = "service-certificates";
export const serviceRevisionMetric = "service-revisions";
export function isCertificatePage(page: AnalysisPage) {
  return page.section === "services" && ["certificate-issued", "certificates"].includes(page.slug);
}

export function certificateAnalysisSource(page: AnalysisPage, source: Record<string, string | number>): Record<string, string | number> {
  if (page.section === "services" && page.slug === "customers" && source.field === "massa" && source.customerArchive !== "1") {
    const { view, metric } = source;
    const base = { ...source };
    for (const key of ["view", "metric", "chartId", "snapshot", "dimension"]) delete base[key];
    // Old named links remain valid; every current Massa card uses the same
    // canonical customers and authorization dates. Archived detail is explicit.
    if (view === "history" || view === "sparta") return { ...base, view: "services", metric: "customer-certificates", ...(view === "sparta" ? { group: "Nama Pemilik", chartType: "bar" } : {}) };
    if (view === "recap") return { ...base, view: "services", metric: "customer-" + (metric === "customers" ? "billing" : metric), ...(metric === "frequency" ? { chartType: "pie" } : {}) };
    if (view === "services" && metric === "locations") return { ...source, metric: "customer-locations" };
  }
  if (isCertificatePage(page) && source.field === "massa" && source.view === "history") {
    return { ...source, metric: serviceCertificateMetric };
  }
  if (page.section === "services" && page.slug === "certificate-accuracy" && source.field === "massa" && source.view === "validated" && source.kind === "revisi") {
    return { ...source, metric: serviceRevisionMetric };
  }
  return source;
}

export function analysisChartTitle(page: AnalysisPage, chart: AnalysisOption, lab: string, archive = false) {
  return page.slug === "customers" && lab === "massa" && !archive && chart.id === "sparta-customers"
    ? "Pelanggan dengan sertifikat terbanyak" : chart.title;
}

export function analysisDetailPath(page: AnalysisPage, chart: AnalysisOption, lab = "", year = "", form = String(chart.source.form ?? "")) {
  const query = new URLSearchParams({ chart: chart.id });
  if (chart.source.directorate !== undefined) query.set("directorate", String(chart.source.directorate));
  if (page.slug === "satisfaction-score" && ["p19", "p10", "p9"].includes(form)) query.set("form", form);
  const field = chart.fixedLab ?? lab;
  if (chart.years && /^(0|20\d{2})$/.test(year)) query.set("year", year);
  if (field && (mrbLaboratories.some(item => item.field === field) || ["pr", "kelistrikan", "waktu&frekuensi", "suhu", "metkim"].includes(field))) query.set("lab", field);
  return analysisPath(page) + "?" + query;
}

// IDs are stored in account preferences. Keep them independent of display
// copy, filters and reporting year, including when two groups share a title.
function analysisGroup(page: AnalysisPage, chart: AnalysisOption): [string, string] {
  const { view, metric, directorate, direction } = chart.source;
  switch (page.slug) {
    case "human-resources":
      return metric === "training" ? ["training", "Pengembangan kompetensi"] : ["staff", "Komposisi SDM"];
    case "certificate-issued":
      if (view === "mrb") return ["report", "Rekap pelaporan MRB"];
      if (view === "history") return ["history", "Riwayat sertifikat"];
      if (view === "sparta") return ["sparta", "Sertifikat SPARTA · 2026"];
      return ["service", "Sertifikat layanan Massa"];
    case "pnbp": {
      const unit = directorate === "tk" ? "tk" : directorate === "" ? "snsu" : "mrb";
      return view === "mrb" ? ["report-" + unit, "PNBP pelaporan " + unit.toUpperCase()] : ["bills", "Tagihan layanan · Massa"];
    }
    case "customers":
      if (view === "services") return ["locations", "Sebaran pelanggan"];
      if (view === "sparta" || view === "history") return ["customers", "Pelanggan layanan"];
      return metric === "government" ? ["government", "Instansi pemerintah dan PTN"] : ["bills", "Layanan dan tagihan pelanggan"];
    case "operations":
      if (metric === "operations") return ["stages", "Tahapan layanan bertanggal"];
      if (view === "services") return metric === "materials" ? ["materials", "Pesanan bahan acuan"] : ["requests", "Permohonan layanan"];
      if (view === "mrq") return ["delivery", "Pelaksanaan layanan Massa"];
      return view === "validated" ? ["dated", "Kegiatan layanan bertanggal"] : ["export", "Catatan ekspor kegiatan"];
    case "turnaround-time":
      if (view === "deadlines") return direction === "postponed" ? ["postponed", "Target selesai yang dimundurkan"] : ["changes", "Seluruh perubahan target selesai"];
      return view === "delays" ? ["late", "Alat yang melewati target terakhir"] : ["duration", "Durasi dan target pada ekspor sertifikat 2026"];
    case "certificate-accuracy":
      return view === "validated" ? ["dated", "Aktivitas revisi bertanggal"] : ["export", "Catatan revisi ekspor"];
    case "satisfaction-score":
      return metric === "responses" ? ["responses", "Isian survei SPARTA"] : ["feedback", "Masukan pelanggan"];
  }
  if (page.labEntry) {
    if (view === "history" || view === "sparta" && chart.id !== "sparta-customers") return ["certificates", "Sertifikat dan penyelesaian layanan"];
    if (view === "recap") return ["bills", "Nilai tagihan sertifikat"];
    if (view === "sparta" || metric === "locations") return ["customers", "Pelanggan dan lokasi layanan"];
    return ["requests", "Permohonan dan pelaksanaan layanan"];
  }
  return ["main", page.label];
}

export function analysisGroups(page: AnalysisPage, lab = "") {
  const groups = new Map<string, { id: string; label: string; charts: AnalysisOption[] }>();
  for (const chart of page.charts) {
    const massaOperations = page.slug === "operations" && lab === "massa";
    if (massaOperations && chart.source.view !== "services") continue;
    const massaCustomers = page.slug === "customers" && lab === "massa" && ["customer-orders", "customer-province-map"].includes(chart.id);
    if (chart.overview === false && !(massaOperations && chart.source.metric === "operations") && !massaCustomers) continue;
    if (lab && chart.combinedOnly) continue;
    if (lab && chart.fixedLab && chart.fixedLab !== lab) continue;
    const [id, label] = analysisGroup(page, chart);
    if (!groups.has(id)) groups.set(id, { id, label, charts: [] });
    groups.get(id)!.charts.push(chart);
  }
  return [...groups.values()];
}

const recap2026Charts: Record<string, readonly string[]> = {
  "new-development": ["mrb-development", "mrb-development-lab"],
  recalibration: ["mrb-recalibration", "mrb-recalibration-lab"],
  "scientific-paper": ["mrb-papers", "mrb-papers-status"],
  sni: ["mrb-sni"],
  "human-resources": ["mrb-training"],
  laboratories: ["services-requests-Jenis Layanan-count-", "services-requests-Status Analitik-count-"],
  "turnaround-time": ["postponed-Bidang", "postponed-Alasan", "postponed-Pelaksana tercatat pada alat"],
  "backlog-rate": ["services-queue-Bidang-count-", "services-queue-Kelompok Umur-count-"],
  "satisfaction-score": ["survey-scores-p19"],
  customers: ["recap-frequency-count", "recap-contribution-amount"],
  pt: ["services-up-Tahun Sumber-count-", "services-requests-Alat / Skema-count-uji_profisiensi"],
  operations: ["services-requests-Bidang-count-", "services-requests-Status Analitik-count-kalibrasi"],
  performance: ["mrb-iku"],
  budget: ["mrb-budget"],
  maintenance: ["mrb-maintenance"],
};

// SPARTA exports and validated activities already use a fixed 2026 cohort.
// Move those cards into the recap rather than rendering a second copy.
function fixed2026Chart(chart: AnalysisOption) {
  return ["sparta", "validated"].includes(String(chart.source.view)) || chart.source.view === "mrb" && ["cmc-count", "maintenance-estimates"].includes(String(chart.source.metric));
}

export function analysisOverviewGroups(page: AnalysisPage, lab = "", year = "2026", form = "p19") {
  if (page.slug === "certificate-accuracy" && lab === "massa") return [{ id: "revisions", label: "Riwayat revisi", year, charts: analysisGroups(page, lab).flatMap(group => group.charts) }];
  if (page.slug === "certificate-issued") return [
    { id: "certificates", label: "Sertifikat dalam database", year, charts: page.charts.filter(chart => chart.overview !== false && chart.group !== "Tahun") },
    { id: "annual", label: "Perbandingan tahunan", year: "0", charts: page.charts.filter(chart => chart.overview !== false && chart.group === "Tahun") },
  ];
  if (page.periodYears) return [{ id: "main", label: page.label, year, charts: page.charts.filter(chart => chart.overview !== false) }];
  if (page.slug === "satisfaction-score") return [{ id: "scores", label: "Penilaian tiap pertanyaan", year, charts: page.charts.filter(chart => chart.source.metric === "scores" && chart.source.form === form) }];
  if (page.slug === "turnaround-time") return [{ id: "postponed", label: "Pengunduran target selesai", year, charts: page.charts.filter(chart => chart.overview !== false) }];
  const groups = analysisGroups(page, lab);
  const visible = groups.flatMap(group => group.charts);
  const currentIds = page.charts[0]?.source.directorate === undefined
    ? recap2026Charts[page.slug] ?? []
    : visible.filter(chart => chart.years).slice(0, 2).map(chart => chart.id);
  const current = visible.filter(chart => fixed2026Chart(chart) || currentIds.includes(chart.id));
  if (page.slug === "satisfaction-score") current.sort((a, b) => page.charts.indexOf(a) - page.charts.indexOf(b));
  const history = groups.map(group => ({ ...group, year: "0", charts: group.charts.filter(chart => !fixed2026Chart(chart) && !chart.currentOnly) })).filter(group => group.charts.length);
  return [...(current.length ? [{ id: "current", label: "Rekap 2026", year: "2026", charts: current }] : []), ...history];
}

export function dashboardDestination(source: Record<string, string | number>, group?: string): string | undefined {
  const catalogue = [...analysisPages.filter(page => !page.labEntry), ...analysisPages.filter(page => page.labEntry)].flatMap(page => page.charts.map(chart => ({ page, chart })));
  const candidates = [...catalogue.filter(({ chart }) => chart.overview !== false), ...catalogue.filter(({ page, chart }) => chart.overview === false && page.labEntry), ...catalogue.filter(({ page, chart }) => chart.overview === false && !page.labEntry)];
  const found = candidates.find(({ chart }) => {
    if (chart.source.view !== source.view) return false;
    if (source.chartId) return chart.source.chartId === source.chartId;
    if (source.view === "mrb") return chart.source.metric === source.metric && chart.group === "Kategori";
    if (source.view === "activities" || source.view === "validated") return chart.source.kind === source.kind;
    return chart.source.metric === source.metric && chart.group === group && (chart.source.value ?? "count") === (source.value ?? "count") && (chart.source.kind ?? "") === (source.kind ?? "") && (chart.source.phase ?? "") === (source.phase ?? "") && (chart.source.direction ?? "") === (source.direction ?? "") && (chart.source.form ?? "") === (source.form ?? "") && (chart.source.timing ?? "") === (source.timing ?? "");
  });
  if (!found) return undefined;
  const query = new URLSearchParams({ chart: found.chart.id });
  const field = found.chart.fixedLab ?? String(source.field ?? "");
  if (mrbLaboratories.some(lab => lab.field === field)) query.set("lab", field);
  if (source.snapshot === "july" || source.snapshot === "latest") query.set("snapshot", source.snapshot);
  // Year, point values, table filters and bounds stay inside the detail table.
  return analysisPath(found.page) + "?" + query.toString();
}

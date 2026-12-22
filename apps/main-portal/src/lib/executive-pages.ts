import { isManualUpLab } from "./manual-up.ts";
import { analysisPages, mrbLaboratories, quarterlyCertificates, customerComposition, requestOutcomeOption, type AnalysisOption, type AnalysisPage, navigationGroups } from "./analysis-pages.ts";

export type PortalProfile = "mrb" | "tk" | "deputy" | "lab" | "service" | "cooperation" | "admin" | "akip" | "up";
export type Directorate = "" | "mrb" | "tk";
export const tkLaboratories = [
  { field: "pr", label: "Fotometri dan Radiometri" },
  { field: "kelistrikan", label: "Kelistrikan" },
  { field: "waktu&frekuensi", label: "Waktu dan Frekuensi" },
  { field: "suhu", label: "Suhu" },
  { field: "metkim", label: "Kimia" },
];
export const scopeLabel = (scope: Directorate) => scope === "mrb" ? "SNSU MRB" : scope === "tk" ? "SNSU TK" : "SNSU · MRB dan TK";
export const profileLabel = (profile: PortalProfile) => profile === "up" ? "PIC UP laboratorium" : profile === "akip" ? "Tim AKIP SNSU" : profile === "admin" ? "Admin Data" : profile === "cooperation" ? "Tim Kerja Sama SNSU" : profile === "service" ? "Tim Layanan MRB" : profile === "lab" ? "PIC laboratorium" : profile === "deputy" ? "Deputi SNSU" : profile === "tk" ? "SNSU TK" : "SNSU MRB";
export function laboratoriesFor(scope: Directorate) {
  return scope === "mrb" ? mrbLaboratories : scope === "tk" ? tkLaboratories : [...mrbLaboratories, ...tkLaboratories];
}
const service = (metric: string, group: string, title: string, extra: Record<string, string | number> = {}): AnalysisOption => ({ id: ["executive", metric, group, extra.value ?? "count", extra.kind ?? ""].join("-"), title, source: { view: "services", metric, year: 2026, ...extra }, group, labs: true, years: true });
const history = (group: string, title: string): AnalysisOption => ({ id: "executive-history-" + group, title, source: { view: "history", year: 0 }, group, labs: true, years: true });
const recap = (metric: string, group: string, title: string, amount = false): AnalysisOption => ({ id: ["executive-recap", metric, group, amount].join("-"), title, source: { view: "recap", metric, year: 2026, snapshot: "july", value: amount ? "amount" : "count" }, group, labs: true, years: true });
const sharedLaboratoryCharts = analysisPages.find(page => page.labEntry)!.charts.filter(chart => !["mrb", "mrq"].includes(String(chart.source.view)) && chart.overview !== false);
const sharedCertificateCharts = analysisPages.find(page => page.slug === "turnaround-time")!.charts.filter(chart => !["mrb", "deadlines", "delays"].includes(String(chart.source.view)) && !["service-stages", "service-standards", "service-timing"].includes(String(chart.source.metric))).map(chart => ({ ...chart, overview: true }));
const executivePages: AnalysisPage[] = [
  { ...analysisPages.find(page => page.slug === "turnaround-time")!, charts: analysisPages.find(page => page.slug === "turnaround-time")!.charts.filter(chart => ["service-stages", "service-timing"].includes(String(chart.source.metric)) || ["deadlines", "delays"].includes(String(chart.source.view))) },
  { section: "overview", slug: "directorates", label: "Perbandingan direktorat", charts: [history("Direktorat", "Sertifikat menurut direktorat"), history("Tahun", "Sertifikat menurut tahun"), service("requests", "Direktorat", "Permohonan menurut direktorat"), service("requests", "Jenis Layanan", "Jenis permohonan SNSU")], note: "Sertifikat dihitung menurut tanggal pengesahan; permohonan menurut tanggal daftar atau tahun sumber. Ini dua kohort berbeda. Baris tanpa direktorat tetap terlihat pada cakupan seluruh SNSU." },
  { section: "services", slug: "certificates", label: "Sertifikat & penyelesaian", charts: [quarterlyCertificates, history("Tahun", "Riwayat sertifikat"), history("Bidang", "Sertifikat menurut laboratorium"), history("Jenis Pelanggan", "Jenis pelanggan sertifikat"), ...sharedCertificateCharts], note: "Riwayat memakai publikasi sertifikat; rincian durasi dan target mengikuti tanggal yang tersedia pada SPARTA. 2026 masih periode berjalan, dan target sumber belum menjadi target resmi PK." },
  { section: "services", slug: "laboratories", label: "Laboratorium", charts: sharedLaboratoryCharts, labEntry: true, note: "Setiap laboratorium memakai indikator dan definisi yang sama. Sumber yang kosong ditampilkan apa adanya. Kelompok data publikasi dan snapshot Juli dipisahkan." },
  { section: "services", slug: "operations", label: "Permohonan & antrean", charts: [service("requests", "Jenis Layanan", "Jenis permohonan"), service("requests", "Bidang", "Permohonan per laboratorium"), service("requests", "Status Analitik", "Status permohonan"), service("queue", "Bidang", "Antrean kalibrasi per laboratorium"), service("queue", "Kelompok Umur", "Umur permohonan dalam antrean")], note: "Antrean memakai status diproses pada snapshot dan acuan tanggal terakhir yang teramati, bukan backlog real-time atau backlog rate resmi." },
  { section: "services", slug: "rejections", label: "Penolakan & pembatalan", charts: [requestOutcomeOption] },
  { section: "services", slug: "proficiency-materials", label: "Uji profisiensi & bahan acuan", charts: [service("up", "Tahun Sumber", "Pendaftaran uji profisiensi", { year: 0 }), service("requests", "Alat / Skema", "Bahan uji yang didaftarkan untuk UP", { kind: "uji_profisiensi" }), service("materials", "Produk BA", "Produk pada pesanan bahan acuan"), service("materials", "Produk BA", "Subtotal pesanan bahan acuan", { value: "amount" })], note: "Pendaftaran UP bukan peserta unik atau hasil uji. Produk bahan acuan hanya memakai rincian yang relasinya tervalidasi; data belum terhubung tidak diasumsikan nol." },
  { section: "customers", slug: "portfolio", label: "Pelanggan & instansi", periodYears: ["2026", "2025", "2024", "2023", "2022", "2021", "2020"], charts: [customerComposition, recap("frequency", "Kelompok Pelanggan", "Frekuensi layanan pelanggan"), recap("government", "Instansi", "Layanan instansi pemerintah dan PTN"), service("locations", "Provinsi", "Provinsi pelanggan · 10 terbesar")], note: "Rekap pelanggan memakai eksternal (E), tahun nomor sertifikat, dan snapshot yang dipilih. Nama unit kerja tidak disatukan tanpa bukti." },
  { section: "customers", slug: "contribution", label: "Kontribusi tagihan", charts: [recap("contribution", "Kelompok Pelanggan", "Kelompok kontribusi pelanggan"), recap("contribution", "Kelompok Pelanggan", "Tagihan menurut kelompok pelanggan", true), recap("price", "Rentang Tagihan", "Tagihan menurut rentang sertifikat", true), recap("customers", "Nama Pemilik", "Pelanggan dengan tagihan terbesar", true)], note: "Nilai ini adalah tagihan sertifikat pada sumber, bukan penerimaan PNBP yang telah direkonsiliasi." },
  { section: "reports", slug: "coverage", label: "Rekap & cakupan data", charts: [], note: "Format laporan mengikuti template Pak Kris. Rekap5/6 tidak tersedia pada berkas sumber; tambahan data diberi nama jelas dan tidak menebak isi lembar yang hilang." },
];
const manualUPPage: AnalysisPage = { section: "services", slug: "manual-up", label: "UP Kimia & Biologi · input manual", charts: [] };

function withDirectorate(page: AnalysisPage, scope: Directorate): AnalysisPage {
  const pnbp = page.slug === "pnbp";
  const directorate = scope === "tk" ? "TK" : scope === "mrb" ? "MRB" : "SNSU";
  return {
    ...page,
    ...(pnbp ? { note: "PNBP pelaporan mengikuti direktorat dan sel sumber yang dipilih. Cakupan waktu TK belum dikonfirmasi; nilai kosong dan nol dibedakan." } : {}),
    charts: page.charts.map(chart => ({
      ...chart,
      ...(pnbp ? { title: chart.title.replace("PNBP MRB", "PNBP " + directorate) } : {}),
      source: { ...chart.source, directorate: scope },
    })),
  };
}

export function pagesForProfile(profile: PortalProfile, scope: Directorate = profile === "tk" ? "tk" : profile === "mrb" ? "mrb" : ""): AnalysisPage[] {
  if (profile === "admin") return [];
  if (profile === "up") return [manualUPPage];
  const akip: AnalysisPage[] = [
    { section: "akip", slug: "overview", label: "Ringkasan AKIP", charts: [] },
    { section: "akip", slug: "indicators", label: profile === "akip" ? "Indikator & Review" : "Indikator Kinerja", charts: [] },
    { section: "akip", slug: "ro", label: "Rencana & Realisasi", charts: [] },
    { section: "akip", slug: "evidence", label: "Data Dukung", charts: [] },
  ];
  if (profile === "akip") return [...akip, { section: "akip", slug: "documents", label: "Berkas AKIP", charts: [] }, { section: "akip", slug: "imports", label: "Impor Excel", charts: [] }, manualUPPage];
  const customerCMC: AnalysisPage = { section: "customers", slug: "cmc-coverage", label: "Cakupan pelanggan & CMC", charts: [], labFilter: true, periodYears: ["2026", "2025", "2024", "2023", "2022", "2021", "2020"] };
  const sistuPages: AnalysisPage[] = [
    { section: "sistu", slug: "overview", label: "Ringkasan Sistu", charts: [] },
    { section: "sistu", slug: "personnel", label: "Personel", charts: [] },
    { section: "sistu", slug: "equipment", label: "Peralatan", charts: [] },
    { section: "sistu", slug: "recalibration", label: "Rekalibrasi", charts: [] },
    { section: "sistu", slug: "maintenance", label: "Pemeliharaan", charts: [] },
    { section: "sistu", slug: "insitu", label: "Alat keluar & kembali", charts: [] },
    { section: "sistu", slug: "environment", label: "Lingkungan", charts: [] },
    { section: "sistu", slug: "capabilities", label: "Kapabilitas & Metode", charts: [] },
    { section: "sistu", slug: "quality", label: "Tindakan Mutu", charts: [] },
    { section: "sistu", slug: "documents", label: "Dokumen", charts: [] },
  ];
  const followup: AnalysisPage = { section: "services", slug: "feedback-followup", label: "Tindak lanjut masukan", charts: [] };
  if (profile === "service") return [followup];
  if (profile === "cooperation") return [{ section: "cooperation", slug: "manage", label: "Register kerja sama", charts: [] }];
  if (profile === "lab") return [...sistuPages, { section: "scientific", slug: "cmc", label: "Pengajuan CMC", charts: [] }, customerCMC, followup, manualUPPage];
  const sistuSummary: AnalysisPage = { section: "sistu", slug: "overview", label: "Rekap Sistu laboratorium", charts: [] };
  if (profile === "mrb") return [...analysisPages, customerCMC, sistuSummary, ...akip, followup, manualUPPage];
  return [
    ...executivePages,
    ...(profile === "tk" ? [{ section: "qms", slug: "human-resources", label: "Human Resources", charts: [], pending: "Data SDM TK belum tersedia." }] : []),
    ...analysisPages.filter(page => page.section === "financial" && page.slug === "pnbp"),
    customerCMC,
    ...analysisPages.filter(page => page.section === "cooperation"),
    sistuSummary,
    ...akip,
    followup,
    manualUPPage,
  ].filter(page => profile === "deputy" || page.section !== "overview").map(page => withDirectorate(page, scope));
}

// Menu visibility is independent of access to previously authorized bookmarks.
export function visiblePagesForProfile(profile: PortalProfile, scope?: Directorate): AnalysisPage[] {
  const pages = pagesForProfile(profile, scope);
  return profile === "mrb" || profile === "tk"
    ? pages.filter(page => page.section !== "sistu" && page.slug !== "manual-up")
    : pages;
}

type NavigationGroup = { label: string; section: string; icon: "science" | "qms" | "service" | "cooperation" | "financial" | "reports"; href?: string };
export function navigationForProfile(profile: PortalProfile, laboratories: readonly { code: string }[] = []): readonly NavigationGroup[] {
  const akip: NavigationGroup = { label: "AKIP", section: "akip", icon: "financial" };
  const manualUP: NavigationGroup = { label: "UP Kimia & Biologi", section: "services", icon: "service", href: "/services/manual-up" };
  if (profile === "up") return [manualUP];
  if (profile === "akip") return [akip, manualUP];
  if (profile === "admin") return [
    { label: "Ringkasan", section: "admin-overview", icon: "financial", href: "/admin-data" },
    { label: "Pembaruan Data", section: "admin-imports", icon: "reports", href: "/admin-data/imports" },
    { label: "Masalah & Log", section: "admin-issues", icon: "service", href: "/admin-data/issues" },
    { label: "Sistem", section: "admin-system", icon: "qms", href: "/admin-data/system" },
  ];
  const followup: NavigationGroup = { label: "Tindak lanjut masukan", section: "services", icon: "service", href: "/services/feedback-followup" };
  const sistu: NavigationGroup = { label: "Rekap Sistu lab", section: "sistu", icon: "qms", href: "/sistu/overview" };
  if (profile === "service") return [followup];
  if (profile === "cooperation") return [{ label: "Register kerja sama", section: "cooperation", icon: "cooperation", href: "/cooperation/manage" }];
  if (profile === "lab") return [{ ...sistu, label: "Sistu laboratorium", href: undefined }, followup, ...(laboratories.some(isManualUpLab) ? [manualUP] : [])];
  if (profile === "mrb") return [...navigationGroups, akip, { label: "Pelaporan", section: "reports", icon: "reports", href: "/reports/" }];
  return [
    ...(profile === "deputy" ? [{ label: "Ringkasan SNSU", section: "overview", icon: "financial" as const }] : []),
    ...(profile === "tk" ? [{ label: "Sistem mutu", section: "qms", icon: "qms" as const }] : []),
    { label: "Layanan", section: "services", icon: "service" as const },
    { label: "Pelanggan", section: "customers", icon: "cooperation" as const },
    { label: "Kerja sama", section: "cooperation", icon: "cooperation" as const },
    { label: "Keuangan", section: "financial", icon: "financial" as const },
    ...(profile === "deputy" ? [sistu] : []),
    akip,
    { label: "Pelaporan", section: "reports", icon: "reports" as const, href: "/reports/" },
  ];
}

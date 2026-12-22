import { isManualUpLab } from "./manual-up.ts";
import { sistuScopeHref } from "./sistu-subscopes.ts";

export const labNavigation = [
  { title: "Peralatan", links: [
    { path: "equipment", label: "Inventaris alat", description: "Cari nomor seri, catat kalibrasi atau cetak label.", terms: "sn lokasi kondisi sertifikat riwayat alat ukur tambah aset" },
    { path: "recalibration", label: "Rekalibrasi", description: "Periksa rencana, biaya dan jadwal kalibrasi ulang.", terms: "rekal kalibrasi ulang pengiriman penawaran penyedia nmi" },
    { path: "insitu", label: "Alat keluar & kembali", description: "Catat alat yang dibawa dan periksa pengembaliannya.", terms: "insitu in situ pinjam peminjaman pengembalian berita acara lapangan" },
    { path: "maintenance", label: "Pemeliharaan", description: "Catat perawatan dan perbaikan peralatan.", terms: "maintenance servis kerusakan rusak" },
  ] },
  { title: "Rekaman lab", links: [
    { path: "documents", label: "Dokumen & bukti", description: "Cari formulir atau tautkan versi berkas.", terms: "file folder drive unggah sertifikat dokumen bukti" },
    { path: "environment", label: "Pengamatan ruangan", description: "Catat suhu, kelembapan dan hasil ukur ruangan.", terms: "temperatur kelembaban kondisi lingkungan sensor tekanan rh" },
    { path: "personnel", label: "Personel", description: "Periksa profil, pelatihan dan bukti kompetensi.", terms: "anggota staf pegawai sdm personal pelaksana" },
  ] },
  { title: "Mutu & pelaporan", links: [
    { path: "quality", label: "Tindakan mutu", description: "Catat temuan, perbaikan atau tindak lanjut.", terms: "koreksi ketidaksesuaian peningkatan audit" },
    { path: "capabilities", label: "Metode & kapabilitas", description: "Periksa metode, jaminan mutu, lingkup KAN dan CMC.", terms: "kemampuan pengukuran prosedur akreditasi penjaminan" },
    { path: "overview", label: "Rekap lab", description: "Lihat ringkasan layanan dan kelengkapan rekaman.", terms: "laporan rekapitulasi sublingkup grafik" },
  ] },
] as const;

// These destinations have their own workspaces. Keep them discoverable
// without duplicating the service links in the Sistu sidebar section.
const labServices = [
  { path: "feedback", href: "/services/feedback-followup", label: "Tindak lanjut masukan", description: "Tinjau masukan pelanggan dan catat tindak lanjut.", terms: "keluhan komplain feedback survei layanan" },
  { path: "customer-coverage", href: "/customers/cmc-coverage", label: "Cakupan pelanggan & CMC", description: "Periksa kecocokan permohonan layanan dengan CMC.", terms: "permintaan kandidat cakupan pelanggan" },
  { path: "manual-up", href: "/services/manual-up", label: "UP manual", description: "Catat uji profisiensi dan lihat ringkasan lab.", terms: "uji profisiensi skema up" },
] as const;

export type LabDestination = typeof labNavigation[number]["links"][number] | typeof labServices[number];
export const labDestinations = labNavigation.flatMap<LabDestination>(group => group.links);

export function labServiceHref(href: string, lab?: { id: string; code: string }) {
  const service = labServices.find(item => item.href === href);
  if (!lab || !service || (service.path === "manual-up" && !isManualUpLab(lab))) return href;
  return href + "?" + new URLSearchParams({ lab: lab.id });
}

export function findLabTasks(value: string, code = "") {
  const words = value.toLowerCase().split(/[^a-z0-9]+/).filter(Boolean);
  if (value.trim() && !words.length) return [];
  const services = labServices.filter(item => item.path !== "manual-up" || isManualUpLab({ code }));
  return [...labDestinations, ...services].filter(({ label, description, terms }) => {
    const index = [label, description, terms].join(" ").toLowerCase();
    return words.every(word => word === "up" ? index.split(/[^a-z0-9]+/).includes(word) : index.includes(word));
  });
}

export function labTaskHref(path: LabDestination["path"], params: Pick<URLSearchParams, "get">, lab: string) {
  const service = labServices.find(item => item.path === path);
  if (service) return service.href + "?" + new URLSearchParams({ lab });
  return sistuScopeHref(path, params, path === "overview"
    ? { lab, view: "recap" }
    : { lab, year: "", subscope: "", measurement: "" });
}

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

export type LabDestination = typeof labNavigation[number]["links"][number];
const destinations: readonly LabDestination[] = labNavigation.flatMap(group => group.links as readonly LabDestination[]);

export function findLabTasks(value: string) {
  const words = value.toLowerCase().split(/[^a-z0-9]+/).filter(Boolean);
  if (value.trim() && !words.length) return [];
  return destinations.filter(({ label, description, terms }) => {
    const index = [label, description, terms].join(" ").toLowerCase();
    return words.every(word => index.includes(word));
  });
}

export function labTaskHref(path: LabDestination["path"], params: Pick<URLSearchParams, "get">, lab: string) {
  return sistuScopeHref(path, params, path === "overview"
    ? { lab, view: "recap" }
    : { lab, year: "", subscope: "", measurement: "" });
}

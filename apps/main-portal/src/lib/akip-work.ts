import type { AkipData } from "./akip";

export type AkipWorkField = { key: string; label: string; multiline?: boolean; aliases?: string[]; group?: string };
type WorkForm = { title: string; description: string; fields: AkipWorkField[]; amounts?: boolean };
const field = (key: string, label: string, multiline = false, aliases: string[] = []): AkipWorkField => ({ key, label, multiline, aliases });
const owner = field("owner", "Penanggung jawab / PIC", false, ["PiC", "Penanggung Jawab"]);
const followup = field("followup", "Tindak lanjut", true, ["KETERANGAN/STATUS/TINDAK LANJUT"]);
const quarters: AkipWorkField[] = [1,2,3,4].map(index=>({...field("quarter"+index,"Perkembangan TW "+index,true,["TW"+index,"Status TW"+index]),group:"quarters"}));

// Native work is separate from the original imported cells/formulas. These
// fields describe the source registers; no new scoring/approval rule is implied.
export const akipWorkForms: Record<string, WorkForm> = {
  RO_ACTIVITY: { title: "Kegiatan RO", description: "Catat keluaran kegiatan dan kemajuannya pada periode ini.", amounts: true, fields: [owner, field("relatedIndicator", "IKU terkait"), followup] },
  RO_FINANCE: { title: "Realisasi keuangan RO", description: "Isi rencana dan realisasi dalam satuan yang sama.", amounts: true, fields: [field("budgetBasis", "Dasar anggaran / dokumen realisasi", true), owner] },
  EVENT: { title: "Kegiatan", description: "Simpan pelaksanaan, penanggung jawab dan tindak lanjut kegiatan.", fields: [owner, field("participants", "Peserta", true, ["PESERTA"]), field("organizer", "Penyelenggara"), field("location", "Tempat", false, ["TEMPAT"]), field("time", "Waktu pelaksanaan", false, ["Waktu"]), followup] },
  NARASUMBER: { title: "Narasumber dan penugasan", description: "Satu catatan untuk satu personel dan perannya pada kegiatan.", fields: [field("person", "Nama personel", false, ["Nama"]), field("role", "Peran dalam kegiatan", false, ["Kegiatan (role)"]), field("organizer", "Penyelenggara", false, ["Penyelenggara"]), field("location", "Tempat"), followup] },
  PUBLICATION: { title: "Karya tulis ilmiah", description: "Perbarui naskah dan status publikasinya; lampirkan naskah atau bukti penerbitan.", fields: [field("publicationType", "Jenis publikasi", false, ["Jenis Publikasi"]), field("authors", "Tim penulis", true, ["Tim Penulis"]), field("publisher", "Jurnal / prosiding / penerbit"), field("publicationReference", "DOI / nomor / rujukan publikasi"), followup] },
  RISK: { title: "Penanganan risiko", description: "Catat penanganan dan level yang dinyatakan pada dokumen risiko.", fields: [field("riskPriority", "Prioritas risiko pada sumber"), field("riskOption", "Opsi penanganan"), field("actionPlan", "Rencana aksi", true), field("classification", "Klasifikasi SPIP"), field("output", "Target output", true), field("schedule", "Jadwal implementasi"), owner, field("residualRisk", "Level / besaran risiko residu pada sumber"), followup] },
  RECALIBRATION: { title: "Rekalibrasi", description: "Catat rencana dan perkembangan; jadwal rencana berbeda dari tanggal realisasi.", fields: [field("standard", "Standar / alat"), field("modelSerial", "Pabrikan, model, tipe dan nomor seri", true), field("specification", "Spesifikasi kalibrasi", true), field("purpose", "Tujuan / alasan", true), field("provider", "NMI / penyedia"), field("schedule", "Rencana jadwal"), field("actualDate", "Realisasi sesuai sumber"), field("currency", "Mata uang"), field("fee", "Biaya kalibrasi sesuai sumber"), field("shipping", "Metode ekspedisi"), followup] },
  COOPERATION: { title: "Kerja sama", description: "Catat rujukan dan perkembangan kerja sama untuk pelaporan AKIP.", fields: [field("cooperationScope","Nasional / regional / internasional",false,["Nasional / Regional / Internasional"]), field("partner", "Mitra kerja sama",false,["Pihak"]), field("agreement", "Nomor / jenis dokumen"), field("output", "Ruang lingkup dan keluaran", true), owner, followup] },
  ILC: { title: "Pembandingan laboratorium", description: "Catat pembandingan, pergerakan artefak dan hasil yang tersedia.", amounts:true, fields: [field("comparisonCode", "Kode pembandingan"), field("artifact","Artefak",false,["Artefak"]), field("modelSerial","Pabrikan, model, tipe dan nomor seri",true,["Manufacturer/Model/Type / s.n"]), field("organizer", "Pilot lab",false,["Pilot Lab"]), field("comparisonType","Tipe ILC",false,["Tipe ILC"]), field("schedule","Rencana waktu pelaksanaan",false,["Rencana Waktu Pelaksanaan"]), field("importFrom","Impor dari NMI / negara"), field("exportTo","Ekspor ke NMI / negara"), field("shipping","Metode ekspedisi",false,["Metode Ekspedisi"]), field("result", "Hasil sesuai laporan", true), owner, followup] },
  GUIDE: { title: "Panduan", description: "Kelola penyusunan, edisi dan perkembangan panduan.", fields: [field("authors", "Tim penyusun", true), field("edition", "Nomor / edisi panduan"), field("output", "Keluaran", true), owner, followup, ...quarters] },
  DEVELOPMENT: { title: "Pengembangan", description: "Catat tahapan dan keluaran pengembangan pada periode ini.", fields: [field("object", "Objek pengembangan"), field("fundingSource","Sumber dana",false,["Sumber Dana"]), field("fundingYear","Tahun pendanaan",false,["Tahun pendanaan"]), field("stage", "Tahap pekerjaan"), field("output", "Keluaran", true), {...owner,aliases:[...owner.aliases || [],"Tim/PIC"]}, followup, ...quarters] },
  NEW_SERVICE: { title: "Pengembangan layanan", description: "Catat layanan dan bukti ketersediaan yang benar-benar ada.", fields: [field("object", "Jenis layanan / besaran"), field("stage", "Tahap pengembangan"), field("availability", "Bukti ketersediaan layanan", true), owner, followup] },
  INTERNATIONAL: { title: "Organisasi internasional", description: "Catat organisasi, peran dan keterlibatan personel.", fields: [field("organization", "Organisasi"), field("person", "Nama personel"), field("role", "Peran / keanggotaan"), field("output", "Kegiatan dan keluaran", true), followup] },
  PEER_REVIEW: { title: "Peer review", description: "Catat objek, pelaksana dan tindak lanjut pemeriksaan.", fields: [field("accreditation","Akreditasi",false,["Akreditasi"]), field("object", "Lab / lingkup peer review",false,["Lab-Lingkup"]), field("reviewer", "Reviewer / institusi"), field("schedule","Bulan peer review / submission"), field("result", "Hasil / temuan", true), owner, followup] },
  CMC_REPORTED: { title: "Laporan pengajuan CMC", description: "Cantumkan rujukan pengajuan. Pengakuan published mengikuti bukti pada modul CMC.", fields: [field("submissionReference", "Nomor / rujukan pengajuan"), field("measurand", "Besaran / layanan"), field("stage", "Tahap pada sumber"), owner, followup] },
  REVENUE: { title: "Rekonsiliasi penerimaan", description: "Cantumkan dokumen penerimaan dan dasar rekonsiliasi. Angka tagihan tidak otomatis menjadi penerimaan.", amounts: true, fields: [field("paymentReference", "Rujukan dokumen penerimaan"), field("reconciliation", "Hasil rekonsiliasi", true), owner, followup] },
  SERVICE_RECONCILIATION: { title: "Rekonsiliasi layanan", description: "Rujuk fakta layanan yang sudah ada; catatan ini tidak membuat transaksi SPARTA baru.", fields: [field("registration", "Nomor registrasi / pesanan"), field("certificate", "Nomor sertifikat"), field("reconciliation", "Hasil pemeriksaan / selisih", true), owner, followup] },
};

const normalize = (value: string) => value.trim().replace(/\s+/g, " ").toLocaleLowerCase("id-ID");
export function akipWorkValues(kind: string, data?: AkipData): Record<string, string> {
  const result = { ...data?.work };
  for (const item of akipWorkForms[kind]?.fields || []) {
    if (Object.hasOwn(result, item.key)) continue;
    const aliases = [item.label, ...item.aliases || []].map(normalize);
    const matches = data?.fields?.filter(source => aliases.includes(normalize(source.name))) || [];
    // Repeated monthly headers and formula-only cells must not be guessed.
    if (matches.length === 1 && !matches[0].formula) result[item.key] = matches[0].value;
  }
  return result;
}
export function akipWorkLabel(key: string) {
  return Object.values(akipWorkForms).flatMap(form => form.fields).find(item => item.key === key)?.label || key;
}

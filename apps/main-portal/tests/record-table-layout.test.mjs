import test from "node:test";
import assert from "node:assert/strict";
import { completeRecordDetails, recordTableColumns } from "../src/lib/record-table-layout.ts";

const fixtures = [
  [{ view: "services", metric: "service-stages" }, ["No. Order","Bidang","Alat","Tanggal Pendaftaran","Tanggal Awal","Tanggal Akhir","Durasi (hari kalender)","Kelengkapan tanggal","Status SPARTA","Pelanggan"], ["No. Order","Alat","Bidang","Tanggal Awal","Tanggal Akhir","Durasi (hari kalender)"]],
  [{ view: "cmc", metric: "inventory" }, ["ID CMC lengkap","Kemampuan","Laboratorium","Status","Tanggal Publikasi"], ["Kemampuan","Laboratorium","Status","Tanggal Publikasi"]],
  [{ view: "cmc", metric: "submissions" }, ["Judul / Subjek","ID CMC lengkap","Laboratorium","Status","Tahun","Tanggal Pengajuan"], ["Judul / Subjek","Laboratorium","Status","Tahun"]],
  [{ view: "budget-outputs" }, ["Rincian Output","Tahun","Pagu (Rp)","Blokir (Rp)","Target Output","Serapan (%)","Realisasi Output"], ["Rincian Output","Pagu (Rp)","Serapan (%)","Realisasi Output"]],
  [{ view: "services", metric: "request-outcomes" }, ["ID Pendaftaran", "No. Order", "Bidang", "Alat / Skema", "Status sumber", "Alasan utama", "Alasan sumber", "Tanggal Daftar", "Aktor keputusan", "Konflik status"], ["No. Order", "Bidang", "Alat / Skema", "Status sumber", "Tanggal Daftar", "Alasan utama"]],
  [{ view: "services", metric: "queue" }, ["No. Order", "Jenis Layanan", "Bidang", "Direktorat", "Tahun Sumber", "Nama pada permohonan (sumber)", "Alat / Skema", "Parameter", "Status SPARTA", "Status Analitik", "Tanggal Daftar", "Umur Permohonan (hari)", "Kelompok Umur", "Lama Pengukuran (hari)"], ["No. Order", "Alat / Skema", "Bidang", "Status SPARTA", "Tanggal Daftar", "Umur Permohonan (hari)"]],
  [{ view: "services", metric: "measurement" }, ["No. Order", "Bidang", "Alat / Skema", "Tanggal Daftar", "Status SPARTA", "Lama Pengukuran (hari)", "Umur Permohonan (hari)"], ["No. Order", "Alat / Skema", "Bidang", "Status SPARTA", "Tanggal Daftar", "Lama Pengukuran (hari)"]],
  [{ view: "services", metric: "locations" }, ["No. Order", "Bidang", "Tahun Sumber", "Nama pada permohonan (sumber)", "Alamat pelanggan (sumber)", "Provinsi", "Penanda Insitu", "Tanggal Daftar"], ["No. Order", "Nama pada permohonan (sumber)", "Bidang", "Provinsi", "Tanggal Daftar"]],
  [{ view: "services", metric: "materials" }, ["No. Order", "Produk BA", "Bidang", "Nama Pemilik", "Tanggal Daftar", "Jumlah Satuan Sumber", "Nilai Tagihan", "Status SPARTA"], ["No. Order", "Produk BA", "Bidang", "Jumlah Satuan Sumber", "Nilai Tagihan", "Status SPARTA"]],
  [{ view: "deadlines" }, ["No. Order", "Bidang", "Alat", "Tanggal Perubahan", "Target Lama", "Target Baru", "Selisih Target (hari)", "Arah Perubahan", "Alasan", "Pelaksana tercatat pada alat"], ["No. Order", "Alat", "Bidang", "Target Lama", "Target Baru", "Alasan"]],
  [{ view: "delays" }, ["No. Order", "Bidang", "Alat", "Pelanggan", "Target Selesai", "Tanggal Pengesahan Terakhir", "Keterlambatan (hari)", "No. Sertifikat"], ["No. Order", "Alat", "Bidang", "Target Selesai", "Tanggal Pengesahan Terakhir", "Keterlambatan (hari)"]],
  [{ view: "recap", metric: "price" }, ["No. Sertifikat", "No. Order", "Nama Pemilik", "Bidang", "Instansi", "Kategori Instansi", "Tanggal Pengesahan", "Nilai Tagihan", "Rentang Tagihan"], ["No. Sertifikat", "Nama Pemilik", "Bidang", "Tanggal Pengesahan", "Nilai Tagihan"]],
  [{ view: "recap", metric: "frequency" }, ["Nama Pemilik", "Tahun", "Jumlah Sertifikat", "Nilai Tagihan", "Kelompok Pelanggan"], ["Nama Pemilik", "Tahun", "Jumlah Sertifikat", "Nilai Tagihan", "Kelompok Pelanggan"]],
  [{ view: "history" }, ["No. Sertifikat", "No. Order", "Bidang", "Direktorat", "Jenis Pelanggan", "Nama Pemilik", "Tanggal Pengesahan"], ["No. Sertifikat", "Nama Pemilik", "Bidang", "Jenis Pelanggan", "Tanggal Pengesahan"]],
  [{ view: "sparta" }, ["No. Sertifikat", "No. Order", "Bidang", "Kantor Pelanggan", "Alat Pelanggan", "Tanggal Pengesahan", "Durasi (hari)"], ["No. Sertifikat", "Alat Pelanggan", "Kantor Pelanggan", "Bidang", "Tanggal Pengesahan", "Durasi (hari)"]],
  [{ view: "validated" }, ["No. Sertifikat", "No. Order", "Bidang", "Tanggal Kejadian", "Tanggal Pengesahan", "Nama Petugas", "Alasan"], ["No. Sertifikat", "Nama Petugas", "Bidang", "Tanggal Kejadian", "Alasan"]],
  [{ view: "activities", kind: "pelaksana" }, ["No. Order", "Alat Pelanggan", "Nama Pelaksana", "Tanggal mulai kalibrasi", "Tanggal selesai kalibrasi", "Tanggal laporan"], ["No. Order", "Alat Pelanggan", "Nama Pelaksana", "Tanggal mulai kalibrasi", "Tanggal selesai kalibrasi"]],
  [{ view: "activities", kind: "billing" }, ["No. Order", "Tagihan Ke", "Harga Final", "Tanggal Tagih", "Tanggal Bayar"], ["No. Order", "Tagihan Ke", "Harga Final", "Tanggal Tagih", "Tanggal Bayar"]],
  [{ view: "mrq", metric: "requests" }, ["No. Order", "Sublingkup", "Layanan / Alat", "Pelanggan", "Provinsi", "Tgl Daftar", "Status"], ["No. Order", "Sublingkup", "Layanan / Alat", "Pelanggan", "Tgl Daftar", "Status"]],
  [{ view: "mrq", metric: "certificates" }, ["No. Sertifikat", "No. Order", "Sublingkup", "Layanan / Alat", "Pelanggan", "Jenis Pelanggan", "Tgl Pengesahan"], ["No. Sertifikat", "Layanan / Alat", "Pelanggan", "Sublingkup", "Tgl Pengesahan"]],
  [{ view: "mrq", metric: "pnbp" }, ["Kode Billing", "No. Order", "Sublingkup", "Layanan / Alat", "Pelanggan", "Tgl Bayar", "Nilai Tagihan"], ["Kode Billing", "No. Order", "Layanan / Alat", "Pelanggan", "Tgl Bayar", "Nilai Tagihan"]],
  [{ view: "mrq", metric: "executor" }, ["Nama Petugas", "Peran", "Tgl Kegiatan", "Triwulan", "No. Order", "Sublingkup", "Layanan / Alat", "Pelanggan"], ["Nama Petugas", "Peran", "No. Order", "Sublingkup", "Tgl Kegiatan", "Layanan / Alat"]],
  [{ view: "survey", metric: "comments" }, ["Tanggal Survei", "Bidang", "No. Order", "Masukan Pelanggan", "Topik"], ["No. Order", "Bidang", "Tanggal Survei", "Masukan Pelanggan", "Topik"]],
  [{ view: "survey", metric: "answers" }, ["No. Order", "No. Registrasi", "Bidang", "Tanggal Survei", "Tahun Survei", "Pertanyaan", "Nilai Jawaban", "Pola Isian"], ["No. Order", "Bidang", "Tanggal Survei", "Pertanyaan", "Nilai Jawaban"]],
  [{ view: "survey", metric: "responses" }, ["No. Order", "No. Registrasi", "Bidang", "Tanggal Survei", "Tahun Survei", ...Array.from({ length: 19 }, (_, i) => "P" + (i + 1)), "Pola Isian"], ["No. Order", "Bidang", "Tanggal Survei", "Pola Isian"]],
  [{ view: "mrb", metric: "budget" }, ["Kategori", "Seri", "Tahun Sumber", "Laboratorium", "Nilai", "Satuan", "Status / Keterangan", "Judul / Subjek"], ["Kategori", "Laboratorium", "Seri", "Tahun Sumber", "Nilai", "Status / Keterangan"]],
  [{ view: "mrb", metric: "papers" }, ["Kategori", "Seri", "Tahun Sumber", "Laboratorium", "Nilai", "Satuan", "Status / Keterangan", "Judul / Subjek"], ["Judul / Subjek", "Laboratorium", "Tahun Sumber", "Kategori", "Status / Keterangan"]],
];

fixtures.push([
  { view: "services", metric: "backlog-v2" },
  ["No. Order", "ID Pendaftaran V2", "Kode Status", "Status SPARTA", "Kelompok Status", "Tanggal Daftar", "Umur sejak daftar (hari)", "Tanggal Pengesahan", "Tanggal Serah Alat"],
  ["No. Order", "ID Pendaftaran V2", "Status SPARTA", "Tanggal Daftar", "Umur sejak daftar (hari)"],
]);

for (const [source, labels, expected] of fixtures) test(`${source.view}/${source.metric ?? source.kind ?? "records"}: meaningful summary retains original field indices and all drawer data`, () => {
  const columns = Object.freeze(labels.map(label => Object.freeze({ label, type: /Nilai|Harga/.test(label) ? "currency" : "text" })));
  const row = Object.freeze({ cells: Object.freeze(labels.map((_, index) => index === 0 ? 0 : index === 1 ? null : `full original text ${index}`)), details: Object.freeze([{ label: "Extra source field", value: "Untruncated source explanation" }]) });
  const frozenSource = Object.freeze(source);
  const before = JSON.stringify({ columns, row, source });
  const summary = recordTableColumns(frozenSource, columns);
  assert.deepEqual(summary.map(column => labels[column.index]), expected);
  assert.equal(new Set(summary.map(column => column.index)).size, summary.length);
  assert.ok(summary.length >= 4 && summary.length <= 6);
  assert.ok(summary.every(column => column.weight > 0 && columns[column.index].type === column.type));
  const details = completeRecordDetails(columns, row, value => value === null ? "–" : String(value));
  for (const column of columns) assert.ok(details.some(item => item.label === column.label), column.label);
  assert.equal(details.find(item => item.label === labels[0]).value, "0");
  assert.equal(details.find(item => item.label === labels[1]).value, "–");
  assert.equal(details[0].value, "Untruncated source explanation");
  assert.equal(JSON.stringify({ columns, row, source }), before);
});

test("reordered and older schemas retain aliases, zero, full details and units without duplication", () => {
  const columns = ["Satuan", "Nilai", "Kategori", "Tahun Sumber", "Laboratorium", "Seri", "Status / Keterangan"].map(label => ({ label, type: "text" }));
  const summary = recordTableColumns({ view: "mrb", metric: "personnel" }, columns);
  assert.equal(summary.find(column => column.label === "Nilai").secondary, 0);
  assert.ok(!summary.some(column => column.index === 0));
  const short = recordTableColumns({ view: "unfamiliar" }, [{ label: "Only field", type: "text" }]);
  assert.deepEqual(short.map(column => column.index), [0]);
  const details = completeRecordDetails([{ label: "Alasan", type: "text" }, { label: "Hidden", type: "number" }], { cells: ["different normalized cell", 0], details: [{ label: "Alasan", value: "Original complete explanation" }] }, value => String(value));
  assert.deepEqual(details, [{ label: "Alasan", value: "Original complete explanation" }, { label: "Hidden", value: "0" }]);
});

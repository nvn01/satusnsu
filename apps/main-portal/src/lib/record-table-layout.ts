export type RecordTableColumn = { label: string; type: "text" | "date" | "number" | "currency" };
export type SummaryColumn = RecordTableColumn & { index: number; weight: number; secondary?: number; status: boolean };
type Field = { names: string[]; label?: string; weight?: number; secondary?: string[] };
const field = (names: string, label?: string, weight?: number, secondary?: string): Field => ({ names: names.split("|"), label, weight, secondary: secondary?.split("|") });
const key = (value: string) => value.toLowerCase().replace(/[^a-z0-9]/g, "");
const order = field("No. Order|Nomor Order|ID Pendaftaran", "Order", 1.3);
const lab = field("Bidang|Laboratorium|Sublingkup", undefined, 1.4);
const tool = field("Alat / Skema|Layanan / Alat|Alat|Alat Pelanggan|Produk BA", undefined, 2);
const client = field("Nama Pemilik|Pelanggan|Kantor Pelanggan|Nama pada permohonan (sumber)", "Pelanggan", 1.7);
const certificate = field("No. Sertifikat|Nomor Sertifikat", "Sertifikat", 1.6);
const date = field("Tanggal Pengesahan Terakhir|Tanggal Pengesahan|Tgl Pengesahan|Tanggal Daftar|Tgl Daftar|Tanggal Kegiatan|Tgl Kegiatan|Tanggal Survei", undefined, 1.3);
const status = field("Status sumber|Status SPARTA|Status|Status / Keterangan|Status Analitik", undefined, 1.5);
const reason = field("Alasan utama|Alasan", undefined, 2.4);

// Only the screen is projected. Source columns, cells, details and query/export
// payloads stay intact, including fields not selected for the summary.
export function recordTableColumns(source: Record<string, string | number>, columns: readonly RecordTableColumn[]): SummaryColumn[] {
  const view = String(source.view), metric = String(source.metric ?? "");
  let fields: Field[];
  if (view === "cmc" && metric === "inventory") fields = [field("Kemampuan",undefined,2.4,"ID CMC lengkap"),lab,status,field("Tanggal Publikasi", "Terbit",1.2)];
  else if (view === "cmc") fields = [field("Judul / Subjek", "Pengajuan",2.4,"ID CMC lengkap"),lab,status,field("Tahun",undefined,1)];
  else if (view === "budget-outputs") fields = [field("Rincian Output",undefined,2.8),field("Pagu (Rp)",undefined,1.5),field("Serapan (%)",undefined,1),field("Realisasi Output",undefined,1.6)];
  else if (view === "services" && ["customer-orders", "customer-locations"].includes(metric)) fields = [order, client, field("Alamat Pemilik", "Alamat pemilik", 2.4), field("Provinsi"), field("Tanggal Daftar"), field("Jenis Pelanggan")];
  else if (view === "services" && ["customer-frequency", "customer-contribution", "customer-billing"].includes(metric)) fields = [client, field("Tahun"), field("Jumlah Sertifikat"), field("Nilai Tagihan", "Tagihan tercatat"), field("Tagihan Belum Tercatat", "Tagihan kosong"), field("Kelompok Pelanggan", "Kelompok")];
  else if (view === "services" && metric.startsWith("customer-")) fields = [certificate, client, field("Jenis Pelanggan"), date, field("Nilai Tagihan", "Tagihan tercatat")];
  else if (view === "services" && metric === "request-outcomes") fields = [order, lab, tool, status, date, reason];
  else if (view === "services" && metric === "operations") fields = [order, tool, lab, status, field("Tanggal Tahap"), field("Tanggal Daftar", "Pendaftaran")];
  else if (view === "services" && metric === "service-standards") fields = [field("No. Order", "Order", 1.3, "ID kalibrasi sumber"), lab, field("Tanggal Daftar", "Pendaftaran"), field("Tahap terlambat", "Tahap terlambat", 2), field("Jumlah perubahan target", "Perubahan target", 1), field("Hasil target akhir", "Target akhir", 1.6)];
  else if (view === "services" && metric === "backlog-v2") fields = [order, field("ID Pendaftaran", "ID sumber", 1), status, field("Tanggal Daftar", "Pendaftaran"), field("Umur sejak daftar (hari)", "Umur (hari)")];
  else if (view === "services" && metric === "locations") fields = [order, client, lab, field("Provinsi"), date];
  else if (view === "services" && metric === "materials") fields = [order, tool, lab, field("Jumlah Satuan Sumber", "Jumlah"), field("Nilai Tagihan"), status];
  else if (view === "services" && metric === "service-stages") fields = [order, tool, lab, field("Tanggal Awal"), field("Tanggal Akhir"), field("Durasi (hari kalender)")];
  else if (view === "services") fields = [order, tool, lab, status, date, metric === "queue" ? field("Umur Permohonan (hari)", "Umur antrean (hari)") : metric === "measurement" ? field("Lama Pengukuran (hari)", "Pengukuran (hari)") : field("Jenis Layanan")];
  else if (view === "deadlines") fields = [order, tool, lab, field("Target Lama"), field("Target Baru"), reason];
  else if (view === "delays") fields = [order, tool, lab, field("Target Selesai"), date, field("Keterlambatan (hari)", "Terlambat (hari)")];
  else if (view === "survey") {
    fields = [order, lab, date, ...(columns.some(column => key(column.label) === "masukanpelanggan") ? [field("Masukan Pelanggan", "Masukan", 3), field("Topik", undefined, 1.6)] : columns.some(column => key(column.label) === "pertanyaan") ? [field("Pertanyaan", undefined, 2.5), field("Nilai Jawaban", "Jawaban")] : [field("Pola Isian")])];
  } else if (view === "mrb") {
    const narrative = ["training", "development", "papers", "ilc", "sni", "maintenance", "recalibration"].includes(metric);
    fields = narrative
      ? [field("Judul / Subjek", "Judul / subjek", 3), lab, field("Tahun Sumber", "Tahun"), field("Kategori", undefined, 1.5), field("Status / Keterangan", "Keterangan sumber", 2.5)]
      : [field("Kategori", undefined, 2.3), lab, field("Seri"), field("Tahun Sumber", "Tahun"), field("Nilai", undefined, 1.5, "Satuan"), field("Status / Keterangan", "Keterangan sumber", 2)];
  } else if (view === "validated") fields = [certificate, field("Nama Petugas", "Petugas", 1.7), lab, field("Tanggal Kejadian"), reason];
  else if (view === "activities") {
    const kind = String(source.kind);
    fields = kind === "billing" ? [order, field("Tagihan Ke"), field("Harga Final"), field("Tanggal Tagih"), field("Tanggal Bayar")]
      : kind === "revisi" ? [field("ID Pendaftarankalibrasi", "Pendaftaran"), field("Revisi Ke"), field("Tanggal Revisi"), reason, field("Disetujui Direktur")]
      : kind.startsWith("target-") ? [field("ID Pendaftarankalibrasi Detil", "Pendaftaran"), field("Perubahan"), field("Target Lama|Target Datang Alat 1 (Lama)", "Target lama"), field("Target Baru|Target Datang Alat 1 (Baru)", "Target baru"), field("Alasan Perubahan", "Alasan", 2.4)]
      : [order, tool, field("Nama Pelaksana|Nama Penyelia", "Petugas", 1.8), field("Tanggal mulai kalibrasi|Tanggal penyeliaan", "Tanggal kegiatan"), field("Tanggal selesai kalibrasi", "Selesai kalibrasi")];
  } else if (view === "mrq" && ["executor", "supervisor"].includes(metric)) fields = [field("Nama Petugas", "Petugas", 1.8), field("Peran"), order, lab, date, tool];
  else if (view === "recap" && columns.some(column => key(column.label) === "jumlahsertifikat")) fields = [client, field("Tahun"), field("Jumlah Sertifikat"), field("Nilai Tagihan"), field("Kelompok Pelanggan", "Kelompok")];
  else if (view === "recap") fields = [certificate, client, lab, date, field("Nilai Tagihan")];
  else if (view === "history") fields = [certificate, client, lab, field("Jenis Pelanggan"), date];
  else if (view === "sparta") fields = [certificate, tool, client, lab, date, field("Durasi (hari)")];
  else if (view === "mrq" && metric === "pnbp") fields = [field("Kode Billing"), order, tool, client, field("Tgl Bayar"), field("Nilai Tagihan")];
  else if (view === "mrq" && metric === "requests") fields = [order, lab, tool, client, date, status];
  else if (view === "mrq") fields = [certificate, tool, client, lab, date];
  else fields = [field("Judul / Subjek|Judul|Nama|No. Sertifikat|No. Order"), lab, date, status, field("Nilai|Jumlah|Nilai Tagihan|Durasi (hari)")];

  const find = (names: string[]) => names.map(name => columns.findIndex(column => key(column.label) === key(name))).find(index => index >= 0);
  const selected: SummaryColumn[] = [];
  const used = new Set<number>();
  const add = (spec: Field) => {
    const index = find(spec.names);
    if (index === undefined || used.has(index) || selected.length >= 6) return;
    const column = columns[index];
    const secondary = spec.secondary ? find(spec.secondary) : undefined;
    selected.push({ ...column, label: spec.label ?? (column.label === "Bidang" ? "Laboratorium" : column.label), index, secondary, weight: spec.weight ?? (column.type === "currency" ? 1.7 : column.type === "number" ? 1 : 1.4), status: /^(status|pola isian)/i.test(column.label) });
    used.add(index);
    if (secondary !== undefined) used.add(secondary);
  };
  fields.forEach(add);
  // Unknown/older source schemas still show an identity and enough context.
  for (const column of columns) {
    if (selected.length >= Math.min(4, columns.length)) break;
    add(field(column.label));
  }
  return selected;
}

export function completeRecordDetails(columns: readonly RecordTableColumn[], row: { cells: (string | number | null)[]; details: { label: string; value: string }[] }, format: (value: string | number | null, column: RecordTableColumn) => string) {
  const present = new Set(row.details.map(item => item.label));
  return [...row.details, ...columns.flatMap((column, index) => present.has(column.label) ? [] : [{ label: column.label, value: format(row.cells[index] ?? null, column) }])];
}

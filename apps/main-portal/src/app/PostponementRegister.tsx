import type { RecordRow } from "./RecordDrawer";
import { ChevronDown } from "lucide-react";
import styles from "./postponement-register.module.css";

const field = (row: RecordRow, label: string) => row.details.find(item => item.label === label)?.value ?? "";
const day = (value: string) => /^\d{4}-\d{2}-\d{2}$/.test(value) ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(value + "T00:00:00Z")) : value || "Belum tercatat";

export default function PostponementRegister({ rows, total, start }: { rows: RecordRow[]; total: number; start?: number }) {
  return <div className={styles.register}>
    <p className={styles.caption}>{total === 0 ? "Tidak ada kejadian sesuai filter." : `${start === undefined ? rows.length : `${start + 1}–${start + rows.length}`} dari ${total.toLocaleString("id-ID")} kejadian · buka baris untuk rincian.`}</p>
    <div className={styles.columns} aria-hidden="true"><span>Order / laboratorium</span><span>Pelaksana terkait alat</span><span>Alasan</span><span>Mundur</span><span /></div>
    <ol>{rows.map(row => <li key={row.id}>
      <details className={styles.event} data-chart-controls data-event={row.sourceId}>
        <summary>
          <span className={styles.order}><strong>{field(row, "No. Order") || "Order belum tercatat"}</strong><span>{field(row, "Bidang")}</span><small>Kejadian {row.sourceId}</small></span>
          <span className={styles.executor}><span>Pelaksana: </span>{field(row, "Pelaksana tercatat pada alat") || "Belum tercatat"}</span>
          <span className={styles.reason}>{field(row, "Alasan") || "Alasan belum diisi"}</span>
          <strong className={styles.shift}>+{field(row, "Selisih Target (hari)")} <span>hari</span></strong>
          <span className={styles.expand}>Rincian<ChevronDown size={14} aria-hidden="true" /></span>
        </summary>
        <div className={styles.body}>
          <p className={styles.instrument}><strong>{field(row, "Alat") || "Alat belum tercatat"}</strong><span>Registrasi {field(row, "No. Registrasi") || "belum tercatat"} · Alat SPARTA {field(row, "ID Alat SPARTA") || "belum tercatat"}</span></p>
          <p className={styles.fullReason}>{field(row, "Alasan") || "Alasan belum diisi"}<small>{field(row, "Kelengkapan Alasan")} · {field(row, "Kelompok Alasan")} (olahan)</small></p>
          <dl>
            <div><dt>Target lama → baru</dt><dd>{day(field(row, "Target Lama"))} → {day(field(row, "Target Baru"))}</dd></div>
            <div><dt>Tanggal perubahan</dt><dd>{day(field(row, "Tanggal Perubahan"))} · {field(row, "Waktu Perubahan")}</dd></div>
            <div><dt>Pengukuran pada snapshot</dt><dd>{day(field(row, "Mulai Pengukuran (snapshot)"))} → {day(field(row, "Selesai Pengukuran (snapshot)"))}<small>{field(row, "Pengukuran vs Target Lama")}</small></dd></div>
            <div><dt>Pelaksana terkait alat</dt><dd>{field(row, "Pelaksana tercatat pada alat") || "Belum tercatat"}</dd></div>
            {field(row, "Perubahan target alat (riwayat tersimpan)") && <div><dt>Riwayat tersimpan alat ini</dt><dd>{field(row, "Perubahan target alat (riwayat tersimpan)")} perubahan · {field(row, "Pengunduran alat (riwayat tersimpan)")} pengunduran<small>{field(row, "Rentang tanggal riwayat tersimpan")} · bukan frekuensi hasil filter</small></dd></div>}
            {field(row, "Kualitas sambungan riwayat") && <div><dt>Kualitas riwayat</dt><dd>{field(row, "Kualitas sambungan riwayat")}<small>{field(row, "Target snapshot vs catatan terakhir")}</small></dd></div>}
            <div><dt>Pengubah target / tahap kejadian</dt><dd>{field(row, "Pengubah target") || "Belum tersedia pada sumber"}<small>{field(row, "Tahap saat perubahan") || "Tahap tidak tercatat pada event sumber"}</small></dd></div>
          </dl>
          <p className={styles.sourceNote}>Tanggal pengukuran mengikuti snapshot alat. Alasan terisi perlu ditinjau bersama tanggalnya.</p>
          <details className={styles.sourceFields}><summary>Semua field sumber</summary><dl>{row.details.map(item => <div key={item.label}><dt>{item.label}</dt><dd>{item.value || "–"}</dd></div>)}</dl><p className={styles.sourceNote}>{row.sourceTable} · ID / baris {row.sourceId}</p></details>
        </div>
      </details>
    </li>)}</ol>
    <p className={styles.note}>Pelaksana terkait alat; nama pengubah target belum tersedia.</p>
  </div>;
}

import type { RecordRow } from "./RecordDrawer";
import { ChevronDown } from "lucide-react";
import styles from "./postponement-register.module.css";

const field = (row: RecordRow, label: string) => row.details.find(item => item.label === label)?.value ?? "";
const day = (value: string) => /^\d{4}-\d{2}-\d{2}$/.test(value) ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(value + "T00:00:00Z")) : value || "Belum tercatat";

export default function PostponementRegister({ rows, total, start }: { rows: RecordRow[]; total: number; start?: number }) {
  return <div className={styles.register}>
    <p className={styles.caption}>{total === 0 ? "Tidak ada kejadian sesuai filter." : `${start === undefined ? rows.length : `${start + 1}–${start + rows.length}`} dari ${total.toLocaleString("id-ID")} kejadian · buka baris untuk rincian.`}</p>
    <div className={styles.columns} aria-hidden="true"><span>Order / tanggal perubahan</span><span>Pelaksana terkait alat</span><span>Tahap terindikasi / alasan</span><span>Target lama → baru</span><span /></div>
    <ol>{rows.map(row => <li key={row.id}>
      <details className={styles.event} data-chart-controls data-event={row.sourceId}>
        <summary>
          <span className={styles.order}><strong>{field(row, "No. Order") || "Order belum tercatat"}</strong><span>{day(field(row, "Tanggal Perubahan"))} · {field(row, "Bidang")}</span><small>Kejadian {row.sourceId} · {field(row, "Alat")}</small></span>
          <span className={styles.executor}><span>Pelaksana: </span>{field(row, "Pelaksana tercatat pada alat") || "Belum tercatat"}</span>
          <span className={styles.context}><strong data-uncertain={row.postponement && !row.postponement.stage.certain || undefined}>{row.postponement?.stage.label ?? "Tahap belum tersedia"}</strong><span className={styles.reason}>{field(row, "Alasan") || "Alasan belum diisi"}</span></span>
          <span className={styles.targets}>{day(field(row, "Target Lama"))} → {day(field(row, "Target Baru"))}<strong className={styles.shift}>+{field(row, "Selisih Target (hari)")} <span>hari</span></strong></span>
          <span className={styles.expand}>Rincian<ChevronDown size={14} aria-hidden="true" /></span>
        </summary>
        <div className={styles.body}>
          <p className={styles.instrument}><strong>{field(row, "Alat") || "Alat belum tercatat"}</strong><span>Registrasi {field(row, "No. Registrasi") || "belum tercatat"} · Alat SPARTA {field(row, "ID Alat SPARTA") || "belum tercatat"}</span></p>
          <p className={styles.fullReason}>{field(row, "Alasan") || "Alasan belum diisi"}<small>{field(row, "Kelengkapan Alasan")} · {field(row, "Kelompok Alasan")} (olahan)</small></p>
          {row.postponement && <section className={styles.stageEvidence} aria-label="Bukti indikasi tahap"><h4>{row.postponement.stage.label}</h4><p>{row.postponement.stage.evidence}</p><ol className={styles.milestones}>{row.postponement.milestones.map(milestone => <li key={milestone.label}><span>{milestone.label}</span><strong>{day(milestone.date)}</strong></li>)}</ol><p>Verifikasi → penyelia; persetujuan → kepala lab; pengesahan → direktur: pemetaan awal yang dapat direvisi. Tanggal adalah snapshot, bukan log workflow lengkap atau identitas pengubah.</p></section>}
          <dl>
            <div><dt>Target lama → baru</dt><dd>{day(field(row, "Target Lama"))} → {day(field(row, "Target Baru"))}</dd></div>
            <div><dt>Tanggal perubahan</dt><dd>{day(field(row, "Tanggal Perubahan"))} · {field(row, "Waktu Perubahan")}</dd></div>
            <div><dt>Pengukuran pada snapshot</dt><dd>{day(field(row, "Mulai Pengukuran (snapshot)"))} → {day(field(row, "Selesai Pengukuran (snapshot)"))}<small>{field(row, "Pengukuran vs Target Lama")}</small></dd></div>
            <div><dt>Pelaksana terkait alat</dt><dd>{field(row, "Pelaksana tercatat pada alat") || "Belum tercatat"}<small>{row.postponement?.executors.map(person => `${person.name} · ID ${person.id}`).join("; ")}</small></dd></div>
            <div><dt>Penyelia terkait alat</dt><dd>{field(row, "Penyelia tercatat pada alat") || "Belum tercatat"}<small>{row.postponement?.supervisors.map(person => `${person.name} · ID ${person.id}`).join("; ")}</small></dd></div>
            {field(row, "Perubahan target alat (riwayat tersimpan)") && <div><dt>Riwayat tersimpan alat ini</dt><dd>{field(row, "Perubahan target alat (riwayat tersimpan)")} perubahan · {field(row, "Pengunduran alat (riwayat tersimpan)")} pengunduran<small>{field(row, "Rentang tanggal riwayat tersimpan")} · bukan frekuensi hasil filter</small></dd></div>}
            {field(row, "Kualitas sambungan riwayat") && <div><dt>Kualitas riwayat</dt><dd>{field(row, "Kualitas sambungan riwayat")}<small>{field(row, "Target snapshot vs catatan terakhir")}</small></dd></div>}
            <div><dt>Pengubah target / tahap kejadian</dt><dd>{field(row, "Pengubah target") || "Belum tersedia pada sumber"}<small>{field(row, "Tahap saat perubahan") || "Tahap tidak tercatat pada event sumber"}</small></dd></div>
          </dl>
          {!!row.postponement?.history.length && <details className={styles.history}><summary>Seluruh riwayat target tersimpan · {row.postponement.history.length} perubahan</summary><ol>{row.postponement.history.map((change, index) => <li key={change.sourceId + ":" + index}><strong>{day(change.date)} · kejadian {change.sourceId}</strong><span>{day(change.old)} → {day(change.new)}</span><p>{change.reason || "Alasan belum diisi"}</p></li>)}</ol><p>Tanggal tidak memuat jam. Urutan pada hari sama belum diketahui; target paling awal bukan bukti target original.</p></details>}
          <p className={styles.sourceNote}>Tanggal pengukuran mengikuti snapshot alat. Alasan terisi perlu ditinjau bersama tanggalnya.</p>
          <details className={styles.sourceFields}><summary>Semua field sumber</summary><dl>{row.details.map(item => <div key={item.label}><dt>{item.label}</dt><dd>{item.value || "–"}</dd></div>)}</dl><p className={styles.sourceNote}>{row.sourceTable} · ID / baris {row.sourceId}</p></details>
        </div>
      </details>
    </li>)}</ol>
    <p className={styles.note}>Pelaksana terkait alat; nama pengubah target belum tersedia.</p>
  </div>;
}

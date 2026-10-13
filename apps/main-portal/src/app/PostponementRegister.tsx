import type { RecordRow } from "./RecordDrawer";
import styles from "./postponement-register.module.css";

const field = (row: RecordRow, label: string) => row.details.find(item => item.label === label)?.value ?? "";
const day = (value: string) => /^\d{4}-\d{2}-\d{2}$/.test(value) ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(value + "T00:00:00Z")) : value || "Belum tercatat";

export default function PostponementRegister({ rows, total }: { rows: RecordRow[]; total: number }) {
  return <div className={styles.register}>
    <p className={styles.caption}>Contoh {rows.length} dari {total.toLocaleString("id-ID")} kejadian sesuai pilihan. Pelaksana terkait alat; nama pengubah target belum tersedia.</p>
    <ol>{rows.map(row => <li key={row.id}>
      <div className={styles.head}><strong>{field(row, "No. Order") || "Order belum tercatat"} · {field(row, "Bidang")}</strong><span data-incomplete={field(row, "Kelengkapan Alasan") !== "Alasan terisi" || undefined}>{field(row, "Kelengkapan Alasan")}</span></div>
      <p className={styles.instrument}>{field(row, "Alat") || "Alat belum tercatat"}</p>
      <p className={styles.instrument}>Registrasi {field(row, "No. Registrasi") || "belum tercatat"} · Alat SPARTA {field(row, "ID Alat SPARTA") || "belum tercatat"} · Kejadian {row.sourceId}</p>
      <div className={styles.body}><div><p className={styles.reason}>{field(row, "Alasan")}</p><span className={styles.category}>{field(row, "Kelompok Alasan")} · olahan teks alasan</span></div><dl><div><dt>Pelaksana pada alat</dt><dd>{field(row, "Pelaksana tercatat pada alat") || "Belum tercatat"}</dd></div><div><dt>Target lama → baru</dt><dd>{day(field(row, "Target Lama"))} → {day(field(row, "Target Baru"))} <strong>(+{field(row, "Selisih Target (hari)")} hari)</strong></dd></div><div><dt>Tanggal perubahan</dt><dd>{day(field(row, "Tanggal Perubahan"))} · {field(row, "Waktu Perubahan")}</dd></div><div><dt>Pengukuran pada snapshot</dt><dd>{day(field(row, "Mulai Pengukuran (snapshot)"))} → {day(field(row, "Selesai Pengukuran (snapshot)"))}<small>{field(row, "Pengukuran vs Target Lama")}</small></dd></div></dl></div>
    </li>)}</ol>
    <p className={styles.caption}>Periksa alasan asli dan tanggal bersama-sama. Alasan terisi belum membuktikan penyebab atau kewajaran pengunduran.</p>
  </div>;
}

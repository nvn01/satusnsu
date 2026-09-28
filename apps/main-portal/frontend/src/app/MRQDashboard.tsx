"use client";

import { useEffect, useState } from "react";
import styles from "./mrq-dashboard.module.css";

type Value = { name: string; value: number };
type Person = { name: string; total: number; quarterly: number[] };
type ScopeMonth = { name: string; months: number[] };
type MRQData = {
  year: number; requestThrough: string; certificateThrough: string; activityThrough: string;
  requestTotal: number; requestMonthly: number[]; requestStatus: Value[]; requestByScope: Value[];
  certificateTotal: number; certificateMonthly: number[]; certificateByScope: Value[];
  certificateScopeMonth: ScopeMonth[]; customerTypes: Record<string, Record<string, number>>;
  insituByScope: Value[]; insituKnown: number;
  paidBillingTotal: number; paidBillingCount: number; paidBillingByScope: Value[];
  topPaidCustomers: Value[]; topOrderCustomers: Value[];
  provinceKnown: number; provinceUnknown: number; ordersByProvince: Value[];
  executors: Person[]; supervisors: Person[];
};

const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
const colors = ["#1386cf", "#49bfac", "#f0a335", "#836cdb", "#ec7793", "#729cc1", "#88bc55", "#abb9c6"];
const rupiah = (n: number) => new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 }).format(n);
const number = (n: number) => new Intl.NumberFormat("id-ID").format(n);
const shortDate = (s: string) => s ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" }).format(new Date(`${s}T12:00:00Z`)) : "belum ada";
const sum = (items: Value[]) => items.reduce((total, item) => total + item.value, 0);

function Chart({ title, note, children, wide = false }: { title: string; note?: string; children: React.ReactNode; wide?: boolean }) {
  return <article className={`${styles.chart} ${wide ? styles.wide : ""}`}><header><h3>{title}</h3></header>{children}{note ? <p className={styles.note}>{note}</p> : null}</article>;
}

function Bars({ items, unit = "count", maxRows = 0 }: { items: Value[]; unit?: "count" | "money"; maxRows?: number }) {
  const visible = maxRows ? items.slice(0, maxRows) : items;
  const max = Math.max(1, ...visible.map(item => item.value));
  if (!visible.some(item => item.value)) return <p className={styles.empty}>Belum ada baris pada periode ini.</p>;
  return <div className={styles.bars}>{visible.map((item, index) => <div className={styles.barRow} key={item.name}>
    <span title={item.name}>{item.name}</span><div className={styles.track}><i style={{ width: `${Math.max(item.value / max * 100, item.value ? 1 : 0)}%`, background: colors[index % colors.length] }} /></div>
    <strong>{unit === "money" ? rupiah(item.value) : number(item.value)}</strong>
  </div>)}</div>;
}

function Donut({ items, unit = "count" }: { items: Value[]; unit?: "count" | "money" }) {
  const total = sum(items);
  const positive = items.filter(item => item.value > 0);
  const gradient = positive.map((item, index) => {
    const from = sum(positive.slice(0, index)) / Math.max(total, 1) * 100;
    const to = (sum(positive.slice(0, index)) + item.value) / Math.max(total, 1) * 100;
    return `${colors[index % colors.length]} ${from}% ${to}%`;
  }).join(", ");
  if (!total) return <p className={styles.empty}>Belum ada baris pada periode ini.</p>;
  return <div className={styles.donutWrap}><div className={styles.donut} style={{ background: `conic-gradient(${gradient})` }}><div><strong>{unit === "money" ? rupiah(total) : number(total)}</strong><small>{unit === "money" ? "bertanggal bayar" : "baris"}</small></div></div><div className={styles.legend}>{items.filter(item => item.value > 0).map((item, index) => <div key={item.name}><i style={{ background: colors[index % colors.length] }} /><span>{item.name}</span><strong>{unit === "money" ? rupiah(item.value) : number(item.value)}</strong></div>)}</div></div>;
}

function MonthBars({ values, second, secondLabel }: { values: number[]; second?: number[]; secondLabel?: string }) {
  const max = Math.max(1, ...values, ...(second ?? []));
  return <div className={styles.monthBars} role="img" aria-label="Grafik batang bulanan">{months.map((month, i) => <div key={month} className={styles.monthItem}><div className={styles.monthColumns}>
    <div className={styles.monthColumn}><strong>{values[i] ? number(values[i]) : ""}</strong><i style={{ height: `${values[i] / max * 100}%` }} title={`${month}: ${number(values[i])}`} /></div>
    {second ? <div className={`${styles.monthColumn} ${styles.secondary}`}><strong>{second[i] ? number(second[i]) : ""}</strong><i style={{ height: `${second[i] / max * 100}%` }} title={`${secondLabel}: ${number(second[i])}`} /></div> : null}
  </div><small>{month}</small></div>)}</div>;
}

function ScopeComparison({ request, certificate }: { request: Value[]; certificate: Value[] }) {
  const max = Math.max(1, ...request.map(item => item.value));
  return <div className={styles.compare}>{request.map(item => {
    const issued = certificate.find(row => row.name === item.name)?.value ?? 0;
    return <div className={styles.compareRow} key={item.name}><span>{item.name}</span><div><i style={{ width: `${item.value / max * 100}%` }} /><b style={{ width: `${issued / max * 100}%` }} /></div><strong>{number(item.value)} / {number(issued)}</strong></div>;
  })}</div>;
}

function ScopeMonthChart({ items }: { items: ScopeMonth[] }) {
  const max = Math.max(1, ...months.map((_, i) => items.reduce((total, item) => total + item.months[i], 0)));
  return <div className={styles.scopeMonthChart}>{months.map((month, i) => <div key={month} className={styles.scopeMonthCell}>
    <div className={styles.scopeMonthTrack}>{items.map((item, index) => item.months[i] ? <i key={item.name} title={`${month} · ${item.name}: ${number(item.months[i])}`} style={{ height: `${item.months[i] / max * 100}%`, background: colors[index % colors.length] }} /> : null)}</div><small>{month}</small>
  </div>)}</div>;
}

function CustomerSplit({ data }: { data: MRQData }) {
  const rows = data.certificateByScope;
  const max = Math.max(1, ...rows.map(row => row.value));
  return <div className={styles.splitBars}>{rows.map(row => {
    const values = data.customerTypes[row.name] ?? {};
    return <div className={styles.splitRow} key={row.name}><span>{row.name}</span><div style={{ width: `${row.value / max * 100}%` }}>
      {(["Eksternal", "Internal/antar lab", "Tidak diketahui"] as const).map((key, index) => values[key] ? <i key={key} title={`${key}: ${number(values[key])}`} style={{ width: `${values[key] / Math.max(row.value, 1) * 100}%`, background: colors[index] }} /> : null)}
    </div><strong>{number(row.value)}</strong></div>;
  })}</div>;
}

// Diagram coordinates are schematic province representatives, not precise sites.
const provincePoints: Record<string, [number, number]> = {
  Aceh: [98, 5], "Sumatera Utara": [99, 2.5], "Sumatera Barat": [100.5, -0.8],
  Riau: [102, 0.5], "Kepulauan Riau": [104, 1], Jambi: [103.5, -1.6],
  Bengkulu: [102.3, -3.8], "Sumatera Selatan": [104, -3.3], Lampung: [105, -5],
  "Bangka Belitung": [107.5, -2.5], Banten: [106, -6.2], "DKI Jakarta": [106.8, -6.2],
  "Jawa Barat": [107.5, -6.9], "Jawa Tengah": [110, -7.2], "DI Yogyakarta": [110.4, -7.8],
  "Jawa Timur": [112.7, -7.5], Bali: [115.1, -8.4], "Nusa Tenggara Barat": [117, -8.5],
  "Nusa Tenggara Timur": [122, -9.4], "Kalimantan Barat": [110, 0], "Kalimantan Tengah": [113, -1.5],
  "Kalimantan Selatan": [115, -3], "Kalimantan Timur": [117, 0], "Kalimantan Utara": [117, 3],
  "Sulawesi Utara": [125, 1], Gorontalo: [123, 0.6], "Sulawesi Tengah": [121, -1.5],
  "Sulawesi Selatan": [120, -4.3], "Sulawesi Tenggara": [122.7, -4], "Sulawesi Barat": [119, -2.5],
  Maluku: [128, -3.5], "Maluku Utara": [128, 0.5], "Papua Barat Daya": [131, -1],
  "Papua Barat": [133, -2], "Papua Tengah": [136, -3.5], "Papua Pegunungan": [138, -4],
  "Papua Selatan": [139, -7], Papua: [141, -3],
};

function ProvinceMap({ items }: { items: Value[] }) {
  const plot = items.filter(item => provincePoints[item.name]);
  const max = Math.max(1, ...plot.map(item => item.value));
  return <div className={styles.mapBox} role="img" aria-label="Peta skematis sebaran order pada provinsi yang dapat dikenali dari alamat">
    <div className={styles.mapGrid}><span>SUMATERA</span><span>JAWA</span><span>KALIMANTAN</span><span>SULAWESI</span><span>PAPUA</span></div>
    {plot.map(item => {
      const [lon, lat] = provincePoints[item.name];
      return <div key={item.name} className={styles.mapDot} style={{ left: `${(lon - 94) / 48 * 100}%`, top: `${(7 - lat) / 19 * 100}%`, width: `${9 + Math.sqrt(item.value / max) * 32}px`, height: `${9 + Math.sqrt(item.value / max) * 32}px` }} title={`${item.name}: ${number(item.value)}`}><span>{item.name}: {number(item.value)}</span></div>;
    })}
  </div>;
}

function StaffBars({ people, quarter }: { people: Person[]; quarter?: number }) {
  const values = people.map(person => ({ name: person.name, value: quarter === undefined ? person.total : person.quarterly[quarter] })).filter(item => item.value > 0);
  return <Bars items={values} />;
}

export default function MRQDashboard() {
  const [data, setData] = useState<MRQData | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/analytics/mrq-dashboard", { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { if (!response.ok) throw new Error("API tidak tersedia"); return response.json() as Promise<MRQData>; })
      .then(setData)
      .catch(cause => { if (cause.name !== "AbortError") setError("Ringkasan MRQ belum dapat dimuat."); });
    return () => controller.abort();
  }, []);
  if (error) return <section className={styles.section}><p role="alert">{error}</p></section>;
  if (!data) return <section className={styles.section}><p>Memuat diagram MRQ…</p></section>;

  return <section className={styles.section} aria-labelledby="mrq-title">
    <div className={styles.intro}><div><span className={styles.eyebrow}>LABORATORIUM MASSA DAN BESARAN TERKAIT · 2026</span><h2 id="mrq-title">Kinerja MRQ</h2><p>Seluruh jenis diagram pada laporan MRQ disusun ulang dari baris data saat ini. Tanggal acuan tiap kelompok mengikuti ketersediaan sumber.</p></div><div className={styles.cutoffs}><span>Permohonan sampai <strong>{shortDate(data.requestThrough)}</strong></span><span>Sertifikat sampai <strong>{shortDate(data.certificateThrough)}</strong></span><span>Aktivitas sampai <strong>{shortDate(data.activityThrough)}</strong></span></div></div>
    <div className={styles.grid}>
      <Chart title="PNBP MRQ" note="Indikasi dari tagihan unik bernilai positif dengan tanggal bayar, bukan laporan realisasi kas resmi."><Donut items={data.paidBillingByScope} unit="money" /></Chart>
      <Chart title="Order MRQ" note="Satu baris permohonan sumber dihitung satu kali; kategori memakai status analitik terkini."><Donut items={data.requestStatus} /></Chart>
      <Chart title="PNBP per Sublingkup" note="Sublingkup diturunkan dari nama layanan pada katalog."><Bars items={data.paidBillingByScope} unit="money" /></Chart>
      <Chart title="Grand Total (Rp.)" note={`${number(data.paidBillingCount)} kode/baris tagihan unik bertanggal bayar pada 2026.`}><div className={styles.grandTotal}>{rupiah(data.paidBillingTotal)}</div></Chart>
      <Chart title="Insitu" note={`Sumber menandai ${number(data.insituKnown)} permohonan insitu. Baris lainnya tidak diberi nilai false oleh sumber.`}><Bars items={data.insituByScope} /></Chart>
      <Chart title="Jumlah Sertifikat" note="Tanggal pengesahan 2026; satu nomor sertifikat dihitung sekali."><div className={styles.metric}>{number(data.certificateTotal)} <small>sertifikat</small></div><Bars items={data.certificateByScope} /></Chart>
      <Chart title="Internal vs Eksternal" note="Kategori internal dan antarlaboratorium digabung. Kategori tak diketahui tetap ditampilkan."><CustomerSplit data={data} /><div className={styles.key}><span><i style={{ background: colors[0] }} /> Eksternal</span><span><i style={{ background: colors[1] }} /> Internal/antar lab</span><span><i style={{ background: colors[2] }} /> Tidak diketahui</span></div></Chart>
    </div>

    <div className={styles.subheading}><span>ALUR LAYANAN</span><h2>Permohonan, sertifikat, dan pelanggan</h2></div>
    <div className={styles.grid}>
      <Chart title="Daftar per Bulan" note="Tanggal daftar permohonan pada 2026."><MonthBars values={data.requestMonthly} /></Chart>
      <Chart title="Daftar vs. Sertifikat" note="Sumbu batang membandingkan permohonan tahun daftar dengan sertifikat tahun pengesahan; kelompok ini berbeda kohort."><div className={styles.key}><span><i style={{ background: colors[0] }} /> Daftar</span><span><i style={{ background: colors[1] }} /> Sertifikat</span></div><ScopeComparison request={data.requestByScope} certificate={data.certificateByScope} /></Chart>
      <Chart title="Jumlah Sertifikat per Bulan" note="Tanggal pengesahan pada 2026."><MonthBars values={data.certificateMonthly} /></Chart>
      <Chart title="Jumlah Sertifikat per Bulan (Pembagian Sublingkup)" note="Tiap warna mewakili satu sublingkup; arah tumpukan memperlihatkan komposisi bulanan." wide><ScopeMonthChart items={data.certificateScopeMonth} /><div className={styles.key}>{data.certificateScopeMonth.map((item, i) => <span key={item.name}><i style={{ background: colors[i % colors.length] }} /> {item.name}</span>)}</div></Chart>
      <Chart title="Top PNBP Terbesar" note="Jumlah nilai tagihan bertanggal bayar menurut penulisan nama pemilik pada sumber."><Bars items={data.topPaidCustomers} unit="money" /></Chart>
      <Chart title="Top Order Terbanyak" note="Nama pemilik belum disatukan lintas variasi ejaan."><Bars items={data.topOrderCustomers} /></Chart>
    </div>

    <div className={styles.subheading}><span>SEBARAN WILAYAH</span><h2>Order per provinsi se-Indonesia</h2></div>
    <div className={styles.grid}>
      <Chart title="Order Per Provinsi Se-Indonesia" note={`Hanya ${number(data.provinceKnown)} dari ${number(data.requestTotal)} alamat (${Math.round(data.provinceKnown / Math.max(data.requestTotal, 1) * 100)}%) menyebut nama provinsi secara eksplisit. ${number(data.provinceUnknown)} belum terpetakan.`}><Bars items={data.ordersByProvince} /></Chart>
      <Chart title="Peta Order Per Provinsi" note="Peta titik skematis berdasarkan provinsi yang tertulis pada alamat, bukan lokasi alat atau koordinat pemohon."><ProvinceMap items={data.ordersByProvince} /></Chart>
    </div>

    <div className={styles.subheading}><span>PELAKSANAAN DAN PENYELIAAN</span><h2>Kontribusi petugas</h2><p>Satu catatan aktivitas sumber dihitung satu kali menurut tanggal kegiatannya. Angka ini berbeda dari jumlah sertifikat.</p></div>
    <div className={styles.grid}>
      <Chart title="Pelaksanaan"><StaffBars people={data.executors} /></Chart>
      <Chart title="Penyeliaan"><StaffBars people={data.supervisors} /></Chart>
      {[0, 1, 2, 3].map(q => <Chart key={`executor-${q}`} title={`Pelaksanaan TW${q + 1}`} note={q === 3 && !data.executors.some(person => person.quarterly[q]) ? "Belum ada aktivitas pada triwulan ini." : undefined}><StaffBars people={data.executors} quarter={q} /></Chart>)}
      {[0, 1, 2, 3].map(q => <Chart key={`supervisor-${q}`} title={`Penyeliaan TW${q + 1}`} note={q === 3 && !data.supervisors.some(person => person.quarterly[q]) ? "Belum ada aktivitas pada triwulan ini." : undefined}><StaffBars people={data.supervisors} quarter={q} /></Chart>)}
    </div>
    <p className={styles.footerNote}>Semua diagram menggunakan data yang tersimpan di database. Nama sublingkup merupakan aturan klasifikasi layanan dan provinsi hanya dihitung bila tertulis jelas dalam alamat. Nilai tagihan bertanggal bayar perlu rekonsiliasi dengan laporan PNBP resmi sebelum dipakai sebagai angka keuangan final.</p>
  </section>;
}

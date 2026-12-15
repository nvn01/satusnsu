"use client";

import Link from "./PortalRouting";
import { useId, useState } from "react";
import { ArrowRight } from "lucide-react";
import { useSistuRequest } from "../lib/use-sistu";
import { sistuDate } from "../lib/sistu";
import { sistuScopeHref } from "../lib/sistu-subscopes";
import { calibrationTypes, externalCalibrationStageLabel } from "../lib/sistu-calibration-workflow";
import base from "./sistu.module.css";
import styles from "./sistu-calibration-overview.module.css";

type Count = { records: number; assets: number };
type Category = "overdue" | "due90" | "later" | "yearOnly" | "unknown";
type Item = { assetId: string; assetCode: string; name: string; serial: string; function: string; hasCalibration: boolean;
  calibrationId: string; calibrationType: string; dueAt: string; dueYear: number; dueText: string; category: Category };
type Overview = { laboratoryId: string; asOf: string; dueWithinDays: number;
  assets: { active: number; draft: number; recorded: number; withoutCalibration: number };
  schedules: { total: number; uniqueAssets: number } & Record<Category, Count>;
  calibrationTypes: { total: number; uniqueAssets: number; grain: string; internal: Count; external: Count; unknown: Count };
  plans: { total: number; grouped: number; single: number; completed: number; awaitingCompletion: number;
    stages: { stage: string; count: number }[]; totalSourceMembers: number; linkedSourceMembers: number;
    unresolvedSourceMembers: number; unresolvedPlans: number; distinctLinkedAssets: number };
  itemsDeferred?: boolean; items: Item[]; itemsTruncated: boolean; notes: string[] };

const categories: { key: Category; label: string }[] = [
  { key: "overdue", label: "Melewati jadwal tercatat" }, { key: "due90", label: "Jadwal 90 hari ke depan" },
  { key: "later", label: "Lebih dari 90 hari" }, { key: "yearOnly", label: "Jadwal hanya tahun" },
  { key: "unknown", label: "Jadwal belum diketahui" },
];
const number = (value: number) => value.toLocaleString("id-ID");

export default function SistuCalibrationOverview({ lab }: { lab: string }) {
  const id = useId(), [refresh, setRefresh] = useState(0);
  const [open, setOpen] = useState(false), [requested, setRequested] = useState(false);
  const url = "/api/sistu/recalibration/overview?" + new URLSearchParams({ lab });
  const preview = useSistuRequest<Overview>(url + "&projection=preview", refresh);
  const details = useSistuRequest<Overview>(requested && preview.data?.itemsDeferred ? url : null, refresh);
  const response = details.data ? details : preview;
  const complete = response.data && response.data.assets && response.data.schedules && response.data.calibrationTypes && response.data.plans &&
    Array.isArray(response.data.items) && Array.isArray(response.data.plans.stages) && categories.every(({ key }) => response.data?.schedules[key]);
  const data = complete ? response.data : undefined;
  const error = response.error || (response.data && !complete ? "Ringkasan belum dapat dibaca. Coba muat ulang." : "");
  const [category, setCategory] = useState(""), [kind, setKind] = useState(""), [query, setQuery] = useState(""), [page, setPage] = useState(1);
  const destination = (patch: Record<string, string> = {}) => sistuScopeHref("equipment", new URLSearchParams(), { lab, ...patch });
  const records = (data?.items || []).filter(item => (!category || item.category === category) && (!kind || item.calibrationType === kind) &&
    (!query.trim() || [item.name, item.serial, item.assetCode, item.function].join(" ").toLocaleLowerCase("id-ID").includes(query.trim().toLocaleLowerCase("id-ID"))));
  const pages = Math.max(1, Math.ceil(records.length / 20)), current = Math.min(page, pages);
  const maximum = Math.max(1, ...categories.map(({ key }) => data?.schedules[key].records || 0));
  function selectCategory(value: string) { setCategory(value); setPage(1); setRequested(true); setOpen(true); }
  return <section className={styles.section} aria-labelledby={id + "-title"} data-calibration-overview>
    <div className={styles.heading}><div><h2 id={id + "-title"}>Kalibrasi & rekalibrasi</h2>
      <p>{data ? `${number(data.assets.active)} alat aktif dalam inventaris · diperiksa per ${sistuDate(data.asOf)}` : "Jadwal alat dan perkembangan proses eksternal."}</p></div>
    </div>
    {error ? <div role="alert" className={base.error}><p>{error}</p><button type="button" className={base.button} onClick={() => setRefresh(value => value + 1)}>Coba lagi</button></div> : !data ? <p role="status">Memuat ringkasan rekalibrasi…</p> : <>
      <div className={styles.grid}>
        <section className={styles.panel} aria-labelledby={id + "-schedule"}>
          <div className={styles.panelBody}><h3 id={id + "-schedule"}>Jadwal alat per lingkup</h3>
            <p className={styles.caption}>Satu alat dapat memiliki jadwal tekanan dan massa yang berbeda.</p>
            <div className={styles.bars}>{categories.map(({ key, label }) => <button key={key} type="button" className={styles.bar} data-category={key}
              aria-controls={id + "-records"} aria-expanded={open && category === key} onClick={() => selectCategory(key)}>
              <span>{label}</span><span className={styles.track} aria-hidden="true"><i style={{ width: data.schedules[key].records / maximum * 100 + "%" }} /></span>
              <strong>{number(data.schedules[key].records)}<span className={base.srOnly}> jadwal pada {number(data.schedules[key].assets)} alat</span></strong>
            </button>)}</div>
            <p className={styles.caption}>Tanggal lengkap menentukan kategori waktu. Jadwal berupa tahun atau belum diketahui ditampilkan terpisah.</p>
          </div>
          <button type="button" className={styles.footer} aria-controls={id + "-records"} aria-expanded={open} onClick={() => { setCategory(""); setKind(""); setPage(1); setRequested(true); setOpen(value => !value); }}>
            {open ? "Ringkas data jadwal" : "Lihat data jadwal"}<ArrowRight size={15} aria-hidden="true" />
          </button>
        </section>
        <section className={styles.panel} aria-labelledby={id + "-process"}>
          <div className={styles.panelBody}><h3 id={id + "-process"}>Tahap rekalibrasi eksternal</h3>
            <p className={styles.caption}>{number(data.plans.total)} rencana · satu rencana gabungan tetap dihitung sekali.</p>
            <dl className={styles.stages}>{data.plans.stages.map(({ stage, count }) => <div key={stage} data-unknown={stage === "UNKNOWN"} data-empty={count === 0}>
              <dt>{externalCalibrationStageLabel(stage)}</dt><dd>{number(count)}</dd>
            </div>)}</dl>
            <p className={styles.caption}>{number(data.plans.completed)} rencana selesai dicatat ke riwayat alat{data.plans.awaitingCompletion > 0 && ` · ${number(data.plans.awaitingCompletion)} diterima lab, belum selesai dicatat`}.</p>
          </div>
          <Link className={styles.footer} href={destination({ view: "maintenance", kind: "RECALIBRATION_PLAN" })}>Lihat data rencana<ArrowRight size={15} aria-hidden="true" /></Link>
        </section>
      </div>
      <div className={styles.context}>
        <p><strong>Jenis pelaksanaan</strong> · catatan terakhir per fungsi: {number(data.calibrationTypes.internal.records)} internal · {number(data.calibrationTypes.external.records)} eksternal · {number(data.calibrationTypes.unknown.records)} belum diketahui.</p>
        <p>{number(data.plans.linkedSourceMembers)} dari {number(data.plans.totalSourceMembers)} baris identitas sumber sudah tertaut ke inventaris{data.plans.unresolvedPlans > 0 && ` · ${number(data.plans.unresolvedPlans)} rencana masih perlu pencocokan identitas`}.</p>
      </div>
      {open && data.itemsDeferred && (details.error
        ? <div role="alert" className={base.error}>{details.error} <button type="button" className={base.button} onClick={() => setRefresh(value => value + 1)}>Coba lagi</button></div>
        : <p role="status">Memuat data jadwal…</p>)}
      {open && !data.itemsDeferred && <section id={id + "-records"} className={styles.records} aria-labelledby={id + "-records-title"}>
        <h3 id={id + "-records-title"}>Data jadwal per lingkup</h3>
        <div className={styles.filters}>
          <label>Cari alat atau lingkup<input type="search" value={query} maxLength={200} onChange={event => { setQuery(event.target.value); setPage(1); }} placeholder="Nama, nomor seri, atau lingkup" /></label>
          <label>Kategori jadwal<select value={category} onChange={event => { setCategory(event.target.value); setPage(1); }}><option value="">Semua kategori</option>{categories.map(item => <option key={item.key} value={item.key}>{item.label}</option>)}</select></label>
          <label>Jenis pelaksanaan<select value={kind} onChange={event => { setKind(event.target.value); setPage(1); }}><option value="">Semua jenis</option>{Object.entries(calibrationTypes).map(([value, label]) => <option key={value} value={value}>{label}</option>)}</select></label>
        </div>
        <p className={styles.caption} aria-live="polite">{number(records.length)} baris jadwal cocok{data.itemsTruncated ? " · hasil dibatasi 1.000 baris, buka inventaris untuk seluruh data" : ""}.</p>
        {records.length ? <><table className={styles.table}><thead><tr><th>Alat / lingkup</th><th>Jadwal berikutnya</th><th>Jenis pelaksanaan</th><th>Aksi</th></tr></thead><tbody>
          {records.slice((current - 1) * 20, current * 20).map(item => <tr key={item.assetId + ":" + (item.calibrationId || "unknown")}>
            <th scope="row"><strong>{item.name}</strong><small>{[item.serial && "SN " + item.serial, item.function || "Lingkup umum"].filter(Boolean).join(" · ")}</small></th>
            <td data-label="Jadwal berikutnya">{item.dueAt || item.dueYear ? sistuDate(item.dueAt, item.dueYear) : "Belum diketahui"}<small>{categories.find(option => option.key === item.category)?.label}</small>{!item.hasCalibration && <small>Belum ada catatan kalibrasi</small>}</td>
            <td data-label="Jenis pelaksanaan">{calibrationTypes[item.calibrationType as keyof typeof calibrationTypes] || "Belum diketahui"}</td>
            <td><Link href={destination({ asset: item.assetId, tab: "calibration" })} aria-label={"Buka kalibrasi " + item.name + (item.serial ? " SN " + item.serial : "")}>Buka alat <ArrowRight size={14} aria-hidden="true" /></Link></td>
          </tr>)}
        </tbody></table><div className={styles.pagination}><button type="button" className={base.button} disabled={current <= 1} onClick={() => setPage(current - 1)}>Sebelumnya</button><span>Halaman {current} dari {pages}</span><button type="button" className={base.button} disabled={current >= pages} onClick={() => setPage(current + 1)}>Berikutnya</button></div></> : <p className={base.empty}>Belum ada jadwal yang cocok. Ubah kategori atau kata pencarian.</p>}
      </section>}
    </>}
  </section>;
}

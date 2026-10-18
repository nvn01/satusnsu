"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { analysisPath, analysisSource, type AnalysisPage } from "../lib/analysis-pages";
import { apiFetch } from "../lib/portal-api";
import { budgetDetailHref, budgetFocus, budgetMoney, budgetNumber, budgetPercent, type BudgetReview, type BudgetOutputs } from "../lib/budget-insights";
import styles from "./budget-insights.module.css";

export default function BudgetInsights({ page, year, onYearChange }: { page: AnalysisPage; year: string; onYearChange: (year: string) => void }) {
  const router = useRouter(), option = page.charts.find(chart => chart.source.metric === "budget")!;
  const query = new URLSearchParams(Object.entries(analysisSource(option, "", "0")).map(([key, value]) => [key, String(value)]));
  query.set("group", "Kategori"); query.set("pageSize", "5");
  const queryString = query.toString();
  const roQuery = new URLSearchParams({ year });
  if (option.source.directorate !== undefined) roQuery.set("directorate", String(option.source.directorate));
  const roQueryString = roQuery.toString();
  const [annual, setAnnual] = useState<{ review?: BudgetReview; error?: string }>();
  const [snapshot, setSnapshot] = useState<{ query: string; data?: BudgetOutputs; error?: string }>();
  const [revision, setRevision] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/analytics/budget-outputs?" + roQueryString, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Tabel RO belum dapat dimuat."); return body as BudgetOutputs; })
      .then(data => setSnapshot({ query: roQueryString, data }))
      .catch(error => { if (error.name !== "AbortError") setSnapshot({ query: roQueryString, error: error.message }); });
    return () => controller.abort();
  }, [roQueryString, revision]);
  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/table-view?" + queryString, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Rekap PNBP belum dapat dimuat."); if (!body.budgetReview) throw new Error("Rekap PNBP belum tersedia."); return body.budgetReview as BudgetReview; })
      .then(review => setAnnual({ review }))
      .catch(error => { if (error.name !== "AbortError") setAnnual({ error: error.message }); });
    return () => controller.abort();
  }, [queryString, revision]);

  const choose = (value: string) => {
    onYearChange(value);
    const params = new URLSearchParams({ year: value });
    if (option.source.directorate !== undefined) params.set("directorate", String(option.source.directorate));
    router.replace(analysisPath(page) + "?" + params, { scroll: false });
  };
  const current = snapshot?.query === roQueryString ? snapshot : undefined;
  const rows = current?.data?.rows, review = annual?.review, focus = review && budgetFocus(review, year);
  const years = [...new Set(rows?.map(row => row.year) ?? [])].join(", ");
  return <section className={styles.insights} data-budget-executive="ro-v2" aria-label="Budget SNSU MRB">
    <header className={styles.heading}>
      <div><p className={styles.eyebrow}>Budget · SNSU MRB</p><h1>Serapan dan Output per Rincian Output</h1></div>
      <label>Tahun<select aria-label="Tahun Budget" value={year} onChange={event => choose(event.target.value)}><option value="0">Semua tahun</option>{page.periodYears?.map(value => <option value={value} key={value}>{value}</option>)}</select></label>
    </header>
    {rows?.length ? <>
      <div className={styles.tableHeading}><p>Rekap {years} <span>· {rows.length} rincian output</span></p><a href={"/api/analytics/budget-outputs/export?" + roQueryString} download>Ekspor tabel RO <span aria-hidden="true">↓</span></a></div>
      <table className={styles.roTable} data-budget-ro>
        <caption className={styles.srOnly}>Serapan dan Output per Rincian Output, tahun {years}. Angka mengikuti snapshot yang dilaporkan.</caption>
        <colgroup><col className={styles.labelColumn} /><col /><col /><col /><col /><col /></colgroup>
        <thead><tr>{["Rincian Output", "Pagu (Rp)", "Blokir (Rp)", "Target Output", "Serapan", "Realisasi Output"].map(label => <th scope="col" key={label}>{label}</th>)}</tr></thead>
        <tbody>{rows.map(row => <tr key={row.id} data-ro={row.roNumber} data-source-id={row.id}>
          <th scope="row"><span className={styles.roNumber}>RO {row.roNumber}{years.includes(",") ? ` · ${row.year}` : ""}</span><span>{row.label}</span></th>
          <td data-label="Pagu (Rp)" className={styles.numeric}>{row.pagu === null ? "–" : budgetNumber(row.pagu)}</td>
          <td data-label="Blokir (Rp)" className={styles.numeric} data-value={row.blocked ?? "unknown"}>{row.raw["Blokir (Rp)"]}</td>
          <td data-label="Target Output">{row.raw["Target Output"]}</td>
          <td data-label="Serapan" className={styles.reported}>{row.raw.Serapan}</td>
          <td data-label="Realisasi Output" className={styles.reported}>{row.raw["Realisasi Output"]}</td>
        </tr>)}</tbody>
      </table>
      <div className={styles.source}>
        <p>Rekap Bu Dyah melalui Pak Ian · Tahun 2026 · Cutoff data belum dicantumkan.</p>
        <p>Tanda “–” mengikuti sumber dan tidak berarti nol. Persentase mengikuti angka yang dilaporkan.</p>
        <details><summary>Sumber dan keterangan angka</summary><div className={styles.provenance}>
          <p>Tabel berasal dari gambar yang diteruskan pada 15 Oktober 2026, kemudian dicatat ke database. Tanggal pesan bukan cutoff data. Pembagi serapan dan kode RO resmi belum dipastikan.</p>
          <p>Realisasi RO3 dilaporkan hanya sebagai 0%; jumlah set yang terealisasi belum disebutkan. Persentase output tidak dihitung ulang dari target dan jumlah aktual. Nominal belanja tidak diturunkan dari persen serapan.</p>
          <p>Snapshot ini terpisah dari rekap anggaran dan pemasukan PNBP. Hubungan RO dengan pemeliharaan atau sertifikat belum dipetakan.</p>
          <dl>{rows.map(row => <div key={row.id}><dt>RO {row.roNumber}</dt><dd>Baris gambar {row.row} · ID impor {row.id}</dd></div>)}</dl>
          <p className={styles.checksum}>SHA256 gambar: {rows[0].imageSha256}</p>
        </div></details>
      </div>
    </> : <div className={styles.empty} role={current?.error ? "alert" : "status"}>
      <p>{current?.error ?? (rows ? `Tabel RO untuk ${year === "0" ? "periode ini" : year} belum tersedia.` : "Memuat tabel RO…")}</p>
      {rows && <><p>Snapshot yang tersedia saat ini adalah tahun 2026.</p><button onClick={() => choose("2026")} type="button">Lihat tabel 2026</button></>}
      {current?.error && <button onClick={() => setRevision(value => value + 1)} type="button">Coba lagi</button>}
    </div>}
    <details className={styles.pnbp} data-budget-pnbp>
      <summary><span>Anggaran bersumber PNBP<small>Rekap pagu dan penggunaan 2022–2026</small></span></summary>
      <div className={styles.pnbpBody}>
        <p className={styles.note}>Rekap tahunan ini memakai sumber tersendiri dan belum mencakup seluruh anggaran direktorat.</p>
        {review ? <>
          {focus?.pairState === "complete" && focus.usagePercent !== null && focus.remainder !== null && <p className={styles.pnbpCalculation}>{focus.year}: penggunaan <strong>{budgetPercent(focus.usagePercent)}</strong> dari pagu; selisih aritmetis <strong>{budgetMoney(focus.remainder)}</strong>. Selisih ini bukan saldo kas.</p>}
          <div className={styles.annualScroll} tabIndex={0} aria-label="Tabel riwayat anggaran PNBP">
            <table className={styles.annualTable}><caption className={styles.srOnly}>Pagu dan penggunaan anggaran bersumber PNBP per tahun</caption><thead><tr><th scope="col">Tahun</th><th scope="col">Pagu</th><th scope="col">Penggunaan</th></tr></thead><tbody>{review.years.map(row => <tr key={row.year} data-selected={row.year === year}><th scope="row">{row.year}</th><td><Link href={budgetDetailHref(page, row.year, "Pagu")}>{row.paguSources.length > 1 ? "Perlu konfirmasi" : budgetMoney(row.pagu)}</Link></td><td><Link href={budgetDetailHref(page, row.year, "Penggunaan")}>{row.usageSources.length > 1 ? "Perlu konfirmasi" : budgetMoney(row.usage)}</Link></td></tr>)}</tbody></table>
          </div>
          <p className={styles.note}>Nilai belum diisi tidak berarti Rp 0. Rekap Excel MRB · Rekap PNBP · kolom E/F. Cutoff resmi dan rincian bulanan belum tersedia.</p>
        </> : <p role={annual?.error ? "alert" : "status"}>{annual?.error ?? "Memuat rekap PNBP…"}</p>}
        {annual?.error && <button onClick={() => setRevision(value => value + 1)} type="button">Coba lagi</button>}
        <Link className={styles.detailLink} href={budgetDetailHref(page, year)}>{year === "0" ? "Rincian PNBP seluruh tahun & ekspor" : `Rincian PNBP ${year} & ekspor`}</Link>
      </div>
    </details>
  </section>;
}

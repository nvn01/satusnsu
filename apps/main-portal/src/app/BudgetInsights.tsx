"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { analysisPath, analysisSource, type AnalysisPage } from "../lib/analysis-pages";
import { apiFetch } from "../lib/portal-api";
import { budgetDetailHref, budgetFocus, budgetMoney, budgetNumber, budgetOutputFocus, budgetPercent, budgetReportedPercent, budgetRoUsageEstimate, budgetVisibleYears, type BudgetReview, type BudgetOutputs } from "../lib/budget-insights";
import { AnnualBudgetPlot } from "./BudgetPlots";
import styles from "./budget-insights.module.css";

export default function BudgetInsights({ page, year, onYearChange }: { page: AnalysisPage; year: string; onYearChange: (year: string) => void }) {
  const router = useRouter(), option = page.charts.find(chart => chart.source.metric === "budget")!;
  const query = new URLSearchParams(Object.entries(analysisSource(option, "", "0")).map(([key, value]) => [key, String(value)]));
  query.set("group", "Kategori"); query.set("pageSize", "5");
  const queryString = query.toString(), roQuery = new URLSearchParams({ year });
  if (option.source.directorate !== undefined) roQuery.set("directorate", String(option.source.directorate));
  const roQueryString = roQuery.toString();
  const [annual, setAnnual] = useState<{ review?: BudgetReview; error?: string }>();
  const [snapshot, setSnapshot] = useState<{ query: string; data?: BudgetOutputs; error?: string }>();
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/analytics/budget-outputs?" + roQueryString, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Snapshot RO belum dapat dimuat."); return body as BudgetOutputs; })
      .then(data => { if (!controller.signal.aborted) setSnapshot({ query: roQueryString, data }); })
      .catch(error => { if (!controller.signal.aborted) setSnapshot({ query: roQueryString, error: error.message }); });
    return () => controller.abort();
  }, [roQueryString, revision]);
  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/table-view?" + queryString, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Rekap PNBP belum dapat dimuat."); if (!body.budgetReview) throw new Error("Rekap PNBP belum tersedia."); return body.budgetReview as BudgetReview; })
      .then(review => { if (!controller.signal.aborted) setAnnual({ review }); })
      .catch(error => { if (!controller.signal.aborted) setAnnual({ error: error.message }); });
    return () => controller.abort();
  }, [queryString, revision]);
  const choose = (value: string) => {
    onYearChange(value);
    const params = new URLSearchParams({ year: value });
    if (option.source.directorate !== undefined) params.set("directorate", String(option.source.directorate));
    router.replace(analysisPath(page) + "?" + params, { scroll: false });
  };
  const current = snapshot?.query === roQueryString ? snapshot : undefined;
  const rows = current?.data ? budgetOutputFocus(current.data.rows, year) : undefined;
  const review = annual?.review, focus = review && budgetFocus(review, year), snapshotYear = rows?.[0]?.year;
  const visibleYears = review ? budgetVisibleYears(review.years, year) : [];
  const estimate = budgetRoUsageEstimate(visibleYears.find(row => row.year === "2026"), rows ?? []);
  return <section className={styles.insights} data-budget-executive="insight-v4" aria-label="Budget SNSU MRB">
    <header className={styles.heading}><div><h1>Anggaran</h1><p>SNSU MRB · {year === "0" ? "Seluruh tahun tersedia" : `Tahun ${year}`}</p></div><label>Tahun<select aria-label="Tahun Budget" value={year} onChange={event => choose(event.target.value)}><option value="0">Semua tahun</option>{page.periodYears?.map(value => <option value={value} key={value}>{value}</option>)}</select></label></header>
    <section className={styles.history} data-budget-pnbp aria-label="Anggaran bersumber PNBP">
      <h2>Anggaran bersumber PNBP</h2>
      <div className={styles.historyBody}>
        {review ? <>
          {estimate && <p className={styles.historyFinding}>Estimasi penggunaan {estimate.year}: <strong>{budgetMoney(estimate.usage)}</strong> atau <strong>{budgetPercent(estimate.usagePercent)}</strong> dari pagu PNBP.</p>}
          {!estimate && focus?.pairState === "complete" && focus.usagePercent !== null && <p className={styles.historyFinding}>{focus.year}: penggunaan <strong>{budgetMoney(focus.usage)}</strong> atau <strong>{budgetPercent(focus.usagePercent)}</strong> dari pagu.</p>}
          {!estimate && year !== "0" && focus?.usage === null && <p className={styles.historyFinding}>{year === "2026" && !current ? "Memuat RO untuk estimasi penggunaan 2026…" : `Penggunaan ${year} belum tersedia pada rekap PNBP.`}</p>}
          {visibleYears.length ? <AnnualBudgetPlot rows={visibleYears} estimate={estimate} /> : <p className={styles.note}>Rekap anggaran {year} belum tersedia.</p>}
          {estimate && <p className={styles.estimateNote} data-budget-estimate>Estimasi RO1–RO2: pagu masing-masing RO × persentase serapan yang dilaporkan. RO3 tidak termasuk. Persentase sumber dibulatkan; nominal penggunaan ini merupakan estimasi.</p>}
          <p className={styles.note}>Sumber pagu/penggunaan tercatat: Rekap PNBP, kolom E/F. Nilai kosong tetap belum diisi. Cutoff resmi belum tersedia.</p>
        </> : <p role={annual?.error ? "alert" : "status"}>{annual?.error ?? "Memuat anggaran PNBP…"}</p>}
        {annual?.error && <button onClick={() => setRevision(value => value + 1)} type="button">Coba lagi</button>}
        <Link className={styles.detailLink} href={budgetDetailHref(page, year)}>{year === "0" ? "Rincian dan ekspor sumber PNBP seluruh tahun" : `Rincian dan ekspor sumber PNBP ${year}`}</Link>{!estimate && focus?.pairState === "complete" && <Link className={styles.detailLink} href={budgetDetailHref(page, focus.year, "Penggunaan")}>Data penggunaan {focus.year}</Link>}
      </div>
    </section>
    {rows?.length ? <details className={styles.detail} data-budget-ro-detail key={"ro-" + year} open>
      <summary>Rincian RO dan sumber</summary>
      <div className={styles.tableHeading}><p>Snapshot {snapshotYear} · {rows.length} RO</p><a href={"/api/analytics/budget-outputs/export?" + roQueryString} download>Ekspor tabel RO</a></div>
        <table className={styles.roTable} data-budget-ro><caption className={styles.srOnly}>Serapan dan output per rincian output, snapshot {snapshotYear}</caption><colgroup><col className={styles.labelColumn} /><col /><col /><col /><col /><col /></colgroup><thead><tr>{["Rincian Output", "Pagu (Rp)", "Blokir (Rp)", "Target Output", "Serapan", "Realisasi Output"].map(label => <th scope="col" key={label}>{label}</th>)}</tr></thead><tbody>{rows.map(row => <tr key={row.id} data-ro={row.roNumber} data-source-id={row.id}><th scope="row">RO {row.roNumber} · {row.label}</th><td data-label="Pagu (Rp)">{row.pagu === null ? "–" : budgetNumber(row.pagu)}</td><td data-label="Blokir (Rp)" data-value={row.blocked ?? "unknown"}>{row.raw["Blokir (Rp)"]}</td><td data-label="Target Output">{row.raw["Target Output"]}</td><td data-label="Serapan">{row.raw.Serapan}</td><td data-label="Realisasi Output">{row.raw["Realisasi Output"]}</td></tr>)}</tbody></table>
      {estimate && <div className={styles.estimateDetail}><h3>Dasar estimasi penggunaan PNBP {estimate.year}</h3>{estimate.items.map(item => <p key={item.roNumber}>RO{item.roNumber}: {budgetMoney(item.pagu)} × {budgetReportedPercent(item.percent)} = {budgetMoney(item.usage)}.</p>)}<p>Total sebelum pembulatan tampilan: {budgetNumber(estimate.usage, 2)} rupiah. Menggunakan asumsi pagu penuh RO1–RO2 sesuai konfirmasi pengguna 19 Oktober 2026.</p><p>Ekspor sumber PNBP tetap memuat nilai Excel asli; estimasi RO ditampilkan pada halaman ini.</p></div>}
      <div className={styles.source}><p>Rekap Bu Dyah melalui Pak Ian · Gambar diteruskan 15 Oktober 2026. Tanggal pesan bukan cutoff data. Tahun 2026 dikonfirmasi pengguna. Tanda “–” pada blokir RO3 berarti belum dicantumkan; jumlah aktual set belum tersedia.</p><p>Persentase output 67%/96% mengikuti laporan. Kode RO resmi dan hubungan dengan pemeliharaan/sertifikat belum dipetakan. Label “Penyidikan” mengikuti sumber.</p><p>{rows.map(row => `RO ${row.roNumber}: ID impor ${row.id}, baris gambar ${row.row}`).join(" · ")}</p><p className={styles.checksum}>SHA256 gambar: {rows[0].imageSha256}</p></div>
    </details> : <div className={styles.empty} role={current?.error ? "alert" : "status"}><p>{current?.error ?? (rows ? `Snapshot RO untuk ${year === "0" ? "periode ini" : year} belum tersedia.` : "Memuat rincian RO…")}</p>{rows && <button onClick={() => choose("2026")} type="button">Lihat RO 2026</button>}{current?.error && <button onClick={() => setRevision(value => value + 1)} type="button">Coba lagi</button>}</div>}
  </section>;
}

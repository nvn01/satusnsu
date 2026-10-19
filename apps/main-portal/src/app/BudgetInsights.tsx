"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { analysisPath, analysisSource, type AnalysisPage } from "../lib/analysis-pages";
import { apiFetch } from "../lib/portal-api";
import { budgetDetailHref, budgetFocus, budgetMoney, budgetNumber, budgetOutputFocus, budgetOutputSummary, budgetPercent, type BudgetReview, type BudgetOutputs } from "../lib/budget-insights";
import { AllocationPlot, AnnualBudgetPlot, OutputPlot } from "./BudgetPlots";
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
  const summary = budgetOutputSummary(rows ?? []), leader = summary.leaders.length === 1 ? summary.leaders[0] : undefined;
  const review = annual?.review, focus = review && budgetFocus(review, year), snapshotYear = rows?.[0]?.year;
  const infrastructure = rows?.find(row => row.roNumber === 3);
  return <section className={styles.insights} data-budget-executive="insight-v3" aria-label="Budget SNSU MRB">
    <header className={styles.heading}><div><h1>Anggaran dan capaian output</h1><p>SNSU MRB · {snapshotYear ? `Snapshot RO ${snapshotYear} · ${rows!.length} rincian output` : year === "0" ? "Seluruh tahun tersedia" : `Tahun ${year}`}</p></div><label>Tahun<select aria-label="Tahun Budget" value={year} onChange={event => choose(event.target.value)}><option value="0">Semua tahun</option>{page.periodYears?.map(value => <option value={value} key={value}>{value}</option>)}</select></label></header>
    {rows?.length ? <>
      <section className={styles.finding} aria-label="Temuan alokasi RO"><h2>{leader && summary.leaderShare !== null ? `${budgetNumber(summary.leaderShare, 1)}% pagu dari ${rows.length} RO berada pada RO ${leader.roNumber}` : "Alokasi pagu per rincian output"}</h2><p>{leader && <>{budgetMoney(leader.pagu)} untuk {leader.label}. </>}Total pagu pada {rows.length} RO: <strong>{budgetMoney(summary.total)}</strong>.</p></section>
      <div className={styles.canvas}>
        <article><h2>Pagu dan blokir per RO</h2><AllocationPlot rows={rows} /><p className={styles.note}>Blokir diketahui pada {summary.knownBlocked} dari {rows.length} RO. Tanda “–” pada sumber bukan nol.</p></article>
        <article><h2>Serapan dan capaian output per RO</h2><OutputPlot rows={rows} /><p className={styles.note}>Persentase mengikuti laporan. Satuan produk, sertifikat, dan set dibaca per RO.</p></article>
      </div>
      <p className={styles.context}>{infrastructure?.absorptionPercent === 0 && infrastructure.outputPercent === 0 && <>RO 3: serapan dan capaian output dilaporkan 0%; {infrastructure.actualCount === null && "jumlah aktual set belum dicantumkan. "}</>}Cutoff dan pembagi serapan belum dicantumkan, sehingga kecepatan pelaksanaan belum dapat dinilai.</p>
      <details className={styles.detail} data-budget-ro-detail key={"ro-" + year}>
        <summary>Rincian RO dan sumber</summary>
        <div className={styles.tableHeading}><p>Snapshot {snapshotYear} · {rows.length} RO</p><a href={"/api/analytics/budget-outputs/export?" + roQueryString} download>Ekspor tabel RO</a></div>
        <table className={styles.roTable} data-budget-ro><caption className={styles.srOnly}>Serapan dan output per rincian output, snapshot {snapshotYear}</caption><colgroup><col className={styles.labelColumn} /><col /><col /><col /><col /><col /></colgroup><thead><tr>{["Rincian Output", "Pagu (Rp)", "Blokir (Rp)", "Target Output", "Serapan", "Realisasi Output"].map(label => <th scope="col" key={label}>{label}</th>)}</tr></thead><tbody>{rows.map(row => <tr key={row.id} data-ro={row.roNumber} data-source-id={row.id}><th scope="row">RO {row.roNumber} · {row.label}</th><td data-label="Pagu (Rp)">{row.pagu === null ? "–" : budgetNumber(row.pagu)}</td><td data-label="Blokir (Rp)" data-value={row.blocked ?? "unknown"}>{row.raw["Blokir (Rp)"]}</td><td data-label="Target Output">{row.raw["Target Output"]}</td><td data-label="Serapan">{row.raw.Serapan}</td><td data-label="Realisasi Output">{row.raw["Realisasi Output"]}</td></tr>)}</tbody></table>
        <div className={styles.source}><p>Rekap Bu Dyah melalui Pak Ian · Gambar diteruskan 15 Oktober 2026. Tanggal pesan bukan cutoff data. Tahun 2026 dikonfirmasi pengguna.</p><p>Persentase output67%/96% tidak dihitung ulang. Nominal belanja tidak diturunkan dari persen serapan. Kode RO resmi dan hubungan dengan pemeliharaan/sertifikat belum dipetakan. Label “Penyidikan” mengikuti sumber.</p><p>{rows.map(row => `RO ${row.roNumber}: ID impor ${row.id}, baris gambar ${row.row}`).join(" · ")}</p><p className={styles.checksum}>SHA256 gambar: {rows[0].imageSha256}</p></div>
      </details>
    </> : <div className={styles.empty} role={current?.error ? "alert" : "status"}><p>{current?.error ?? (rows ? `Snapshot RO untuk ${year === "0" ? "periode ini" : year} belum tersedia.` : "Memuat insight RO…")}</p>{rows && <><p>Data RO tersedia untuk 2026. Rekap anggaran PNBP tersedia terpisah di bawah.</p><button onClick={() => choose("2026")} type="button">Lihat RO 2026</button></>}{current?.error && <button onClick={() => setRevision(value => value + 1)} type="button">Coba lagi</button>}</div>}
    <details className={styles.history} data-budget-pnbp key={"pnbp-" + year + "-" + Boolean(rows?.length)} open={!!rows && !rows.length}>
      <summary>Anggaran bersumber PNBP <span>Riwayat pagu dan penggunaan 2022–2026</span></summary>
      <div className={styles.historyBody}><p className={styles.note}>Rekap tahunan ini memakai sumber tersendiri. Nilainya belum mencakup seluruh anggaran direktorat dan tidak dijumlahkan dengan snapshot RO.</p>
        {review ? <><p className={styles.historyFinding}>{focus?.pairState === "complete" && focus.usagePercent !== null ? <>{focus.year}: penggunaan <strong>{budgetPercent(focus.usagePercent)}</strong> dari pagu, {budgetMoney(focus.usage)} dari {budgetMoney(focus.pagu)}.</> : <>{year === "0" ? "Pasangan pagu dan penggunaan belum lengkap." : `${year}: penggunaan anggaran belum diisi, sehingga serapannya belum dapat dihitung.`}</>}</p><AnnualBudgetPlot rows={review.years} /><p className={styles.note}>Pagu diketahui pada {review.knownPagu} dari {review.years.length} tahun; penggunaan diketahui pada {review.knownUsage} tahun. Nilai kosong tidak digambar sebagai nol. Rekap Excel MRB · Rekap PNBP · kolom E/F. Cutoff resmi belum tersedia.</p></> : <p role={annual?.error ? "alert" : "status"}>{annual?.error ?? "Memuat rekap PNBP…"}</p>}
        {annual?.error && <button onClick={() => setRevision(value => value + 1)} type="button">Coba lagi</button>}
        <Link className={styles.detailLink} href={budgetDetailHref(page, year)}>{year === "0" ? "Rincian PNBP seluruh tahun dan ekspor" : `Rincian PNBP ${year} dan ekspor`}</Link>{focus?.pairState === "complete" && <Link className={styles.detailLink} href={budgetDetailHref(page, focus.year, "Penggunaan")}>Data penggunaan {focus.year}</Link>}
      </div>
    </details>
  </section>;
}

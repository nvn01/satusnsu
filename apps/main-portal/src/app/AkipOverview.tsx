"use client";

import Link from "next/link";
import { ArrowRight, FileSpreadsheet, FolderOpen, ListChecks } from "lucide-react";
import { akipDate, akipDisplayValue, akipHref, akipReviewState, akipScopeLabel, type AkipFilters, type AkipSummary, type AkipKind } from "../lib/akip";
import { akipIndicatorCoverage, akipPeriodLabel } from "../lib/akip-presentation";
import { akipPublicationInsight } from "../lib/akip-overview";
import styles from "./akip.module.css";
import AkipDailyWork from "./AkipDailyWork";

export default function AkipOverview({ summary, filters, kinds, onChanged }: { summary: AkipSummary; filters: AkipFilters; kinds: AkipKind[]; onChanged: () => void }) {
  const operational = !summary.access.aggregateOnly;
  const scopes = filters.scope ? [filters.scope] : summary.access.scopes;
  const counts = summary.counts;
  const coverage = akipIndicatorCoverage(summary.indicators), insight = akipPublicationInsight(summary.indicators);
  const hasPublishedValues = insight.withValue > 0;
  return <>
    <section className={styles.publicationState} aria-labelledby="akip-publication-heading" data-pending={counts.published === 0}>
      <div>
        <h2 id="akip-publication-heading">{counts.published === 0 ? "Capaian belum dipublikasikan" : hasPublishedValues ? "Publikasi kinerja tersedia" : "Nilai indikator terbit belum tersedia"}</h2>
        <p>{counts.published === 0 ? operational ? "Belum ada hasil yang dipublikasikan pada cakupan ini. Nilai draf tetap tersedia untuk review indikator." : "Belum ada hasil yang dipublikasikan pada organisasi dan periode pilihan." : `${counts.published.toLocaleString("id-ID")} rekaman seluruh jenis telah dipublikasikan. ${hasPublishedValues ? "Target dan realisasi mengikuti versi terbitnya." : "Belum ada nilai indikator terbit pada cakupan ini."}`}</p>
      </div>
      <Link className={styles.button} href={akipHref("indicators", filters)}>{operational ? "Periksa indikator" : "Lihat indikator"}<ArrowRight size={16} aria-hidden="true" /></Link>
    </section>

    <dl className={styles.insightStats} aria-label="Cakupan data kinerja" data-compact={!hasPublishedValues}>
      <div><dt>{coverage.uncodedRecords ? "Indikator berkode" : "Indikator PK / IKU"}</dt><dd>{coverage.indicators.toLocaleString("id-ID")}</dd><small>{coverage.records.toLocaleString("id-ID")} rekaman periode{coverage.uncodedRecords ? ` · ${coverage.uncodedRecords} tanpa kode` : ""}</small></div>
      <div><dt>Nilai indikator terbit</dt><dd>{insight.withValue.toLocaleString("id-ID")}{insight.records > 0 && <span> / {insight.records.toLocaleString("id-ID")}</span>}</dd><small>{hasPublishedValues ? `${insight.withoutValue.toLocaleString("id-ID")} rekaman belum memiliki nilai terbit` : "Rekaman indikator"}</small></div>
      {hasPublishedValues && <div><dt>Nilai terbit dengan cutoff</dt><dd>{insight.withCutoff.toLocaleString("id-ID")}<span> / {insight.withValue.toLocaleString("id-ID")}</span></dd><small>Rekaman dengan tanggal cakupan sumber</small></div>}
      <div><dt>{operational ? "Versi belum terbit" : hasPublishedValues ? "Capaian dapat ditampilkan" : "Rekaman dipublikasikan"}</dt><dd>{(operational ? counts.reviewRequired : hasPublishedValues ? insight.withAchievement : counts.published).toLocaleString("id-ID")}</dd><small>{operational || !hasPublishedValues ? "Seluruh jenis rekaman" : "Rekaman dengan capaian dari publikasi"}</small></div>
    </dl>

    {hasPublishedValues && <section className={styles.overviewInsight} aria-labelledby="akip-published-values">
      <div className={styles.sectionHead}><div><h3 id="akip-published-values">Target & realisasi yang dipublikasikan</h3><p className={styles.subtle}>Setiap baris mengikuti organisasi, periode, dan satuan indikatornya.</p></div><Link className={styles.textLink} href={akipHref("indicators", filters)}>Semua indikator<ArrowRight size={15} aria-hidden="true" /></Link></div>
        <div className={styles.tableWrap}><table className={`${styles.table} ${styles.insightTable}`}><thead><tr><th scope="col">Indikator / periode</th><th scope="col" className={styles.valueCell}>Target</th><th scope="col" className={styles.valueCell}>Realisasi terbit</th><th scope="col">Cakupan sumber</th></tr></thead><tbody>{insight.preview.map(row => <tr key={row.id}>
          <th scope="row"><span className={styles.recordTitle}>{row.title}</span><small>{row.code || "Kode belum tercatat"} · {akipScopeLabel(row.scope)} · {akipPeriodLabel(row.period, row.year)}</small>{operational && row.validationState !== "PUBLISHED" && <small>Nilai terbit dipertahankan · versi terkini {akipReviewState(row.validationState).toLocaleLowerCase("id-ID")}</small>}</th>
          <td className={styles.valueCell} data-label="Target">{akipDisplayValue(row.target ?? row.targetText, row.unit)}<small>{row.unit || "Satuan belum tercatat"}</small></td>
          <td className={styles.valueCell} data-label="Realisasi terbit">{akipDisplayValue(row.value ?? row.textValue, row.unit)}<small>{row.achievement !== null && Number.isFinite(row.achievement) ? `Capaian ${akipDisplayValue(row.achievement, "%")}` : "Capaian belum tersedia"}</small></td>
          <td data-label="Cakupan sumber">{row.sourceCutoff ? akipDate(row.sourceCutoff) : "Cutoff belum tercatat"}</td>
        </tr>)}</tbody></table></div>
        <p className={styles.sourceNote}>Menampilkan {insight.preview.length} dari {insight.withValue.toLocaleString("id-ID")} rekaman dengan nilai terbit. Nilai antarindikator dan antarperiode tidak dijumlahkan.</p>
    </section>}

    <section className={styles.overviewRegister} aria-labelledby="akip-organization-heading">
      <div className={styles.sectionHead}><div><h3 id="akip-organization-heading">Cakupan pelaporan per organisasi</h3><p className={styles.subtle}>Jumlah rekaman menunjukkan ketersediaan data pada pilihan periode ini.</p></div></div>
      <div className={styles.organizationRegister}>
        <div className={styles.organizationLabels} data-operational={operational} aria-hidden="true"><span>Organisasi</span><span>Rekaman indikator</span>{operational && <span>Versi belum terbit</span>}<span /></div>
        {scopes.map(scope => {
          const rows = summary.indicators.filter(row => row.scope === scope);
          const organization = akipIndicatorCoverage(rows);
          return <div className={styles.organizationEntry} key={scope} data-operational={operational}>
            <div><strong>{akipScopeLabel(scope)}</strong><span>{organization.indicators} indikator{organization.uncodedRecords ? ` berkode · ${organization.uncodedRecords} rekaman tanpa kode` : ""} · {organization.periods.length} periode</span>{organization.periods.length > 0 && <small className={styles.periodNames}>{organization.periods.map(period => akipPeriodLabel(period, filters.year)).join(" · ")}</small>}</div>
            <div className={styles.organizationCount}><span className={styles.visuallyHidden}>Rekaman indikator: </span><strong>{rows.length.toLocaleString("id-ID")}</strong></div>
            {operational && <div className={styles.organizationCount}><span className={styles.visuallyHidden}>Versi indikator belum terbit: </span><strong>{organization.unpublished.toLocaleString("id-ID")}</strong></div>}
            <Link href={akipHref("indicators", { ...filters, scope })}>Buka<span className={styles.visuallyHidden}> indikator {akipScopeLabel(scope)}</span><ArrowRight size={15} aria-hidden="true" /></Link>
          </div>;
        })}
      </div>
    </section>

    <nav className={styles.overviewTasks} aria-label="Bagian pekerjaan AKIP">
      {operational && <Link href={akipHref("imports", filters)}><FileSpreadsheet size={18} aria-hidden="true" /><div><strong>Impor Excel</strong><span>Periksa unggahan dan perubahan sumber.</span></div><ArrowRight size={15} aria-hidden="true" /></Link>}
      <Link href={akipHref("ro", filters)}><ListChecks size={18} aria-hidden="true" /><div><strong>Rencana & realisasi</strong><span>Kegiatan dan anggaran per RO.</span></div><ArrowRight size={15} aria-hidden="true" /></Link>
      <Link href={akipHref("evidence", filters)}><FolderOpen size={18} aria-hidden="true" /><div><strong>Data dukung</strong><span>Catatan dan bukti pelaporan.</span></div><ArrowRight size={15} aria-hidden="true" /></Link>
    </nav>
    {operational && <AkipDailyWork key={akipHref("overview",filters)} access={summary.access} filters={filters} kinds={kinds} onChanged={onChanged} />}
  </>;
}

"use client";

import Link from "next/link";
import { ArrowRight, FileSpreadsheet, FolderOpen, ListChecks } from "lucide-react";
import { akipHref, akipScopeLabel, type AkipFilters, type AkipSummary } from "../lib/akip";
import { akipIndicatorCoverage, akipPeriodLabel } from "../lib/akip-presentation";
import styles from "./akip.module.css";

export default function AkipOverview({ summary, filters }: { summary: AkipSummary; filters: AkipFilters }) {
  const operational = !summary.access.aggregateOnly;
  const scopes = filters.scope ? [filters.scope] : summary.access.scopes;
  const counts = summary.counts;
  const coverage = akipIndicatorCoverage(summary.indicators), pendingIndicators = coverage.unpublished;
  return <>
    <section className={styles.publicationState} aria-labelledby="akip-publication-heading" data-pending={operational && pendingIndicators > 0}>
      <div>
        <h2 id="akip-publication-heading">{counts.published === 0 ? "Capaian belum dipublikasikan" : "Publikasi kinerja tersedia"}</h2>
        <p>{operational ? counts.published === 0 ? "Periksa target, nilai sumber, dan bukti sebelum menetapkan capaian yang digunakan pimpinan." : "Nilai resmi tetap tersedia selama pembaruan sumber diperiksa." : counts.published === 0 ? "Capaian akan tersedia setelah Tim AKIP menyelesaikan pemeriksaan dan publikasi." : "Capaian menggunakan data yang telah diperiksa dan dipublikasikan Tim AKIP."}</p>
      </div>
      <Link className={styles.button} href={akipHref("indicators", filters)}>{operational ? "Periksa indikator" : "Lihat indikator"}<ArrowRight size={16} aria-hidden="true" /></Link>
    </section>

    <dl className={styles.overviewTotals} aria-label="Status pelaporan">
      <div><dt>{coverage.uncodedRecords ? "Indikator berkode" : "Indikator PK / IKU"}</dt><dd>{coverage.indicators.toLocaleString("id-ID")}</dd></div>
      {operational && <div><dt>Rekaman periode indikator</dt><dd>{coverage.records.toLocaleString("id-ID")}</dd></div>}
      {operational && <div><dt>Perlu review (semua jenis)</dt><dd>{counts.reviewRequired.toLocaleString("id-ID")}</dd></div>}
      <div><dt>Rekaman dipublikasikan</dt><dd>{counts.published.toLocaleString("id-ID")}</dd></div>
    </dl>

    <section className={styles.overviewRegister} aria-labelledby="akip-organization-heading">
      <div className={styles.sectionHead}><div><h3 id="akip-organization-heading">PK / IKU per organisasi</h3><p className={styles.subtle}>Buka organisasi untuk memeriksa indikator dan nilai pada periode pilihan.</p></div></div>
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
      <p className={styles.sourceNote}>{operational ? `${counts.imports.toLocaleString("id-ID")} unggahan Excel pada tahun ${filters.year}. Satu indikator dapat memiliki rekaman pada beberapa periode; jumlah rekaman bukan jumlah indikator. Status versi terbaru tidak menghapus publikasi sebelumnya.` : "Jumlah rekaman menunjukkan cakupan publikasi, bukan persentase capaian kinerja."}</p>
    </section>

    <nav className={styles.overviewTasks} aria-label="Bagian pekerjaan AKIP">
      {operational && <Link href={akipHref("imports", filters)}><FileSpreadsheet size={18} aria-hidden="true" /><div><strong>Impor Excel</strong><span>Periksa unggahan dan perubahan sumber.</span></div><ArrowRight size={15} aria-hidden="true" /></Link>}
      <Link href={akipHref("ro", filters)}><ListChecks size={18} aria-hidden="true" /><div><strong>Rencana & realisasi</strong><span>Kegiatan dan anggaran per RO.</span></div><ArrowRight size={15} aria-hidden="true" /></Link>
      <Link href={akipHref("evidence", filters)}><FolderOpen size={18} aria-hidden="true" /><div><strong>Data dukung</strong><span>Catatan dan bukti pelaporan.</span></div><ArrowRight size={15} aria-hidden="true" /></Link>
    </nav>
  </>;
}

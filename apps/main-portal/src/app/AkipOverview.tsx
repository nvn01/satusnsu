"use client";

import Link from "next/link";
import { ArrowRight, ClipboardCheck, FileSpreadsheet, FolderOpen, ListChecks } from "lucide-react";
import { akipHref, akipScopeLabel, type AkipFilters, type AkipSummary } from "../lib/akip";
import styles from "./akip.module.css";

export default function AkipOverview({ summary, filters }: { summary: AkipSummary; filters: AkipFilters }) {
  const operational = !summary.access.aggregateOnly;
  const scopes = filters.scope ? [filters.scope] : summary.access.scopes;
  const counts = summary.counts;
  return <>
    <div className={styles.summaryNumbers} aria-label="Status data AKIP">
      <div><span>Rekaman indikator</span><strong>{summary.indicators.length.toLocaleString("id-ID")}</strong><small>PK / IKU pada periode pilihan</small></div>
      {operational && <div><span>Belum dipublikasikan</span><strong>{counts.reviewRequired.toLocaleString("id-ID")}</strong><small>Seluruh jenis rekaman yang perlu ditinjau</small></div>}
      <div><span>Sudah dipublikasikan</span><strong>{counts.published.toLocaleString("id-ID")}</strong><small>Rekaman yang tersedia untuk pimpinan</small></div>
      {operational && <div><span>Workbook sumber</span><strong>{counts.imports.toLocaleString("id-ID")}</strong><small>Unggahan tahun {filters.year} dalam cakupan</small></div>}
    </div>

    {operational && counts.reviewRequired > 0 && <div className={styles.reviewNotice}><ClipboardCheck size={20} aria-hidden="true" /><div><strong>{counts.published === 0 ? "Data masih dalam tahap peninjauan" : "Ada pembaruan data yang perlu ditinjau"}</strong><p>Nilai dari Excel tetap menjadi nilai sumber sampai bukti dan definisinya diperiksa, lalu dipublikasikan.</p></div></div>}

    <div className={styles.overviewColumns}>
      <section className={styles.surface} aria-labelledby="akip-organization-heading">
        <div className={styles.surfaceHead}><div><h3 id="akip-organization-heading">Indikator per organisasi</h3><p>Direktorat dan deputi memiliki definisi indikator masing-masing.</p></div></div>
        <div className={styles.organizationList}>{scopes.map(scope => {
          const rows = summary.indicators.filter(row => row.scope === scope);
          const unpublished = rows.filter(row => row.validationState !== "PUBLISHED").length;
          return <Link className={styles.organizationRow} key={scope} href={akipHref("indicators", { ...filters, scope })}>
            <div><strong>{akipScopeLabel(scope)}</strong><span>{rows.length ? `${rows.length} rekaman indikator${operational ? ` · ${unpublished} versi terkini belum terbit` : " dipublikasikan"}` : operational ? "Belum ada indikator pada periode ini" : "Belum ada indikator dipublikasikan"}</span></div>
            <span className={styles.rowAction}>Lihat indikator<ArrowRight size={16} aria-hidden="true" /></span>
          </Link>;
        })}</div>
      </section>

      <section className={styles.surface} aria-labelledby="akip-work-heading">
        <div className={styles.surfaceHead}><div><h3 id="akip-work-heading">{operational ? "Lanjutkan pekerjaan" : "Lihat publikasi lainnya"}</h3><p>{operational ? "Pilih bagian sesuai data yang akan dikelola." : "Data tersedia setelah proses review dan publikasi."}</p></div></div>
        <div className={styles.workLinks}>
          {operational && <Link href={akipHref("imports", filters)}><FileSpreadsheet size={19} aria-hidden="true" /><div><strong>Impor Excel</strong><span>Periksa file baru atau lanjutkan unggahan sebelumnya.</span></div><ArrowRight size={16} aria-hidden="true" /></Link>}
          <Link href={akipHref("ro", filters)}><ListChecks size={19} aria-hidden="true" /><div><strong>Rencana & realisasi</strong><span>Kegiatan dan anggaran per Rincian Output.</span></div><ArrowRight size={16} aria-hidden="true" /></Link>
          <Link href={akipHref("evidence", filters)}><FolderOpen size={19} aria-hidden="true" /><div><strong>Data dukung</strong><span>Catatan kegiatan dan bukti pelaporan.</span></div><ArrowRight size={16} aria-hidden="true" /></Link>
        </div>
      </section>
    </div>
    {operational && <p className={styles.workflowNote}><strong>Alur kerja</strong><span>Unggah Excel</span><ArrowRight size={13} aria-hidden="true" /><span>Periksa draf & bukti</span><ArrowRight size={13} aria-hidden="true" /><span>Verifikasi & publikasikan</span></p>}
  </>;
}

"use client";
import { WidgetTile } from "./DashboardSettings";

import { useEffect, useState } from "react";
import { analysisDetailPath, type AnalysisPage } from "../lib/analysis-pages";
import { directorDetailPath, directorPeriodSource } from "../lib/director-period";
import { apiFetch } from "../lib/portal-api";
import { withServiceContext } from "../lib/service-subscopes";
import { backlogAgeOption, backlogAgeScope, backlogAgeScopes, backlogStatusOption, backlogV2Metric, type BacklogMassaReview } from "../lib/service-backlog";
import { serviceStandardDate as sourceDate } from "../lib/service-standards";
import InsightWidget from "./InsightWidget";
import styles from "./analysis-detail.module.css";

const count = (value: number) => value.toLocaleString("id-ID");

export default function BacklogMassaInsight({ page, year, unifiedYear, serviceContext, widgets }: { widgets: string[]; page: AnalysisPage; year: string; unifiedYear: boolean; serviceContext?: Record<string,string> }) {
  const query = new URLSearchParams({ view: "services", metric: backlogV2Metric, directorate: "mrb", field: "massa",
    ...directorPeriodSource(year), ...Object.fromEntries(Object.entries(serviceContext ?? {}).filter(([key])=>key === "subscope" || key === "measurement")), pageSize: "5" }).toString();
  const [result, setResult] = useState<{ key: string; data?: BacklogMassaReview; error?: string }>();
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/table-view?" + query, { cache: "no-store", signal: controller.signal })
      .then(async response => {
        const body = await response.json();
        if (!response.ok || !body.serviceBacklogReview) throw new Error(body.error ?? "Backlog Massa belum dapat dimuat.");
        if (!controller.signal.aborted) setResult({ key: query, data: body.serviceBacklogReview });
      })
      .catch(error => {
        if (!controller.signal.aborted) setResult({ key: query, error: error instanceof Error ? error.message : "Backlog Massa belum dapat dimuat." });
      });
    return () => controller.abort();
  }, [query, revision]);

  const current = result?.key === query ? result : undefined;
  const destination = unifiedYear ? directorDetailPath : analysisDetailPath;
  return (
    <section className={styles.overviewGroup} aria-labelledby="backlog-massa-title">
      <h2 id="backlog-massa-title">Backlog Massa · SPARTA</h2>
      {current?.error ? <p className={styles.cohortLabel} role="alert">{current.error} <button type="button" onClick={() => setRevision(value => value + 1)}>Coba lagi</button></p>
        : !current?.data ? <p className={styles.cohortLabel} role="status">Memuat Backlog Massa…</p>
          : !current.data.source ? <p className={styles.cohortLabel} role="status">Publikasi SPARTA belum tersedia.</p>
            : !current.data.orders ? <p className={styles.cohortLabel} role="status">Tidak ada pendaftaran Massa dalam tahun yang dipilih.</p>
              : <BacklogMassaCards widgets={widgets} review={current.data} statusHref={withServiceContext(destination(page, backlogStatusOption, "massa", year),serviceContext)}
                  ageHref={withServiceContext(destination(page, backlogAgeOption, "massa", year),serviceContext)} />}
    </section>
  );
}

export function BacklogMassaCards({ widgets, review, statusHref, ageHref }: { widgets: string[]; review: BacklogMassaReview; statusHref: string; ageHref: string }) {
  const [scope, setScope] = useState<ReturnType<typeof backlogAgeScope>>("process");
  const { source } = review;
  if (!source) return null;
  const groups = review.groups;
  const bins = review.age[scope];
  const maximum = Math.max(1, ...Object.values(review.age).flatMap(rows => rows.map(row => row.count)));
  const statusDestination = statusHref + "&" + new URLSearchParams({ backlogPublication: source.publicationId });
  const ageDestination = ageHref + "&" + new URLSearchParams({ backlogScope: scope, backlogPublication: source.publicationId });
  const metrics = [
    ["Pendaftaran", review.orders],
    ["Dalam proses", groups["Dalam proses"] ?? 0],
    ["Disahkan", groups.Disahkan ?? 0],
    ["Serah terima", groups["Serah terima"] ?? 0],
  ] as const;
  return <>
    <p className={styles.focusNote}>Revisi {source.revision} · Daftar terakhir Massa {sourceDate(source.lastMassaRegistration)} · Cutoff resmi {sourceDate(source.declaredCutoff).toLowerCase()}</p>
    <div className={styles.overviewGrid + " " + styles.smallGrid}>
      {widgets.map(id => <WidgetTile key={id} id={id}>{id === backlogStatusOption.id ? <InsightWidget key={id} title="Status pendaftaran" chart={backlogStatusOption.id} href={statusDestination}>
        <dl className={styles.insightMetrics + " " + styles.backlogMetrics}>
          {metrics.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{count(value)}</dd></div>)}
        </dl>
        <p className={styles.focusNote}>{count(groups["Batal / ditolak"] ?? 0)} batal atau ditolak{groups["Menunggu konfirmasi"] ? " · " + count(groups["Menunggu konfirmasi"]) + " menunggu konfirmasi" : ""}{groups["Status belum terpetakan"] ? " · " + count(groups["Status belum terpetakan"]) + " status belum terpetakan" : ""}.</p>
        <p className={styles.focusNote}>Pendaftaran dihitung lewat ID sumber. Definisi persentase Backlog Rate menunggu konfirmasi Lab Massa.</p>
      </InsightWidget> : <InsightWidget key={id} title="Umur sejak daftar" chart={backlogAgeOption.id} href={ageDestination} interactive>
        <label className={styles.backlogAgeFilter}>Cakupan umur
          <select value={scope} onChange={event => setScope(backlogAgeScope(event.target.value))}>
            {backlogAgeScopes.map(option => <option key={option.key} value={option.key}>{option.label} ({count(review.age[option.key].reduce((sum, row) => sum + row.count, 0))})</option>)}
          </select>
        </label>
        {bins.some(bin => bin.count > 0) ? <div className={styles.barList} aria-live="polite">
          {bins.filter((bin, i) => i < bins.length - 1 || bin.count > 0).map(bin => <div key={bin.label}>
            <span>{bin.label}</span><div aria-hidden="true"><i style={{ width: bin.count / maximum * 100 + "%", background: "#056992" }} /></div><strong>{count(bin.count)}</strong>
          </div>)}
        </div> : <p className={styles.emptyPreview} role="status">Tidak ada pendaftaran pada cakupan umur ini.</p>}
        <p className={styles.focusNote + " " + styles.backlogAgeNote}>Acuan umur {sourceDate(source.ageReference)}{source.declaredCutoff ? " · tanggal cutoff sumber" : source.ageReference ? " · tanggal daftar terakhir di publikasi aktif" : ""}. Umur dihitung dalam hari kalender.</p>
      </InsightWidget>}</WidgetTile>)}
    </div>
    <details className={styles.dataNote + " " + styles.backlogSource}>
      <summary>Sumber dan kelengkapan data</summary>
      <p>{source.file} · Publikasi {source.publicationId} · SHA-256 {source.sha256}</p>
      <p>{count(source.massaAllYears)} pendaftaran Massa pada publikasi aktif{source.undatedMassa ? ", " + count(source.undatedMassa) + " tanpa tanggal daftar valid" : ""}. Pada cakupan terpilih, {count(review.withoutOrderNumber)} tanpa nomor order dan {count(review.withoutProcess)} tanpa baris proses.</p>
      {!!review.delivered && <p>Dari {count(review.delivered)} pendaftaran berstatus diserahkan, {count(review.withoutDeliveryDate)} belum memiliki tanggal serah valid dan {count(review.withoutSignatureDate)} belum memiliki tanggal pengesahan valid.</p>}
    </details>
  </>;
}

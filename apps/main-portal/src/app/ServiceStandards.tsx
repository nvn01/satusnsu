"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { apiFetch } from "../lib/portal-api";
import { directorPeriodSource } from "../lib/director-period";
import { serviceStandardCohort, serviceStandardHref, type ServiceStandardReview } from "../lib/service-standards";
import type { RenderScopeFilters } from "./ServiceSubscopes";
import InsightWidget from "./InsightWidget";
import ServiceStandardDelays from "./ServiceStandardDelays";
import styles from "./service-standards.module.css";

const count = (value: number) => value.toLocaleString("id-ID");
const day = (value: string) => new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(new Date(value + "T00:00:00Z"));

export default function ServiceStandards({ year, renderScopeFilters, serviceContext }: {
  year: string; renderScopeFilters?: RenderScopeFilters; serviceContext?: Record<string, string>;
}) {
  const params = useSearchParams(), router = useRouter();
  const [revision, setRevision] = useState(0);
  const [resource, setResource] = useState<{ key: string; review?: ServiceStandardReview; error?: string }>({ key: "" });
  const cohort = serviceStandardCohort(params.get("cohort"));
  const unsupported = !!(serviceContext?.subscope || serviceContext?.measurement || serviceContext?.customerType);
  const query = new URLSearchParams({ view: "services", metric: "service-standards", field: "massa", directorate: "mrb",
    ...directorPeriodSource(year), cohort, group: "Kelengkapan monitoring review", pageSize: "5" }).toString();
  useEffect(() => {
    if (unsupported) return;
    const controller = new AbortController();
    apiFetch("/api/table-view?" + query, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => {
        const body = await response.json();
        if (!response.ok || !body.serviceStandardReview) throw new Error(body.error || "Monitoring layanan belum dapat dimuat.");
        setResource({ key: query, review: body.serviceStandardReview });
      }).catch(error => {
        if (!controller.signal.aborted) setResource({ key: query, error: error instanceof Error ? error.message : "Monitoring layanan belum dapat dimuat." });
      });
    return () => controller.abort();
  }, [query, revision, unsupported]);
  const current = resource.key === query ? resource : undefined, review = current?.review;
  const source = review?.source;
  const clear = new URLSearchParams(params);
  for (const key of ["subscope", "measurement", "customerType"]) clear.delete(key);
  const picker = <label className={styles.cohort}>Cakupan data<select aria-label="Cakupan Standar Layanan" value={cohort} onChange={event => {
    const next = new URLSearchParams(params);
    next.set("cohort", event.target.value); next.set("tat", "standards");
    router.replace("/services/turnaround-time?" + next, { scroll: false });
  }}><option value="pilot">Pilot terbaru</option><option value="year">Tahun terpilih</option></select></label>;
  return <section className={styles.section} aria-label="Standar Layanan Massa" data-service-standards>
    {renderScopeFilters ? renderScopeFilters(picker) : <div className={styles.controls}>{picker}</div>}
    {unsupported ? <p className={styles.message} role="status">Monitoring V2 belum memiliki pemetaan untuk filter ini. <Link href={"/services/turnaround-time?" + clear}>Tampilkan seluruh sublingkup Massa</Link>.</p>
      : current?.error ? <p className={styles.message} role="alert">{current.error} <button type="button" onClick={() => setRevision(value => value + 1)}>Muat ulang</button></p>
        : !review ? <p className={styles.message} role="status">Memuat Standar Layanan…</p>
          : !source ? <p className={styles.message} role="status">Belum ada monitoring V2 yang dipublikasikan.</p>
            : <>
              <header className={styles.heading}><div><h2>Standar Layanan</h2><p>{cohort === "pilot" ? `Pilot · pendaftaran ${day(source.pilotFrom)}–${day(source.pilotThrough)}` : "Pendaftaran pada tahun terpilih"}</p></div><span>Menurut SPARTA V2</span></header>
              <dl className={styles.metrics} aria-live="polite">
                <div><dt>Order pada cakupan ini</dt><dd data-standard-total>{count(review.orders)}</dd></div>
                <div><dt>Monitoring review lengkap</dt><dd>{count(review.completeReview)}<small> / {count(review.orders)}</small></dd></div>
                <div><dt>Monitoring review belum lengkap</dt><dd>{count(review.orders - review.completeReview)}</dd></div>
              </dl>
              {review.orders > 0 && <ServiceStandardDelays key={query} query={query} review={review} />}
              {review.orders === 0 ? <p className={styles.message} role="status">Tidak ada order pada cakupan dan tahun ini. Pilih cakupan data atau tahun lain.</p> : <div className={styles.grid}>
                <InsightWidget title="Status layanan per tahap" chart="service-standards-status" href={serviceStandardHref(year, cohort)} interactive>
                  <p className={styles.caption}>Penyebut setiap tahap · {count(review.orders)} order</p>
                  <ul className={styles.stages} aria-label="Status monitoring tiap tahap">{review.stages.map(stage => <li key={stage.id}>
                    <div className={styles.stageHeading}><Link href={serviceStandardHref(year, cohort, stage.id)}>{stage.label}</Link><span>{count(stage.covered)} / {count(review.orders)} tercatat</span></div>
                    <div className={styles.bar} aria-hidden="true">
                      <i className={styles.within} style={{ width: stage.within / review.orders * 100 + "%" }} />
                      <i className={styles.late} style={{ width: stage.late / review.orders * 100 + "%" }} />
                      <i className={styles.missing} style={{ width: stage.missing / review.orders * 100 + "%" }} />
                      {stage.other > 0 && <i className={styles.other} style={{ width: stage.other / review.orders * 100 + "%" }} />}
                    </div>
                    <p className={styles.breakdown}><span>{count(stage.within)} memenuhi target</span><span>{count(stage.late)} terlambat</span><span>{count(stage.missing)} belum tercatat</span>{stage.other > 0 && <span>{count(stage.other)} status lain</span>}</p>
                  </li>)}</ul>
                  <ul className={styles.legend} aria-label="Keterangan status"><li><i className={styles.within} />Memenuhi target</li><li><i className={styles.late} />Terlambat</li><li><i className={styles.missing} />Belum tercatat</li></ul>
                </InsightWidget>
                <InsightWidget title="Kelengkapan pemeriksaan" chart="service-standards-coverage" href={serviceStandardHref(year, cohort)} interactive>
                  <p className={styles.coverage}><strong>{count(review.completeReview)}<small> / {count(review.orders)}</small></strong><span>order memiliki monitoring Penyeliaan, Kalab, dan Direktur lengkap.</span></p>
                  <div className={styles.coverageBar} aria-hidden="true"><i style={{ width: review.completeReview / review.orders * 100 + "%" }} /></div>
                  <dl className={styles.coverageDetails}><div><dt>Ketiga tahap tercatat</dt><dd>{count(review.completeReview)}</dd></div><div><dt>Masih ada tahap belum tercatat</dt><dd>{count(review.orders - review.completeReview)}</dd></div><div><dt>Belum ada monitoring pada kelima tahap</dt><dd>{count(review.noMonitoring)}</dd></div></dl>
                  <p className={styles.caption}>Monitoring yang belum tercatat belum dapat dinilai terhadap target.</p>
                </InsightWidget>
              </div>}
              <details className={styles.source}><summary>Rujukan dan cara membaca</summary><p>Target, realisasi, dan status mengikuti SPARTA. Memenuhi target mencakup “Lebih Cepat” dan “Tepat Waktu”. Nol adalah nilai sumber. Monitoring kosong berarti belum tercatat.</p><p>{source.file} · revisi publikasi {source.revision}. {source.declaredSourceDate ? `Tanggal sumber yang dinyatakan ${day(source.declaredSourceDate)}.` : "Cutoff bisnis belum terverifikasi."} Rentang pilot mengikuti tanggal pendaftaran yang tersedia.</p><p>Kalender perhitungan dan waktu tiap putaran revisi belum terverifikasi. Status tahap belum menjadi atribusi keterlambatan petugas.</p></details>
            </>}
  </section>;
}

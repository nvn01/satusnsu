"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ChevronRight } from "lucide-react";
import { useSearchParams } from "next/navigation";
import { apiFetch } from "../lib/portal-api";
import { directorPeriodSource } from "../lib/director-period";
import { withServiceContext } from "../lib/service-subscopes";
import { mrbLaboratories } from "../lib/analysis-pages";
import { serviceStandardHref, type ServiceStandardReview } from "../lib/service-standards";
import InsightWidget from "./InsightWidget";
import styles from "./service-standard-delay-insight.module.css";

export default function ServiceStandardDelayInsight({ year, lab, blocked }: { year: string; lab: string; blocked: string }) {
  const params = useSearchParams();
  const cohort = params.get("cohort") === "pilot" ? "pilot" : "year";
  const context = Object.fromEntries(["subscope", "measurement"].flatMap(key => params.get(key) ? [[key, params.get(key)!]] : []));
  const query = new URLSearchParams({ view: "services", metric: "service-standards", field: lab, directorate: "mrb",
    ...directorPeriodSource(year), ...context, cohort, pageSize: "5" }).toString();
  const [resource, setResource] = useState<{ key: string; review?: ServiceStandardReview; error?: string }>({ key: "" });
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    if (blocked) return;
    const controller = new AbortController();
    apiFetch("/api/table-view?" + query, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => {
        const body = await response.json();
        if (!response.ok || !body.serviceStandardReview) throw new Error(body.error || "Monitoring belum dapat dimuat.");
        setResource({ key: query, review: body.serviceStandardReview });
      }).catch(error => { if (!controller.signal.aborted) setResource({ key: query, error: error instanceof Error ? error.message : "Monitoring belum dapat dimuat." }); });
    return () => controller.abort();
  }, [query, blocked, revision]);
  const current = resource.key === query ? resource : undefined, review = current?.review;
  const count = (value: number) => value.toLocaleString("id-ID");
  const href = (stage?: string) => withServiceContext(serviceStandardHref(year, cohort, stage, lab), context);
  const scope = lab ? mrbLaboratories.find(item => item.field === lab)?.label || lab : "Seluruh lab MRB";
  const maximum = Math.max(1, ...(review?.stages.map(stage => stage.late) || []));
  return <InsightWidget title={"Tahap yang melewati target · " + scope} chart="v2-stage-delays" href={href()} className={styles.card} interactive>
    <div className={styles.content} data-stage-delay-summary={!blocked && review?.source ? review.orders : undefined}>
      {blocked ? <p className={styles.empty} role="status">{blocked}<span>Grafik perubahan target tetap mengikuti pilihan aktif.</span></p>
        : current?.error ? <p className={styles.empty} role="alert">{current.error}<button type="button" onClick={() => setRevision(value => value + 1)}>Muat ulang monitoring</button></p>
          : !review ? <p className={styles.empty} role="status">Memuat monitoring…</p>
            : !review.source ? <p className={styles.empty} role="status">Belum ada monitoring yang dipublikasikan.</p>
              : !review.orders ? <p className={styles.empty} role="status">Belum tersedia monitoring untuk lab dan periode ini.</p>
                : <>
                  <div className={styles.scope}><span>{cohort === "pilot" ? "Periode pilot terbaru" : year === "0" ? "Seluruh tahun pendaftaran" : `Tahun pendaftaran ${year}`}</span><span className={styles.snapshot}>Snapshot SPARTA</span></div>
                  <div className={styles.summary}><strong>{count(review.delay?.lateOrders || 0)}</strong><div><span>Order dengan tahap terlambat</span><small>Dari {count(review.orders)} order pada cakupan ini</small></div></div>
                  <div className={styles.stageHeading}><span>Tahap</span><span>Order terlambat</span></div>
                  <div className={styles.stages} aria-label="Order melewati target per tahap">
                    {review.stages.map((stage, index) => <Link key={stage.id} className={styles.stage} href={href(stage.id)} data-monitoring-stage={stage.id}
                      aria-label={`${stage.label}: ${count(stage.late)} order terlambat dari ${count(stage.covered)} dinilai; ${count(stage.missing)} belum tercatat`}>
                      <span className={styles.stageIndex} aria-hidden="true">{String(index + 1).padStart(2, "0")}</span>
                      <span className={styles.stageName}>{stage.label === "Kalab" ? "Kepala laboratorium" : stage.label}</span>
                      <span className={styles.stageValue}>{count(stage.late)}</span>
                      <ChevronRight className={styles.chevron} size={15} aria-hidden="true" />
                      <span className={styles.track} aria-hidden="true"><span style={{ width: `${stage.late / maximum * 100}%` }} /></span>
                      <small>{count(stage.covered)} dinilai · {count(stage.missing)} belum tercatat{stage.other ? ` · ${count(stage.other)} status lain` : ""}</small>
                    </Link>)}
                  </div>
                  <p className={styles.note}>Satu order dihitung sekali pada ringkasan, tetapi dapat muncul pada beberapa tahap. Pilih tahap untuk melihat target, realisasi, dan alasan perubahan.</p>
                </>}
    </div>
  </InsightWidget>;
}

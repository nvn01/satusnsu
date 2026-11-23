"use client";

import { useEffect, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { apiFetch } from "../lib/portal-api";
import { directorPeriodSource } from "../lib/director-period";
import { withServiceContext } from "../lib/service-subscopes";
import { mrbLaboratories } from "../lib/analysis-pages";
import { serviceStandardHref, type ServiceStandardReview } from "../lib/service-standards";
import InsightWidget from "./InsightWidget";
import { Diagram, type Chart } from "./RecordTable";
import styles from "./service-standard-delay-insight.module.css";

export default function ServiceStandardDelayInsight({ year, lab, blocked }: { year: string; lab: string; blocked: string }) {
  const params = useSearchParams();
  const router = useRouter();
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
  const title = "Tahap yang melewati target · " + (year === "0" ? "Semua tahun" : year);
  const chart: Chart = { title, group: "Tahap", groupLabel: "Tahap", valueLabel: "Order terlambat", type: "bar", currency: false,
    points: review?.stages.map(stage => ({ label: stage.label, value: stage.late, missing: stage.covered === 0 })) || [] };
  return <InsightWidget title={title} chart="v2-stage-delays" href={href()} interactive>
    <div className={styles.content} data-stage-delay-summary={!blocked && review?.source ? review.orders : undefined}>
      {blocked ? <p className={styles.empty} role="status">{blocked}<span>Grafik perubahan target tetap mengikuti pilihan aktif.</span></p>
        : current?.error ? <p className={styles.empty} role="alert">{current.error}<button type="button" onClick={() => setRevision(value => value + 1)}>Muat ulang monitoring</button></p>
          : !review ? <p className={styles.empty} role="status">Memuat monitoring…</p>
            : !review.source ? <p className={styles.empty} role="status">Belum ada monitoring yang dipublikasikan.</p>
              : !review.orders ? <p className={styles.empty} role="status">Belum tersedia monitoring untuk lab dan periode ini.</p>
                : <>
                  <Diagram chart={chart} onPoint={label => { const stage = review.stages.find(item => item.label === label); if (stage) router.push(href(stage.id)); }} />
                  <p className={styles.note}><strong>{review.delay ? count(review.delay.lateOrders) : "—"} order</strong> memiliki tahap terlambat dari {count(review.orders)} order. Satu order dapat muncul pada beberapa tahap.</p>
                  <p className={styles.note}>{cohort === "pilot" ? "Periode pilot terbaru" : year === "0" ? "Seluruh tahun pendaftaran" : `Tahun pendaftaran ${year}`} · Snapshot SPARTA.</p>
                  <details className={styles.coverage}><summary>Cakupan monitoring</summary>
                    <p>{scope} · {cohort === "pilot" ? "Periode pilot terbaru" : year === "0" ? "Seluruh tahun pendaftaran" : `Tahun pendaftaran ${year}`} · Snapshot SPARTA. Tanda – berarti monitoring belum tercatat.</p>
                    <ul>{review.stages.map(stage => <li key={stage.id}>{stage.label}: {count(stage.covered)} dinilai · {count(stage.missing)} belum tercatat{stage.other ? ` · ${count(stage.other)} status lain` : ""}.</li>)}</ul>
                    <p>{count(review.noMonitoring)} order belum memiliki monitoring. Pilih batang untuk melihat target, realisasi, dan alasan perubahan.</p>
                  </details>
                </>}
    </div>
  </InsightWidget>;
}

"use client";

import { useEffect, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { useSearchParams } from "next/navigation";
import { X } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { directorPeriodSource } from "../lib/director-period";
import { withServiceContext } from "../lib/service-subscopes";
import { serviceStandardDate, serviceStandardHref, type ServiceStandardReview } from "../lib/service-standards";
import InsightWidget from "./InsightWidget";
import { MonitoringStagePlot } from "./PostponementCharts";
import ServiceStandardDelays from "./ServiceStandardDelays";
import styles from "./service-standard-delay-insight.module.css";

export default function ServiceStandardDelayInsight({ year, blocked }: { year: string; blocked: string }) {
  const params = useSearchParams();
  const cohort = params.get("cohort") === "pilot" ? "pilot" : "year";
  const query = new URLSearchParams({ view: "services", metric: "service-standards", field: "massa", directorate: "mrb",
    ...directorPeriodSource(year), ...Object.fromEntries(["subscope","measurement"].flatMap(key=>params.get(key)?[[key,params.get(key)!]]:[])), cohort, pageSize: "5" }).toString();
  const [resource, setResource] = useState<{ key: string; review?: ServiceStandardReview; error?: string }>({ key: "" });
  const [revision, setRevision] = useState(0), [opened, setOpened] = useState<{ key: string; stage: string } | null>(null);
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
  const available = !blocked && !!review?.source && review.orders > 0;
  const open = (stage = "") => { if (available) setOpened({ key: query, stage }); };
  const count = (value: number) => value.toLocaleString("id-ID");
  return <>
    <InsightWidget title="Tahap yang melewati target · Massa" chart="v2-stage-delays" href={withServiceContext(serviceStandardHref(year, cohort),Object.fromEntries(["subscope","measurement"].flatMap(key=>params.get(key)?[[key,params.get(key)!]]:[])))} interactive onOpen={() => open()} openDisabled={!available}>
      <div className={styles.content} data-stage-delay-summary={available ? review.orders : undefined}>
        {blocked ? <p className={styles.empty} role="status">{blocked}<span>Data pada grafik lain tetap mengikuti filter aktif.</span></p>
          : current?.error ? <p className={styles.empty} role="alert">{current.error}<button type="button" onClick={() => setRevision(value => value + 1)}>Muat ulang monitoring</button></p>
            : !review ? <p className={styles.empty} role="status">Memuat monitoring…</p>
              : !review.source ? <p className={styles.empty} role="status">Belum ada monitoring yang dipublikasikan.</p>
                : !review.orders ? <p className={styles.empty} role="status">Tidak ada order Massa pada cakupan dan tahun ini.</p>
                  : <>
                    <MonitoringStagePlot stages={review.stages} onChoose={stage => open(stage)} />
                    <p className={styles.summary}><strong>{count(review.delay?.lateOrders || 0)} order</strong> memiliki tahap terlambat.</p>
                    <p className={styles.scope}>{cohort === "pilot" ? `Pilot · ${serviceStandardDate(review.source.pilotFrom)}–${serviceStandardDate(review.source.pilotThrough)}` : "Tahun pendaftaran terpilih"} · {count(review.orders)} order pada backup terbaru.</p>
                    <p className={styles.note}>{review.noMonitoring > 0 && <>{count(review.noMonitoring)} order belum memiliki monitoring. </>}Satu order bisa muncul pada beberapa tahap. Status tahap belum menetapkan penyebab pengunduran atau petugas yang bertanggung jawab.</p>
                  </>}
      </div>
    </InsightWidget>
    {opened?.key === query && available && review && createPortal(<MonitoringDialog onClose={() => setOpened(null)}>
      <ServiceStandardDelays key={query + opened.stage} query={query} review={review} initialStage={opened.stage} />
    </MonitoringDialog>, document.body)}
  </>;
}

function MonitoringDialog({ children, onClose }: { children: ReactNode; onClose: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null), close = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    const node = dialog.current;
    const active = document.activeElement;
    const previous = active instanceof HTMLElement || active instanceof SVGElement ? active : null;
    const overflow = document.body.style.overflow;
    node?.showModal(); close.current?.focus(); document.body.style.overflow = "hidden";
    return () => { node?.close(); document.body.style.overflow = overflow; if (previous?.isConnected) previous.focus({ preventScroll: true }); };
  }, []);
  return <dialog ref={dialog} className={styles.dialog} aria-label="Rincian monitoring tahap Massa" onCancel={onClose} onKeyDownCapture={event => {
    if (event.key === "Escape") { event.preventDefault(); event.stopPropagation(); onClose(); }
  }}>
    <header className={styles.dialogHeading}><div><span>SPARTA · LAB MASSA</span><h2>Rincian monitoring tahap</h2></div><button ref={close} type="button" aria-label="Tutup rincian monitoring" onClick={onClose}><X size={20} aria-hidden="true" /></button></header>
    <div className={styles.dialogBody}>{children}</div>
  </dialog>;
}

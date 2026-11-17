"use client";

import { useEffect, useId, useState } from "react";
import { ChevronDown, Download } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { serviceStandardDate as day, serviceStandardLabels, serviceStandardTargetDirection, type ServiceStandardOrder, type ServiceStandardReview } from "../lib/service-standards";
import styles from "./service-standard-delays.module.css";

type DelayRow = { id: string; cells: (string | number | null)[]; serviceStandards: ServiceStandardOrder };
type DelayData = { records: DelayRow[]; total: number; pageSize: number; columns: { label: string }[] };
const count = (value: number) => value.toLocaleString("id-ID");

export default function ServiceStandardDelays({ query, review, initialStage = "" }: { query: string; review: ServiceStandardReview; initialStage?: string }) {
  const titleId = useId();
  const [view, setView] = useState("late"), [stage, setStage] = useState(initialStage), [search, setSearch] = useState(""), [page, setPage] = useState(1);
  const [revision, setRevision] = useState(0), [exporting, setExporting] = useState(false), [exportError, setExportError] = useState("");
  const [resource, setResource] = useState<{ key: string; data?: DelayData; error?: string }>({ key: "" });
  const params = new URLSearchParams(query);
  params.set("delayView", view); params.set("pageSize", "5"); params.set("page", String(page));
  if (stage) params.set("lateStage", stage);
  if (search.trim()) params.set("q", search.trim());
  const key = params.toString();
  useEffect(() => {
    const controller = new AbortController();
    const timer = setTimeout(() => {
      apiFetch("/api/table-view?" + key, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
        .then(async response => {
          const body = await response.json();
          if (!response.ok) throw new Error(body.error || "Daftar keterlambatan belum dapat dimuat.");
          setResource({ key, data: body });
        }).catch(error => { if (!controller.signal.aborted) setResource({ key, error: error instanceof Error ? error.message : "Daftar belum dapat dimuat." }); });
    }, 200);
    return () => { clearTimeout(timer); controller.abort(); };
  }, [key, revision]);
  const current = resource.key === key ? resource : undefined, data = current?.data;
  const pages = Math.max(1, Math.ceil((data?.total || 0) / 5));
  const delay = review.delay;
  async function download(format: "csv" | "xlsx") {
    setExporting(true); setExportError("");
    try {
      const q = new URLSearchParams(key); q.delete("page"); q.set("format", format);
      const response = await apiFetch("/api/table-view/export?" + q, { credentials: "same-origin", cache: "no-store" });
      if (!response.ok) throw new Error((await response.json()).error || "Ekspor belum berhasil.");
      const url = URL.createObjectURL(await response.blob()), anchor = document.createElement("a");
      anchor.href = url; anchor.download = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] || `keterlambatan-massa.${format}`;
      document.body.append(anchor); anchor.click(); anchor.remove(); setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (error) { setExportError(error instanceof Error ? error.message : "Ekspor belum berhasil."); }
    finally { setExporting(false); }
  }
  return <article className={styles.widget} aria-labelledby={titleId} data-order-delays>
    <header className={styles.heading}><div><p className={styles.eyebrow}>TELUSURI ORDER</p><h3 id={titleId}>Keterlambatan per order</h3><p>Tahap yang melewati target menurut monitoring SPARTA.</p></div><span className={styles.scope}>Lab Massa</span></header>
    {delay && <dl className={styles.metrics} aria-label="Ringkasan keterlambatan pada cakupan data">
      <div><dt>Order dengan tahap terlambat</dt><dd>{count(delay.lateOrders)}<small> / {count(review.orders)}</small></dd></div>
      <div><dt>Disahkan setelah target akhir</dt><dd>{count(delay.finalLateOrders)}<small> / {count(delay.finalLateOrders + delay.finalWithinOrders)} dinilai</small></dd></div>
      <div><dt>Order dengan perubahan target</dt><dd>{count(delay.targetChangedOrders)}</dd></div>
    </dl>}
    <p className={styles.note}>Satu order bisa terlambat pada beberapa tahap, lalu tetap selesai sesuai target akhir. {delay ? `${count(delay.finalUnknownOrders)} order belum punya pasangan tanggal untuk penilaian akhir.${delay.finalInvalidOrders ? ` ${count(delay.finalInvalidOrders)} order memiliki tanggal yang perlu diperiksa.` : ""}` : ""}</p>
    <div className={styles.filters}>
      <label className={styles.search}>Cari order<input type="search" maxLength={120} placeholder="Nomor order, sertifikat atau ID sumber" value={search} onChange={event => { setSearch(event.target.value); setPage(1); }} /></label>
      <label>Tampilkan<select value={view} onChange={event => { setView(event.target.value); setPage(1); }}>
        <option value="late">Ada tahap terlambat</option><option value="all">Semua order</option><option value="final-late">Lewat target akhir</option><option value="missing">Monitoring belum lengkap</option>
      </select></label>
      <label>Tahap terlambat<select value={stage} onChange={event => { setStage(event.target.value); setPage(1); }}><option value="">Semua tahap</option>{serviceStandardLabels.map((label, i) => <option key={label} value={i + 1}>{label}</option>)}</select></label>
    </div>
    <div className={styles.resultHeading}><span aria-live="polite">{data ? `${count(data.total)} order sesuai filter` : "Memuat order…"}</span><div className={styles.exports}><Download size={14} aria-hidden="true" /><span>Ekspor hasil:</span><button type="button" disabled={!data?.total || exporting} onClick={() => void download("csv")}>CSV</button><button type="button" disabled={!data?.total || exporting} onClick={() => void download("xlsx")}>Excel</button>{exporting && <span role="status">Mengekspor…</span>}</div></div>
    {exportError && <p className={styles.error} role="alert">{exportError}</p>}
    {current?.error ? <p className={styles.error} role="alert">{current.error} <button type="button" onClick={() => setRevision(value => value + 1)}>Muat ulang</button></p>
      : !data ? <p className={styles.empty} role="status">Memuat rincian order…</p>
        : !data.records.length ? <p className={styles.empty} role="status">Tidak ada order sesuai filter ini. Pilih semua order atau kosongkan pencarian untuk melihat cakupan lainnya.</p>
          : <><div className={styles.columnHeading} aria-hidden="true"><span>Order</span><span>Tahap terlambat</span><span>Hasil terhadap target akhir</span><span>Rincian</span></div>
            <ul className={styles.orders}>{data.records.map(row => {
              const order = row.serviceStandards;
              if (!order) return null;
              const late = order.monitoring.filter(item => item.status === "Terlambat");
              const finalIndex = data.columns.findIndex(column => column.label === "Hasil target akhir");
              const finalResult = String(row.cells[finalIndex] || "Belum dapat dinilai");
              return <li key={row.id}><details className={styles.order}>
                <summary><span className={styles.identity}><strong>{order.order || "ID sumber " + order.sourceId}</strong><small>Daftar {day(order.registered)} · ID sumber {order.sourceId}</small>{order.applicationId && <small>ID permohonan {order.applicationId}</small>}</span>
                  <span className={styles.tags}>{late.length ? late.map(item => <span className={styles.late} key={item.stage}>{serviceStandardLabels[Number(item.stage) - 1]}</span>) : <span className={styles.muted}>{order.monitoring.length < 5 ? "Belum ada keterlambatan tercatat · monitoring belum lengkap" : "Tidak ada tahap terlambat"}</span>}</span>
                  <span className={styles.outcome} data-attention={finalResult === "Setelah target akhir" || finalResult === "Tanggal perlu diperiksa"}>{finalResult}<small>{order.targetChanges?.length ? `${order.targetChanges.length} perubahan target` : "Belum ada perubahan target tercatat"}</small></span>
                  <span className={styles.open}>Rincian<ChevronDown size={15} aria-hidden="true" /></span></summary>
                <div className={styles.detail}>
                  <section aria-label="Target dan realisasi tiap tahap"><h4>Target dan realisasi per tahap</h4><div className={styles.stageRows}>{serviceStandardLabels.map((label, i) => {
                    const item = order.monitoring.find(observation => observation.stage === String(i + 1));
                    return <div key={label}><strong>{label}</strong><span>{item ? `Target ${item.target} · realisasi ${item.realization} hari` : "Target dan realisasi belum tercatat"}</span><span data-late={item?.status === "Terlambat"}>{item?.status || "Monitoring belum tercatat"}</span></div>;
                  })}</div><p className={styles.caption}>Angka dan status mengikuti sumber; kalender perhitungan belum terverifikasi.</p></section>
                  <div className={styles.detailColumns}><section><h4>Target akhir dan pengesahan</h4><dl className={styles.dates}><div><dt>Target selesai terakhir</dt><dd>{day(order.milestones.tgl_target_selesai)}</dd></div><div><dt>Pengesahan sertifikat</dt><dd>{day(order.milestones.tgl_pengesahan)}</dd></div><div><dt>Hasil</dt><dd>{finalResult}</dd></div><div><dt>Status SPARTA saat snapshot</dt><dd>{order.sourceStatus || "Belum tercatat"}</dd></div></dl></section>
                    <section><h4>Riwayat perubahan target</h4>{order.targetChanges?.length ? <ol className={styles.history}>{order.targetChanges.map(change => <li key={change.sourceId}>
                      <div><strong>{day(change.changedOn)}</strong><span>{serviceStandardTargetDirection(change.oldTarget, change.newTarget)}</span></div>
                      <p>{day(change.oldTarget)} <span aria-label="menjadi">→</span> {day(change.newTarget)}</p>
                      <p>{change.approval || "Persetujuan belum tercatat"} · ID perubahan {change.sourceId}</p>
                      {change.processedAt && <p>Diproses: {change.processedAt}</p>}<p className={styles.reason}>{change.reason || "Alasan belum tercatat"}</p>
                    </li>)}</ol> : <p className={styles.caption}>Belum ada perubahan target tercatat pada snapshot ini.</p>}</section></div>
                  <p className={styles.evidence}>Riwayat sumber tidak mencatat tahap saat target diubah. Tahap terlambat dan perubahan target tidak menetapkan penyebab atau tanggung jawab petugas. Tanggal kosong tetap ditampilkan sebagai belum tercatat.</p>
                  <small className={styles.caption}>Sumber: {review.source?.file} · revisi publikasi {review.source?.revision} · ID kalibrasi {order.sourceId}</small>
                </div>
              </details></li>;
            })}</ul></>}
    {data && data.total > 5 && <nav className={styles.pagination} aria-label="Halaman keterlambatan order"><span>Halaman {page} dari {pages}</span><div><button type="button" disabled={page <= 1} onClick={() => setPage(value => value - 1)}>Sebelumnya</button><button type="button" disabled={page >= pages} onClick={() => setPage(value => value + 1)}>Berikutnya</button></div></nav>}
  </article>;
}

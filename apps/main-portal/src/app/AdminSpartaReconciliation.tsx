"use client";

import { useEffect, useState } from "react";
import { readAdminPreview, type AdminPage, type SpartaMatchKind, type SpartaPreviewOrder, type SpartaReconciliation, type SpartaReconciliationRow } from "../lib/admin-data";
import { apiFetch } from "../lib/portal-api";
import styles from "./admin-data.module.css";

const format = (count: number) => count.toLocaleString("id-ID");
const matchLabels: Record<SpartaMatchKind, string> = {
  matched: "Pasangan cocok", conflict: "Nilai berbeda", "v1-only": "Hanya V1", "v2-only": "Hanya V2", unclear: "Identitas perlu ditinjau",
};
const changeLabels: Record<string, string> = { sourceId: "ID sumber", order: "Nomor order", certificate: "Sertifikat", registered: "Tanggal daftar", authorized: "Tanggal pengesahan", status: "Status sumber", lab: "Laboratorium" };
const milestoneLabels: Record<string, string> = {
  tgl_terima_lab: "Diterima lab", tgl_ukur_mulai: "Mulai pengukuran", tgl_ukur_selesai: "Selesai pengukuran", tgl_laporan_selesai: "Selesai laporan",
  tgl_penyeliaan: "Penyeliaan", tgl_draft_sertifikat: "Draf sertifikat", tgl_verifikasi: "Verifikasi", tgl_persetujuan: "Persetujuan", tgl_pengesahan: "Pengesahan",
};

export default function AdminSpartaReconciliation({ candidateId, summary }: { candidateId: string; summary: SpartaReconciliation }) {
  const [view, setView] = useState<"orders" | "monitoring">("orders");
  const [search, setSearch] = useState("");
  const [appliedSearch, setAppliedSearch] = useState("");
  const [kind, setKind] = useState("");
  const [field, setField] = useState("");
  const [page, setPage] = useState(1);
  const [resource, setResource] = useState<{ path: string; data?: AdminPage<SpartaReconciliationRow>; error?: string }>();
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState("");
  const base = `/api/admin-data/candidates/${candidateId}/reconciliation`;
  const pilot = view === "monitoring";
  const query = new URLSearchParams({ page: String(page), pageSize: "10" });
  if (pilot) query.set("view", "monitoring");
  else {
    if (kind) query.set("kind", kind);
    if (appliedSearch) query.set("q", appliedSearch);
    if (field) query.set("field", field);
  }
  const path = `${base}?${query}`;

  useEffect(() => {
    const controller = new AbortController();
    void apiFetch(path, { cache: "no-store", signal: controller.signal }).then(readAdminPreview<AdminPage<SpartaReconciliationRow>>)
      .then(data => { if (!controller.signal.aborted) setResource({ path, data }); })
      .catch(cause => { if (!controller.signal.aborted) setResource({ path, error: cause instanceof Error ? cause.message : "Rincian belum tersedia." }); });
    return () => controller.abort();
  }, [path]);

  async function exportPilot() {
    setExporting(true);
    setExportError("");
    try {
      const response = await apiFetch(`${base}?view=monitoring&format=csv`, { cache: "no-store" });
      if (!response.ok) await readAdminPreview(response);
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement("a");
      link.href = url;
      link.download = "sparta-v2-monitoring-massa.csv";
      link.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (cause) {
      setExportError(cause instanceof Error ? cause.message : "Ekspor belum tersedia.");
    } finally { setExporting(false); }
  }

  const current = resource?.path === path ? resource : undefined;
  const data = current?.data;
  const pageCount = Math.max(1, Math.ceil((data?.total ?? 0) / (data?.pageSize ?? 10)));
  return <section aria-label="Rekonsiliasi SPARTA V1 dan V2">
    <p className={styles.notice}>Pratinjau penyesuaian sumber</p>
    <dl className={styles.details}>
      <div><dt>{summary.v1.publishedBatchId ? "Data inti historis V1" : "Backup V1"}{summary.v1.tables > 0 ? ` · ${summary.v1.tables} tabel` : ""}</dt><dd>{summary.v1.name} · {format(summary.v1Orders)} pendaftaran</dd></div>
      <div><dt>Backup V2 · {summary.v2.tables} tabel</dt><dd>{summary.v2.name} · {format(summary.v2Orders)} pendaftaran</dd></div>
    </dl>
    <div className={styles.tabs} role="group" aria-label="Hasil pratinjau V2">
      <button type="button" className={!pilot ? styles.selected : undefined} aria-pressed={!pilot} onClick={() => { setView("orders"); setPage(1); }}>Rekonsiliasi order</button>
      <button type="button" className={pilot ? styles.selected : undefined} aria-pressed={pilot} onClick={() => { setView("monitoring"); setPage(1); }}>Standar Layanan Massa</button>
    </div>
    {pilot ? <>
      <div className={styles.previewToolbar}>
        <div><h3>Standar Layanan · TAT Massa</h3><p className={styles.subtle}>{summary.pilot.from && summary.pilot.through ? `Pendaftaran ${summary.pilot.from} hingga ${summary.pilot.through}` : "Periode pendaftaran belum tersedia"}</p></div>
        <button type="button" disabled={exporting || summary.pilot.orders === 0} onClick={() => void exportPilot()}>{exporting ? "Menyiapkan…" : "Unduh CSV"}</button>
      </div>
      {exportError ? <p className={styles.error} role="alert">{exportError}</p> : null}
      <p>{format(summary.pilot.orders)} order · {format(summary.pilot.completeReview)} dengan monitoring penyeliaan, Kalab, dan Direktur lengkap</p>
      <div className={styles.tableWrap}><table className={styles.table} aria-label="Cakupan monitoring tiap tahap"><thead><tr><th>Tahap sumber</th><th>Ada monitoring</th><th>Memenuhi target</th><th>Terlambat</th></tr></thead><tbody>
        {summary.pilot.stages.map(stage => <tr key={stage.id}><td data-label="Tahap"><strong>{stage.label}</strong><small>{stage.days === null ? "Target per order" : `Target master · ${stage.days} hari`}</small></td><td data-label="Ada monitoring">{format(stage.covered)}/{format(summary.pilot.orders)}</td><td data-label="Memenuhi target">{format(stage.within)}</td><td data-label="Terlambat">{format(stage.late)}</td></tr>)}
      </tbody></table></div>
      <p className={styles.subtle}>Target, realisasi, dan status mengikuti SPARTA pada snapshot ini.</p>
    </> : <>
      <dl className={styles.details}>
        <div><dt>Pasangan nomor sertifikat unik</dt><dd>{format(summary.certificatePairs)}</dd></div>
        <div><dt>Nomor sertifikat hanya pada satu backup</dt><dd>{format(summary.certificatesV1Only)} V1 · {format(summary.certificatesV2Only)} V2</dd></div>
        <div><dt>Perbedaan tanggal pada pasangan sertifikat</dt><dd>{format(summary.registrationDateDiffs)} pendaftaran · {format(summary.authorizationDiffs)} pengesahan</dd></div>
        <div><dt>Baris monitoring V2</dt><dd>{format(summary.monitoringRows)}</dd></div>
      </dl>
      <form className={styles.toolbar} role="search" onSubmit={event => { event.preventDefault(); setAppliedSearch(search.trim()); setPage(1); }}>
        <label className={styles.search}>Status rekonsiliasi<select value={kind} onChange={event => { setKind(event.target.value); setPage(1); }}>
          <option value="">Semua hasil</option>{Object.entries(matchLabels).map(([key, label]) => <option key={key} value={key}>{label} ({format(summary.counts[key as SpartaMatchKind] ?? 0)})</option>)}
          <option value="v2-lab-unmapped">Lab V2 belum terpetakan ({format(summary.unmappedV2Lab)})</option>
        </select></label>
        <label className={styles.search}>Kolom yang berbeda<select value={field} onChange={event => { setField(event.target.value); setPage(1); }}>
          <option value="">Semua kolom</option>{Object.entries(changeLabels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}
        </select></label>
        <label className={styles.search}>Cari order atau sertifikat<input type="search" value={search} maxLength={128} onChange={event => setSearch(event.target.value)} /></label>
        <button type="submit">Cari</button>
      </form>
    </>}
    {current?.error ? <p className={styles.error} role="alert">{current.error}</p> : !data ? <p role="status" className={styles.loading}>Memuat rincian…</p> : data.items.length ? <>
      {pilot ? <div className={styles.tableWrap}><table className={`${styles.table} ${styles.previewMonitoringTable}`} aria-label="Rincian Standar Layanan Massa"><thead><tr><th>Order dan tanggal proses</th><th>Monitoring SPARTA</th></tr></thead><tbody>
        {data.items.map(row => row.v2 && <PilotOrder key={row.v2.sourceId} order={row.v2} stages={summary.pilot.stages} />)}
      </tbody></table></div> : <div className={styles.tableWrap}><table className={styles.table} aria-label="Pasangan order SPARTA"><thead><tr><th>Hasil</th><th>SPARTA V1</th><th>SPARTA V2</th></tr></thead><tbody>
        {data.items.map(row => <tr key={`${row.v1?.sourceId || ""}:${row.v2?.sourceId || ""}`}>
          <td data-label="Hasil"><strong>{matchLabels[row.kind]}</strong>{row.match ? <small>{row.match === "certificate" ? "Nomor sertifikat unik" : "ID dan nomor order"}</small> : null}
            {row.changes?.length ? <small>{row.changes.map(field => changeLabels[field] || field).join(" · ")}</small> : null}
            {row.applicationId ? <details className={styles.previewLineage}><summary>UUID aplikasi dari V1</summary><code>{row.applicationId}</code></details> : null}
          </td>
          <td data-label="SPARTA V1"><OrderIdentity order={row.v1} /></td><td data-label="SPARTA V2"><OrderIdentity order={row.v2} /></td>
        </tr>)}
      </tbody></table></div>}
      <nav className={styles.pagination} aria-label={pilot ? "Halaman order Massa" : "Halaman rekonsiliasi"}><span>{format(data.total)} hasil</span><div>
        <button type="button" disabled={page === 1} onClick={() => setPage(page - 1)}>Sebelumnya</button><span>{page}/{pageCount}</span><button type="button" disabled={page >= pageCount} onClick={() => setPage(page + 1)}>Berikutnya</button>
      </div></nav>
    </> : <p className={styles.subtle}>{pilot ? "Belum ada order Massa pada periode ini." : "Tidak ada hasil yang sesuai."}</p>}
  </section>;
}

function OrderIdentity({ order }: { order: SpartaPreviewOrder | null }) {
  if (!order) return <span className={styles.subtle}>Belum ditemukan</span>;
  return <>
    <strong>{order.order || "Nomor order belum tercatat"}</strong>
    <small>ID {order.sourceId}{order.registration ? ` · Registrasi ${order.registration}` : ""}</small>
    <small>{order.resolvedLab?.name || "Lab belum terpetakan"}{order.lab ? ` · ${order.lab}` : ""}</small>
    <small>{order.sourceStatus || (order.statusCode ? `Status ${order.statusCode}` : "Status belum tercatat")}</small>
    <small>Sertifikat {order.certificate || "—"}</small>
    <small>Daftar {order.registered || "—"} · Sah {order.authorized || "—"}</small>
  </>;
}

function PilotOrder({ order, stages }: { order: SpartaPreviewOrder; stages: SpartaReconciliation["pilot"]["stages"] }) {
  return <tr>
    <td data-label="Order"><OrderIdentity order={order} /><details className={styles.previewLineage}><summary>Tanggal proses</summary><dl>
      {Object.entries(milestoneLabels).map(([field, label]) => <div key={field}><dt>{label}</dt><dd>{order.milestones?.[field] || "—"}</dd></div>)}
    </dl></details></td>
    <td data-label="Monitoring SPARTA">{order.monitoring?.length ? <ul className={styles.previewObservations}>{order.monitoring.map(item => <li key={item.sourceId}>
      <strong>{stages.find(stage => stage.id === item.stage)?.label}</strong><small>{item.status} · Target {item.target} · Realisasi {item.realization}</small>
    </li>)}</ul> : <span className={styles.subtle}>Monitoring belum tercatat</span>}</td>
  </tr>;
}

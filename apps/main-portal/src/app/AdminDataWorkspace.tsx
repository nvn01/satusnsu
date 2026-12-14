"use client";

import Link from "./PortalRouting";
import { useRouter, useSearchParams } from "./PortalRouting";
import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { AlertCircle, ArrowRight, Check, ChevronLeft, ChevronRight, FileText, LoaderCircle, RefreshCw, Upload, X } from "lucide-react";
import { useEntryValue } from "../lib/use-portal-resource";
import { apiFetch } from "../lib/portal-api";
import {
  adminBytes, adminDate, adminErrorMessage, adminEventLabel, adminFileError, adminHasCompleteReport, adminJobActive, adminJobRetryable, adminPageCount,
  adminProgress, adminSections, adminStatus, adminTone,
  type AdminCheck, type AdminEvent, type AdminImport, type AdminIssue, type AdminOverview,
  type AdminPage, type AdminSection, type AdminSystem,
} from "../lib/admin-data";
import { usePortalAccount } from "./PortalAccount";
import styles from "./admin-data.module.css";
import AdminSpartaPreview from "./AdminSpartaPreview";
import AdminSpartaHistory from "./AdminSpartaActions";
import AdminIssuePanel from "./AdminIssuePanel";
import AdminSystemControls from "./AdminSystemControls";
import type { AdminCandidate } from "../lib/admin-data";

const endpoint = "/api/admin-data";
const number = (value: number) => value.toLocaleString("id-ID");
const ranges = [{ value: "1h", label: "1 jam terakhir" }, { value: "24h", label: "24 jam terakhir" }, { value: "7d", label: "7 hari terakhir" }, { value: "30d", label: "30 hari terakhir" }];
const uuid = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;
const jobTabs = ["summary", "evidence", "preview", "history"];
function positivePage(value: string | null) {
  const page = Number(value);
  return Number.isInteger(page) && page >= 1 && page <= 10000 ? page : 1;
}

async function responseData<T>(response: Response): Promise<T> {
  const body = await response.json().catch(() => null);
  if (!response.ok) {
    const message = typeof body?.error === "string" ? body.error : `Data belum dapat dimuat (${response.status}).`;
    throw new Error(adminErrorMessage(message, response.headers.get("X-Request-ID"), body));
  }
  if (!body) throw new Error("Respons aplikasi belum dapat dibaca. Coba muat ulang.");
  return body as T;
}

// A resource belongs to its complete URL. Changing a filter cannot display an older
// response under the new heading, and an aborted request cannot replace fresh data.
function useAdminResource<T>(path: string | null, refreshKey = 0, poll = false) {
  const { initial, consume, receivedAt } = useEntryValue<T>(path);
  const [state, setState] = useState<{ path: string | null; data: T | null; error: string; busy: boolean; receivedAt: string }>({ path, data: initial ?? null, error: "", busy: !initial, receivedAt: initial ? receivedAt : "" });
  useEffect(() => {
    if (!path) return;
    const controller = new AbortController();
    let timeout: ReturnType<typeof setTimeout> | undefined;
    let first = true;
    async function load() {
      if (controller.signal.aborted) return;
      if (!first && document.visibilityState === "hidden") { timeout = setTimeout(load, 5000); return; }
      if (first) setState(previous => ({ path, data: previous.path === path ? previous.data : null, error: "", busy: true, receivedAt: previous.path === path ? previous.receivedAt : "" }));
      let forbidden = false;
      try {
        const response = await apiFetch(path as string, { credentials: "same-origin", cache: "no-store", signal: controller.signal });
        forbidden = response.status === 403;
        const data = await responseData<T>(response);
        if (!controller.signal.aborted) setState({ path, data, error: "", busy: false, receivedAt: new Date().toISOString() });
      } catch (cause) {
        if (!controller.signal.aborted && !(cause instanceof DOMException && cause.name === "AbortError")) setState(previous => ({ path, data: !forbidden && previous.path === path ? previous.data : null, error: cause instanceof Error ? cause.message : "Data belum dapat dimuat.", busy: false, receivedAt: !forbidden && previous.path === path ? previous.receivedAt : "" }));
      } finally {
        first = false;
        if (poll && !forbidden && !controller.signal.aborted) timeout = setTimeout(load, 5000);
      }
    }
    if (consume()) {
      first = false;
      if (poll) timeout = setTimeout(load, 5000);
    } else void load();
    return () => { controller.abort(); clearTimeout(timeout); };
  }, [path, refreshKey, poll, consume]);
  return state.path === path ? state : { path, data: null, error: "", busy: true, receivedAt: "" };
}

function Status({ value }: { value: string }) {
  return <span className={styles.status} data-tone={adminTone(value)}>{adminStatus(value)}</span>;
}

function Empty({ children }: { children: ReactNode }) { return <p className={styles.empty}>{children}</p>; }

function ResourceMessage({ busy, error, hasData, receivedAt }: { busy: boolean; error: string; hasData: boolean; receivedAt: string }) {
  if (error) return <div className={styles.error} role="alert"><AlertCircle size={17} aria-hidden="true" /><div>{error}{hasData ? <small>Data terakhir yang berhasil dimuat: {adminDate(receivedAt)}.</small> : null}</div></div>;
  if (busy && !hasData) return <p className={styles.loading} role="status"><LoaderCircle size={17} className={styles.spin} aria-hidden="true" />Memuat data…</p>;
  return null;
}

function Pagination({ page, total, pageSize, busy, onPage }: { page: number; total: number; pageSize: number; busy: boolean; onPage: (page: number) => void }) {
  const pages = adminPageCount(total, pageSize);
  return <nav className={styles.pagination} aria-label="Halaman daftar"><span>{number(total)} catatan</span><div><button type="button" disabled={busy || page <= 1} onClick={() => onPage(page - 1)} aria-label="Halaman sebelumnya"><ChevronLeft size={16} aria-hidden="true" /></button><span>Hal {page} / {pages}</span><button type="button" disabled={busy || page >= pages} onClick={() => onPage(page + 1)} aria-label="Halaman berikutnya"><ChevronRight size={16} aria-hidden="true" /></button></div></nav>;
}

function CheckStrip({ checks }: { checks: AdminCheck[] }) {
  return <ul className={styles.checkStrip} aria-label="Pemeriksaan komponen">{checks.map(check => <li key={check.key}><strong>{check.label}</strong><Status value={check.status} /><small>{check.message}</small></li>)}</ul>;
}

function JobTable({ jobs, onSelect }: { jobs: AdminImport[]; onSelect: (id: string) => void }) {
  if (!jobs.length) return <Empty>Belum ada file yang diunggah. Unggah backup SQL untuk memeriksa formatnya.</Empty>;
  return <div className={styles.tableWrap}><table className={styles.table}><thead><tr><th scope="col">File backup</th><th scope="col">Diterima</th><th scope="col">Tahap</th><th scope="col">Hasil</th><th scope="col">Aksi</th></tr></thead><tbody>{jobs.map(job => <tr key={job.id}><td data-label="File backup"><strong className={styles.clamp}>{job.fileName}</strong><small>{adminBytes(job.fileSize)} · Percobaan {job.attempt}</small></td><td data-label="Diterima">{adminDate(job.createdAt)}</td><td data-label="Tahap"><Status value={job.status} />{adminJobActive(job) ? <small>{adminStatus(job.stage)}</small> : null}</td><td data-label="Hasil">{adminHasCompleteReport(job) ? <>{number(job.report.tables)} tabel<small>{job.report.schemaOnly ? "Hanya struktur, tanpa data" : `${number(job.report.dataTables)} tabel berisi INSERT`}</small></> : job.status === "failed" ? <span className={styles.clamp}>{job.errorMessage || "Pemeriksaan gagal; hasil lengkap belum tersedia."}</span> : job.status === "cancelled" ? "Pemeriksaan dibatalkan" : "Belum tersedia"}</td><td data-label="Aksi"><button type="button" className={styles.textButton} aria-label={`Rincian ${job.fileName}`} onClick={() => onSelect(job.id)}>Rincian <ArrowRight size={14} aria-hidden="true" /></button></td></tr>)}</tbody></table></div>;
}

function IssueTable({ issues, onSelect }: { issues: AdminIssue[]; onSelect: (issue: AdminIssue) => void }) {
  if (!issues.length) return <Empty>Tidak ada masalah tercatat pada periode ini. Cakupan pemantauan tersedia di bagian Sistem.</Empty>;
  return <div className={styles.tableWrap}><table className={`${styles.table} ${styles.issueTable}`}><thead><tr><th scope="col">Masalah</th><th scope="col">Fitur</th><th scope="col">Kejadian tercatat</th><th scope="col">Terakhir</th><th scope="col">Aksi</th></tr></thead><tbody>{issues.map(issue => <tr key={issue.id}><td data-label="Masalah"><strong className={styles.clamp}>{issue.title}</strong><small>{issue.code}</small></td><td data-label="Fitur">{issue.feature}</td><td data-label="Kejadian tercatat">{number(issue.count)}<small>{adminStatus(issue.status)}</small></td><td data-label="Terakhir">{adminDate(issue.lastAt)}</td><td data-label="Aksi"><button type="button" className={styles.textButton} onClick={() => onSelect(issue)}>Rincian <ArrowRight size={14} aria-hidden="true" /></button></td></tr>)}</tbody></table></div>;
}

function EventTable({ events, onJob }: { events: AdminEvent[]; onJob: (id: string) => void }) {
  if (!events.length) return <Empty>Belum ada event pada pilihan ini.</Empty>;
  return <div className={styles.tableWrap}><table className={`${styles.table} ${styles.eventTable}`}><thead><tr><th scope="col">Waktu</th><th scope="col">Event</th><th scope="col">Keterangan</th><th scope="col">Aksi</th></tr></thead><tbody>{events.map(event => <tr key={event.id}><td data-label="Waktu">{adminDate(event.occurredAt)}</td><td data-label="Event"><strong>{adminEventLabel(event.eventType)}</strong><small>{adminStatus(event.status)}</small></td><td data-label="Keterangan">{event.message}</td><td data-label="Aksi">{event.jobId ? <button type="button" className={styles.textButton} aria-label={`Buka pekerjaan ${event.jobId}`} onClick={() => onJob(event.jobId as string)}>Pekerjaan</button> : "—"}</td></tr>)}</tbody></table></div>;
}

function Drawer({ title, subtitle, children, onClose }: { title: string; subtitle?: string; children: ReactNode; onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  useEffect(() => {
    const dialog = ref.current;
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const overflow = document.body.style.overflow;
    dialog?.showModal();
    document.body.style.overflow = "hidden";
    return () => { dialog?.close(); document.body.style.overflow = overflow; if (previous?.isConnected) previous.focus({ preventScroll: true }); };
  }, []);
  return <dialog ref={ref} className={styles.drawer} aria-labelledby={titleId} onCancel={onClose}><header className={styles.drawerHead}><div><h2 id={titleId}>{title}</h2>{subtitle ? <p>{subtitle}</p> : null}</div><button autoFocus type="button" aria-label="Tutup rincian" onClick={onClose}><X size={21} aria-hidden="true" /></button></header><div className={styles.drawerBody}>{children}</div></dialog>;
}

function JobDrawer({ id, tab, onTab, onClose, onChange }: { id: string; tab: string; onTab: (value: string) => void; onClose: () => void; onChange: () => void }) {
  const [refresh, setRefresh] = useState(0);
  const resource = useAdminResource<{ job: AdminImport; events: AdminEvent[]; candidate?: AdminCandidate | null }>(`${endpoint}/imports/${encodeURIComponent(id)}`, refresh, true);
  const job = resource.data?.job;
  const [mutation, setMutation] = useState<"cancel" | "retry" | null>(null);
  const [actionError, setActionError] = useState("");
  const [actionMessage, setActionMessage] = useState("");
  const mutationRef = useRef<AbortController | null>(null);
  useEffect(() => () => mutationRef.current?.abort(), []);
  async function act(action: "cancel" | "retry") {
    if (mutationRef.current) return;
    const controller = new AbortController();
    mutationRef.current = controller;
    setMutation(action); setActionError(""); setActionMessage("");
    try {
      await responseData<{ job: AdminImport }>(await apiFetch(`${endpoint}/imports/${encodeURIComponent(id)}/${action}`, { method: "POST", credentials: "same-origin", signal: controller.signal }));
      if (!controller.signal.aborted) { setActionMessage(action === "cancel" ? "Permintaan pembatalan telah dicatat." : "Pemeriksaan masuk antrean kembali."); setRefresh(value => value + 1); onChange(); }
    } catch (cause) {
      if (!controller.signal.aborted) setActionError(cause instanceof Error ? cause.message : "Tindakan belum dapat dilakukan.");
    } finally {
      if (!controller.signal.aborted) { mutationRef.current = null; setMutation(null); }
    }
  }
  return <Drawer title={job?.fileName || "Rincian pembaruan"} subtitle={`Pekerjaan ${id}`} onClose={onClose}><ResourceMessage {...resource} hasData={!!job} />{job ? <><div className={styles.jobState}><Status value={job.status} /><span>{adminStatus(job.stage)}</span>{adminJobActive(job) ? <LoaderCircle size={16} className={styles.spin} aria-label="Pemeriksaan berlangsung" /> : null}</div><p className={styles.notice}><Check size={16} aria-hidden="true" />Pemeriksaan ini tidak mengubah data aplikasi.</p><div className={styles.tabs} role="group" aria-label="Rincian pekerjaan">{[{ value: "summary", label: "Ringkasan" }, { value: "evidence", label: "Hasil pemeriksaan" }, { value: "preview", label: "Pratinjau" }, { value: "history", label: "Riwayat" }].map(item => <button type="button" key={item.value} aria-pressed={tab === item.value} className={tab === item.value ? styles.selected : ""} onClick={() => onTab(item.value)}>{item.label}</button>)}</div>{tab === "summary" ? <><dl className={styles.details}><div><dt>Diterima</dt><dd>{adminDate(job.createdAt)}</dd></div><div><dt>Terakhir diperbarui</dt><dd>{adminDate(job.updatedAt)}</dd></div><div><dt>Ukuran</dt><dd>{adminBytes(job.fileSize)}</dd></div><div><dt>Percobaan</dt><dd>{job.attempt}</dd></div><div className={styles.full}><dt>SHA-256</dt><dd className={styles.mono}>{job.checksum || "Belum tersedia"}</dd></div><div className={styles.full}><dt>Waktu backup / cutoff bisnis</dt><dd>Belum diverifikasi dari isi sumber.</dd></div></dl>{job.knownBatch ? <p className={styles.notice}>Checksum cocok dengan batch sumber yang sudah tercatat. Status batch: {job.knownBatch.status}. Unggah ulang tidak menerapkan ulang data.</p> : null}{adminJobActive(job) && job.progressUnit ? <p className={styles.subtle}>{number(job.progressCompleted)} {job.progressUnit}{job.progressTotal ? ` dari ${number(job.progressTotal)}` : " diperiksa"}. Progres mengikuti pekerjaan server.</p> : null}{job.errorMessage ? <div className={styles.error} role="alert"><AlertCircle size={17} aria-hidden="true" /><div>{job.errorMessage}{job.errorCode ? <small>Referensi: {job.errorCode}</small> : null}</div></div> : null}<div className={styles.actions}>{adminJobActive(job) ? <button type="button" disabled={!!mutation} onClick={() => void act("cancel")}>{mutation === "cancel" ? "Membatalkan…" : "Batalkan pemeriksaan"}</button> : adminJobRetryable(job) ? <button type="button" className={styles.primary} disabled={!!mutation} onClick={() => void act("retry")}>{mutation === "retry" ? "Mengantrekan…" : "Periksa ulang file ini"}</button> : null}</div></> : tab === "evidence" ? adminHasCompleteReport(job) ? <InspectionReport report={job.report} /> : job.status === "failed" ? <p className={styles.error} role="alert">{job.errorMessage || "Pemeriksaan gagal; hasil lengkap belum tersedia."}</p> : <Empty>{job.status === "cancelled" ? "Pemeriksaan dibatalkan. Hasil lengkap belum tersedia." : "Hasil lengkap belum tersedia. Tahap pekerjaan akan diperbarui otomatis."}</Empty> : tab === "preview" ? adminHasCompleteReport(job) && !job.report.schemaOnly ? <AdminSpartaPreview key={job.id} uploadId={job.id} report={job.report} candidateId={resource.data?.candidate?.id} onChange={() => { setRefresh(value => value + 1); onChange(); }} /> : <Empty>Selesaikan pemeriksaan backup berisi data sebelum membuat pratinjau.</Empty> : <EventTable events={resource.data?.events || []} onJob={() => onTab("summary")} />}{actionError ? <p role="alert" className={styles.error}>{actionError}</p> : null}{actionMessage ? <p role="status" className={styles.notice}>{actionMessage}</p> : null}</> : null}</Drawer>;
}

function InspectionReport({ report }: { report: NonNullable<AdminImport["report"]> }) {
  const [tablePage, setTablePage] = useState(1);
  const [query, setQuery] = useState("");
  const filtered = report.findings.filter(table => table.name.toLowerCase().includes(query.toLowerCase()));
  const page = Math.min(tablePage, adminPageCount(filtered.length, 15));
  return <><dl className={styles.details}><div><dt>Format</dt><dd>{report.format ? adminStatus(report.format) : "Belum dikenali"}</dd></div><div><dt>Klasifikasi</dt><dd>{report.schemaOnly ? "Hanya struktur" : adminStatus(report.classification)}</dd></div><div><dt>Tabel struktur</dt><dd>{number(report.tables)}</dd></div><div><dt>Tabel berisi INSERT</dt><dd>{number(report.dataTables)}</dd></div><div className={styles.full}><dt>Pernyataan INSERT</dt><dd>{number(report.insertStatements)} pernyataan · bukan jumlah baris data</dd></div></dl>{report.warnings?.length ? <section className={styles.warnings}><h3>Perlu diperiksa</h3><ul>{report.warnings.map((warning, index) => <li key={index}>{warning}</li>)}</ul></section> : null}<div className={styles.toolbar}><label className={styles.search}>Cari tabel<input type="search" value={query} maxLength={100} onChange={event => { setQuery(event.target.value); setTablePage(1); }} placeholder="Nama tabel sumber" /></label></div>{filtered.length ? <div className={styles.tableWrap}><table className={`${styles.table} ${styles.findingsTable}`}><thead><tr><th scope="col">Tabel sumber</th><th scope="col">Data</th><th scope="col">INSERT</th></tr></thead><tbody>{filtered.slice((page - 1) * 15, page * 15).map(table => <tr key={table.name}><td data-label="Tabel sumber" className={styles.mono}>{table.name}</td><td data-label="Data">{table.hasData ? "Ada INSERT" : "Tanpa INSERT"}</td><td data-label="INSERT">{number(table.insertStatements)}</td></tr>)}</tbody></table></div> : <Empty>Tidak ada tabel yang cocok.</Empty>}<Pagination page={page} total={filtered.length} pageSize={15} busy={false} onPage={setTablePage} /></>;
}

function IssueDrawer({ issue, onClose, onJob }: { issue: AdminIssue; onClose: () => void; onJob: (id: string) => void }) {
  return <Drawer title={issue.title} subtitle={issue.feature} onClose={onClose}><dl className={styles.details}><div><dt>Kejadian pada daftar</dt><dd>{number(issue.count)}</dd></div><div><dt>Terakhir pada daftar</dt><dd>{adminDate(issue.lastAt)}</dd></div></dl><AdminIssuePanel issue={issue} onJob={onJob} /></Drawer>;
}

function OperationalPlot({ id, title, max, first, last, children }: { id: string; title: string; max: number; first: string; last: string; children: ReactNode }) {
  return <div className={styles.metricPlot}><div className={styles.yAxis} aria-hidden="true"><span>{number(max)}</span><span>{number(Math.round(max / 2))}</span><span>0</span></div><div className={styles.plotArea}><svg viewBox="0 0 700 120" preserveAspectRatio="none" className={styles.chart} role="img" aria-labelledby={id}><title id={id}>{title}</title>{[5, 60, 115].map(y => <line key={y} x1={0} x2={700} y1={y} y2={y} stroke="#dee8ef" />)}{children}</svg><div className={styles.xAxis}><time dateTime={first}>{adminDate(first)}</time>{last !== first ? <time dateTime={last}>{adminDate(last)}</time> : null}</div></div></div>;
}

function Telemetry({ telemetry }: { telemetry: AdminOverview["telemetry"] }) {
  const titleId = useId();
  const latencyTitleId = useId();
  const series = telemetry.series || [];
  if (!telemetry.startedAt) return <section className={styles.panel}><header><h2>Pemantauan request</h2><span className={styles.subtle}>Belum terkumpul</span></header><Empty>Grafik request dan waktu respons akan tampil setelah pencatatan dimulai. Jumlah error tidak diasumsikan nol.</Empty></section>;
  const max = Math.max(1, ...series.map(point => point.requests));
  const width = 700, plotHeight = 110;
  const first = Date.parse(series[0]?.at || ""), last = Date.parse(series.at(-1)?.at || "");
  const x = (at: string) => first === last ? width / 2 : 14 + (Date.parse(at) - first) / (last - first) * (width - 28);
  const barWidth = Math.max(1, Math.min(24, (width - 64) / Math.max(1, series.length) - 4));
  const countSummary = telemetry.errors === null || telemetry.requests === null ? "Belum terkumpul" : `${number(telemetry.errors)} gagal / ${number(telemetry.requests)} request`;
  const latencyValues = series.flatMap(point => [point.p50Ms, point.p95Ms]).filter((value): value is number => typeof value === "number" && Number.isFinite(value));
  const latencyMax = Math.max(1, ...latencyValues);
  function latencySegments(key: "p50Ms" | "p95Ms") {
    const segments: string[] = [];
    let segment: string[] = [];
    for (const point of series) {
      const value = point[key];
      if (typeof value === "number" && Number.isFinite(value)) segment.push(`${x(point.at)},${5 + plotHeight - value / latencyMax * plotHeight}`);
      else if (segment.length) { segments.push(segment.join(" ")); segment = []; }
    }
    if (segment.length) segments.push(segment.join(" "));
    return segments;
  }
  return <><div className={styles.telemetryGrid}>
    <section className={styles.panel}><header><h2>Request & kegagalan</h2><span className={styles.subtle}>{countSummary}</span></header>
      {series.length ? <><OperationalPlot id={titleId} title={`Jumlah request dan kegagalan per interval. ${countSummary}.`} max={max} first={series[0].at} last={series.at(-1)?.at || series[0].at}>{series.map(point => <g key={point.at}><rect x={x(point.at) - barWidth / 2} y={5 + plotHeight - point.requests / max * plotHeight} width={barWidth} height={point.requests / max * plotHeight} fill="#08779d" /><rect x={x(point.at) - barWidth / 2} y={5 + plotHeight - point.errors / max * plotHeight} width={barWidth} height={point.errors / max * plotHeight} fill="#c85738" /></g>)}</OperationalPlot><div className={styles.legend}><span><i />Request</span><span><i className={styles.errorMark} />Gagal (5xx)</span></div></> : <Empty>Belum ada interval request pada periode ini.</Empty>}
    </section>
    <section className={styles.panel}><header><h2>Waktu respons</h2><span className={styles.subtle}>Perkiraan p50 / p95 · ms</span></header>
      {latencyValues.length ? <><OperationalPlot id={latencyTitleId} title="Perkiraan batas bucket p50 dan p95 waktu respons per interval, dalam milidetik." max={latencyMax} first={series[0].at} last={series.at(-1)?.at || series[0].at}>{(["p50Ms", "p95Ms"] as const).map((key, index) => <g key={key}>{latencySegments(key).map((points, segmentIndex) => <polyline key={segmentIndex} points={points} fill="none" stroke={index ? "#806b9c" : "#08779d"} strokeWidth={2} strokeDasharray={index ? "5 3" : undefined} vectorEffect="non-scaling-stroke" />)}{series.map(point => typeof point[key] === "number" ? <circle key={point.at} cx={x(point.at)} cy={5 + plotHeight - (point[key] as number) / latencyMax * plotHeight} r={2.5} fill={index ? "#806b9c" : "#08779d"} /> : null)}</g>)}</OperationalPlot><div className={styles.legend}><span><i />p50</span><span><i className={styles.latencyMark} />p95</span></div><p className={styles.subtle}>Perkiraan batas bucket. Interval tanpa nilai tidak disambungkan.</p></> : <Empty>Nilai p50/p95 belum tersedia pada periode ini.</Empty>}
    </section>
  </div><p className={styles.observed}>Pencatatan mulai {adminDate(telemetry.startedAt)}{!telemetry.complete ? " · Cakupan belum lengkap" : ""}{telemetry.dropped ? ` · ${number(telemetry.dropped)} event tidak tertampung` : ""}.</p></>;
}

function Overview({ range, refresh, onJob, onIssue }: { range: string; refresh: number; onJob: (id: string) => void; onIssue: (issue: AdminIssue) => void }) {
  const resource = useAdminResource<AdminOverview>(`${endpoint}/overview?range=${range}`, refresh, true);
  const data = resource.data;
  return <><ResourceMessage {...resource} hasData={!!data} />{data ? <><CheckStrip checks={data.checks} /><div className={styles.overviewGrid}><section className={styles.panel}><header><h2>Perlu ditangani</h2><Link href="/admin-data/issues">Semua masalah <ArrowRight size={14} aria-hidden="true" /></Link></header><IssueTable issues={data.issues} onSelect={onIssue} /></section><section className={styles.panel}><header><h2>Sumber SPARTA aktif</h2><Link href="/admin-data/imports">Pembaruan <ArrowRight size={14} aria-hidden="true" /></Link></header>{data.activeSource ? <dl className={styles.sourceDetails}><div><dt>File batch</dt><dd>{data.activeSource.fileName || "Belum diketahui"}</dd></div><div><dt>Waktu sumber tercatat</dt><dd>{adminDate(data.activeSource.sourceAsOf)}</dd></div><div><dt>Batch diterapkan</dt><dd>{adminDate(data.activeSource.appliedAt)}</dd></div></dl> : <Empty>Belum ada batch SPARTA diterapkan yang tercatat.</Empty>}<p className={styles.note}>Sumber berubah setelah pratinjau disetujui dan pemeriksaan penerapan lulus. Tanggal sumber kosong tetap belum diketahui.</p></section></div><section className={styles.panel}><header><h2>Pekerjaan terbaru</h2><Link href="/admin-data/imports">Lihat riwayat <ArrowRight size={14} aria-hidden="true" /></Link></header><JobTable jobs={data.recentJobs} onSelect={onJob} /></section><Telemetry telemetry={data.telemetry} /><Usage usage={data.usage} /><p className={styles.observed}>Diamati {adminDate(resource.receivedAt)} · Ringkasan diperiksa otomatis saat halaman aktif.</p></> : null}</>;
}

function UploadBackup({ limit, onAccepted, onRefresh }: { limit: number; onAccepted: (job: AdminImport, duplicate: boolean) => void; onRefresh: () => void }) {
  const input = useRef<HTMLInputElement>(null);
  const request = useRef<XMLHttpRequest | null>(null);
  const [file, setFile] = useState<File | null>(null);
  const [error, setError] = useState("");
  const [progress, setProgress] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);
  const [sent, setSent] = useState(false);
  const [dragging, setDragging] = useState(false);
  useEffect(() => () => { const current = request.current; if (current) { current.onload = null; current.onerror = null; current.onabort = null; current.ontimeout = null; current.upload.onprogress = null; current.abort(); } }, []);
  function choose(files: FileList | null) {
    if (busy || !files?.length) return;
    if (files.length !== 1) { setError("Unggah satu backup SQL untuk setiap pekerjaan."); return; }
    const chosen = files[0];
    const problem = adminFileError(chosen, limit);
    if (problem) { setFile(null); setError(problem); return; }
    setFile(chosen); setError(""); setProgress(null); setSent(false);
  }
  function upload() {
    if (!file || request.current) return;
    const problem = adminFileError(file, limit);
    if (problem) { setError(problem); return; }
    const xhr = new XMLHttpRequest();
    request.current = xhr;
    setBusy(true); setError(""); setProgress(0); setSent(false);
    xhr.open("POST", `${endpoint}/imports`);
    xhr.withCredentials = true;
    xhr.timeout = 15 * 60 * 1000;
    xhr.upload.onprogress = event => { setProgress(event.lengthComputable ? adminProgress(event.loaded, event.total) : null); if (event.lengthComputable && event.loaded >= event.total) setSent(true); };
    const finish = () => { request.current = null; setBusy(false); };
    xhr.onload = () => {
      finish();
      if (xhr.status === 401) { window.location.replace("/login"); return; }
      let body: { job?: AdminImport; duplicate?: boolean; error?: string } | null = null;
      try { body = JSON.parse(xhr.responseText); } catch { /* A proxy failure may return HTML instead of JSON. */ }
      if (xhr.status >= 200 && xhr.status < 300 && body?.job?.id) {
        setFile(null); setProgress(null); setSent(false); if (input.current) input.current.value = "";
        onAccepted(body.job, !!body.duplicate);
      } else { setError(adminErrorMessage(typeof body?.error === "string" ? body.error : `Unggah belum selesai (${xhr.status}). Periksa riwayat sebelum mencoba lagi.`, xhr.getResponseHeader("X-Request-ID"), body)); onRefresh(); }
    };
    xhr.onerror = () => { finish(); setError("Koneksi terputus. Periksa riwayat untuk memastikan apakah file sudah diterima sebelum mengunggah ulang."); onRefresh(); };
    xhr.ontimeout = () => { finish(); setError("Batas waktu unggah tercapai. Periksa riwayat sebelum mengunggah ulang."); onRefresh(); };
    xhr.onabort = () => { finish(); setProgress(null); setSent(false); setError("Pengiriman dihentikan. Jika file sudah diterima server, pemeriksaan tetap terlihat di riwayat."); onRefresh(); };
    const form = new FormData(); form.append("file", file); xhr.send(form);
  }
  return <section className={styles.uploadPanel} aria-labelledby="backup-upload-title"><header><h2 id="backup-upload-title">Periksa backup SPARTA</h2><span className={styles.status} data-tone="neutral">Pemeriksaan file</span></header><p className={styles.subtle}>Pilih file db_sparta_(tanggal backup).sql. Isi SQL diperiksa tanpa dijalankan pada database aplikasi.</p><div className={`${styles.dropzone}${dragging ? ` ${styles.dragging}` : ""}`} onDragOver={event => { event.preventDefault(); if (!busy) setDragging(true); }} onDragLeave={event => { if (!event.currentTarget.contains(event.relatedTarget as Node)) setDragging(false); }} onDrop={event => { event.preventDefault(); setDragging(false); choose(event.dataTransfer.files); }}><Upload size={23} aria-hidden="true" /><div><strong>{file ? file.name : "Tarik satu file SQL ke sini"}</strong><span>{file ? adminBytes(file.size) : limit ? `.sql · maksimum ${adminBytes(limit)}` : "Memeriksa batas unggah…"}</span></div><input ref={input} id="admin-backup-file" type="file" accept=".sql" disabled={busy || !limit} onChange={event => choose(event.target.files)} aria-label="Pilih backup SPARTA SQL" /><label htmlFor="admin-backup-file" className={styles.fileLabel} data-disabled={busy || !limit}>Pilih file</label></div>{busy ? <div className={styles.uploadProgress} role="status"><div><span>{sent ? "File terkirim · menunggu konfirmasi server…" : "Mengunggah file…"}</span>{progress !== null ? <strong>{progress}%</strong> : null}</div><progress max={100} {...(progress === null ? {} : { value: progress })} aria-label="Progres pengiriman file" /><small>Menutup halaman tidak membatalkan pekerjaan yang sudah diterima server.</small></div> : null}<div className={styles.uploadFooter}>{!busy ? <span className={styles.subtle}>{file ? "File dipilih. Unggah untuk memulai pemeriksaan format." : "Hasil dan riwayat tetap tersedia setelah halaman ditutup."}</span> : null}{busy ? <button type="button" onClick={() => request.current?.abort()}>Hentikan pengiriman</button> : <button type="button" className={styles.primary} disabled={!file || !limit} onClick={upload}><Upload size={16} aria-hidden="true" />Unggah & periksa</button>}</div>{error ? <p role="alert" className={styles.error}>{error}</p> : null}</section>;
}

function Imports({ refresh, onRefresh, onJob, tab, page, onState }: { refresh: number; onRefresh: () => void; onJob: (id: string) => void; tab: string; page: number; onState: (changes: Record<string, string | null>) => void }) {
  const [message, setMessage] = useState("");
  const history = useAdminResource<AdminPage<AdminImport>>(`${endpoint}/imports?page=${page}&pageSize=10`, refresh, true);
  const system = useAdminResource<AdminSystem>(`${endpoint}/system`, refresh);
  return <><div className={styles.tabs} role="group" aria-label="Pembaruan sumber"><button type="button" aria-pressed={tab === "checks"} className={tab === "checks" ? styles.selected : ""} onClick={() => onState({ importTab: null })}>Pemeriksaan & pratinjau</button><button type="button" aria-pressed={tab === "history"} className={tab === "history" ? styles.selected : ""} onClick={() => onState({ importTab: "history" })}>Versi sumber & pemulihan</button></div>{tab === "history" ? <AdminSpartaHistory /> : <><ResourceMessage {...system} hasData={!!system.data} /><UploadBackup limit={system.data?.limits.maxUploadBytes || 0} onAccepted={(job, duplicate) => { setMessage(duplicate ? "File ini sudah tercatat. Hasil pemeriksaan sebelumnya dibuka kembali." : "File diterima. Pemeriksaan dilanjutkan di server."); onRefresh(); onJob(job.id); }} onRefresh={onRefresh} />{message ? <p className={styles.notice} role="status">{message}</p> : null}<section className={styles.panel}><header><h2>Riwayat pemeriksaan</h2><span className={styles.subtle}>Upload tidak mengubah data aplikasi</span></header><ResourceMessage {...history} hasData={!!history.data} />{history.data ? <><JobTable jobs={history.data.items} onSelect={onJob} /><Pagination page={page} pageSize={history.data.pageSize} total={history.data.total} busy={history.busy} onPage={value => onState({ importPage: value === 1 ? null : String(value) })} /></> : null}</section></>}</>;
}

function Issues({ range, refresh, onJob, onIssue, tab, search, page, status, onState }: { range: string; refresh: number; onJob: (id: string) => void; onIssue: (issue: AdminIssue) => void; tab: string; search: string; page: number; status: string; onState: (changes: Record<string, string | null>) => void }) {
  const queryString = new URLSearchParams({ range, q: search, page: String(page), pageSize: "15", ...(tab === "issues" ? { status } : {}) }).toString();
  const issues = useAdminResource<AdminPage<AdminIssue>>(tab === "issues" ? `${endpoint}/issues?${queryString}` : null, refresh, true);
  const events = useAdminResource<AdminPage<AdminEvent>>(tab === "events" ? `${endpoint}/events?${queryString}` : null, refresh, true);
  const resource = tab === "issues" ? issues : events;
  return <><div className={styles.tabs} role="group" aria-label="Jenis pemantauan">{[{ id: "issues", label: "Masalah" }, { id: "events", label: "Log aktivitas" }].map(item => <button key={item.id} type="button" className={tab === item.id ? styles.selected : ""} aria-pressed={tab === item.id} onClick={() => { onState({ monitor: item.id === "issues" ? null : item.id, page: null }); }}>{item.label}</button>)}</div><form className={styles.toolbar} onSubmit={event => { event.preventDefault(); onState({ q: String(new FormData(event.currentTarget).get("q") || "").trim(), page: null }); }}><label className={styles.search}>Cari referensi<input key={search} name="q" type="search" maxLength={100} defaultValue={search} placeholder="Kode error, ID request/pekerjaan, atau nama file" /></label>{tab === "issues" ? <label>Status<select value={status} onChange={e => { onState({ status: e.target.value, page: null }); }}>{[{ id: "", label: "Semua status" }, { id: "new", label: "Baru" }, { id: "in_progress", label: "Ditangani" }, { id: "waiting_source", label: "Menunggu sumber" }, { id: "waiting_developer", label: "Menunggu pengembang" }, { id: "resolved", label: "Selesai" }].map(item => <option key={item.id} value={item.id}>{item.label}</option>)}</select></label> : null}<button type="submit">Cari</button>{search ? <button type="button" onClick={() => { onState({ q: null, page: null }); }}>Reset</button> : null}</form><ResourceMessage {...resource} hasData={!!resource.data} /><section className={styles.panel}><header><h2>{tab === "issues" ? "Masalah tercatat" : "Log aktivitas admin"}</h2><span className={styles.subtle}>Periode: {ranges.find(item => item.value === range)?.label}</span></header>{tab === "issues" && issues.data ? <IssueTable issues={issues.data.items} onSelect={onIssue} /> : tab === "events" && events.data ? <EventTable events={events.data.items} onJob={onJob} /> : null}{resource.data ? <Pagination page={page} total={resource.data.total} pageSize={resource.data.pageSize} busy={resource.busy} onPage={value => onState({ page: value === 1 ? null : String(value) })} /> : null}</section><p className={styles.note}>Kejadian baru membuka kembali masalah yang sudah selesai. Diagnosis dan tindakan lanjutan tersedia pada Rincian.</p></>;
}

function System({ refresh, onChange }: { refresh: number; onChange: () => void }) {
  const resource = useAdminResource<AdminSystem>(`${endpoint}/system`, refresh, true);
  const data = resource.data;
  return <><ResourceMessage {...resource} hasData={!!data} />{data ? <><CheckStrip checks={data.checks} /><AdminSystemControls data={data} refresh={refresh} onChange={onChange} /><details className={styles.panel}><summary className={styles.controlSummary}>Versi API: {data.version} · kemampuan sistem</summary><div className={styles.tableWrap}><table className={styles.table}><thead><tr><th>Kemampuan</th><th>Status</th><th>Keterangan</th></tr></thead><tbody>{data.capabilities.map(item => <tr key={item.key}><td data-label="Kemampuan">{item.label}</td><td data-label="Status"><Status value={item.status} /></td><td data-label="Keterangan">{item.message}</td></tr>)}</tbody></table></div></details></> : null}</>;
}

function Usage({ usage }: { usage: AdminOverview["usage"] }) {
  return <section className={styles.panel}><header><h2>Pemakaian halaman</h2><span className={styles.subtle}>{usage?.complete ? "Cakupan lengkap" : "Cakupan belum lengkap"}</span></header>{usage?.counts ? <><dl className={styles.inlineDetails}><div><dt>Tampilan halaman</dt><dd>{number(usage.counts.pageViews)}</dd></div><div><dt>Error browser</dt><dd>{number(usage.counts.frontendErrors)}</dd></div><div><dt>Permintaan ekspor</dt><dd>{number(usage.counts.exportRequests)}</dd></div></dl><div className={styles.tableWrap}><table className={styles.table}><thead><tr><th>Halaman</th><th>Tampilan</th><th>Error</th><th>Ekspor diminta</th></tr></thead><tbody>{usage.pages.map(page => <tr key={page.page}><td data-label="Halaman">{page.page}</td><td data-label="Tampilan">{number(page.views)}</td><td data-label="Error">{number(page.errors)}</td><td data-label="Ekspor diminta">{number(page.exports)}</td></tr>)}</tbody></table></div><p className={styles.note}>{usage.definition} Mulai tercatat {adminDate(usage.startedAt)}.</p></> : <Empty>Event pemakaian browser belum terkumpul. Angka pengguna dan aktivitas tidak diasumsikan nol.</Empty>}</section>;
}

export default function AdminDataWorkspace({ section = "overview" }: { section?: AdminSection }) {
  const { user } = usePortalAccount();
  const params = useSearchParams();
  const router = useRouter();
  const range = ranges.some(item => item.value === params.get("range")) ? params.get("range")! : "24h";
  const selectedJob = uuid.test(params.get("job") || "") ? params.get("job") : null;
  const jobTab = jobTabs.includes(params.get("jobTab") || "") ? params.get("jobTab")! : "summary";
  const importTab = params.get("importTab") === "history" ? "history" : "checks";
  const importPage = positivePage(params.get("importPage"));
  const monitor = params.get("monitor") === "events" ? "events" : "issues";
  const search = (params.get("q") || "").slice(0, 100);
  const page = positivePage(params.get("page"));
  const status = ["new", "in_progress", "waiting_source", "waiting_developer", "resolved"].includes(params.get("status") || "") ? params.get("status")! : "";
  const [refresh, setRefresh] = useState(0);
  const [selectedIssue, setSelectedIssue] = useState<AdminIssue | null>(null);
  function onState(changes: Record<string, string | null>) {
    const next = new URLSearchParams(params.toString());
    for (const [key, value] of Object.entries(changes)) if (value) next.set(key, value); else next.delete(key);
    const path = section === "overview" ? "/admin-data" : `/admin-data/${section}`;
    router.push(path + (next.size ? "?" + next : ""), { scroll: false });
  }
  if (!user) return null;
  if ((user.profile as string) !== "admin") return <section className={styles.workspace}><h1>Akses Admin Data diperlukan</h1><p>Akun ini tidak mempunyai akses ke pembaruan sumber atau log aplikasi.</p><Link href="/">Kembali ke dashboard</Link></section>;
  const current = adminSections.find(item => item.key === section) || adminSections[0];
  const onRefresh = () => setRefresh(value => value + 1);
  const onJob = (id: string) => { if (!uuid.test(id)) return; setSelectedIssue(null); onState({ job: id, jobTab: null }); };
  return <section className={styles.workspace}><header className={styles.header}><div><p className={styles.kicker}>Admin Data</p><h1>{current.label}</h1></div><div className={styles.headerTools}>{section === "overview" || section === "issues" ? <label>Periode<select value={range} onChange={event => onState({ range: event.target.value === "24h" ? null : event.target.value, page: null })}>{ranges.map(item => <option key={item.value} value={item.value}>{item.label}</option>)}</select></label> : null}<button type="button" onClick={onRefresh}><RefreshCw size={15} aria-hidden="true" />Periksa ulang</button></div></header>{section === "overview" ? <Overview range={range} refresh={refresh} onJob={onJob} onIssue={setSelectedIssue} /> : section === "imports" ? <Imports refresh={refresh} onRefresh={onRefresh} onJob={onJob} tab={importTab} page={importPage} onState={onState} /> : section === "issues" ? <Issues range={range} refresh={refresh} onJob={onJob} onIssue={setSelectedIssue} tab={monitor} search={search} page={page} status={status} onState={onState} /> : <System refresh={refresh} onChange={onRefresh} />}{selectedJob ? <JobDrawer key={selectedJob} id={selectedJob} tab={jobTab} onTab={value => onState({ jobTab: value === "summary" ? null : value })} onClose={() => onState({ job: null, jobTab: null })} onChange={onRefresh} /> : selectedIssue ? <IssueDrawer issue={selectedIssue} onClose={() => setSelectedIssue(null)} onJob={onJob} /> : null}<footer className={styles.workspaceFooter}><FileText size={14} aria-hidden="true" /><span>Pembaruan sumber, penanganan masalah dan pemeliharaan tercatat pada audit. Hak setiap tindakan diperiksa terpisah.</span></footer></section>;
}

"use client";

import { useEffect, useRef, useState } from "react";
import { apiFetch } from "../lib/portal-api";
import { adminDate, adminSpartaLayout, adminStatus, adminTone, readAdminPreview as read, spartaCombinedSourceAdapter, spartaV2UpdateAdapter, type AdminCandidate, type AdminDatasetDiff, type AdminImport, type AdminValidation, type SpartaPreviewBackup } from "../lib/admin-data";
import styles from "./admin-data.module.css";
import { CandidateActions } from "./AdminSpartaActions";
import AdminSpartaReconciliation from "./AdminSpartaReconciliation";

const endpoint = "/api/admin-data";
const number = (value: number) => value.toLocaleString("id-ID");
type Preview = { candidate: AdminCandidate; validations: AdminValidation[] };
type RowChange = { key: number | string; kind: string; fields: { field: string; before: unknown; after: unknown; redacted: boolean }[] };

export default function AdminSpartaPreview({ uploadId, candidateId, report, onChange }: { uploadId: string; candidateId?: string; report: NonNullable<AdminImport["report"]>; onChange: () => void }) {
  const layout = adminSpartaLayout(report);
  const isV2 = layout === "v2";
  const [created, setCreated] = useState<string | null>(null);
  const id = created || candidateId;
  const [resource, setResource] = useState<{ id: string; data: Preview | null; error: string }>({ id: "", data: null, error: "" });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [refresh, setRefresh] = useState(0);
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(1);
  const [selected, setSelected] = useState("");
  const [diff, setDiff] = useState<{ table: string; items: RowChange[]; error: string }>({ table: "", items: [], error: "" });
  const [baselines, setBaselines] = useState<SpartaPreviewBackup[] | null>(null);
  const [publishedCore, setPublishedCore] = useState<{ batchId: string; name: string; checksum: string } | null>(null);
  const [baselineError, setBaselineError] = useState("");
  const [choice, setChoice] = useState<string | null>(null);
  const request = useRef<{ signature: string; id: string } | null>(null);
  const mutation = useRef<AbortController | null>(null);
  useEffect(() => () => mutation.current?.abort(), []);
  useEffect(() => {
    if (!isV2) return;
    const controller = new AbortController();
    void apiFetch(`${endpoint}/reconciliation/baselines`, { cache: "no-store", signal: controller.signal })
      .then(read<{ items: SpartaPreviewBackup[]; publishedCore?: { batchId: string; name: string; checksum: string } | null }>)
      .then(data => { if (!controller.signal.aborted) { setBaselines(data.items); setPublishedCore(data.publishedCore || null); setBaselineError(""); } })
      .catch(cause => { if (!controller.signal.aborted) setBaselineError(cause instanceof Error ? cause.message : "Daftar backup V1 belum tersedia."); });
    return () => controller.abort();
  }, [isV2, refresh]);
  useEffect(() => {
    if (!id) return;
    const controller = new AbortController();
    let timeout: ReturnType<typeof setTimeout> | undefined;
    let first = true;
    async function load() {
      if (controller.signal.aborted) return;
      if (!first && document.visibilityState === "hidden") { timeout = setTimeout(load, 5000); return; }
      first = false;
      let denied = false;
      try {
        const response = await apiFetch(`${endpoint}/candidates/${id}`, { cache: "no-store", signal: controller.signal }); denied = response.status === 403;
        const data = await read<Preview>(response);
        if (!controller.signal.aborted) setResource({ id: id as string, data, error: "" });
      } catch (cause) {
        if (!controller.signal.aborted) setResource(previous => ({ id: id as string, data: !denied && previous.id === id ? previous.data : null, error: cause instanceof Error ? cause.message : "Pratinjau belum tersedia." }));
      }
      if (!controller.signal.aborted && !denied) timeout = setTimeout(load, 5000);
    }
    void load();
    return () => { controller.abort(); clearTimeout(timeout); };
  }, [id, refresh]);
  useEffect(() => {
    if (!id || !selected) return;
    const controller = new AbortController();
    void apiFetch(`${endpoint}/candidates/${id}/diff?table=${encodeURIComponent(selected)}&pageSize=10`, { cache: "no-store", signal: controller.signal })
      .then(read<{ items: RowChange[] }>).then(data => { if (!controller.signal.aborted) setDiff({ table: selected, items: data.items, error: "" }); })
      .catch(cause => { if (!controller.signal.aborted) setDiff({ table: selected, items: [], error: cause instanceof Error ? cause.message : "Perubahan belum dapat dibaca." }); });
    return () => controller.abort();
  }, [id, selected]);
  async function prepare(revalidate: boolean, preparePublication = false) {
    if (mutation.current) return;
    const controller = new AbortController(); mutation.current = controller;
    const signature = `${uploadId}:${selectedV1}:${revalidate}:${preparePublication}`;
    const pending = request.current;
    const requestId = pending?.signature === signature ? pending.id : crypto.randomUUID();
    request.current = { signature, id: requestId };
    setBusy(true); setError("");
    try {
      const data = await read<{ candidate: AdminCandidate }>(await apiFetch(`${endpoint}/imports/${uploadId}/preview`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ requestId, revalidate, ...(isV2 ? selectedV1 === "published" ? { usePublishedBaseline: true } : { v1UploadId: selectedV1 } : {}), ...(preparePublication ? { preparePublication } : {}) }), signal: controller.signal }));
      if (!controller.signal.aborted) { setCreated(data.candidate.id); setSelected(""); setResource({ id: data.candidate.id, data: { candidate: data.candidate, validations: [] }, error: "" }); request.current = null; setRefresh(value => value + 1); onChange(); }
    } catch (cause) { if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : "Pratinjau belum dapat dimulai."); }
    finally { if (!controller.signal.aborted) { setBusy(false); mutation.current = null; } }
  }
  async function cancel() {
    if (!id || mutation.current) return;
    const controller = new AbortController(); mutation.current = controller; setBusy(true); setError("");
    try { await read(await apiFetch(`${endpoint}/candidates/${id}/cancel`, { method: "POST", headers: { "Content-Type": "application/json" }, body: "{}", signal: controller.signal })); if (!controller.signal.aborted) { setRefresh(v => v + 1); onChange(); } }
    catch (cause) { if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : "Pembatalan belum dapat dicatat."); }
    finally { if (!controller.signal.aborted) { setBusy(false); mutation.current = null; } }
  }
  const data = resource.id === id ? resource.data : null;
  const candidate = data?.candidate;
  const updatingV2 = candidate?.adapter === spartaV2UpdateAdapter;
  const combined = candidate?.adapter === spartaCombinedSourceAdapter || updatingV2;
  const selectedV1 = choice ?? (updatingV2 ? "published" : candidate?.v1UploadId ?? (publishedCore ? "published" : ""));
  const canCompare = !isV2 || selectedV1 === "published" && !!publishedCore || !!baselines?.some(item => item.uploadId === selectedV1);
  const active = candidate?.state === "QUEUED" || candidate?.state === "RUNNING";
  const datasets = (candidate?.comparison.datasets || []).filter(row => row.table.toLowerCase().includes(query.toLowerCase()));
  const pageCount = Math.max(1, Math.ceil(datasets.length / 12));
  const currentPage = Math.min(page, pageCount);
  const completed = candidate && ["READY", "BLOCKED"].includes(candidate.state);
  if (layout === "v1-expanded") return <p className={styles.notice}>Backup V1 dengan 96 tabel tersedia sebagai pembanding. Buka Pratinjau pada backup V2 untuk memilih pasangan.</p>;
  return <section aria-label="Pratinjau pembaruan SPARTA">
    {isV2 ? <>
      <label className={styles.search}>Baseline historis<select value={selectedV1} disabled={busy || !!active || !baselines?.length && !publishedCore} onChange={event => setChoice(event.target.value)}>
        {publishedCore && <option value="published">Pertahankan data inti aktif · {publishedCore.name}</option>}
        <option value="">{baselines ? "Pilih backup V1" : "Memuat backup V1…"}</option>
        {selectedV1 && selectedV1 !== "published" && !baselines?.some(item => item.uploadId === selectedV1) ? <option value={selectedV1}>Backup sebelumnya perlu diunggah ulang</option> : null}
        {baselines?.map(item => <option key={item.uploadId} value={item.uploadId}>{item.name} · {item.tables} tabel · {item.checksum.slice(0, 8)}</option>)}
      </select></label>
      {selectedV1 === "published" && <p className={styles.notice}>Cukup unggah backup V2. Data inti historis tetap pada baseline aktif; status, tanggal proses, monitoring dan riwayat V2 mengikuti backup baru. Nilai tanggal tidak ditukar otomatis dengan V1.</p>}
      {baselineError ? <p role="alert" className={styles.error}>{baselineError}</p> : baselines && !baselines.length && !publishedCore ? <p className={styles.notice}>Unggah dan periksa backup V1 untuk publikasi baseline pertama.</p> : null}
    </> : null}
    <div className={styles.previewToolbar}><div>{candidate ? <><span className={styles.status} data-tone={adminTone(candidate.state)}>{adminStatus(candidate.state)}</span><small className={styles.subtle}>Diperiksa {adminDate(candidate.updatedAt)}</small></> : <p className={styles.subtle}>{isV2 ? "Cocokkan identitas dan tanggal order dari kedua backup." : "Bandingkan backup dengan sumber aktif sebelum memperbarui data."}</p>}</div>
      <div className={styles.actions}>
        <button type="button" className={!id ? styles.primary : undefined} disabled={busy || !!active || !canCompare} onClick={() => void prepare(!!id, combined)}>{busy ? "Menyimpan…" : id ? "Bandingkan ulang" : "Bandingkan data"}</button>
        {isV2 && completed && !combined && !candidate.stale ? <button type="button" className={styles.primary} disabled={busy || !canCompare} onClick={() => void prepare(false, true)}>Siapkan pratinjau penerapan</button> : null}
      </div>
    </div>
    {error || resource.id === id && resource.error ? <p role="alert" className={styles.error}>{error || resource.error}</p> : null}
    {id && !data ? <p role="status" className={styles.loading}>Memuat pratinjau…</p> : null}
    {candidate?.stale && !candidate.published ? <p className={styles.warnings}>Pratinjau perlu dibandingkan ulang untuk membaca hasil terkini.</p> : null}
    {active ? <div role="status" className={styles.notice}><div>{adminStatus(candidate.phase)} · {number(candidate.processed)} baris disiapkan. Pekerjaan berlanjut walaupun halaman ditutup.<div className={styles.actions}><button disabled={busy} type="button" onClick={() => void cancel()}>Batalkan pratinjau</button></div></div></div> : null}
    {candidate?.errorMessage ? <p className={styles.error} role="alert">{candidate.errorMessage}</p> : null}
    {isV2 && completed && (!candidate.stale || candidate.published) && candidate.comparison.reconciliation ? <AdminSpartaReconciliation key={candidate.id} candidateId={candidate.id} summary={candidate.comparison.reconciliation} /> : null}
    {(!isV2 || combined) && completed ? <>
      {combined ? <><h3>{updatingV2 ? "Pembaruan V2 dengan data inti tetap" : "Dampak pada pembaca V1"}</h3><p className={styles.subtle}>{updatingV2 ? "Daftar perubahan berikut membandingkan V2 aktif dengan backup V2 baru. UUID dan data inti historis tetap, sedangkan insight V2 memakai snapshot baru setelah diterapkan." : "Dasbor memakai nilai pada backup V1. Bukti V2, selisih nilai, dan monitoring ditautkan ke versi penerapan ini."}</p></> : null}
      <dl className={styles.details}><div><dt>Baris sumber</dt><dd>{number(candidate.comparison.sourceRows || 0)}</dd></div><div><dt>Baris diperbolehkan</dt><dd>{number(candidate.comparison.includedRows || 0)}</dd></div></dl>
      <div className={styles.toolbar}><label className={styles.search}>Dataset<input type="search" value={query} onChange={event => { setQuery(event.target.value); setPage(1); }} placeholder="Cari tabel sumber" maxLength={96} /></label></div>
      <div className={styles.tableWrap}><table className={`${styles.table} ${styles.diffTable}`}><thead><tr><th>Dataset</th><th>Lama → Calon</th><th>Baru</th><th>Berubah</th><th>Perlu diperiksa</th><th>Aksi</th></tr></thead><tbody>{datasets.slice((currentPage - 1) * 12, currentPage * 12).map(row => <DatasetRow key={row.table} row={row} onSelect={() => setSelected(row.table)} />)}</tbody></table></div>
      <nav className={styles.pagination} aria-label="Halaman dataset"><span>{datasets.length} dataset</span><div><button type="button" disabled={currentPage === 1} onClick={() => setPage(currentPage - 1)}>Sebelumnya</button><span>{currentPage}/{pageCount}</span><button type="button" disabled={currentPage >= pageCount} onClick={() => setPage(currentPage + 1)}>Berikutnya</button></div></nav>
      {selected ? <section className={styles.warnings}><div className={styles.previewToolbar}><h3>Perubahan · {selected}</h3><button type="button" onClick={() => setSelected("")}>Tutup perubahan</button></div>{diff.table !== selected ? <p role="status">Memuat perubahan…</p> : diff.error ? <p role="alert">{diff.error}</p> : diff.items.length ? <ul>{diff.items.map(row => <li key={row.key}><strong>ID {row.key} · {row.kind === "added" ? "Baru" : row.kind === "missing" ? "Tidak ditemukan" : "Berubah"}</strong><ul>{row.fields.slice(0, 15).map(field => <li key={field.field}>{field.field}: {field.redacted ? "nilai disembunyikan" : `${display(field.before)} → ${display(field.after)}`}</li>)}</ul></li>)}</ul> : <p>Tidak ada perubahan nilai pada dataset ini.</p>}<p className={styles.subtle}>Contoh 10 baris pertama. Nilai pribadi dan teks bebas disembunyikan.</p></section> : null}
      <section className={styles.previewValidation}><h3>Hasil validasi</h3>{data.validations.map(item => <div key={`${item.rule}:${item.table}`} className={item.severity === "BLOCK" ? styles.error : item.severity === "WARNING" ? styles.warnings : styles.notice}><div><strong>{item.severity === "BLOCK" ? "Menghalangi penerapan" : item.severity === "WARNING" ? "Perlu dicatat" : "Informasi"} · {number(item.affected)}</strong><p>{item.message}</p>{item.table ? <small>{item.table}</small> : null}</div></div>)}</section>
      <details className={styles.note}><summary>Dampak pembaruan dan data yang dilindungi</summary><p>{candidate.comparison.affectedPages?.join(" · ")}</p><p>Tetap dipertahankan: {candidate.comparison.protected?.join(" · ")}.</p></details>
      <CandidateActions candidate={candidate} />
    </> : null}
  </section>;
}
function display(value: unknown) { return value === undefined || value === null ? "Kosong" : String(value); }
function DatasetRow({ row, onSelect }: { row: AdminDatasetDiff; onSelect: () => void }) {
  return <tr><td data-label="Dataset"><strong className={styles.mono}>{row.table}</strong><small>{number(row.unchanged)} tetap{row.identityKind === "snapshot_ordinal" ? " · ordinal snapshot" : ""}</small></td><td data-label="Lama → Calon">{number(row.before)} → {number(row.after)}</td><td data-label="Baru">{number(row.added)}</td><td data-label="Berubah">{number(row.changed)}</td><td data-label="Perlu diperiksa">{row.missing ? `${number(row.missing)} tidak ditemukan` : "—"}{row.deleted ? <small>{number(row.deleted)} penanda hapus sumber</small> : null}</td><td data-label="Aksi"><button type="button" className={styles.textButton} onClick={onSelect}>Perubahan</button></td></tr>;
}

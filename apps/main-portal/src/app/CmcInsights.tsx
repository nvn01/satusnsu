"use client";
import Link from "./PortalRouting";
import { useEffect, useRef, useState } from "react";
import { useRouter } from "./PortalRouting";
import { apiFetch } from "../lib/portal-api";
import { scopeLabel, type Directorate } from "../lib/executive-pages";
import { cmcCurrent, cmcDate, cmcQuery, cmcSourceLink, cmcStatuses, type CmcData, type CmcInitial, type CmcRecord } from "../lib/cmc-tracking";
import styles from "./cmc-insights.module.css";
import CmcEditor from "./CmcEditor";
import { usePortalAccount } from "./PortalAccount";
import { type SistuLab } from "../lib/sistu";
import { CmcSistuEvidence } from "./SistuEvidence";
import { SistuSearch } from "./SistuRegisterFilters";

type Detail = { record: CmcRecord; related: CmcRecord[]; canEdit: boolean };
export default function CmcInsights({ scope, initial, workspaceLab, coverageHref }: { scope: Directorate; initial: CmcInitial; workspaceLab?: SistuLab; coverageHref?: string }) {
  const router = useRouter(), queryString = cmcQuery(initial, scope).toString();
  const [state, setState] = useState<{ query: string; data?: CmcData; detail?: Detail; error?: string }>();
  const [retry, setRetry] = useState(0), [search, setSearch] = useState(initial.q ?? "");
  const [creating, setCreating] = useState(false), [editing, setEditing] = useState(false), [saved, setSaved] = useState("");
  const { user } = usePortalAccount();
  const heading = useRef<HTMLHeadingElement>(null), detailId = initial.cmc ?? "";
  useEffect(() => {
    const controller = new AbortController();
    const get = async (url: string) => { const response = await apiFetch(url, { credentials: "same-origin", cache: "no-store", signal: controller.signal }); const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Data CMC belum dapat dimuat."); return body; };
    Promise.all([get("/api/cmc?" + queryString), detailId ? get("/api/cmc/" + encodeURIComponent(detailId)) : Promise.resolve(undefined)])
      .then(([data, detail]) => { if (workspaceLab && detail && detail.record.laboratoryId !== workspaceLab.id) throw new Error("Pengajuan ini berada pada laboratorium lain. Buka dari ruang kerja laboratorium yang sesuai."); if (!controller.signal.aborted) setState({ query: queryString + detailId, data, detail }); })
      .catch(cause => { if (!controller.signal.aborted) setState({ query: queryString + detailId, error: cause.message }); });
    return () => controller.abort();
  }, [queryString, detailId, retry, workspaceLab]);
  const current = state?.query === queryString + detailId ? state : undefined, data = current?.data, detail = current?.detail;
  useEffect(() => { if (detail) heading.current?.focus(); }, [detail]);
  const navigate = (changes: Record<string, string>, id = "") => {
    const params = cmcQuery(initial, scope, changes), page = params.get("page"); params.delete("page"); if (page && page !== "1") params.set("p", page); if (id) params.set("cmc", id);
    if (workspaceLab) { params.set("lab", workspaceLab.id); params.set("view", "cmc"); }
    router.push((workspaceLab ? "/sistu/capabilities?" : "/scientific/cmc?") + params, { scroll: !!id });
  };
  const labName = (id: string) => data?.laboratories.find(lab => lab.id === id)?.name.replace("Laboratorium SNSU ", "") ?? "Laboratorium";
  const source = (reference: string) => { const href = cmcSourceLink(reference); return href ? <a href={href} target="_blank" rel="noopener noreferrer">Buka sumber bukti</a> : <span>{reference}</span>; };
  const selectedStatus = initial.status ?? "", max = Math.max(1, ...Object.values(data?.counts ?? {}));
  const label = user?.profile === "lab" ? user.laboratories?.map(lab => lab.name).join(" · ") ?? "Laboratorium Anda" : scopeLabel(scope);
  const canCreate = data?.laboratories.some(lab => lab.canEdit);
  const editor = (record?: CmcRecord) => data && <CmcEditor key={record ? record.id + ":" + record.revision : "new"} record={record} laboratories={data.laboratories} onCancel={() => { setCreating(false); setEditing(false); }} onSaved={id => { setCreating(false); setEditing(false); setSaved("Pembaruan tersimpan. Riwayat dan bukti telah diperbarui."); setRetry(value => value + 1); if (id !== detailId) navigate({}, id); }} onConflict={id => { setEditing(false); setCreating(false); setRetry(value => value + 1); if (id !== detailId) navigate({}, id); }} />;
  const searchInput = <input type="search" value={search} placeholder="Judul, ID CMC atau referensi" maxLength={200} onChange={event => setSearch(event.target.value)} />;
  const statusPanel = data && <section className={styles.statusSection} aria-label="Status pengajuan tercatat">
    <div><h2>Status pada cakupan terpilih</h2><p>{data.scopeTotal} pengajuan</p></div>
    <div className={styles.plot} aria-label="Jumlah catatan menurut status">
      <p className={styles.axis}>Jumlah pengajuan</p>
      {Object.entries(cmcStatuses).filter(([code]) => (data.counts[code] ?? 0) > 0).map(([code, label]) =>
        <button type="button" key={code} className={styles.barRow} aria-pressed={selectedStatus === code} onClick={() => navigate({ status: selectedStatus === code ? "" : code, page: "1" })}>
          <span>{label}</span><span className={styles.track}><i className={code === "PUBLISHED" ? styles.published : ""} style={{ width: (data.counts[code] / max * 100) + "%" }} /></span><strong>{data.counts[code]}</strong>
        </button>
      )}
      {!data.scopeTotal && <p>Tidak ada catatan untuk pilihan ini.</p>}
    </div>
  </section>;
  return <section className={workspaceLab ? styles.insights + " " + styles.embedded : styles.insights} aria-label={"Pengajuan CMC · " + label} data-cmc-tracking>
    <header className={styles.heading}>
      <div>{workspaceLab ? <h2>Pengajuan CMC</h2> : <h1>Pengajuan CMC</h1>}<p>{workspaceLab ? "Identitas, bukti, dan riwayat pengajuan laboratorium." : label + " · Identitas, versi dan riwayat pengajuan"}</p></div>
      {(data || coverageHref) && <div className={styles.actions}>
        {coverageHref && <Link href={coverageHref}>Cakupan pelanggan →</Link>}
        {data && <a href={"/api/cmc/export?" + queryString} download>{workspaceLab ? "Ekspor & riwayat" : "Ekspor pengajuan & riwayat"}</a>}
        {canCreate && !detailId && !creating && <button type="button" onClick={() => { setCreating(true); setSaved(""); }}>{workspaceLab ? "Catat pengajuan" : "Catat pengajuan / versi baru"}</button>}
      </div>}
    </header>
    <form className={styles.filters} onSubmit={event => { event.preventDefault(); navigate({ q: search, page: "1" }); }}>
      {workspaceLab && <SistuSearch label="Cari pengajuan">{searchInput}</SistuSearch>}
      <label>Tahun pengajuan<select aria-label="Tahun pengajuan CMC" value={initial.year || "0"} onChange={event => navigate({ year: event.target.value, page: "1" })}><option value="0">Semua tahun</option>{data?.years.map(year => <option value={year} key={year}>{year}</option>)}</select></label>
      {!workspaceLab && <label>Laboratorium<select aria-label="Laboratorium CMC" value={initial.lab} onChange={event => navigate({ lab: event.target.value, page: "1" })}><option value="">Semua lab pada cakupan ini</option>{data?.laboratories.filter(lab => !scope || lab.directorate === "SNSU_" + scope.toUpperCase()).map(lab => <option value={lab.field} key={lab.id}>{lab.name.replace("Laboratorium SNSU ", "")}</option>)}</select></label>}
      {workspaceLab ? <label className={styles.statusFilter}>Status<select value={selectedStatus} onChange={event => navigate({ status: event.target.value, page: "1" })}><option value="">Semua status</option>{Object.entries(cmcStatuses).map(([code, label]) => <option key={code} value={code}>{label}</option>)}</select></label> : <><label>Cari pengajuan{searchInput}</label><button type="submit">Cari</button></>}
    </form>
    {saved && <p role="status">{saved}</p>}
    {creating && editor()}
    {!data && <div className={styles.empty} role={current?.error ? "alert" : "status"}><p>{current?.error ?? "Memuat pengajuan CMC…"}</p>{current?.error && <><button type="button" onClick={() => setRetry(value => value + 1)}>Coba lagi</button>{detailId && <button type="button" onClick={() => navigate({})}>Kembali ke daftar</button>}</>}</div>}
    {!creating && data && detail ? <section className={styles.detail} aria-label="Riwayat CMC">
      <button type="button" onClick={() => navigate({})}>← Kembali ke daftar</button>
      <h2 ref={heading} tabIndex={-1}>{detail.record.title}</h2><p>{labName(detail.record.laboratoryId)} · {detail.record.identifier ?? "ID resmi belum dicantumkan"}</p>
      <dl className={styles.facts}><div><dt>Tahun pengajuan</dt><dd>{detail.record.submissionYear ?? "Belum diketahui"}</dd></div><div><dt>Tanggal pengajuan</dt><dd>{detail.record.submittedAt ? cmcDate(detail.record.submittedAt) : detail.record.submissionDateText ? detail.record.submissionDateText + " · tanggal lengkap belum tersedia" : "Belum diketahui"}</dd></div><div><dt>Jenis pada sumber</dt><dd>{({ NEW: "Baru", REVISION: "Revisi", UNKNOWN: "Belum dijelaskan" })[detail.record.submissionKind] ?? "Belum dijelaskan"}</dd></div><div><dt>Status terakhir yang tercatat</dt><dd>{cmcStatuses[cmcCurrent(detail.record)?.status ?? "UNKNOWN"]}</dd></div></dl>
      {detail.canEdit && (editing ? editor(detail.record) : <button type="button" onClick={() => { setEditing(true); setSaved(""); }}>Perbarui status &amp; bukti</button>)}
      {workspaceLab && detail.canEdit && <CmcSistuEvidence key={detail.record.id} cmcId={detail.record.id} />}
      <h3>Riwayat dan bukti</h3>
      <ol className={styles.timeline}>{detail.record.events.map(event => <li key={event.id} data-cmc-event={event.revision}><div className={styles.eventHeading}><h4>{cmcStatuses[event.status] ?? event.status}</h4><span>{event.sourceKind === "KCDB" ? "KCDB publik" : event.sourceKind === "OFFICIAL_REPORT" ? "Laporan resmi APMP" : event.sourceKind === "WORKBOOK" ? "Rekap CMC" : "Pembaruan PIC"}</span></div><p>{event.text}</p><dl><div><dt>Tanggal kejadian</dt><dd>{cmcDate(event.occurredAt)}</dd></div><div><dt>Teramati pada sumber per</dt><dd>{cmcDate(event.observedAsOf)}</dd></div><div><dt>Dicatat di portal</dt><dd>{cmcDate(event.recordedAt, true)}</dd></div><div><dt>Verifikasi bukti</dt><dd>{event.verifiedAt ? cmcDate(event.verifiedAt, true) : "Status dilaporkan · belum diverifikasi"}</dd></div><div><dt>Pencatat</dt><dd>{event.actor ?? "Impor bukti sumber"}</dd></div></dl>{event.notes && <p className={styles.note}>{event.notes}</p>}{source(event.sourceReference)}{event.sourceChecksum && <details className={styles.checksum}><summary>Referensi dan checksum bukti</summary><p>{event.sourceReference}</p><code>{event.sourceChecksum}</code></details>}{event.identifierAfter && event.identifierBefore !== event.identifierAfter && <p className={styles.note}>Identitas pada bukti: {event.identifierAfter}</p>}</li>)}</ol>
      {detail.related.length > 0 && <div><h3>Versi lain pada identitas yang sama</h3>{detail.related.map(record => <button type="button" key={record.id} onClick={() => navigate({}, record.id)}>{record.identifier}</button>)}</div>}
      <details className={styles.source}><summary>Rincian sumber pengajuan</summary><p>ID catatan: <code>{detail.record.id}</code> · Baris impor: {detail.record.sourceRowId ?? "Input PIC"}</p><p>{detail.record.sourceReference}</p><dl>{["B", "C", "D", "E", "F"].map((key, i) => <div key={key}><dt>{["Kode lab pada impor", "Judul pada impor", "Tanggal submit pada impor", "Status pada impor", "CMC ID pada impor"][i]}</dt><dd>{detail.record.raw[key] == null ? "Belum diisi" : String(detail.record.raw[key])}</dd></div>)}</dl></details>
    </section> : !creating && data && <>
      {!workspaceLab && statusPanel}
      <section aria-label="Daftar pengajuan CMC"><div className={styles.listHeading}><h2>{selectedStatus ? cmcStatuses[selectedStatus] + " · " : "Daftar pengajuan · "}{data.total} catatan</h2>{selectedStatus && <button type="button" onClick={() => navigate({ status: "", page: "1" })}>Semua status</button>}</div>
        {data.records.length ? <table className={styles.register}><caption className={styles.srOnly}>Pengajuan pada tahun dan laboratorium terpilih</caption><thead><tr><th scope="col">Pengajuan</th><th scope="col">Status dan bukti</th><th scope="col">Tahun pengajuan</th><th scope="col">Riwayat</th></tr></thead><tbody>{data.records.map(record => { const latest = cmcCurrent(record); return <tr key={record.id} data-cmc-id={record.id}><th scope="row"><strong>{record.title}</strong><span>{labName(record.laboratoryId)}</span><code>{record.identifier ?? "ID resmi belum dicantumkan"}</code></th><td data-label="Status dan bukti"><strong>{cmcStatuses[latest?.status ?? "UNKNOWN"]}</strong><span>{latest?.verifiedAt ? "Terverifikasi KCDB · " + cmcDate(latest.verifiedAt) : "Dilaporkan pada rekap · belum diverifikasi"}</span></td><td data-label="Tahun pengajuan">{record.submissionYear ?? "Belum diketahui"}<span>{record.submissionKind === "REVISION" ? "Revisi" : record.submissionKind === "NEW" ? "Baru" : "Jenis belum dijelaskan"}</span></td><td><button type="button" onClick={() => navigate({}, record.id)} aria-label={"Buka riwayat " + (record.identifier ?? record.title)}>Buka riwayat</button></td></tr>; })}</tbody></table> : <p className={styles.empty}>Tidak ada pengajuan pada filter ini. Tahun tanpa catatan tidak berarti tidak ada aktivitas CMC.</p>}
        {data.total > data.pageSize && <nav className={styles.pagination} aria-label="Halaman pengajuan CMC"><button disabled={data.page === 1} onClick={() => navigate({ page: String(data.page - 1) })}>Sebelumnya</button><span>Halaman {data.page} dari {Math.ceil(data.total / data.pageSize)}</span><button disabled={data.page * data.pageSize >= data.total} onClick={() => navigate({ page: String(data.page + 1) })}>Berikutnya</button></nav>}
      </section>
      {workspaceLab && statusPanel}
      {data.incomplete.length > 0 && <details className={styles.source}><summary>{data.incomplete.length} baris sumber belum lengkap</summary><ul>{data.incomplete.map(item => <li key={item.sourceId}>{labName(item.laboratoryId)} · CMC Submission baris {item.row}{item.dateText ? " · " + item.dateText : ""}</li>)}</ul></details>}
      {scope === "mrb" && <Link href="/scientific/cmc?chart=mrb-cmc-count">Lihat stok CMC per laboratorium</Link>}
    </>}
  </section>;
}

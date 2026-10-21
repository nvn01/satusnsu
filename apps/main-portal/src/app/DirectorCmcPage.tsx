"use client";
import { useEffect, useRef, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { Download, Table2, X } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { cmcCurrent, cmcDate, cmcSourceLink, cmcStatuses, type CmcInitial, type CmcRecord } from "../lib/cmc-tracking";
import { cmcLabName, cmcLinkedSubmission, cmcRange, cmcStatusCounts, cmcStockTotal, cmcStockYears, cmcSubmissionRows, type DirectorCmcData, type PublishedCmc } from "../lib/cmc-director";
import styles from "./director-cmc.module.css";

const number = (value: number) => value.toLocaleString("id-ID");
const statusOrder = ["PUBLISHED", "UNDER_REVIEW", "REVISION_REQUESTED", "RMO_SUBMITTED", "TCQS_SUBMITTED", "JCRB_REVIEW", "WITHDRAWN", "UNKNOWN"];
type Mode = "published" | "submissions";
type Selection = { mode: Mode; status: string; record?: string };
const badge = (status: string) => <span className={styles.badge} data-status={status}>{cmcStatuses[status] ?? status}</span>;

function History({ record }: { record: CmcRecord }) {
  return <details className={styles.history}><summary>Riwayat pengajuan · {record.events.length} catatan</summary><p>Pengajuan {record.submissionYear ?? "—"} · Jenis: {record.submissionKind === "REVISION" ? "Revisi" : record.submissionKind === "NEW" ? "Baru" : "Belum tercatat"}</p><ol>{record.events.toReversed().map(event => <li key={event.id}><div>{badge(event.status)}<span>{event.occurredAt ? cmcDate(event.occurredAt) : event.observedAsOf ? `Teramati ${cmcDate(event.observedAsOf)}` : "Tanggal belum tercatat"}</span></div><p>{event.text}</p>{event.notes ? <p>{event.notes}</p> : null}<p>{event.actor ?? "Impor sumber"} · {event.sourceKind}</p>{cmcSourceLink(event.sourceReference) ? <a href={cmcSourceLink(event.sourceReference)!} target="_blank" rel="noopener noreferrer">Sumber bukti ↗</a> : <span>{event.sourceReference}</span>}</li>)}</ol></details>;
}

function CmcDataDialog({ data, year, selection, onClose }: { data: DirectorCmcData; year: string; selection: Selection; onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null);
  const [mode, setMode] = useState(selection.mode), [status, setStatus] = useState(selection.status), [query, setQuery] = useState("");
  const [page, setPage] = useState(1), [expanded, setExpanded] = useState(selection.record ?? "");
  useEffect(() => {
    const dialog = ref.current, previous = document.activeElement as HTMLElement | null, overflow = document.body.style.overflow;
    dialog?.showModal(); document.body.style.overflow = "hidden";
    return () => { dialog?.close(); document.body.style.overflow = overflow; previous?.focus({ preventScroll: true }); };
  }, []);
  const submissions = cmcSubmissionRows(data.records, year);
  const all: (PublishedCmc | CmcRecord)[] = mode === "published" ? data.inventory : submissions;
  const records = all.filter(item => {
    const s = "events" in item ? cmcCurrent(item)?.status ?? "UNKNOWN" : item.status;
    const text = `${item.title} ${item.identifier ?? ""} ${"localReference" in item ? item.localReference ?? "" : cmcRange(item)} ${cmcLabName(data.laboratories.find(lab => lab.id === item.laboratoryId))}`;
    return (!status || s === status) && text.toLocaleLowerCase("id").includes(query.trim().toLocaleLowerCase("id"));
  });
  const pages = Math.max(1, Math.ceil(records.length / 10)), currentPage = Math.min(page, pages);
  const rows = records.slice((currentPage - 1) * 10, currentPage * 10);
  function reset() { setPage(1); setExpanded(""); }
  return <dialog ref={ref} className={styles.dialog} aria-labelledby="cmc-data-title" onCancel={onClose}>
    <header className={styles.dialogHead}><div><h2 id="cmc-data-title">Detail data CMC</h2><p>{mode === "published" ? `KCDB · snapshot ${cmcDate(data.inventoryAsOf)}` : `Pengajuan · ${year === "0" ? "semua tahun sumber" : year}`}</p></div><button type="button" aria-label="Tutup detail data CMC" onClick={onClose}><X size={20} /></button></header>
    <div className={styles.tabs} aria-label="Jenis data CMC">{([["published", "ID terbit KCDB", data.inventory.length], ["submissions", "Pengajuan", submissions.length]] as const).map(([value, label, count]) => <button key={value} type="button" aria-pressed={mode === value} onClick={() => { setMode(value); setStatus(""); reset(); }}>{label} <span>{count}</span></button>)}</div>
    <div className={styles.dialogTools}><label className={styles.search}>Cari data<input type="search" placeholder="ID, kemampuan, atau laboratorium" maxLength={200} value={query} onChange={event => { setQuery(event.target.value); reset(); }} /></label>{mode === "submissions" ? <label>Status<select value={status} onChange={event => { setStatus(event.target.value); reset(); }}><option value="">Semua status</option>{statusOrder.map(code => <option key={code} value={code}>{cmcStatuses[code]}</option>)}</select></label> : null}</div>
    <p className={styles.meta} aria-live="polite">{number(records.length)} {mode === "published" ? "ID terbit" : "pengajuan"}</p>
    {rows.length ? <table className={styles.dataTable}><thead><tr><th>Kemampuan / ID CMC</th><th>Laboratorium</th><th>{mode === "published" ? "Terbit" : "Status"}</th><th>Aksi</th></tr></thead><tbody>{rows.map(item => {
      const submission = "events" in item ? item : cmcLinkedSubmission(item, data.records);
      const key = "events" in item ? item.id : item.identifier, open = expanded === key;
      const state = "events" in item ? cmcCurrent(item)?.status ?? "UNKNOWN" : "PUBLISHED";
      return <CmcDataRows key={key} item={item} submission={submission} open={open} status={state} lab={cmcLabName(data.laboratories.find(lab => lab.id === item.laboratoryId))} onToggle={() => setExpanded(open ? "" : key)} />;
    })}</tbody></table> : <p className={styles.empty}>Tidak ada data yang cocok dengan pencarian atau status ini.</p>}
    <nav className={styles.pagination} aria-label="Halaman data CMC"><button type="button" disabled={currentPage === 1} onClick={() => { setPage(currentPage - 1); setExpanded(""); }}>← Sebelumnya</button><span>{currentPage} / {pages}</span><button type="button" disabled={currentPage === pages} onClick={() => { setPage(currentPage + 1); setExpanded(""); }}>Selanjutnya →</button></nav>
  </dialog>;
}

function CmcDataRows({ item, submission, open, status, lab, onToggle }: { item: PublishedCmc | CmcRecord; submission?: CmcRecord; open: boolean; status: string; lab: string; onToggle: () => void }) {
  const published = "events" in item ? undefined : item;
  const id = published?.identifier ?? (item as CmcRecord).id;
  const title = published ? `${item.title}${cmcRange(published) ? ` · ${cmcRange(published)}` : ""}` : item.title;
  return <><tr><td><strong title={title}>{title}</strong><code>{item.identifier ?? "ID resmi belum tercatat"}</code></td><td>{lab}{!published ? <span>{submission?.submissionKind === "REVISION" ? "Revisi" : submission?.submissionKind === "NEW" ? "Baru" : "Jenis belum tercatat"} · {submission?.submissionYear ?? "—"}</span> : null}</td><td>{published ? cmcDate(published.publishedOn) : badge(status)}</td><td><button type="button" aria-expanded={open} aria-controls={`cmc-row-${id}`} aria-label={`Rincian ${item.identifier ?? item.title}`} onClick={onToggle}>{open ? "Tutup" : "Rincian"}</button></td></tr>{open ? <tr id={`cmc-row-${id}`} className={styles.expanded}><td colSpan={4}><h3>{title}</h3>{published ? <><dl><div><dt>Status KCDB</dt><dd>{badge("PUBLISHED")}</dd></div><div><dt>Persetujuan</dt><dd>{cmcDate(published.approvedOn)}</dd></div><div><dt>Snapshot</dt><dd>{cmcDate(published.observedAt)}</dd></div><div><dt>Instrumen</dt><dd>{published.instrument || "—"}</dd></div></dl><a href={cmcSourceLink(published.sourceUrl) ?? undefined} target="_blank" rel="noopener noreferrer">Buka sumber KCDB ↗</a><details className={styles.source}><summary>Referensi sumber</summary><p>{published.sourceApi}</p><code>SHA256 {published.checksum}</code></details></> : <p>{submission?.sourceReference}</p>}{submission ? <History record={submission} /> : <p className={styles.meta}>Riwayat pengajuan lokal belum tersedia untuk ID ini.</p>}</td></tr> : null}</>;
}

export default function DirectorCmcPage({ initial }: { initial: CmcInitial }) {
  const router = useRouter(), params = useSearchParams();
  const lab = initial.lab, year = initial.year || "0";
  const [state, setState] = useState<{ key: string; data?: DirectorCmcData; error?: string }>();
  const [retry, setRetry] = useState(0), [selection, setSelection] = useState<Selection | null>(null);
  const key = new URLSearchParams({ directorate: "mrb", year: "0", ...(lab ? { lab } : {}) }).toString();
  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      try {
        const response = await apiFetch(`/api/cmc/insights?${key}`, { signal: controller.signal, cache: "no-store" });
        const body = await response.json(); if (!response.ok) throw Error(body.error ?? "Data CMC belum dapat dimuat.");
        if (!controller.signal.aborted) setState({ key, data: body });
      } catch (cause) { if (!controller.signal.aborted) setState({ key, error: cause instanceof Error ? cause.message : "Data CMC belum dapat dimuat." }); }
    }
    void load(); return () => controller.abort();
  }, [key, retry]);
  useEffect(() => { if (initial.cmc) setSelection({ mode: "submissions", status: "", record: initial.cmc }); }, [initial.cmc]);
  const current = state?.key === key ? state : undefined, data = current?.data;
  function choose(name: string, value: string) {
    setSelection(null); const next = new URLSearchParams(params.toString()); next.set(name, value);
    ["chart", "cmc", "p", "status", "q"].forEach(key => next.delete(key));
    if (!value) next.delete(name); router.replace(`/scientific/cmc?${next}`, { scroll: false });
  }
  function closeDetail() {
    setSelection(null);
    if (initial.cmc) { const next = new URLSearchParams(params.toString()); next.delete("cmc"); router.replace(`/scientific/cmc?${next}`, { scroll: false }); }
  }
  const years = cmcStockYears(data?.stock ?? []), shownYears = year === "0" ? years : [Number(year)];
  const labs = data?.laboratories.filter(item => item.directorate === "SNSU_MRB" && (!lab || item.field === lab || item.id === lab)) ?? [];
  const submissions = cmcSubmissionRows(data?.records ?? [], year), counts = cmcStatusCounts(submissions);
  const maxValue = Math.max(1, ...(data?.stock.filter(item => shownYears.includes(item.year)).map(item => item.value ?? 0) ?? []));
  const maximum = Math.max(10, Math.ceil(maxValue / 10) * 10);
  const exportQuery = new URLSearchParams({ directorate: "mrb", year, ...(lab ? { lab } : {}) });
  return <section className={styles.page} data-director-cmc aria-busy={!current}>
    <header className={styles.header}><div className={styles.title}><h1>CMC</h1><span>SNSU MRB</span></div><div className={styles.toolbar}><label>Tahun rekap<select aria-label="Tahun rekap CMC" value={year} onChange={event => choose("year", event.target.value)}><option value="0">Semua tahun</option>{[...years].reverse().map(value => <option key={value} value={value}>{value}</option>)}</select></label><label>Laboratorium<select aria-label="Laboratorium CMC" value={lab} onChange={event => choose("lab", event.target.value)}><option value="">Semua lab</option>{data?.laboratories.filter(item => item.directorate === "SNSU_MRB").map(item => <option key={item.id} value={item.field}>{cmcLabName(item)}</option>)}</select></label><button type="button" disabled={!data} onClick={() => setSelection({ mode: "published", status: "" })}><Table2 size={16} />Detail data</button><a aria-disabled={!data} className={styles.button} href={data ? `/api/cmc/export?${exportQuery}` : undefined} download><Download size={16} />Ekspor Excel</a></div></header>
    {!data ? <div className={styles.empty} role={current?.error ? "alert" : "status"}>{current?.error ?? "Memuat rekap CMC…"}{current?.error ? <button type="button" onClick={() => setRetry(value => value + 1)}>Coba lagi</button> : null}</div> : <>
      <div className={styles.grid}>
        <section className={styles.panel} aria-label="Jumlah CMC per tahun"><div className={styles.panelHead}><h2>Jumlah CMC per tahun</h2><span>Rekap Excel</span></div><div className={styles.totals}>{shownYears.map(value => { const total = cmcStockTotal(data.stock, value); return <div key={value}><span>{value}</span><strong>{total.value === null ? "—" : number(total.value)} <small>CMC</small></strong><span>{total.known} / {labs.length} lab tercatat</span></div>; })}</div>
          <figure className={styles.figure}><div className={styles.legend}>{shownYears.map((value, index) => <span key={value}><i data-series={index === shownYears.length - 1 ? "current" : "previous"} />{value}</span>)}</div><div className={styles.chart}>{labs.map(item => <div className={styles.chartRow} key={item.id}><span>{cmcLabName(item)}</span><div className={styles.barGroup}>{shownYears.map((value, index) => { const row = data.stock.find(row => row.laboratoryId === item.id && row.year === value); return <div className={styles.barRow} key={value} role="img" aria-label={`${cmcLabName(item)}, ${value}: ${row?.value == null ? "belum tersedia" : row.value + " CMC"}`}><div className={styles.track}>{row?.value == null ? <span className={styles.missing}>Belum tersedia</span> : <span className={styles.bar} data-series={index === shownYears.length - 1 ? "current" : "previous"} style={{ width: `${row.value / maximum * 100}%` }} />}</div><span className={styles.value}>{row?.value == null ? "—" : row.value}</span></div>; })}</div></div>)}</div><div className={styles.axis} aria-hidden="true"><span>0</span><span>{maximum} CMC</span></div></figure>
        </section>
        <section className={styles.panel} aria-label="Rekap status pengajuan"><div className={styles.panelHead}><h2>Status pengajuan</h2><span>{number(submissions.length)} pengajuan</span></div><p className={styles.period}>{year === "0" ? data.years.toSorted().join("–") || "Tahun belum tercatat" : year}</p><table className={styles.summaryTable}><thead><tr><th>Status</th><th>Jumlah</th></tr></thead><tbody>{statusOrder.filter(status => ["PUBLISHED", "UNDER_REVIEW", "REVISION_REQUESTED", "RMO_SUBMITTED", "TCQS_SUBMITTED"].includes(status) || counts[status]).map(status => <tr key={status}><td>{badge(status)}</td><td><button type="button" aria-label={`${cmcStatuses[status]}: ${counts[status] ?? 0} pengajuan, lihat detail`} onClick={() => setSelection({ mode: "submissions", status })}>{counts[status] ?? 0}</button></td></tr>)}</tbody></table><p className={styles.meta}>Jenis pengajuan revisi tetap mengikuti status terakhirnya.</p></section>
      </div><footer className={styles.snapshot}><span><strong>{number(data.inventory.length)} ID terbit</strong> di KCDB</span><span>Snapshot {cmcDate(data.inventoryAsOf)}</span></footer>
      {selection ? <CmcDataDialog key={`${key}:${selection.mode}:${selection.status}:${selection.record ?? ""}`} data={data} year={year} selection={selection} onClose={closeDetail} /> : null}
    </>}
  </section>;
}

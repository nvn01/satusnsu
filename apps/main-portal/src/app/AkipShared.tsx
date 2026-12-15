"use client";

import { useEffect, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { ChevronLeft, ChevronRight, LoaderCircle, X } from "lucide-react";
import { useEntryValue } from "../lib/use-portal-resource";
import { apiFetch } from "../lib/portal-api";
import { akipResponse } from "../lib/akip-api";
import { akipDate, akipDisplayValue, akipFieldLabels, akipPageCount, akipReviewState, akipSafeLink, type AkipData } from "../lib/akip";
import styles from "./akip.module.css";
import { akipWorkLabel } from "../lib/akip-work";
import AkipAttachmentDownload from "./AkipAttachmentDownload";

export function useAkipResource<T>(path: string | null, refresh = 0) {
  const { initial, consume } = useEntryValue<T>(path);
  const [state, setState] = useState<{ path: string | null; data: T | null; busy: boolean; error: string }>({ path, data: initial ?? null, busy: !initial, error: "" });
  useEffect(() => {
    if (!path || consume()) return;
    const controller = new AbortController();
    async function load() {
      setState(previous => ({ path, data: previous.path === path ? previous.data : null, busy: true, error: "" }));
      try {
        const data = await akipResponse<T>(await apiFetch(path as string, { credentials: "same-origin", cache: "no-store", signal: controller.signal }));
        if (!controller.signal.aborted) setState({ path, data, busy: false, error: "" });
      } catch (cause) {
        if (!controller.signal.aborted && !(cause instanceof DOMException && cause.name === "AbortError")) setState({ path, data: null, busy: false, error: cause instanceof Error ? cause.message : "Data belum dapat dimuat." });
      }
    }
    void load();
    return () => controller.abort();
  }, [path, refresh, consume]);
  return path !== null && state.path === path ? state : { path, data: null, busy: !!path, error: "" };
}

export function AkipStatus({ value }: { value: string }) { return <span className={styles.status} data-state={value}>{akipReviewState(value)}</span>; }
export function useAkipRequestIdentity() {
  const last = useRef<{ key: string; id: string } | null>(null);
  return (path: string, payload: unknown) => {
    const key = path + "\n" + JSON.stringify(payload);
    if (last.current?.key !== key) last.current = { key, id: crypto.randomUUID() };
    return last.current.id;
  };
}
export function AkipMessage({ busy, error }: { busy: boolean; error: string }) {
  if (error) return <p className={styles.error} role="alert">{error}</p>;
  return busy ? <p className={styles.loading} role="status"><LoaderCircle size={16} aria-hidden="true" className={styles.spin} />Memuat data…</p> : null;
}
export function AkipPagination({ page, pageSize, total, busy = false, onPage }: { page: number; pageSize: number; total: number; busy?: boolean; onPage: (page: number) => void }) {
  const pages = akipPageCount(total, pageSize), current = Math.min(page, pages);
  const start = total ? (current - 1) * pageSize + 1 : 0, end = Math.min(current * pageSize, total);
  return <div className={styles.pagination} role="group" aria-label="Halaman data"><span>{start.toLocaleString("id-ID")}–{end.toLocaleString("id-ID")} dari {total.toLocaleString("id-ID")} rekaman</span>{pages > 1 && <nav aria-label="Pindah halaman"><button type="button" disabled={busy || current <= 1} onClick={() => onPage(current - 1)}><ChevronLeft size={15} aria-hidden="true" />Sebelumnya</button><span>Halaman {current} / {pages}</span><button type="button" disabled={busy || current >= pages} onClick={() => onPage(current + 1)}>Selanjutnya<ChevronRight size={15} aria-hidden="true" /></button></nav>}</div>;
}

export function AkipPanel({ title, subtitle, children, onClose }: { title: string; subtitle?: string; children: ReactNode; onClose: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null), close = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    const node = dialog.current, previous = document.activeElement instanceof HTMLElement ? document.activeElement : null, overflow = document.body.style.overflow;
    document.body.style.overflow = "hidden"; node?.showModal(); close.current?.focus({ preventScroll: true });
    return () => { node?.close(); document.body.style.overflow = overflow; if (previous?.isConnected) previous.focus({ preventScroll: true }); };
  }, []);
  return createPortal(<dialog ref={dialog} className={styles.panel} aria-label={title} onCancel={event => { event.preventDefault(); onClose(); }}>
    <header className={styles.panelHead}><div><h2>{title}</h2>{subtitle && <p className={styles.subtle}>{subtitle}</p>}</div><button ref={close} type="button" aria-label="Tutup rincian" onClick={onClose}><X size={19} aria-hidden="true" /></button></header>
    <div className={styles.panelBody}>{children}</div>
  </dialog>, document.body);
}

export function AkipDataFacts({ data, source }: { data: AkipData; source?: string }) {
  const value = (key: keyof AkipData): string => {
    const raw = data[key];
    if (typeof raw === "number") return akipDisplayValue(raw, ["target", "reportedValue", "value", "planned", "realized"].includes(key) ? data.unit : "");
    if (typeof raw === "boolean") return raw ? "Ya" : "Belum";
    return typeof raw === "string" ? raw || "—" : "—";
  };
  const keys: (keyof AkipData)[] = ["code", "unit", "target", "targetText", "reportedValue", "reportedTextValue", "value", "textValue", "numerator", "denominator", "baseline", "baselineYear", "roCode", "componentCode", "planned", "realized", "laboratory", "status", "startDate", "endDate", "sourceCutoff", "definitionConfirmed", "definition", "basis", "sourceReference", "notes"];
  return <>
    {data.work && Object.values(data.work).some(Boolean) && <><h3>Pelaksanaan pekerjaan</h3><dl className={styles.facts}>{Object.entries(data.work).filter(([,value]) => value !== "").map(([key,value]) => <div key={key}><dt>{akipWorkLabel(key)}</dt><dd>{value}</dd></div>)}</dl></>}
    <dl className={styles.facts}>{keys.filter(key => data[key] !== undefined && data[key] !== null && data[key] !== "").map(key => <div key={key} className={["definition", "basis", "sourceReference", "notes"].includes(key) ? styles.full : undefined}><dt>{akipFieldLabels[key] || key}</dt><dd>{value(key)}</dd></div>)}</dl>
    {data.fields?.length ? <><h3>Isian pada sumber</h3><div className={styles.tableWrap}><table className={styles.table}><thead><tr><th scope="col">Isian</th><th scope="col">Nilai tersimpan</th><th scope="col">Sel</th>{data.fields.some(field => field.formula) && <th scope="col">Rumus sumber</th>}</tr></thead><tbody>{data.fields.map((field, index) => <tr key={field.cell + ":" + field.name + ":" + index}><th scope="row">{field.name}</th><td>{field.value || "—"}</td><td className={styles.sourceCells}>{field.cell || "—"}</td>{data.fields?.some(item => item.formula) && <td className={styles.sourceCells}>{field.formula || "—"}</td>}</tr>)}</tbody></table></div></> : null}
    {data.evidence?.length ? <><div className={styles.sectionHead}><h3>Bukti pendukung</h3></div>{data.evidence.map((proof, index) => <div className={styles.version} key={proof.reference + ":" + index}><p>{akipSafeLink(proof.url) ? <a href={akipSafeLink(proof.url)} target="_blank" rel="noopener noreferrer">{proof.label || "Buka bukti sumber"} ↗</a> : proof.label || "Bukti sumber"}</p><p className={styles.subtle}>{proof.reference || "Referensi belum dicantumkan"}</p>{proof.attachmentId && <AkipAttachmentDownload id={proof.attachmentId} />}</div>)}</> : null}
    {source && <p className={styles.sourceNote}>Sumber: {source}</p>}
  </>;
}

export function AkipSourceTime({ cutoff }: { cutoff?: string | null }) { return <span className={styles.subtle}>Cakupan sumber: {akipDate(cutoff)}</span>; }

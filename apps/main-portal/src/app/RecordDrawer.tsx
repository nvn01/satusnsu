"use client";

import { useEffect, useId, useRef } from "react";
import { createPortal } from "react-dom";
import { X } from "lucide-react";
import styles from "./record-drawer.module.css";
import type { PostponementEvent } from "../lib/postponement-types";
import type { ServiceStandardOrder } from "../lib/service-standards";
import ServiceStandardRecord from "./ServiceStandardRecord";

export type RecordRow = { id: string; cells: (string | number | null)[]; details: { label: string; value: string }[]; sourceTable: string; sourceId: string; postponement?: PostponementEvent; serviceStandards?: ServiceStandardOrder };

export default function RecordDrawer({ row, personnelRecord = false, onClose }: { row: RecordRow; personnelRecord?: boolean; onClose: () => void }) {
  const rootRef = useRef<HTMLDivElement>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  const titleId = useId();
  const title = String(row.details.find(field => field.label === "Judul / Subjek")?.value || row.cells[0] || (row.serviceStandards ? "ID sumber " + row.sourceId : "Data sumber"));
  const hasSourceCertificate = row.details.some(field => field.label === "No. Sertifikat Sumber" && field.value);
  const personnelNames = personnelRecord && row.sourceTable === "baris_impor · SDM" ? row.details.find(field => /^Sel E\d+$/.test(field.label)) : undefined;

  useEffect(() => {
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const overflow = document.body.style.overflow;
    closeRef.current?.focus();
    const background = [...document.body.children].filter((node): node is HTMLElement => node instanceof HTMLElement && node !== rootRef.current);
    const previousInert = background.map(node => node.inert);
    background.forEach(node => { node.inert = true; });
    document.body.style.overflow = "hidden";
    const keydown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopImmediatePropagation();
        onClose();
      } else if (event.key === "Tab") {
        // The parent table dialog must not trap keys while this drawer is open.
        event.stopImmediatePropagation();
        const controls = [...(rootRef.current?.querySelectorAll<HTMLElement>("button:not(:disabled), a[href], input:not(:disabled), select:not(:disabled), summary, [tabindex='0']") ?? [])].filter(node => node.getClientRects().length > 0);
        const first = controls[0], last = controls[controls.length - 1];
        if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last?.focus(); }
        else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first?.focus(); }
      }
    };
    document.addEventListener("keydown", keydown, true);
    return () => {
      document.removeEventListener("keydown", keydown, true);
      background.forEach((node, index) => { node.inert = previousInert[index]; });
      document.body.style.overflow = overflow;
      if (previous?.isConnected) previous.focus({ preventScroll: true });
    };
  }, [onClose]);

  const fields = <dl>{row.details.map(field => {
    const rawSource = (field.label.endsWith("(JSON)") || field.label === "Data sumber asli") && /^\s*[\[{]/.test(field.value);
    const missing = hasSourceCertificate && field.label === "Tanggal Pengesahan Sumber" ? "Belum tercatat" : "–";
    return <div key={field.label}><dt>{field.label}</dt><dd>{rawSource ? <details className={styles.sourceData}><summary>Buka data sumber</summary><pre>{field.value}</pre></details> : field.value || missing}</dd></div>;
  })}</dl>;
  return createPortal(<div ref={rootRef} className={styles.overlay} data-chart-controls onMouseDown={event => { if (event.target === event.currentTarget) { event.preventDefault(); onClose(); } }}>
    <section className={`${styles.drawer} ${row.serviceStandards ? styles.serviceDrawer : ""}`} id={`record-${row.id}`} role="dialog" aria-modal="true" aria-labelledby={titleId}>
      <header className={styles.header}><div><span>RINCIAN DATA</span><h2 id={titleId}>{title}</h2></div><button ref={closeRef} type="button" aria-label="Tutup rincian baris" onClick={onClose}><X size={22} aria-hidden="true" /></button></header>
      <div className={styles.body}>
        {personnelRecord && <section className={styles.personnelSource} aria-label="Nama pegawai pada sumber">
          <h3>Nama pegawai pada sumber</h3>
          <p>{personnelNames?.value || "Nama pegawai belum dicantumkan pada sumber untuk jabatan ini."}</p>
          <small>{personnelNames ? `Catatan SDM · ${personnelNames.label.replace("Sel ", "")}. Penulisan nama mengikuti sumber.` : "Rekap ini berisi jumlah per jabatan, bukan daftar pegawai lengkap."}</small>
        </section>}
        {row.serviceStandards && <ServiceStandardRecord order={row.serviceStandards} />}
        {row.serviceStandards ? <details className={styles.allFields}><summary>Seluruh field dan bukti sumber</summary>{fields}</details> : fields}
        <footer><span>{row.sourceTable}</span><span>ID / baris {row.sourceId}</span></footer>
      </div>
    </section>
  </div>, document.body);
}

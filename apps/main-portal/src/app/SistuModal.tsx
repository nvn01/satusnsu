"use client";
import { useEffect, useId, useRef } from "react";
import { createPortal } from "react-dom";
import styles from "./sistu.module.css";

export default function SistuModal({ title, busy, onClose, children, closeLabel = "Tutup formulir" }: { title: string; busy: boolean; onClose: () => void; children: React.ReactNode; closeLabel?: string }) {
  const dialog = useRef<HTMLDialogElement>(null), titleID = useId();
  useEffect(() => { const node = dialog.current, overflow = document.body.style.overflow; document.body.style.overflow = "hidden"; node?.showModal(); return () => { node?.close(); document.body.style.overflow = overflow; }; }, []);
  return createPortal(<dialog className={styles.dialog} ref={dialog} aria-labelledby={titleID} onCancel={e => { e.preventDefault(); if (!busy) onClose(); }}><div className={styles.dialogHeading}><h2 id={titleID}>{title}</h2><button type="button" disabled={busy} onClick={onClose} aria-label={closeLabel}>×</button></div>{children}</dialog>, document.body);
}

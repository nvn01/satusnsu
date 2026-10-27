"use client";

import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { usePathname, useSearchParams } from "next/navigation";
import { Info, X, type LucideIcon } from "lucide-react";
import styles from "./sistu.module.css";

/** Read-only detail uses the same side-panel pattern as director record details. */
export default function SistuInfo({ label, title = label, children, icon: Icon = Info }: { label: string; title?: string; children: ReactNode; icon?: LucideIcon }) {
  const route = usePathname() + "?" + useSearchParams().toString();
  const [openedAt, setOpenedAt] = useState<string | null>(null);
  if (openedAt !== null && openedAt !== route) setOpenedAt(null);
  const open = openedAt === route;
  const trigger = useRef<HTMLButtonElement>(null), id = useId();
  return <>
    <button ref={trigger} type="button" className={styles.infoButton} aria-haspopup="dialog" aria-expanded={open} aria-controls={open ? id : undefined} onClick={() => setOpenedAt(route)}><Icon size={16} aria-hidden="true" />{label}</button>
    {open && <InfoPanel id={id} title={title} onClose={() => setOpenedAt(null)} restoreFocus={() => trigger.current?.focus({ preventScroll: true })}>{children}</InfoPanel>}
  </>;
}

function InfoPanel({ id, title, children, onClose, restoreFocus }: { id: string; title: string; children: ReactNode; onClose: () => void; restoreFocus: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null), close = useRef<HTMLButtonElement>(null);
  const restore = useRef(restoreFocus);
  useEffect(() => {
    const node = dialog.current, overflow = document.body.style.overflow;
    const returnFocus = restore.current;
    document.body.style.overflow = "hidden";
    node?.showModal();
    close.current?.focus({ preventScroll: true });
    return () => { node?.close(); document.body.style.overflow = overflow; returnFocus(); };
  }, []);
  return createPortal(<dialog ref={dialog} id={id} className={styles.infoDialog} aria-labelledby={id + "-title"} onCancel={event => { event.preventDefault(); onClose(); }} onClick={event => { if (event.target === event.currentTarget) { const rect = event.currentTarget.getBoundingClientRect(); if (event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom) onClose(); } }}>
    <header className={styles.infoHeading}><h2 id={id + "-title"}>{title}</h2><button ref={close} type="button" onClick={onClose} aria-label="Tutup rincian"><X size={20} aria-hidden="true" /></button></header>
    <div className={styles.page + " " + styles.infoBody}>{children}</div>
  </dialog>, document.body);
}

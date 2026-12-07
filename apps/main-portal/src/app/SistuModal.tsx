"use client";
import { useEffect, useId, useRef, type ReactNode } from "react";
import { createPortal } from "react-dom";
import styles from "./sistu.module.css";

type Props = {
  title: string;
  busy: boolean;
  onClose: () => void;
  onCancel?: () => void;
  children: ReactNode;
  closeLabel?: string;
  closeText?: string;
  className?: string;
};

export default function SistuModal({ title, busy, onClose, onCancel = onClose, children, closeLabel = "Tutup formulir", closeText = "×", className }: Props) {
  const dialog = useRef<HTMLDialogElement>(null), titleID = useId();
  useEffect(() => {
    const node = dialog.current, overflow = document.body.style.overflow;
    const trigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    document.body.style.overflow = "hidden";
    node?.showModal();
    return () => {
      node?.close();
      document.body.style.overflow = overflow;
      if (trigger?.isConnected && trigger.getClientRects().length && !trigger.closest("[inert]")) trigger.focus({ preventScroll: true });
    };
  }, []);
  return createPortal(<dialog className={[styles.dialog, className].filter(Boolean).join(" ")} ref={dialog} aria-labelledby={titleID} onCancel={event => {
    event.preventDefault();
    if (!busy) onCancel();
  }}>
    <div className={styles.dialogHeading}><h2 id={titleID}>{title}</h2><button type="button" disabled={busy} onClick={onClose} aria-label={closeLabel}>{closeText}</button></div>
    {children}
  </dialog>, document.body);
}

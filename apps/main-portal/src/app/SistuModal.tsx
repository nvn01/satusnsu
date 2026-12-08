"use client";
import { useEffect, useId, useRef, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { X } from "lucide-react";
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

export default function SistuModal({ title, busy, onClose, onCancel = onClose, children, closeLabel = "Tutup formulir", closeText, className }: Props) {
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
  useEffect(() => {
    const node = dialog.current;
    const scroll = node?.querySelector<HTMLElement>("[data-editor-scroll], [data-maintenance-scroll]");
    if (!node || !scroll) return;
    const update = () => node.toggleAttribute("data-more-form-fields", scroll.scrollHeight - scroll.clientHeight - scroll.scrollTop > 5);
    const resize = new ResizeObserver(update), content = new MutationObserver(update);
    resize.observe(scroll); content.observe(scroll, { childList: true, subtree: true, attributes: true });
    scroll.addEventListener("scroll", update, { passive: true }); update();
    return () => { resize.disconnect(); content.disconnect(); scroll.removeEventListener("scroll", update); };
  }, []);
  return createPortal(<dialog className={[styles.dialog, className].filter(Boolean).join(" ")} ref={dialog} aria-labelledby={titleID} onCancel={event => {
    event.preventDefault();
    if (!busy) onCancel();
  }}>
    <div className={styles.dialogHeading}><div><h2 id={titleID}>{title}</h2><span className={styles.formScrollHint} aria-hidden="true">Masih ada isian di bawah ↓</span></div><button type="button" disabled={busy} onClick={onClose} aria-label={closeLabel}>{closeText || <X size={18} aria-hidden="true" />}</button></div>
    {children}
  </dialog>, document.body);
}

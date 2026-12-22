"use client";
import { useId, useRef, type ReactNode } from "react";
import { Button } from "./ui/Button";
import { Dialog } from "./ui/Dialog";
import { X } from "lucide-react";
import SistuFormGuide from "./SistuFormGuide";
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
  return <Dialog className={[styles.dialog, className].filter(Boolean).join(" ")} dialogRef={dialog} titleId={titleID} busy={busy} onCancel={onCancel}>
    <div className={styles.dialogHeading}>
      <h2 id={titleID}>{title}</h2>
      <SistuFormGuide dialog={dialog} busy={busy} />
      <Button size={closeText ? "normal" : "icon"} disabled={busy} onClick={onClose} aria-label={closeLabel}>{closeText || <X size={18} aria-hidden="true" />}</Button>
    </div>
    {children}
  </Dialog>;
}

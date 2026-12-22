"use client";

import { useId, useRef, type FormEvent, type ReactNode } from "react";
import styles from "./sistu.module.css";

export function SistuFormSection({ title, guideTitle = title, description, children }: { title: string; guideTitle?: string; description?: string; children: ReactNode }) {
  const id = useId();
  return <section className={styles.formSection} aria-labelledby={id}>
    <header><h3 id={id} tabIndex={-1} data-form-section={guideTitle}>{title}</h3>{description && <p>{description}</p>}</header>
    {children}
  </section>;
}

export function RequiredField() {
  return <small className={styles.requiredHint} aria-hidden="true">Wajib</small>;
}

// Only actual form edits count. Searching an evidence catalogue is not an edit.
export function useSistuFormGuard(onClose: () => void, stateChanged = false) {
  const changed = useRef(false);
  function markChanged(event: FormEvent<HTMLElement>) {
    if (!(event.target instanceof HTMLInputElement && event.target.type === "search")) changed.current = true;
  }
  function requestClose() {
    if ((!changed.current && !stateChanged) || window.confirm("Tutup formulir dan buang isian yang belum disimpan?")) onClose();
  }
  return { markChanged, requestClose };
}

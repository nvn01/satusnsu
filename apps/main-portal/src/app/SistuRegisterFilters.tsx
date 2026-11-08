import type { ReactNode } from "react";
import { Search, SlidersHorizontal } from "lucide-react";
import styles from "./sistu.module.css";

export function SistuSearch({ label, children, disabled }: { label: string; children: ReactNode; disabled?: boolean }) {
  return <div className={styles.registerSearch}>
    <label>{label}{children}</label>
    <button type="submit" className={styles.button} disabled={disabled}><Search size={14} aria-hidden="true" />Cari</button>
  </div>;
}

export function SistuFilterDetails({ children, open = false }: { children: ReactNode; open?: boolean }) {
  return <details className={styles.advancedFilters} open={open}>
    <summary><SlidersHorizontal size={14} aria-hidden="true" />Filter lain</summary>
    <div className={styles.advancedFields}>{children}</div>
  </details>;
}

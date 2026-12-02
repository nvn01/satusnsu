import type { ReactNode } from "react";
import { Search, SlidersHorizontal } from "lucide-react";
import styles from "./sistu.module.css";

export function SistuSearch({ label, children, disabled }: { label: string; children: ReactNode; disabled?: boolean }) {
  return <div className={styles.registerSearch}>
    <label>{label}{children}</label>
    <button type="submit" className={styles.button} disabled={disabled}><Search size={14} aria-hidden="true" />Cari</button>
  </div>;
}

export function SistuFilterDetails({ children, open = false, label = "Filter lain" }: { children: ReactNode; open?: boolean; label?: string }) {
  return <details className={styles.advancedFilters} open={open}>
    <summary><SlidersHorizontal size={14} aria-hidden="true" />{label}</summary>
    <div className={styles.advancedFields}>{children}</div>
  </details>;
}

export function SistuActiveFilters({ values, onReset, disabled }: { values: (string | false | null | undefined)[]; onReset: () => void; disabled?: boolean }) {
  const applied = values.filter(Boolean);
  if (!applied.length) return null;
  return <div className={styles.activeFilters} aria-label="Filter aktif"><span>{applied.join(" · ")}</span><button type="button" className={styles.quiet} onClick={onReset} disabled={disabled}>Reset filter</button></div>;
}

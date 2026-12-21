"use client";

import Link from "./PortalRouting";
import { useCallback, useEffect, useRef } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { registerPagination } from "../lib/sistu-register";
import styles from "./sistu.module.css";

/** Only a pager action requests focus. Initial loads and history navigation do not. */
export function useSistuRegisterFocus(page: number, ready: boolean, context = "") {
  const anchor = useRef<HTMLDivElement>(null);
  const registerRef = useCallback((node: HTMLDivElement | null) => { anchor.current = node; }, []);
  const intent = useRef<{ page: number; from: number; context: string } | null>(null);
  useEffect(() => {
    const next = intent.current;
    if (!next) return;
    if (next.context !== context) { intent.current = null; return; }
    if (!ready) return;
    if (page !== next.page && page !== next.from) { intent.current = null; return; }
    if (page !== next.page) return;
    const register = anchor.current?.closest("section");
    const heading = register?.hasAttribute("data-page-heading") ? register.closest("main")?.querySelector<HTMLElement>("h1") : register?.querySelector<HTMLElement>("h2, h3");
    if (!heading) return;
    intent.current = null;
    heading.tabIndex = -1;
    heading.style.scrollMarginTop = "80px";
    heading.focus({ preventScroll: true });
    heading.scrollIntoView({ block: "start" });
  }, [page, ready, context]);
  return { anchor: registerRef, requestPageFocus: (next: number) => { intent.current = { page: next, from: page, context }; } };
}

export function SistuPager({ page, total, pageSize = 20, onChange, pending = false, label = "Halaman daftar Sistu", position = "bottom", pageHref, scope }: {
  page: number; total: number; pageSize?: number; onChange: (page: number) => void; pending?: boolean; label?: string; position?: "top" | "bottom"; pageHref?: (page: number) => string; scope?: string;
}) {
  const range = registerPagination(page, total, pageSize);
  const top = position === "top";
  if (!range.total || !top && range.pages === 1) return null;
  function control(next: number, previous: boolean) {
    const disabled = pending || next < 1 || next > range.pages;
    const text = previous ? "Sebelumnya" : "Berikutnya";
    const ariaLabel = top ? previous ? "Ke halaman sebelumnya" : "Ke halaman berikutnya" : text;
    const content = <>{previous && <ChevronLeft size={15} aria-hidden="true" />}<span>{text}</span>{!previous && <ChevronRight size={15} aria-hidden="true" />}</>;
    return pageHref && !disabled ? <Link className={styles.button} aria-label={ariaLabel} href={pageHref(next)} scroll={false} onClick={() => onChange(next)}>{content}</Link> :
      <button type="button" className={styles.button} aria-label={ariaLabel} disabled={disabled} onClick={() => onChange(next)}>{content}</button>;
  }
  return <nav className={styles.registerPager} data-position={position} aria-label={top ? label + " · atas" : label}>
    <span className={styles.registerRange}><span>{range.start}–{range.end} dari {range.total}</span>{scope && <span className={styles.rangeScope}>{scope}</span>}</span>
    {range.pages > 1 && <div className={styles.registerPageControls}>{control(range.page - 1, true)}<span>{top ? `${range.page} / ${range.pages}` : `Halaman ${range.page} / ${range.pages}`}</span>{control(range.page + 1, false)}</div>}
  </nav>;
}

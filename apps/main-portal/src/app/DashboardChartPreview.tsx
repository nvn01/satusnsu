"use client";

import type { ReactNode } from "react";
import styles from "./dashboard-chart-preview.module.css";

export default function DashboardChartPreview({ children, onOpen, className, label, kind }: {
  children: ReactNode; onOpen: () => void; className?: string; label?: string; kind?: string;
}) {
  const isControl = (target: EventTarget) => target instanceof Element && !!target.closest("[data-chart-controls]");
  // Root previews always open the full chart. Point filtering belongs to RecordTable.
  return <div className={`${styles.preview} ${className ?? ""}`} role="group" tabIndex={0} aria-label={label ? `${label}. Tekan Enter untuk membuka data.` : "Tekan Enter untuk membuka data grafik."} data-kind={kind} data-dashboard-chart-preview
    onClickCapture={event => {
      if (isControl(event.target)) return;
      event.stopPropagation();
      onOpen();
    }}
    onKeyDownCapture={event => {
      if (isControl(event.target) || !["Enter", " "].includes(event.key)) return;
      event.preventDefault();
      event.stopPropagation();
      onOpen();
    }}>
    {children}
  </div>;
}

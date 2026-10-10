"use client";

import { createContext, useCallback, useContext, useEffect, useState, type ReactNode } from "react";
import DashboardSkeleton from "./DashboardSkeleton";
import styles from "./dashboard-loading.module.css";

type Source = "mrb" | "history" | "certificates" | "services" | "locations" | "attention";
const DashboardReadiness = createContext<((source: Source) => void) | null>(null);

export function useDashboardReady(source: Source, ready: boolean) {
  const markReady = useContext(DashboardReadiness);
  useEffect(() => { if (ready) markReady?.(source); }, [markReady, ready, source]);
}

export default function DashboardContent({ children, sources }: { children: ReactNode; sources: readonly Source[] }) {
  const [readySources, setReadySources] = useState<Source[]>([]);
  const markReady = useCallback((source: Source) => setReadySources(previous => previous.includes(source) ? previous : [...previous, source]), []);
  const loading = sources.some(source => !readySources.includes(source));
  return <DashboardReadiness.Provider value={markReady}>
    <div className={styles.root} aria-busy={loading} data-dashboard-loading={loading}>
      {loading && <DashboardSkeleton />}
      <div className={loading ? styles.pending : undefined} aria-hidden={loading || undefined} inert={loading}>{children}</div>
    </div>
  </DashboardReadiness.Provider>;
}

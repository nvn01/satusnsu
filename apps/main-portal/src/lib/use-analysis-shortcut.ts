"use client";

import { useCallback } from "react";
import { useRouter } from "next/navigation";
import { dashboardDestination } from "./analysis-pages";

export function useAnalysisShortcut() {
  const router = useRouter();
  return useCallback((source: Record<string, string | number>, group?: string) => {
    const destination = dashboardDestination(source, group);
    if (!destination) return false;
    router.push(destination);
    return true;
  }, [router]);
}

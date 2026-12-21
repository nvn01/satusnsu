"use client";

import { useCallback } from "react";
import { useRouter } from "./PortalRouting";
import { dashboardDestination } from "../lib/analysis-pages";
import { startPortalNavigation } from "./NavigationFeedback";

export function useAnalysisShortcut() {
  const router = useRouter();
  return useCallback((source: Record<string, string | number>, group?: string) => {
    const destination = dashboardDestination(source, group);
    if (!destination) return false;
    startPortalNavigation(destination);
    router.push(destination);
    return true;
  }, [router]);
}

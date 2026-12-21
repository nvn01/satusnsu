"use client";

import { useCallback, useEffect, useRef, useState, type Dispatch, type SetStateAction } from "react";
import type { Chart } from "./RecordDiagram";
import type { RecordTableProps, TableData, Selection } from "./record-table-types";
import { apiFetch } from "../lib/portal-api";

// Only the most recent query owns the rows, chart context and loading indicator.
export function useRecordData(
  queryString: string, hasChartSelection: boolean, setChartContext: Dispatch<SetStateAction<Chart | null>>,
  { onPeriodChange, onOutcomeContextChange }: RecordTableProps,
) {
  const [data, setData] = useState<TableData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const lastRequestedSearch = useRef("");

  useEffect(() => {
    const controller = new AbortController();
    const requestedSearch = new URLSearchParams(queryString).get("q") ?? "";
    const debounceSearch = requestedSearch !== lastRequestedSearch.current;
    lastRequestedSearch.current = requestedSearch;
    const timer = window.setTimeout(() => {
      setLoading(true); setError("");
      apiFetch(`/api/table-view?${queryString}`, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
        .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Tabel belum dapat dimuat."); return body as TableData; })
        .then(body => {
          if (controller.signal.aborted) return;
          setData(body);
          onPeriodChange?.(body.period);
          onOutcomeContextChange?.(body.outcomeContext);
          // Replace comparison context only when the new query has settled.
          if (!hasChartSelection) setChartContext(null);
        })
        .catch(cause => { if (!controller.signal.aborted && cause.name !== "AbortError") { setData(null); setError(cause.message); } })
        .finally(() => { if (!controller.signal.aborted) setLoading(false); });
    }, debounceSearch ? 250 : 0);
    return () => { window.clearTimeout(timer); controller.abort(); };
  }, [queryString, hasChartSelection, onPeriodChange, onOutcomeContextChange, setChartContext]);

  return { data, loading, setLoading, error, setError };
}

// Selecting every matching row reverses the meaning of IDs. Only exclusions
// need to cross page boundaries in that mode.
export function useRecordSelection(total: number) {
  const [selection, setSelection] = useState<Selection>({ all: false, ids: new Set() });
  const selectAllRef = useRef<HTMLInputElement>(null);

  const selectedCount = selection.all ? Math.max(0, total - selection.ids.size) : selection.ids.size;
  const allSelected = total > 0 && selectedCount === total;
  useEffect(() => {
    if (selectAllRef.current) selectAllRef.current.indeterminate = selectedCount > 0 && !allSelected;
  }, [selectedCount, allSelected]);

  function toggleRow(id: string, checked: boolean) {
    setSelection(previous => {
      const ids = new Set(previous.ids);
      if (checked !== previous.all) ids.add(id); else ids.delete(id);
      return { all: previous.all, ids };
    });
  }

  const clearSelection = useCallback(() => setSelection({ all: false, ids: new Set() }), []);
  return { selection, setSelection, selectedCount, allSelected, toggleRow, selectAllRef, clearSelection };
}

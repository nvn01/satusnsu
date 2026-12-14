"use client";

import { createContext, useCallback, useContext, useEffect, useRef, useState, useSyncExternalStore, type ReactNode } from "react";
import { apiFetch } from "./portal-api";
import type { EntryData } from "./portal-entry";

const EntryContext = createContext<EntryData | undefined>(undefined);

export function EntryProvider({ data, children }: { data?: EntryData; children: ReactNode }) {
  // Links and text work as soon as the document paints. Native controls should
  // only advertise themselves as enabled once React can handle their events.
  const hydrating = useSyncExternalStore(subscribe, client, server);
  return <EntryContext.Provider value={data}>
    {data?.publication && <meta name="satusnsu-publication" content={data.publication} />}
    <fieldset className="portal-controls" disabled={hydrating} role="presentation">{children}</fieldset>
  </EntryContext.Provider>;
}

const subscribe = () => () => {};
const client = () => false;
const server = () => true;

// React reads the server snapshot during SSR and hydration only. Components
// mounted on subsequent navigations never reuse an earlier document's result.
export function useEntryValue<T>(url: string | null) {
  const entry = useContext(EntryContext);
  const hydrating = useSyncExternalStore(subscribe, client, server);
  const [initial] = useState(() => hydrating && url ? entry?.values[url] as T | undefined : undefined);
  const pending = useRef(initial !== undefined);
  const consume = useCallback(() => {
    const ready = pending.current;
    pending.current = false;
    return ready;
  }, []);
  return { initial, consume, receivedAt: entry?.receivedAt ?? "" };
}

type Resource<T> = { key: string; data?: T; error?: string };

export function usePortalResource<T>(url: string | null, refresh = 0, fallback = "Data belum tersedia.") {
  const key = url + ":" + refresh;
  const { initial, consume } = useEntryValue<T>(url);
  const [result, setResult] = useState<Resource<T>>({ key, data: initial });
  useEffect(() => {
    if (!url || consume()) return;
    const controller = new AbortController();
    const { signal } = controller;
    async function load(path: string) {
      try {
        const response = await apiFetch(path, { credentials: "same-origin", cache: "no-store", signal });
        const body = await response.json();
        if (!response.ok) throw new Error(body.error || fallback);
        if (!signal.aborted) setResult({ key, data: body });
      } catch (cause) {
        if (!signal.aborted) setResult({ key, error: cause instanceof Error ? cause.message : fallback });
      }
    }
    void load(url);
    return () => controller.abort();
  }, [url, key, consume, fallback]);
  return result.key === key ? result : { key } as Resource<T>;
}

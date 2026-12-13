"use client";
import { useEffect, useState } from "react";
import { apiFetch } from "./portal-api";
import type { SistuLab } from "./sistu";
import type { SubscopeOption } from "./sistu-subscopes";

export function useSistuRequest<T>(url: string | null, refresh = 0) {
  const key = url + ":" + refresh;
  const [result, setResult] = useState<{ key: string; data?: T; error?: string }>({ key: "" });
  useEffect(() => {
    if (!url) return;
    const controller = new AbortController();
    void (async () => {
      try {
        const response = await apiFetch(url, { credentials: "same-origin", cache: "no-store", signal: controller.signal });
        const body = await response.json();
        if (!response.ok) throw new Error(body.error || "Data belum tersedia.");
        if (!controller.signal.aborted) setResult({ key, data: body });
      } catch (cause) { if (!controller.signal.aborted) setResult({ key, error: cause instanceof Error ? cause.message : "Data belum dapat dimuat." }); }
    })();
    return () => controller.abort();
  }, [url, key]);
  return result.key === key ? result : { key };
}

type SubscopeChoices = { laboratories: SistuLab[]; subscopes: { options: SubscopeOption[] } };

// Choices depend on authorized labs, not the year, selected metric or chart.
// Use the same URL across year changes so a mounted selector keeps its data.
export function useSubscopeChoices(lab: string | null, directorate = "") {
  const query = lab === null ? null : new URLSearchParams({ lab, directorate, projection: "options" });
  return useSistuRequest<SubscopeChoices>(query && "/api/sistu/summary?" + query);
}

export async function sistuDownload(url: string, name: string) {
  const response = await apiFetch(url, { credentials: "same-origin", cache: "no-store" });
  if (!response.ok) { const body = await response.json(); throw new Error(body.error || "Ekspor belum tersedia."); }
  const object = URL.createObjectURL(await response.blob());
  const a = document.createElement("a"); a.href = object; a.download = name; document.body.append(a); a.click(); a.remove();
  window.setTimeout(() => URL.revokeObjectURL(object), 1000);
}

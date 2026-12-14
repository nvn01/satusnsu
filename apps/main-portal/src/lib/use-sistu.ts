"use client";
import { usePortalResource } from "./use-portal-resource";
import { apiFetch } from "./portal-api";
import type { SistuLab } from "./sistu";
import type { SubscopeOption } from "./sistu-subscopes";

export const useSistuRequest = usePortalResource;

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

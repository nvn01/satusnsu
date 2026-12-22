"use client";
import { createContext, useContext } from "react";
import { usePortalResource } from "./use-portal-resource";
import { apiFetch } from "./portal-api";
import type { SistuLab } from "./sistu";
import { subscopeChoicesUrl, type SubscopeOption } from "./sistu-subscopes";

export const useSistuRequest = usePortalResource;

type SubscopeChoices = { laboratories: SistuLab[]; subscopes: { options: SubscopeOption[] } };

type ChoiceResult = ReturnType<typeof useSistuRequest<SubscopeChoices>>;
export const WorkspaceChoices = createContext<{ url: string; result: ChoiceResult } | null>(null);

// Choices depend on authorized labs, not the year, selected metric or chart.
// Use the same URL across year changes so a mounted selector keeps its data.
export function useSubscopeChoices(lab: string | null, directorate = "") {
  const url = lab === null ? null : subscopeChoicesUrl(lab, directorate);
  const workspace = useContext(WorkspaceChoices);
  const shared = workspace && workspace.url === url ? workspace.result : undefined;
  // A record opened directly may not have a register or a scope selector.
  const own = useSistuRequest<SubscopeChoices>(shared ? null : url);
  return shared ?? own;
}

export async function sistuDownload(url: string, name: string) {
  const response = await apiFetch(url, { credentials: "same-origin", cache: "no-store" });
  if (!response.ok) { const body = await response.json(); throw new Error(body.error || "Ekspor belum tersedia."); }
  const object = URL.createObjectURL(await response.blob());
  const a = document.createElement("a"); a.href = object; a.download = name; document.body.append(a); a.click(); a.remove();
  window.setTimeout(() => URL.revokeObjectURL(object), 1000);
}

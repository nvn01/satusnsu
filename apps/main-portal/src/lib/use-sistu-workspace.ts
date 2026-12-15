"use client";

import { useState } from "react";
import { filterAssets, filterDocuments, type AssetDetail, type DocumentDetail, type SistuCatalog, type SistuFilter } from "./sistu";
import { registerPagination, registerRows, workspaceRequest } from "./sistu-register";
import { scopeParameters } from "./sistu-subscopes";
import type { DocumentChoice } from "./sistu-documents";
import { useSistuRequest } from "./use-sistu";

type Query = Pick<URLSearchParams, "get">;

function registerFilter(params: Query): SistuFilter {
  return {
    q: params.get("q") || "", state: params.get("state") || "", field: params.get("field") || "",
    kind: params.get("kind") || "", due: params.get("due") || "",
  };
}

export function useSistuWorkspace(section: string, lab: string, params: Query, refresh: number, linking: boolean) {
  const request = workspaceRequest(section, lab, params);
  const { selectedAsset, selectedDocument, scopeLists, showRecord } = request;
  // Leaving source review refreshes membership without unmounting active uploads.
  const catalog = useSistuRequest<SistuCatalog>(request.url, refresh * 2 + Number(request.sourceView));
  const data = catalog.data;
  const selectedLab = data?.laboratories.find(l => l.id === lab || l.code === lab);
  const labQuery = "?" + new URLSearchParams({ lab });
  const assetDetail = useSistuRequest<AssetDetail>(selectedAsset ? "/api/sistu/assets/" + encodeURIComponent(selectedAsset) + labQuery : null, refresh);
  const documentDetail = useSistuRequest<DocumentDetail>(selectedDocument ? "/api/sistu/documents/" + encodeURIComponent(selectedDocument) + labQuery : null, refresh);

  // Linked document choices have their own loading and retry cycle.
  const [linkRetry, setLinkRetry] = useState(0);
  const needsChoices = selectedAsset && (params.get("tab") === "documents" || linking);
  const choices = useSistuRequest<{ documents: DocumentChoice[] }>(needsChoices
    ? "/api/sistu?" + new URLSearchParams({ lab, ...scopeParameters(params), catalog: "document-options" })
    : null, refresh + linkRetry);

  const filter = registerFilter(params);
  const listing = scopeLists && !showRecord;
  const paged = data?.registerTotal !== undefined;
  const assets = listing && section === "equipment" && data
    ? paged ? data.assets : filterAssets(data.assets, filter)
    : [];
  const documents = listing && section === "documents" && data
    ? paged ? data.documents : filterDocuments(data.documents, filter)
    : [];
  const total = data?.registerTotal ?? (section === "equipment" ? assets.length : documents.length);
  const range = registerPagination(data?.registerPage ?? (params.get("p") || "1"), total);
  const fields = !listing || !data ? [] : [...new Set([
    ...(data.relatedFields ?? []), ...data.assets.flatMap(a => a.fields), ...data.documents.flatMap(d => d.fields),
  ])].sort();

  return {
    ...request, catalog, selectedLab, labQuery, assetDetail, documentDetail, choices,
    retryChoices: () => setLinkRetry(n => n + 1), filter, fields, total, page: range.page,
    assets: registerRows(assets, range, data?.registerTotal),
    documents: registerRows(documents, range, data?.registerTotal),
  };
}

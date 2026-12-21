"use client";

import { useEffect, useRef, useState, type RefObject } from "react";
import { Diagram } from "./RecordDiagram";
import type { ExportScope, RecordTableProps, Selection, TableData } from "./record-table-types";
import { analysisPeriodTitle } from "../lib/analysis-period";
import { flushSync } from "react-dom";
import styles from "./record-table.module.css";
import { apiFetch } from "../lib/portal-api";

const count = (value: number) => value.toLocaleString("id-ID", { maximumFractionDigits: 1 });

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a"); anchor.href = url; anchor.download = filename;
  document.body.appendChild(anchor); anchor.click(); anchor.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function ExportDiagram({ data, note, caption, chartRef }: { data: TableData; note: string; caption: string; chartRef: RefObject<HTMLDivElement | null> }) {
  const chart = { ...data.chart, title: analysisPeriodTitle(data.chart.title, data.period) };
  const review = data.postponementReview;
  const context = chart.group === "Pelaksana individu" ? `${review ? `${count(review.sharedEvents)} kejadian bersama; ${count(review.personEventPairs)} pasangan kejadian–pelaksana. ` : ""}Satu kejadian dihitung sekali per ID pelaksana; jumlah antarbatang tidak aditif.` : chart.group === "Indikasi tahap saat pengunduran" ? "Indikasi dari interval ketat dua milestone bertetangga pada snapshot. Tanggal sama, kosong/tidak urut dan rentang sebelum lab tetap belum pasti; bukan status telat resmi." : "";
  return <div className={styles.exportCanvas} aria-hidden="true" inert><div className={styles.diagram} ref={chartRef}><header><span>SATU SNSU · {count(data.total)} {caption}</span><h3>{chart.title}</h3><p>{note}{context && <> {context}</>}</p></header><Diagram chart={chart}/>{data.chart.points.some(point => point.remainder) && <small>{data.chart.points.filter(point => !point.remainder).length} kelompok terbesar; kelompok lain digabung. Sheet Data tetap memuat semua baris yang diekspor.</small>}</div></div>;
}

function blobBase64(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result).split(",")[1]);
    reader.onerror = () => reject(new Error("Gambar peta belum berhasil dibuat."));
    reader.readAsDataURL(blob);
  });
}

export function useTableExport(
  source: RecordTableProps["source"], queryString: string, presentation: string, data: TableData | null,
  selection: Selection, selectedCount: number, setError: (message: string) => void,
) {
  const [exportOpen, setExportOpen] = useState<ExportScope | null>(null);
  const [capture, setCapture] = useState<{ data: TableData; scope: ExportScope } | null>(null);
  const [busy, setBusy] = useState("");
  const captureRef = useRef<HTMLDivElement>(null);
  const allExportRef = useRef<HTMLDivElement>(null);
  const selectedExportRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!exportOpen) return;
    const node = (exportOpen === "all" ? allExportRef : selectedExportRef).current;
    const outside = (event: PointerEvent) => { if (!node?.contains(event.target as Node)) setExportOpen(null); };
    const escape = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.stopPropagation();
        setExportOpen(null);
        node?.querySelector<HTMLButtonElement>(`[data-export="${exportOpen}"]`)?.focus();
      }
    };
    document.addEventListener("pointerdown", outside);
    node?.addEventListener("keydown", escape);
    return () => { document.removeEventListener("pointerdown", outside); node?.removeEventListener("keydown", escape); };
  }, [exportOpen]);

  async function exportData(format: "csv" | "xlsx" | "png", scope: ExportScope) {
    setExportOpen(null); setBusy(`${scope}-${format}`); setError("");
    try {
      const exportQuery = new URLSearchParams(queryString);
      exportQuery.set("exportScope", scope === "all" ? "all" : selectedCount ? "selected" : "filtered");
      const payload: { selection?: { mode: "include" | "exclude"; ids: string[] }; chartImage?: string } = {};
      if (scope === "selected" && selectedCount) payload.selection = { mode: selection.all ? "exclude" : "include", ids: [...selection.ids] };
      const request = (): RequestInit => ({ credentials: "same-origin", cache: "no-store", ...(payload.selection || payload.chartImage ? { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(payload) } : {}) });
      if (format === "png" || format === "xlsx" && data?.chart.type === "map") {
        // Render the exact export selection, including a full export while the
        // visible table has filters. The visible page is never the image source.
        const previewResponse = await apiFetch(`/api/table-view?${exportQuery}`, request());
        const preview = await previewResponse.json();
        if (!previewResponse.ok) throw new Error(preview.error ?? "Diagram belum dapat dimuat.");
        const exportPreview = preview as TableData;
        if (source.view === "mrb" && source.metric === "maintenance-estimates") exportPreview.chart = { ...exportPreview.chart, maintenanceEstimates: true, ...(!presentation ? { type: "bar" } : {}) };
        flushSync(() => setCapture({ data: exportPreview, scope }));
        if (!captureRef.current) throw new Error("Gambar diagram belum berhasil dibuat.");
        const { toBlob } = await import("html-to-image");
        const image = await toBlob(captureRef.current, { backgroundColor: "#ffffff", pixelRatio: Math.max(2, 1800 / Math.max(captureRef.current.clientWidth, 1)), skipFonts: true });
        if (!image) throw new Error("Gambar diagram belum berhasil dibuat.");
        if (format === "png") {
          downloadBlob(image, previewResponse.headers.get("x-export-filename") ?? "satu-snsu-diagram.png");
          return;
        }
        payload.chartImage = await blobBase64(image);
      }
      exportQuery.set("format", format);
      const response = await apiFetch(`/api/table-view/export?${exportQuery}`, request());
      if (!response.ok) throw new Error((await response.json()).error ?? "Ekspor belum berhasil.");
      const filename = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? `satusnsu.${format}`;
      downloadBlob(await response.blob(), filename);
    } catch (cause) { setError(cause instanceof Error ? cause.message : "Ekspor belum berhasil."); }
    finally { setBusy(""); setCapture(null); }
  }

  const canvas = capture && <ExportDiagram data={capture.data} chartRef={captureRef} caption={capture.scope === "all" ? "BARIS" : "BARIS TERPILIH"} note={(capture.scope === "all" ? capture.data.dateLabel : `${capture.data.dateLabel} · Ekspor terpilih`) + (["deadlines", "delays"].includes(String(source.view)) ? ` · Snapshot SPARTA; cutoff resmi belum tersedia, bukan tahun penuh. ${source.view === "deadlines" ? "Satu baris adalah satu kejadian perubahan target, bukan jumlah alat terlambat." : "Satu baris adalah satu entri alat pada satu permohonan dengan sertifikat terakhir melewati target terakhir."} Selisih memakai hari kalender; aktor dan sebab keterlambatan belum dapat dibuktikan dari snapshot.` : "")}/>;

  return { busy, canvas, exportData, exportOpen, setExportOpen, allExportRef, selectedExportRef };
}

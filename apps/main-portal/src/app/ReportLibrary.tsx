"use client";

import { useState } from "react";
import { Download, FileSpreadsheet, FileText, LoaderCircle } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { mrbReports, type ReportDocument } from "../lib/reports";
import { usePortalAccount } from "./PortalAccount";
import ExecutiveDashboard from "./ExecutiveDashboard";
import styles from "./report-library.module.css";

function MrbReportLibrary() {
  const [downloading, setDownloading] = useState("");
  const [error, setError] = useState("");
  const [status, setStatus] = useState("");

  async function download(report: ReportDocument) {
    if (downloading) return;
    setDownloading(report.id);
    setError("");
    setStatus("");
    try {
      const response = await apiFetch(report.downloadUrl, { credentials: "same-origin", cache: "no-store" });
      if (!response.ok) {
        const body = await response.json().catch(() => null);
        throw new Error(body?.error ?? "Laporan belum dapat diunduh. Coba lagi.");
      }
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement("a");
      link.href = url;
      link.download = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? report.filename;
      document.body.append(link);
      link.click();
      link.remove();
      window.setTimeout(() => URL.revokeObjectURL(url), 1000);
      setStatus("Laporan siap. Unduhan telah dimulai.");
    } catch (cause) {
      if (!(cause instanceof DOMException && cause.name === "AbortError")) setError(cause instanceof Error ? cause.message : "Laporan belum dapat diunduh. Coba lagi.");
    } finally {
      setDownloading("");
    }
  }

  return <section className={styles.library} aria-labelledby="report-library-title">
    <header className={styles.heading}>
      <div><h2 id="report-library-title">Dokumen laporan</h2><p>Unduh rekap capaian dan laporan SNSU MRB.</p></div>
      <span className={styles.count}>{mrbReports.length} dokumen</span>
    </header>
    <div className={styles.list}>
      <div className={styles.listHeading} aria-hidden="true"><span>Nama dokumen</span><span>Format</span><span>Unduh</span></div>
      <ul>
        {mrbReports.map(report => {
          const busy = downloading === report.id;
          const FileIcon = report.format === "XLSX" ? FileSpreadsheet : FileText;
          return <li key={report.id} className={styles.report}>
            <div className={styles.cover} aria-hidden="true"><span>SNSU MRB</span><FileIcon size={36} strokeWidth={1.4} /><strong>{report.format}</strong></div>
            <div className={styles.description}><h3>{report.title}</h3><p>{report.description}</p></div>
            <div className={styles.format}><span>{report.format === "XLSX" ? "Microsoft Excel" : "PDF"}</span><small>.{report.format.toLowerCase()}</small></div>
            <button type="button" className={styles.download} onClick={() => download(report)} disabled={!!downloading} aria-busy={busy} aria-label={`Unduh ${report.title}`}>
              {busy ? <LoaderCircle className={styles.spinner} size={18} aria-hidden="true" /> : <Download size={18} aria-hidden="true" />}
              <span>{busy ? "Menyiapkan…" : report.format === "XLSX" ? "Unduh Excel" : "Unduh PDF"}</span>
            </button>
          </li>;
        })}
      </ul>
    </div>
    {error && <p className={styles.error} role="alert">{error}</p>}
    <p className={styles.status} role="status" aria-atomic="true">{downloading ? "Menyiapkan laporan. Mohon tunggu…" : status}</p>
  </section>;
}

export default function ReportLibrary() {
  const { user } = usePortalAccount();
  if (!user) return null;
  return user.profile === "mrb" ? <MrbReportLibrary /> : <ExecutiveDashboard profile={user.profile} coverage />;
}

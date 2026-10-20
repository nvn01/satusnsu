"use client";

import { useState } from "react";
import { ChevronDown, CloudDownload, LoaderCircle } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { mrbReports, type ReportDocument } from "../lib/reports";
import { usePortalAccount } from "./PortalAccount";
import ExecutiveDashboard from "./ExecutiveDashboard";
import styles from "./report-library.module.css";

function MrbReportLibrary() {
  const [downloading, setDownloading] = useState("");
  const [error, setError] = useState("");
  const [status, setStatus] = useState("");
  const [category, setCategory] = useState("");
  const categories = [...new Set(mrbReports.map(report => report.category))];
  const reports = mrbReports.filter(report => !category || report.category === category);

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
      <h2 id="report-library-title">Dokumen laporan</h2>
      <div className={styles.category}>
        <label className={styles.srOnly} htmlFor="report-category">Kategori dokumen</label>
        <select id="report-category" value={category} onChange={event => setCategory(event.target.value)}>
          <option value="">Semua kategori</option>
          {categories.map(item => <option key={item} value={item}>{item}</option>)}
        </select>
        <ChevronDown size={18} aria-hidden="true" />
      </div>
    </header>
    <div className={styles.list}>
      <table aria-labelledby="report-library-title">
        <thead><tr><th scope="col">Nama dokumen</th><th scope="col">Unduh</th></tr></thead>
        <tbody>{reports.map(report => {
          const busy = downloading === report.id;
          return <tr key={report.id}>
            <td><span className={styles.title}>{report.title}</span><span className={styles.format}>{report.format === "XLSX" ? "Excel (.xlsx)" : "PDF (.pdf)"}</span></td>
            <td><button type="button" className={styles.download} onClick={() => download(report)} disabled={!!downloading} aria-busy={busy} aria-label={`Unduh ${report.title}`} title={`Unduh ${report.title}`}>
              {busy ? <LoaderCircle className={styles.spinner} size={23} aria-hidden="true" /> : <CloudDownload size={23} aria-hidden="true" />}
            </button></td>
          </tr>;
        })}</tbody>
      </table>
    </div>
    {error && <p className={styles.error} role="alert">{error}</p>}
    <p className={styles.status} role="status" aria-atomic="true">{downloading ? "Menyiapkan laporan. Mohon tunggu…" : status}</p>
  </section>;
}

export default function ReportLibrary() {
  const { user } = usePortalAccount();
  if (!user) return null;
  if (user.profile === "lab" || user.profile === "service" || user.profile === "cooperation") return <section className="account-loading"><h2>Pelaporan direktorat tidak tersedia untuk akun ini</h2><p>Gunakan menu ruang kerja sesuai akses akun.</p></section>;
  return user.profile === "mrb" ? <MrbReportLibrary /> : <ExecutiveDashboard profile={user.profile} coverage />;
}

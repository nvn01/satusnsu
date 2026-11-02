"use client";

import { useEffect, useRef, useState } from "react";
import { ChevronDown, CloudDownload, Download, LoaderCircle } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { availableReportSections, mrbReports, reportComposerQuery, type ComposerCatalogue, type ReportDocument } from "../lib/reports";
import { usePortalAccount } from "./PortalAccount";
import styles from "./report-library.module.css";

function CompleteReportDownloads({ profile }: { profile: "mrb" | "tk" | "deputy" }) {
  const [downloading, setDownloading] = useState("");
  const [error, setError] = useState("");
  const [status, setStatus] = useState("");
  const [category, setCategory] = useState("");
  const documents: readonly ReportDocument[] = profile === "mrb" ? mrbReports : [{ id: "executive", title: "Rekap lengkap SNSU sesuai akses", description: "Rekap seluruh tahun sumber yang tersedia.", format: "XLSX", category: "Rekap capaian", downloadUrl: "/api/analytics/executive/export?year=0&directorate=" + (profile === "tk" ? "tk" : ""), filename: "Rekap-SNSU.xlsx" }];
  const categories = [...new Set(documents.map(report => report.category))];
  const reports = documents.filter(report => !category || report.category === category);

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
      <h2 id="report-library-title">Laporan lengkap</h2>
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

function ReportComposer({ profile }: { profile: "mrb" | "tk" | "deputy" }) {
  const [year, setYear] = useState("2026");
  const [directorate, setDirectorate] = useState(profile === "deputy" ? "" : profile);
  const [field, setField] = useState("");
  const [subscope, setSubscope] = useState("");
  const [measurement, setMeasurement] = useState("");
  const [selected, setSelected] = useState<string[]>(["certificates"]);
  const [result, setResult] = useState<{ query: string; data?: ComposerCatalogue; error?: string }>();
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState("");
  const [status, setStatus] = useState("");
  const exportController = useRef<AbortController | null>(null);
  const query = reportComposerQuery({ year, directorate, field, subscope, measurement });
  const catalogue = result?.data;
  const ready = result?.query === query && !!catalogue;
  const error = result?.query === query ? result.error : undefined;
  const choices = catalogue ? availableReportSections(catalogue.sections, selected) : [];
  const maxSections = catalogue?.maxSections ?? 8;
  const activeSubscope = catalogue?.subscopes.find(item => item.code === subscope);

  useEffect(() => {
    const controller = new AbortController();
    apiFetch("/api/reports/composer?" + query, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Pilihan laporan belum tersedia"); return body as ComposerCatalogue; })
      .then(data => { if (!controller.signal.aborted) { setResult({ query, data }); setSelected(previous => availableReportSections(data.sections, previous)); } })
      .catch(cause => { if (!controller.signal.aborted) setResult({ query, error: cause instanceof Error ? cause.message : "Pilihan laporan belum tersedia" }); });
    return () => controller.abort();
  }, [query]);
  useEffect(() => () => exportController.current?.abort(), []);

  async function downloadSelected() {
    if (!ready || !choices.length || exporting || choices.length > maxSections) return;
    const controller = new AbortController(); exportController.current = controller;
    setExporting(true); setExportError(""); setStatus("");
    try {
      const params = reportComposerQuery({ year, directorate, field, subscope, measurement, sections: choices });
      const response = await apiFetch("/api/reports/composer/export?" + params, { credentials: "same-origin", cache: "no-store", signal: controller.signal });
      if (!response.ok) { const body = await response.json().catch(() => null); throw new Error(body?.error ?? "Laporan belum dapat disiapkan"); }
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement("a"); link.href = url; link.download = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? "Laporan-Terpilih-SNSU.xlsx";
      document.body.append(link); link.click(); link.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000);
      setStatus("Unduhan dimulai. Setiap bagian memuat data, diagram, dan catatan sumbernya.");
    } catch (cause) {
      if (cause instanceof DOMException && cause.name === "AbortError") setStatus("Penyusunan laporan dibatalkan.");
      else setExportError(cause instanceof Error ? cause.message : "Laporan belum dapat disiapkan");
    } finally { exportController.current = null; setExporting(false); }
  }

  return <section className={styles.composer} aria-labelledby="report-composer-title">
    <header className={styles.composerHeading}><div><h1 id="report-composer-title">Pelaporan</h1><p>Pilih periode dan submenu untuk disusun dalam satu berkas Excel.</p></div></header>
    <div className={styles.filters}>
      <label>Tahun<select aria-label="Tahun laporan terpilih" value={year} onChange={event => setYear(event.target.value)} disabled={exporting}><option value="0">Semua tahun sumber</option>{[...new Set([year === "0" ? "2026" : year, ...(catalogue?.years ?? ["2026"])])].sort((a,b) => Number(b)-Number(a)).map(item => <option key={item} value={item}>{item}</option>)}</select></label>
      {profile === "deputy" && <label>Direktorat<select aria-label="Cakupan laporan terpilih" value={directorate} onChange={event => { setDirectorate(event.target.value); setField(""); setSubscope(""); setMeasurement(""); setStatus(""); }} disabled={exporting}><option value="">Seluruh SNSU sesuai akses</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label>}
      <label>Laboratorium<select aria-label="Laboratorium laporan terpilih" value={field} onChange={event => { setField(event.target.value); setSubscope(""); setMeasurement(""); setStatus(""); }} disabled={exporting || !ready}><option value="">Seluruh laboratorium sesuai akses</option>{catalogue?.laboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>
      {field && <label>Sublingkup<select aria-label="Sublingkup laporan terpilih" value={subscope} onChange={event => { setSubscope(event.target.value); setMeasurement(""); setStatus(""); }} disabled={exporting || !ready}><option value="">Seluruh sublingkup</option>{catalogue?.subscopes.map(item => <option key={item.code} value={item.code}>{item.name}</option>)}</select></label>}
      {subscope && !!activeSubscope?.measurements.length && <label>Detail pengukuran<select aria-label="Detail pengukuran laporan terpilih" value={measurement} onChange={event => setMeasurement(event.target.value)} disabled={exporting || !ready}><option value="">Seluruh detail dalam sublingkup</option>{activeSubscope.measurements.map(item => <option key={item.code} value={item.code}>{item.name}</option>)}</select></label>}
    </div>
    <fieldset className={styles.menuSelection} disabled={exporting || !ready} aria-busy={!ready && !error}>
      <legend>Submenu laporan <span>Pilih maksimal {maxSections} bagian</span></legend>
      {!catalogue && !error && <p role="status">Memuat pilihan laporan…</p>}
      <div className={styles.menuGrid}>{catalogue?.sections.map(item => <label key={item.id} className={styles.menuChoice} data-unavailable={!item.available || undefined}>
        <input type="checkbox" checked={choices.includes(item.id)} onChange={event => setSelected(previous => event.target.checked ? [...previous, item.id] : previous.filter(id => id !== item.id))} disabled={!item.available || !choices.includes(item.id) && choices.length >= maxSections} />
        <span><strong>{item.title}</strong><small>{item.available ? item.description : item.reason}</small></span>
      </label>)}</div>
    </fieldset>
    {error && <p className={styles.error} role="alert">{error}</p>}
    {exportError && <p className={styles.error} role="alert">{exportError}</p>}
    <div className={styles.composerActions}><div><strong>{choices.length} submenu dipilih</strong><p>Periode dan dasar hitung tetap dijelaskan per bagian. Jumlah dari sumber berbeda tidak dijumlahkan menjadi satu total.</p></div><button type="button" className={styles.composeDownload} disabled={!ready || !choices.length || exporting} onClick={() => void downloadSelected()}>{exporting ? <LoaderCircle size={18} className={styles.spinner} aria-hidden="true" /> : <Download size={18} aria-hidden="true" />}{exporting ? "Menyusun laporan…" : "Unduh laporan terpilih"}</button>{exporting && <button type="button" className={styles.cancel} onClick={() => exportController.current?.abort()}>Batalkan</button>}</div>
    <p className={styles.status} role="status" aria-atomic="true">{status}</p>
  </section>;
}

export default function ReportLibrary() {
  const { user } = usePortalAccount();
  if (!user) return null;
  if (user.profile !== "mrb" && user.profile !== "tk" && user.profile !== "deputy") return <section className="account-loading"><h2>Pelaporan direktorat tidak tersedia untuk akun ini</h2><p>Gunakan menu ruang kerja sesuai akses akun.</p></section>;
  return <><ReportComposer key={user.profile} profile={user.profile} /><CompleteReportDownloads key={user.profile} profile={user.profile} /></>;
}

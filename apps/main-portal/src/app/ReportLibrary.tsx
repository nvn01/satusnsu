"use client";

import { useEffect, useRef, useState } from "react";
import { ChevronDown, CloudDownload, Download, LoaderCircle } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { availableReportSections, mrbReports, reportComposerQuery, type ComposerCatalogue, type ReportDocument } from "../lib/reports";
import { usePortalAccount } from "./PortalAccount";
import styles from "./report-library.module.css";

function CompleteReportDownloads({ profile, onBusyChange }: { profile: "mrb" | "tk" | "deputy"; onBusyChange: (busy: boolean) => void }) {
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
    onBusyChange(true);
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
      onBusyChange(false);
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
  const [mode, setMode] = useState<"single" | "combined" | "complete">("complete");
  const [category, setCategory] = useState("");
  const [completeBusy, setCompleteBusy] = useState(false);
  const [year, setYear] = useState("2026");
  const [directorate, setDirectorate] = useState(profile === "deputy" ? "" : profile);
  const [field, setField] = useState("");
  const [subscope, setSubscope] = useState("");
  const [measurement, setMeasurement] = useState("");
  const [selected, setSelected] = useState<string[]>([]);
  const [result, setResult] = useState<{ query: string; data?: ComposerCatalogue; error?: string }>();
  const [activeDownload, setActiveDownload] = useState("");
  const exporting = activeDownload !== "";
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
  const categoryFor = (value: string) => value.startsWith("Keuangan") ? "Keuangan" : value;
  const categories = [...new Set(catalogue?.sections.map(item => categoryFor(item.category)) ?? [])];
  const sections = catalogue?.sections.filter(item => !category || categoryFor(item.category) === category) ?? [];

  const needsCatalogue = mode !== "complete";
  useEffect(() => {
    if (!needsCatalogue) return;
    const controller = new AbortController();
    apiFetch("/api/reports/composer?" + query, { credentials: "same-origin", cache: "no-store", signal: controller.signal })
      .then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error ?? "Pilihan laporan belum tersedia"); return body as ComposerCatalogue; })
      .then(data => { if (!controller.signal.aborted) { setResult({ query, data }); setSelected(previous => availableReportSections(data.sections, previous)); } })
      .catch(cause => { if (!controller.signal.aborted) setResult({ query, error: cause instanceof Error ? cause.message : "Pilihan laporan belum tersedia" }); });
    return () => controller.abort();
  }, [needsCatalogue, query]);
  useEffect(() => () => exportController.current?.abort(), []);

  async function downloadSections(ids: string[]) {
    if (!ready || !ids.length || exporting || exportController.current || ids.length > maxSections || !catalogue || availableReportSections(catalogue.sections, ids).length !== ids.length) return;
    const controller = new AbortController(); exportController.current = controller;
    setActiveDownload(ids.length === 1 ? ids[0] : "combined"); setExportError(""); setStatus("");
    try {
      const params = reportComposerQuery({ year, directorate, field, subscope, measurement, sections: ids });
      const response = await apiFetch("/api/reports/composer/export?" + params, { credentials: "same-origin", cache: "no-store", signal: controller.signal });
      if (!response.ok) { const body = await response.json().catch(() => null); throw new Error(body?.error ?? "Laporan belum dapat disiapkan"); }
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement("a"); link.href = url; link.download = response.headers.get("content-disposition")?.match(/filename="([^"]+)"/)?.[1] ?? "Laporan-Terpilih-SNSU.xlsx";
      document.body.append(link); link.click(); link.remove(); window.setTimeout(() => URL.revokeObjectURL(url), 1000);
      setStatus(ids.length === 1 ? `${catalogue.sections.find(item => item.id === ids[0])?.title} berhasil diunduh.` : "Laporan gabungan berhasil diunduh.");
    } catch (cause) {
      if (cause instanceof DOMException && cause.name === "AbortError") setStatus("Penyusunan laporan dibatalkan.");
      else setExportError(cause instanceof Error ? cause.message : "Laporan belum dapat disiapkan");
    } finally { exportController.current = null; setActiveDownload(""); }
  }

  function changeFilters(update: () => void) { update(); setStatus(""); setExportError(""); }

  return <section className={styles.composer} aria-labelledby="report-composer-title">
    <header className={styles.composerHeading}><h1 id="report-composer-title">Pelaporan</h1></header>
    <div className={styles.modes} role="group" aria-label="Jenis laporan">
      {([['complete','Laporan lengkap'],['single','Per submenu'],['combined','Gabungkan']] as const).map(([value,label]) => <button type="button" key={value} aria-pressed={mode === value} disabled={exporting || completeBusy} onClick={() => { setMode(value); setStatus(""); setExportError(""); }}>{label}</button>)}
    </div>
    {mode === "complete" ? <CompleteReportDownloads profile={profile} onBusyChange={setCompleteBusy} /> : <>
      <div className={styles.filters}>
        <label>Tahun<select aria-label="Tahun laporan terpilih" value={year} onChange={event => changeFilters(() => setYear(event.target.value))} disabled={exporting}><option value="0">Semua tahun sumber</option>{[...new Set([year === "0" ? "2026" : year, ...(catalogue?.years ?? ["2026"])])].sort((a,b) => Number(b)-Number(a)).map(item => <option key={item} value={item}>{item}</option>)}</select></label>
        {profile === "deputy" && <label>Direktorat<select aria-label="Cakupan laporan terpilih" value={directorate} onChange={event => changeFilters(() => { setDirectorate(event.target.value); setField(""); setSubscope(""); setMeasurement(""); })} disabled={exporting}><option value="">Seluruh SNSU</option><option value="mrb">SNSU MRB</option><option value="tk">SNSU TK</option></select></label>}
        <label>Laboratorium<select aria-label="Laboratorium laporan terpilih" value={field} onChange={event => changeFilters(() => { setField(event.target.value); setSubscope(""); setMeasurement(""); })} disabled={exporting || !ready}><option value="">Seluruh laboratorium</option>{catalogue?.laboratories.map(item => <option key={item.field} value={item.field}>{item.label}</option>)}</select></label>
        {field && <label>Sublingkup<select aria-label="Sublingkup laporan terpilih" value={subscope} onChange={event => changeFilters(() => { setSubscope(event.target.value); setMeasurement(""); })} disabled={exporting || !ready}><option value="">Seluruh sublingkup</option>{catalogue?.subscopes.map(item => <option key={item.code} value={item.code}>{item.name}</option>)}</select></label>}
        {subscope && !!activeSubscope?.measurements.length && <label>Detail pengukuran<select aria-label="Detail pengukuran laporan terpilih" value={measurement} onChange={event => changeFilters(() => setMeasurement(event.target.value))} disabled={exporting || !ready}><option value="">Seluruh detail</option>{activeSubscope.measurements.map(item => <option key={item.code} value={item.code}>{item.name}</option>)}</select></label>}
      </div>
      <div className={styles.tableHeading}>
        <h2>{mode === "combined" ? "Pilih laporan untuk digabung" : "Daftar laporan"}</h2>
        <div className={styles.category}><label className={styles.srOnly} htmlFor="report-submenu-category">Kategori laporan</label><select id="report-submenu-category" value={category} onChange={event => setCategory(event.target.value)} disabled={exporting}><option value="">Semua kategori</option>{categories.map(item => <option key={item} value={item}>{item}</option>)}</select><ChevronDown size={18} aria-hidden="true" /></div>
      </div>
      {!ready && !error && <p role="status" className={styles.status}>Memuat pilihan laporan…</p>}
      <div className={styles.list} aria-busy={!ready && !error}>
        <table aria-label={mode === "combined" ? "Pilih submenu laporan gabungan" : "Laporan per submenu"}>
          <thead><tr>{mode === "combined" && <th scope="col" className={styles.selectionColumn}>Pilih</th>}<th scope="col">Nama laporan</th>{mode === "single" && <th scope="col">Unduh</th>}</tr></thead>
          <tbody>{sections.map(item => <tr key={item.id} data-unavailable={!item.available || undefined}>
            {mode === "combined" && <td className={styles.selectionColumn}><input type="checkbox" id={"report-section-"+item.id} aria-label={"Pilih "+item.title} checked={choices.includes(item.id)} onChange={event => setSelected(previous => event.target.checked ? [...previous,item.id] : previous.filter(id => id !== item.id))} disabled={exporting || !ready || !item.available || !choices.includes(item.id) && choices.length >= maxSections} /></td>}
            <td>{mode === "combined" ? <label className={styles.title} htmlFor={"report-section-"+item.id}>{item.title}</label> : <span className={styles.title}>{item.title}</span>}{!item.available && <span className={styles.unavailable}>{item.reason}</span>}</td>
            {mode === "single" && <td><button type="button" className={styles.download} disabled={!ready || !item.available || exporting} onClick={() => void downloadSections([item.id])} aria-label={"Unduh "+item.title} title={!item.available ? item.reason : "Unduh "+item.title} aria-busy={activeDownload === item.id}>{activeDownload === item.id ? <LoaderCircle className={styles.spinner} size={21} aria-hidden="true" /> : <CloudDownload size={21} aria-hidden="true" />}</button></td>}
          </tr>)}</tbody>
        </table>
      </div>
      {mode === "combined" && <div className={styles.composerActions}><div><strong>{choices.length} dipilih</strong><span>maksimal {maxSections} laporan</span>{choices.length > 0 && <button type="button" className={styles.clear} disabled={exporting} onClick={() => setSelected([])}>Kosongkan</button>}</div><button type="button" className={styles.composeDownload} disabled={!ready || !choices.length || exporting} onClick={() => void downloadSections(choices)}>{exporting ? <LoaderCircle size={18} className={styles.spinner} aria-hidden="true" /> : <Download size={18} aria-hidden="true" />}{exporting ? "Menyusun…" : "Unduh gabungan"}</button></div>}
      {exporting && <div className={styles.downloadProgress} role="status"><span>Menyiapkan laporan…</span><button type="button" className={styles.cancel} onClick={() => exportController.current?.abort()}>Batalkan</button></div>}
    </>}
    {mode !== "complete" && error && <p className={styles.error} role="alert">{error}</p>}
    {exportError && <p className={styles.error} role="alert">{exportError}</p>}
    {status && <p className={styles.status} role="status" aria-atomic="true">{status}</p>}
  </section>;
}

export default function ReportLibrary() {
  const { user } = usePortalAccount();
  if (!user) return null;
  if (user.profile !== "mrb" && user.profile !== "tk" && user.profile !== "deputy") return <section className="account-loading"><h2>Pelaporan direktorat tidak tersedia untuk akun ini</h2><p>Gunakan menu ruang kerja sesuai akses akun.</p></section>;
  return <ReportComposer key={user.profile} profile={user.profile} />;
}

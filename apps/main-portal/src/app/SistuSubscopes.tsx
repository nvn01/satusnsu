"use client";

import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useState, type ReactNode } from "react";
import { CalendarDays, ChartNoAxesColumn, Coins, Download, ListChecks, Table2 } from "lucide-react";
import { coverageKindLabels, changeSubscopeFilter, elapsedDays, measurementOptions, monthlyServiceTotals, scopeOptions, scopeParameters, sistuScopeHref, type SubscopeOption, type SubscopeSummary } from "../lib/sistu-subscopes";
import { monthLabels, sistuDate } from "../lib/sistu";
import { sistuDownload, useSistuRequest } from "../lib/use-sistu";
import { CountBars } from "./SistuCharts";
import SistuInfo from "./SistuInfo";
import styles from "./sistu.module.css";
import { selectedSubscopeView, subscopePresentationViews, type SubscopePresentation } from "../lib/service-subscopes";

export function SubscopeFilters({ options, lab, pending = false, onChange, children }: { options: SubscopeOption[]; lab: string; pending?: boolean; onChange: (key: string, value: string) => void; children?: ReactNode }) {
  const params = useSearchParams(), selected = params.get("subscope") || "", measurement = params.get("measurement") || "";
  const groups = scopeOptions(options, lab), details = measurementOptions(options, lab, selected);
  return <div className={styles.filters} aria-busy={pending}>
    {children}<label>Sublingkup<select value={selected} disabled={pending} onChange={e => onChange("subscope", e.target.value)}><option value="">Semua sublingkup</option>{groups.map(o => <option key={o.code} value={o.code}>{o.name}</option>)}<option value="unmapped">Belum terpetakan</option></select></label>
    <label>Detail pengukuran<select value={measurement} disabled={pending || !selected || !details.length} onChange={e => onChange("measurement", e.target.value)}><option value="">Seluruh detail dalam sublingkup</option>{details.map(o => <option key={o.code} value={o.code}>{o.name}</option>)}</select></label>
    {selected && <button className={styles.quiet} disabled={pending} onClick={() => onChange("subscope", "")}>Semua sublingkup</button>}
  </div>;
}

// Shared navigation for the existing operational modules. The API applies the
// selected stable codes; the browser never infers membership from a title.
export function SubscopeContext({ lab }: { lab: string }) {
  const params = useSearchParams(), router = useRouter();
  const { data, error } = useSistuRequest<SubscopeSummary>("/api/sistu/subscopes?" + new URLSearchParams({ lab, year: "0" }));
  function change(key: string, value: string) { const next = changeSubscopeFilter(params.toString(), key, value); router.replace(window.location.pathname + "?" + next, { scroll: false }); }
  return <div className={styles.subscopeContext}>
    <div><Link href={sistuScopeHref("overview", params, { lab, recap: "subscopes" })}>Rekap sublingkup →</Link><p className={styles.note}>Pilihan sublingkup mengikuti rekaman yang telah dipetakan.</p></div>
    {error ? <p role="alert" className={styles.error}>{error}</p> : data ? <SubscopeFilters options={data.options} lab={lab} onChange={change} /> : <p role="status" className={styles.note}>Memuat pilihan sublingkup…</p>}
  </div>;
}

export default function SistuSubscopes({ data, lab, year, operational = false, presentation = "combined" }: { data?: SubscopeSummary; lab: string; year: string; operational?: boolean; presentation?: SubscopePresentation }) {
  const params = useSearchParams(), router = useRouter(), pathname = usePathname();
  const [downloading, setDownloading] = useState(false), [notice, setNotice] = useState(""), [chart, setChart] = useState(presentation === "services");
  const view = selectedSubscopeView(presentation, params.get("scopeview"));
  function setView(value: string) { const next = new URLSearchParams(params); next.set("scopeview", value); router.replace(pathname + "?" + next, { scroll: false }); }
  if (!data) return <p className={styles.empty}>Rekap sublingkup belum tersedia pada cakupan ini.</p>;
  const rows = data.rows, severalLabs = new Set(rows.map(r => r.laboratoryId)).size > 1;
  const coverage = data.coverage.filter(r => presentation === "combined" || (["REQUEST", "CERTIFICATE", "CATALOG"].includes(r.kind) === (presentation === "services")));
  const notes = data.notes.filter(note => presentation !== "management" || !/\b(permohonan|sertifikat|tagihan|layanan|order|kalender)\b/i.test(note));
  const label = (r: typeof rows[number]) => (severalLabs ? r.laboratoryName + " · " : "") + r.name;
  const monthRows = monthlyServiceTotals(data.monthly).slice(-12);
  const tabs = subscopePresentationViews(presentation);
  function choose(code: string) { const next = changeSubscopeFilter(params.toString(), "subscope", code); if (presentation !== "services") next.set("recap", "subscopes"); router.replace(pathname + "?" + next, { scroll: false }); }
  async function download() {
    setDownloading(true); setNotice("");
    try { await sistuDownload("/api/sistu/subscopes/export?" + new URLSearchParams({ lab, year, directorate: params.get("directorate") || "", presentation, ...scopeParameters(params) }), presentation === "services" ? "layanan-sublingkup-snsu.xlsx" : "rekap-sublingkup-snsu.xlsx"); setNotice("Rekap agregat sesuai cakupan telah diunduh."); }
    catch (e) { setNotice(e instanceof Error ? e.message : "Unduhan belum tersedia."); } finally { setDownloading(false); }
  }
  function tabKey(key: string, current: number) { const next = key === "Home" ? 0 : key === "End" ? tabs.length - 1 : key === "ArrowRight" ? (current + 1) % tabs.length : key === "ArrowLeft" ? (current + tabs.length - 1) % tabs.length : -1; if (next < 0) return false; setView(tabs[next][0]); document.getElementById("subscope-tab-" + tabs[next][0])?.focus(); return true; }
  return <section aria-label="Rekap sublingkup" className={styles.subscopePanel}>
    <div className={styles.sectionHead}><div><h3>{presentation === "services" ? "Layanan per sublingkup" : "Rekap per sublingkup"}</h3><p className={styles.note}>{presentation === "management" ? "Kapabilitas dan dukungan mutu yang telah terhubung dengan bukti lab." : presentation === "services" ? "Permohonan, sertifikat dan waktu layanan pada data yang sudah dipetakan." : "Layanan, kapabilitas, dan dukungan yang telah terhubung."}</p></div><button className={styles.button} disabled={downloading} onClick={download}><Download size={16} aria-hidden="true" />{downloading ? "Menyiapkan…" : "Unduh Excel"}</button></div>
    {data.selected.measurement && <p className={styles.note}>Pilihan detail hanya memuat rekaman yang memiliki pemetaan detail tersebut. Rekaman yang baru menyebut kelompok induknya belum dimasukkan ke detail tertentu.</p>}
    {notice && <p className={styles.notice} role="status">{notice}</p>}
    <div className={styles.subscopeViews} role="tablist" aria-label="Bagian rekap sublingkup">{tabs.map(([key, text], i) => <button key={key} id={"subscope-tab-" + key} role="tab" aria-selected={view === key} aria-controls={"subscope-panel-" + key} tabIndex={view === key ? 0 : -1} onClick={() => setView(key)} onKeyDown={e => { if (tabKey(e.key, i)) e.preventDefault(); }}>{text}</button>)}</div>
    <div className={styles.recapTools}><div className={styles.detailActions} aria-label="Rincian sublingkup">{view === "services" && monthRows.length > 0 && <SistuInfo label="Rincian bulanan" title="Rincian bulanan · paling banyak 12 periode terakhir" icon={CalendarDays}><div className={styles.subscopeTableWrap}><table className={styles.subscopeTable}><thead><tr><th scope="col">Periode</th><th scope="col">Permohonan masuk</th><th scope="col">Sertifikat terbit</th></tr></thead><tbody>{monthRows.map(r => <tr key={r.year + ":" + r.month}><th scope="row">{monthLabels[r.month]} {r.year}</th><td>{r.requests.toLocaleString("id-ID")}</td><td>{r.certificates.toLocaleString("id-ID")}</td></tr>)}</tbody></table></div><p>Jumlah kedua kejadian tidak membentuk tingkat penyelesaian satu kohort.</p></SistuInfo>}{view === "services" && <SistuInfo label="Tagihan indikatif" title="Tagihan bertanggal bayar · indikatif" icon={Coins}><div className={styles.subscopeTableWrap}><table className={styles.subscopeTable}><thead><tr><th scope="col">Sublingkup</th><th scope="col">Nilai tagihan indikatif</th></tr></thead><tbody>{rows.map(r => <tr key={r.laboratoryId + r.code}><th scope="row">{label(r)}</th><td>{r.services.paidBillingIndicative.toLocaleString("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 })}</td></tr>)}</tbody></table></div><p>Nilai mengikuti sumber tagihan bertanggal bayar dan belum menyatakan realisasi PNBP resmi.</p></SistuInfo>}<SistuInfo label="Cakupan & sumber" title="Cakupan pemetaan dan sumber" icon={ListChecks}><p>{presentation === "services" ? data.periods.serviceBasis : data.periods.recordBasis}</p><div className={styles.subscopeTableWrap}><table className={styles.subscopeTable}><thead><tr><th scope="col">Jenis rekaman</th><th scope="col">Identitas unik</th><th scope="col">Terpetakan</th><th scope="col">Belum terpetakan</th><th scope="col">Perlu dipastikan</th><th scope="col">Di luar cakupan</th><th scope="col">Lebih dari satu lingkup</th></tr></thead><tbody>{coverage.map(r => <tr key={r.kind}><th scope="row">{coverageKindLabels[r.kind] || r.kind}</th><td>{r.total}</td><td>{r.mapped}</td><td>{r.unmapped}</td><td>{r.ambiguous}</td><td>{r.excluded ?? "—"}</td><td>{r.multiScope}</td></tr>)}</tbody></table></div><p>Versi pemetaan: {data.mappingVersion || "Belum tercatat"}. {presentation !== "management" && <>Permohonan terakhir: {data.periods.requestThrough || "Belum tersedia"}; sertifikat terakhir: {data.periods.certificateThrough || "Belum tersedia"}. </>} Cutoff sumber: {data.periods.sourceCutoff || "Belum diketahui"}.</p>{notes.map((note, i) => <p key={i}>{note}</p>)}<p>Rekap dibaca {sistuDate(data.periods.observedAt)}; waktu pembacaan bukan cutoff isi sumber.</p></SistuInfo></div>{view === "services" && <div className={styles.viewSwitch} role="group" aria-label="Penyajian layanan"><button type="button" aria-pressed={!chart} onClick={() => setChart(false)}><Table2 size={15} aria-hidden="true" />Tabel</button><button type="button" aria-pressed={chart} onClick={() => setChart(true)}><ChartNoAxesColumn size={15} aria-hidden="true" />Grafik</button></div>}</div>
    {!rows.length && <p className={styles.empty}>Belum ada data pada pilihan ini. Coba cakupan lain atau tinjau pemetaan sumber.</p>}
    <div role="tabpanel" id="subscope-panel-services" aria-labelledby="subscope-tab-services" hidden={view !== "services"}>
      {!chart && <div className={styles.subscopeTableWrap}><table className={styles.subscopeTable}><caption>Permohonan menurut tanggal daftar; sertifikat menurut tanggal pengesahan</caption><thead><tr><th scope="col">Sublingkup</th><th scope="col">Permohonan</th><th scope="col">Sertifikat</th><th scope="col">Median waktu</th><th scope="col">P90 waktu</th><th scope="col">Pasangan tanggal</th></tr></thead><tbody>{rows.map(r => <tr key={r.laboratoryId + r.code}><th scope="row"><button className={styles.subscopeLink} onClick={() => choose(r.code)}>{label(r)}</button>{r.unassigned && <small>Belum dapat diklasifikasikan</small>}</th><td>{r.services.requests.toLocaleString("id-ID")}</td><td>{r.services.certificates.toLocaleString("id-ID")}</td><td>{elapsedDays(r.services.medianDays)}</td><td>{elapsedDays(r.services.p90Days)}</td><td>{r.services.datedCertificates.toLocaleString("id-ID")}</td></tr>)}</tbody></table></div>}
      <p className={styles.note}>{data.periods.serviceBasis} {data.periods.tatBasis || "Waktu adalah selisih hari kalender pada pasangan tanggal yang valid, bukan SLA resmi. Permohonan dan sertifikat memakai kohort tanggal berbeda."}</p>
      {chart && rows.length > 0 && <div className={styles.chartGrid}><CountBars title="Permohonan masuk" unit="ID permohonan unik · tanggal daftar" rows={rows.map(r => ({ label: label(r), count: r.services.requests }))} /><CountBars title="Sertifikat terbit" unit="nomor sertifikat unik · tanggal pengesahan" rows={rows.map(r => ({ label: label(r), count: r.services.certificates }))} /></div>}

    </div>
    <div role="tabpanel" id="subscope-panel-capabilities" aria-labelledby="subscope-tab-capabilities" hidden={view !== "capabilities"}>
      <div className={styles.subscopeTableWrap}><table className={styles.subscopeTable}><caption>Kapabilitas yang tercatat menurut sublingkup</caption><thead><tr><th scope="col">Sublingkup</th><th scope="col">Klaim lingkup</th><th scope="col">Usulan</th><th scope="col">Keputusan pada bukti</th><th scope="col">Metode</th><th scope="col">Instruksi induk</th><th scope="col">Baru rujukan</th><th scope="col">Penjaminan hasil</th></tr></thead><tbody>{rows.map(r => <tr key={r.laboratoryId + r.code}><th scope="row">{label(r)}<small>{r.capabilities.scopeDrafts} klaim draf</small></th><td>{r.capabilities.scopes}</td><td>{r.capabilities.scopeProposals}</td><td>{r.capabilities.scopeDecisions}</td><td>{r.capabilities.methods}</td><td>{r.capabilities.methodPrimary}</td><td>{r.capabilities.methodReference}</td><td>{r.capabilities.assurance}<small>{r.capabilities.assurancePass} lulus dilaporkan · {r.capabilities.assuranceFail} tidak lulus dilaporkan</small></td></tr>)}</tbody></table></div>
      <p className={styles.note}>Klaim usulan dan DRAFT/PROPOSED tetap terpisah dari pengesahan. Metode memakai seluruh tahun sumber; lingkup dan hasil mengikuti tahun sumber yang dipilih. Satu metode dapat dipakai beberapa sublingkup.</p>
      {operational && <div className={styles.actions}><Link href={sistuScopeHref("capabilities", params, { lab, view: "scopes" })}>Buka klaim dan rentang →</Link><Link href={sistuScopeHref("capabilities", params, { lab, view: "methods" })}>Buka metode dan bukti →</Link></div>}
    </div>
    <div role="tabpanel" id="subscope-panel-support" aria-labelledby="subscope-tab-support" hidden={view !== "support"}>
      <div className={styles.subscopeTableWrap}><table className={styles.subscopeTable}><caption>Dukungan yang telah dipetakan</caption><thead><tr><th scope="col">Sublingkup</th><th scope="col">Alat</th><th scope="col">Personel</th><th scope="col">Dokumen</th><th scope="col">Seri lingkungan</th><th scope="col">CMC</th><th scope="col">Insitu</th><th scope="col">Tindakan mutu</th></tr></thead><tbody>{rows.map(r => <tr key={r.laboratoryId + r.code}><th scope="row">{label(r)}</th><td>{r.support.assets}<small>{r.support.assetsUnknownCondition} kondisi belum tercatat</small></td><td>{r.support.personnel}</td><td>{r.support.documents}</td><td>{r.support.environmentSeries}</td><td>{r.support.cmc}</td><td>{r.support.insitu}</td><td>{r.support.quality}</td></tr>)}</tbody></table></div>
      <p className={styles.note}>Nol berarti belum ada hubungan yang tercatat pada pilihan ini. Dukungan bersama dapat muncul di beberapa baris; subtotal tidak dijumlahkan sebagai total lab. Profil personel bukan jumlah pegawai aktif, dan CMC tidak dihitung ulang sebagai metode.</p>
      {operational && <div className={styles.actions}>{[["equipment", "Peralatan"], ["personnel", "Personel"], ["environment", "Lingkungan"], ["documents", "Dokumen"], ["quality", "Tindakan mutu"]].map(([module, title]) => <Link key={module} href={sistuScopeHref(module, params, { lab })}>{title} →</Link>)}</div>}
    </div>

  </section>;
}

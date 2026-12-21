"use client";

import { useEffect, useId, useLayoutEffect, useRef, useState, type FormEvent } from "react";
import { usePathname, useRouter, useSearchParams } from "./PortalRouting";
import { Check, Download, MoreHorizontal, Plus, Search, Upload } from "lucide-react";
import Link from "./PortalRouting";
import { apiFetch } from "../lib/portal-api";
import { useDismissibleDetails } from "../lib/use-dismissible-details";
import { sistuDownload, useSistuRequest } from "../lib/use-sistu";
import { emptyMaintenance, maintenanceAmount, maintenanceAssetChoices, maintenanceCostKinds, maintenanceEditStates, maintenanceStates, recalibrationIdentityDifferences, recalibrationLinkCoverage, recalibrationStatusLabel, type MaintenanceCandidate, type MaintenanceData, type MaintenanceRecord, type RecalibrationDetails, type RecalibrationMember } from "../lib/sistu-maintenance";
import { scheduleCost, scheduleMonths, schedulePeriod } from "../lib/recalibration-calendar";
import type { LabAsset } from "../lib/sistu";
import SistuModal from "./SistuModal";
import { YearOnly } from "./SistuRecordSummary";
import SistuInfo from "./SistuInfo";
import SistuRupiahInput from "./SistuRupiahInput";
import SistuExternalCalibration from "./SistuExternalCalibration";
import SistuExternalCalibrationHistory from "./SistuExternalCalibrationHistory";
import SistuCompleteCalibration from "./SistuCompleteCalibration";
import { completionEligibility } from "../lib/sistu-completion";
import type { WorkflowEvidence } from "../lib/sistu-calibration-workflow";
import styles from "./sistu.module.css";
import { WorkspaceRegister } from "./WorkspaceLayout";
import { SistuActiveFilters, SistuSearch } from "./SistuRegisterFilters";
import { registerPagination } from "../lib/sistu-register";
import { SistuPager, useSistuRegisterFocus } from "./SistuRegisterNavigation";
import { RequiredField, SistuFormSection, useSistuFormGuard } from "./SistuFormSection";

type List = { items: MaintenanceRecord[]; assets: LabAsset[]; notes: string[] };
type Preview = { items: MaintenanceCandidate[]; checksum: string; counts: Record<string, number>; excludedRows: number; notes: string[] };
type EditorFocus = "identity" | "stage" | "received" | "certificate";
type MaintenanceProps = { lab: string; calendarEnabled: boolean; assetLinksEnabled?: boolean; catalogAssets?: LabAsset[] };
async function mutation(path: string, body: unknown, method = "POST") {
  const response = await apiFetch(path, { method, credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify(body) });
  const result = await response.json(); if (!response.ok) throw new Error(result.error || "Perubahan belum dapat diproses."); return result;
}
function fileContent(file: File): Promise<string> { return new Promise((resolve, reject) => { const reader = new FileReader(); reader.onerror = () => reject(new Error("Berkas belum dapat dibaca.")); reader.onload = () => resolve(String(reader.result).split(",")[1]); reader.readAsDataURL(file); }); }

type Attempt = { key: string; id: string };
function requestId(attempt: { current: Attempt | null }, key: string) {
  const previous = attempt.current;
  if (previous?.key === key) return previous.id;
  const id = crypto.randomUUID();
  attempt.current = { key, id };
  return id;
}
function maintenancePeriod(data: MaintenanceData) {
  if (data.recalibration && data.dueYear && !data.dueAt && !data.recalibration.month) return <YearOnly year={data.dueYear} />;
  return data.recalibration ? schedulePeriod({ ...data, month: data.recalibration.month }) : data.period || data.year || "Belum tercatat";
}
function maintenanceStatus(data: MaintenanceData) {
  if (data.state === "REPORTED" && data.recalibration?.source?.status?.toLowerCase() === "realisasi") return "Realisasi tercatat";
  return maintenanceStates[data.state] ?? data.state;
}
function PlanIdentity({ data }: { data: MaintenanceData }) {
  if (data.recalibration?.members?.length) return null;
  const serial = data.recalibration?.serial;
  return <p className={styles.planIdentity}>{[data.manufacturer, serial ? "SN sumber " + serial : "Nomor seri sumber belum tercatat", data.specification].filter(Boolean).join(" · ")}</p>;
}

function PlanStatus({ data, compact = false }: { data: MaintenanceData; compact?: boolean }) {
  const inactive = data.state === "CANCELLED" || data.state === "ARCHIVED";
  const stage = data.externalCalibration?.stage;
  const unknown = !stage || stage === "UNKNOWN";
  return <span className={styles.planStatus} data-progress={(!inactive && !unknown) || undefined}>
    {compact && !inactive && unknown ? "Belum diketahui" : recalibrationStatusLabel(data)}
  </span>;
}

function PlanReference({ data }: { data: MaintenanceData }) {
  const { linked, total } = recalibrationLinkCoverage(data);
  const grouped = !!data.recalibration?.members?.length;
  const identity = [data.manufacturer, data.recalibration?.serial && "SN sumber " + data.recalibration.serial].filter(Boolean);
  if (grouped) return <small>Gabungan · {linked} dari {total} baris tertaut</small>;
  return <small>{identity.length > 0 && <><span>{identity.join(" · ")}</span> · </>}
    <span title={linked ? "Tertaut ke inventaris" : "Belum tertaut ke inventaris"}>{linked ? "Tertaut" : "Belum tertaut"}{!identity.length && " ke inventaris"}</span>
  </small>;
}
function recordedCost(data: MaintenanceData) {
  return data.recalibration ? scheduleCost(data.costRupiah) : maintenanceAmount(data.costRupiah);
}

export default function SistuMaintenance(props: MaintenanceProps) {
  const params = useSearchParams(), pathname = usePathname();
  // A different record starts with its read view, including browser history navigation.
  return <SistuMaintenanceBody key={[props.lab, pathname, params.get("kind"), params.get("plan") || params.get("record")].join(":")} {...props} />;
}

function SistuMaintenanceBody({ lab, calendarEnabled, assetLinksEnabled = false, catalogAssets = [] }: MaintenanceProps) {
  const params = useSearchParams(), router = useRouter(), pathname = usePathname();
  const selectedPlan = params.get("plan") || "";
  const selectedRecord = selectedPlan || params.get("record") || "";
  const [refresh, setRefresh] = useState(0), [notice, setNotice] = useState("");
  const kind = pathname === "/sistu/recalibration" || params.get("kind") === "RECALIBRATION_PLAN" || selectedPlan && params.get("kind") !== "MAINTENANCE" ? "RECALIBRATION_PLAN" : "MAINTENANCE";
  const year = params.get("year") || "0", q = params.get("q") || "";
  const [editor, setEditor] = useState<MaintenanceRecord | "new" | null>(null), [importing, setImporting] = useState(false), [exporting, setExporting] = useState(false), [exportError, setExportError] = useState("");
  const [completionFor, setCompletionFor] = useState("");
  const [editing, setEditing] = useState(false);
  const [editorFocus, setEditorFocus] = useState<EditorFocus>();
  const utilities = useDismissibleDetails();
  const detail = useSistuRequest<{ item: MaintenanceRecord; history: { revision: number; reason: string; recordedAt: string }[] }>(selectedRecord ? "/api/sistu/maintenance/" + encodeURIComponent(selectedRecord) + "?" + new URLSearchParams({ lab }) : null, refresh);
  const detailHeading = useRef<HTMLHeadingElement>(null);
  const loadedRecord = detail.data?.item.id;
  useEffect(() => {
    if (!loadedRecord || !detailHeading.current) return;
    detailHeading.current.focus({ preventScroll: true });
    window.scrollTo({ top: 0, behavior: "instant" });
  }, [loadedRecord]);
  const { data, error } = useSistuRequest<List>(lab && !selectedRecord ? "/api/sistu/maintenance?" + new URLSearchParams({ lab, kind, year, q }) : null, refresh);
  const { page } = registerPagination(params.get("p") || "1", data?.items.length || 0);
  const { anchor: registerRef, requestPageFocus } = useSistuRegisterFocus(page, Boolean(data) && !selectedRecord, JSON.stringify([lab, kind, year, q, selectedRecord]));
  function navigateRegister(patch: Record<string, string>) { const query = new URLSearchParams(params); Object.entries(patch).forEach(([key, value]) => value ? query.set(key, value) : query.delete(key)); router.replace(pathname + "?" + query, { scroll: false }); }
  function navigatePage(next: number) { navigateRegister({ p: next > 1 ? String(next) : "" }); }
  function changePage(next: number) { requestPageFocus(next); navigatePage(next); }
  const currentEditor = editor;
  const years = [...new Set((data?.items || []).map(r => r.data.year).filter(Boolean))].sort((a, b) => b - a);
  function closeEditor() {
    setEditor(null);
    setCompletionFor("");
    setEditing(false);
    setEditorFocus(undefined);
  }
  function openEditor(focus?: EditorFocus) { setEditorFocus(focus); setEditing(true); }
  function changed(message: string) { setNotice(message); closeEditor(); setImporting(false); setRefresh(n => n + 1); }
  async function download() { setExporting(true); setExportError(""); try { await sistuDownload("/api/sistu/maintenance/export?" + new URLSearchParams({ lab, kind, year, q }), "pemeliharaan-rekalibrasi-sistu.xlsx"); } catch (e) { setExportError(e instanceof Error ? e.message : "Ekspor gagal."); } finally { setExporting(false); } }
  function recordHref(id = "") {
    const next = new URLSearchParams(params); next.delete("plan"); next.delete("record");
    if (id) next.set(kind === "RECALIBRATION_PLAN" ? "plan" : "record", id);
    return pathname + (next.size ? "?" + next : "");
  }
  if (selectedRecord) {
    const differentKind = detail.data?.item && detail.data.item.kind !== kind;
    const item = differentKind ? undefined : detail.data?.item;
    const eligible = item ? completionEligibility(item) : null;
    const externalPlan = assetLinksEnabled && kind === "RECALIBRATION_PLAN";
    const canComplete = externalPlan && !!item && !item.completion && !!eligible && !eligible.issues.length;
    return <section className={styles.page} aria-label={kind === "RECALIBRATION_PLAN" ? "Rincian rencana rekalibrasi" : "Rincian pemeliharaan"}>
      <Link className={styles.back} href={recordHref()}>← Kembali ke {kind === "RECALIBRATION_PLAN" ? "daftar rekalibrasi" : "daftar pemeliharaan"}</Link>
      {notice && <p className={styles.notice} role="status">{notice}</p>}
      {detail.error && <p className={styles.error} role="alert">{detail.error}</p>}
      {differentKind && <p className={styles.error} role="alert">Rekaman pada tautan ini bukan {kind === "RECALIBRATION_PLAN" ? "rencana rekalibrasi" : "rekaman pemeliharaan"}. Kembali ke daftar untuk memilih rekaman yang sesuai.</p>}
      {!item && !detail.error && !differentKind && <p role="status">Memuat rincian…</p>}
      {item && <article className={`${styles.section} ${styles.maintenanceDetail} ${styles.recordSurface}`} data-plan={kind === "RECALIBRATION_PLAN" || undefined}>
        <header className={styles.detailHeading}>
          <div>
            <div className={styles.recordTitle}>
              <h2 ref={detailHeading} tabIndex={-1}>{item.data.name}</h2>
              {externalPlan && <PlanStatus data={item.data} />}
            </div>
            {kind === "RECALIBRATION_PLAN" && <PlanIdentity data={item.data} />}
            {!externalPlan && <p>{maintenanceStatus(item.data)}</p>}
          </div>
          <div className={styles.actions}>
            {kind === "RECALIBRATION_PLAN" && item.data.assetId && !item.data.recalibration?.members?.length &&
              <Link className={styles.quiet} href={"/sistu/equipment?" + new URLSearchParams({ lab, asset: item.data.assetId })}>Buka alat inventaris →</Link>}
            {item.completion ? <button className={styles.primary} onClick={() => setCompletionFor(item.id)}>Bukti penyelesaian</button> : <>
              {canComplete && <button className={styles.primary} onClick={() => setCompletionFor(item.id)}>Selesaikan & catat kalibrasi</button>}
              <button className={canComplete ? styles.button : styles.primary} onClick={() => openEditor()}>{kind === "RECALIBRATION_PLAN" ? "Edit rekalibrasi" : "Edit pemeliharaan"}</button>
            </>}
          </div>
        </header>
        {kind === "MAINTENANCE" && item.data.assetId && !item.data.recalibration?.members?.length && <p><Link href={"/sistu/equipment?" + new URLSearchParams({ lab, asset: item.data.assetId })}>Buka alat inventaris →</Link></p>}
        <dl className={`${styles.facts} ${styles.planSummary}`}><div><dt>{kind === "RECALIBRATION_PLAN" ? "Jadwal" : "Periode sumber"}</dt><dd>{maintenancePeriod(item.data)}</dd></div><div><dt>Penyedia</dt><dd>{item.data.provider || "Belum tercatat"}</dd></div>{assetLinksEnabled && kind === "RECALIBRATION_PLAN" && <div><dt>Total aktual kalibrasi & pengiriman</dt><dd>{scheduleCost(item.externalTotals?.actual ?? null)}</dd></div>}<div><dt>Biaya sumber</dt><dd>{recordedCost(item.data)} · {maintenanceCostKinds[item.data.costKind]}</dd></div></dl>
        {externalPlan && !item.completion && !!eligible?.issues.length && <details className={styles.completionChecklist}>
          <summary>Persiapan penyelesaian <span>{eligible.issues.length} hal perlu dilengkapi</span></summary>
          <p className={styles.note}>Lengkapi catatan berikut sebelum membuat riwayat kalibrasi aktual.</p>
          <ul>{eligible.issues.map(issue => {
            const focus: EditorFocus = issue.startsWith("Tautkan") ? "identity" : issue.startsWith("Simpan tahap") ? "stage" : issue.startsWith("Catat dan simpan") ? "received" : "certificate";
            const label = focus === "stage" ? "Catat tahap" : focus === "received" ? "Isi tanggal diterima" : "Tautkan sertifikat";
            return <li key={issue}><span>{focus === "certificate" && issue.startsWith("Simpan setidaknya") ? "Tautkan minimal satu berkas sertifikat aktif ke rencana ini, lalu simpan rekalibrasi." : issue}</span>{issue !== "Penyelesaian tersedia untuk rencana rekalibrasi aktif." && <button type="button" className={styles.quiet} onClick={() => openEditor(focus)}>{focus === "identity" ? "Tinjau alat" : label}</button>}</li>;
          })}</ul>
        </details>}
        {!!item.data.recalibration?.members?.length && <section><h3>Alat dalam rencana</h3><p className={styles.note}>{recalibrationLinkCoverage(item.data).linked} dari {recalibrationLinkCoverage(item.data).total} baris sumber ditautkan. Satu rencana gabungan tetap memiliki satu jadwal dan biaya.</p><ul className={styles.reviewList}>{item.data.recalibration.members.map((member, index) => <li key={index}><div><strong>{member.name}</strong><p>{[member.manufacturer, member.serial, member.specification].filter(Boolean).join(" · ")}</p></div>{member.assetId ? <Link href={"/sistu/equipment?" + new URLSearchParams({ lab, asset: member.assetId })}>Buka alat</Link> : <span>Belum ditautkan</span>}</li>)}</ul></section>}
        {item.data.notes && <p className={styles.note}>{item.data.notes}</p>}
        {item.data.externalCalibration && <SistuExternalCalibrationHistory inPlan={externalPlan} lab={lab} value={item.data.externalCalibration} evidence={item.workflowEvidence} />}
        <details className={styles.source}><summary>Sumber dan riwayat pencatatan</summary><p>{item.data.source || "Sumber belum tercatat"}</p>{item.data.sourceSheet && <p>{item.data.sourceSheet} · baris {item.data.sourceRow || "belum tercatat"}</p>}<ol>{detail.data?.history.map(version => <li key={version.revision}>Versi {version.revision} · {version.reason || "Alasan belum tercatat"}</li>)}</ol></details>
      </article>}
      {item && editing && <MaintenanceEditor key={item.id + ":" + item.revision} item={item} lab={lab} kind={kind} focusTarget={editorFocus} canSchedule={calendarEnabled && kind === "RECALIBRATION_PLAN"} assetLinksEnabled={assetLinksEnabled && kind === "RECALIBRATION_PLAN"} assets={catalogAssets} onClose={closeEditor} onSaved={(_id, linksChanged) => changed(linksChanged ? "Rekalibrasi dan tautan bukti tersimpan." : "Perubahan tersimpan pada rekaman ini.")} />}
      {item && completionFor === item.id && <SistuCompleteCalibration key={item.id + ":" + item.revision} item={item} assets={catalogAssets} onClose={closeEditor} onBack={() => setCompletionFor("")} onReload={() => setRefresh(value => value + 1)} onCompleted={() => { setNotice("Rencana selesai dan catatan kalibrasi aktual tersimpan."); setRefresh(value => value + 1); }} />}
    </section>;
  }
  return <section className={styles.page} aria-label="Pemeliharaan dan rencana rekalibrasi">
    <WorkspaceRegister hideTitle inlineTools={kind === "RECALIBRATION_PLAN"} title={kind === "MAINTENANCE" ? "Rekaman pemeliharaan" : "Rencana rekalibrasi"} count={data?.items.length}
      description="Jadwal, status, dan biaya sebagaimana tercantum pada sumber laboratorium."
      actions={<>
        <details ref={utilities} className={styles.registerUtilities}>
          <summary><MoreHorizontal size={17} aria-hidden="true" />Ekspor & impor</summary>
          <div className={styles.registerUtilityMenu}>
            <button className={styles.button} disabled={exporting} onClick={event => { event.currentTarget.closest("details")?.removeAttribute("open"); void download(); }}><Download size={15} aria-hidden="true" />{exporting ? "Menyiapkan…" : "Unduh Excel"}</button>
            <button className={styles.button} onClick={event => { event.currentTarget.closest("details")?.removeAttribute("open"); setImporting(true); }}><Upload size={15} aria-hidden="true" />Impor sumber</button>
          </div>
        </details>
        <button className={styles.primary} onClick={() => setEditor("new")}><Plus size={15} aria-hidden="true" />{kind === "RECALIBRATION_PLAN" ? "Buat rencana" : "Tambah pemeliharaan"}</button>
      </>}
      filters={<form className={kind === "RECALIBRATION_PLAN" ? `${styles.registerFilters} ${styles.compactRegisterFilters}` : styles.registerFilters} onSubmit={event => { event.preventDefault(); navigateRegister({ q: String(new FormData(event.currentTarget).get("q") || "").trim(), p: "" }); }}>
        <SistuSearch label="Cari rekaman"><input key={q} name="q" type="search" defaultValue={q} maxLength={200} placeholder="Nama, sumber, atau catatan" /></SistuSearch>
        <label>Tahun sumber<select value={year} onChange={event => navigateRegister({ year: event.target.value === "0" ? "" : event.target.value, p: "" })}><option value="0">Semua tahun</option>{[...new Set([...years, ...(year === "0" ? [] : [Number(year)])])].map(value => <option key={value} value={value}>{value}</option>)}</select></label>
        <SistuActiveFilters values={[q && `Pencarian: ${q}`, year !== "0" && `Tahun: ${year}`]} onReset={() => navigateRegister({ q: "", year: "", p: "" })} />
      </form>}>
    {notice && <p className={styles.notice} role="status">{notice}</p>}{(error || exportError) && <p className={styles.error} role="alert">{error || exportError}</p>}
    {!data && !error && <p role="status">Memuat register…</p>}
    {data && <div ref={registerRef} className={styles.registerAnchor}>
      <SistuPager page={page} total={data.items.length} position="top" label="Halaman pemeliharaan dan rekalibrasi" onChange={changePage} />
      {data.items.length ? <table data-plan={kind === "RECALIBRATION_PLAN" || undefined} className={`${styles.table} ${styles.maintenanceRegister}`}>
        <thead><tr><th scope="col">{kind === "MAINTENANCE" ? "Pemeliharaan" : "Standar / rencana rekalibrasi"}</th><th scope="col">{kind === "RECALIBRATION_PLAN" ? "Periode jadwal" : "Periode sumber"}</th><th scope="col">Status</th><th scope="col">{assetLinksEnabled && kind === "RECALIBRATION_PLAN" ? "Biaya aktual & sumber" : "Biaya tercatat"}</th><th scope="col">Aksi</th></tr></thead>
        <tbody>{data.items.slice((page - 1) * 20, page * 20).map(item => <tr key={item.id}>
          <td>
            <strong>{item.data.name}</strong>
            {assetLinksEnabled && kind === "RECALIBRATION_PLAN" ? <PlanReference data={item.data} /> :
              item.data.recalibration?.members?.length ? <small>{item.data.recalibration.members.length} baris alat</small> :
                <small>{[item.data.manufacturer, item.data.recalibration?.serial && "SN sumber " + item.data.recalibration.serial].filter(Boolean).join(" · ")}</small>}
          </td>
          <td data-label={kind === "RECALIBRATION_PLAN" ? "Periode jadwal" : "Periode sumber"}>{maintenancePeriod(item.data)}</td>
          <td data-label="Status">{assetLinksEnabled && kind === "RECALIBRATION_PLAN" ? <PlanStatus data={item.data} compact /> : maintenanceStatus(item.data)}</td>
          <td data-label="Biaya">{assetLinksEnabled && kind === "RECALIBRATION_PLAN" ? <div className={styles.planCosts}>
            <div><small title="Total aktual kalibrasi dan pengiriman">Aktual</small><span>{scheduleCost(item.externalTotals?.actual ?? null)}</span></div>
            <div><small>{item.data.costKind === "UNKNOWN" ? "Sumber · jenis belum dipastikan" : maintenanceCostKinds[item.data.costKind] + " sumber"}</small><span>{recordedCost(item.data)}</span></div>
          </div> : <>{recordedCost(item.data)}<small>{maintenanceCostKinds[item.data.costKind]}</small></>}</td>
          <td><Link className={styles.button} href={recordHref(item.id)}>Rincian</Link></td>
        </tr>)}</tbody>
      </table> : <p className={styles.empty}>Belum ada rekaman pada pilihan ini. Sumber tersimpan dapat diperiksa lewat Impor dan review.</p>}
      <SistuPager page={page} total={data.items.length} label="Halaman pemeliharaan dan rekalibrasi" onChange={changePage} />
      {data.notes.length > 0 && <footer>{data.notes.map(note => <p className={styles.note} key={note}>{note}</p>)}</footer>}
    </div>}
    </WorkspaceRegister>
    {currentEditor && (currentEditor !== "new" && assetLinksEnabled && (currentEditor.completion || completionFor === currentEditor.id) ? <SistuCompleteCalibration key={currentEditor.id + ":" + currentEditor.revision} item={currentEditor} assets={data?.assets || []} onClose={closeEditor} onBack={() => setCompletionFor("")} onReload={() => { setEditor(null); setCompletionFor(""); setRefresh(value => value + 1); }} onCompleted={completion => {
      setEditor({ ...currentEditor, completion }); setNotice("Rencana selesai dan catatan kalibrasi aktual tersimpan."); setRefresh(value => value + 1);
    }} /> : <MaintenanceEditor key={currentEditor === "new" ? "new" : currentEditor.id + ":" + currentEditor.revision} item={currentEditor === "new" ? null : currentEditor} lab={lab} kind={kind} canSchedule={calendarEnabled && kind === "RECALIBRATION_PLAN"} assetLinksEnabled={assetLinksEnabled && kind === "RECALIBRATION_PLAN"} assets={data?.assets || []} onClose={closeEditor} onSaved={id => { changed("Rekaman tersimpan."); router.push(recordHref(id), { scroll: false }); }} />)}
    {importing && <MaintenanceImport lab={lab} kind={kind} canSchedule={calendarEnabled && kind === "RECALIBRATION_PLAN"} onClose={() => setImporting(false)} onSaved={changed} />}
  </section>;
}
type Precision = "none" | "year" | "month" | "date";
function MaintenanceEditor({ item, lab, kind, focusTarget, canSchedule, assetLinksEnabled, assets, onClose, onSaved }: { item: MaintenanceRecord | null; lab: string; kind: string; focusTarget?: EditorFocus; canSchedule: boolean; assetLinksEnabled: boolean; assets: LabAsset[]; onClose: () => void; onSaved: (id: string, linksChanged?: boolean) => void }) {
  const [data, setData] = useState<MaintenanceData>(() => item?.data ?? { ...emptyMaintenance(), ...(canSchedule ? { recalibration: {} } : {}) });
  const [reason, setReason] = useState(""), [busy, setBusy] = useState(false), [proofBusy, setProofBusy] = useState(false), [error, setError] = useState("");
  const [originalData] = useState(() => JSON.stringify(data));
  const [originalProofs] = useState(() => JSON.stringify(data.externalCalibration?.proofs || []));
  const proofsChanged = JSON.stringify(data.externalCalibration?.proofs || []) !== originalProofs;
  const { markChanged, requestClose } = useSistuFormGuard(onClose, JSON.stringify(data) !== originalData || !!reason);
  const [precision, setPrecision] = useState<Precision>(() => data.dueAt ? "date" : data.recalibration?.month ? "month" : data.dueYear ? "year" : "none");
  const [assetLinkOpen, setAssetLinkOpen] = useState(() => !assets.some(asset => asset.id === item?.data.assetId));
  const nameHint = useId();
  const attempt = useRef<Attempt>(null), manualKey = useRef("");
  const memberHeading = useRef<HTMLHeadingElement>(null);
  const fields = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!focusTarget) return;
    const frame = requestAnimationFrame(() => {
      const selector = focusTarget === "identity" ? "[data-maintenance-asset-picker] input" : focusTarget === "stage" ? "[data-process-stage]" : focusTarget === "received" ? '[data-process-date="receivedLab"]' : "[data-process-proofs] summary";
      const target = fields.current?.querySelector<HTMLElement>(selector);
      if (!target) return;
      let ancestor = target.parentElement;
      while (ancestor && ancestor !== fields.current) { if (ancestor instanceof HTMLDetailsElement) ancestor.open = true; ancestor = ancestor.parentElement; }
      target.focus({ preventScroll: true }); target.scrollIntoView({ block: "center" });
    });
    return () => cancelAnimationFrame(frame);
  }, [focusTarget]);
  const calendar = data.recalibration;
  const linkedAsset = assets.find(asset => asset.id === data.assetId);
  const identityDifferences = linkedAsset ? recalibrationIdentityDifferences({ name: data.name, manufacturer: data.manufacturer, serial: calendar?.serial }, linkedAsset) : [];
  const externalPlan = assetLinksEnabled && kind === "RECALIBRATION_PLAN";
  const saveLabel = externalPlan ? item ? "Simpan rekalibrasi" : "Simpan rencana" : "Simpan versi";
  const history = useSistuRequest<{ history: { revision: number; reason: string; data: MaintenanceData; recordedAt: string; workflowEvidence?: WorkflowEvidence[] }[] }>(item ? "/api/sistu/maintenance/" + item.id : null);
  function field<K extends keyof MaintenanceData>(key: K, value: MaintenanceData[K]) { setData(d => ({ ...d, [key]: value })); }
  function calendarField<K extends keyof RecalibrationDetails>(key: K, value: RecalibrationDetails[K]) {
    setData(d => ({ ...d, recalibration: { ...d.recalibration, [key]: value } }));
  }
  function choosePrecision(value: Precision) {
    setPrecision(value);
    setData(d => ({
      ...d,
      dueAt: value === "date" ? d.dueAt : "",
      dueYear: value === "year" || value === "month" ? d.dueYear || (d.dueAt ? Number(d.dueAt.slice(0, 4)) : 0) : 0,
      recalibration: { ...d.recalibration, month: value === "month" ? d.recalibration?.month || (d.dueAt ? Number(d.dueAt.slice(5, 7)) : undefined) : undefined },
    }));
  }
  async function save(event: FormEvent) {
    event.preventDefault();
    if (busy || proofBusy) return;
    setBusy(true);
    setError("");
    try {
      if (!item && !manualKey.current) manualKey.current = "manual:" + crypto.randomUUID();
      const body = { laboratoryId: lab, revision: item?.revision || 0, kind: item?.kind || kind, sourceKey: item?.sourceKey || manualKey.current, reason, data };
      const saved = await mutation("/api/sistu/maintenance" + (item ? "/" + item.id : ""), { ...body, requestId: requestId(attempt, JSON.stringify(body)) }, item ? "PUT" : "POST");
      onSaved(saved.id, proofsChanged);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Penyimpanan gagal.");
    } finally {
      setBusy(false);
    }
  }
  const assetField = <label>Alat terkait, bila diketahui<select value={data.assetId} onChange={e => field("assetId", e.target.value)}>
    <option value="">Belum dihubungkan ke satu alat</option>{assets.map(a => <option key={a.id} value={a.id}>{a.name} · {a.serial || a.assetCode}</option>)}
  </select></label>;
  const sourcePeriodFields = <>
    <label>Tahun sumber<input type="number" min={1900} max={2200} value={data.year || ""} onChange={e => field("year", Number(e.target.value))} /></label>
    <label>Periode menurut sumber<input value={data.period} maxLength={2000} onChange={e => field("period", e.target.value)} /></label>
  </>;
  const sourceStateAndCost = <>
    <label>Status<select value={data.state} onChange={event => field("state", event.target.value)}>{!maintenanceEditStates[data.state] && <option value={data.state}>{maintenanceStatus(data)} · sumber lama</option>}{Object.entries(maintenanceEditStates).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
    <label>{calendar ? "Tanggal realisasi pada sumber, jika diketahui" : "Tanggal pelaksanaan, jika pasti"}<input type="date" value={data.at} onChange={event => field("at", event.target.value)} /></label>
    <label>{externalPlan ? "Jenis biaya pada sumber lama" : "Jenis biaya"}<select value={data.costKind} onChange={event => field("costKind", event.target.value)}>{Object.entries(maintenanceCostKinds).map(([key, value]) => <option key={key} value={key}>{value}</option>)}</select></label>
    <label>Biaya rupiah · kosong bila belum diketahui<SistuRupiahInput aria-label="Biaya rupiah · kosong bila belum diketahui" value={data.costRupiah} onChange={value => field("costRupiah", value)} /></label>
  </>;
  const title = item ? kind === "RECALIBRATION_PLAN" ? "Edit rekalibrasi" : "Edit pemeliharaan" : kind === "RECALIBRATION_PLAN" ? "Buat rencana rekalibrasi" : "Tambah pemeliharaan";
  return <SistuModal title={title} busy={busy || proofBusy} onClose={requestClose}><form className={`${styles.form} ${styles.maintenanceForm}`} data-editor-intent={externalPlan ? "recalibration" : "maintenance"} onSubmit={save} onChangeCapture={markChanged} onInvalidCapture={event => {
    let ancestor = (event.target as HTMLElement).parentElement;
    while (ancestor) { if (ancestor instanceof HTMLDetailsElement) ancestor.open = true; ancestor = ancestor.parentElement; }
  }}><div ref={fields} className={styles.maintenanceFields} data-maintenance-scroll>
    {assetLinksEnabled && !!calendar?.members?.length && <div className={styles.memberLinkSummary}>
      <div><strong>{data.name}</strong><p className={styles.note}>{calendar.members.length} anggota jadwal gabungan · {recalibrationLinkCoverage(data).linked} dari {recalibrationLinkCoverage(data).total} baris sumber ditautkan ke inventaris.</p></div>
      <button type="button" className={styles.quiet} onClick={() => { memberHeading.current?.focus({ preventScroll: true }); memberHeading.current?.scrollIntoView({ block: "start" }); }}>Tinjau tautan anggota →</button>
    </div>}
    {item && calendar && !calendar.members?.length && !!identityDifferences.length && <p className={styles.identityWarning}>
      <strong>Identitas sumber dan inventaris berbeda.</strong> Periksa {new Intl.ListFormat("id-ID").format(identityDifferences.map(field => field.toLocaleLowerCase("id-ID")))} sebelum mengganti tautan. Data sumber tetap tersimpan.
    </p>}
    <SistuFormSection title={kind === "RECALIBRATION_PLAN" ? "Alat dan jadwal" : "Catatan pemeliharaan"} description={!item ? "Mulai dari alat yang direncanakan dan waktu yang diketahui." : undefined}><div className={styles.formGrid}>
    <label><span>{calendar || assetLinksEnabled ? "Nama alat / standar" : "Nama pemeliharaan / standar"}<RequiredField /></span><input required aria-label={calendar || assetLinksEnabled ? "Nama alat / standar" : "Nama pemeliharaan / standar"} aria-describedby={assetLinksEnabled ? nameHint : undefined} maxLength={500} value={data.name} onChange={e => field("name", e.target.value)} />{assetLinksEnabled && <small id={nameHint}>{calendar?.serial ? "SN sumber " + calendar.serial : "Sesuai nama pada jadwal sumber."}</small>}</label>
    {!calendar && <>{!assetLinksEnabled && assetField}{sourcePeriodFields}</>}
    {canSchedule && !item?.data.recalibration && !!item && <label className={styles.orderOption}><input type="checkbox" checked={!!calendar} onChange={e => field("recalibration", e.target.checked ? {} : undefined)} /><span>Tampilkan di Jadwal Rekalibrasi MRB</span></label>}
    {calendar ? <>
      <label>Jadwal yang diketahui<select value={precision} onChange={e => choosePrecision(e.target.value as Precision)}>
        <option value="none">Periode belum tercatat</option><option value="year">Tahun</option><option value="month">Bulan dan tahun</option><option value="date">Tanggal lengkap</option>
      </select></label>
      {precision === "date" && <label>Tanggal rencana<input required type="date" min="1900-01-01" max="2200-12-31" value={data.dueAt} onChange={e => field("dueAt", e.target.value)} /></label>}
      {(precision === "year" || precision === "month") && <label>Tahun rencana<input required type="number" min={1900} max={2200} value={data.dueYear || ""} onChange={e => field("dueYear", Number(e.target.value))} /></label>}
      {precision === "month" && <label>Bulan rencana<select required value={calendar.month || ""} onChange={e => calendarField("month", Number(e.target.value))}>
        <option value="">Pilih bulan</option>{scheduleMonths.map((month, i) => <option key={month} value={i + 1}>{month}</option>)}
      </select></label>}
    </> : <><label>Jatuh tempo tanggal pasti<input type="date" value={data.dueAt} disabled={!!data.dueYear} onChange={e => field("dueAt", e.target.value)} /></label><label>Atau hanya tahun jatuh tempo<input type="number" min={1900} max={2200} value={data.dueYear || ""} disabled={!!data.dueAt} onChange={e => field("dueYear", Number(e.target.value))} /></label></>}
    {!externalPlan && sourceStateAndCost}
    <label>Penyedia / NMI<input value={data.provider} maxLength={2000} onChange={e => field("provider", e.target.value)} /></label>
    <label className={kind === "RECALIBRATION_PLAN" ? styles.spanAll : undefined}><span>{kind === "RECALIBRATION_PLAN" ? "Dokumen acuan jadwal" : "Sumber / bukti"}<RequiredField /></span><input required aria-label={kind === "RECALIBRATION_PLAN" ? "Dokumen acuan jadwal" : "Sumber / bukti"} value={data.source} maxLength={2000} onChange={e => field("source", e.target.value)} />{(!item || !data.source) && <small>{kind === "RECALIBRATION_PLAN" ? "Misalnya Jadwal Rekalibrasi 2027.xlsx, lembar Massa." : "Nama dokumen atau catatan yang menjadi acuan."}</small>}</label>
    <label className={styles.spanAll}><span>Catatan{(data.state === "CANCELLED" || data.state === "ARCHIVED") && <RequiredField />}</span><textarea rows={2} required={data.state === "CANCELLED" || data.state === "ARCHIVED"} maxLength={6000} value={data.notes} onChange={e => field("notes", e.target.value)} />{(data.state === "CANCELLED" || data.state === "ARCHIVED") && <small>Jelaskan alasan pembatalan atau pengarsipan.</small>}</label></div></SistuFormSection>
    {assetLinksEnabled && !calendar?.members?.length && <section className={styles.linkedPlanAsset} aria-label="Alat inventaris terkait">
      <details className={styles.workSection} data-asset-link-editor open={assetLinkOpen} onToggle={event => setAssetLinkOpen(event.currentTarget.open)}>
        <summary>{linkedAsset ? "Ubah tautan inventaris" : "Pilih alat inventaris"}</summary>
        <MaintenanceAssetPicker label="Alat inventaris untuk jadwal" assets={assets} value={data.assetId} source={{ name: data.name, specification: data.specification, manufacturer: data.manufacturer, serial: calendar?.serial }} onChange={value => field("assetId", value)} />
      </details>
    </section>}
    {externalPlan && <SistuExternalCalibration lab={lab} value={data.externalCalibration} evidence={item?.workflowEvidence} disabled={busy} openCertificate={focusTarget === "certificate"} saveLabel={saveLabel} onChange={value => field("externalCalibration", value)} onBusy={setProofBusy} />}
    {externalPlan && <details className={styles.recalibrationEvidence} data-historical-plan-fields><summary>Catatan pada sumber lama</summary><dl className={styles.facts}><div><dt>Status sumber</dt><dd>{maintenanceStatus(data)}</dd></div><div><dt>Biaya sumber</dt><dd>{recordedCost(data)} · {maintenanceCostKinds[data.costKind]}</dd></div><div><dt>Tanggal realisasi pada sumber</dt><dd>{data.at || "Belum tercatat"}</dd></div></dl><p className={styles.note}>Nilai sumber tetap disimpan. Perbarui tahap dan rincian biaya proses pada bagian di atas.</p></details>}
    {calendar && <p className={styles.note}>Jadwal yang disimpan tampil di kalender Direktur MRB.</p>}
    {calendar && <details className={styles.recalibrationEvidence}><summary>{calendar.members?.length ? "Periode menurut sumber" : "Identitas alat dan periode sumber"}</summary>
      <div className={styles.formGrid}>
        {!calendar.members?.length && <>
          {!assetLinksEnabled && assetField}
          <label>Spesifikasi<input value={data.specification} maxLength={2000} onChange={e => field("specification", e.target.value)} /></label>
          <label>Merek<input value={data.manufacturer} maxLength={2000} onChange={e => field("manufacturer", e.target.value)} /></label>
          <label>Nomor seri<input value={calendar.serial || ""} maxLength={2000} onChange={e => calendarField("serial", e.target.value)} /></label>
          <label>Interval kalibrasi (tahun)<input type="number" min={1} max={100} value={calendar.intervalYears || ""} onChange={e => calendarField("intervalYears", Number(e.target.value))} /></label>
        </>}
        {sourcePeriodFields}
      </div>
    </details>}
    {!!calendar?.members?.length && (assetLinksEnabled ? <section className={styles.section} aria-label="Tautan anggota jadwal gabungan">
      <h3 ref={memberHeading} tabIndex={-1}>Anggota jadwal gabungan ({calendar.members.length})</h3>
      <p className={styles.note}>Pilih alat inventaris untuk setiap baris sumber. Jadwal dan biaya tetap satu rekaman untuk kelompok ini.</p>
      {calendar.members.map((member, i) => <CalendarMemberFields key={i} member={member} index={i} assets={assets} assetLinksEnabled onChange={next => calendarField("members", calendar.members?.map((entry, j) => j === i ? next : entry))} />)}
    </section> : <details className={styles.recalibrationEvidence}><summary>Anggota jadwal gabungan ({calendar.members.length})</summary>
      {calendar.members.map((member, i) => <CalendarMemberFields key={i} member={member} index={i} onChange={next => calendarField("members", calendar.members?.map((entry, j) => j === i ? next : entry))} />)}
    </details>)}
    {calendar?.source && <details className={styles.recalibrationEvidence}><summary>Sel sumber Excel</summary>
      <p>{calendar.source.workbook} · {data.sourceSheet}!{calendar.source.range || calendar.source.cell}</p>
      <p>{calendar.source.status || "Status belum ditandai"} · {calendar.source.value || "Nominal belum tercatat"}</p>
      {calendar.source.formula && <p>Rumus sumber <code>{calendar.source.formula}</code></p>}
      {calendar.source.note && <p>{calendar.source.note}</p>}
      <small>SHA256 {data.sourceChecksum}</small>
    </details>}
    {!calendar && (data.manufacturer || data.specification || data.currencyText || data.foreignFeeText) && <p className={styles.note}>{data.manufacturer} · {data.specification} · Mata uang sumber: {data.currencyText || "belum diketahui"} · Fee sumber: {data.foreignFeeText || "belum tersedia"}</p>}
    {externalPlan && <label className={styles.orderOption}><input type="checkbox" checked={data.state === "CANCELLED"} disabled={busy || data.state === "ARCHIVED"} onChange={event => field("state", event.target.checked ? "CANCELLED" : item?.data.state === "CANCELLED" ? "PLANNED" : item?.data.state || "PLANNED")} /><span>Rencana dibatalkan<small>Isi alasan pembatalan pada Catatan. Tahap dan riwayat proses tetap tersimpan.</small></span></label>}
    <SistuFormSection title="Sebelum menyimpan"><div className={styles.formGrid}><label className={styles.spanAll}><span>{item ? "Alasan perubahan" : "Alasan pencatatan"}<RequiredField /></span><input required aria-label={item ? "Alasan perubahan" : "Alasan pencatatan"} value={reason} maxLength={2000} placeholder={item ? "Contoh: Memperbarui jadwal dan tahap kalibrasi." : "Contoh: Jadwal dari dokumen lab."} onChange={event => setReason(event.target.value)} /></label></div></SistuFormSection>
    {history.data && <SistuInfo label="Riwayat versi"><div className={externalPlan ? styles.recalibrationHistory : undefined} data-recalibration-history={externalPlan || undefined}>{history.data.history.map(h => <article className={styles.record} key={h.revision} data-history-revision={h.revision} data-history-stage={h.data.externalCalibration?.stage || "UNKNOWN"}>
      <strong>Versi {h.revision} · {externalPlan ? recalibrationStatusLabel(h.data) : maintenanceStatus(h.data)}</strong><p>{h.reason}</p>
      {externalPlan && <SistuExternalCalibrationHistory lab={lab} value={h.data.externalCalibration} evidence={h.workflowEvidence} />}
      <p>{maintenancePeriod(h.data)} · {externalPlan && "Sumber lama: " + maintenanceStatus(h.data) + " · "}{recordedCost(h.data)} · {maintenanceCostKinds[h.data.costKind]}</p><p className={styles.note}>{h.data.source}</p>
    </article>)}</div></SistuInfo>}
  </div><div className={styles.maintenanceFooter} data-maintenance-footer>
    <div className={styles.maintenanceReason}>{proofsChanged && <p className={styles.pendingProof} role="status">Perubahan tautan bukti belum disimpan.</p>}{error && <p role="alert" className={styles.error}>{error}</p>}</div>
    <div className={`${styles.actions} ${styles.maintenanceSave}`}><button type="button" className={styles.button} disabled={busy || proofBusy} onClick={requestClose}>Batal</button><button className={styles.primary} disabled={busy || proofBusy}>{busy ? "Menyimpan…" : saveLabel}</button></div>
  </div></form></SistuModal>;
}
function MaintenanceAssetPicker({ label, assets, value, source, onChange }: { label: string; assets: LabAsset[]; value: string; source: Pick<RecalibrationMember, "name" | "specification" | "manufacturer" | "serial">; onChange: (id: string) => void }) {
  const [query, setQuery] = useState("");
  const [choosing, setChoosing] = useState(!value);
  const searchInput = useRef<HTMLInputElement>(null), firstResult = useRef<HTMLButtonElement>(null), selectedCard = useRef<HTMLDivElement>(null);
  const selected = assets.find(asset => asset.id === value);
  const choices = maintenanceAssetChoices(assets, query), shown = choices.slice(0, 8);
  const differences = selected ? recalibrationIdentityDifferences(source, selected) : [];
  const hasSourceIdentity = !!(source.name || source.serial || source.manufacturer || source.specification);
  const facts = (entries: [string, string | undefined][]) => <dl className={styles.facts}>{entries.map(([key, text]) => <div key={key}><dt>{key}</dt><dd>{text || "Belum tercatat"}</dd></div>)}</dl>;
  // Move focus when React commits the new control. A later animation frame
  // may otherwise take focus back from the next field the user has entered.
  const focusAfterChange = useRef<"selection" | "search" | null>(null);
  useLayoutEffect(() => {
    const target = focusAfterChange.current;
    focusAfterChange.current = null;
    if (target === "selection") selectedCard.current?.focus({ preventScroll: true });
    if (target === "search") searchInput.current?.focus();
  }, [choosing, value]);
  function choose(id: string) {
    focusAfterChange.current = "selection";
    onChange(id);
    setChoosing(false);
    setQuery("");
  }
  function revealSearch() {
    requestAnimationFrame(() => {
      if (document.activeElement !== searchInput.current) return;
      const search = searchInput.current?.closest<HTMLElement>("[data-asset-search]"), body = search?.closest<HTMLElement>("[data-maintenance-scroll]");
      if (search && body) body.scrollTop += search.getBoundingClientRect().top - body.getBoundingClientRect().top - 12;
    });
  }
  function change() {
    if (choosing) searchInput.current?.focus();
    else {
      focusAfterChange.current = "search";
      setChoosing(true);
    }
  }
  function unlink() {
    focusAfterChange.current = "search";
    onChange("");
    setChoosing(true);
    setQuery("");
  }
  return <div className={styles.documentPicker} data-maintenance-asset-picker>
    {hasSourceIdentity && <div className={styles.assetLinkIdentity} data-source-identity>
      <span>Sumber jadwal</span><strong>{source.name || "Nama belum tercatat"}</strong>
      <span>{source.serial ? "SN " + source.serial : "Nomor seri belum tercatat"}{source.specification && " · " + source.specification}</span>
    </div>}
    {value && <div ref={selectedCard} tabIndex={-1} className={styles.assetSelection} data-selected-identity>
      <Check size={18} aria-hidden="true" /><div><small>Inventaris terpilih</small><strong>{selected?.name || "Alat pada tautan tersimpan belum tersedia"}</strong><span>{selected ? [selected.serial && "SN " + selected.serial, selected.location, selected.model].filter(Boolean).join(" · ") || "Nomor seri dan lokasi belum tercatat" : "Tautan tetap disimpan sampai Anda memilih alat lain atau melepasnya."}</span></div>
      <button type="button" className={styles.quiet} onClick={change}>Ganti alat</button>
    </div>}
    {choosing && <div className={styles.assetSearch} data-asset-search>
      <label>Cari alat inventaris<span><Search size={17} aria-hidden="true" /><input ref={searchInput} type="search" aria-label={"Cari " + label.toLocaleLowerCase("id-ID")} value={query} maxLength={200} placeholder="Nama, nomor seri, atau ruang" onFocus={revealSearch} onChange={event => { setQuery(event.target.value); revealSearch(); }} onKeyDown={event => { if (event.key === "ArrowDown" || event.key === "Enter") { event.preventDefault(); firstResult.current?.focus(); } }} /></span></label>
      <p className={styles.assetSearchCount} role="status">{choices.length ? `${choices.length} alat ditemukan${choices.length > shown.length ? " · ketik lebih lengkap untuk mempersempit hasil" : ""}` : "Alat tidak ditemukan. Coba nama, nomor seri, atau ruang lain."}</p>
      {!!shown.length && <ul className={styles.assetResults} aria-label={label}>{shown.map((asset, index) => <li key={asset.id}><button type="button" ref={index === 0 ? firstResult : undefined} className={styles.assetResult} data-asset-id={asset.id} aria-pressed={asset.id === value} onClick={() => choose(asset.id)}><span><strong>{asset.name}</strong><small>{[asset.serial ? "SN " + asset.serial : "Nomor seri belum tercatat", asset.location, asset.manufacturer, asset.model].filter(Boolean).join(" · ")}</small></span>{asset.id === value ? <Check size={17} aria-hidden="true" /> : <span className={styles.assetChoose}>Pilih</span>}</button></li>)}</ul>}
      {value && <button type="button" className={styles.quiet} onClick={() => setChoosing(false)}>Pertahankan alat terpilih</button>}
    </div>}
    {!value && <p className={styles.note}>Belum ditautkan ke inventaris. Anda dapat menyimpan rencana dan menautkan alat setelah identitasnya dipastikan.</p>}
    {value && <button type="button" className={styles.quiet} onClick={unlink}>Lepas tautan inventaris</button>}
    {selected?.state === "ARCHIVED" && <p className={styles.note}>Alat terpilih diarsipkan. Tautan tersimpan tetap ditampilkan sebagai bukti.</p>}
    {differences.length > 0 && <p className={styles.note} role="status">Tulisan identitas berbeda pada {differences.join(", ")}. Cocokkan bukti sebelum menyimpan tautan; teks sumber tidak diganti.</p>}
    {(hasSourceIdentity || selected) && <details className={styles.workSection} data-identity-comparison>
      <summary>Bandingkan identitas</summary>
      {selected && <><h4>Identitas alat inventaris</h4>{facts([["Nama inventaris", selected.name], ["Kode alat", selected.assetCode], ["Pabrikan inventaris", selected.manufacturer], ["Model inventaris", selected.model], ["Nomor seri inventaris", selected.serial], ["Lokasi inventaris", selected.location], ["Rentang inventaris", [selected.range, selected.unit].filter(Boolean).join(" ")]])}</>}
      <h4>Identitas pada sumber jadwal</h4>
      {facts([["Nama sumber", source.name], ["Spesifikasi sumber", source.specification], ["Merek sumber", source.manufacturer], ["Nomor seri sumber", source.serial]])}
      <p className={styles.note}>Tautan menggunakan inventaris yang sudah ada. Teks sumber tetap disimpan.</p>
    </details>}
  </div>;
}

function CalendarMemberFields({ member, index, onChange, assets = [], assetLinksEnabled = false }: { member: RecalibrationMember; index: number; onChange: (value: RecalibrationMember) => void; assets?: LabAsset[]; assetLinksEnabled?: boolean }) {
  const sourceFields = <>
    <label>{assetLinksEnabled ? "Nama pada sumber anggota" : "Nama"}<input required maxLength={500} value={member.name} onChange={e => onChange({ ...member, name: e.target.value })} /></label>
    <label>Spesifikasi<input maxLength={2000} value={member.specification || ""} onChange={e => onChange({ ...member, specification: e.target.value })} /></label>
    <label>Merek<input maxLength={2000} value={member.manufacturer || ""} onChange={e => onChange({ ...member, manufacturer: e.target.value })} /></label>
    <label>Nomor seri<input maxLength={2000} value={member.serial || ""} onChange={e => onChange({ ...member, serial: e.target.value })} /></label>
    <label>Interval (tahun)<input type="number" min={1} max={100} value={member.intervalYears || ""} onChange={e => onChange({ ...member, intervalYears: Number(e.target.value) })} /></label>
    <label>NMI / penyedia<input maxLength={2000} value={member.provider || ""} onChange={e => onChange({ ...member, provider: e.target.value })} /></label>
  </>;
  return <fieldset className={assetLinksEnabled ? `${styles.fields} ${styles.formGrid} ${styles.workFieldset} ${styles.record}` : styles.formGrid} onInvalidCapture={event => (event.target as HTMLElement).closest("details")?.setAttribute("open", "")}>
    <legend>Alat {index + 1}</legend>
    {assetLinksEnabled && <div className={styles.spanAll}><MaintenanceAssetPicker label={"Alat inventaris untuk anggota " + (index + 1)} assets={assets} value={member.assetId || ""} source={member} onChange={assetId => onChange({ ...member, assetId })} /></div>}
    {assetLinksEnabled ? <details className={`${styles.spanAll} ${styles.workSection}`}><summary>Data sumber anggota</summary><div className={styles.formGrid}>{sourceFields}</div></details> : sourceFields}
  </fieldset>;
}
function MaintenanceImport({ lab, kind, canSchedule, onClose, onSaved }: { lab: string; kind: string; canSchedule: boolean; onClose: () => void; onSaved: (message: string) => void }) {
  const [file, setFile] = useState<File | null>(null), [stored, setStored] = useState(!canSchedule), [preview, setPreview] = useState<Preview | null>(null);
  const [content, setContent] = useState(""), [selected, setSelected] = useState<string[]>([]), [reviewed, setReviewed] = useState(false);
  const [busy, setBusy] = useState(false), [error, setError] = useState("");
  const attempt = useRef<Attempt>(null);
  const statuses: Record<string, string> = { NEW: "Baru", CHANGED: "Berubah", SAME: "Sudah tercatat", CONFLICT: "Perlu rekonsiliasi", INVALID: "Isian perlu diperiksa" };
  async function inspect() {
    setBusy(true);
    setError("");
    setPreview(null);
    try {
      if (!stored && (!file || file.size > 8 * 1024 * 1024)) throw new Error("Pilih XLSX sampai 8 MiB.");
      const bytes = stored ? "" : await fileContent(file!);
      const result: Preview = await mutation("/api/sistu/maintenance/import/preview", { laboratoryId: lab, kind, fileName: file?.name || "", content: bytes, useStored: stored });
      setContent(bytes);
      setPreview(result);
      setSelected([]);
      setReviewed(false);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Pratinjau gagal.");
    } finally {
      setBusy(false);
    }
  }
  async function apply() {
    if (!preview || busy) return;
    setBusy(true);
    setError("");
    try {
      const choices = preview.items.filter(c => selected.includes(c.sourceKey)).map(c => ({ sourceKey: c.sourceKey, revision: c.revision }));
      const body = { laboratoryId: lab, kind, fileName: file?.name || "", useStored: stored, reviewed, expectedChecksum: preview.checksum, choices };
      const result = await mutation("/api/sistu/maintenance/import/apply", { ...body, content, requestId: requestId(attempt, JSON.stringify(body)) });
      onSaved(`${result.applied} perubahan diterapkan. ${result.unchanged} baris sudah tercatat.`);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Impor gagal.");
    } finally {
      setBusy(false);
    }
  }
  return <SistuModal title="Impor sumber dan tinjau perubahan" busy={busy} onClose={onClose}><div className={styles.form}>
    <label>Sumber<select disabled={busy} value={stored ? "stored" : "file"} onChange={e => { setStored(e.target.value === "stored"); setPreview(null); }}>
      <option value="stored">Workbook MRB yang sudah tersimpan</option><option value="file">Unggah template XLSX</option>
    </select></label>
    {!stored && <label>Berkas Excel<input type="file" accept=".xlsx" disabled={busy} onChange={e => { setFile(e.target.files?.[0] || null); setPreview(null); }} /></label>}
    <p className={styles.note}>Tab yang didukung {kind === "MAINTENANCE" ? "Pemeliharaan SARPRAS" : canSchedule ? "Kalender Rekal (Tahun), Rekal, Rekal_MRB, dan Rekal_TK" : "Rekal, Rekal_MRB, dan Rekal_TK"}. Pilih jadwal dari lab Anda untuk diterapkan.</p>
    <button className={styles.button} disabled={busy} onClick={inspect}>{busy ? "Memeriksa…" : "Buat pratinjau"}</button>
    {preview && <>
      <p role="status">{Object.entries(preview.counts).map(([key, value]) => `${value} ${statuses[key] || key}`).join(" · ")} · {preview.excludedRows} di luar pilihan lab</p>
      <div className={styles.subscopeTableWrap}><table className={styles.subscopeTable}>
        <thead><tr><th scope="col">Pilih</th><th scope="col">Jadwal / sumber</th><th scope="col">Hasil pemeriksaan</th></tr></thead>
        <tbody>{preview.items.map((c, i) => {
          const source = c.data.recalibration?.source;
          const shown = c.status === "SAME" && c.before ? c.before : c.data;
          return <tr key={c.sourceKey + ":" + i}>
            <td><input type="checkbox" aria-label={`Pilih ${c.data.name} ${source?.cell || c.row}`} disabled={busy || !["NEW", "CHANGED"].includes(c.status)} checked={selected.includes(c.sourceKey)} onChange={e => setSelected(s => e.target.checked ? [...s, c.sourceKey] : s.filter(k => k !== c.sourceKey))} /></td>
            <th scope="row">{c.data.name}<small>{c.sheet}!{source?.range || source?.cell || c.row}</small><small>{maintenancePeriod(shown)}</small></th>
            <td>{statuses[c.status] || c.status}
              <small>{c.before && c.status === "CHANGED" ? recordedCost(c.before) + " → " : ""}{recordedCost(shown)} · {maintenanceStatus(shown)}</small>
              {c.issues.map(issue => <small key={issue}>{issue}</small>)}
              {source && (source.formula || source.note) && <details><summary>Nilai sumber</summary>
                {source.value && <small>{source.value}</small>}{source.formula && <small><code>{source.formula}</code></small>}{source.note && <small>{source.note}</small>}
              </details>}
            </td>
          </tr>;
        })}</tbody>
      </table></div>
      {preview.notes.map(note => <p className={styles.note} key={note}>{note}</p>)}
      <label className={styles.orderOption}><input type="checkbox" disabled={busy} checked={reviewed} onChange={e => setReviewed(e.target.checked)} /><span>Saya telah memeriksa periode, status, dan jenis biaya pada jadwal yang dipilih.</span></label>
      <button className={styles.primary} disabled={busy || !reviewed || !selected.length} onClick={apply}>Terapkan {selected.length} baris</button>
    </>}
    {error && <p role="alert" className={styles.error}>{error}</p>}
  </div></SistuModal>;
}

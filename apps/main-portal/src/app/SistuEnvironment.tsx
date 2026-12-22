"use client";
import Link from "./PortalRouting";
import { useRouter, useSearchParams } from "./PortalRouting";
import { useRef, useState, useTransition, type FormEvent } from "react";
import { ClipboardPen, Upload } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { monthLabels, parameterLabels, parameterUnits, parseObservationCSV, stateLabels, type EnvironmentDetail, type EnvironmentSeries, type LabAsset, type LabDocument, type Observation, type SistuLab } from "../lib/sistu";
import { sistuDownload, useSistuRequest } from "../lib/use-sistu";
import { EnvironmentPlot } from "./SistuCharts";
import SistuModal from "./SistuModal";
import { useSistuFormGuard } from "./SistuFormSection";
import SistuDocumentPicker from "./SistuDocumentPicker";
import styles from "./sistu.module.css";
import SistuInfo from "./SistuInfo";
import { scopeParameters, sistuScopeHref } from "../lib/sistu-subscopes";
import { manualObservations, type ObservationEntry } from "../lib/sistu-observation-entry";
import { WorkspaceRegister } from "./WorkspaceLayout";
import { SistuFilterDetails } from "./SistuRegisterFilters";

export default function SistuEnvironment({ lab, documents, assets }: { lab: SistuLab; documents: LabDocument[]; assets: LabAsset[] }) {
  const params = useSearchParams(), router = useRouter();
  const [filterPending, startFilterTransition] = useTransition();
  const [refresh, setRefresh] = useState(0), [form, setForm] = useState<"entry" | "import" | "state" | null>(params.get("new") === "1" ? "entry" : null), [notice, setNotice] = useState("");
  const view = params.get("display") === "values" ? "values" : "chart";
  const requestedSeries = params.get("series") || "";
  const validSeries = !requestedSeries || /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(requestedSeries);
  const explicitDetail = useSistuRequest<EnvironmentDetail>(requestedSeries && validSeries ? "/api/sistu/environment/" + requestedSeries + "?" + new URLSearchParams({ lab: lab.id }) : null, refresh);
  const catalog = useSistuRequest<{ items: EnvironmentSeries[] }>("/api/sistu/environment?" + new URLSearchParams({ lab: lab.id, ...scopeParameters(params) }), refresh);
  const items = catalog.data?.items ?? [];
  const room = params.get("room") || "", state = params.get("state") || "", month = params.get("month") || "";
  const years = [...new Set(items.map(item => item.year))].sort((a, b) => b - a);
  const available = items.filter(item => state ? item.state === state : item.state !== "ARCHIVED");
  const newest = available.reduce((year, item) => Math.max(year, item.year), 0);
  const year = params.get("year") || String(newest || years[0] || explicitDetail.data?.item.year || new Date().getFullYear());
  const inYear = available.filter(item => item.year === Number(year));
  const parameter = params.get("parameter") || (inYear.some(item => item.parameter === "TEMPERATURE") ? "TEMPERATURE" : inYear[0]?.parameter || explicitDetail.data?.item.parameter || "TEMPERATURE");
  const series = items.filter(s => s.year === Number(year) && s.parameter === parameter && (!room || s.room === room) && (state ? s.state === state : s.state !== "ARCHIVED") && (!month || s.month === Number(month)));
  const implicitDetail = useSistuRequest<EnvironmentDetail>(!requestedSeries && series[0] ? "/api/sistu/environment/" + series[0].id + "?" + new URLSearchParams({ lab: lab.id }) : null, refresh);
  const detail = requestedSeries ? explicitDetail : implicitDetail;
  const explicitItem = explicitDetail.data?.item;
  const selected = requestedSeries ? explicitItem && explicitItem.id.toLowerCase() === requestedSeries.toLowerCase() && explicitItem.laboratoryId === lab.id ? explicitItem : undefined : series[0];
  const selectedNotListed = Boolean(selected && !series.some(item => item.id === selected.id));
  const outsideFilters = Boolean(catalog.data && selectedNotListed);
  const loadingSelection = requestedSeries ? !selected : !catalog.data;
  function destination(patch: Record<string, string>) {
    const next = new URLSearchParams(params);
    Object.entries(patch).forEach(([key, value]) => value ? next.set(key, value) : next.delete(key));
    return "/sistu/environment?" + next;
  }
  function navigate(patch: Record<string, string>) { startFilterTransition(() => router.replace(destination(patch), { scroll: false })); }
  function display(value: "chart" | "values") { router.push(destination({ display: value === "values" ? "values" : "" }), { scroll: false }); }
  function filter(key: string, value: string) { navigate({ [key]: value, series: "" }); }
  function open(s: EnvironmentSeries) { navigate({ series: s.id }); }
  async function download() { if (!selected) return; try { await sistuDownload("/api/sistu/environment/" + selected.id + "/export", "lingkungan-sistu.xlsx"); setNotice("Unduhan seluruh pengamatan seri telah dimulai."); } catch (cause) { setNotice(cause instanceof Error ? cause.message : "Unduhan gagal."); } }
  if (requestedSeries && (!validSeries || explicitDetail.error || explicitDetail.data && !selected)) return <section>
    <p role="alert" className={styles.error}>{!validSeries ? "Tautan seri pengamatan tidak valid." : explicitDetail.error ? "Rincian seri tidak dapat dibuka: " + explicitDetail.error : "Seri pengamatan tidak tersedia dalam laboratorium ini."}</p>
    <Link className={styles.back} href={destination({ series: "", new: "" })}>Kembali ke daftar pengamatan</Link>
  </section>;
  return <>
    <WorkspaceRegister title="Seri pengamatan" count={catalog.data ? series.length : undefined}
      description="Pilih ruang dan parameter, lalu buka grafik atau tabel nilai dari rekaman."
      actions={<><button className={styles.button} onClick={() => setForm("import")}><Upload size={15} aria-hidden="true" />Impor CSV</button><button className={styles.primary} onClick={() => setForm("entry")}><ClipboardPen size={15} aria-hidden="true" />Catat pengamatan</button></>}
      filters={<div className={styles.registerFilters} aria-busy={filterPending}>
        <label>Ruang<select disabled={filterPending} value={room} onChange={e => filter("room", e.target.value)}><option value="">Semua ruang</option>{[...new Set(items.map(s => s.room))].map(r => <option key={r}>{r}</option>)}</select></label>
        <label>Parameter<select disabled={filterPending} value={parameter} onChange={e => filter("parameter", e.target.value)}>{Object.entries(parameterLabels).map(([k, label]) => <option key={k} value={k}>{label}</option>)}</select></label>
        <label>Bulan<select disabled={filterPending} value={month} onChange={e => filter("month", e.target.value)}><option value="">Semua bulan</option>{monthLabels.slice(1).map((label, i) => <option key={i} value={i + 1}>{label}</option>)}</select></label>
        <label>Tahun<select disabled={filterPending} value={year} onChange={e => filter("year", e.target.value)}>{[...new Set([Number(year), ...years])].sort((a, b) => b - a).map(y => <option key={y}>{y}</option>)}</select></label>
        <SistuFilterDetails open={Boolean(state)}>
          <label>Status rekaman<select disabled={filterPending} value={state} onChange={e => filter("state", e.target.value)}><option value="">Belum diarsipkan</option>{Object.entries(stateLabels).map(([k, label]) => <option key={k} value={k}>{label}</option>)}</select></label>
        </SistuFilterDetails>
      </div>}>
    {notice && <p role="status" className={styles.notice}>{notice}</p>}
    {requestedSeries && selected && catalog.error && <p role="alert" className={styles.error}>Daftar seri belum dapat dimuat: {catalog.error}</p>}
    <div className={styles.environmentContent}>
    {(!requestedSeries && catalog.error) || detail.error ? <p role="alert" className={styles.error}>{catalog.error || detail.error}</p> : loadingSelection ? <p role="status">Memuat pemantauan lingkungan…</p> : !selected ? <p className={styles.empty}>Belum ada pengamatan terstruktur pada filter ini. Laporan asli tersedia di Dokumen.</p> : <>
      <section className={styles.environmentChart} aria-label="Grafik pengamatan">
        <div className={styles.environmentPlotHead}>
          <label className={styles.seriesPicker}>Seri pada grafik<select value={selected.id} disabled={filterPending} onChange={event => navigate({ series: event.target.value })}>
            {(selectedNotListed && selected ? [selected, ...series] : series).map(item => <option key={item.id} value={item.id}>{monthLabels[item.month]} {item.year} · {item.room}{item.sensor ? " · " + item.sensor : ""}</option>)}
          </select></label>
        </div>
        <p className={styles.seriesMeta}>{parameterLabels[selected.parameter]} ({selected.unit}) · {selected.sensor || "Sensor belum dicantumkan"} <span className={styles.tag} data-state={selected.state}>{stateLabels[selected.state]}</span>{outsideFilters && <span>Seri dari tautan · di luar filter daftar</span>}</p>
        {!detail.data ? <p role="status">Memuat grafik pengamatan…</p> : <>
        <div className={styles.statLine}><div><strong>{selected.valid}</strong><span>nilai numerik</span></div><div><strong>{selected.count - selected.valid}</strong><span>nilai kosong</span></div><div><strong>{selected.lower !== null || selected.upper !== null ? selected.outside : "—"}</strong><span>di luar batas sumber</span></div></div>
        <div className={styles.seriesViews} role="group" aria-label="Tampilan pengamatan">
          <button type="button" aria-pressed={view === "chart"} onClick={() => display("chart")}>Grafik</button>
          <button type="button" aria-pressed={view === "values"} onClick={() => display("values")}>Tabel nilai</button>
        </div>
        {view === "chart" ? <EnvironmentPlot series={detail.data.item} points={detail.data.points} /> : <>
          <div className={styles.observationValues} tabIndex={0} role="region" aria-label="Nilai pengamatan">
            <table className={styles.table}><thead><tr><th scope="col">Waktu / label sumber</th><th scope="col">Nilai ({selected.unit})</th><th scope="col">Asal nilai</th><th scope="col">Sel sumber</th></tr></thead>
              <tbody>{detail.data.points.slice(0, 100).map(point => <tr key={point.sequence}>
                <td>{point.label}</td><td data-label="Nilai">{point.value === null ? "Kosong pada sumber" : point.value.toLocaleString("id-ID", { maximumFractionDigits: 6 })}</td>
                <td data-label="Asal nilai">{point.derived ? "Cache rumus workbook" : "Pengamatan"}</td><td data-label="Sel sumber">{point.cell}</td>
              </tr>)}</tbody>
            </table>
          </div>
          {detail.data.points.length > 100 && <p className={styles.note}>100 pengamatan pertama. Seluruh nilai tersedia melalui Unduh Excel.</p>}
        </>}
        <p className={styles.sourceNote}>{selected.lower !== null || selected.upper !== null ? `Batas sumber: ${selected.lower ?? "tidak dicantumkan"}–${selected.upper ?? "tidak dicantumkan"} ${selected.unit}. ${selected.criteria}` : "Belum ada batas yang dapat diterapkan pada seri ini."} Jumlah sampel bukan durasi; grafik tidak menyatakan kelayakan seluruh waktu pengukuran.</p>
        <div className={styles.actions}>
          {selected.documentId && <Link href={sistuScopeHref("documents", params, { lab: lab.id, document: selected.documentId })}>Buka workbook sumber →</Link>}
          <button className={styles.button} onClick={download}>Unduh Excel</button>
          <button className={styles.quiet} onClick={() => setForm("state")}>Status &amp; catatan</button>
          <SistuInfo label="Sumber & catatan seri"><p>{selected.source}</p><p>{selected.notes}</p>{selected.assetId && <p><Link href={sistuScopeHref("equipment", params, { lab: lab.id, asset: selected.assetId })}>Buka identitas sensor →</Link></p>}</SistuInfo>
        </div>
        </>}
      </section>
    </>}
    {catalog.data && <details><summary className={styles.registerSummary}>Seluruh seri dan laporan <span>{series.length} seri</span></summary><table className={styles.table}><thead><tr><th>Periode & ruang</th><th>Parameter / sensor</th><th>Nilai tercatat</th><th>Rekaman</th><th>Aksi</th></tr></thead><tbody>{series.map(s => <tr key={s.id}><td><strong>{monthLabels[s.month]} {s.year}</strong><small>{s.room}</small></td><td data-label="Parameter">{parameterLabels[s.parameter]} ({s.unit})<small>{s.sensor || "Sensor belum dicantumkan"}</small></td><td data-label="Pengamatan">{s.valid} numerik<small>{s.count - s.valid} kosong</small></td><td data-label="Rekaman"><span className={styles.tag} data-state={s.state}>{stateLabels[s.state]}</span></td><td><button className={styles.quiet} onClick={() => open(s)}>Lihat grafik</button></td></tr>)}</tbody></table>{!series.length && <p className={styles.empty}>Belum ada seri pada filter ini.</p>}</details>}
    </div>
    </WorkspaceRegister>
    {form && <EnvironmentForm key={form + (form === "state" ? selected?.id : "")} type={form} series={form === "state" ? selected : undefined} lab={lab} documents={documents} assets={assets} roomOptions={[...new Set(items.map(item => item.room))]} onClose={() => { setForm(null); if (params.has("new")) navigate({new:""}); }} onSaved={(id, selection) => { setForm(null); setRefresh(n => n + 1); const item = items.find(s => s.id === id); navigate({ series: id, new:"", ...(item ? { year: String(item.year), parameter: item.parameter, month: item.month ? String(item.month) : "", room: item.room, state: item.state === "ARCHIVED" ? "ARCHIVED" : "" } : {}), ...selection }); setNotice("Sesi pengamatan tersimpan. Pengamatan sebelumnya dipertahankan."); }} />}
  </>;
}

type Preview = { count: number; valid: number; missing: number; outside: number; existingId: string; preview: Observation[] };
function EnvironmentForm({ type, series, lab, documents, assets, roomOptions, onClose, onSaved }: { type: "entry" | "import" | "state"; series?: EnvironmentSeries; lab: SistuLab; documents: LabDocument[]; assets: LabAsset[]; roomOptions: string[]; onClose: () => void; onSaved: (id: string, selection?: Record<string, string>) => void }) {
  const [busy, setBusy] = useState(false), [error, setError] = useState(""), [state, setState] = useState(series?.state || "DRAFT"), [parameter, setParameter] = useState("TEMPERATURE"), [precision, setPrecision] = useState("DATETIME"), [csv, setCSV] = useState(""), [preview, setPreview] = useState<Preview | null>(null);
  const retry = useRef({ body: "", id: crypto.randomUUID() }), previewBody = useRef("");
  const [entries, setEntries] = useState<ObservationEntry[]>([{time:"",value:"",label:""}]);
  const [originalEntries] = useState(() => JSON.stringify({ entries, csv }));
  const { markChanged, requestClose } = useSistuFormGuard(onClose, JSON.stringify({ entries, csv }) !== originalEntries);
  const [entryUnit,setEntryUnit] = useState(parameterUnits.TEMPERATURE[0]);
  const creating = type !== "state";
  function updateEntry(index: number, key: keyof ObservationEntry, value: string) { setEntries(rows=>rows.map((row,i)=>i===index ? {...row,[key]:value} : row)); setPreview(null); }
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault(); if (busy) return; const f = new FormData(e.currentTarget), get = (k: string) => String(f.get(k) || "").trim();
    const saving = (e.nativeEvent as SubmitEvent).submitter?.getAttribute("value") === "save";
    setError(""); setBusy(true);
    try {
      const input: Record<string, unknown> = { laboratoryId: lab.id, revision: series?.revision ?? 0, state, notes: get("notes") };
      if (creating) {
        const points = type === "entry" ? manualObservations(entries, precision as "DATETIME" | "ORDER") : parseObservationCSV(csv);
        const datedEntry = type === "entry" && precision === "DATETIME";
        const periods = new Set(points.map(point => point.at.slice(0, 7)));
        Object.assign(input, {
          room: get("room"), parameter, unit: get("unit"), sensor: get("sensor"), assetId: get("assetId"),
          year: datedEntry ? Number(points[0].at.slice(0, 4)) : Number(get("year")),
          month: datedEntry ? (periods.size === 1 ? Number(points[0].at.slice(5, 7)) : 0) : Number(get("month")) || 0,
          timePrecision: precision, lower: get("lower") === "" ? null : Number(get("lower")),
          upper: get("upper") === "" ? null : Number(get("upper")), criteria: get("criteria"), source: get("source"), documentId: get("documentId"), points,
        });
      }
      const serialized = JSON.stringify(input);
      if (creating && saving && (previewBody.current !== serialized || !preview || preview.existingId)) throw new Error("Pratinjau ulang setelah mengubah isian sebelum menyimpan.");
      if (retry.current.body !== serialized) retry.current = { body: serialized, id: crypto.randomUUID() };
      const path = "/api/sistu/environment" + (type === "state" ? "/" + series!.id : saving ? "" : "/preview");
      const response = await apiFetch(path, { method: type === "state" ? "PUT" : "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify({ ...input, requestId: retry.current.id }) }); const body = await response.json();
      if (!response.ok) throw new Error(body.error || "Belum dapat diproses.");
      if (creating && !saving) { setPreview(body); previewBody.current = serialized; } else onSaved(body.id, { ...(creating ? { year: String(input.year), parameter: String(input.parameter), month: input.month ? String(input.month) : "", room: String(input.room) } : {}), state: state === "ARCHIVED" ? "ARCHIVED" : "" });
    } catch (cause) { setError(cause instanceof Error ? cause.message : "Belum dapat diproses."); } finally { setBusy(false); }
  }
  return <SistuModal title={type === "entry" ? "Catat pengamatan lingkungan" : type === "import" ? "Impor pengamatan lingkungan" : "Status dan catatan seri"} busy={busy} onClose={requestClose} className={styles.editorDialog}><form className={`${styles.form} ${styles.editorForm}`} onSubmit={submit} onChangeCapture={markChanged} onChange={() => setPreview(null)}><div className={styles.editorFields} data-editor-scroll><fieldset disabled={busy} className={styles.editorControls}>
    {creating && <>
      <p className={styles.note} tabIndex={-1} data-form-section="Ruang dan parameter">Catat satu parameter untuk satu ruang dalam satu sesi.</p>
      <div className={`${styles.formGrid} ${styles.entryContext}`}>
        <label className={styles.entryWide}>Ruang / gedung<input name="room" list="sistu-room-options" maxLength={240} required placeholder="Contoh R.051" /></label>
        <datalist id="sistu-room-options">{roomOptions.map(room => <option key={room} value={room} />)}</datalist>
        <label>Parameter<select value={parameter} onChange={e => {setParameter(e.target.value);setEntryUnit(parameterUnits[e.target.value][0]);}}>{Object.entries(parameterLabels).map(([k,v]) => <option key={k} value={k}>{v}</option>)}</select></label>
        <label>Satuan<select key={parameter} name="unit" value={entryUnit} onChange={e=>setEntryUnit(e.target.value)}>{parameterUnits[parameter].map(u => <option key={u}>{u}</option>)}</select></label>
        <label className={styles.entryWide}>Ketelitian waktu<select value={precision} onChange={e=>{setPrecision(e.target.value);setPreview(null);}}><option value="DATETIME">Tanggal dan waktu pasti (WIB)</option><option value="ORDER">Hanya urutan, waktu belum diketahui</option></select></label>
        {(type === "import" || precision === "ORDER") && <>
          <label>Tahun pengamatan<input name="year" type="number" min="1900" max="2200" defaultValue={new Date().getFullYear()} required /></label>
          <label>Bulan<select name="month"><option value="">Beberapa bulan / tidak dicantumkan</option>{monthLabels.slice(1).map((m,i)=><option key={i} value={i+1}>{m}</option>)}</select></label>
        </>}
      </div>
      {type === "import" && <>      <div className={styles.formGrid}>
        <label>Sensor / kanal<input name="sensor" maxLength={240} /></label>
        <label>Alat sensor terdaftar<select name="assetId"><option value="">Belum dipetakan</option>{assets.filter(a=>a.state!=="ARCHIVED").map(a=><option key={a.id} value={a.id}>{a.name} · {a.serial || a.assetCode}</option>)}</select></label>
        <SistuDocumentPicker documents={documents} />
        <label className={styles.spanAll}>Dasar pencatatan<input name="source" maxLength={2000} required placeholder="Nama workbook, sheet dan kolom pengamatan" /></label>
      </div></>}
      {type==="entry" ? <div className={styles.observationEntry}>
        <div className={styles.sectionHead}><h3 tabIndex={-1} data-form-section="Waktu dan nilai ukur">Isi waktu dan nilai ukur</h3><button type="button" className={styles.button} disabled={entries.length>=200} onClick={()=>{setEntries(rows=>[...rows,{time:"",value:"",label:""}]);setPreview(null);}}>Tambah baris</button></div>
        <p className={styles.note}>Nilai yang kosong tetap kosong. Isi angka 0 untuk nilai nol. Waktu mengikuti WIB.</p>
        <div className={styles.entryScroll}><table className={styles.entryTable}><thead><tr><th scope="col">Waktu WIB / urutan</th><th scope="col">Nilai ({entryUnit})</th><th scope="col">Label / catatan</th><th scope="col">Aksi</th></tr></thead><tbody>{entries.map((row,index)=><tr key={index}><td data-label="Waktu WIB / urutan">{precision==="DATETIME" ? <input type="datetime-local" aria-label={"Waktu WIB baris "+(index+1)} value={row.time} onChange={e=>updateEntry(index,"time",e.target.value)} /> : <span>{index+1}</span>}</td><td data-label={"Nilai ("+entryUnit+")"}><input type="number" step="any" aria-label={"Nilai baris "+(index+1)} value={row.value} onChange={e=>updateEntry(index,"value",e.target.value)} placeholder="Boleh kosong" /></td><td data-label="Label / catatan"><input aria-label={"Label baris "+(index+1)} maxLength={240} value={row.label} onChange={e=>updateEntry(index,"label",e.target.value)} /></td><td><button type="button" className={styles.quiet} disabled={entries.length===1} aria-label={"Hapus baris "+(index+1)} onClick={()=>{setEntries(rows=>rows.filter((_,i)=>i!==index));setPreview(null);}}>Hapus</button></td></tr>)}</tbody></table></div>
      </div> : <div className={styles.formGrid}>
        <label className={styles.spanAll}>Berkas CSV pengamatan<input type="file" accept=".csv,text/csv" onChange={async e=>{const file=e.target.files?.[0];if(!file)return;if(file.size>8*1024*1024){setError("CSV maksimal 8 MB.");return;}setCSV(await file.text());setPreview(null);}} /></label>
        <label className={styles.spanAll}>CSV: waktu,nilai,label,sel_sumber<textarea name="csv" value={csv} onChange={e=>setCSV(e.target.value)} required rows={6} /><span className={styles.note}>{precision==="DATETIME" ? "Waktu wajib ISO 8601 dengan zona waktu +07:00 atau Z." : "Kosongkan waktu dan isi label; urutan sumber dipertahankan."} Pemisah koma atau titik koma; jangan sertakan baris rata-rata atau rumus.</span></label>
      </div>}
      {type === "entry" && <details className={styles.source}><summary data-form-section="Sensor, sumber dan bukti">Sensor, sumber, dan bukti pendukung</summary>      <div className={styles.formGrid}>
        <label>Sensor / kanal<input name="sensor" maxLength={240} /></label>
        <label>Alat sensor terdaftar<select name="assetId"><option value="">Belum dipetakan</option>{assets.filter(a=>a.state!=="ARCHIVED").map(a=><option key={a.id} value={a.id}>{a.name} · {a.serial || a.assetCode}</option>)}</select></label>
        <SistuDocumentPicker documents={documents} />
        <label className={styles.spanAll}>Dasar pencatatan<input name="source" maxLength={2000} required defaultValue="Pengamatan langsung di Satu SNSU" placeholder="Nama workbook, sheet dan kolom pengamatan" /></label>
      </div></details>}
      <details className={styles.source}><summary data-form-section="Batas pengamatan">Batas yang berlaku pada seri ini, jika tersedia</summary><div className={styles.formGrid}><label>Batas bawah<input name="lower" type="number" step="any" /></label><label>Batas atas<input name="upper" type="number" step="any" /></label><label className={styles.spanAll}>Rujukan batas: dokumen, versi, ruang dan periode<input name="criteria" maxLength={2000} /></label></div></details></>}
    {type === "entry" ? <details className={styles.source} open={state === "ARCHIVED" ? true : undefined}><summary data-form-section="Status dan catatan">Status dan catatan · {stateLabels[state]}</summary>
    <div className={styles.formGrid}><label>Status rekaman<select value={state} onChange={e => setState(e.target.value as typeof state)}>{Object.entries(stateLabels).map(([k, v]) => <option key={k} value={k}>{v}</option>)}</select></label><label className={styles.spanAll}>Catatan / alasan pengarsipan<textarea name="notes" defaultValue={series?.notes} required={state === "ARCHIVED"} maxLength={4000} /></label></div>
    </details> : <><div className={styles.formGrid}><label>Status rekaman<select value={state} onChange={e => setState(e.target.value as typeof state)}>{Object.entries(stateLabels).map(([k, v]) => <option key={k} value={k}>{v}</option>)}</select></label><label className={styles.spanAll}>Catatan / alasan pengarsipan<textarea name="notes" defaultValue={series?.notes} required={state === "ARCHIVED"} maxLength={4000} /></label></div></>}
    {type === "state" && <p className={styles.sourceNote}>Status hanya mengatur rekaman. Nilai, waktu, sumber dan batas seri dipertahankan. Untuk koreksi pengamatan, arsipkan seri lama dan catat atau impor sesi koreksi dengan sumber yang jelas.</p>}
    {preview && <div className={styles.preview} role="status"><strong>Pratinjau: {preview.count} pengamatan</strong><p>{preview.valid} numerik · {preview.missing} kosong · {preview.outside} di luar batas yang diisi</p>{preview.existingId ? <p>Pengamatan yang sama sudah tersimpan. <button className={styles.quiet} type="button" onClick={() => onSaved(preview.existingId)}>Buka seri yang ada →</button></p> : <p>Sumber dan pemetaan siap disimpan. Pratinjau belum mengubah database.</p>}<ol>{preview.preview.slice(0, 3).map(p => <li key={p.sequence}>{p.label}: {p.value ?? "kosong"}</li>)}</ol></div>}
    </fieldset></div><div className={`${styles.editorFooter} ${creating ? styles.environmentFooter : ""}`} data-editor-footer>{error && <p className={styles.error} role="alert">{error}</p>}<div className={styles.formFooter}><button className={styles.button} type="button" disabled={busy} onClick={requestClose}>Batal</button>{creating && <button className={styles.button} disabled={busy} value="preview">{busy ? "Memeriksa…" : "Periksa isian"}</button>}<button className={styles.primary} disabled={busy || creating && (!preview || !!preview.existingId)} value="save">{busy ? "Memproses…" : creating ? "Simpan" : "Simpan rekaman"}</button></div></div></form></SistuModal>;
}

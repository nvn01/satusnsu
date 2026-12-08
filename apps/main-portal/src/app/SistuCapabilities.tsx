"use client";
import Link from "./PortalRouting";
import { useRouter, useSearchParams } from "./PortalRouting";
import { useRef, useState, useTransition, type FormEvent } from "react";
import { Download, Plus } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { massaFields, sistuDate, stateLabels, type SistuLab } from "../lib/sistu";
import { assuranceLabels, capabilityViews, methodSourceLabels, outcomeLabels, stageLabels, type Capability, type CapabilityDetail, type CapabilityKind, type CapabilityVersion } from "../lib/sistu-capabilities";
import { sistuDownload, useSistuRequest } from "../lib/use-sistu";
import CmcInsights from "./CmcInsights";
import SistuModal from "./SistuModal";
import { RequiredField, SistuFormSection, useSistuFormGuard } from "./SistuFormSection";
import SistuEvidence from "./SistuEvidence";
import styles from "./sistu.module.css";
import { scopeParameters, sistuScopeHref } from "../lib/sistu-subscopes";
import { WorkspaceRegister } from "./WorkspaceLayout";
import { SistuActiveFilters, SistuFilterDetails, SistuSearch } from "./SistuRegisterFilters";
import { SistuPager, useSistuRegisterFocus } from "./SistuRegisterNavigation";

type Catalog = { items: Capability[]; fields: string[]; years: number[]; total: number; page: number; pages: number };
export default function SistuCapabilities({ lab }: { lab: SistuLab }) {
 const params = useSearchParams(), router = useRouter();
 const [refresh, setRefresh] = useState(0), [form, setForm] = useState(false), [tab, setTab] = useState("record"), [notice, setNotice] = useState("");
 const [pending, transition] = useTransition();
 const view = capabilityViews.find(v => v.key === params.get("view")) ?? capabilityViews[0], id = params.get("record") || "";
 const query = new URLSearchParams({ lab: lab.id, kind: view.kind, ...scopeParameters(params) });
 for (const key of ["q", "state", "field", "year", "p"]) if (params.get(key)) query.set(key, params.get(key)!);
 if (view.kind === "ASSURANCE" && params.get("resultKind")) query.set("resultKind", params.get("resultKind")!);
 const list = useSistuRequest<Catalog>(view.kind !== "CMC" ? "/api/sistu/capabilities?" + query : null, refresh);
 const detail = useSistuRequest<CapabilityDetail>(id && view.kind !== "CMC" ? "/api/sistu/capabilities/" + id + "?lab=" + lab.id : null, refresh);
 const item = detail.data?.item, requestedVersion = params.get("version") || "", version = requestedVersion ? detail.data?.versions.find(v => v.id === requestedVersion) : item?.latest;
 const registerPage = list.data?.page || Number(params.get("p")) || 1;
 const registerContext = new URLSearchParams(query); registerContext.delete("p");
 const { anchor: registerRef, requestPageFocus } = useSistuRegisterFocus(registerPage, Boolean(list.data) && !id && !pending, registerContext.toString() + ":" + id);
 function changePage(next: number) { requestPageFocus(next); navigate({ p: String(next) }); }
 const detailError = detail.error || (item && item.kind !== view.kind ? "Rekaman ini berada pada tab yang berbeda. Kembali ke daftar untuk memilih rekaman." : detail.data && requestedVersion && !version ? "Versi yang diminta tidak ditemukan pada rekaman ini." : "");
 const href = (patch: Record<string, string>) => { const next = new URLSearchParams(params); Object.entries(patch).forEach(([k, v]) => v ? next.set(k, v) : next.delete(k)); next.set("lab", lab.id); return "/sistu/capabilities?" + next; };
 const navigate = (patch: Record<string, string>) => transition(() => router.replace(href(patch), { scroll: false }));
 async function download() { try { await sistuDownload("/api/sistu/capabilities/export?" + query, "kapabilitas-sistu.xlsx"); setNotice("Unduhan seluruh versi pada filter ini dimulai."); } catch (e) { setNotice(e instanceof Error ? e.message : "Unduhan gagal."); } }
 return <>
  <nav className={styles.tabs + " " + styles.moduleTabs} aria-label="Bagian Kapabilitas dan Metode">{capabilityViews.map(v => <Link key={v.key} href={sistuScopeHref("capabilities", params, { lab: lab.id, view: v.key })} aria-current={v.key === view.key ? "page" : undefined}>{v.label}</Link>)}</nav>
  {view.kind === "CMC" ? <CmcInsights key={params.toString()} scope="" workspaceLab={lab}
    coverageHref={"/customers/cmc-coverage?" + new URLSearchParams({ lab: lab.id, year: params.get("year") || "2026" })}
    initial={{ lab: lab.id, cmc: params.get("cmc") || "", year: params.get("year") || "0", status: params.get("status") || "", q: params.get("q") || "", p: params.get("p") || "", ...scopeParameters(params) }} /> : <>
   {notice && <p role="status" className={styles.notice}>{notice}</p>}
   {id ? <>
    <Link className={styles.back} href={href({ record: "", version: "" })}>← Daftar {view.label.toLocaleLowerCase()}</Link>
    {detailError ? <p className={styles.error} role="alert">{detailError}</p> : !item || !version ? <p role="status">Memuat rekaman…</p> : <>
     <div className={styles.detailHeading}><div><p className={styles.note}>{item.code}</p><h2>{version.title}</h2><p>{version.fields.join(" · ")} <span className={styles.tag} data-state={version.state}>{stateLabels[version.state]}</span></p></div><button className={styles.primary} onClick={() => setForm(true)}>Catat versi / perbaikan</button></div>
     <div className={styles.toolbar}><label className={styles.versionPicker}>Versi tersimpan<select disabled={pending} value={version.id} onChange={e => navigate({ version: e.target.value })}>{detail.data!.versions.map(v => <option key={v.id} value={v.id}>{v.sequence} · {v.label || v.title} · {stateLabels[v.state]}</option>)}</select></label><span className={styles.note}>Urutan penyimpanan; versi berlaku mengikuti bukti pengesahan.</span></div>
     <div className={styles.tabs} role="tablist" aria-label="Rincian kapabilitas">{[["record", "Ringkasan rekaman"], ["evidence", "Bukti terkait"], ["history", "Riwayat"]].map(([k, label]) => <button key={k} role="tab" aria-selected={tab === k} onClick={() => setTab(k)}>{label}</button>)}</div>
     {tab === "record" && <section className={styles.section}><dl className={styles.facts}>
      <Fact label="Label versi sumber" value={version.label} /><Fact label="Tanggal / tahun sumber" value={sistuDate(version.date, version.year)} /><Fact label="Periode" value={version.period} />{item.kind === "METHOD" && <Fact label="Sumber metode" value={methodSourceLabels[version.methodSource]} />}
      {item.kind === "ASSURANCE" && <><Fact label="Jenis rekaman" value={assuranceLabels[version.resultKind]} /><Fact label="Objek" value={version.object} /><Fact label="Penilaian pada sumber" value={outcomeLabels[version.outcome]} /><Fact label="Hasil dilaporkan" value={version.result} /><Fact label="Kriteria sumber" value={version.criteria} /><Fact label="Penilai tercatat" value={version.evaluator} /></>}
      {item.kind === "SCOPE" && <><Fact label="Tahap pada bukti" value={stageLabels[version.stage]} /><Fact label="Objek" value={version.object} /><Fact label="Ketidakpastian & satuan" value={version.uncertainty} /></>}
      <Fact label="Rentang" value={version.range} /><Fact label="Satuan rentang" value={version.unit} /><Fact label="Metode / acuan" value={version.referenceMethod} /><Fact label="Sumber" value={version.source} /><Fact label="Catatan sumber / PIC" value={version.notes} />
     </dl><p className={styles.sourceNote}>{item.kind === "SCOPE" ? "Tahap usulan atau rekomendasi tidak menetapkan lingkup sudah terakreditasi. Masa berlaku hanya mengikuti keputusan resmi." : item.kind === "ASSURANCE" ? "Penilaian mengikuti hasil yang dilaporkan; perhitungan teknis tetap dilakukan dalam workbook." : "Bukti pendukung melekat pada versi tertentu. Catatan revisi baru tidak mengganti versi yang pernah digunakan."}</p></section>}
     {tab === "evidence" && <SistuEvidence owner={item} versionId={version.id} evidence={detail.data!.evidence} onChanged={() => setRefresh(n => n + 1)} />}
     {tab === "history" && <section className={styles.section}><h3>Riwayat pencatatan</h3><ol className={styles.history}>{detail.data!.history.map(h => <li key={h.id}><details><summary><strong>{{ SOURCE_IMPORTED: "Draf sumber diimpor", CAPABILITY_CREATED: "Rekaman dibuat", CAPABILITY_VERSIONED: "Versi baru dicatat", CAPABILITY_EVIDENCE_LINKED: "Bukti ditautkan", CAPABILITY_EVIDENCE_CANCELLED: "Tautan dibatalkan" }[h.kind] || h.kind}</strong><span>{sistuDate(h.recordedAt)} · {h.actor} · revisi {h.revision}</span></summary><p className={styles.source}>{String(h.snapshot.source || h.snapshot.reason || "Versi dan bukti sebelumnya dipertahankan.")}</p></details></li>)}</ol></section>}
    </>}
   </> : <>
    <WorkspaceRegister title={view.label} count={list.data?.total}
      description={view.kind === "METHOD" ? "Instruksi, versi, dan bukti metode." : view.kind === "ASSURANCE" ? "Hasil yang dilaporkan beserta periode dan kriterianya." : "Rentang usulan, rekomendasi, dan keputusan sesuai bukti sumber."}
      actions={<><button className={styles.button} onClick={download} disabled={!list.data}><Download size={15} aria-hidden="true" />Unduh Excel</button><button className={styles.primary} onClick={() => setForm(true)}><Plus size={15} aria-hidden="true" />Tambah {view.kind === "METHOD" ? "metode" : view.kind === "ASSURANCE" ? "hasil" : "lingkup"}</button></>}
      filters={<form className={styles.registerFilters} key={params.toString()} aria-busy={pending} onSubmit={event => {
        event.preventDefault();
        navigate({ q: String(new FormData(event.currentTarget).get("q") || "").trim(), p: "" });
      }}>
        <SistuSearch label={"Cari " + view.label.toLowerCase()} disabled={pending}><input type="search" name="q" maxLength={200} defaultValue={params.get("q") || ""} placeholder="Kode, judul, objek atau sumber" disabled={pending} /></SistuSearch>
        {view.kind === "ASSURANCE" && <label>Jenis hasil<select value={params.get("resultKind") || ""} disabled={pending} onChange={event => navigate({ resultKind: event.target.value, p: "" })}>
          <option value="">Semua jenis hasil</option>{Object.entries(assuranceLabels).map(([kind, label]) => <option value={kind} key={kind}>{label}</option>)}
        </select></label>}
        <label>Status<select disabled={pending} value={params.get("state") || ""} onChange={event => navigate({ state: event.target.value, p: "" })}><option value="">Belum diarsipkan</option>{Object.entries(stateLabels).map(([key, label]) => <option value={key} key={key}>{label}</option>)}</select></label>
        <SistuFilterDetails open={Boolean(params.get("field") || params.get("year"))}>
          <label>Lingkup tercatat<select disabled={pending} value={params.get("field") || ""} onChange={event => navigate({ field: event.target.value, p: "" })}><option value="">Semua lingkup</option>{list.data?.fields.map(field => <option key={field}>{field}</option>)}</select></label>
          {view.kind !== "METHOD" && <label>Tahun sumber<select disabled={pending} value={params.get("year") || ""} onChange={event => navigate({ year: event.target.value, p: "" })}><option value="">Semua tahun</option>{list.data?.years.map(year => <option key={year}>{year}</option>)}</select></label>}
        </SistuFilterDetails>
        <SistuActiveFilters values={[params.get("q") && `Pencarian: ${params.get("q")}`, params.get("field") && `Lingkup: ${params.get("field")}`, params.get("state") && `Status: ${stateLabels[params.get("state")!] || params.get("state")}`, params.get("year") && `Tahun: ${params.get("year")}`, params.get("resultKind") && `Hasil: ${assuranceLabels[params.get("resultKind")!] || params.get("resultKind")}`]} disabled={pending} onReset={() => navigate({ q: "", field: "", state: "", year: "", resultKind: "", p: "" })} />
      </form>}>
      {list.error ? <p className={styles.error} role="alert">{list.error}</p> : !list.data ? <p role="status">Memuat {view.label.toLowerCase()}…</p> : <div ref={registerRef} className={styles.registerAnchor}>
     <SistuPager page={list.data.page} total={list.data.total} position="top" label="Halaman kapabilitas" pending={pending} onChange={changePage} />
     <table className={`${styles.table} ${styles.capabilityTable}`}><thead><tr><th scope="col">{view.kind === "METHOD" ? "Metode" : view.kind === "ASSURANCE" ? "Hasil / objek" : "Objek & rentang"}</th><th scope="col">Lingkup</th><th scope="col">{view.kind === "METHOD" ? "Versi & bukti" : view.kind === "ASSURANCE" ? "Hasil dilaporkan" : "Tahap tercatat"}</th><th scope="col">Rekaman sumber</th><th scope="col">Aksi</th></tr></thead><tbody>{list.data.items.map(c => { const v = c.latest!; return <tr key={c.id}><td><strong>{v.title}</strong><small>{c.code}</small></td><td data-label="Lingkup">{v.fields.join(" · ") || "Belum dicantumkan"}</td><td data-label="Versi / hasil"><span>{c.kind === "METHOD" ? c.versionCount + " versi tersimpan" : c.kind === "ASSURANCE" ? outcomeLabels[v.outcome] : stageLabels[v.stage]}<small>{c.evidenceCount} tautan bukti · versi terakhir dicatat</small></span></td><td data-label="Rekaman"><span className={styles.tag} data-state={v.state}>{stateLabels[v.state]}</span><small>{sistuDate(v.date, v.year)}</small></td><td><Link href={href({ record: c.id, version: "" })}>Rincian</Link></td></tr>; })}</tbody></table>
     {!list.data.items.length && <p className={styles.empty}>Belum ada rekaman sesuai pilihan ini.</p>}<SistuPager page={list.data.page} total={list.data.total} label="Halaman kapabilitas" pending={pending} onChange={changePage} />
        <footer><p className={styles.sourceNote}>Kandidat arsip masih draf sampai ditinjau PIC. Versi terakhir dicatat belum tentu versi yang berlaku. Bukti dan riwayat lengkap tersedia pada Rincian.</p></footer>
      </div>}
    </WorkspaceRegister>
   </>}
   {form && !detailError && <CapabilityForm key={view.kind + (item?.id || "new") + (version?.id || "")} kind={view.kind as CapabilityKind} lab={lab} item={id ? item : undefined} initial={id ? version : undefined} onClose={() => setForm(false)} onSaved={saved => { setForm(false); setRefresh(n => n + 1); setNotice("Versi tersimpan; riwayat dan bukti sebelumnya tetap tersedia."); navigate({ record: saved, version: "" }); }} />}
  </>}
 </>;
}
function Fact({ label, value }: { label: string; value?: string }) { return <div><dt>{label}</dt><dd className={styles.preserve}>{value || "Belum dicantumkan"}</dd></div>; }

function CapabilityForm({ kind, lab, item, initial: v, onClose, onSaved }: { kind: CapabilityKind; lab: SistuLab; item?: Capability; initial?: CapabilityVersion | null; onClose: () => void; onSaved: (id: string) => void }) {
 const { markChanged, requestClose } = useSistuFormGuard(onClose);
 const [busy, setBusy] = useState(false), [error, setError] = useState(""), [state, setState] = useState(v?.state || "DRAFT"), [precision, setPrecision] = useState(v?.date ? "date" : v?.year ? "year" : "unknown"), [outcome, setOutcome] = useState(v?.outcome || "NOT_EVALUATED");
 const retry = useRef({ body: "", id: crypto.randomUUID() });
 async function submit(e: FormEvent<HTMLFormElement>) {
  e.preventDefault(); if (busy) return; const data = new FormData(e.currentTarget), get = (k: string) => String(data.get(k) || "").trim();
  const input: Record<string, unknown> = { laboratoryId: lab.id, revision: item?.revision ?? 0, kind, code: item?.code || get("code"), scopeId: item?.scopeId || "", title: get("title"), fields: data.getAll("fields").map(String), label: get("label"), state, date: precision === "date" ? get("date") : "", year: precision === "year" ? Number(get("year")) || 0 : 0, period: get("period"), object: get("object"), range: get("range"), unit: get("unit"), referenceMethod: get("referenceMethod"), source: get("source"), notes: get("notes") };
  if (kind === "ASSURANCE") Object.assign(input, { resultKind: get("resultKind"), outcome, result: get("result"), criteria: get("criteria"), evaluator: get("evaluator") });
  if (kind === "METHOD") input.methodSource = get("methodSource");
  if (kind === "SCOPE") Object.assign(input, { stage: get("stage"), uncertainty: get("uncertainty") });
  const signature = JSON.stringify(input); if (retry.current.body !== signature) retry.current = { body: signature, id: crypto.randomUUID() }; input.requestId = retry.current.id;
  setBusy(true); setError(""); try { const response = await apiFetch("/api/sistu/capabilities" + (item ? "/" + item.id : ""), { method: item ? "PUT" : "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify(input) }); const result = await response.json(); if (!response.ok) throw new Error(result.error || "Rekaman belum tersimpan."); onSaved(result.id); } catch (e) { setError(e instanceof Error ? e.message : "Penyimpanan gagal."); } finally { setBusy(false); }
 }
 const field = (name: keyof CapabilityVersion, label: string, required = false) => <label><span>{label}{required && <RequiredField />}</span><input name={name} defaultValue={String(v?.[name] ?? "")} maxLength={name === "title" ? 500 : 1000} required={required} /></label>;
 return <SistuModal title={item ? "Catat versi / perbaikan" : "Tambah " + (kind === "METHOD" ? "metode" : kind === "ASSURANCE" ? "hasil" : "lingkup KAN")} busy={busy} onClose={requestClose} className={styles.editorDialog}><form className={`${styles.form} ${styles.editorForm}`} onSubmit={submit} onChangeCapture={markChanged}><div className={styles.editorFields} data-editor-scroll><fieldset className={styles.editorControls} disabled={busy}>
 <SistuFormSection title={kind === "METHOD" ? "Identitas dan lingkup metode" : "Identitas dan lingkup rekaman"}><div className={styles.formGrid}>
  <label><span>Kode identitas<RequiredField /></span><input name="code" defaultValue={item?.code} maxLength={128} readOnly={!!item} required placeholder={kind === "METHOD" ? "Contoh: MET-01" : "Kode pada dokumen lab"} /><small>Gunakan kode yang dipakai pada dokumen lab.</small></label>{field("title", "Judul", true)}
  <fieldset className={styles.fields + " " + styles.spanAll}><legend>Lingkup pengukuran</legend><div className={styles.checkboxes}>{[...new Set([...massaFields, ...v?.fields ?? []])].map(f => <label key={f}><input type="checkbox" name="fields" value={f} defaultChecked={v?.fields.includes(f)} />{f}</label>)}</div></fieldset>
 </div></SistuFormSection>
 <SistuFormSection title="Versi dan waktu sumber"><div className={styles.formGrid}>
  {field("label", "Versi / edisi pada dokumen")}<label>Status rekaman<select value={state} onChange={e => setState(e.target.value as typeof state)}>{Object.entries(stateLabels).map(([k, label]) => <option key={k} value={k}>{label}</option>)}</select></label>
  {kind === "METHOD" && <label>Sumber metode<select name="methodSource" defaultValue={v?.methodSource || "REFERENCE"}>{Object.entries(methodSourceLabels).map(([k, label]) => <option key={k} value={k}>{label}</option>)}</select></label>}
  <label>Tanggal sumber yang diketahui<select value={precision} onChange={e => setPrecision(e.target.value)}><option value="unknown">Belum tercantum</option><option value="year">Tahun saja</option><option value="date">Tanggal lengkap</option></select></label>{precision === "date" && <label><span>Tanggal sumber<RequiredField /></span><input name="date" type="date" defaultValue={v?.date} required /></label>}{precision === "year" && <label><span>Tahun sumber<RequiredField /></span><input name="year" type="number" min="1900" max="2200" defaultValue={v?.year || ""} required /></label>}{field("period", "Periode / keterangan waktu")}
 </div></SistuFormSection>
 <SistuFormSection title={kind === "METHOD" ? "Rentang dan acuan" : "Rincian dan hasil sesuai bukti"}><div className={styles.formGrid}>
  {kind !== "METHOD" && field("object", "Objek pengukuran / pengujian")}
  {kind === "ASSURANCE" && <><label>Jenis hasil<select name="resultKind" defaultValue={v?.resultKind || "INTERMEDIATE"}>{Object.entries(assuranceLabels).map(([k, label]) => <option key={k} value={k}>{label}</option>)}</select></label><label>Penilaian pada sumber<select value={outcome} onChange={e => setOutcome(e.target.value)}>{Object.entries(outcomeLabels).map(([k, label]) => <option key={k} value={k}>{label}</option>)}</select></label><label className={styles.spanAll}>Hasil dilaporkan<textarea name="result" defaultValue={v?.result} maxLength={4000} required={outcome !== "NOT_EVALUATED"} /></label><label className={styles.spanAll}>Kriteria / acuan penilaian<textarea name="criteria" defaultValue={v?.criteria} maxLength={4000} required={outcome === "REPORTED_PASS" || outcome === "REPORTED_FAIL"} /></label>{field("evaluator", "Penilai sesuai bukti")}</>}
  {kind === "SCOPE" && <><label>Tahap sesuai bukti<select name="stage" defaultValue={v?.stage || "PROPOSAL"}>{Object.entries(stageLabels).map(([k, label]) => <option key={k} value={k}>{label}</option>)}</select></label>{field("uncertainty", "Ketidakpastian & satuan (teks sumber)")}</>}
  {field("range", "Rentang sesuai sumber")}{field("unit", "Satuan rentang")}{field("referenceMethod", "Metode / standar acuan")}
 </div></SistuFormSection>
 <SistuFormSection title="Sumber dan catatan"><div className={styles.formGrid}>
  <label className={styles.spanAll}><span>Sumber (dokumen, halaman / sel)<RequiredField /></span><textarea name="source" defaultValue={v?.source} maxLength={2000} required rows={2} placeholder="Nama dokumen serta halaman atau sel yang digunakan" /></label><label className={styles.spanAll}><span>{state === "ARCHIVED" ? "Alasan pengarsipan" : "Catatan / alasan perbaikan"}{state === "ARCHIVED" && <RequiredField />}</span><textarea name="notes" defaultValue={v?.notes} maxLength={4000} required={state === "ARCHIVED"} rows={2} /></label>
 </div><p className={styles.note}>Simpan versi ini, lalu tautkan bukti yang sesuai pada tab Bukti terkait. Perubahan tidak menimpa versi lama.</p></SistuFormSection>
 </fieldset></div><div className={styles.editorFooter} data-editor-footer>{error && <p className={styles.error} role="alert">{error}</p>}<div className={styles.formFooter}><button type="button" className={styles.button} disabled={busy} onClick={requestClose}>Batal</button><button className={styles.primary} disabled={busy}>{busy ? "Menyimpan…" : item ? "Simpan versi" : kind === "METHOD" ? "Simpan metode" : kind === "ASSURANCE" ? "Simpan hasil" : "Simpan lingkup"}</button></div></div></form></SistuModal>;
}

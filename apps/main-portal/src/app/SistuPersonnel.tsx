"use client";
import Link from "./PortalRouting";
import { useRouter, useSearchParams } from "./PortalRouting";
import { useId, useRef, useState, type FormEvent } from "react";
import { Download, Plus } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { competenceLabels, filterPersonnel, massaFields, sistuDate, stateLabels, type LabDocument, type Personnel, type PersonnelDetail, type SistuLab } from "../lib/sistu";
import { sistuDownload, useSistuRequest } from "../lib/use-sistu";
import SistuModal from "./SistuModal";
import SistuDocumentPicker from "./SistuDocumentPicker";
import styles from "./sistu.module.css";
import { scopeParameters, sistuScopeHref } from "../lib/sistu-subscopes";
import { WorkspaceRegister } from "./WorkspaceLayout";
import { SistuActiveFilters, SistuSearch } from "./SistuRegisterFilters";
import { registerPagination } from "../lib/sistu-register";
import { SistuPager, useSistuRegisterFocus } from "./SistuRegisterNavigation";
import { RequiredField, SistuFormSection, useSistuFormGuard } from "./SistuFormSection";

const personnelTabs = [["profile", "Profil operasional"], ["competence", "Kompetensi & pengembangan"], ["evidence", "Bukti & riwayat"]];

export default function SistuPersonnel({ lab, documents }: { lab: SistuLab; documents: LabDocument[] }) {
  const params = useSearchParams(), router = useRouter();
  const tabID = useId();
  const [refresh, setRefresh] = useState(0), [form, setForm] = useState<"person" | "competence" | null>(null), [editing, setEditing] = useState<Personnel | undefined>(), [tab, setTab] = useState("profile"), [notice, setNotice] = useState("");
  const id = params.get("person") || "", q = params.get("q") || "", state = params.get("state") || "", field = params.get("field") || "";
  const list = useSistuRequest<{ items: Personnel[] }>("/api/sistu/personnel?" + new URLSearchParams({ lab: lab.id, ...scopeParameters(params) }), refresh);
  const detail = useSistuRequest<PersonnelDetail>(id ? "/api/sistu/personnel/" + id : null, refresh);
  const items = filterPersonnel(list.data?.items ?? [], q, state, field);
  const { page } = registerPagination(params.get("p") || "1", items.length);
  const { anchor: registerRef, requestPageFocus } = useSistuRegisterFocus(page, Boolean(list.data) && !id, JSON.stringify([lab.id, q, state, field, id, scopeParameters(params)]));
  function changePage(next: number) { requestPageFocus(next); navigate({ p: String(next) }); }
  const href = (patch: Record<string, string>) => { const next = new URLSearchParams(params); Object.entries(patch).forEach(([k, v]) => v ? next.set(k, v) : next.delete(k)); return "/sistu/personnel?" + next; };
  function navigate(patch: Record<string, string>) { router.replace(href(patch), { scroll: false }); }
  const documentHref = (document: string) => sistuScopeHref("documents", params, { lab: lab.id, document });
  async function download() { try { await sistuDownload("/api/sistu/personnel/export?" + new URLSearchParams({ lab: lab.id, q, state, field, ...scopeParameters(params) }), "personel-sistu.xlsx"); setNotice("Unduhan sesuai filter telah dimulai."); } catch (e) { setNotice(e instanceof Error ? e.message : "Unduhan gagal."); } }
  function openPerson(person?: Personnel) { setEditing(person); setForm("person"); }
  function moveTab(key: string, index: number) {
    const next = key === "Home" ? 0 : key === "End" ? personnelTabs.length - 1 : key === "ArrowRight" ? (index + 1) % personnelTabs.length : key === "ArrowLeft" ? (index + personnelTabs.length - 1) % personnelTabs.length : -1;
    if (next < 0) return false;
    setTab(personnelTabs[next][0]); document.getElementById(tabID + "-tab-" + personnelTabs[next][0])?.focus(); return true;
  }
  return <>
    {notice && <p className={styles.notice} role="status">{notice}</p>}
    {id ? <><Link href={href({ person: "" })} className={styles.back}>← Daftar personel</Link>{detail.error ? <p className={styles.error} role="alert">{detail.error} <button className={styles.quiet} onClick={() => setRefresh(n => n + 1)}>Coba lagi</button></p> : !detail.data ? <p role="status">Memuat rekaman personel…</p> : <section className={`${styles.section} ${styles.personnelDetail} ${styles.recordSurface}`}>
      <div className={styles.detailHeading}><div><h2>{detail.data.item.name}</h2><p>{detail.data.item.role || "Peran operasional belum ditinjau"} · <span className={styles.tag} data-state={detail.data.item.state}>{stateLabels[detail.data.item.state]}</span></p></div><div className={styles.actions}>{detail.data.item.documentId ? <Link className={styles.button} href={documentHref(detail.data.item.documentId)}>Buka bukti profil</Link> : <Link className={styles.button} href={sistuScopeHref("documents", params, { lab: lab.id, q: detail.data.item.name, year: "", subscope: "", measurement: "" })}>Cari dokumen terkait</Link>}<button className={styles.button} onClick={() => openPerson(detail.data!.item)}>Edit profil</button><button className={styles.primary} onClick={() => setForm("competence")}>Tambah rekaman kompetensi</button></div></div>
      <div role="tablist" aria-label="Bagian rekaman personel" className={styles.tabs}>{personnelTabs.map(([key, label], index) => <button role="tab" key={key} id={tabID + "-tab-" + key} tabIndex={tab === key ? 0 : -1} aria-controls={tabID + "-panel-" + key} aria-selected={tab === key} onKeyDown={event => { if (moveTab(event.key, index)) event.preventDefault(); }} onClick={() => setTab(key)}>{label}</button>)}</div>
      <div role="tabpanel" tabIndex={0} id={tabID + "-panel-profile"} aria-labelledby={tabID + "-tab-profile"} hidden={tab !== "profile"}>
        <dl className={styles.facts}><div><dt>Lingkup tercatat</dt><dd>{detail.data.item.fields.join(" · ") || "Belum ditinjau"}</dd></div><div><dt>Tahun sumber profil</dt><dd>{detail.data.item.year || "Belum tercantum"}</dd></div></dl>
        {detail.data.item.notes && <div className={styles.recordNote}><span>Catatan PIC</span><p>{detail.data.item.notes}</p></div>}
        <details className={styles.recordDisclosure}><summary>Sumber profil dan pembaruan</summary>
          <dl className={styles.facts}><div><dt>Pembaruan rekaman</dt><dd>{sistuDate(detail.data.item.updatedAt)}</dd></div><div className={styles.spanAll}><dt>Sumber profil</dt><dd>{detail.data.item.source || "Belum tercatat"}</dd></div></dl>
        </details>
        <p className={styles.recordHint}>Profil kerja tidak menetapkan keaktifan pegawai atau otorisasi teknis. Dokumen pribadi dan penilaian hanya tersedia untuk pengelola lab.</p>
      </div>
      <div role="tabpanel" tabIndex={0} id={tabID + "-panel-competence"} aria-labelledby={tabID + "-tab-competence"} hidden={tab !== "competence"}>{detail.data.competence.length ? detail.data.competence.map(c => <article className={styles.record} key={c.id}><h3>{competenceLabels[c.kind]} <span className={styles.tag} data-state={c.state}>{stateLabels[c.state]}</span></h3><strong>{c.title}</strong><dl className={styles.facts}><div><dt>Lingkup / rentang</dt><dd>{c.field}</dd></div><div><dt>Tanggal / periode sumber</dt><dd>{c.date || c.year ? sistuDate(c.date, c.year) : c.period || "Belum tercantum"}{c.period && (c.date || c.year) ? " · " + c.period : ""}</dd></div><div><dt>Hasil yang dilaporkan</dt><dd>{c.result || "Belum dicatat"}</dd></div><div><dt>Penilai / evaluator tercatat</dt><dd>{c.evaluator || "Belum dicatat"}</dd></div>{c.validUntil && <div><dt>Berlaku sampai menurut bukti</dt><dd>{sistuDate(c.validUntil)}</dd></div>}</dl>{c.documentId && <Link href={documentHref(c.documentId)}>Buka bukti sumber →</Link>}</article>) : <p className={styles.empty}>Belum ada rekaman evaluasi atau pengembangan. Tambahkan hasil dan bukti yang tersedia.</p>}<p className={styles.recordHint}>Perbaikan dicatat sebagai rekaman baru. Status “Dicatat” tidak menggantikan keputusan penilai atau pengesahan pada bukti.</p></div>
      <div role="tabpanel" tabIndex={0} id={tabID + "-panel-evidence"} aria-labelledby={tabID + "-tab-evidence"} hidden={tab !== "evidence"}>{detail.data.item.documentId && <p><Link href={documentHref(detail.data.item.documentId)}>Bukti sumber profil →</Link></p>}<h3>Riwayat pencatatan</h3><ol className={styles.history}>{detail.data.history.map(h => <li key={h.id}><details><summary><strong>{h.kind === "COMPETENCE_RECORDED" ? "Rekaman kompetensi ditambahkan" : h.kind === "SOURCE_IMPORTED" ? "Draf sumber diimpor" : "Profil diperbarui"}</strong><span>{sistuDate(h.recordedAt)} · {h.actor} · revisi {h.revision}</span></summary><p className={styles.note}>{String(h.snapshot.source || h.snapshot.sourceId || "Riwayat rekaman tersimpan")}</p>{!!h.snapshot.name && <p>Nama: {String(h.snapshot.name)}</p>}{!!h.snapshot.notes && <p>{String(h.snapshot.notes)}</p>}</details></li>)}</ol></div>
    </section>}</> : <>
      <WorkspaceRegister title="Daftar personel" count={list.data ? items.length : undefined}
        description="Profil operasional dan rekaman kompetensi yang dapat ditinjau."
        actions={<><button className={styles.button} onClick={download}><Download size={15} aria-hidden="true" />Unduh Excel</button><button className={styles.primary} onClick={() => openPerson()}><Plus size={15} aria-hidden="true" />Tambah personel</button></>}
        filters={<form className={styles.registerFilters} key={params.toString()} onSubmit={event => {
          event.preventDefault();
          navigate({ q: String(new FormData(event.currentTarget).get("q") || "").trim(), p: "" });
        }}>
          <SistuSearch label="Cari personel"><input type="search" name="q" defaultValue={q} maxLength={200} placeholder="Nama atau peran operasional" /></SistuSearch>
          <label>Status<select value={state} onChange={event => navigate({ state: event.target.value, p: "" })}><option value="">Belum diarsipkan</option>{Object.entries(stateLabels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
          <label>Lingkup tercatat<select value={field} onChange={event => navigate({ field: event.target.value, p: "" })}><option value="">Semua lingkup</option>{[...new Set(list.data?.items.flatMap(item => item.fields) ?? [])].map(value => <option key={value}>{value}</option>)}</select></label>
          <SistuActiveFilters values={[q && `Pencarian: ${q}`, state && `Status: ${stateLabels[state] || state}`, field && `Lingkup: ${field}`]} onReset={() => navigate({ q: "", state: "", field: "", p: "" })} />
        </form>}>
      {list.error ? <p role="alert" className={styles.error}>{list.error} <button className={styles.quiet} onClick={() => setRefresh(n => n + 1)}>Coba lagi</button></p> : !list.data ? <p role="status">Memuat personel…</p> : <div ref={registerRef} className={styles.registerAnchor}><SistuPager page={page} total={items.length} position="top" label="Halaman personel" onChange={changePage} /><table className={`${styles.table} ${styles.personnelTable}`}><thead><tr><th scope="col">Nama &amp; peran</th><th scope="col">Lingkup tercatat</th><th scope="col">Status &amp; kompetensi</th><th scope="col">Pembaruan / tahun sumber</th><th scope="col">Aksi</th></tr></thead><tbody>{items.slice((page - 1) * 20, page * 20).map(p => <tr key={p.id}><td><strong>{p.name}</strong><small>{p.role || "Peran belum ditinjau"}</small></td><td data-label="Lingkup">{p.fields.join(" · ") || "Belum ditinjau"}</td><td data-label="Rekaman"><span><span className={styles.tag} data-state={p.state}>{stateLabels[p.state]}</span><small>{p.competenceCount} rekaman kompetensi</small></span></td><td data-label="Pembaruan">{sistuDate(p.updatedAt)}<small>Sumber: {p.year || "tahun belum tercantum"}</small></td><td><div className={styles.rowActions}><Link href={href({ person: p.id })}>Rincian</Link><button className={styles.quiet} onClick={() => openPerson(p)}>Edit</button></div></td></tr>)}</tbody></table>{!items.length && <p className={styles.empty}>Belum ada profil pada filter ini.</p>}<SistuPager page={page} total={items.length} label="Halaman personel" onChange={changePage} /><footer><p className={styles.sourceNote}>Identitas awal berasal dari arsip personel dan perlu ditinjau PIC. Draf tidak dihitung sebagai pegawai aktif atau personel yang telah diotorisasi.</p></footer></div>}
      </WorkspaceRegister>
    </>}
    {form && <PersonnelForm key={form + (editing?.id || id)} type={form} person={form === "competence" ? detail.data?.item : editing} lab={lab} documents={documents} onClose={() => setForm(null)} onSaved={saved => { setForm(null); setRefresh(n => n + 1); setNotice("Rekaman tersimpan beserta riwayatnya."); if (form === "person") navigate({ person: saved }); else setTab("competence"); }} />}
  </>;
}

function PersonnelForm({ type, person, lab, documents, onClose, onSaved }: { type: "person" | "competence"; person?: Personnel; lab: SistuLab; documents: LabDocument[]; onClose: () => void; onSaved: (id: string) => void }) {
  const [busy, setBusy] = useState(false), [error, setError] = useState(""), [state, setState] = useState(person && type === "person" ? person.state : "DRAFT"), [precision, setPrecision] = useState("unknown");
  const retry = useRef({ body: "", id: crypto.randomUUID() });
  const { markChanged, requestClose } = useSistuFormGuard(onClose);
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault(); if (busy) return; const data = new FormData(e.currentTarget), get = (name: string) => String(data.get(name) || "").trim();
    const input: Record<string, unknown> = { laboratoryId: lab.id, revision: person?.revision ?? 0, state, source: get("source"), documentId: get("documentId") };
    if (type === "person") Object.assign(input, { name: get("name"), role: get("role"), year: Number(get("year")) || 0, fields: data.getAll("fields").map(String), notes: get("notes") });
    else Object.assign(input, { kind: get("kind"), title: get("title"), field: get("field"), period: get("period"), date: get("date"), year: Number(get("year")) || 0, validUntil: get("validUntil"), result: get("result"), evaluator: get("evaluator") });
    const serialized = JSON.stringify(input); if (retry.current.body !== serialized) retry.current = { body: serialized, id: crypto.randomUUID() };
    setBusy(true); setError("");
    try { const path = "/api/sistu/personnel" + (person ? "/" + person.id : "") + (type === "competence" ? "/competence" : ""); const response = await apiFetch(path, { method: type === "person" && person ? "PUT" : "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify({ ...input, requestId: retry.current.id }) }); const body = await response.json(); if (!response.ok) throw new Error(body.error || "Belum tersimpan."); onSaved(body.id); }
    catch (cause) { setError(cause instanceof Error ? cause.message : "Belum tersimpan."); } finally { setBusy(false); }
  }
  return <SistuModal title={type === "competence" ? "Tambah rekaman kompetensi" : person ? "Edit profil operasional" : "Tambah personel"} busy={busy} onClose={requestClose} className={styles.editorDialog}>
    <form className={`${styles.form} ${styles.editorForm}`} onSubmit={submit} onChangeCapture={markChanged}>
      <div className={styles.editorFields} data-editor-scroll><fieldset disabled={busy} className={styles.editorControls}>
        {type === "person" ? <SistuFormSection title="Profil personel" description="Catat nama, peran, dan lingkup yang sudah diketahui.">
          <div className={styles.formGrid}><label><span>Nama personel<RequiredField /></span><input name="name" defaultValue={person?.name} maxLength={240} required /></label><label>Peran operasional tercatat<input name="role" defaultValue={person?.role} maxLength={240} placeholder="Kosong jika belum ditinjau" /></label></div>
          <fieldset className={`${styles.fields} ${styles.scopeChoices}`}><legend>Lingkup yang tercatat</legend><div className={styles.checkboxes}>{[...new Set([...(lab.code === "SNSU-MASSA" ? massaFields : [lab.name]), ...person?.fields ?? []])].map(f => <label key={f}><input type="checkbox" name="fields" value={f} defaultChecked={person?.fields.includes(f)} />{f}</label>)}</div></fieldset>
        </SistuFormSection> : <>
          <p className={styles.formContext}>Personel: <strong>{person?.name}</strong></p>
          <SistuFormSection title="Kegiatan dan hasil">
            <div className={styles.formGrid}>
              <label>Jenis rekaman<select name="kind">{Object.entries(competenceLabels).map(([k, v]) => <option key={k} value={k}>{v}</option>)}</select></label>
              <label><span>Judul / kegiatan<RequiredField /></span><input name="title" required maxLength={240} /></label>
              <label className={styles.spanAll}><span>Lingkup dan rentang sesuai bukti<RequiredField /></span><input name="field" required maxLength={240} /></label>
              <label>Penilai / evaluator sesuai bukti<input name="evaluator" maxLength={240} /></label>
              <label className={styles.spanAll}><span>Hasil / rekomendasi yang dilaporkan{state === "RECORDED" && <RequiredField />}</span><textarea name="result" maxLength={4000} required={state === "RECORDED"} /></label>
            </div>
          </SistuFormSection>
          <SistuFormSection title="Waktu kegiatan" description="Pilih tanggal lengkap atau tahun saja sesuai bukti.">
            <div className={styles.formGrid}><label>Periode sumber<input name="period" maxLength={120} placeholder="Contoh: TW1 2026" /></label><label>Tanggal yang diketahui<select value={precision} onChange={e => setPrecision(e.target.value)}><option value="unknown">Belum dicantumkan</option><option value="date">Tanggal lengkap</option><option value="year">Tahun saja</option></select></label>{precision === "date" && <label>Tanggal rekaman<input name="date" type="date" required min="1900-01-01" max="2200-12-31" /></label>}{precision === "year" && <label>Tahun rekaman<input name="year" type="number" min="1900" max="2200" required /></label>}<label>Berlaku sampai, jika ada<input name="validUntil" type="date" min="1900-01-01" max="2200-12-31" /></label></div>
          </SistuFormSection>
        </>}
        <SistuFormSection title="Status dan bukti sumber">
          <div className={styles.formGrid}>
            <label>Status rekaman<select value={state} onChange={e => setState(e.target.value as typeof state)}>{Object.entries(stateLabels).filter(([k]) => type === "person" || k !== "ARCHIVED").map(([k, v]) => <option key={k} value={k}>{v}</option>)}</select><small>“Dicatat” tidak berarti sudah mendapat otorisasi teknis.</small></label>
            {type === "person" && <label>Tahun sumber profil<input name="year" type="number" min="1900" max="2200" defaultValue={person?.year || ""} /></label>}
            <SistuDocumentPicker documents={documents} initialValue={type === "person" ? person?.documentId : ""} />
            <label className={styles.spanAll}><span>Referensi sumber<RequiredField /></span><input name="source" required maxLength={2000} defaultValue={type === "person" ? person?.source : ""} placeholder="Nama dokumen dan halaman / bagian yang relevan" /><small>Nama dokumen dan halaman/bagian yang mendukung rekaman ini. Pilihan di atas menautkan berkasnya.</small></label>
            {type === "person" && <label className={styles.spanAll}>{state === "ARCHIVED" ? "Alasan pengarsipan" : "Catatan PIC"}<textarea name="notes" required={state === "ARCHIVED"} defaultValue={person?.notes} maxLength={4000} rows={2} /></label>}
          </div>
        </SistuFormSection>
      </fieldset></div>
      <div className={styles.editorFooter} data-editor-footer>{error && <p className={styles.error} role="alert">{error}</p>}<div className={styles.formFooter}><button type="button" disabled={busy} className={styles.button} onClick={requestClose}>Batal</button><button disabled={busy} className={styles.primary}>{busy ? "Menyimpan…" : "Simpan rekaman"}</button></div></div>
    </form>
  </SistuModal>;
}

"use client";

import { useRef, useState, type FormEvent } from "react";
import { apiFetch } from "../lib/portal-api";
import { mappingChoices, mappingKinds, mappingStates, scopeOptions, type MappingKind, type MappingState, type SubscopeMapping, type SubscopeMappings, type SubscopeOption } from "../lib/sistu-subscopes";
import { useSistuRequest } from "../lib/use-sistu";
import SistuModal from "./SistuModal";
import styles from "./sistu.module.css";
import { SistuActiveFilters } from "./SistuRegisterFilters";
import { registerPagination } from "../lib/sistu-register";
import { SistuPager, useSistuRegisterFocus } from "./SistuRegisterNavigation";

export default function SistuSubscopeMappings({ lab, options, onSaved }: { lab: string; options: SubscopeOption[]; onSaved?: () => void }) {
  const [kind, setKind] = useState<MappingKind>("CATALOG"), [state, setState] = useState<MappingState | "">(""), [q, setQ] = useState(""), [page, setPage] = useState(1), [refresh, setRefresh] = useState(0), [editing, setEditing] = useState<SubscopeMapping | null>(null), [notice, setNotice] = useState("");
  const query = new URLSearchParams({ lab, kind, state, q });
  const { data, error } = useSistuRequest<SubscopeMappings>("/api/sistu/subscopes/mappings?" + query, refresh);
  const items = data?.items || [];
  const { page: currentPage } = registerPagination(page, items.length);
  const { anchor: registerRef, requestPageFocus } = useSistuRegisterFocus(currentPage, Boolean(data), query.toString());
  function changePage(next: number) { requestPageFocus(next); setPage(next); }
  function title(codes: string[], measurement = false) {
    return codes.map(code => measurement ? options.flatMap(o => o.measurements).find(o => o.code === code)?.name || code : options.find(o => o.laboratoryId === lab && o.code === code)?.name || code).join(" · ");
  }
  function saved() { setEditing(null); setRefresh(n => n + 1); setNotice("Pemetaan tersimpan beserta riwayatnya. Status teknis rekaman tetap mengikuti bukti sumber."); onSaved?.(); }
  return <section className={styles.subscopeMappingPanel} aria-label="Kelola pemetaan sublingkup">
    <div className={styles.sectionHead}><h3>Kelola pemetaan sublingkup</h3><span className={styles.note}>Khusus pengelola lab</span></div>
    <p className={styles.note}>Tinjau lingkup berdasarkan identitas dan bukti sumber. Pemetaan menghubungkan data pelaporan; tidak mengubah keputusan teknis atau status akreditasi.</p>
    {notice && <p role="status" className={styles.notice}>{notice}</p>}
    <form className={styles.toolbar} key={lab + kind + state + q} onSubmit={e => { e.preventDefault(); setQ(String(new FormData(e.currentTarget).get("q") || "").trim()); setPage(1); }}><div className={styles.filters}>
      <label>Jenis sumber<select value={kind} onChange={e => { setKind(e.target.value as MappingKind); setPage(1); }}>{Object.entries(mappingKinds).map(([code, name]) => <option key={code} value={code}>{name}</option>)}</select></label>
      <label>Status pemetaan<select value={state} onChange={e => { setState(e.target.value as MappingState | ""); setPage(1); }}><option value="">Semua status</option>{Object.entries(mappingStates).map(([code, name]) => <option key={code} value={code}>{name}</option>)}</select></label>
      <label>Cari sumber<input name="q" type="search" defaultValue={q} maxLength={200} placeholder="Nama atau kode sumber" /></label><button className={styles.button}>Cari</button>
      <SistuActiveFilters values={[q && `Pencarian: ${q}`, state && `Status: ${mappingStates[state] || state}`]} onReset={() => { setQ(""); setState(""); setPage(1); }} />
    </div></form>
    {error ? <p role="alert" className={styles.error}>{error}</p> : !data ? <p role="status">Memuat identitas sumber…</p> : <div ref={registerRef} className={styles.registerAnchor}>
      <p className={styles.note}>{items.length} dari {data.total} identitas ditampilkan. Pencarian diterapkan sebelum batas hasil; persempit kata kunci untuk menemukan sumber lain.</p>
      <SistuPager page={currentPage} total={items.length} position="top" label="Halaman pemetaan sumber" onChange={changePage} />
      <p className={styles.tableScrollHint}>Geser tabel ke kanan untuk melihat status dan aksi pemetaan.</p>
      <div className={styles.subscopeTableWrap} tabIndex={0} role="region" aria-label="Tabel pemetaan sumber, dapat digeser mendatar"><table className={styles.subscopeTable + " " + styles.mappingTable}><thead><tr><th scope="col">Identitas sumber</th><th scope="col">Lingkup pada sumber</th><th scope="col">Pemetaan pelaporan</th><th scope="col">Status</th><th scope="col">Aksi</th></tr></thead><tbody>{items.slice((currentPage - 1) * 20, currentPage * 20).map(item => <tr key={item.kind + item.id}><th scope="row">{item.title}<small>{mappingKinds[item.kind]} · revisi pemetaan {item.revision}</small></th><td>{item.fields.join(" · ") || "Belum dicantumkan"}</td><td>{title(item.subscopes) || "Belum dipetakan"}{item.measurements.length > 0 && <small>{title(item.measurements, true)}</small>}</td><td>{mappingStates[item.state] || item.state}</td><td><button className={styles.quiet} onClick={() => setEditing(item)}>Tinjau</button></td></tr>)}</tbody></table></div>
      {!items.length && <p className={styles.empty}>Tidak ada identitas yang cocok dengan pilihan ini.</p>}
      <SistuPager page={currentPage} total={items.length} label="Halaman pemetaan sumber" onChange={changePage} />
    </div>}
    {editing && <MappingForm key={editing.kind + editing.id + editing.revision} item={editing} options={data?.options || options} onClose={() => { setEditing(null); setRefresh(n => n + 1); }} onSaved={saved} />}
  </section>;
}

function MappingForm({ item, options, onClose, onSaved }: { item: SubscopeMapping; options: SubscopeOption[]; onClose: () => void; onSaved: () => void }) {
  const [state, setState] = useState<MappingState>(item.state), [groups, setGroups] = useState(item.subscopes), [measurements, setMeasurements] = useState(item.measurements), [busy, setBusy] = useState(false), [error, setError] = useState("");
  const retry = useRef({ body: "", id: crypto.randomUUID() }), choices = scopeOptions(options, item.laboratoryId);
  function group(code: string, checked: boolean) { const next = checked ? item.kind === "CATALOG" ? [code] : [...groups, code] : groups.filter(g => g !== code); const valid = mappingChoices(options, item.laboratoryId, next, measurements); setGroups(valid.subscopes); setMeasurements(valid.measurements); }
  function detail(parent: string, code: string, checked: boolean) { if (checked && !groups.includes(parent)) setGroups(item.kind === "CATALOG" ? [parent] : [...groups, parent]); setMeasurements(checked ? item.kind === "CATALOG" ? [code] : [...measurements, code] : measurements.filter(d => d !== code)); }
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault(); if (busy) return;
    const form = new FormData(e.currentTarget), valid = mappingChoices(options, item.laboratoryId, groups, measurements);
    if (state === "MAPPED" && !valid.subscopes.length) { setError("Pilih paling sedikit satu sublingkup yang didukung sumber."); return; }
    const input = { laboratoryId: item.laboratoryId, revision: item.revision, kind: item.kind, state,
      subscopes: state === "MAPPED" ? valid.subscopes : [], measurements: state === "MAPPED" ? valid.measurements : [],
      basis: String(form.get("basis") || "").trim(), source: String(form.get("source") || "").trim() };
    const serialized = JSON.stringify(input); if (retry.current.body !== serialized) retry.current = { body: serialized, id: crypto.randomUUID() };
    setError(""); setBusy(true);
    try { const response = await apiFetch("/api/sistu/subscopes/mappings/" + encodeURIComponent(item.id), { method: "PUT", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "sistu" }, body: JSON.stringify({ ...input, requestId: retry.current.id }) }); const body = await response.json(); if (!response.ok) throw new Error(body.error || "Pemetaan belum dapat disimpan."); onSaved(); }
    catch (e) { setError(e instanceof Error ? e.message : "Pemetaan belum dapat disimpan."); } finally { setBusy(false); }
  }
  return <SistuModal title="Tinjau pemetaan sublingkup" busy={busy} onClose={onClose}><form className={styles.form} onSubmit={submit}><fieldset className={styles.fields} disabled={busy}>
    <p><strong>{item.title}</strong><small className={styles.note}>{mappingKinds[item.kind]} · label sumber: {item.fields.join(" · ") || "belum dicantumkan"}</small></p>
    <div className={styles.formGrid}><label className={styles.spanAll}>Status pemetaan<select value={state} onChange={e => setState(e.target.value as MappingState)}>{Object.entries(mappingStates).map(([code, name]) => <option key={code} value={code}>{name}</option>)}</select></label>
      {state === "MAPPED" && <fieldset className={styles.fields + " " + styles.spanAll}><legend>Sublingkup dan detail yang didukung bukti</legend>{choices.length ? choices.map(o => <div key={o.code} className={styles.subscopeChoice}><label><input type="checkbox" checked={groups.includes(o.code)} onChange={e => group(o.code, e.target.checked)} />{o.name}</label><div>{o.measurements.map(m => <label key={m.code}><input type="checkbox" checked={measurements.includes(m.code)} onChange={e => detail(o.code, m.code, e.target.checked)} />{m.name}</label>)}</div></div>) : <p className={styles.empty}>Kamus sublingkup lab belum tersedia. Gunakan status belum terpetakan sampai kamusnya ditetapkan.</p>}<p className={styles.note}>Detail pengukuran boleh kosong jika bukti baru menyatakan kelompok induknya. Pilih lebih dari satu lingkup hanya bila sumber mendukung penggunaan bersama.</p></fieldset>}
      <label className={styles.spanAll}>Dasar / alasan peninjauan<textarea name="basis" required maxLength={2000} defaultValue={item.basis} placeholder="Jelaskan hubungan objek atau rekaman ini dengan sublingkup yang dipilih." /></label>
      <label className={styles.spanAll}>Referensi sumber<input name="source" required maxLength={2000} defaultValue={item.source} placeholder="Dokumen, identitas katalog, halaman atau bagian yang relevan" /></label>
    </div><p className={styles.sourceNote}>Penyimpanan menambah riwayat pemetaan. Isi sumber, status DRAFT/PROPOSED, keputusan CMC dan pengesahan teknis tetap mengikuti proses masing-masing.</p>
    {error && <p role="alert" className={styles.error}>{error}</p>}
  </fieldset><div className={styles.formFooter}><button type="button" className={styles.button} disabled={busy} onClick={onClose}>Batal</button><button className={styles.primary} disabled={busy || state === "MAPPED" && !choices.length}>{busy ? "Menyimpan…" : "Simpan pemetaan"}</button></div></form></SistuModal>;
}

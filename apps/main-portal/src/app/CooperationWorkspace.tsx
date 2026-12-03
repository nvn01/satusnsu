"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { cooperationKinds, cooperationScopes, cooperationState, cooperationStatus, cooperationMatchesQuery, type CooperationKind, type CooperationRecord, type CooperationScope } from "../lib/cooperation";
import { usePortalAccount } from "./PortalAccount";
import CooperationEditor from "./CooperationEditor";
import { useAkipResource } from "./AkipShared";
import Link, { useRouter, useSearchParams } from "./PortalRouting";
import styles from "./cooperation.module.css";

const registerPath = "/cooperation/manage";
const recordID = /^[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;
const kinds = Object.keys(cooperationKinds) as CooperationKind[];
const scopes = Object.keys(cooperationScopes) as CooperationScope[];
const states = ["DRAFT", "RECORDED", "ARCHIVED"];
const directorates = { SNSU_MRB: "mrb", SNSU_TK: "tk", SNSU: "snsu" };

function CooperationDetails({ id, directorate, refresh, canEdit, onClose, onEdit }: {
  id: string;
  directorate: string;
  refresh: number;
  canEdit: boolean;
  onClose: () => void;
  onEdit: (record: CooperationRecord) => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const query = directorate ? "?" + new URLSearchParams({ directorate }) : "";
  const detail = useAkipResource<{ record: CooperationRecord; history: CooperationRecord["current"][] }>(`/api/cooperation/records/${id}${query}`, refresh);
  const record = detail.data?.record;
  const history = detail.data?.history ?? [];
  useEffect(() => {
    const dialog = ref.current;
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    dialog?.showModal();
    return () => {
      dialog?.close();
      if (previous?.isConnected) previous.focus({ preventScroll: true });
    };
  }, []);
  const d = record?.current.data;
  const optionalFields: [string, string | undefined][] = [
    ["Mitra", d?.partner], ["Organisasi", d?.organization], ["Komite / peran", d?.committee],
    ["Nama pada sumber", d?.person], ["Nomor", d?.number], ["Nomor mitra", d?.partnerNumber], ["PIC kegiatan", d?.pic],
  ];
  const fields: [string, string][] = d && record ? [
    ["Jenis", cooperationKinds[record.kind]], ["Cakupan", cooperationScopes[record.scope]],
    ["Tahap", cooperationStatus(record.kind, d.status)], ["Pencatatan", cooperationState(d.state)],
    ...optionalFields.filter((entry): entry is [string, string] => Boolean(entry[1])),
    ["Tanggal awal", d.startsOn || "Belum tercatat"], ["Tanggal akhir", d.endsOn || "Belum tercatat"],
    ["Jangka waktu", d.termMonths ? `${d.termMonths} bulan sejak tanggal awal` : "Belum tercatat"],
    ["Tahun sumber", d.year ? String(d.year) : "Belum tercatat"], ["Tanggal konfirmasi", d.confirmedOn || "Belum tercatat"],
    ["Hasil", d.result || "Belum tercatat"], ["Sumber", d.source], ["Catatan", d.notes || "—"],
  ] : [];
  return <dialog className={styles.dialog} ref={ref} onCancel={event => { event.preventDefault(); onClose(); }} aria-labelledby="cooperation-detail-title">
    <div className={styles.dialogHead}><div>
      {record && <p className={styles.subtle}>{cooperationKinds[record.kind]} · revisi {record.revision}</p>}
      <h2 id="cooperation-detail-title">{d?.title || "Rincian kerja sama"}</h2>
    </div><button type="button" aria-label="Tutup rincian" onClick={onClose}>×</button></div>
    {detail.error && <p role="alert" className={styles.error}>{detail.error}</p>}
    {detail.busy && !record && <p role="status">Memuat rincian…</p>}
    {record && <>
      <button type="button" disabled={!canEdit} onClick={() => onEdit(record)}>Edit / arsipkan</button>
      <dl className={styles.detailGrid}>{fields.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value}</dd></div>)}</dl>
      <details><summary>Riwayat dan bukti · {history.length} versi</summary>{history.map(v => <section key={v.id} className={styles.version}>
        <h3>Revisi {v.sequence} · {cooperationState(v.data.state)}</h3><p className={styles.subtle}>{new Date(v.recordedAt).toLocaleString("id-ID")} · {v.actor}</p>
        <p>{v.reason}</p><p className={styles.subtle}>{v.data.title} · {cooperationStatus(record.kind, v.data.status)}</p>
        {v.data.notes && <p className={styles.subtle}>{v.data.notes}</p>}
        {v.proofs.length ? v.proofs.map(p => <div key={p.id} className={styles.proof}><a href={`/api/cooperation/files/${p.id}`} download>{p.name}</a><span>{p.reference}</span><code>SHA256 {p.checksum}</code></div>) : <p className={styles.subtle}>Tidak ada bukti berkas pada versi ini.</p>}
      </section>)}</details>
    </>}
  </dialog>;
}

export default function CooperationWorkspace() {
  const { user } = usePortalAccount();
  const params = useSearchParams(), router = useRouter();
  const [reload, setReload] = useState(0), [message, setMessage] = useState("");
  const [draft, setDraft] = useState<{ register: string; record: CooperationRecord | "new" } | null>(null);
  const requestedKind = params.get("kind") as CooperationKind | null;
  const kind = requestedKind && kinds.includes(requestedKind) ? requestedKind : "AGREEMENT";
  const allowedScopes: CooperationScope[] = user?.role === "cooperation_mrb" ? ["SNSU_MRB"] : user?.role === "cooperation_tk" ? ["SNSU_TK"] : scopes;
  const requestedScope = params.get("scope") as CooperationScope | null;
  const scope = requestedScope && allowedScopes.includes(requestedScope) ? requestedScope : "";
  const invalidScope = Boolean(requestedScope && !scope);
  const requestedState = params.get("state") || "";
  const state = states.includes(requestedState) ? requestedState : "";
  const search = (params.get("q") || "").slice(0, 200);
  const requestedPage = params.get("p") || "";
  const page = /^[1-9]\d{0,5}$/.test(requestedPage) ? Number(requestedPage) : 1;
  const id = params.get("record") || "";
  const selected = recordID.test(id) ? id : "";
  const editorKey = params.toString();
  const editing = draft?.register === editorKey ? draft.record : null;
  const list = useAkipResource<{ items: CooperationRecord[]; editable: boolean }>(user?.profile === "cooperation" && !invalidScope ? "/api/cooperation/records?state=ALL" : null, reload);
  const records = list.data?.items;
  const filtered = useMemo(() => (records ?? []).filter(r =>
    r.kind === kind && (!scope || r.scope === scope) && (state ? r.current.data.state === state : r.current.data.state !== "ARCHIVED") && cooperationMatchesQuery(r.current.data, search),
  ), [records, kind, scope, state, search]);
  const pages = Math.max(1, Math.ceil(filtered.length / 10));
  const currentPage = Math.min(page, pages), rows = filtered.slice((currentPage - 1) * 10, currentPage * 10);
  function destination(patch: Record<string, string> = {}) {
    const query = new URLSearchParams();
    const values = { kind: kind === "AGREEMENT" ? "" : kind, scope, state, q: search, p: page > 1 ? String(page) : "", ...patch };
    Object.entries(values).forEach(([key, value]) => { if (value) query.set(key, value); });
    return registerPath + (query.size ? "?" + query : "");
  }
  function navigate(patch: Record<string, string>) {
    setMessage("");
    router.push(destination(patch), { scroll: false });
  }
  function filter(key: string, value: string) { navigate({ [key]: value, p: "" }); }
  const directorate = scope ? directorates[scope] : "";
  const exportQuery = new URLSearchParams({ kind, state, q: search, ...(directorate ? { directorate } : {}) });
  if (invalidScope) return <section className={styles.page}>
    <h1>Register kerja sama</h1><p role="alert" className={styles.error}>Cakupan pada tautan ini tidak tersedia untuk akun Anda.</p>
    <Link href={destination({ p: "" })}>Buka register sesuai akses</Link>
  </section>;
  return <section className={styles.page} aria-busy={list.busy}>
    <div className={styles.header}><div><h2>Rekaman dan bukti</h2><p className={styles.subtle}>Perjanjian, representasi, kegiatan dan bukti dalam cakupan tim.</p></div>
      <div className={styles.controls}><a className={styles.button} href={`/api/cooperation/export?${exportQuery}`} download>Ekspor Excel</a>
        <button className={styles.primary} disabled={!list.data?.editable || list.busy} onClick={() => setDraft({ register: editorKey, record: "new" })}>+ Tambah {cooperationKinds[kind].toLowerCase()}</button>
      </div>
    </div>
    <div className={styles.tabs} aria-label="Jenis rekaman">{kinds.map(value => <button key={value} type="button" aria-pressed={kind === value} className={kind === value ? styles.active : ""} onClick={() => { if (value !== kind) filter("kind", value === "AGREEMENT" ? "" : value); }}>{cooperationKinds[value]}</button>)}</div>
    <div className={styles.tools}>
      <form className={styles.controls} onSubmit={event => { event.preventDefault(); const value = String(new FormData(event.currentTarget).get("q") || "").trim(); if (value !== search) filter("q", value); }}>
        <label className={styles.search}>Cari rekaman<input key={search} name="q" type="search" defaultValue={search} placeholder="Judul, mitra, komite atau sumber" maxLength={200} /></label>
        <button type="submit">Cari</button>
      </form>
      <div className={styles.controls}>
        {allowedScopes.length > 1 && <label>Cakupan<select value={scope} onChange={event => filter("scope", event.target.value)}><option value="">Seluruh akses</option>{allowedScopes.map(value => <option key={value} value={value}>{cooperationScopes[value]}</option>)}</select></label>}
        <label>Pencatatan<select value={state} onChange={event => filter("state", event.target.value)}><option value="">Belum diarsipkan</option><option value="DRAFT">Draf</option><option value="RECORDED">Dicatat</option><option value="ARCHIVED">Diarsipkan</option></select></label>
      </div>
    </div>
    {message && <p role="status" className={styles.note}>{message}</p>}
    {list.error ? <p role="alert" className={styles.error}>{list.error} <button onClick={() => setReload(n => n + 1)}>Muat ulang</button></p> : list.busy && !records ? <p role="status" className={styles.empty}>Memuat register…</p> : <>
      <p className={styles.subtle}>{filtered.length.toLocaleString("id-ID")} rekaman · satu baris per identitas terkini</p>
      {rows.length ? <table className={styles.table}><thead><tr><th scope="col">Rekaman</th><th scope="col">{kind === "REPRESENTATION" ? "Komite / organisasi" : "Mitra / cakupan"}</th><th scope="col">Tahap</th><th scope="col">Tahun</th><th scope="col">Aksi</th></tr></thead>
        <tbody>{rows.map(r => <tr key={r.id}>
          <td><strong className={styles.clamp}>{r.current.data.title}</strong><span className={styles.subtle}>{cooperationScopes[r.scope]}</span></td>
          <td>{kind === "REPRESENTATION" ? `${r.current.data.organization} · ${r.current.data.committee}` : r.current.data.partner || cooperationScopes[r.scope]}</td>
          <td><span>{cooperationStatus(r.kind, r.current.data.status)}</span><br /><span className={styles.badge}>{cooperationState(r.current.data.state)}</span></td>
          <td>{r.current.data.year || r.current.data.startsOn?.slice(0, 4) || "—"}</td>
          <td><Link href={destination({ record: r.id })} scroll={false} aria-label={`Rincian ${r.current.data.title}`}>Rincian</Link></td>
        </tr>)}</tbody></table> : <p className={styles.empty}>Belum ada rekaman pada pilihan ini. Gunakan Tambah untuk mencatat data beserta sumbernya.</p>}
      {pages > 1 && <div className={styles.pagination}><button disabled={currentPage === 1} onClick={() => navigate({ p: currentPage > 2 ? String(currentPage - 1) : "" })}>← Sebelumnya</button><span>Hal {currentPage} / {pages}</span><button disabled={currentPage === pages} onClick={() => navigate({ p: String(currentPage + 1) })}>Selanjutnya →</button></div>}
    </>}
    {selected && !editing && <CooperationDetails key={selected} id={selected} directorate={directorate} refresh={reload} canEdit={list.data?.editable === true} onClose={() => router.replace(destination(), { scroll: false })} onEdit={record => setDraft({ register: editorKey, record })} />}
    {editing && <CooperationEditor record={editing === "new" ? null : editing} kind={kind} records={records ?? []} initialScope={scope} onClose={() => setDraft(null)} onSaved={() => {
      setDraft(null); setReload(n => n + 1); setMessage("Rekaman tersimpan. Versi sebelumnya tetap tersedia dalam riwayat.");
    }} />}
    <details className={styles.sources}><summary>Cara membaca register</summary><p>Arsip dapat dipulihkan melalui Edit. Setiap penyimpanan menambah versi; file dan bukti lama tetap tersimpan. Draf bukan status keterlambatan, tidak layak atau tidak aktif. Perwakilan pada beberapa komite tetap memakai identitas orang yang sama.</p></details>
  </section>;
}

"use client";
import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import styles from "./cmc.module.css";

type Event = { id: string; revision: number; status: string; text: string; setsCurrent: boolean; actor: string | null; recordedAt: string; occurredAt: string | null; observedAsOf: string | null; sourceReference: string; notes: string | null };
type Record = { id: string; laboratoryId: string; title: string; identifier: string | null; localReference: string | null; submissionYear: number | null; revision: number; events: Event[] };
type Data = { records: Record[]; total: number; laboratories: { id: string; name: string; canEdit: boolean }[]; years: number[] };
const labels: { [key: string]: string } = { UNKNOWN: "Belum diketahui", TCQS_SUBMITTED: "Dokumen ke TCQS", RMO_SUBMITTED: "Diajukan ke RMO", UNDER_REVIEW: "Under review", JCRB_REVIEW: "Review JCRB", REVISION_REQUESTED: "Diminta revisi", PUBLISHED: "Published", WITHDRAWN: "Ditarik" };
const currentStatus = (record: Record) => record.events.findLast(event => event.setsCurrent);
const date = (value: string) => new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short", timeZone: "Asia/Jakarta" }).format(new Date(value));

export default function CmcWorkspace() {
  const [loaded, setLoaded] = useState<{ query: string; data: Data }>(), [error, setError] = useState(""), [refresh, setRefresh] = useState(0);
  const [year, setYear] = useState("0"), [search, setSearch] = useState(""), [query, setQuery] = useState("");
  const [selected, setSelected] = useState(""), [detail, setDetail] = useState<{ record: Record; canEdit: boolean }>(), [creating, setCreating] = useState(false);
  const [saving, setSaving] = useState(false), [saveError, setSaveError] = useState(""), [saved, setSaved] = useState(""), [conflict, setConflict] = useState("");
  const requestId = useRef<string | null>(null), formHeading = useRef<HTMLHeadingElement>(null);
  const params = new URLSearchParams({ year, q: query }), queryString = params.toString();
  const data = loaded?.query === queryString ? loaded.data : undefined;
  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/cmc?" + queryString, { credentials: "same-origin", cache: "no-store", signal: controller.signal }).then(async response => { if (response.status === 401) window.location.replace("/login"); const body = await response.json(); if (!response.ok) throw new Error(body.error); return body; }).then(body => { if (!controller.signal.aborted) { setLoaded({ query: queryString, data: body }); setError(""); } }).catch(cause => { if (!controller.signal.aborted) setError(cause.message); });
    return () => controller.abort();
  }, [queryString, refresh]);
  useEffect(() => {
    if (!selected) return;
    const controller = new AbortController();
    fetch("/api/cmc/" + encodeURIComponent(selected), { credentials: "same-origin", cache: "no-store", signal: controller.signal }).then(async response => { const body = await response.json(); if (!response.ok) throw new Error(body.error); return body; }).then(body => { if (!controller.signal.aborted) setDetail(body); }).catch(cause => { if (!controller.signal.aborted) setSaveError(cause.message); });
    return () => controller.abort();
  }, [selected, refresh]);
  useEffect(() => { if (detail || creating) formHeading.current?.focus(); }, [detail, creating]);
  const open = (id: string) => { setSelected(id); setDetail(undefined); setCreating(false); setConflict(""); setSaveError(""); setSaved(""); requestId.current = null; };
  const canCreate = data?.laboratories.some(lab => lab.canEdit), record = detail?.record;
  async function save(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault(); if (saving) return;
    const values = new FormData(event.currentTarget), get = (key: string) => String(values.get(key) ?? "");
    requestId.current ??= crypto.randomUUID();
    const payload = { requestId: requestId.current, expectedRevision: creating ? 0 : record?.revision, laboratoryId: creating ? get("laboratoryId") : "", title: creating ? get("title") : "", identifier: get("identifier"), localReference: creating ? get("localReference") : "", submissionKind: creating ? get("submissionKind") : "", submissionYear: creating ? Number(get("submissionYear")) : 0, submittedAt: creating ? get("submittedAt") : "", status: get("status"), statusText: labels[get("status")], setsCurrent: creating || values.has("setsCurrent"), occurredAt: get("occurredAt"), observedAsOf: get("observedAsOf"), sourceReference: get("sourceReference"), notes: get("notes") };
    setSaving(true); setSaveError(""); setSaved(""); setConflict("");
    try {
      const response = await fetch(creating ? "/api/cmc" : "/api/cmc/" + selected + "/events", { method: "POST", credentials: "same-origin", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "cmc" }, body: JSON.stringify(payload) });
      const body = await response.json(); if (!response.ok) { setConflict(body.existingId ?? ""); throw new Error(body.error ?? "Pembaruan belum tersimpan."); }
      requestId.current = null; setSaved("Pembaruan tersimpan beserta aktor dan bukti. Tahun pengajuan tetap mengikuti catatan asal."); setSelected(body.id); setCreating(false); setRefresh(value => value + 1);
    } catch (cause) { setSaveError(cause instanceof Error ? cause.message : "Pembaruan belum dapat disimpan. Coba lagi dengan isian yang sama."); }
    finally { setSaving(false); }
  }
  return <main className={styles.page}>
    <header><div><Link href="/">← Dasbor Laboratorium Massa</Link><h1>Pengajuan &amp; riwayat CMC</h1><p>Lanjutkan catatan yang sudah ada untuk perubahan status atau revisi lintas tahun.</p></div><a href={"/api/cmc/export?" + queryString} download>Ekspor pengajuan &amp; riwayat</a></header>
    <form className={styles.filters} onSubmit={event => { event.preventDefault(); setQuery(search); }}><label>Tahun pengajuan<select value={year} onChange={event => setYear(event.target.value)}><option value="0">Semua tahun</option>{data?.years.map(value => <option key={value} value={value}>{value}</option>)}</select></label><label>Cari catatan yang sudah ada<input type="search" placeholder="Judul, ID CMC atau referensi" value={search} maxLength={200} onChange={event => setSearch(event.target.value)} /></label><button type="submit">Cari</button>{canCreate && <button type="button" onClick={() => { setCreating(true); setSelected(""); setDetail(undefined); setSaveError(""); setConflict(""); requestId.current = null; }}>Catat pengajuan / versi baru</button>}</form>
    <p className={styles.note}>PIC hanya dapat memperbarui labnya. Pilih catatan lama terlebih dahulu; versi resmi yang berbeda boleh dicatat tersendiri dengan ID lengkap.</p>
    {error && <div role="alert"><p>{error}</p><button onClick={() => setRefresh(value => value + 1)}>Coba lagi</button></div>}
    {!data && !error && <p role="status">Memuat register CMC…</p>}
    {data && <section aria-label="Daftar CMC laboratorium"><h2>{data.total} catatan pengajuan</h2>{data.records.map(item => <article className={styles.item} key={item.id}><div><h3>{item.title}</h3><p>{item.identifier ?? "ID resmi belum dicantumkan"} · Tahun pengajuan {item.submissionYear ?? "belum diketahui"}</p><p>{labels[currentStatus(item)?.status ?? "UNKNOWN"]}</p></div><button type="button" aria-pressed={selected === item.id} onClick={() => open(item.id)}>Buka riwayat &amp; perbarui</button></article>)}{!data.records.length && <p>Tidak ada catatan pada filter ini. Gunakan semua tahun untuk mencari pengajuan yang dilanjutkan.</p>}{data.total > data.records.length && <p>Persempit pencarian untuk membuka catatan lain. Ekspor mencakup semua hasil pencarian.</p>}</section>}
    {selected && !record && <p role={saveError ? "alert" : "status"}>{saveError || "Memuat riwayat…"}</p>}
    {(creating || record) && <section className={styles.editor} aria-label="Pencatatan CMC"><h2 ref={formHeading} tabIndex={-1}>{creating ? "Catatan pengajuan / versi baru" : record?.title}</h2>{record && <><p>Tahun pengajuan {record.submissionYear ?? "belum diketahui"} · ID catatan tetap: {record.id}</p><ol className={styles.history}>{record.events.map(item => <li key={item.id}><strong>{labels[item.status]} · {item.text}</strong><p>{item.occurredAt ? "Tanggal kejadian " + item.occurredAt + " · " : "Tanggal kejadian belum diketahui · "}Dicatat {date(item.recordedAt)} · {item.actor ?? "Impor bukti sumber"}</p><p>Teramati pada sumber per {item.observedAsOf ?? "tanggal belum diketahui"}.</p><p>{item.sourceReference}</p>{item.notes && <p>{item.notes}</p>}</li>)}</ol></>}
      {(creating ? canCreate : detail?.canEdit) && <form key={(creating ? "create" : record?.id) + ":" + record?.revision} onSubmit={save} onChange={() => { requestId.current = null; setSaveError(""); setConflict(""); }}>
        <fieldset disabled={saving}><legend>{creating ? "Identitas dan bukti awal" : "Tambahkan pembaruan dengan bukti"}</legend><div className={styles.fields}>
          {creating && <><label>Laboratorium<select name="laboratoryId" required>{data?.laboratories.filter(lab => lab.canEdit).map(lab => <option value={lab.id} key={lab.id}>{lab.name}</option>)}</select></label><label>Judul CMC<input name="title" required maxLength={2000} /></label><label>Tahun pengajuan pada bukti<input name="submissionYear" type="number" required min={1950} max={2100} defaultValue={2026} /></label><label>Tanggal pengajuan lengkap, bila diketahui<input name="submittedAt" type="date" /></label><label>Jenis pengajuan<select name="submissionKind" defaultValue="UNKNOWN"><option value="UNKNOWN">Belum dijelaskan sumber</option><option value="NEW">CMC baru</option><option value="REVISION">Revisi / versi lanjutan</option></select></label><label>Nomor referensi pengajuan lokal<input name="localReference" maxLength={256} /><small>Wajib jika ID resmi belum ada. Gunakan nomor yang sama saat melanjutkan revisi.</small></label></>}
          <label>ID CMC resmi lengkap, jika tersedia<input name="identifier" defaultValue={record?.identifier ?? ""} readOnly={!!record?.identifier} maxLength={128} placeholder="APMP-M-ID-00000…-1" /><small>Akhiran versi dipertahankan. ID resmi yang sudah terhubung tidak ditimpa.</small></label>
          <label>Status yang tercatat<select name="status" defaultValue={creating ? "" : currentStatus(record!)?.status ?? "UNKNOWN"} required><option value="" disabled>Pilih status pada bukti</option>{Object.entries(labels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
          <label>Tanggal perubahan status, bila diketahui<input name="occurredAt" type="date" /></label><label>Status teramati pada sumber per, bila diketahui<input name="observedAsOf" type="date" /></label><label className={styles.full}>Referensi bukti<input name="sourceReference" required maxLength={2000} placeholder="Nomor dokumen, email, atau URL sumber" /></label><label className={styles.full}>Catatan pembaruan<textarea name="notes" rows={3} maxLength={4000} /></label>
        </div>{!creating && <label className={styles.check}><input type="checkbox" name="setsCurrent" defaultChecked /> Gunakan sebagai status terakhir. Matikan untuk menambahkan bukti lampau tanpa mengganti status terakhir.</label>}
        <p className={styles.note}>Pembaruan PIC berstatus dilaporkan. Waktu pencatatan dan akun pencatat disimpan otomatis, terpisah dari tanggal pada bukti.</p><button type="submit">{saving ? "Menyimpan…" : creating ? "Simpan catatan baru" : "Simpan pembaruan riwayat"}</button></fieldset>
      </form>}
      {saveError && <div role="alert"><p>{saveError}</p>{conflict && <button type="button" onClick={() => { if (conflict === selected) setRefresh(value => value + 1); else open(conflict); }}>Buka catatan yang sudah ada / muat ulang</button>}</div>}
      {saved && <p role="status">{saved}</p>}
    </section>}
  </main>;
}

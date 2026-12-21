"use client";

import Link from "./PortalRouting";
import { usePathname, useRouter, useSearchParams } from "./PortalRouting";
import { useEffect, useOptimistic, useState, useTransition } from "react";
import { Download } from "lucide-react";
import { documentVersionLabel, evidenceVersionLabel } from "../lib/document-presentation";
import {
  calibrationDue, conditionLabels, documentKinds, eventLabels,
  sistuDate, sourceHref, stateLabels, type AssetDetail, type DocumentDetail, type DocumentVersion,
  type SistuEvent,
} from "../lib/sistu";
import { maintenanceCostKinds } from "../lib/sistu-maintenance";
import { calibrationTypes, externalCalibrationStageLabel } from "../lib/sistu-calibration-workflow";
import { scheduleCost, schedulePeriod } from "../lib/recalibration-calendar";
import { sistuDownload } from "../lib/use-sistu";
import { Empty, Schedules, State } from "./SistuRecordSummary";
import styles from "./sistu.module.css";

// The new route mounts a different tablist. Carry only a keyboard request
// across that replacement, without focusing a tab on direct entry.
const tabFocus = new WeakMap<Document, { assetId: string; tab: string }>();

function SourceReference({ value }: { value: string }) {
  const url = value.match(/https:\/\/[^\s]+/)?.[0];
  const href = url ? sourceHref(url) : undefined;
  const summary = value.replace(url || /$^/, "").replace(/\b(?:SHA(?:-?256)?|checksum)\s*[:=]?\s*[0-9a-f]{64}\b/gi, "").replace(/\b[0-9a-f]{64}\b/gi, "").replace(/^[\s;·|:-]+|[\s;·|:-]+$/g, "").trim();
  const technical = Boolean(href) || /\b[0-9a-f]{64}\b/i.test(value);
  return technical ? <div className={styles.sourceReference}>{summary && <span>{summary}</span>}{href && <a href={href} target="_blank" rel="noopener noreferrer">Buka sumber ↗</a>}{value !== url && <details><summary>Rincian sumber</summary><p>{value}</p></details>}</div> : <>{value || "Belum tercatat"}</>;
}
type Fact = [string, string | number | null | undefined];

function Facts({ entries, notes }: { entries: Fact[]; notes?: string }) {
  return <dl className={styles.facts}>
    {entries.map(([label, value]) => <div key={label}>
      <dt>{label}</dt>
      <dd>{value === "" || value == null ? "Belum tercatat" : value}</dd>
    </div>)}
    {notes && <div className={styles.factNotes}><dt>Catatan</dt><dd>{notes}</dd></div>}
  </dl>;
}
function History({ events }: { events: SistuEvent[] }) {
  const labels: Record<string, string> = { name: "Nama alat", title: "Judul", assetCode: "Kode alat", manufacturer: "Pabrikan", model: "Model", serial: "Serial", range: "Rentang", unit: "Satuan", location: "Lokasi", function: "Fungsi / parameter", source: "Sumber", state: "Status rekaman", condition: "Kondisi tercatat", notes: "Catatan", fields: "Lingkup", calibratedAt: "Tanggal kalibrasi", calibratedYear: "Tahun kalibrasi", dueAt: "Tanggal jadwal", dueYear: "Tahun jadwal", dueText: "Teks jadwal sumber", certificate: "Sertifikat", provider: "Penyedia", result: "Hasil dilaporkan", documentId: "Dokumen terkait", versionLabel: "Versi sumber", sourceUrl: "Tautan sumber", checksum: "SHA256" };
  return <section className={styles.section}><h3>Riwayat pencatatan</h3>{events.length ? <ol className={styles.history}>{events.map(event => {
    const snapshot = event.snapshot.document && typeof event.snapshot.document === "object" ? { ...event.snapshot.document as Record<string, unknown>, checksum: event.snapshot.checksum } : event.snapshot;
    return <li key={event.id}><details><summary><strong>{eventLabels[event.kind] ?? event.kind}</strong><span>{sistuDate(event.recordedAt)} · {event.actor} · revisi {event.revision}</span></summary><Facts entries={Object.entries(labels).filter(([key]) => snapshot[key] !== undefined && snapshot[key] !== null && snapshot[key] !== "" && snapshot[key] !== 0).map(([key, label]) => [label, key === "state" ? stateLabels[String(snapshot[key])] : key === "condition" ? conditionLabels[String(snapshot[key])] : Array.isArray(snapshot[key]) ? (snapshot[key] as string[]).join(" · ") : String(snapshot[key])])} /></details></li>;
  })}</ol> : <p className={styles.muted}>Belum ada riwayat pencatatan.</p>}</section>;
}

export function EquipmentDetail({ detail, assetLinksEnabled, initialTab, back, documentHref, planHref, onEdit, onCalibration, onDocument, onLink }: { detail: AssetDetail; assetLinksEnabled: boolean; initialTab: string; back: string; documentHref: (id: string) => string; planHref: (id: string) => string; onEdit: () => void; onCalibration: () => void; onDocument: () => void; onLink: () => void }) {
  const a = detail.item;
  const relatedPlans = [...new Map((detail.relatedPlans || []).map(plan => [plan.id, plan])).values()];
  const router = useRouter(), pathname = usePathname(), params = useSearchParams();
  const current = ["identity", "calibration", "documents", "label"].includes(initialTab) ? initialTab : "identity";
  const [tab, selectTab] = useOptimistic(current);
  useEffect(() => {
    const requested = tabFocus.get(document);
    tabFocus.delete(document);
    if (requested?.assetId === a.id && requested.tab === current && document.activeElement === document.body) {
      document.getElementById("asset-tab-" + current)?.focus({ preventScroll: true });
    }
  }, [a.id, current]);
  // Tab routes replace this workspace. Until the new route owns the form,
  // opening an editor here would discard it when the navigation commits.
  const [changingTab, startTabTransition] = useTransition();
  function setTab(value: string, keyboard = false) {
    if (value === tab) return;
    if (keyboard) tabFocus.set(document, { assetId: a.id, tab: value });
    else tabFocus.delete(document);
    const next = new URLSearchParams(params);
    if (value === "identity") next.delete("tab");
    else next.set("tab", value);
    // The record already contains all four panels. Keep the routed URL and
    // authorization check, while displaying the selected panel immediately.
    startTabTransition(() => {
      selectTab(value);
      router.replace(pathname + "?" + next, { scroll: false });
    });
  }
  const assetTabs = [["identity", "Identitas"], ["calibration", "Kalibrasi"], ["documents", "Dokumen"], ["label", "Label"]];
  function moveTab(key: string, index: number) {
    const count = assetTabs.length;
    const next = key === "Home" ? 0 : key === "End" ? count - 1 :
      key === "ArrowRight" ? (index + 1) % count : key === "ArrowLeft" ? (index + count - 1) % count : -1;
    if (next < 0) return false;
    const target = assetTabs[next][0];
    document.getElementById("asset-tab-" + target)?.focus();
    setTab(target, true);
    return true;
  }
  function printLabel() {
    document.body.classList.add("sistu-print-label");
    try { window.print(); } finally { document.body.classList.remove("sistu-print-label"); }
  }
  const make = [a.manufacturer, a.model].filter(Boolean).join(" · ");
  return <>
    <Link className={styles.back} href={back}>← Kembali ke daftar alat</Link>
    <div className={`${styles.detailHeading} ${styles.assetHeading}`}>
      <div>
        <div className={styles.recordTitle}><h2>{a.name}</h2><State value={a.state} /></div>
        <p>{make || "Pabrikan dan model belum tercatat"} · {a.serial ? "SN " + a.serial : "Nomor seri belum tercatat"}</p>
      </div>
      {detail.canEdit && <div className={styles.actions}>
        <button className={styles.button} disabled={changingTab} onClick={onEdit}>Edit identitas</button>
        {a.state !== "ARCHIVED" && <button className={styles.primary} disabled={changingTab} onClick={onCalibration}>Catat kalibrasi</button>}
      </div>}
    </div>
    <div className={`${styles.tabs} ${styles.assetTabs}`} role="tablist" aria-busy={changingTab} aria-label="Rincian alat">
      {assetTabs.map(([key, label], index) => <button key={key} role="tab" id={"asset-tab-" + key}
        tabIndex={tab === key ? 0 : -1} aria-selected={tab === key} aria-controls={"asset-panel-" + key}
        onKeyDown={event => { if (moveTab(event.key, index)) event.preventDefault(); }}
        onBlur={event => { if (event.relatedTarget) tabFocus.delete(document); }}
        onClick={event => setTab(key, event.detail === 0)}>{label}</button>)}
    </div>
    <section className={`${styles.section} ${styles.assetPanel}`} role="tabpanel" tabIndex={0}
      id="asset-panel-identity" aria-labelledby="asset-tab-identity" hidden={tab !== "identity"}>
      <Facts entries={[
        ["Kode alat", a.assetCode], ["Kategori", a.category], ["Lingkup", a.fields.join(" · ")], ["Lokasi", a.location],
        ["Rentang pengukuran", a.range], ["Satuan", a.unit], ["Kondisi tercatat", conditionLabels[a.condition]],
      ]} notes={a.notes} />
      <div className={styles.source}><h4>Sumber identitas</h4><SourceReference value={a.source} /></div>
    </section>
    <section className={`${styles.section} ${styles.assetPanel}`} role="tabpanel" tabIndex={0}
      id="asset-panel-calibration" aria-labelledby="asset-tab-calibration" hidden={tab !== "calibration"}>
      <div className={styles.sectionHead}><h3>Catatan kalibrasi</h3></div>
      {detail.calibrations.length ? detail.calibrations.map(c => {
        const due = calibrationDue(c);
        const fields: Fact[] = [
          ["Tanggal / tahun kalibrasi", sistuDate(c.calibratedAt, c.calibratedYear)],
          ["Jadwal berikutnya", due], ["Penyedia", c.provider], ["Hasil yang dilaporkan", c.result],
        ];
        if (assetLinksEnabled) fields.unshift(["Jenis pelaksanaan", calibrationTypes[c.calibrationType || "UNKNOWN"]]);
        if (c.dueText?.trim() && c.dueText.trim() !== due.trim()) fields.push(["Keterangan jadwal sumber", c.dueText]);
        return <article className={styles.record} key={c.id}>
          <h4>{c.function ? c.function + " · " : ""}{c.certificate || "Nomor sertifikat belum tercatat"}
            <span className={styles.note}>Dicatat {sistuDate(c.recordedAt)}</span>
          </h4>
          <Facts entries={fields} notes={c.notes} />
          <div className={styles.source}><SourceReference value={c.source} /></div>
        </article>;
      }) : <Empty title="Belum ada catatan kalibrasi" text="Catat tanggal atau tahun yang diketahui, nomor sertifikat, dan sumbernya." />}
      <p className={styles.sourceNote}>Untuk mengoreksi data, tambahkan catatan baru. Riwayat tetap tersimpan. Tahun saja tidak menentukan tanggal atau hasil kalibrasi.</p>
      {assetLinksEnabled && <section className={styles.source} aria-label="Rencana rekalibrasi terkait"><h3>Rencana rekalibrasi terkait</h3>
        {relatedPlans.length ? <ul className={styles.reviewList}>{relatedPlans.map(plan => <li key={plan.id}><div><strong><Link href={planHref(plan.id)}>{plan.data.name}</Link></strong><p>{schedulePeriod({ ...plan.data, month: plan.data.recalibration?.month })} · {externalCalibrationStageLabel(plan.data.externalCalibration?.stage)}</p><p>Total aktual: {scheduleCost(plan.externalTotals?.actual ?? null)} · satu biaya pada rencana</p><p>Biaya sumber: {scheduleCost(plan.data.costRupiah)} · {maintenanceCostKinds[plan.data.costKind] || plan.data.costKind}</p>{plan.data.recalibration?.members?.some(member => member.assetId === a.id) && <p>Baris sumber terkait: {plan.data.recalibration.members.filter(member => member.assetId === a.id).map(member => member.name).join("; ")}</p>}<p>Versi {plan.revision} · {plan.data.source || "Sumber belum tercatat"}</p></div></li>)}</ul> : <p>Belum ada rencana rekalibrasi yang ditautkan ke alat ini.</p>}
        <p className={styles.note}>Tautan rencana menunjukkan jadwal yang tersimpan. Bukti pelaksanaan tetap pada catatan kalibrasi di atas.</p>
      </section>}
    </section>
    <section className={`${styles.section} ${styles.assetPanel}`} role="tabpanel" tabIndex={0}
      id="asset-panel-documents" aria-labelledby="asset-tab-documents" hidden={tab !== "documents"}>
      <div className={styles.sectionHead}><h3>Dokumen terkait</h3>
        {detail.canEdit && a.state !== "ARCHIVED" && <div className={styles.actions}>
          <button className={styles.button} disabled={changingTab} onClick={onLink}>Tautkan dokumen</button>
          <button className={styles.primary} disabled={changingTab} onClick={onDocument}>Tambah bukti</button>
        </div>}
      </div>
      {detail.documents.length ? <ul className={styles.reviewList}>{detail.documents.map(d => <li key={d.id}>
        <div><strong>{d.title}</strong><p>{documentKinds[d.kind]} · {d.latest?.label ? evidenceVersionLabel(d.latest.label) : "Versi belum dicantumkan"}</p></div>
        <Link href={documentHref(d.id)}>Rincian</Link>
      </li>)}</ul> : <Empty title="Belum ada bukti yang ditautkan" text="Gunakan dokumen dari katalog atau tambahkan bukti yang belum tersedia." />}
    </section>
    <section className={`${styles.section} ${styles.assetPanel}`} role="tabpanel" tabIndex={0}
      id="asset-panel-label" aria-labelledby="asset-tab-label" hidden={tab !== "label"}>
      <div className={styles.labelHeading}><h3>Label identitas dan jadwal</h3>
        <button className={styles.button} onClick={printLabel}>Cetak label</button>
      </div>
      <div className={styles.labelPrint} data-sistu-label>
        <small>SATU SNSU · {a.labName}</small><strong>{a.name}</strong>
        <p className={styles.labelCodes}>{a.assetCode && <span>{a.assetCode}</span>}<span>{a.serial ? "SN " + a.serial : "Nomor seri belum tercatat"}</span></p>
        <div>Jadwal kalibrasi · <Schedules asset={a} /></div>
        <p>{stateLabels[a.state]} · {conditionLabels[a.condition] || "Kondisi belum tercatat"}</p>
      </div>
      <p className={styles.note}>Label mengikuti rekaman alat. Pengesahan dan kelayakan teknis mengacu pada bukti yang berlaku.</p>
    </section>
    <History events={detail.history} />
  </>;
}

export function DocumentDetailView({ detail, versionId, back, assetHref, onEdit, onVersion }: { detail: DocumentDetail; versionId: string; back: string; assetHref: (id: string) => string; onEdit: () => void; onVersion: () => void }) {
  const d = detail.item;
  const [fileError, setFileError] = useState("");
  const chosen = versionId ? detail.versions.find(version => version.id === versionId) : detail.versions[0];
  const other = detail.versions.filter(version => version.id !== chosen?.id);
  function versionTitle(version: DocumentVersion) {
    const label = documentVersionLabel(version.label);
    return label === "Lihat riwayat versi" ? (version.hasFile ? "Salinan tersimpan" : "Versi sumber") : label;
  }
  async function download(version: DocumentVersion) {
    setFileError("");
    try {
      await sistuDownload("/api/sistu/documents/" + d.id + "/versions/" + version.id + "/file?" + new URLSearchParams({ lab: d.laboratoryId }), version.fileName || "bukti");
    } catch (cause) {
      setFileError(cause instanceof Error ? cause.message : "Unduhan gagal.");
    }
  }
  function versionDetails(version: DocumentVersion, featured = false) {
    const source = sourceHref(version.sourceUrl);
    return <>
      <p className={styles.note}>{version.fileName || "Nama berkas belum tercatat"} · Disimpan {sistuDate(version.recordedAt)}</p>
      <div className={styles.actions}>
        {version.hasFile && <button className={featured ? styles.primary : styles.button} onClick={() => void download(version)}><Download size={15} aria-hidden="true" />Unduh salinan</button>}
        {source && <a href={source} target="_blank" rel="noopener noreferrer">Buka sumber asli ↗</a>}
        {!version.hasFile && !source && <p className={styles.note}>Salinan dan tautan sumber belum tersedia.</p>}
      </div>
      <details className={styles.source}><summary>Rincian sumber &amp; identitas berkas</summary>
        <Facts entries={[["Label versi pada sumber", version.label], ["Tanggal / tahun dokumen", sistuDate(version.issuedAt, version.issuedYear)], ["Urutan penyimpanan", version.sequence], ["Sumber", version.source], ["SHA256", version.checksum]]} />
      </details>
    </>;
  }
  return <>
    <Link className={styles.back} href={back}>← Kembali ke {back.includes("view=folders") ? "folder sumber" : back.includes("view=sources") ? "pengelolaan sumber" : "katalog dokumen"}</Link>
    <div className={styles.detailHeading}>
      <div><h2>{d.title}</h2><p>{[documentKinds[d.kind], d.code, ...d.fields].filter(Boolean).join(" · ")} <State value={d.state} /></p></div>
      {detail.canEdit && <div className={styles.actions}><button className={styles.button} onClick={onEdit}>Edit identitas</button>{d.state !== "ARCHIVED" && <button className={styles.button} onClick={onVersion}>Tambah versi</button>}</div>}
    </div>
    {fileError && <p className={styles.error} role="alert">{fileError}</p>}
    {chosen ? <section className={styles.versionHero} aria-label="Versi dan bukti sumber">
      <h3>{versionTitle(chosen)}</h3>{versionDetails(chosen, true)}
    </section> : <p className={styles.empty}>{versionId ? "Versi pada tautan ini tidak tersedia. Versi lain dapat dibuka di bawah." : "Belum ada versi yang tersimpan."}</p>}
    {other.length > 0 && <details className={styles.section}><summary>Versi lainnya ({other.length})</summary>
      {other.map(version => <article className={styles.record} key={version.id}><h4>{versionTitle(version)}</h4>{versionDetails(version)}</article>)}
    </details>}
    {(d.notes || detail.assets.length > 0) && <section className={styles.section}>
      {d.notes && <Facts entries={[["Catatan", d.notes]]} />}
      {detail.assets.length > 0 && <div className={styles.source}><h4>Digunakan pada</h4>{detail.assets.map(a => <p key={a.id}><Link href={assetHref(a.id)}>{a.name} · {a.serial || a.assetCode}</Link></p>)}</div>}
    </section>}
    <History events={detail.history} />
  </>;
}

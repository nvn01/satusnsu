"use client";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { FolderOpen } from "lucide-react";
import { documentSourceRead, sourceStatusLabels, type SourceCatalogue, type SourceFile } from "../lib/sistu-document-sources";
import { sistuDate, type LabDocument } from "../lib/sistu";
import { useSistuRequest } from "../lib/use-sistu";
import { SistuActiveFilters, SistuSearch } from "./SistuRegisterFilters";
import { registerPagination } from "../lib/sistu-register";
import { SistuPager, useSistuRegisterFocus } from "./SistuRegisterNavigation";
import { WorkspaceRegister } from "./WorkspaceLayout";
import styles from "./sistu.module.css";

function indexedPath(file: SourceFile, document: LabDocument | undefined) {
  const parts = (file.path || file.name).split("/");
  if (parts[0] === "Drive" && (parts[1] === file.fileId || parts.length > 3 && /^[\w-]{20,}$/.test(parts[1]))) return parts.slice(2);
  if (!file.documentId || parts[0] !== file.documentId) return parts;

  // The October archive used a document ID in place of the original folders.
  // Recover a path only from provenance for the same file bytes and name.
  const latest = document?.latest;
  if (file.checksum && latest?.checksum === file.checksum) {
    const original = latest.source.match(/; sumber: (.+?); unggahan: /i)?.[1] || latest.source.match(/^Drive\/[\w-]+\/(.+)/)?.[1];
    const path = original?.split("/");
    if (path && path.length > 1 && path.at(-1)?.toLocaleLowerCase() === file.name.toLocaleLowerCase()) return path;
  }
  return [file.name];
}

function useFolderIndex(lab: string, ids: string) {
  const key = lab + ":" + ids;
  const [loaded, setLoaded] = useState<{ key: string; items: SourceFile[]; failed: number }>({ key: "", items: [], failed: 0 });
  useEffect(() => {
    if (!ids) return;
    const controller = new AbortController();
    void Promise.allSettled(ids.split(",").map(id => documentSourceRead<{ items: SourceFile[] }>(
      "/api/sistu/document-sources/" + id + "/files?" + new URLSearchParams({ lab }), controller.signal,
    ))).then(results => {
      if (!controller.signal.aborted) setLoaded({
        key,
        items: results.flatMap(result => result.status === "fulfilled" ? result.value.items : []),
        failed: results.filter(result => result.status === "rejected").length,
      });
    });
    return () => controller.abort();
  }, [ids, key, lab]);
  return loaded.key === key ? loaded : undefined;
}

export default function SistuDocumentFolders({ lab, documents }: { lab: string; documents: LabDocument[] }) {
  const params = useSearchParams(), router = useRouter();
  const base = new URLSearchParams({ lab, view: "folders" });
  const catalogue = useSistuRequest<SourceCatalogue>("/api/sistu/document-sources?" + new URLSearchParams({ lab }));
  const sources = catalogue.data?.items ?? [];
  const sourceId = sources.find(item => item.id === params.get("source"))?.id || "";
  const files = useFolderIndex(lab, (sourceId ? [sourceId] : sources.map(item => item.id)).sort().join(","));
  const query = (params.get("q") || "").trim();
  const folder = params.get("folder") || "";
  const byId = new Map(documents.map(document => [document.id, document]));
  const rows = (files?.items ?? []).map(file => {
    const parts = indexedPath(file, byId.get(file.documentId));
    const folders = parts.slice(0, -1);
    return { file, folder: folders[0] || "", path: folders.join(" / ") };
  });
  const folders = [...new Set(rows.map(row => row.folder).filter(Boolean))].sort((a, b) => a.localeCompare(b, "id", { numeric: true }));
  const results = rows.filter(row => (!folder || row.folder === folder) && [row.file.name, row.path].join(" ").toLocaleLowerCase().includes(query.toLocaleLowerCase()))
    .sort((a, b) => a.path.localeCompare(b.path, "id", { numeric: true }) || a.file.name.localeCompare(b.file.name, "id", { numeric: true }));
  const { page } = registerPagination(params.get("p") || "1", results.length);
  const registerFocus = useSistuRegisterFocus(page, Boolean(files), JSON.stringify([lab, query, folder, sourceId]));
  function href(patch: Record<string, string>) {
    const next = new URLSearchParams(base);
    for (const key of ["q", "folder", "source", "p"]) {
      const value = params.get(key);
      if (value) next.set(key, value);
    }
    Object.entries(patch).forEach(([key, value]) => value ? next.set(key, value) : next.delete(key));
    return "/sistu/documents?" + next;
  }

  return <WorkspaceRegister title="Jelajah folder sumber" count={files ? results.length : undefined}
    description="Temukan bukti dengan nama berkas atau folder asal. Daftar ini mengikuti indeks yang sudah tersimpan di Sistu."
    filters={<form key={query} className={styles.folderFilters} onSubmit={event => {
      event.preventDefault();
      const q = String(new FormData(event.currentTarget).get("q") || "").trim();
      router.push(href({ q, p: "" }), { scroll: false });
    }}>
      <SistuSearch label="Cari dalam sumber"><input name="q" type="search" maxLength={200} defaultValue={query} placeholder="Nama berkas atau folder" /></SistuSearch>
      <label>Folder asal<select value={folder} disabled={!files} onChange={event => router.push(href({ folder: event.target.value, p: "" }), { scroll: false })}>
        <option value="">Semua folder</option>{[...new Set([...(folder ? [folder] : []), ...folders])].map(value => <option key={value}>{value}</option>)}
      </select></label>
      {sources.length > 1 && <label>Indeks sumber<select value={sourceId} onChange={event => router.push(href({ source: event.target.value, folder: "", p: "" }), { scroll: false })}>
        <option value="">Semua indeks sumber</option>
        {sources.map(item => <option key={item.id} value={item.id}>{item.name}</option>)}
      </select></label>}
      <SistuActiveFilters values={[query && `Pencarian: ${query}`, folder && `Folder: ${folder}`, sourceId && `Indeks: ${sources.find(source => source.id === sourceId)?.name || sourceId}`]} onReset={() => router.push(href({ q: "", folder: "", source: "", p: "" }), { scroll: false })} />
    </form>}>
    {files && files.failed > 0 && <p className={styles.error} role="alert">{files.failed} indeks belum dapat dibuka. Hasil di bawah hanya mencakup indeks yang berhasil dimuat.</p>}
    {catalogue.error ? <p role="alert" className={styles.error}>{catalogue.error}</p> :
      !catalogue.data || sources.length > 0 && !files ? <p role="status">Memuat indeks folder…</p> :
      !sources.length ? <p className={styles.empty}>Indeks sumber belum tersedia untuk lab ini. Berkas yang sudah disimpan bisa dicari di <Link href={"/sistu/documents?" + new URLSearchParams({ lab })}>katalog dokumen</Link>.</p> :
      !results.length ? <p className={styles.empty}>Belum ada berkas yang cocok di indeks ini.</p> : <div ref={registerFocus.anchor} className={styles.registerAnchor}>
        <SistuPager page={page} total={results.length} position="top" label="Halaman folder sumber" pageHref={page => href({ p: String(page) })} onChange={registerFocus.requestPageFocus} />
        <table className={`${styles.table} ${styles.folderTable}`}><thead><tr><th scope="col">Berkas &amp; folder asal</th><th scope="col">Salinan di Sistu</th><th scope="col">Aksi</th></tr></thead>
          <tbody>{results.slice((page - 1) * 20, page * 20).map(({ file, path }) => <tr key={file.id}>
            <td><strong>{file.name}</strong><small className={styles.folderCrumb}><FolderOpen size={14} aria-hidden="true" />{path || "Folder asal belum tercatat"}</small></td>
            <td data-label="Salinan">{file.capturedAt ? "Disimpan " + sistuDate(file.capturedAt) : "Belum disimpan"}{file.status !== "AVAILABLE" && <small>{sourceStatusLabels[file.status] || file.status}</small>}</td>
            <td>{file.documentId && file.versionId ? <Link className={styles.folderOpen} href={href({ document: file.documentId, version: file.versionId })} aria-label={"Buka salinan " + file.name}>Buka salinan →</Link> : <span className={styles.note}>Belum ada salinan</span>}</td>
          </tr>)}</tbody>
        </table>
        <SistuPager page={page} total={results.length} label="Halaman folder sumber" pageHref={page => href({ p: String(page) })} onChange={registerFocus.requestPageFocus} />
      </div>}
  </WorkspaceRegister>;
}

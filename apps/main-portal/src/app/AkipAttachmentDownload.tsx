"use client";
import { useState } from "react";
import { Download } from "lucide-react";
import { akipDownload } from "../lib/akip-api";
import { akipAttachmentPath } from "../lib/akip";
import styles from "./akip.module.css";

export default function AkipAttachmentDownload({ id, name = "Berkas bukti", disabled = false }: { id: string; name?: string; disabled?: boolean }) {
  const [busy, setBusy] = useState(false), [error, setError] = useState("");
  return <span><button type="button" disabled={disabled || busy || !akipAttachmentPath(id)} onClick={async () => { setBusy(true); setError(""); try { await akipDownload(akipAttachmentPath(id), name); } catch (cause) { setError(cause instanceof Error ? cause.message : "Unduhan belum tersedia."); } finally { setBusy(false); } }}><Download size={14} aria-hidden="true" />{busy ? "Mengunduh…" : "Unduh berkas"}</button>{error && <span className={styles.error} role="alert">{error}</span>}</span>;
}

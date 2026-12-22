"use client";

import { useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import Link from "./PortalRouting";
import { ArrowRight, ChartNoAxesCombined, Search, X } from "lucide-react";
import { laboratoriesFor, navigationForProfile, visiblePagesForProfile, type PortalProfile } from "../lib/executive-pages";
import { buildInsightCatalogue, searchInsights } from "../lib/insight-search";
import { usePortalAccount } from "./PortalAccount";
import styles from "./insight-search.module.css";

function SearchPanel({ profile, close }: { profile: Exclude<PortalProfile, "lab" | "service" | "cooperation" | "admin" | "akip" | "up">; close: () => void }) {
  const [query, setQuery] = useState("");
  const [section, setSection] = useState("");
  const dialog = useRef<HTMLDialogElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const list = useRef<HTMLUListElement>(null);
  const { user } = usePortalAccount();
  const panels = user?.dashboard?.panels;
  const catalogue = useMemo(() => buildInsightCatalogue(visiblePagesForProfile(profile).filter(page =>
    !panels?.menu?.hidden.includes(page.section) && !panels?.["menu." + page.section]?.hidden.includes(page.slug)
  )), [profile, panels]);
  const labs = laboratoriesFor(profile === "deputy" ? "" : profile);
  const results = searchInsights(catalogue, query, labs, section);
  const sections = navigationForProfile(profile).filter(group => catalogue.some(item => item.section === group.section));
  const examples = profile === "mrb" ? ["alat telat", "target diundur", "pendidikan pegawai", "tagihan pelanggan"] : ["order belum selesai", "sertifikat per bulan", "pelanggan terbesar", "tagihan Suhu"];

  useEffect(() => {
    const element = dialog.current;
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    const overflow = document.body.style.overflow;
    element?.showModal();
    document.body.style.overflow = "hidden";
    input.current?.focus();
    return () => { element?.close(); document.body.style.overflow = overflow; previous?.focus(); };
  }, []);

  return createPortal(<dialog ref={dialog} className={styles.dialog} aria-labelledby="insight-search-title" aria-describedby="insight-search-help" onCancel={event => { event.preventDefault(); close(); }} onKeyDownCapture={event => {
    if (event.key === "Escape") { event.preventDefault(); event.stopPropagation(); close(); return; }
    if (event.key !== "Tab") return;
    const controls = Array.from(dialog.current?.querySelectorAll<HTMLElement>("button:not([disabled]), input:not([disabled]), select:not([disabled]), a[href]") ?? []);
    const first = controls[0], last = controls[controls.length - 1];
    if (event.shiftKey && event.target === first) { event.preventDefault(); last?.focus(); }
    else if (!event.shiftKey && event.target === last) { event.preventDefault(); first?.focus(); }
  }} onClick={event => { if (event.target === dialog.current) { const box = dialog.current.getBoundingClientRect(); if (event.clientX < box.left || event.clientX > box.right || event.clientY < box.top || event.clientY > box.bottom) close(); } }}>
    <div className={styles.panel}>
      <header className={styles.heading}><div><h2 id="insight-search-title">Cari insight</h2><p id="insight-search-help">Tulis topik atau pertanyaan singkat. Tidak perlu hafal judul grafik.</p></div><button type="button" onClick={close} className={styles.iconButton} aria-label="Tutup pencarian insight"><X size={21} aria-hidden="true" /></button></header>
      <div className={styles.searchBox}><Search size={22} aria-hidden="true" /><input ref={input} type="search" aria-label="Cari insight" aria-controls="insight-search-results" placeholder="Misalnya: tagihan pelanggan atau sertifikat 2025…" autoComplete="off" maxLength={240} value={query} onChange={event => { setQuery(event.target.value); list.current?.scrollTo(0, 0); }} onKeyDown={event => {
        if (event.nativeEvent.isComposing) return;
        const first = list.current?.querySelector<HTMLAnchorElement>("a");
        if (event.key === "ArrowDown" && first) { event.preventDefault(); first.focus(); }
        if (event.key === "Enter" && first) { event.preventDefault(); first.click(); }
      }} />{query && <button type="button" className={styles.iconButton} aria-label="Hapus pencarian" onClick={() => { setQuery(""); input.current?.focus(); }}><X size={18} aria-hidden="true" /></button>}</div>
      {!query && <div className={styles.examples}><span>Coba:</span>{examples.map(example => <button type="button" key={example} onClick={() => { setQuery(example); input.current?.focus(); }}>{example}</button>)}</div>}
      <div className={styles.toolbar}><p role="status" aria-live="polite">{results.length} {query ? "insight terkait" : "insight tersedia"}</p><label>Bagian<select aria-label="Bagian insight" value={section} onChange={event => { setSection(event.target.value); list.current?.scrollTo(0, 0); }}><option value="">Semua bagian</option>{sections.map(item => <option key={item.section} value={item.section}>{item.label}</option>)}</select></label></div>
      <ul ref={list} id="insight-search-results" className={styles.results} aria-label={query ? "Hasil pencarian insight" : "Daftar insight"} onKeyDown={event => {
        if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
        const links = Array.from(list.current?.querySelectorAll<HTMLAnchorElement>("a") ?? []);
        const index = links.indexOf(event.target as HTMLAnchorElement);
        if (index < 0) return;
        event.preventDefault();
        if (event.key === "ArrowUp" && index === 0) input.current?.focus();
        else links[Math.min(links.length - 1, index + (event.key === "ArrowDown" ? 1 : -1))]?.focus();
      }}>
        {results.map(({ insight, href, context }) => <li key={insight.key}><Link href={href} prefetch={false} onClick={close}><ChartNoAxesCombined size={20} className={styles.resultIcon} aria-hidden="true" /><div><strong>{insight.title}</strong><p>{insight.description}</p><span className={styles.context}>{context.join(" · ")}</span></div><ArrowRight size={18} className={styles.arrow} aria-hidden="true" /></Link></li>)}
      </ul>
      {!results.length && <div className={styles.empty}><strong>Belum ada insight yang cocok.</strong><p>Coba istilah yang lebih singkat, seperti “sertifikat”, “antrean”, atau “tagihan”. Hasil mengikuti insight yang tersedia untuk akunmu.</p><button type="button" onClick={() => { setQuery(""); setSection(""); input.current?.focus(); }}>Lihat semua insight</button></div>}
      <footer className={styles.footer}><span>Langsung buka grafik dan rincian datanya.</span><span><kbd>↑</kbd> <kbd>↓</kbd> pilih <kbd>Enter</kbd> buka <kbd>Esc</kbd> tutup</span></footer>
    </div>
  </dialog>, document.body);
}

export default function InsightSearch({ profile, onOpen }: { profile: Exclude<PortalProfile, "lab" | "service" | "cooperation" | "admin" | "akip" | "up">; onOpen: () => void }) {
  const [open, setOpen] = useState(false);
  useEffect(() => {
    function handle(event: KeyboardEvent) {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k" && !event.altKey && !event.repeat) {
        if (document.querySelector("dialog[open], [aria-modal='true']") && !open) return;
        event.preventDefault();
        onOpen();
        setOpen(true);
      }
    }
    document.addEventListener("keydown", handle);
    return () => document.removeEventListener("keydown", handle);
  }, [onOpen, open]);
  return <>
    <button type="button" className={styles.trigger} aria-label="Cari insight" aria-haspopup="dialog" aria-expanded={open} aria-keyshortcuts="Control+k Meta+k" onClick={() => { onOpen(); setOpen(true); }}><Search size={19} aria-hidden="true" /><span>Cari insight…</span><kbd>Ctrl K</kbd></button>
    {open && <SearchPanel key={profile} profile={profile} close={() => setOpen(false)} />}
  </>;
}

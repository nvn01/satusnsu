"use client";

import { useId, useRef, useState } from "react";
import { ArrowDownUp, ArrowLeft, Check, EyeOff, Files, ListOrdered, RotateCcw, Search, X } from "lucide-react";
import { resetPanels, type DashboardLayout, type Panels } from "../lib/dashboard-layout";
import { pageSections, togglePage, type PageSection } from "../lib/page-selection";
import NavigationIcon from "./NavigationIcon";
import { SettingsList } from "./SettingsList";
import { Button } from "./ui/Button";
import { Dialog } from "./ui/Dialog";
import styles from "./page-picker.module.css";

type Props = {
  profile: "mrb" | "tk"; section?: string; initial: DashboardLayout;
  busy: boolean; save: (panels: Panels) => Promise<void>; close: () => void;
};

export function PagePicker({ profile, section, initial, busy, save, close }: Props) {
  const [draft, setDraft] = useState(initial.panels);
  const [query, setQuery] = useState("");
  const [selected, setSelected] = useState(section);
  const [sortKey, setSortKey] = useState("");
  const [feedback, setFeedback] = useState("");
  const [error, setError] = useState("");
  const titleId = useId();
  const input = useRef<HTMLInputElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const groups = pageSections(profile, draft);
  const customized = Object.keys(draft).some(key => key === "menu" || key.startsWith("menu."));
  const visible = groups.reduce((sum, group) => sum + group.count, 0);
  const total = groups.reduce((sum, group) => sum + group.items.length, 0);
  const ordering = !!sortKey;
  const search = ordering ? "" : query.trim().toLocaleLowerCase("id-ID");
  const active = groups.find(group => group.id === selected);
  const hiddenOnly = !search && !ordering && selected === "hidden";
  const current = sortKey || (search ? "" : hiddenOnly ? "hidden" : active?.id ?? "all");
  const sortedGroup = groups.find(group => group.id === sortKey);
  const matches = (label: string) => label.toLocaleLowerCase("id-ID").includes(search);
  const results = groups.flatMap(group => {
    const items = search ? group.items.filter(item => matches(group.label) || matches(item.label))
      : hiddenOnly ? group.items.filter(item => !item.visible) : !active || group === active ? group.items : [];
    return items.length ? [{ group, items }] : [];
  });
  const choices = groups.filter(group => !ordering || group.items.length > 1).map(group => ({
    id: group.id, label: group.label, icon: <NavigationIcon name={group.icon} />,
    count: ordering ? "" : group.count + "/" + group.items.length,
  }));
  if (ordering) choices.unshift({ id: "menu", label: "Urutan bagian", icon: <ListOrdered aria-hidden />, count: "" });
  else choices.unshift(
    { id: "all", label: "Semua halaman", icon: <Files aria-hidden />, count: String(total) },
    { id: "hidden", label: "Tersembunyi", icon: <EyeOff aria-hidden />, count: String(total - visible) },
  );

  function select(id: string) {
    if (ordering) setSortKey(id);
    else { setSelected(id); setQuery(""); }
  }
  function update(panels: Panels, message = "") {
    setDraft(panels);
    setFeedback(message);
    setError("");
  }
  function toggle(group: PageSection, pageId: string) {
    if (hiddenOnly && list.current) {
      // A restored row disappears from this view. Keep keyboard focus in the list.
      const rows = [...list.current.querySelectorAll("input")];
      const index = rows.findIndex(row => row === document.activeElement);
      (rows[index + 1] ?? rows[index - 1] ?? list.current)?.focus({ preventScroll: true });
    }
    update(togglePage(draft, group, pageId));
  }
  async function submit() {
    setError("");
    try { await save(draft); close(); }
    catch (cause) { setError(cause instanceof Error ? cause.message : "Tampilan belum tersimpan. Coba lagi."); }
  }
  function clearSearch() {
    setQuery("");
    input.current?.focus();
  }
  function sectionAction(group: PageSection) {
    if (group.items.length < 2 || search || hiddenOnly || ordering) return null;
    const label = group.count === group.items.length ? "Sembunyikan semua" : "Tampilkan semua";
    return <Button variant="link" size="compact" disabled={busy} onClick={() => update(togglePage(draft, group))}
      aria-label={active ? label : label + " di " + group.label}>{label}</Button>;
  }

  return <Dialog titleId={titleId} className={styles.dialog} busy={busy} onCancel={close}>
    <div className={styles.frame}>
      <header className={styles.header}>
        <div className={styles.title}>
          <h2 id={titleId}>Kelola halaman</h2>
          <Button size="icon" variant="quiet" aria-label="Tutup pengaturan" disabled={busy} onClick={close}><X size={20} /></Button>
        </div>
        {!ordering && <p>Centang halaman yang ingin ditampilkan di menu dan pencarian Anda. Hak akses tetap sama.</p>}
        <div className={styles.tools}>
          {ordering ? <span>Seret atau gunakan panah untuk mengubah urutan.</span> :
            <div className={styles.search}>
              <Search size={18} aria-hidden />
              <input type="search" ref={input} aria-label="Cari halaman" placeholder="Cari halaman" autoComplete="off"
                value={query} disabled={busy} onChange={e => setQuery(e.target.value)} />
              {query && <button type="button" aria-label="Hapus pencarian" onClick={clearSearch}><X size={16} aria-hidden /></button>}
            </div>}
          <Button disabled={busy} onClick={() => { setSortKey(ordering ? "" : "menu"); setFeedback(""); }}>
            {ordering ? <><ArrowLeft size={16} aria-hidden />Pilih halaman</> : <><ArrowDownUp size={16} aria-hidden />Atur urutan</>}
          </Button>
        </div>
      </header>
      <div className={styles.body}>
        <div className={styles.sections} role="group" aria-label={ordering ? "Urutkan" : "Bagian menu"}>
          {choices.map(choice => <button type="button" key={choice.id} onClick={() => select(choice.id)}
            aria-pressed={choice.id === current} disabled={busy} data-divider={choice.id === (ordering ? "menu" : "hidden") || undefined}>
            {choice.icon}<span>{choice.label}</span>{choice.count && <small>{choice.count}</small>}
          </button>)}
        </div>
        {!search && <div className={styles.mobile}>
          <select aria-label={ordering ? "Urutkan" : "Bagian menu"} disabled={busy} value={current} onChange={e => select(e.target.value)}>
            {choices.map(choice => <option key={choice.id} value={choice.id}>{choice.label}{choice.count && " (" + choice.count + ")"}</option>)}
          </select>
          {active && sectionAction(active)}
        </div>}
        <div ref={list} className={styles.list} key={current + ":" + search} tabIndex={-1}>
          {ordering ? <>
            <div className={styles.heading} data-single><h3>{sortedGroup ? "Halaman di " + sortedGroup.label : "Urutan bagian menu"}</h3></div>
            <div className={styles.order}>
              <SettingsList orderOnly panelKey={sortedGroup ? "menu." + sortedGroup.id : "menu"} items={sortedGroup?.items ?? groups}
                draft={draft} busy={busy} update={update} />
            </div>
          </> : <>
            {!results.length && <div className={styles.empty} role="status">
              {search ? <><Search size={24} aria-hidden /><strong>Halaman tidak ditemukan</strong>
                <Button variant="link" onClick={clearSearch}>Bersihkan pencarian</Button></> :
                <><Check size={24} aria-hidden /><strong>Semua halaman sudah tampil</strong>
                  <Button variant="link" onClick={() => select("all")}>Kembali ke daftar halaman</Button></>}
            </div>}
            {results.map(({ group, items }) => <section key={group.id} aria-label={group.label}>
              <div className={styles.heading} data-single={!!active && !search || undefined}>
                <h3>{group.direct ? "Tautan langsung" : group.label}</h3>
                {sectionAction(group)}
              </div>
              {items.map(item => <label className={styles.page} key={item.id}>
                <input type="checkbox" checked={item.visible} aria-label={item.label} disabled={busy}
                  aria-describedby={item.note ? titleId + group.id + "-" + item.id : undefined} onChange={() => toggle(group, item.id)} />
                <span>{item.label}</span>
                {item.note && <small id={titleId + group.id + "-" + item.id}>{item.note}</small>}
              </label>)}
            </section>)}
          </>}
        </div>
      </div>
      <footer className={styles.footer}>
        {error && <p role="alert">{error}</p>}
        <Button size="compact" variant="quiet" disabled={busy || !customized} onClick={() => {
          update(resetPanels(draft, "menu"), "Susunan awal dipulihkan. Simpan untuk menerapkan.");
        }}><RotateCcw size={15} aria-hidden />Atur ulang</Button>
        <span role="status">{feedback || visible + " dari " + total + " halaman tampil"}</span>
        <Button disabled={busy} onClick={close}>Batal</Button>
        <Button variant="primary" disabled={busy || JSON.stringify(draft) === JSON.stringify(initial.panels)} onClick={() => void submit()}>
          {busy ? "Menyimpan…" : "Simpan"}
        </Button>
      </footer>
    </div>
  </Dialog>;
}

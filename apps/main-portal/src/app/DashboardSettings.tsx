"use client";

import { useId, useRef, useState, type ReactNode } from "react";
import { Dialog } from "./ui/Dialog";
import { Button } from "./ui/Button";
import { ChevronDown, ChevronUp, Eye, EyeOff, GripVertical, RotateCcw, Settings2, X } from "lucide-react";
import { arrange, moveItem, resetPanels, toggleItem, visibleGroups, type DashboardLayout, type Item, type Panels, type WidgetGroup } from "../lib/dashboard-layout";
import { navigationForProfile, visiblePagesForProfile, type PortalProfile } from "../lib/executive-pages";
import { apiFetch } from "../lib/portal-api";
import { usePortalAccount } from "./PortalAccount";
import styles from "./dashboard-settings.module.css";

function menuGroups(profile: PortalProfile): WidgetGroup[] {
  const pages = visiblePagesForProfile(profile);
  return navigationForProfile(profile).map(group => ({
    id: group.section, label: group.label,
    items: group.href ? [] : pages.filter(page => page.section === group.section)
      .map(page => ({ id: page.slug, label: page.label, note: page.pending ? (page.slug === "crm" ? "Layanan tersedia di TK" : "Sumber belum tersedia") : undefined })),
  }));
}

type Settings = { groups: WidgetGroup[]; area?: string; title?: string; flat?: boolean };
export default function DashboardSettings({ groups, area = "home", title, flat = false }: Settings) {
  const { user } = usePortalAccount();
  const [active, setActive] = useState<DashboardLayout>();
  const [notice, setNotice] = useState("");
  if (!user || !["mrb", "tk"].includes(user.profile) || !groups.length) return null;
  const total = flat ? groups.length : groups.reduce((sum, group) => sum + group.items.length, 0);
  const hidden = flat ? groups.length - arrange(groups, user.dashboard?.panels[area], g => g.id).length
    : total - visibleGroups(groups, user.dashboard?.panels ?? {}, area).flatMap(g => g.items).length;
  const summary = hidden === total && total > 0 ? "Semua widget disembunyikan" : hidden ? hidden + " widget disembunyikan" : "";
  return <div className={styles.bar}>
    {title && <h2>{title}</h2>}
    <span className={styles.notice} role="status">{[notice, summary].filter(Boolean).join(" · ")}</span>
    <Button aria-haspopup="dialog" onClick={() => {
      if (!user.dashboard) { setNotice("Pengaturan belum dapat dimuat. Muat ulang halaman."); return; }
      setNotice(""); setActive(user.dashboard);
    }}><Settings2 size={16} aria-hidden />{area === "home" ? "Atur tampilan" : "Atur widget"}</Button>
    {active && <Editor groups={groups} area={area} flat={flat} initial={active} close={saved => {
      setActive(undefined); if (saved) setNotice("Tampilan tersimpan");
    }} />}
  </div>;
}

function Editor({ groups, area, flat, initial, close }: Required<Pick<Settings, "groups" | "area" | "flat">> & { initial: DashboardLayout; close: (saved?: boolean) => void }) {
  const { user, onDashboardSaved } = usePortalAccount();
  const [draft, setDraft] = useState<Panels>(initial.panels);
  const [menu, setMenu] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [feedback, setFeedback] = useState("");
  const titleId = useId();
  const dragging = useRef<{ key: string; id: string } | null>(null);
  const scope = menu ? "menu" : area;
  const catalogue = menu ? menuGroups(user!.profile) : groups;

  async function save() {
    if (busy || !user) return;
    setBusy(true); setError("");
    try {
      const response = await apiFetch("/api/auth/dashboard", {
        method: "POST", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "portal" },
        body: JSON.stringify({ username: user.username, role: user.role, revision: initial.revision, panels: draft }),
      });
      const body = await response.json();
      if (!response.ok || body?.revision !== initial.revision + 1) throw new Error(body?.error || "Tampilan belum tersimpan.");
      onDashboardSaved?.(body); close(true);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Tampilan belum tersimpan. Coba lagi.");
      setBusy(false);
    }
  }

  function list(key: string, items: Item[], child?: (item: Item) => ReactNode) {
    const panel = draft[key] ?? { order: [], hidden: [] };
    const sorted = arrange(items, panel, item => item.id, true);
    function move(from: string, to: string) {
      const result = moveItem(items, panel, from, to);
      if (result === panel) return;
      setDraft({ ...draft, [key]: result });
      setFeedback(sorted.find(item => item.id === from)?.label + " pindah ke urutan " + (sorted.findIndex(item => item.id === to) + 1) + ".");
    }
    return <ol className={styles.list}>{sorted.map((item, index) => {
      const hidden = panel.hidden.includes(item.id);
      const action = hidden ? "Tampilkan " : "Sembunyikan ";
      const more = child?.(item);
      return <li key={item.id}>
        <div className={styles.row} data-hidden={hidden} onDragOver={event => {
          if (!busy && dragging.current?.key === key && dragging.current.id !== item.id) {
            event.preventDefault();
            event.currentTarget.dataset.target = "true";
          }
        }} onDragLeave={event => {
          if (!(event.relatedTarget instanceof Node && event.currentTarget.contains(event.relatedTarget))) delete event.currentTarget.dataset.target;
        }}
          onDrop={event => {
            event.preventDefault(); delete event.currentTarget.dataset.target;
            const source = dragging.current;
            dragging.current = null;
            if (!busy && source?.key === key) move(source.id, item.id);
          }}>
          {sorted.length > 1 && <span className={styles.handle} aria-hidden draggable={!busy} onDragStart={e => {
            dragging.current = { key, id: item.id };
            e.dataTransfer.setData("application/x-snsu-widget", item.id);
            e.dataTransfer.effectAllowed = "move";
          }} onDragEnd={() => { dragging.current = null; }}><GripVertical size={18} /></span>}
          <div className={styles.label}>{item.label}{item.note && <small>{item.note}</small>}</div>
          {sorted.length > 1 && <>
            <Button variant="quiet" size="icon" aria-label={"Naikkan " + item.label} disabled={!index || busy} onClick={() => move(item.id, sorted[index-1].id)}><ChevronUp size={17} /></Button>
            <Button variant="quiet" size="icon" aria-label={"Turunkan " + item.label} disabled={index === sorted.length - 1 || busy} onClick={() => move(item.id, sorted[index+1].id)}><ChevronDown size={17} /></Button>
          </>}
          <Button variant={hidden ? "quiet" : "accent"} size="icon" title={action + item.label} aria-label={action + item.label} disabled={busy} onClick={() => {
            setDraft({ ...draft, [key]: toggleItem(panel, item.id) });
            setFeedback(item.label + (hidden ? " ditampilkan." : " disembunyikan."));
          }}>{hidden ? <EyeOff size={17} /> : <Eye size={17} />}</Button>
        </div>
        {!hidden && more}
      </li>;
    })}</ol>;
  }

  return <Dialog titleId={titleId} className={styles.dialog} busy={busy} onCancel={() => close()}>
    <div className={styles.frame}>
      <header>
        <div><h2 id={titleId}>Atur tampilan</h2><Button size="icon" variant="quiet" aria-label="Tutup pengaturan" disabled={busy} onClick={() => close()}><X size={20} /></Button></div>
        <nav aria-label="Bagian pengaturan">{[false, true].map(isMenu => <button key={String(isMenu)} type="button" aria-pressed={menu === isMenu} onClick={() => {
          setMenu(isMenu); setFeedback("");
        }}>{isMenu ? "Menu samping" : area === "home" ? "Widget dashboard" : "Widget halaman"}</button>)}</nav>
        <p>{menu ? "Menu yang disembunyikan tetap bisa dibuka melalui tautan yang Anda miliki." : "Seret pegangan atau gunakan panah untuk mengurutkan. Pilih ikon mata untuk menyembunyikan atau menampilkan kembali."}</p>
      </header>
      <div className={styles.scroll} key={scope}>
        {list(scope, catalogue, flat && !menu ? undefined : item => {
          const group = catalogue.find(g => g.id === item.id)!;
          const key = scope + "." + item.id;
          const count = arrange(group.items, draft[key], item => item.id).length;
          if (!group.items.length || (group.items.length === 1 && !menu && (scope === "home" || (group.items[0].label === group.label && count === 1)))) return null;
          return <details open={catalogue.length === 1 || undefined}><summary>{menu ? "Halaman" : "Widget"} · {count} dari {group.items.length} tampil</summary>{list(key, group.items)}</details>;
        })}
      </div>
      <footer>
        {error ? <p role="alert">{error}</p> : <p role="status">{feedback || "Perubahan hanya berlaku untuk akun dan direktorat Anda."}</p>}
        <div>
          <Button variant="quiet" size="compact" disabled={busy} onClick={() => { setDraft(resetPanels(draft, scope)); setFeedback((menu ? "Menu" : "Widget") + " kembali ke susunan awal. Simpan untuk menerapkan."); }}><RotateCcw size={15} />Atur ulang</Button>
          <Button disabled={busy} onClick={() => close()}>Batal</Button>
          <Button variant="primary" disabled={busy} onClick={() => void save()}>{busy ? "Menyimpan…" : "Simpan"}</Button>
        </div>
      </footer>
    </div>
  </Dialog>;
}

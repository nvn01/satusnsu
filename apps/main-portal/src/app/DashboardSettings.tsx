"use client";

import { createContext, useContext, useEffect, useId, useRef, useState, useSyncExternalStore, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { Dialog } from "./ui/Dialog";
import { Button } from "./ui/Button";
import { EyeOff, ListFilter, PanelsTopLeft, RotateCcw, X } from "lucide-react";
import { arrange, moveItem, resetPanels, toggleItem, visibleGroups, type DashboardLayout, type Panels, type WidgetGroup } from "../lib/dashboard-layout";
import { PagePicker } from "./PagePicker";
import { SettingsList } from "./SettingsList";
import { apiFetch } from "../lib/portal-api";
import { usePortalAccount } from "./PortalAccount";
import { MoveHandle } from "./WidgetHandle";
import styles from "./dashboard-settings.module.css";

function useSaveLayout() {
  const { user, onDashboardSaved } = usePortalAccount();
  const [busy, setBusy] = useState(false);
  const saving = useRef(false);
  async function save(initial: DashboardLayout, panels: Panels) {
    if (!user || saving.current || initial.revision !== user.dashboard?.revision) {
      throw new Error("Tampilan berubah. Muat ulang halaman sebelum mencoba lagi.");
    }
    saving.current = true;
    setBusy(true);
    try {
      const response = await apiFetch("/api/auth/dashboard", {
        method: "POST", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "portal" },
        body: JSON.stringify({ username: user.username, role: user.role, revision: initial.revision, panels }),
      });
      const body = await response.json();
      if (!response.ok || body?.revision !== initial.revision + 1 || !body.panels) throw new Error(body?.error || "Tampilan belum tersimpan.");
      onDashboardSaved?.(body);
    } finally {
      saving.current = false;
      setBusy(false);
    }
  }
  return { busy, save };
}

type Settings = { groups: WidgetGroup[]; area: string; flat: boolean };
type Board = Settings & { boardId: string; ready: boolean; busy: boolean; panels: Panels; change: (panels: Panels, message: string) => void };
// The portal server-renders the charts. Expose drag targets only once their
// pointer and keyboard handlers are attached in this board's client boundary.
const subscribeReady = () => () => undefined;
const BoardContext = createContext<Board | null>(null);
type Notification = { text: string; error?: boolean; undo?: DashboardLayout };

export default function DashboardSettings({ groups, area = "home", title, flat = false, children }: {
  groups: WidgetGroup[]; area?: string; title?: string; flat?: boolean; children: ReactNode;
}) {
  const { user } = usePortalAccount();
  const { busy, save } = useSaveLayout();
  const boardId = useId();
  const ready = useSyncExternalStore(subscribeReady, () => true, () => false);
  const [active, setActive] = useState<DashboardLayout>();
  const [notice, setNotice] = useState<Notification>();
  const layout = user?.dashboard;
  useEffect(() => {
    if (!notice || notice.error) return;
    const timer = window.setTimeout(() => setNotice(undefined), 6500);
    return () => window.clearTimeout(timer);
  }, [notice]);
  if (!user || !["mrb", "tk"].includes(user.profile) || !groups.length) return children;
  if (!layout) return <>{title && <h2>{title}</h2>}<p role="status">Pengaturan belum dapat dimuat. Muat ulang halaman untuk mengatur widget.</p>{children}</>;
  const { panels } = layout;
  const total = flat ? groups.length : groups.reduce((sum, group) => sum + group.items.length, 0);
  const hidden = flat ? groups.length - arrange(groups, panels[area], g => g.id).length
    : total - visibleGroups(groups, panels, area).flatMap(g => g.items).length;
  const summary = hidden === total && total > 0 ? "Semua widget disembunyikan" : hidden ? hidden + " widget disembunyikan" : "";
  // Keep the grid in place during a reorder. A list is only needed to
  // restore hidden tiles or manage the order of multiple sections.
  const configurable = hidden > 0 || (!flat && groups.length > 1);
  async function change(next: Panels, message: string, undo = false) {
    if (!layout || busy) return;
    setNotice(undefined);
    try {
      await save(layout, next);
      setNotice({ text: message, undo: undo ? undefined : { revision: layout.revision + 1, panels: layout.panels } });
    } catch (cause) {
      setNotice({ text: cause instanceof Error ? cause.message : "Tampilan belum tersimpan. Coba lagi.", error: true });
    }
  }
  return <BoardContext.Provider value={{ groups, area, flat, boardId, ready, busy, panels, change }}>
    {(title || configurable) && <div className={styles.bar}>
      {title && <h2>{title}</h2>}
      {configurable && <button type="button" className={styles.manage} aria-haspopup="dialog" disabled={!ready || busy}
        onClick={() => { setNotice(undefined); setActive(layout); }}>
        {hidden ? <EyeOff size={16} aria-hidden /> : <ListFilter size={16} aria-hidden />}
        {summary || "Susunan widget"}
      </button>}
    </div>}
    {children}
    {active && <Editor groups={groups} area={area} flat={flat} initial={active} close={saved => {
      setActive(undefined); if (saved) setNotice({ text: "Tampilan tersimpan" });
    }} />}
    {(busy || notice) && createPortal(<div className={styles.toast} role={notice?.error ? "alert" : "status"}>
      <span>{busy ? "Menyimpan tampilan…" : notice?.text}</span>
      {notice?.undo && notice.undo.revision === layout.revision && <button type="button"
        onClick={() => void change(notice.undo!.panels, "Perubahan dibatalkan", true)}>Urungkan</button>}
      {!busy && <button type="button" aria-label="Tutup pesan" onClick={() => setNotice(undefined)}><X size={16} /></button>}
    </div>, document.body)}
  </BoardContext.Provider>;
}

// The card stays mounted when reordered. Only elements in this catalogue can
// be a drag target, and scoped filters cannot expose a different panel.
export function WidgetTile({ id, group, wide, children, separate = false }: {
  id: string; group?: string; wide?: boolean; children: ReactNode; separate?: boolean;
}) {
  const board = useContext(BoardContext);
  if (!board) return children;
  const { area, flat, groups, panels, busy, change, boardId } = board;
  const section = flat ? undefined : groups.find(g => group ? g.id === group : g.items.some(i => i.id === id));
  const single = section?.items.length === 1 && groups.length > 1 && groups.every(g => g.items.length === 1);
  const items = flat || single ? groups : section?.items;
  const item = items?.find(i => i.id === (single ? section.id : id));
  if (!items || !item) return children;
  const key = !section || single ? area : area + "." + section.id;
  const panel = panels[key] ?? { order: [], hidden: [] };
  const visible = arrange(items, panel, i => i.id);
  const index = visible.indexOf(item);
  const list = boardId + ":" + key;
  function move(to: string) {
    if (!items || !item || !visible.some(i => i.id === to)) return;
    const next = moveItem(items, panel, item.id, to);
    if (next !== panel) change({ ...panels, [key]: next }, item.label + " dipindahkan.");
  }
  return <div className={styles.tile} data-widget-list={list} data-widget-id={item.id} data-wide={wide || undefined}
    data-separate={separate || undefined}>
    {board.ready && <div className={styles.tools} data-chart-controls>
      {visible.length > 1 && <MoveHandle list={list} label={item.label} busy={busy} move={move}
        previous={visible[index - 1]?.id} next={visible[index + 1]?.id} />}
      <button type="button" aria-label={"Sembunyikan widget " + item.label} title={"Sembunyikan " + item.label}
        disabled={busy} onClick={() => change({ ...panels, [key]: toggleItem(panel, item.id) }, item.label + " disembunyikan.")}>
        <EyeOff size={16} aria-hidden />
      </button>
    </div>}
    {children}
  </div>;
}

export function PageVisibility({ section }: { section?: string }) {
  const { busy, save } = useSaveLayout();
  const { user } = usePortalAccount();
  const [initial, setInitial] = useState<DashboardLayout>();
  if (!user || (user.profile !== "mrb" && user.profile !== "tk")) return null;
  return <>
    <button type="button" className={`nav-parent ${styles.pages}`} aria-haspopup="dialog" disabled={!user.dashboard}
      onClick={() => setInitial(user.dashboard)}>
      <span className="nav-icon"><PanelsTopLeft size={19} aria-hidden /></span><span>Kelola halaman</span>
    </button>
    {initial && <PagePicker profile={user.profile} section={section} initial={initial} busy={busy}
      save={panels => save(initial, panels)} close={() => setInitial(undefined)} />}
  </>;
}

function Editor({ groups, area: scope, flat, initial, close }: Settings & { initial: DashboardLayout; close: (saved?: boolean) => void }) {
  const { busy, save } = useSaveLayout();
  const [draft, setDraft] = useState<Panels>(initial.panels);
  const [error, setError] = useState("");
  const [feedback, setFeedback] = useState("");
  const titleId = useId();
  function update(next: Panels, message: string) {
    setDraft(next);
    setFeedback(message);
  }
  async function submit() {
    setError("");
    try { await save(initial, draft); close(true); }
    catch (cause) { setError(cause instanceof Error ? cause.message : "Tampilan belum tersimpan. Coba lagi."); }
  }

  return <Dialog titleId={titleId} className={styles.dialog} busy={busy} onCancel={() => close()}>
    <div className={styles.frame}>
      <header>
        <div><h2 id={titleId}>Susunan widget</h2><Button size="icon" variant="quiet" aria-label="Tutup pengaturan" disabled={busy} onClick={() => close()}><X size={20} /></Button></div>
        <p>Seret widget di dalam bagiannya. Di sini, gunakan panah untuk mengubah urutan atau ikon mata untuk mengatur tampilan.</p>
      </header>
      <div className={styles.scroll}>
        <SettingsList panelKey={scope} items={groups} draft={draft} busy={busy} update={update} child={flat ? undefined : item => {
          const group = groups.find(g => g.id === item.id)!;
          const key = scope + "." + item.id;
          const count = arrange(group.items, draft[key], item => item.id).length;
          if (!group.items.length || (group.items.length === 1 && count === 1)) return null;
          return <details open={groups.length === 1 || !!draft[key]?.hidden.length || undefined}>
            <summary>Widget · {count} dari {group.items.length} tampil</summary>
            <SettingsList panelKey={key} items={group.items} draft={draft} busy={busy} update={update} />
          </details>;
        }} />
      </div>
      <footer>
        {error ? <p role="alert">{error}</p> : <p role="status">{feedback || "Perubahan hanya berlaku untuk akun dan direktorat Anda."}</p>}
        <div>
          <Button variant="quiet" size="compact" disabled={busy} onClick={() => { setDraft(resetPanels(draft, scope)); setFeedback("Widget kembali ke susunan awal. Simpan untuk menerapkan."); }}><RotateCcw size={15} />Atur ulang</Button>
          <Button disabled={busy} onClick={() => close()}>Batal</Button>
          <Button variant="primary" disabled={busy} onClick={() => void submit()}>{busy ? "Menyimpan…" : "Simpan"}</Button>
        </div>
      </footer>
    </div>
  </Dialog>;
}

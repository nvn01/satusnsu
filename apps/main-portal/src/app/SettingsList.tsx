import { useRef, type ReactNode } from "react";
import { ChevronDown, ChevronUp, Eye, EyeOff, GripVertical } from "lucide-react";
import { arrange, moveItem, toggleItem, type Item, type Panels } from "../lib/dashboard-layout";
import { Button } from "./ui/Button";
import styles from "./dashboard-settings.module.css";

export function SettingsList({ panelKey: key, items, draft, busy, update, child, orderOnly = false }: {
  panelKey: string; items: Item[]; draft: Panels; busy: boolean; orderOnly?: boolean;
  update: (next: Panels, message: string) => void; child?: (item: Item) => ReactNode;
}) {
  const dragging = useRef<{ key: string; id: string } | null>(null);
  const panel = draft[key] ?? { order: [], hidden: [] };
  const sorted = arrange(items, panel, item => item.id, true);
  function move(from: string, to: string) {
    const result = moveItem(items, panel, from, to);
    if (result === panel) return;
    update({ ...draft, [key]: result }, sorted.find(item => item.id === from)?.label + " pindah ke urutan " + (sorted.findIndex(item => item.id === to) + 1) + ".");
  }
  return <ol className={styles.list}>{sorted.map((item, index) => {
    const hidden = !orderOnly && panel.hidden.includes(item.id);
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
        {!orderOnly && <Button variant={hidden ? "quiet" : "accent"} size="icon" title={action + item.label} aria-label={action + item.label} disabled={busy} onClick={() => {
          update({ ...draft, [key]: toggleItem(panel, item.id) }, item.label + (hidden ? " ditampilkan." : " disembunyikan."));
        }}>{hidden ? <EyeOff size={17} /> : <Eye size={17} />}</Button>}
      </div>
      {!hidden && more}
    </li>;
  })}</ol>;
}

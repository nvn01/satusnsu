"use client";

import { useEffect, useRef, useState, type PointerEvent } from "react";
import { ChevronDown, ChevronUp, GripVertical } from "lucide-react";
import styles from "./dashboard-settings.module.css";

type Drag = {
  pointer: number; x: number; y: number; startX: number; startY: number;
  origin: HTMLElement; target?: HTMLElement; ghost?: HTMLElement; frame?: number;
};

function clear(drag: Drag) {
  if (drag.frame) cancelAnimationFrame(drag.frame);
  drag.ghost?.remove();
  delete drag.origin.dataset.dragging;
  if (drag.target) delete drag.target.dataset.drop;
}

function draw(drag: Drag, list: string) {
  const { x, y, origin, ghost } = drag;
  if (!ghost) return;
  ghost.style.left = Math.max(8, Math.min(x + 12, innerWidth - ghost.offsetWidth - 8)) + "px";
  ghost.style.top = Math.max(8, Math.min(y + 12, innerHeight - ghost.offsetHeight - 8)) + "px";
  const tile = document.elementFromPoint(x, y)?.closest<HTMLElement>("[data-widget-list]");
  const target = tile && tile !== origin && tile.dataset.widgetList === list ? tile : undefined;
  if (drag.target !== target) {
    if (drag.target) delete drag.target.dataset.drop;
    drag.target = target;
    if (target) target.dataset.drop = "true";
  }
  const step = y < 74 ? -12 : y > innerHeight - 56 ? 12 : 0;
  if (step) window.scrollBy({ top: step, behavior: "instant" });
  if (step && !drag.frame) drag.frame = requestAnimationFrame(() => {
    drag.frame = undefined;
    draw(drag, list);
  });
}

export function MoveHandle({ list, label, busy, previous, next, move }: {
  list: string; label: string; busy: boolean; previous?: string; next?: string; move: (id: string) => void;
}) {
  const drag = useRef<Drag | null>(null);
  const dragged = useRef(false);
  const button = useRef<HTMLButtonElement>(null);
  const [options, setOptions] = useState(false);
  useEffect(() => {
    function cancel() {
      if (drag.current) clear(drag.current);
      drag.current = null;
    }
    const escape = (e: KeyboardEvent) => { if (e.key === "Escape") cancel(); };
    window.addEventListener("blur", cancel);
    window.addEventListener("keydown", escape);
    return () => {
      window.removeEventListener("keydown", escape);
      window.removeEventListener("blur", cancel);
      cancel();
    };
  }, []);
  function begin(e: PointerEvent<HTMLButtonElement>) {
    const origin = e.currentTarget.closest<HTMLElement>("[data-widget-list]");
    if (busy || !origin || !e.isPrimary || e.button !== 0) return;
    dragged.current = false;
    e.currentTarget.setPointerCapture(e.pointerId);
    drag.current = { pointer: e.pointerId, origin, x: e.clientX, y: e.clientY, startX: e.clientX, startY: e.clientY };
  }
  function update(e: PointerEvent<HTMLButtonElement>) {
    const state = drag.current;
    if (!state || state.pointer !== e.pointerId) return;
    state.x = e.clientX;
    state.y = e.clientY;
    if (!state.ghost) {
      if (Math.hypot(state.x - state.startX, state.y - state.startY) < 5) return;
      setOptions(false);
      dragged.current = true;
      state.origin.dataset.dragging = "true";
      state.ghost = document.createElement("span");
      state.ghost.setAttribute("aria-hidden", "true");
      state.ghost.className = styles.ghost;
      state.ghost.textContent = label;
      document.body.append(state.ghost);
    }
    draw(state, list);
  }
  function finish(e: PointerEvent<HTMLButtonElement>) {
    const state = drag.current;
    if (!state || state.pointer !== e.pointerId) return;
    const target = state.target?.dataset.widgetId;
    clear(state);
    drag.current = null;
    if (e.type === "pointerup" && target && !busy) move(target);
  }
  function step(id?: string) {
    if (!id || busy) return;
    setOptions(false);
    button.current?.focus({ preventScroll: true });
    move(id);
  }
  return <span className={styles.move} onBlur={e => {
    if (!e.currentTarget.contains(e.relatedTarget)) setOptions(false);
  }}>
    <button type="button" className={styles.grip} ref={button} aria-label={"Pindahkan " + label}
      title="Seret untuk memindahkan atau gunakan tombol panah" aria-expanded={options} aria-disabled={busy}
      onPointerDown={begin} onPointerMove={update} onPointerUp={finish} onPointerCancel={finish} onLostPointerCapture={finish}
      onClick={e => { if (!busy && (!e.detail || !dragged.current)) setOptions(value => !value); }}
      onKeyDown={e => {
        if (e.key === "Escape") setOptions(false);
        if (!["ArrowUp", "ArrowDown", "ArrowRight", "ArrowLeft"].includes(e.key)) return;
        e.preventDefault();
        step(["ArrowLeft", "ArrowUp"].includes(e.key) ? previous : next);
      }}><GripVertical size={17} aria-hidden /></button>
    {options && <span className={styles.steps}>
      <button type="button" aria-label={"Majukan " + label} title="Pindah lebih awal" disabled={!previous || busy} onClick={() => step(previous)}><ChevronUp size={16} /></button>
      <button type="button" aria-label={"Mundurkan " + label} title="Pindah lebih akhir" disabled={!next || busy} onClick={() => step(next)}><ChevronDown size={16} /></button>
    </span>}
  </span>;
}

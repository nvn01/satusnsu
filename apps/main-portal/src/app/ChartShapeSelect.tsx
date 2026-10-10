"use client";

import { useEffect, useId, useRef, useState, type KeyboardEvent } from "react";
import { ChartBar, ChartBarStacked, ChartColumn, ChartColumnIncreasing, ChartColumnStacked, ChartLine, ChartNoAxesCombined, ChartPie, Check, ChevronDown, CircleDot, Grid3X3, Map, Table2, Target, type LucideIcon } from "lucide-react";
import styles from "./chart-shape-select.module.css";

type Option = { value: string; label: string };
const icons: Record<string, LucideIcon> = { bar: ChartBar, "grouped-bar": ChartBar, "stacked-bar": ChartBarStacked, column: ChartColumn, "grouped-column": ChartColumnIncreasing, "stacked-column": ChartColumnStacked, line: ChartLine, pie: ChartPie, doughnut: ChartPie, heatmap: Grid3X3, map: Map, dot: CircleDot, bullet: Target, target: Target, progress: ChartBarStacked, "summary-table": Table2 };

export default function ChartShapeSelect({ value, options, nativeType, disabled, onChange }: { value: string; options: Option[]; nativeType?: string; disabled: boolean; onChange: (value: string) => void }) {
  const id = useId();
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const items = useRef<(HTMLButtonElement | null)[]>([]);
  const choices = [{ value: "", label: "Sesuai grafik" }, ...options];
  const selectedIndex = Math.max(0, choices.findIndex(option => option.value === value));
  const SelectedIcon = icons[value || nativeType || ""] ?? ChartNoAxesCombined;
  const expanded = open && !disabled;
  useEffect(() => {
    if (!expanded) return;
    items.current[selectedIndex]?.focus();
    const outside = (event: PointerEvent) => { if (!root.current?.contains(event.target as Node)) setOpen(false); };
    document.addEventListener("pointerdown", outside);
    return () => document.removeEventListener("pointerdown", outside);
  }, [expanded, selectedIndex]);
  function close() { setOpen(false); trigger.current?.focus(); }
  function navigate(event: KeyboardEvent<HTMLButtonElement>, index: number) {
    let next = index;
    if (event.key === "ArrowDown") next = (index + 1) % choices.length;
    else if (event.key === "ArrowUp") next = (index - 1 + choices.length) % choices.length;
    else if (event.key === "Home") next = 0;
    else if (event.key === "End") next = choices.length - 1;
    else if (event.key === "Escape") { event.preventDefault(); close(); return; }
    else if (event.key === "Tab") { setOpen(false); return; }
    else return;
    event.preventDefault(); items.current[next]?.focus();
  }
  return <div className={styles.root} ref={root} onBlur={event => { if (!event.currentTarget.contains(event.relatedTarget)) setOpen(false); }}>
    <span id={`${id}-label`} className={styles.label}>Bentuk grafik</span>
    <button ref={trigger} type="button" className={styles.trigger} aria-labelledby={`${id}-label ${id}-value`} aria-haspopup="listbox" aria-expanded={expanded} aria-controls={expanded ? id : undefined} disabled={disabled} onClick={() => setOpen(!open)} onKeyDown={event => { if (["ArrowDown", "ArrowUp"].includes(event.key)) { event.preventDefault(); setOpen(true); } }}>
      <SelectedIcon size={20} strokeWidth={1.7} aria-hidden="true" /><span id={`${id}-value`}>{choices[selectedIndex].label}</span><ChevronDown size={16} aria-hidden="true" />
    </button>
    {expanded && <div id={id} className={styles.menu} role="listbox" aria-labelledby={`${id}-label`}>{choices.map((option, index) => {
      const Icon = icons[option.value || nativeType || ""] ?? ChartNoAxesCombined;
      return <button ref={node => { items.current[index] = node; }} key={option.value} type="button" role="option" tabIndex={-1} aria-selected={option.value === value} className={!option.value ? styles.defaultOption : undefined} onKeyDown={event => navigate(event, index)} onClick={() => { close(); onChange(option.value); }}><Icon size={21} strokeWidth={1.7} aria-hidden="true" /><span>{option.label}</span>{option.value === value && <Check size={17} aria-hidden="true" />}</button>;
    })}</div>}
  </div>;
}

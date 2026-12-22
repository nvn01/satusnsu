"use client";

import { useEffect, useState, type RefObject } from "react";
import { ChevronDown } from "lucide-react";
import styles from "./sistu-form-guide.module.css";

type Guide = { sections: string[]; current: number; missing: number; scrollable: boolean };
const scrollSelector = "[data-editor-scroll], [data-maintenance-scroll]";
const sectionSelector = "[data-form-section]";
const requiredSelector = "input:required:enabled, select:required:enabled, textarea:required:enabled";

function missingFields(root: HTMLElement) {
  return Array.from(root.querySelectorAll<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>(requiredSelector))
    .filter(field => field.willValidate && field.validity.valueMissing);
}

function reveal(target: HTMLElement) {
  for (let parent = target.parentElement; parent && parent.tagName !== "DIALOG"; parent = parent.parentElement) {
    if (parent instanceof HTMLDetailsElement) parent.open = true;
  }
}

// Controls live outside the form. Navigating must never mark a record as modified.
export default function SistuFormGuide({ dialog, busy }: { dialog: RefObject<HTMLDialogElement | null>; busy: boolean }) {
  const [guide, setGuide] = useState<Guide>();
  useEffect(() => {
    const node = dialog.current;
    if (!node) return;
    let frame = 0;
    const update = () => {
      const body = node.querySelector<HTMLElement>(scrollSelector);
      if (!body) return;
      const markers = Array.from(body.querySelectorAll<HTMLElement>(sectionSelector));
      const sections = markers.map(marker => marker.dataset.formSection || "");
      const start = body.getBoundingClientRect().top + 36;
      const scrollable = body.scrollHeight - body.clientHeight > 5;
      const more = body.scrollHeight - body.clientHeight - body.scrollTop > 5;
      node.toggleAttribute("data-more-form-fields", more);
      const current = markers.reduce((index, marker, i) =>
        marker.getClientRects().length && marker.getBoundingClientRect().top <= start ? i : index, 0);
      const missing = missingFields(body).length;
      setGuide(previous => previous && previous.current === current && previous.missing === missing &&
        previous.scrollable === scrollable && previous.sections.length === sections.length &&
        sections.every((section, i) => section === previous.sections[i]) ? previous : { sections, current, missing, scrollable });
    };
    const schedule = () => {
      if (!frame) frame = requestAnimationFrame(() => { frame = 0; update(); });
    };
    const invalid = (event: Event) => { if (event.target instanceof HTMLElement) reveal(event.target); };
    const resize = new ResizeObserver(schedule), content = new MutationObserver(schedule);
    const body = node.querySelector<HTMLElement>(scrollSelector);
    if (body) resize.observe(body);
    content.observe(node, { childList: true, subtree: true, attributes: true, attributeFilter: ["open", "disabled", "required", "data-form-section"] });
    node.addEventListener("scroll", schedule, true);
    node.addEventListener("input", schedule, true);
    node.addEventListener("change", schedule, true);
    node.addEventListener("invalid", invalid, true);
    schedule();
    return () => {
      resize.disconnect(); content.disconnect(); cancelAnimationFrame(frame);
      node.removeEventListener("scroll", schedule, true);
      node.removeEventListener("input", schedule, true);
      node.removeEventListener("change", schedule, true);
      node.removeEventListener("invalid", invalid, true);
    };
  }, [dialog]);

  function go(index?: number) {
    const body = dialog.current?.querySelector<HTMLElement>(scrollSelector);
    if (!body) return;
    const target = index === undefined ? missingFields(body)[0] : body.querySelectorAll<HTMLElement>(sectionSelector)[index];
    if (!target) return;
    reveal(target);
    // Compact calibration hides its redundant first heading. Its first control
    // is still visible and focusable, including at 390 × 500.
    const anchor = target.getClientRects().length ? target
      : target.closest("section")?.querySelector<HTMLElement>("input:enabled, select:enabled, textarea:enabled");
    anchor?.focus({ preventScroll: true });
    if (index === 0) body.scrollTop = 0;
    else anchor?.scrollIntoView({ block: index === undefined ? "center" : "start", inline: "nearest" });
  }

  if (!guide?.scrollable) return null;
  const { sections, current, missing } = guide;
  return <div className={styles.guide}>
    {sections.length > 1 ? <label className={styles.destinations}>
      <select aria-label="Lompat ke bagian formulir" disabled={busy} value="" onChange={event => {
        if (event.target.value !== "") go(Number(event.target.value));
      }}>
        <option value="" disabled>{current + 1}/{sections.length} · {sections[current]}</option>
        {sections.map((label, index) => <option key={index} value={index}>{index + 1}. {label}</option>)}
      </select><ChevronDown size={14} aria-hidden />
    </label> : <span className={styles.hint}>Gulir untuk melihat isian lain ↓</span>}
    {missing > 0 && <button type="button" disabled={busy} onClick={() => go()} aria-label={"Ke isian wajib yang kosong, " + missing + " tersisa"}>{missing} wajib diisi</button>}
  </div>;
}

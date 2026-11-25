"use client";
import { useId, useLayoutEffect, useRef, useState, type ChangeEvent, type ClipboardEvent, type InputHTMLAttributes } from "react";
import { formatSistuRupiah, parseSistuRupiah } from "../lib/sistu-rupiah";

type Props = Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange" | "type" | "max" | "min" | "step"> & {
  value: number | null; onChange: (value: number | null) => void;
};

export default function SistuRupiahInput({ value, onChange, ...props }: Props) {
  const errorId = useId();
  const [error, setError] = useState("");
  const caret = useRef<{ input: HTMLInputElement; position: number } | null>(null);
  const [selectionVersion, setSelectionVersion] = useState(0);
  useLayoutEffect(() => {
    const pending = caret.current;
    caret.current = null;
    if (pending?.input.isConnected && document.activeElement === pending.input) {
      pending.input.setSelectionRange(pending.position, pending.position);
    }
  }, [value, selectionVersion]);
  function apply(input: HTMLInputElement, text: string, digitsBeforeCaret?: number) {
    const parsed = parseSistuRupiah(text);
    input.setCustomValidity(parsed.error || "");
    setError(parsed.error || "");
    if (parsed.error) return;
    if (digitsBeforeCaret !== undefined) {
      const formatted = formatSistuRupiah(parsed.value);
      let position = 0, digits = 0;
      while (position < formatted.length && digits < digitsBeforeCaret) {
        if (/\d/.test(formatted[position])) digits++;
        position++;
      }
      // Restore during the controlled render, before a following select-all or
      // paste event. A delayed animation frame can overwrite that new selection.
      caret.current = { input, position };
      setSelectionVersion(version => version + 1);
    }
    onChange(parsed.value);
  }
  function edit(event: ChangeEvent<HTMLInputElement>) {
    const input = event.currentTarget;
    const native = event.nativeEvent as InputEvent;
    const typingDigit = native.inputType === "insertText" && /^\d$/.test(native.data || "");
    const deleting = native.inputType?.startsWith("delete");
    const typed = typingDigit || deleting;
    apply(input, typed ? input.value.replace(/,/g, "") : input.value,
      input.value.slice(0, input.selectionStart ?? input.value.length).replace(/\D/g, "").length);
  }
  function paste(event: ClipboardEvent<HTMLInputElement>) {
    event.preventDefault();
    const input = event.currentTarget;
    const start = input.selectionStart ?? 0, end = input.selectionEnd ?? input.value.length;
    const pasted = parseSistuRupiah(event.clipboardData.getData("text"));
    if (pasted.error) { input.setCustomValidity(pasted.error); setError(pasted.error); return; }
    const before = input.value.slice(0, start).replace(/,/g, "");
    const after = input.value.slice(end).replace(/,/g, "");
    const inserted = pasted.value === null ? "" : String(pasted.value);
    apply(input, before + inserted + after, before.length + inserted.length);
  }
  return <>
    <input {...props} type="text" inputMode="numeric" value={formatSistuRupiah(value)} onChange={edit} onPaste={paste}
      aria-invalid={!!error} aria-describedby={[props["aria-describedby"], error ? errorId : ""].filter(Boolean).join(" ") || undefined} />
    {error && <small id={errorId} role="alert">{error}</small>}
  </>;
}

"use client";

import { useEffect, useRef, type ReactNode, type RefObject } from "react";
import { createPortal } from "react-dom";

type Props = {
  titleId: string;
  busy: boolean;
  onCancel: () => void;
  children: ReactNode;
  className: string;
  dialogRef?: RefObject<HTMLDialogElement | null>;
};

export function Dialog({ titleId, busy, onCancel, children, className, dialogRef }: Props) {
  const fallback = useRef<HTMLDialogElement>(null);
  const dialog = dialogRef ?? fallback;
  useEffect(() => {
    const node = dialog.current, overflow = document.body.style.overflow;
    const trigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    document.body.style.overflow = "hidden";
    node?.showModal();
    return () => {
      node?.close();
      document.body.style.overflow = overflow;
      if (trigger?.isConnected && trigger.getClientRects().length && !trigger.closest("[inert]")) trigger.focus({ preventScroll: true });
    };
  }, [dialog]);
  return createPortal(<dialog ref={dialog} data-slot="dialog" className={className} aria-labelledby={titleId} onCancel={event => {
    event.preventDefault();
    if (!busy) onCancel();
  }}>{children}</dialog>, document.body);
}

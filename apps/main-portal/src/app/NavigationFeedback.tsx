"use client";

import { useEffect, useState } from "react";
import { usePathname, useSearchParams } from "next/navigation";
import { LoaderCircle } from "lucide-react";

export function startPortalNavigation(href: string) {
  window.dispatchEvent(new CustomEvent("portal-navigation", { detail: href }));
}

export default function NavigationFeedback() {
  const pathname = usePathname();
  const search = useSearchParams().toString();
  const route = pathname + (search ? "?" + search : "");
  const [pending, setPending] = useState<{ from: string; to: string } | null>(null);
  useEffect(() => {
    let timeout: number | undefined;
    function start(href: string) {
      const url = new URL(href, window.location.href);
      const from = window.location.pathname + window.location.search;
      const to = url.pathname + url.search;
      if (url.origin !== window.location.origin || from === to) return;
      setPending({ from, to });
      window.clearTimeout(timeout);
      timeout = window.setTimeout(() => setPending(null), 15_000);
    }
    const navigate = (event: Event) => start((event as CustomEvent<string>).detail);
    const click = (event: MouseEvent) => {
      if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      const link = event.target instanceof Element ? event.target.closest<HTMLAnchorElement>("a[href]") : null;
      if (link && !link.download && (!link.target || link.target === "_self")) start(link.href);
    };
    window.addEventListener("portal-navigation", navigate);
    document.addEventListener("click", click, true);
    return () => { window.clearTimeout(timeout); window.removeEventListener("portal-navigation", navigate); document.removeEventListener("click", click, true); };
  }, []);
  if (!pending || route !== pending.from || route === pending.to) return null;
  return <div className="navigation-feedback" role="status"><LoaderCircle size={17} aria-hidden="true" /><span>Memuat halaman…</span></div>;
}

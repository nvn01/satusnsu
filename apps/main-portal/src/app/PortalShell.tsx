"use client";

import { Suspense, useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react";
import { BookOpen, ChartNoAxesColumn, ChevronDown, ChevronRight, ClipboardCheck, FileSpreadsheet, FolderOpen, LayoutDashboard, ListChecks, Menu, ShieldCheck, Thermometer, Users, Wrench, X } from "lucide-react";
import Image from "next/image";
import Link from "./PortalRouting";
import { usePathname, useSearchParams, usePortalRoute } from "./PortalRouting";
import { apiFetch } from "../lib/portal-api";
import { analysisPath, analysisRoutePage } from "../lib/analysis-pages";
import { arrange } from "../lib/dashboard-layout";
import { navigationForProfile, pagesForProfile, visiblePagesForProfile, profileLabel } from "../lib/executive-pages";
import { PortalControls } from "../lib/use-portal-resource";
import { usePortalAccount } from "./PortalAccount";
import NavigationFeedback from "./NavigationFeedback";
import InsightSearch from "./InsightSearch";
import { useDismissibleDetails } from "../lib/use-dismissible-details";
import { defaultSistuLab } from "../lib/sistu";
import { sistuScopeHref } from "../lib/sistu-subscopes";
import { reportUI } from "../lib/portal-observation";
import { akipNavigationHref, type AkipSection } from "../lib/akip";

type IconName = "dashboard" | "science" | "qms" | "service" | "cooperation" | "financial" | "reports" | "equipment";
const labNavigation = [
  { title: "Peralatan", links: [
    { path: "equipment", label: "Inventaris alat", icon: Wrench },
    { path: "recalibration", label: "Rekalibrasi", icon: ClipboardCheck },
    { path: "insitu", label: "Alat keluar & kembali", icon: FolderOpen },
    { path: "maintenance", label: "Pemeliharaan", icon: Wrench },
  ] },
  { title: "Rekaman lab", links: [
    { path: "documents", label: "Dokumen & bukti", icon: FolderOpen },
    { path: "environment", label: "Pengamatan ruangan", icon: Thermometer },
    { path: "personnel", label: "Personel", icon: Users },
  ] },
  { title: "Mutu & pelaporan", links: [
    { path: "quality", label: "Tindakan mutu", icon: ShieldCheck },
    { path: "capabilities", label: "Metode & kapabilitas", icon: BookOpen },
    { path: "overview", label: "Rekap lab", icon: ChartNoAxesColumn },
  ] },
];
const subscribeDate = () => () => undefined;
const currentDate = () => new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric", weekday: "long", timeZone: "Asia/Jakarta" }).format(new Date());
const desktopNavigationQuery = "(min-width: 921px)";
function subscribeNavigationViewport(onChange: () => void) {
  const query = window.matchMedia(desktopNavigationQuery);
  query.addEventListener("change", onChange);
  return () => query.removeEventListener("change", onChange);
}
const desktopNavigationSnapshot = () => window.matchMedia(desktopNavigationQuery).matches;
// The parser may already have opened the drawer before hydration. Adopt its
// visible state, including disclosures, then detach the temporary listeners.
declare global {
  interface Window {
    snsuNavigation?: {
      desktop: boolean;
      mobile: boolean;
      groups: Record<string, boolean>;
      release: () => void;
    };
  }
}
const initialDrawer = () => typeof window === "undefined" ? undefined : window.snsuNavigation;
const menuBound = () => true;
const menuBootstrapped = () => Boolean(initialDrawer());
const serverNavigationSnapshot = () => initialDrawer() ? desktopNavigationSnapshot() : true;

function drawerGroups(path: string) {
  return Object.fromEntries(Object.entries(initialDrawer()?.groups ?? {}).map(([name, open]) => [name, { open, path }]));
}

function Icon({ name }: { name: IconName }) {
  if (name === "equipment") return <Wrench size={20} strokeWidth={1.8} aria-hidden="true" />;
  const common = { width: 20, height: 20, viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", strokeWidth: 1.8, strokeLinecap: "round" as const, strokeLinejoin: "round" as const, "aria-hidden": true };
  if (name === "dashboard") return <svg {...common}><rect x="3" y="3" width="7" height="7" rx="1" /><rect x="14" y="3" width="7" height="7" rx="1" /><rect x="3" y="14" width="7" height="7" rx="1" /><rect x="14" y="14" width="7" height="7" rx="1" /></svg>;
  if (name === "science") return <svg {...common}><path d="M9 3h6" /><path d="M10 3v6l-5.2 8.4A2.3 2.3 0 0 0 6.8 21h10.4a2.3 2.3 0 0 0 2-3.6L14 9V3" /><path d="M7.4 16h9.2" /></svg>;
  if (name === "qms") return <svg {...common}><path d="m12 3 7 3v5c0 4.7-2.8 8-7 10-4.2-2-7-5.3-7-10V6l7-3Z" /><path d="m9 12 2 2 4-4" /></svg>;
  if (name === "service") return <svg {...common}><path d="M4 5h16v14H4z" /><path d="M8 3v4M16 3v4M4 10h16" /><path d="m9 15 2 2 4-4" /></svg>;
  if (name === "cooperation") return <svg {...common}><circle cx="8" cy="8" r="3" /><circle cx="17" cy="9" r="2.5" /><path d="M3 20c.5-4 2.2-6 5-6s4.5 2 5 6" /><path d="M14 15c3.5-.4 5.7 1.2 6.5 4.5" /></svg>;
  if (name === "reports") return <svg {...common}><path d="M14 3H5v18h14V8z" /><path d="M14 3v5h5M8 12h8M8 16h8" /></svg>;
  return <svg {...common}><path d="M4 20V10M9 20V4M15 20v-7M20 20V7" /><path d="M2 20h20" /></svg>;
}

export default function PortalShell({ children, title = "Dashboard Kinerja SNSU MRB", subtitle = "Rekap capaian, layanan, dan kegiatan laboratorium.", section }: { children: React.ReactNode; title?: string; subtitle?: string; section?: string }) {
  const pathname = usePathname();
  const route = usePortalRoute();
  const searchParams = useSearchParams();
  const [groupOverrides, setGroupOverrides] = useState<Record<string, { open: boolean; path: string }>>(() => drawerGroups(pathname));
  const [navScrolling, setNavScrolling] = useState(false);
  const scrollTimeout = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const [desktopSidebarOpen, setDesktopSidebarOpen] = useState(() => initialDrawer()?.desktop ?? true);
  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(() => initialDrawer()?.mobile ?? false);
  const menuReady = useSyncExternalStore(subscribeDate, menuBound, menuBootstrapped);
  const attachNavigation = useCallback((shell: HTMLDivElement | null) => {
    if (!shell) return;
    shell.dataset.interactive = "true";
    const drawer = initialDrawer();
    if (!drawer) return;
    // A click may have arrived while React yielded during hydration.
    setDesktopSidebarOpen(drawer.desktop);
    setMobileSidebarOpen(drawer.mobile);
    if (Object.keys(drawer.groups).length) setGroupOverrides(drawerGroups(pathname));
    drawer.release();
  }, [pathname]);
  const isDesktop = useSyncExternalStore(subscribeNavigationViewport, desktopNavigationSnapshot, serverNavigationSnapshot);
  const sidebarOpen = isDesktop ? desktopSidebarOpen : mobileSidebarOpen;
  const sidebarRef = useRef<HTMLElement>(null);
  const menuButtonRef = useRef<HTMLButtonElement>(null);
  const accountRef = useDismissibleDetails();
  const { user } = usePortalAccount();
  const profile = user?.profile;
  const panels = profile === "mrb" || profile === "tk" ? user?.dashboard?.panels : undefined;
  const navigationGroups = arrange(profile ? navigationForProfile(profile, user?.laboratories) : [], panels?.menu, group => group.section);
  const analysisPages = profile ? visiblePagesForProfile(profile) : [];
  const [, routeSection, routeSlug] = pathname.split("/");
  const currentPage = profile ? analysisRoutePage(pagesForProfile(profile), routeSection, routeSlug) : undefined;
  const label = profile ? profileLabel(profile) : "SNSU";
  const labContext = searchParams.get("lab") || defaultSistuLab(profile, user?.laboratories);
  const [signingOut, setSigningOut] = useState(false);
  const [signOutError, setSignOutError] = useState("");
  const [changingContext, setChangingContext] = useState(false);
  const [contextError, setContextError] = useState("");
  const [sourceStale, setSourceStale] = useState(false);
  useEffect(() => { if (user?.username) reportUI("page_view"); }, [pathname, user?.username]);
  useEffect(() => {
    const error = (event: ErrorEvent) => { if (!event.filename || event.filename.startsWith(window.location.origin + "/")) reportUI("frontend_error", "UNHANDLED_FRONTEND_ERROR"); };
    const rejection = (event: PromiseRejectionEvent) => { if (!(event.reason instanceof DOMException && event.reason.name === "AbortError")) reportUI("frontend_error", "UNHANDLED_FRONTEND_ERROR"); };
    window.addEventListener("error", error); window.addEventListener("unhandledrejection", rejection);
    return () => { window.removeEventListener("error", error); window.removeEventListener("unhandledrejection", rejection); };
  }, []);
  useEffect(() => { const notify = () => setSourceStale(true); window.addEventListener("portal:source-stale", notify); return () => window.removeEventListener("portal:source-stale", notify); }, []);
  useEffect(() => () => clearTimeout(scrollTimeout.current), []);
  useEffect(() => {
    if (isDesktop || !mobileSidebarOpen) return;
    const previousOverflow = document.body.style.overflow;
    const menuButton = menuButtonRef.current;
    document.body.style.overflow = "hidden";
    // Visibility can settle after the first frame, including with reduced
    // motion. Focus a live, visible control once the drawer is available.
    let focusFrame = 0;
    function focusNavigation() {
      const sidebar = sidebarRef.current;
      if (!sidebar || sidebar.contains(document.activeElement)) return;
      if (sidebar.inert || window.getComputedStyle(sidebar).visibility !== "visible") {
        focusFrame = window.requestAnimationFrame(focusNavigation);
        return;
      }
      const controls = Array.from(sidebar.querySelectorAll<HTMLElement>("button:not(:disabled), a[href], [tabindex='0']")).filter(node => !node.closest("[inert]") && node.getClientRects().length > 0 && window.getComputedStyle(node).visibility === "visible");
      const activeLink = controls.find(node => node.matches("a[aria-current='page']"));
      const target = activeLink ?? controls[0];
      if (!target) {
        focusFrame = window.requestAnimationFrame(focusNavigation);
        return;
      }
      target.focus({ preventScroll: true });
    }
    focusFrame = window.requestAnimationFrame(focusNavigation);
    function handleNavigationKey(event: KeyboardEvent) {
      if (event.key === "Escape") {
        event.preventDefault();
        setMobileSidebarOpen(false);
      } else if (event.key === "Tab") {
        const controls = Array.from(sidebarRef.current?.querySelectorAll<HTMLElement>("button:not(:disabled), a[href], [tabindex='0']") ?? []).filter(node => !node.closest("[inert]") && node.getClientRects().length > 0);
        const first = controls?.[0];
        const last = controls?.[controls.length - 1];
        if (!sidebarRef.current?.contains(document.activeElement)) {
          event.preventDefault();
          (event.shiftKey ? last : first)?.focus();
        } else if (event.shiftKey && document.activeElement === first) {
          event.preventDefault();
          last?.focus();
        } else if (!event.shiftKey && document.activeElement === last) {
          event.preventDefault();
          first?.focus();
        }
      }
    }
    document.addEventListener("keydown", handleNavigationKey);
    return () => {
      window.cancelAnimationFrame(focusFrame);
      document.body.style.overflow = previousOverflow;
      document.removeEventListener("keydown", handleNavigationKey);
      menuButton?.focus();
    };
  }, [isDesktop, mobileSidebarOpen]);
  const initials = user?.displayName.split(" ").map((part) => part[0]).slice(0, 2).join("") ?? "··";
  const jobTitle = user?.role === "snsu_tk_director" ? "Direktur SNSU TK" : user?.jobTitle ?? "";
  async function signOut() {
    if (signingOut) return;
    setSigningOut(true);
    setSignOutError("");
    try {
      const response = await apiFetch("/api/auth/logout", { method: "POST", credentials: "same-origin", cache: "no-store" });
      if (!response.ok) throw new Error("Logout gagal");
      window.location.replace("/login");
    } catch {
      setSignOutError("Gagal keluar. Coba lagi.");
      setSigningOut(false);
    }
  }
  async function changeContext(role: string) {
    if (changingContext || role === user?.role) return;
    setChangingContext(true); setContextError("");
    try {
      const response = await apiFetch("/api/auth/context", { method: "POST", credentials: "same-origin", cache: "no-store", headers: { "Content-Type": "application/json", "X-SatuSNSU-Request": "portal" }, body: JSON.stringify({ role }) });
      if (!response.ok) { const body = await response.json().catch(() => null); throw new Error(body?.error || "Konteks tugas belum dapat diganti."); }
      // Reload the authenticated shell so old role data cannot survive a switch.
      window.location.replace("/");
    } catch (cause) { setContextError(cause instanceof Error ? cause.message : "Konteks tugas belum dapat diganti."); setChangingContext(false); }
  }
  const today = useSyncExternalStore(subscribeDate, currentDate, () => "");
  function toggleSidebar() {
    if (isDesktop) setDesktopSidebarOpen((open) => !open);
    else setMobileSidebarOpen((open) => !open);
  }

  const akipContext = section === "akip";
  const labHome = pathname === "/" || pathname === "/sistu/overview";
  const labRecap = searchParams.has("recap") || searchParams.get("view") === "recap";
  const labSection = route?.label || (labHome ? labRecap ? "Rekap lab" : "Ruang kerja lab" : labNavigation.flatMap(group => group.links).find(item => pathname === "/sistu/" + item.path)?.label || title);
  const sistuOperations = profile === "lab" && (labHome || section === "sistu" && Boolean(currentPage));
  const compactDirector = akipContext || profile === "admin" || profile === "akip" || profile === "up" || (profile === "mrb" || profile === "deputy") && !!currentPage || profile === "deputy" && pathname === "/" || currentPage?.slug === "manual-up" || section === "reports" || profile === "tk" && currentPage?.section === "financial" && currentPage.slug === "pnbp";
  return <div ref={attachNavigation} data-executive-elements={pathname === "/" && (profile === "mrb" || profile === "tk" || profile === "deputy") ? "" : undefined} className={`app-shell${profile === "lab" ? " lab-shell" : ""}${akipContext ? " akip-shell" : ""}${akipContext || sistuOperations ? " operations-shell" : ""}${compactDirector ? " compact-director-shell" : ""}${desktopSidebarOpen ? "" : " sidebar-collapsed"}${mobileSidebarOpen ? " sidebar-mobile-open" : ""}`}>
    <a className="skip-link" href="#page-content" inert={!isDesktop && mobileSidebarOpen}>Langsung ke isi halaman</a>
    <aside id="dashboard-navigation" ref={sidebarRef} className="sidebar" aria-hidden={!sidebarOpen} inert={!sidebarOpen}>
      <div className="brand-block"><Link href="/" className="brand-home" title="Buka halaman utama" onClick={() => setMobileSidebarOpen(false)}><Image className="brand-mark" src="/snsu-si-logo.png" alt="" width={58} height={58} priority /><div><strong>SATU SNSU</strong><span>{profile === "lab" ? "Sistem mutu laboratorium" : "Data & Kinerja"}</span></div></Link><button className="sidebar-close" type="button" aria-label="Tutup navigasi" onClick={() => setMobileSidebarOpen(false)}><X size={20} aria-hidden="true" /></button></div>
      <nav className="main-nav" aria-label="Navigasi utama" data-scrolling={navScrolling} onScroll={() => { setNavScrolling(true); clearTimeout(scrollTimeout.current); scrollTimeout.current = setTimeout(() => setNavScrolling(false), 900); }}><p className="nav-label">{profile === "lab" ? "Sistu · Laboratorium" : "Menu utama · " + label}</p>
        {profile === "lab" ? <Link href={sistuScopeHref("overview", searchParams, { lab: labContext, year: "", subscope: "", measurement: "" })} className={`nav-parent${labHome && !labRecap ? " active" : ""}`} aria-current={labHome && !labRecap ? "page" : undefined} onClick={() => setMobileSidebarOpen(false)}><span className="nav-icon"><LayoutDashboard size={20} strokeWidth={1.8} aria-hidden="true" /></span><span>Ruang kerja lab</span></Link> :
        profile !== "cooperation" && profile !== "admin" && profile !== "akip" && profile !== "up" && profile !== "service" ? <Link href="/" className={`nav-parent${pathname === "/" ? " active" : ""}`} aria-current={pathname === "/" ? "page" : undefined} onClick={() => setMobileSidebarOpen(false)}><span className="nav-icon"><Icon name="dashboard" /></span><span>Dashboard</span></Link> : null}
        {navigationGroups.map(group => {
          if (profile === "akip" && group.section === "akip") return <div key="akip" className="nav-group">{analysisPages.filter(item => item.section === "akip").map(item => {
            const NavIcon = item.slug === "overview" ? LayoutDashboard : item.slug === "indicators" ? ClipboardCheck : item.slug === "ro" ? ListChecks : item.slug === "evidence" ? FolderOpen : FileSpreadsheet;
            const active = pathname === analysisPath(item) || item.slug === "overview" && ["/", "/akip", "/akip/"].includes(pathname);
            return <Link key={item.slug} className={`nav-parent${active ? " active" : ""}`} href={akipNavigationHref(item.slug as AkipSection, searchParams)} aria-current={active ? "page" : undefined} onClick={() => setMobileSidebarOpen(false)}><span className="nav-icon"><NavIcon size={20} strokeWidth={1.8} aria-hidden="true" /></span><span>{item.label}</span></Link>;
          })}</div>;
          if (profile === "lab" && group.section === "sistu") return labNavigation.map(({ title, links }) => <div key={title} className="nav-group">
            <p className="nav-label">{title}</p>
            {links.map(({ path, label, icon: NavIcon }) => {
              const recap = path === "overview";
              const active = recap ? labHome && labRecap : pathname === "/sistu/" + path;
              const href = sistuScopeHref(path, searchParams, { lab: labContext, ...(recap ? { view: "recap" } : { year: "", subscope: "", measurement: "" }) });
              return <Link key={path} href={href} className={`nav-parent${active ? " active" : ""}`} aria-current={active ? "page" : undefined} onClick={() => setMobileSidebarOpen(false)}><span className="nav-icon"><NavIcon size={20} strokeWidth={1.8} aria-hidden="true" /></span><span>{label}</span></Link>;
            })}
          </div>);
          if (group.href) { const active = profile === "admin" ? pathname === group.href || group.href === "/admin-data" && pathname === "/" : profile === "up" ? pathname === group.href || pathname === "/" : group.section === "services" ? pathname === group.href : section === group.section; return <Link href={group.href} key={group.href} className={`nav-parent${active ? " active" : ""}`} aria-current={active ? "page" : undefined} onClick={() => setMobileSidebarOpen(false)}><span className="nav-icon"><Icon name={group.icon} /></span><span>{group.label}</span></Link>; }
          const links = arrange(analysisPages.filter(page => page.section === group.section), panels?.["menu." + group.section], page => page.slug);
          if (!links.length) return null;
          const override = groupOverrides[group.section];
          const expanded = override?.path === pathname ? override.open : section === group.section || override?.open === true;
          return <div className="nav-group" key={group.section}>
            <button className={`nav-parent${section === group.section ? " active" : ""}`} type="button" aria-expanded={expanded} aria-controls={"nav-" + group.section} onClick={() => setGroupOverrides(previous => ({ ...previous, [group.section]: { open: !expanded, path: pathname } }))}><span className="nav-icon"><Icon name={group.icon} /></span><span>{group.label}</span><ChevronDown className="nav-chevron" size={16} aria-hidden="true" /></button>
            <div className="nav-disclosure" id={"nav-" + group.section} data-expanded={expanded} aria-hidden={!expanded} inert={!expanded}><div className="nav-children"><div className="nav-links">{links.map(page => <Link href={page.section === "akip" ? akipNavigationHref(page.slug as AkipSection, searchParams) : analysisPath(page)} key={page.slug} className={currentPage?.section === page.section && currentPage.slug === page.slug ? "active" : undefined} aria-current={currentPage?.section === page.section && currentPage.slug === page.slug ? "page" : undefined} onClick={() => setMobileSidebarOpen(false)}>{page.label}</Link>)}</div></div></div>
          </div>;
        })}
      </nav>
    </aside>
    <button className="sidebar-scrim" type="button" aria-label="Tutup navigasi" tabIndex={-1} onClick={() => setMobileSidebarOpen(false)} />
    <main className="main-area" inert={!isDesktop && mobileSidebarOpen}>
      <div className="topbar">
        <button ref={menuButtonRef} className="menu-button" disabled={!menuReady} type="button" aria-label={sidebarOpen ? "Tutup navigasi" : "Buka navigasi"} aria-controls="dashboard-navigation" aria-expanded={sidebarOpen} onClick={toggleSidebar}><Menu size={24} strokeWidth={2} aria-hidden="true" /></button>
        {profile === "lab" && <div className="lab-topbar-context"><span>Sistu</span><ChevronRight size={14} aria-hidden="true" /><strong>{labSection}</strong></div>}
        <PortalControls>
          <div className="date-block"><strong>{today}</strong></div>
          {profile && profile !== "lab" && profile !== "service" && profile !== "cooperation" && profile !== "admin" && profile !== "akip" && profile !== "up" && <InsightSearch profile={profile} onOpen={() => { setMobileSidebarOpen(false); if (accountRef.current) accountRef.current.open = false; }} />}
          <div className="header-actions"><details ref={accountRef} className="account-menu"><summary className="header-profile"><span><span className="account-menu-label">Buka menu akun </span>{initials}</span><div><strong>{user?.displayName ?? "Memuat akun"}</strong><small>{jobTitle}</small></div><svg className="account-chevron" viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="m5 7.5 5 5 5-5" /></svg></summary><div className="account-popover"><strong>{user?.displayName ?? "Memuat akun"}</strong><small>{jobTitle}</small>{user && (user.roles?.length || 0) > 1 && <label className="account-context">Konteks tugas<select aria-label="Konteks tugas" value={user.role} disabled={changingContext || signingOut} onChange={event => void changeContext(event.target.value)}>{user.roles?.map(context => <option key={context.role} value={context.role}>{context.label}</option>)}</select></label>}{contextError && <small role="alert">{contextError}</small>}<button type="button" onClick={signOut} disabled={signingOut} aria-busy={signingOut}>{signingOut ? "Sedang keluar…" : "Keluar"}</button>{signOutError ? <small role="alert">{signOutError}</small> : null}</div></details></div>
        </PortalControls>
      </div>
      {!compactDirector && !sistuOperations && <header className="top-header"><div className="page-intro"><div><span className="page-kicker">{label}</span><h1>{title}</h1><p>{subtitle}</p></div></div></header>}
      {sourceStale ? <div className="source-version-notice" role="alert"><span>Sumber data sudah diperbarui. Muat ulang agar angka dan rincian memakai versi yang sama.</span><button type="button" onClick={() => window.location.reload()}>Muat ulang data</button></div> : null}
      <PortalControls><div id="page-content" tabIndex={-1} className="dashboard-canvas">{children}</div></PortalControls>
      <Suspense fallback={null}><NavigationFeedback /></Suspense>
    </main>
  </div>;
}

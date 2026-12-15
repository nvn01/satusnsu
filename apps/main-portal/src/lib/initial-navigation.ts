// The HTML parser can run this before the React bundles arrive. Only fixed
// navigation controls participate. No route, user or response is interpolated.
export const initialNavigation = String.raw`
(() => {
  const root = document.querySelector(".app-shell");
  const button = root?.querySelector(".menu-button");
  const drawer = root?.querySelector("#dashboard-navigation");
  const main = root?.querySelector(".main-area");
  if (!root || !button || !drawer || !main || root.dataset.interactive) return;

  const viewport = matchMedia("(min-width: 921px)");
  const listeners = new AbortController();
  const options = { signal: listeners.signal, capture: true };
  const state = window.snsuNavigation = {
    desktop: true, mobile: false, groups: {},
    release() {
      listeners.abort();
      delete window.snsuNavigation;
    }
  };

  function reflect() {
    const open = viewport.matches ? state.desktop : state.mobile;
    const modal = !viewport.matches && open;
    root.classList.toggle("sidebar-collapsed", !state.desktop);
    root.classList.toggle("sidebar-mobile-open", state.mobile);
    button.setAttribute("aria-expanded", String(open));
    button.setAttribute("aria-label", open ? "Tutup navigasi" : "Buka navigasi");
    drawer.inert = !open;
    drawer.setAttribute("aria-hidden", String(!open));
    main.inert = modal;
    root.querySelector(".skip-link").inert = modal;
    if (modal) drawer.querySelector(".sidebar-close").focus({ preventScroll: true });
  }
  function close() {
    state.mobile = false;
    reflect();
    button.focus({ preventScroll: true });
  }
  document.addEventListener("click", event => {
    const target = event.target.closest?.("button");
    if (!target || !root.contains(target)) return;
    if (target === button) {
      if (viewport.matches) state.desktop = !state.desktop;
      else state.mobile = !state.mobile;
      reflect();
    } else if (target.matches(".sidebar-close,.sidebar-scrim")) {
      close();
    } else if (drawer.contains(target) && target.matches(".nav-parent[aria-controls]")) {
      const id = target.getAttribute("aria-controls");
      const links = document.getElementById(id);
      if (!links || !drawer.contains(links)) return;
      const open = target.getAttribute("aria-expanded") !== "true";
      state.groups[id.slice(4)] = open;
      target.setAttribute("aria-expanded", String(open));
      links.dataset.expanded = String(open);
      links.setAttribute("aria-hidden", String(!open));
      links.inert = !open;
    } else return;
    // The same click must not be replayed by React when its bundle arrives.
    event.stopPropagation();
  }, options);
  document.addEventListener("keydown", event => {
    if (viewport.matches || !state.mobile) return;
    if (event.key === "Escape") {
      event.preventDefault();
      close();
    } else if (event.key === "Tab") {
      const links = [...drawer.querySelectorAll("button,a[href]")].filter(el => !el.closest("[inert]") && el.getClientRects().length);
      const first = links[0], last = links.at(-1);
      if (!first || !last) return;
      if (!drawer.contains(document.activeElement) || document.activeElement === (event.shiftKey ? first : last)) {
        event.preventDefault();
        (event.shiftKey ? last : first).focus();
      }
    }
  }, options);
  viewport.addEventListener("change", reflect, options);
  reflect();
  button.disabled = false;
})();
`;

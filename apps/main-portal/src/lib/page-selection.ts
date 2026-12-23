import { arrange, toggleItem, type Panel, type Panels } from "./dashboard-layout.ts";
import { navigationForProfile, visiblePagesForProfile } from "./executive-pages.ts";

export function pageSections(profile: "mrb" | "tk", panels: Panels) {
  const pages = visiblePagesForProfile(profile);
  const sections = navigationForProfile(profile).map(({ section: id, label, href, icon }) => {
    const hidden = panels.menu?.hidden.includes(id);
    const panel = panels["menu." + id];
    // A direct link (Pelaporan) has one menu key and no child preference.
    const items = href ? [{ id, label, visible: !hidden, note: undefined }]
      : pages.filter(page => page.section === id).map(page => ({
        id: page.slug, label: page.label,
        note: page.pending ? (page.slug === "crm" ? "Layanan tersedia di TK" : "Sumber belum tersedia") : undefined,
        visible: !hidden && !panel?.hidden.includes(page.slug),
      }));
    return {
      id, label, icon, direct: !!href, count: items.filter(item => item.visible).length,
      items: arrange(items, panel, item => item.id, true),
    };
  });
  return arrange(sections, panels.menu, section => section.id, true);
}

export type PageSection = ReturnType<typeof pageSections>[number];

function replacePanel(panels: Panels, key: string, panel: Panel) {
  const next = { ...panels };
  if (panel.order.length || panel.hidden.length) next[key] = panel;
  else delete next[key];
  return next;
}

export function togglePage(panels: Panels, section: PageSection, pageId?: string): Panels {
  const menu = panels.menu ?? { order: [], hidden: [] };
  const key = "menu." + section.id;
  const panel = panels[key] ?? { order: [], hidden: [] };
  const hidden = menu.hidden.includes(section.id);
  if (section.direct || (!pageId && section.count === section.items.length)) {
    return replacePanel(panels, "menu", toggleItem(menu, section.id));
  }
  if (pageId && !hidden) return replacePanel(panels, key, toggleItem(panel, pageId));

  // Older layouts can hide an entire section. Restoring one search result
  // must leave every sibling hidden and keep the saved order intact.
  const next = hidden ? replacePanel(panels, "menu", toggleItem(menu, section.id)) : panels;
  const keep = panel.hidden.filter(id => !section.items.some(item => item.id === id));
  const siblings = pageId ? section.items.filter(item => item.id !== pageId).map(item => item.id) : [];
  return replacePanel(next, key, { ...panel, hidden: [...keep, ...siblings] });
}

// Preferences can only remove/reorder entries from an authorized catalogue.
// Unknown IDs never become routes, queries, labels or React component names.
export type Item = { id: string; label: string; note?: string };
export type WidgetGroup = Item & { items: Item[] };
export type Panel = { order: string[]; hidden: string[] };
export type Panels = Record<string, Panel>;
export type DashboardLayout = { revision: number; panels: Panels };

function group(id: string, label: string, items: Record<string, string>): WidgetGroup {
  return { id, label, items: Object.entries(items).map(([id, label]) => ({ id, label })) };
}

export const mrbHome = [
  group("people", "Sumber daya manusia", { personnel: "Jumlah personel per tim", gender: "Gender per tim", education: "Pendidikan", positions: "Jabatan" }),
  group("finance", "Keuangan & indikator kinerja", { pnbp: "PNBP", iku: "Indikator kinerja utama" }),
  group("scientific", "Kegiatan ilmiah", { "cmc-count": "Jumlah CMC", ilc: "Partisipasi perbandingan", guidelines: "Panduan SNSU", development: "Pengembangan kemampuan" }),
  group("history", "Riwayat sertifikat", { "history-year": "Sertifikat menurut tahun", "history-customers": "Sertifikat menurut jenis pelanggan" }),
  group("volume", "Volume layanan", { "sparta-months": "Sertifikat per bulan", "sparta-divisions": "Menurut bidang MRB" }),
  group("focus", "Pemantauan layanan", { "postponed-Bidang": "Perubahan target per bidang", "validated-revisi-lab": "Revisi sertifikat per laboratorium" }),
];

// TK has its own catalogue. No MRB source or person-level records back these slots.
export const tkPeople = group("people", "Sumber daya manusia", {
  personnel: "Jumlah personel per tim", gender: "Gender per tim",
  education: "Kualifikasi pendidikan", positions: "Jabatan fungsional",
});
export const tkHome = [
  group("metrics", "Angka utama", { certificates: "Sertifikat disahkan", customers: "Pelanggan eksternal unik", requests: "Permohonan terdaftar", queue: "Dalam proses pada snapshot" }),
  group("trend", "Perkembangan sertifikat", { annual: "Sertifikat disahkan menurut tahun", monthly: "Sertifikat per bulan", table: "Tabel ringkasan direktorat" }),
  group("mix", "Komposisi layanan", { fields: "Sertifikat per laboratorium", kinds: "Jenis permohonan" }),
  tkPeople,
];

export function arrange<T>(items: readonly T[], panel: Panel | undefined, id: (item: T) => string, includeHidden = false): T[] {
  if (!panel) return [...items];
  const rank = new Map(panel.order.map((key, index) => [key, index]));
  const position = (item: T) => rank.get(id(item)) ?? rank.size;
  return items.filter(item => includeHidden || !panel.hidden.includes(id(item))).sort((a, b) => position(a) - position(b));
}

export function visibleGroups(catalogue: WidgetGroup[], panels: Panels, area = "home") {
  return arrange(catalogue, panels[area], group => group.id)
    .map(group => ({ ...group, items: arrange(group.items, panels[area + "." + group.id], item => item.id) }))
    .filter(group => group.items.length > 0);
}

export function moveItem(items: Item[], panel: Panel, from: string, to: string): Panel {
  const order = arrange(items, panel, item => item.id, true).map(item => item.id);
  const start = order.indexOf(from), end = order.indexOf(to);
  if (start < 0 || end < 0 || start === end) return panel;
  order.splice(start, 1);
  order.splice(end, 0, from);
  // Other scopes may have additional entries. Keep their saved positions.
  const queued = [...order];
  const active = new Set(order);
  const mixed = panel.order.map(id => active.has(id) ? queued.shift()! : id);
  return { ...panel, order: [...mixed, ...queued] };
}

export function toggleItem(panel: Panel, id: string): Panel {
  const hidden = panel.hidden.includes(id) ? panel.hidden.filter(key => key !== id) : [...panel.hidden, id];
  return { ...panel, hidden };
}

export function resetPanels(panels: Panels, area: string) {
  return Object.fromEntries(Object.entries(panels).filter(([id]) => id !== area && !id.startsWith(area + ".")));
}

export function usesPerformance(group: Item) {
  return ["people", "finance", "scientific"].includes(group.id);
}

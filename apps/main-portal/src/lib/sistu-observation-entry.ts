import type { Observation } from "./sistu";

export type ObservationEntry = { time: string; value: string; label: string };

export function manualObservations(rows: ObservationEntry[], precision: "DATETIME" | "ORDER"): Observation[] {
  const filled = rows.filter(row => row.time.trim() || row.value.trim() || row.label.trim());
  if (!filled.length) throw new Error("Isi minimal satu pengamatan.");
  return filled.map((row, index) => {
    const value = row.value.trim() === "" ? null : Number(row.value);
    if (value !== null && !Number.isFinite(value)) throw new Error(`Nilai pada baris ${index + 1} belum valid.`);
    const time = row.time.trim();
    if (precision === "DATETIME" && !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2})?$/.test(time)) throw new Error(`Isi tanggal dan waktu WIB pada baris ${index + 1}.`);
    const at = precision === "DATETIME" ? time + (time.length === 16 ? ":00" : "") + "+07:00" : "";
    const label = row.label.trim() || (precision === "DATETIME" ? time.replace("T", " ") + " WIB" : "");
    if (!label) throw new Error(`Isi label pengamatan pada baris ${index + 1}.`);
    return { sequence: index + 1, at, label, value, derived: false, cell: `Input langsung!${index + 1}` };
  });
}

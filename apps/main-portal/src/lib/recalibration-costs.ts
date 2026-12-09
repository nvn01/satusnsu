import { annualLabGroups, type RecalibrationSchedule } from "./recalibration-calendar.ts";

export const recalibrationCostBases = {
  REALIZATION: { label: "Realisasi sumber", description: "Nominal yang berjenis realisasi pada sumber. Tahun mengikuti jadwal rekalibrasi." },
  ESTIMATE: { label: "Estimasi sumber", description: "Nominal yang berjenis estimasi pada sumber, ditampilkan sesuai tahun jadwal." },
  PROCESS: { label: "Subtotal aktual proses", description: "Biaya kalibrasi dan pengiriman yang sudah dicatat. Rincian yang belum diisi belum masuk subtotal." },
} as const;
export type RecalibrationCostBasis = keyof typeof recalibrationCostBases;
export type RecalibrationCostGroup = { laboratoryId: string; labName: string; count: number; known: number; complete: number; partial: number; amount: bigint | null };

function rupiah(value: number | null | undefined) {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0 ? BigInt(value) : null;
}

// Each plan contributes once, independently of the number of equipment members.
// Cost bases remain separate; no source figure is replaced by a partial process amount.
export function annualRecalibrationCosts(items: RecalibrationSchedule[], year: number, basis: RecalibrationCostBasis): RecalibrationCostGroup[] {
  return annualLabGroups(items, year).map(group => {
    let amount: bigint | null = null, known = 0, complete = 0, partial = 0;
    for (const item of group.items) {
      let value: bigint | null;
      if (basis === "PROCESS") {
        const parts = [item.actualCosts?.calibration, item.actualCosts?.outboundShipping, item.actualCosts?.returnShipping].map(rupiah).filter(value => value !== null);
        value = parts.length ? parts.reduce((sum, value) => sum + value, BigInt(0)) : null;
        if (parts.length === 3) complete++;
        else if (parts.length) partial++;
      } else {
        value = item.costKind === basis ? rupiah(item.costRupiah) : null;
      }
      if (value !== null) { amount = (amount ?? BigInt(0)) + value; known++; }
    }
    return { laboratoryId: group.laboratoryId, labName: group.labName, count: group.items.length, known, complete, partial, amount };
  });
}

const currency = new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 });
export function recalibrationCostLabel(value: bigint | null) { return value === null ? "Belum tercatat" : currency.format(value); }
export function recalibrationBarWidth(value: bigint | null, maximum: bigint) {
  return value === null || maximum === BigInt(0) ? 0 : Number(value * BigInt(10000) / maximum) / 100;
}

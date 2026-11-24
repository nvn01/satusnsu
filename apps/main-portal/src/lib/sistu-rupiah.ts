export const SISTU_RUPIAH_MAX = 1_000_000_000_000_000;
export function formatSistuRupiah(value: number | null) {
  return value === null ? "" : value.toLocaleString("en-US", { maximumFractionDigits: 0 });
}

// Integer rupiah only. Accept explicit comma/dot thousands in pasted values;
// an ambiguous fractional value must never silently become a larger amount.
export function parseSistuRupiah(input: string): { value: number | null; error?: string } {
  const text = input.trim().replace(/^Rp\s*/i, "");
  if (!text) return { value: null };
  if (!/^(?:\d+|\d{1,3}(?:,\d{3})+|\d{1,3}(?:\.\d{3})+)$/.test(text)) {
    return { value: null, error: "Gunakan rupiah bulat, misalnya 1,234,567." };
  }
  const value = Number(text.replace(/[,.]/g, ""));
  return Number.isSafeInteger(value) && value <= SISTU_RUPIAH_MAX
    ? { value }
    : { value: null, error: "Nominal maksimal 1,000,000,000,000,000 rupiah." };
}

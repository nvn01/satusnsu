import { massaFields, type SistuLab } from "./sistu.ts";
import { scopeOptions, type SubscopeOption } from "./sistu-subscopes.ts";

// Presentation only. The API checks current membership and the permitted
// operations independently. An unknown lab never inherits a pilot by name.
export function sistuLabFeatures(lab?: { code: string; directorate?: string }) {
  const massa = lab?.code === "SNSU-MASSA";
  return {
    directorCalendar: lab?.directorate === "SNSU_MRB",
    externalRecalibration: massa,
    calibrationType: massa,
  };
}

// Preserve the exact free-text labels on old records. Choosing a label here
// does not confirm a mapping to the separate coded service catalogue.
export function labFieldChoices(lab: Pick<SistuLab, "id" | "code" | "name">, options: SubscopeOption[], initial: string[]) {
  const configured = lab.code === "SNSU-MASSA" ? massaFields
    : scopeOptions(options, lab.id).map(option => option.name).filter(label => label.trim() && Array.from(label).length <= 80);
  const fallback = lab.name.replace(/^Laboratorium SNSU /, "").trim();
  const choices = configured.length ? configured : fallback && Array.from(fallback).length <= 80 ? [fallback] : [];
  return [...new Set([...choices, ...initial])];
}

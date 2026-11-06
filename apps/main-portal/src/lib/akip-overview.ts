import type { AkipIndicator } from "./akip";

const finiteNumber = (value: number | null | undefined): value is number => typeof value === "number" && Number.isFinite(value);

// These fields are populated from the published version by /api/akip/summary.
// validationState describes the latest version, which may be a newer draft.
export function akipHasPublishedValue(row: Pick<AkipIndicator, "value" | "textValue">) {
  return finiteNumber(row.value) || Boolean(row.textValue?.trim());
}

export function akipPublicationInsight(rows: readonly AkipIndicator[]) {
  const published = rows.filter(akipHasPublishedValue);
  const preview = [...published].sort((left, right) =>
    left.scope.localeCompare(right.scope) || left.code.localeCompare(right.code, "id-ID", { numeric: true }) ||
    (right.period || String(right.year)).localeCompare(left.period || String(left.year)) || left.id.localeCompare(right.id));
  return {
    published,
    preview: preview.slice(0, 4),
    records: rows.length,
    withValue: published.length,
    withoutValue: rows.length - published.length,
    withCutoff: published.filter(row => Boolean(row.sourceCutoff?.trim()) && Number.isFinite(Date.parse(row.sourceCutoff!))).length,
    withAchievement: published.filter(row => finiteNumber(row.achievement)).length,
  };
}

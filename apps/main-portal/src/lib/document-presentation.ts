// Presentation only. Original labels, file names and checksums stay in the
// document detail and export; a storage sequence is never a technical revision.
export function documentVersionLabel(label?: string | null): string {
  const value = label?.trim() || "";
  if (!value || /[a-f0-9]{32,}/i.test(value) || /^salinan$/i.test(value) || /\.(pdf|docx?|xlsx?|png|jpe?g)(?:\s|$)/i.test(value)) return "Lihat riwayat versi";
  return value;
}

export function documentFileType(fileName?: string | null): string {
  const extension = fileName?.match(/\.([a-z0-9]{1,5})$/i)?.[1]?.toUpperCase();
  return extension || "FILE";
}

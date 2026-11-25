export async function sistuDocumentFile(file: File | null | undefined): Promise<{ fileName?: string; content?: string }> {
  if (!file || !file.size) return {};
  if (file.size > 8 * 1024 * 1024) throw new Error("Berkas paling banyak 8 MB. Gunakan tautan sumber untuk berkas yang lebih besar.");
  const content = await new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result).split(",")[1]);
    reader.onerror = () => reject(new Error("Berkas belum dapat dibaca."));
    reader.readAsDataURL(file);
  });
  return { fileName: file.name, content };
}

export async function sistuDocumentEvidence(data: FormData, prefix = "") {
  const text = (key: string) => String(data.get(prefix + key) || "").trim();
  const file = data.get(prefix + "file");
  return {
    versionLabel: text("versionLabel"), issuedAt: text("issuedAt"), issuedYear: Number(text("issuedYear")) || 0,
    sourceUrl: text("sourceUrl"), source: text("source"),
    ...await sistuDocumentFile(file instanceof File ? file : null),
  };
}

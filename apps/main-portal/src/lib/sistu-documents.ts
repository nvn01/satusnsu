import type { DocumentVersion, LabDocument } from "./sistu.ts";

export type DocumentChoice = Pick<LabDocument, "id" | "laboratoryId" | "title" | "code" | "state"> & {
  latest: Pick<DocumentVersion, "id" | "issuedAt" | "issuedYear" | "source"> | null;
};

function documentContext(document: DocumentChoice) {
  const source = document.latest?.source || "";
  const sourcePath = source.match(/(?:^|;\s*)sumber:\s*([^;]+)/i)?.[1] || source.split(";")[0];
  return [document.code, document.latest?.issuedYear || document.latest?.issuedAt?.slice(0, 4), sourcePath.split("/").slice(0, -1).slice(-2).join(" / ")].filter(Boolean).join(" / ");
}

// Repeated titles must keep the same label while the user filters. Index the
// complete catalog once, including archived evidence that may still be selected.
export function indexDocumentOptions(documents: DocumentChoice[]) {
  const titles = new Map<string, { firstID: string; repeated: boolean; contexts: Map<string, string | null> }>();
  const entries = documents.map(document => {
    const { title, id, code, latest } = document;
    const context = documentContext(document);
    let group = titles.get(title);
    if (!group) {
      group = { firstID: id, repeated: false, contexts: new Map() };
      titles.set(title, group);
    }
    if (group.firstID !== id) group.repeated = true;
    const previous = group.contexts.get(context);
    group.contexts.set(context, previous === undefined || previous === id ? id : null);
    const search = [title, code, latest?.source ?? ""].join(" ").toLocaleLowerCase();
    return { document, context, group, search };
  });
  return entries.map(({ document, context, group, search }) => {
    const hint = context && group.contexts.get(context) !== null ? context : "#" + document.id.slice(-6);
    return { document, search, label: document.title + (group.repeated ? " · " + hint : "") };
  });
}

export function filterDocumentOptions(options: ReturnType<typeof indexDocumentOptions>, query: string, selected: string) {
  const terms = query.trim().toLocaleLowerCase().split(/\s+/).filter(Boolean);
  let matches = 0;
  const available = options.filter(({ document, search }) => {
    const hit = document.state !== "ARCHIVED" && terms.every(term => search.includes(term));
    if (hit) matches++;
    return hit || document.id === selected;
  });
  return { available, matches };
}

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

import test from "node:test";
import assert from "node:assert/strict";
import { filterDocumentOptions, indexDocumentOptions, sistuDocumentEvidence, sistuDocumentFile } from "../src/lib/sistu-documents.ts";

test("shared evidence serializer keeps prefixed source fields separate from the enclosing plan", async () => {
  const data = new FormData();
  data.set("source", "Rencana sumber asli"); data.set("issuedYear", "1999");
  data.set("proof-source", "Penawaran NMI · halaman 2"); data.set("proof-issuedYear", "2026");
  data.set("proof-versionLabel", "Rev A"); data.set("proof-sourceUrl", "https://example.org/quotation");
  assert.deepEqual(await sistuDocumentEvidence(data, "proof-"), { versionLabel: "Rev A", issuedAt: "", issuedYear: 2026, sourceUrl: "https://example.org/quotation", source: "Penawaran NMI · halaman 2" });
  assert.equal(data.get("source"), "Rencana sumber asli");
});

test("shared file reader rejects files beyond existing 8MiB storage limit before reading", async () => {
  assert.deepEqual(await sistuDocumentFile(null), {});
  await assert.rejects(sistuDocumentFile({ size: 8 * 1024 * 1024 + 1, name: "too-large.pdf" }), /paling banyak 8 MB/);
});

const catalog = [
  { id: "doc-000001", title: "Catatan", code: "A", state: "RECORDED", latest: { issuedYear: 2025, source: "sumber: Lab/Berkas/A.pdf" } },
  { id: "doc-000002", title: "Catatan", code: "A", state: "RECORDED", latest: { issuedYear: 2025, source: "sumber: Lab/Berkas/B.pdf" } },
  { id: "doc-000003", title: "Catatan", code: "B", state: "ARCHIVED", latest: { issuedAt: "2024-06-02", source: "Arsip/Sumber/C.pdf" } },
  { id: "doc-000004", title: "Laporan", code: "", state: "DRAFT", latest: null },
];

test("document labels distinguish equal titles and equal contexts before searching", () => {
  const options = indexDocumentOptions(catalog);
  assert.deepEqual(options.map(item => item.label), [
    "Catatan · #000001", "Catatan · #000002", "Catatan · B / 2024 / Arsip / Sumber", "Laporan",
  ]);
  assert.deepEqual(indexDocumentOptions([catalog[0], catalog[0]]).map(item => item.label), ["Catatan", "Catatan"]);
});

test("search retains selected evidence without inflating the active match count", () => {
  const options = indexDocumentOptions(catalog);
  const { available, matches } = filterDocumentOptions(options, " a.PDF  CATATAN ", catalog[2].id);
  assert.equal(matches, 1);
  assert.deepEqual(available, [options[0], options[2]]);
  assert.deepEqual(filterDocumentOptions(options, "missing", catalog[1].id), { matches: 0, available: [options[1]] });
  assert.deepEqual(filterDocumentOptions(options, "", ""), { matches: 3, available: [options[0], options[1], options[3]] });
});

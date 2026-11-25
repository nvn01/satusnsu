import test from "node:test";
import assert from "node:assert/strict";
import { sistuDocumentEvidence, sistuDocumentFile } from "../src/lib/sistu-documents.ts";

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

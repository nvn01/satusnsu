import test from "node:test";
import assert from "node:assert/strict";
import { documentVersionLabel, documentFileType } from "../src/lib/document-presentation.ts";

test("storage metadata is not presented as a technical document revision", () => {
  for (const label of [null, "", "Sumber 586fa3ce9d1ba85a389d50f6edb856baafc933ef89c082612d87a5c7146297b7", "Salinan", "Salinan formulir alat.docx", "Certificate.pdf"]) {
    assert.equal(documentVersionLabel(label), "Lihat riwayat versi");
  }
  assert.equal(documentVersionLabel("Revisi 02 · Januari 2026"), "Revisi 02 · Januari 2026");
  assert.equal(documentVersionLabel("Salinan terkendali · Revisi 02"), "Salinan terkendali · Revisi 02");
  assert.equal(documentFileType("measurement.PDF"), "PDF");
  assert.equal(documentFileType("no-extension"), "FILE");
});

import test from "node:test";
import assert from "node:assert/strict";
import { documentSourceUploadForm } from "../src/lib/sistu-document-sources.ts";

const body = { laboratoryId: "owned-lab", revision: 7, requestId: "request-id" };
test("source upload sends original bytes with multipart identity and explicit ZIP mode", () => {
  const file = new File([new Uint8Array(15 * 1024 * 1024)], "large-source.pdf", { type: "application/pdf" });
  const form = documentSourceUploadForm(body, file, "ORIGINAL");
  assert.equal(form.get("laboratoryId"), "owned-lab");
  assert.equal(form.get("revision"), "7");
  assert.equal(form.get("requestId"), "request-id");
  assert.equal(form.get("archiveMode"), "ORIGINAL");
  assert.equal(form.get("file").size, file.size);
  assert.equal(form.get("file").name, "large-source.pdf");
  assert.equal(form.has("content"), false);
  assert.equal(documentSourceUploadForm(body, new File(["one"], "small.pdf")).get("archiveMode"), "FILES");
});
test("source upload rejects empty and over16MiB files before a network request", () => {
  assert.throws(() => documentSourceUploadForm(body, new File([], "empty.pdf")), /16 MB/);
  assert.throws(() => documentSourceUploadForm(body, new File([new Uint8Array(16 * 1024 * 1024 + 1)], "large.pdf")), /16 MB/);
});

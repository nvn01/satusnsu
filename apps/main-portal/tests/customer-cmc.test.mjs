import test from "node:test";
import assert from "node:assert/strict";
import { customerCMCRatio, customerCMCSourceURL } from "../src/lib/customer-cmc.ts";

test("CMC evidence links preserve the actual allowed published source", () => {
  const source = "https://si-digital-framework.org/kcdb-cmc/APMP-M-ID-00000PVO-1?type=json";
  assert.equal(customerCMCSourceURL(source), source);
  assert.equal(customerCMCSourceURL("https://www.bipm.org/kcdb/"), "https://www.bipm.org/kcdb/");
  for (const unsafe of ["javascript:alert(1)", "https://si-digital-framework.org.evil.test/kcdb-cmc/x", "https://si-digital-framework.org/another-path", "https://user:password@www.bipm.org/kcdb/", "https://www.bipm.org:444/kcdb/", "http://www.bipm.org/kcdb/", "not a URL"]) {
    assert.equal(customerCMCSourceURL(unsafe), "https://www.bipm.org/kcdb/");
  }
});

test("unreviewed CMC data does not manufacture a zero-percent technical score", () => {
  assert.equal(customerCMCRatio(0, 0), "Belum tersedia");
  assert.equal(customerCMCRatio(0, 10), "0%");
  assert.equal(customerCMCRatio(2, 4), "50%");
});

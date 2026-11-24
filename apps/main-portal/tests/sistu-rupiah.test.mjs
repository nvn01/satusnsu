import test from "node:test";
import assert from "node:assert/strict";
import { formatSistuRupiah, parseSistuRupiah, SISTU_RUPIAH_MAX } from "../src/lib/sistu-rupiah.ts";

test("Sistu rupiah preserves unknown, explicit zero and readable integer values", () => {
  for (const value of [null, 0, 1, 999, 1234567, 54253995, SISTU_RUPIAH_MAX]) {
    assert.deepEqual(parseSistuRupiah(formatSistuRupiah(value)), { value });
  }
  assert.equal(formatSistuRupiah(null), "");
  assert.equal(formatSistuRupiah(0), "0");
  assert.equal(formatSistuRupiah(1234567), "1,234,567");
});

test("pasted Indonesian and comma thousands retain their actual rupiah amount", () => {
  for (const input of ["1234567", "1,234,567", "1.234.567", "Rp 1.234.567", " Rp1,234,567 "]) {
    assert.deepEqual(parseSistuRupiah(input), { value: 1234567 });
  }
  for (const input of ["", "  "]) assert.deepEqual(parseSistuRupiah(input), { value: null });
});

test("ambiguous decimals, negatives, currencies and unsafe bounds are rejected", () => {
  for (const input of ["1,23", "1.2", "-1", "1e6", "USD 1,000", "1,234.56", "1000000000000001", "Infinity", "9007199254740993"]) {
    assert.ok(parseSistuRupiah(input).error, input);
  }
});

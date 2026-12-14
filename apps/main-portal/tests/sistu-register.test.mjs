import test from "node:test";
import assert from "node:assert/strict";
import { isFirstRegisterPage, registerPagination } from "../src/lib/sistu-register.ts";

test("register ranges cover every row once, including the partial last page", () => {
  const seen = [];
  for (let page = 1; page <= 11; page++) {
    const range = registerPagination(page, 208);
    seen.push(...Array.from({ length: range.end - range.start + 1 }, (_, index) => range.start + index));
    assert.equal(range.offset, (page - 1) * 20);
  }
  assert.deepEqual(seen, Array.from({ length: 208 }, (_, index) => index + 1));
  assert.deepEqual(registerPagination(11, 208), { page: 11, pages: 11, offset: 200, start: 201, end: 208, total: 208, pageSize: 20 });
});

test("filtering clamps a stale page and empty results never claim row one", () => {
  assert.equal(registerPagination("11", 2).page, 1);
  assert.deepEqual(registerPagination(4, 0), { page: 1, pages: 1, offset: 0, start: 0, end: 0, total: 0, pageSize: 20 });
  for (const page of [NaN, Infinity, -4, "invalid", ""]) assert.equal(registerPagination(page, 40).page, 1);
  assert.equal(registerPagination(2.7, 60).page, 2);
});

test("source file registers keep their fifty-row page size", () => {
  assert.deepEqual(registerPagination(3, 119, 50), { page: 3, pages: 3, offset: 100, start: 101, end: 119, total: 119, pageSize: 50 });
  assert.equal(registerPagination(1, NaN).total, 0);
  assert.equal(registerPagination(1, 10, 0).pageSize, 1);
});

test("only a default register can rely on the first 20 scoped rows", () => {
  for (const query of ["", "p=1", "lab=abc&subscope=massa&measurement=x"]) {
    assert.equal(isFirstRegisterPage(new URLSearchParams(query)), true);
  }
  for (const query of ["p=2", "q=piston", "state=ARCHIVED", "due=year", "kind=MANUAL", "field=Massa", "view=folders", "asset=x", "document=y"]) {
    assert.equal(isFirstRegisterPage(new URLSearchParams(query)), false, query);
  }
});

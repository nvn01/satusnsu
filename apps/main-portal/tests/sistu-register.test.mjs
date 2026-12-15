import test from "node:test";
import assert from "node:assert/strict";
import { requestedRegisterPage, registerPagination, registerRows, workspaceRequest } from "../src/lib/sistu-register.ts";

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

test("registers request a bounded page, preserving lab and measurement scope", () => {
  for (const query of ["", "p=1", "lab=abc&subscope=massa&measurement=x", "p=invalid"]) {
    assert.equal(requestedRegisterPage(new URLSearchParams(query)), 1);
  }
  for (const query of ["view=folders", "asset=x", "document=y"]) {
    assert.equal(requestedRegisterPage(new URLSearchParams(query + "&p=2")), null, query);
  }
  for (const [section, catalog] of [["equipment", "assets"], ["documents", "documents"]]) {
    const url = q => workspaceRequest(section, "lab1", new URLSearchParams(q)).url;
    assert.equal(url("subscope=massa&measurement=x&p=2"), "/api/sistu?lab=lab1&subscope=massa&measurement=x&catalog=" + catalog + "&includeRelatedFields=1&registerPage=2");
    assert.equal(url("p=3&q=something"), "/api/sistu?lab=lab1&catalog=" + catalog + "&includeRelatedFields=1&q=something&registerPage=3");
    for (const filter of ["q=piston", "state=ARCHIVED", "due=year", "kind=MANUAL", "field=Massa"]) {
      assert.ok(url(filter).endsWith("&" + filter + "&registerPage=1"));
      assert.ok(!url(filter).includes("firstPage"));
    }
  }
});

test("server pages are not sliced twice and legacy full lists still paginate", () => {
  const all = Array.from({ length: 41 }, (_, i) => i);
  const last = registerPagination(999, all.length);
  assert.deepEqual(registerRows(all, last), [40]);
  assert.deepEqual(registerRows([40], last, all.length), [40]);
  assert.deepEqual(registerRows([], registerPagination(1, 0), 0), []);
});

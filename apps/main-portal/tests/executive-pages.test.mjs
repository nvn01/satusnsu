import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";
import { analysisSource, analysisDetailPath } from "../src/lib/analysis-pages.ts";
const source = readFileSync(new URL("../src/lib/executive-pages.ts", import.meta.url), "utf8").replace('from "./analysis-pages"', `from ${JSON.stringify(new URL("../src/lib/analysis-pages.ts", import.meta.url).href)}`);
const { pagesForProfile, laboratoriesFor, navigationForProfile } = await import("data:text/javascript;base64," + Buffer.from(stripTypeScriptTypes(source)).toString("base64"));

test("executive catalogues use available cohorts without exposing MRB-specific sources to TK", () => {
  for (const profile of ["deputy", "tk"]) {
    const scope = profile === "tk" ? "tk" : "";
    const pages = pagesForProfile(profile);
    for (const page of pages) for (const chart of page.charts) {
      assert.ok(!["mrb", "mrq"].includes(chart.source.view));
      assert.equal(analysisSource(chart).directorate, scope);
    }
    assert.ok(navigationForProfile(profile).every(group => !["scientific", "financial", "qms"].includes(group.section)));
  }
  assert.equal(laboratoriesFor("tk").length, 5);
  assert.equal(laboratoriesFor("").length, 10);
  const page = pagesForProfile("deputy", "tk").find(page => page.labEntry);
  const link = analysisDetailPath(page, page.charts[0], "suhu");
  assert.ok(link.includes("directorate=tk"));
  assert.ok(link.includes("lab=suhu"));
});

test("lab PIC navigation uses the same portal and only its operational CMC workspace", () => {
  const pages = pagesForProfile("lab");
  assert.deepEqual(pages.map(page => [page.section, page.slug, page.charts.length]), [["scientific", "cmc", 0]]);
  assert.deepEqual(navigationForProfile("lab").map(group => group.href), ["/scientific/cmc"]);
});

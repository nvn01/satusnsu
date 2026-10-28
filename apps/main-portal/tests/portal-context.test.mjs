import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";

const source = readFileSync(new URL("../src/lib/executive-pages.ts", import.meta.url), "utf8").replace('from "./analysis-pages"', `from ${JSON.stringify(new URL("../src/lib/analysis-pages.ts", import.meta.url).href)}`);
const { pagesForProfile, navigationForProfile } = await import("data:text/javascript;base64," + Buffer.from(stripTypeScriptTypes(source)).toString("base64"));

test("AKIP has a dedicated workspace and does not acquire director or private laboratory pages", () => {
  assert.deepEqual(pagesForProfile("akip").map(p => [p.section,p.slug]), [["akip","overview"]]);
  assert.deepEqual(navigationForProfile("akip").map(p => p.href), ["/akip"]);
  assert.deepEqual(pagesForProfile("admin"), []);
  assert.equal(navigationForProfile("admin").some(p => p.section === "akip"), false);
});

test("directors can discover aggregate AKIP while operational roles keep their own menus", () => {
  for (const profile of ["mrb","tk","deputy"]) assert.equal(navigationForProfile(profile).find(p => p.section === "akip")?.href,"/akip");
  for (const profile of ["lab","service","cooperation"]) assert.equal(navigationForProfile(profile).some(p => p.section === "akip"),false);
});

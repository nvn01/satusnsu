import assert from "node:assert/strict";
import test from "node:test";
import { resetPanels } from "../src/lib/dashboard-layout.ts";
import { pageSections, togglePage } from "../src/lib/page-selection.ts";

const scientific = panels => pageSections("mrb", panels).find(group => group.id === "scientific");

test("the picker uses each director's menu and identifies unavailable sources", () => {
  for (const profile of ["mrb", "tk"]) {
    const sections = pageSections(profile, {});
    const pages = sections.flatMap(section => section.items);
    assert.equal(pages.some(page => page.id === "cmc"), profile === "mrb");
    assert.equal(!!pages.find(page => page.id === "human-resources").note, profile === "tk");
    assert.equal(pages.some(page => page.id === "manual-up" || page.id === "equipment"), false);
    assert.ok(sections.every(group => group.items.length && group.count === group.items.length));
  }
});

test("restoring one page from an older hidden section leaves all siblings hidden", () => {
  const panels = {
    menu: { order: ["services", "scientific"], hidden: ["scientific", "reports"] },
    "menu.scientific": { order: ["peer-review", "cmc"], hidden: ["peer-review", "legacy"] },
    home: { order: [], hidden: ["finance"] },
  };
  const hidden = scientific(panels);
  assert.equal(hidden.count, 0);
  const restored = togglePage(panels, hidden, "peer-review");
  const partial = scientific(restored);
  assert.deepEqual(partial.items.filter(item => item.visible).map(item => item.id), ["peer-review"]);
  assert.deepEqual(restored.menu.hidden, ["reports"]);
  assert.deepEqual(restored.menu.order, panels.menu.order);
  assert.deepEqual(restored["menu.scientific"].order, panels["menu.scientific"].order);
  assert.ok(restored["menu.scientific"].hidden.includes("legacy"));
  assert.deepEqual(resetPanels(restored, "menu"), { home: panels.home });
  assert.equal(scientific(panels).count, 0);
});

test("section selection, individual changes and direct links are independent", () => {
  let draft = togglePage({}, scientific({}));
  assert.equal(scientific(draft).count, 0);
  draft = togglePage(draft, scientific(draft));
  assert.deepEqual(draft, {});
  draft = togglePage(draft, scientific(draft), "cmc");
  assert.equal(scientific(draft).count, scientific(draft).items.length - 1);
  const report = () => pageSections("mrb", draft).find(group => group.id === "reports");
  draft = togglePage(draft, report(), "reports");
  assert.equal(report().count, 0);
  assert.deepEqual(draft.menu.hidden, ["reports"]);
  assert.equal(draft["menu.reports"], undefined);
  draft = togglePage(draft, scientific(draft));
  assert.equal(report().count, 0);
  draft = togglePage(draft, report(), "reports");
  assert.deepEqual(draft, {});
});

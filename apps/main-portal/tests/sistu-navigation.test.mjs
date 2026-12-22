import test from "node:test";
import assert from "node:assert/strict";
import { labFieldChoices, sistuLabFeatures } from "../src/lib/sistu-lab.ts";
import { portalHref, resolvePortalRoute } from "../src/lib/portal-routes.ts";
import { findLabTasks, labServiceHref, labTaskHref } from "../src/lib/sistu-navigation.ts";

test("task and service search use local vocabulary without carrying record identity", () => {
  assert.equal(new Set(findLabTasks("", "SNSU-MASSA").map(t => t.path)).size, 12);
  for (const [term, path] of [["SUHU", "environment"], ["kalibrasi ulang", "recalibration"], ["nomor seri", "equipment"],
    ["pinjam alat", "insitu"], ["pelatihan", "personnel"], ["KAN", "capabilities"], ["tindak lanjut", "quality"]]) {
    assert.ok(findLabTasks(term).some(t => t.path === path), term);
  }
  assert.deepEqual(findLabTasks("xx9911"), []);
  const params = new URLSearchParams("lab=lama&year=2026&subscope=kimia&q=123&asset=secret");
  assert.equal(labTaskHref("equipment", params, "baru"), "/sistu/equipment?lab=baru");
  assert.equal(labTaskHref("overview", params, "lama"), "/sistu/overview?lab=lama&year=2026&subscope=kimia&view=recap");
});

test("multi-lab service shortcuts preserve the active lab and limit UP to Kimia and Biologi", () => {
  const labs = [
    { id: "m", code: "SNSU-MASSA", name: "Massa" },
    { id: "k", code: "SNSU-KIMIA", name: "Kimia" },
    { id: "b", code: "SNSU-BIOLOGI", name: "Biologi" },
  ];
  const account = { profile: "lab", laboratories: labs };
  assert.deepEqual(findLabTasks("UP", labs[0].code), []);
  for (const lab of labs.slice(1)) {
    assert.deepEqual(findLabTasks("UP", lab.code).map(item => item.path), ["manual-up"]);
    const params = new URLSearchParams("lab=m&asset=other&q=old&subscope=massa");
    for (const [task, suffix] of [["feedback", "feedback"], ["customer-coverage", "customer-coverage"], ["manual-up", ""]]) {
      const href = labTaskHref(task, params, lab.id);
      assert.equal(href, labServiceHref(href.split("?")[0], lab));
      const publicHref = portalHref(href, account);
      assert.equal(publicHref, suffix ? "/labs/" + lab.code.toLowerCase() + "/" + suffix : "/up?lab=" + lab.id);
      const url = new URL(publicHref, "https://portal.test");
      const route = resolvePortalRoute(url.pathname, url.searchParams, account);
      assert.equal(route.error, undefined);
      assert.equal(route.query.get("lab"), lab.id);
    }
  }
});

test("lab choices keep existing labels without suggesting another lab's fields", () => {
  const kimia = { id: "k", code: "SNSU-KIMIA", name: "Laboratorium SNSU Kimia", directorate: "SNSU_TK" };
  const options = [
    { laboratoryId: "k", code: "gas", name: "Gas" },
    { laboratoryId: "m", code: "massa", name: "Massa" },
    { laboratoryId: "k", code: "gas", name: "Gas" },
  ];
  assert.deepEqual(labFieldChoices(kimia, options, ["Lama", "Gas"]), ["Gas", "Lama"]);
  assert.deepEqual(labFieldChoices(kimia, [], []), ["Kimia"]);
  const massa = { id: "m", name: "Massa", code: "SNSU-MASSA", directorate: "SNSU_MRB" };
  assert.deepEqual(labFieldChoices(massa, [], ["Khusus"]), ["Massa", "Volume & Densitas", "Tekanan", "Gaya & Torsi", "Aliran", "Khusus"]);
  assert.equal(sistuLabFeatures(massa).externalRecalibration, true);
  assert.equal(sistuLabFeatures({ ...massa, code: "SNSU-PANJANG" }).externalRecalibration, false);
  assert.equal(sistuLabFeatures({ ...massa, code: "SNSU-PANJANG" }).directorCalendar, true);
  assert.deepEqual(sistuLabFeatures(kimia), sistuLabFeatures());
});

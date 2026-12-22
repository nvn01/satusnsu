import test from "node:test";
import assert from "node:assert/strict";
import { labFieldChoices, sistuLabFeatures } from "../src/lib/sistu-lab.ts";
import { findLabTasks, labTaskHref } from "../src/lib/sistu-navigation.ts";

test("tasks match local vocabulary, reuse the ten lab routes, and never carry record identity", () => {
  assert.equal(new Set(findLabTasks("").map(t => t.path)).size, 10);
  for (const [term, path] of [["SUHU", "environment"], ["kalibrasi ulang", "recalibration"], ["nomor seri", "equipment"],
    ["pinjam alat", "insitu"], ["pelatihan", "personnel"], ["KAN", "capabilities"], ["tindak lanjut", "quality"]]) {
    assert.ok(findLabTasks(term).some(t => t.path === path), term);
  }
  assert.deepEqual(findLabTasks("xx9911"), []);
  const params = new URLSearchParams("lab=lama&year=2026&subscope=kimia&q=123&asset=secret");
  assert.equal(labTaskHref("equipment", params, "baru"), "/sistu/equipment?lab=baru");
  assert.equal(labTaskHref("overview", params, "lama"), "/sistu/overview?lab=lama&year=2026&subscope=kimia&view=recap");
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

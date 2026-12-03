import test from "node:test";
import assert from "node:assert/strict";
import { pagesForProfile } from "../src/lib/executive-pages.ts";
import { portalHome, portalHref, resolvePortalRoute, safeReturnPath, portalLoginHref, portalObservationPage } from "../src/lib/portal-routes.ts";

const massa = { id: "10000000-0000-4000-8000-000000000002", code: "SNSU-MASSA", name: "Laboratorium SNSU Massa" };
const kimia = { id: "10000000-0000-4000-8000-000000000007", code: "SNSU-KIMIA", name: "Laboratorium SNSU Kimia" };
const asset = "20000000-0000-4000-8000-000000000001", plan = "30000000-0000-4000-8000-000000000001";
const lab = { profile: "lab", laboratories: [massa, kimia] };
function resolve(href, account = lab) { const url = new URL(href, "https://portal.invalid"); return resolvePortalRoute(url.pathname, url.searchParams, account); }
function roundtrip(old, account = lab) {
  const destination = portalHref(old, account), result = resolve(destination, account);
  assert.equal(result.error, undefined, destination);
  assert.equal(result.href, destination, "Canonical URL must remain stable after a redirect");
  return result;
}

test("all nine profiles have explicit homes and authorized pages", () => {
  for (const [profile, home] of [["mrb","/dashboard/mrb"],["tk","/dashboard/tk"],["deputy","/dashboard/deputy"],["lab","/labs/snsu-massa"],["service","/service-desk"],["cooperation","/cooperation"],["admin","/admin-data"],["akip","/akip"],["up","/up"]]) {
    const account={ profile, laboratories: [massa] };
    assert.equal(portalHome(account), home);
    assert.equal(resolve(home,account).error,undefined,profile);
    assert.equal(resolve(home,account).href,home,profile);
    assert.equal(portalHref("/",account),home);
    for (const page of pagesForProfile(profile)) {
      if (profile==="lab" && page.slug==="manual-up") continue;
      const target=roundtrip(`/${page.section}/${page.slug}`,account);
      assert.equal(target.section,page.section,profile+":"+page.slug);
      assert.equal(target.slug,page.slug==="overview" && page.section==="akip" ? "" : page.slug,profile+":"+page.slug);
    }
  }
});

test("laboratory tasks are siblings with path-bound scope and record identity", () => {
  const result=roundtrip(`/sistu/equipment?lab=${massa.id}&view=maintenance&kind=RECALIBRATION_PLAN&plan=${plan}&year=2026&p=2`);
  assert.equal(result.path,`/labs/snsu-massa/recalibration/${plan}`);
  assert.equal(result.query.get("lab"),massa.id);
  assert.equal(result.query.get("kind"),"RECALIBRATION_PLAN");
  assert.equal(result.query.get("year"),"2026");
  assert.equal(result.query.get("p"),"2");
  assert.equal(roundtrip(`/sistu/equipment?lab=${massa.id}&view=insitu`).path,"/labs/snsu-massa/movements");
  assert.equal(roundtrip(`/sistu/equipment?lab=${massa.id}&view=maintenance&kind=MAINTENANCE&record=${plan}`).path,`/labs/snsu-massa/maintenance/${plan}`);
  const conflicting=resolve(`/labs/snsu-massa/maintenance/${plan}?lab=${kimia.id}&view=insitu&kind=RECALIBRATION_PLAN&record=${asset}`);
  assert.equal(conflicting.query.get("lab"),massa.id);
  assert.equal(conflicting.query.get("kind"),"MAINTENANCE");
  assert.equal(conflicting.query.get("view"),"maintenance");
  assert.equal(conflicting.query.get("record"),plan);
  assert.equal(conflicting.href,`/labs/snsu-massa/maintenance/${plan}`);
});

test("valid views, filters and evidence versions survive canonical round trips", () => {
  for (const view of ["methods","assurance","scopes","cmc"]) {
    const route=roundtrip(`/sistu/capabilities?lab=${massa.id}&view=${view}&record=${asset}&version=${plan}`);
    assert.equal(route.query.get("view"),view);
    assert.equal(route.query.get("record"),asset);
    assert.equal(route.query.get("version"),plan);
  }
  for (const view of ["folders","sources"]) {
    const route=roundtrip(`/sistu/documents?lab=${massa.id}&view=${view}&document=${asset}&version=${plan}&q=sumber`);
    assert.equal(route.query.get("view"),view);
    assert.equal(route.query.get("document"),asset);
    assert.equal(route.query.get("version"),plan);
  }
  const quality=roundtrip(`/sistu/quality?lab=${massa.id}&kind=CORRECTION&work=${asset}&state=DRAFT&p=2`);
  assert.equal(quality.query.get("kind"),"CORRECTION");
  for (const recap of ["insight","subscopes","monitor","capabilities","records","mappings"]) {
    const route=roundtrip(`/sistu/overview?lab=${massa.id}&recap=${recap}`);
    assert.equal(route.path,"/labs/snsu-massa/recap");
    assert.equal(route.query.get("recap"),recap);
  }
  for (const tab of ["calibration","documents","label"]) {
    const route=roundtrip(`/sistu/equipment?lab=${massa.id}&asset=${asset}&tab=${tab}&p=2&q=barometer`);
    assert.equal(route.path,`/labs/snsu-massa/equipment/${asset}/${tab}`);
    assert.equal(route.query.get("tab"),tab);
    assert.equal(route.query.get("p"),"2");
  }
});

test("unknown scopes and unavailable roles do not fall back to another lab or dashboard", () => {
  for (const path of ["/labs/no-such-lab/equipment",`/sistu/equipment?lab=other`,`/scientific/cmc?lab=other`,`/customers/cmc-coverage?lab=other`,`/services/feedback-followup?lab=other`]) assert.equal(resolve(path).error,"laboratory",path);
  for (const path of ["/dashboard/mrb/unknown/page","/dashboard/mrb/akip/imports","/labs/snsu-massa/unknown","/labs/snsu-massa/equipment/extra","/cooperation/"+asset+"/extra","/foo/bar"]) {
    const account=path.startsWith("/dashboard")?{profile:"mrb"}:path.startsWith("/cooperation")?{profile:"cooperation"}:lab;
    assert.equal(resolve(path,account).error,"not-found",path);
  }
  assert.equal(resolve("/dashboard/tk",{profile:"mrb"}).error,"profile");
  assert.equal(resolve("/labs/snsu-massa/equipment",{profile:"mrb",laboratories:[massa]}).error,"profile");
  assert.equal(resolve("/up",{profile:"lab",laboratories:[massa]}).error,"profile");
  assert.equal(resolve("/up",{profile:"lab",laboratories:[kimia]}).error,undefined);
  assert.equal(resolve("/labs",{profile:"lab",laboratories:[]}).error,"laboratory");
});

test("operator records and summaries have stable public URLs", () => {
  const cooperation=roundtrip(`/cooperation/manage?record=${asset}&kind=AGREEMENT&p=2&q=mitra`,{profile:"cooperation"});
  assert.equal(cooperation.path,"/cooperation/"+asset);
  assert.equal(cooperation.query.get("record"),asset);
  const summary=roundtrip("/services/manual-up?view=summary&year=2026",{profile:"up"});
  assert.equal(summary.path,"/up/summary");
  assert.equal(summary.query.get("view"),"summary");
  const detail=roundtrip(`/services/manual-up?record=${asset}&p=2&q=skema`,{profile:"up"});
  assert.equal(detail.path,"/up/records/"+asset);
  assert.equal(detail.query.get("record"),asset);
});

test("executive contexts preserve chart and scope intent without changing role", () => {
  const query="chart=services-request-outcomes&year=2026&directorate=mrb&lab=massa&subscope=pressure&measurement=gas&form=p19&snapshot=latest";
  const route=roundtrip("/services/rejections?"+query,{profile:"deputy"});
  assert.equal(route.path,"/dashboard/deputy/services/rejections");
  assert.equal(route.requiredProfile,"deputy");
  assert.equal(route.query.toString(),query);
  assert.equal(roundtrip("/sistu/overview",{profile:"mrb"}).path,"/dashboard/mrb/sistu/overview");
  assert.equal(roundtrip("/sistu/overview",lab).path,"/labs/snsu-massa");
});

test("login return links stay on the portal and telemetry contains fixed page names", () => {
  const destination=`/labs/snsu-massa/equipment/${asset}?p=2&q=barometer`;
  assert.equal(safeReturnPath(destination),destination);
  assert.equal(new URL(portalLoginHref(destination),"https://portal.invalid").searchParams.get("next"),destination);
  for(const bad of ["https://evil.invalid","//evil.invalid","/\\evil.invalid","/api/auth/me","/login?next=/up","/healthz","/\u0000"]) assert.equal(safeReturnPath(bad),null,bad);
  assert.equal(portalObservationPage(`/labs/snsu-massa/equipment/${asset}/documents`),"/sistu/equipment");
  assert.equal(portalObservationPage(`/cooperation/${asset}`),"/cooperation/manage");
  assert.equal(portalObservationPage("/dashboard/mrb/unknown/private-name"),null);
  assert.equal(portalObservationPage("/dashboard/mrb/akip/imports"),null);
  assert.equal(portalObservationPage("/akip/indicators"),"/qms/akip-indicators");
});

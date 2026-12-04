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
      if (profile === "lab" && page.section === "scientific" && page.slug === "cmc") {
        assert.equal(target.featurePath, "/sistu/capabilities");
        assert.equal(target.query.get("view"), "cmc");
        continue;
      }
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
    const selector = view === "cmc" ? `cmc=${asset}` : `record=${asset}&version=${plan}`;
    const route=roundtrip(`/sistu/capabilities?lab=${massa.id}&view=${view}&${selector}`);
    assert.equal(route.query.get("view"),view);
    if (view === "cmc") {
      assert.equal(route.path,`/labs/snsu-massa/capabilities/cmc/${asset}`);
      assert.equal(route.query.get("cmc"),asset,"CMC detail receives the selector read by CmcInsights");
      assert.equal(route.query.has("record"),false);
    } else {
      assert.equal(route.query.get("record"),asset);
      assert.equal(route.query.get("version"),plan);
      assert.equal(route.query.has("cmc"),false);
    }
  }
  assert.equal(roundtrip(`/scientific/cmc?lab=${massa.id}&cmc=${asset}`).path,`/labs/snsu-massa/capabilities/cmc/${asset}`);
  const selectedCMC=resolve(`/labs/snsu-massa/capabilities/cmc/${asset}?cmc=garbage&record=${plan}`);
  assert.equal(selectedCMC.error,undefined);
  assert.equal(selectedCMC.query.get("cmc"),asset,"The canonical CMC path overrides conflicting selectors");
  assert.equal(selectedCMC.query.has("record"),false);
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

test("shared UP record offers only a granted eligible role and retains the requested record", () => {
  const destination = `/up/records/${asset}?p=2`;
  const up = { role: "up_pic", profile: "up", label: "PIC UP" };
  const akip = { role: "akip_operator", profile: "akip", label: "Tim AKIP" };
  const pic = { role: "lab_staff", profile: "lab", label: "PIC laboratorium" };
  for (const [roles, laboratories, expected] of [
    [[pic, akip, up], undefined, "up"],
    [[pic, akip], [kimia], "akip"],
    [[pic], [kimia], "lab"],
    [[pic], [massa], undefined],
    [[pic], undefined, undefined],
    [[], [kimia], undefined],
  ]) {
    const denied = resolve(destination, { profile: "admin", roles, laboratories });
    assert.equal(denied.error, "profile");
    assert.equal(denied.requiredProfile, expected);
    assert.equal(denied.href, destination);
    if (expected) {
      const selected = resolve(destination, { profile: expected, roles, laboratories: [kimia] });
      assert.equal(selected.error, undefined);
      assert.equal(selected.href, destination);
      assert.equal(selected.query.get("record"), asset);
    }
  }
});

test("cooperation register links keep their identity across login and role contexts", () => {
  const executive = { profile: "mrb" };
  for (const path of ["/cooperation", "/cooperation/" + asset]) {
    const destination = path + "?kind=AGREEMENT&p=2";
    const next = new URL(portalLoginHref(destination), "https://portal.invalid").searchParams.get("next");
    assert.equal(safeReturnPath(next), destination);
    assert.equal(portalHref(destination, executive), destination);
    const denied = resolve(destination, executive);
    assert.equal(denied.error, "profile");
    assert.equal(denied.requiredProfile, "cooperation");
    assert.equal(denied.href, destination);
    assert.equal(roundtrip(destination, { profile: "cooperation" }).href, destination);
  }
  assert.equal(roundtrip("/cooperation/national-cooperation", executive).path, "/dashboard/mrb/cooperation/national-cooperation");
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

test("legacy AKIP analysis aliases follow the current executive without crossing canonical profile boundaries", () => {
  const query = "year=2026&period=2026-11&scope=MRB";
  for (const profile of ["mrb", "tk", "deputy"]) {
    const account = { profile };
    for (const section of ["overview", "indicators", "ro", "evidence"]) {
      const old = `/akip/${section}?${query}`;
      const canonical = `/dashboard/${profile}/akip${section === "overview" ? "" : "/" + section}?${query}`;
      const alias = resolve(old, account);
      assert.equal(alias.error, undefined, old + ":" + profile);
      assert.equal(alias.workspace, "dashboard");
      assert.equal(alias.href, canonical, "The proxy can redirect the authenticated legacy analysis link");
      assert.equal(alias.query.toString(), query);
      const destination = resolve(canonical, account);
      assert.equal(destination.error, undefined);
      assert.equal(destination.href, canonical, "AKIP overview canonicalizes without a literal overview segment");
      assert.equal(destination.requiredProfile, profile);
    }
    for (const canonicalProfile of ["mrb", "tk", "deputy"].filter(value => value !== profile)) {
      const canonical = `/dashboard/${canonicalProfile}/akip/indicators?${query}`;
      const denied = resolve(canonical, account);
      assert.equal(denied.error, "profile");
      assert.equal(denied.href, canonical, "An explicit canonical audience cannot be rewritten to the current profile");
    }
    for (const path of ["/akip", "/akip/imports", "/akip/documents"]) {
      const denied = resolve(path, account);
      assert.equal(denied.error, "profile", path);
      assert.equal(denied.href, path, "Operational AKIP destinations cannot become executive analysis aliases");
    }
  }
  const operator = { profile: "akip" };
  for (const section of ["indicators", "ro", "evidence", "imports", "documents"]) {
    const path = `/akip/${section}?${query}`;
    const route = resolve(path, operator);
    assert.equal(route.error, undefined, path);
    assert.equal(route.workspace, "akip");
    assert.equal(route.requiredProfile, "akip");
    assert.equal(route.href, path, "AKIP operators retain their operational destinations");
  }
  assert.equal(resolve("/akip/overview?" + query, operator).href, "/akip?" + query);
  assert.equal(resolve("/dashboard/mrb/akip/indicators", operator).error, "profile");
});

test("legacy PIC feedback field aliases resolve only within the current laboratory grants", () => {
  const photometry = { id: "10000000-0000-4000-8000-000000000009", code: "SNSU-FOTOMETRI-RADIOMETRI", name: "Fotometri dan Radiometri" };
  const account = { profile: "lab", laboratories: [kimia, photometry, massa] };
  for (const [field, laboratory] of [["massa", massa], ["metkim", kimia], ["pr", photometry]]) {
    const legacy = `/services/feedback-followup?lab=${field}&status=unreviewed&p=2`;
    const expected = `/labs/${laboratory.code.toLowerCase()}/feedback?status=unreviewed&p=2`;
    const alias = resolve(legacy, account);
    assert.equal(alias.error, undefined, legacy);
    assert.equal(alias.href, expected, "An explicit source field selects its granted lab even when it is not the first grant");
    assert.equal(portalHref(legacy, account), expected);
    const canonical = resolve(expected, account);
    assert.equal(canonical.error, undefined);
    assert.equal(canonical.query.get("lab"), laboratory.id, "Feature queries retain the authoritative laboratory identity");
    assert.equal(canonical.href, expected);
  }
  for (const field of ["unknown-lab", "panjang", "massa-extra"]) {
    const legacy = `/services/feedback-followup?lab=${field}`;
    assert.equal(resolve(legacy, account).error, "laboratory", field);
    assert.equal(resolve(legacy, account).href, legacy, "Unknown or ungranted aliases never fall back to the first grant");
    assert.equal(portalHref(legacy, account), legacy);
  }
  const ungranted = { profile: "lab", laboratories: [kimia] };
  assert.equal(resolve("/services/feedback-followup?lab=massa", ungranted).error, "laboratory");
  for (const feature of ["/sistu/equipment", "/scientific/cmc", "/customers/cmc-coverage"]) {
    assert.equal(resolve(feature + "?lab=massa", account).error, "laboratory", "Feedback aliases do not widen matching for " + feature);
  }
  const canonical = resolve("/labs/snsu-massa/feedback?lab=metkim", account);
  assert.equal(canonical.error, undefined);
  assert.equal(canonical.query.get("lab"), massa.id, "Canonical laboratory identity wins over a conflicting legacy query");
  assert.equal(canonical.href, "/labs/snsu-massa/feedback");
});

test("malformed canonical record queries cannot silently show an unselected record", () => {
  for (const [task, selector] of [["equipment", "asset"], ["recalibration", "plan"], ["maintenance", "record"], ["documents", "document"], ["environment", "series"], ["personnel", "person"], ["capabilities", "record"], ["capabilities/cmc", "cmc"], ["quality", "work"], ["feedback", "feedback"]]) {
    for (const invalid of ["garbage", ""]) {
      const href = `/labs/snsu-massa/${task}?${selector}=${invalid}`;
      const route = resolve(href);
      assert.equal(route.error, "not-found", href);
      assert.equal(route.href, href, "The invalid explicit selector remains visible in the rejected address");
    }
  }
  const canonical = `/labs/snsu-massa/environment/${asset}`;
  const validPath = resolve(canonical + `?series=garbage&lab=${kimia.id}`);
  assert.equal(validPath.error, undefined, "A valid path identity overrides a malformed conflicting query selector");
  assert.equal(validPath.query.get("series"), asset);
  assert.equal(validPath.query.get("lab"), massa.id);
  assert.equal(validPath.href, canonical);
});

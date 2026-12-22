import test from "node:test";
import assert from "node:assert/strict";
import { analysisPages, analysisGroups, analysisOverviewGroups, findAnalysisPage, analysisSource, certificateAnalysisSource } from "../src/lib/analysis-pages.ts";
import { directorYear, directorYearOptions, directorSupportsYear, directorAnalysisSource, directorDetailPath, directorOverviewGroups, directorPeriodQuery, directorYearRequests, directorResponseYears, directorYearResults } from "../src/lib/director-period.ts";

test("survey score and supporting detail links preserve multiple years and the overview pattern", () => {
  const page = findAnalysisPage("services", "satisfaction-score");
  for (const form of ["p19", "p10", "p9"]) for (const year of ["2024,2026", "0"]) {
    for (const chart of page.charts) {
      const url = new URL(directorDetailPath(page, chart, "massa", year, form), "https://portal.test");
      assert.equal(url.searchParams.get("year"), year, chart.id);
      assert.equal(url.searchParams.get("form"), form, chart.id);
      assert.equal(url.searchParams.get("lab"), "massa", chart.id);
      const source = directorAnalysisSource(chart, "massa", url.searchParams.get("year"));
      assert.equal(source.year, "0", chart.id);
      if (year.includes(",")) assert.equal(source.years, year, chart.id);
      assert.equal(source.form, chart.source.form, "navigation context keeps each detail's own source pattern");
    }
  }
});

test("director periods default to 2026, retain all-years, and list actual source years without filling gaps", () => {
  for (const invalid of [undefined,"","all","20261","-1"]) assert.equal(directorYear(invalid),"2026");
  assert.equal(directorYear("0"),"0"); assert.equal(directorYear("2025"),"2025");
  assert.deepEqual(directorYearOptions(directorResponseYears({period:{years:["2021","2025"]},years:[2025],stock:[{year:2026}]})),["2026","2025","2021"]);
});
test("every MRB overview has one placement per visible chart, following the selected year and lab", () => {
  for (const page of analysisPages) for (const year of ["2026","2025","0"]) {
    const placements=directorOverviewGroups(page,"panjang",year).flatMap(group=>group.charts);
    assert.equal(new Set(placements.map(chart=>chart.id)).size,placements.length,page.slug);
    const expected=analysisGroups(page,"panjang").flatMap(group=>group.charts).filter(chart=>page.slug!=="satisfaction-score" || chart.source.metric==="scores" && chart.source.form==="p19");
    assert.deepEqual(placements.map(chart=>chart.id).sort(),expected.map(chart=>chart.id).sort(),page.slug);
    for(const chart of page.charts) {
      const source=directorAnalysisSource(chart,"panjang",year), url=new URL(directorDetailPath(page,chart,"panjang",year),"https://portal.test");
      if(directorSupportsYear(chart)) assert.equal(source.year,year,chart.id);
      assert.equal(url.searchParams.get("year"),year,chart.id);
      if(chart.labs && !chart.fixedLab) assert.equal(url.searchParams.get("lab"),"panjang",chart.id);
    }
  }
});
test("undated report stock and public inventory retain their original scope", () => {
  for(const metric of ["personnel","gender","education","positions"]) {
    const chart=findAnalysisPage("qms","human-resources").charts.find(chart=>chart.source.metric===metric);
    assert.equal(directorSupportsYear(chart),false);
    assert.equal(directorAnalysisSource(chart,"","2025").year,undefined);
  }
  const chart=findAnalysisPage("scientific","cmc").charts.find(chart=>chart.id==="cmc-published");
  assert.equal(directorSupportsYear(chart),false);
  assert.equal(directorAnalysisSource(chart,"","2025").year,undefined);
  assert.equal(analysisSource(findAnalysisPage("services","laboratories").charts[0]).year,"0","legacy callers unchanged");
});
test("year navigation preserves chart/lab/form/snapshot but clears stale row and event selections",()=>{
  const query=directorPeriodQuery(new URLSearchParams({chart:"x",lab:"massa",form:"p19",snapshot:"july",p:"2",page:"3",cmc:"old",feedback:"row",explore:"old",q:"old",status:"old"}),"2025");
  assert.deepEqual(Object.fromEntries(query),{chart:"x",lab:"massa",form:"p19",snapshot:"july",year:"2025"});
});
test("source-year discovery includes different service metrics and survey forms",()=>{
  const paths=directorYearRequests(findAnalysisPage("services","laboratories"));
  for(const metric of ["queue","measurement","requests","locations"]) assert.ok(paths.some(path=>new URL(path,"https://portal.test").searchParams.get("metric")===metric),metric);
  for(const path of paths) assert.equal(new URL(path,"https://portal.test").searchParams.get("year"),"0");
  assert.equal(new Set(paths).size,paths.length);
  const survey=directorYearRequests(findAnalysisPage("services","satisfaction-score")).map(path=>new URL(path,"https://portal.test").searchParams.get("form"));
  assert.deepEqual(survey,["p19","p10","p9"]);
  for(const form of ["p19","p10","p9"]) assert.deepEqual(directorOverviewGroups(findAnalysisPage("services","satisfaction-score"),"massa","2025",form).flatMap(group=>group.charts.map(chart=>chart.source.form)),[form]);
});

test("layout keys survive copy changes and hidden widgets do not discover years", () => {
  for (const page of analysisPages) for (const lab of ["", "massa", "panjang"]) {
    const groups = directorOverviewGroups(page, lab);
    const renamed = directorOverviewGroups({ ...page, label: "New display title" }, lab, "2024");
    assert.deepEqual(groups.map(g => g.id), renamed.map(g => g.id));
    assert.equal(new Set(groups.map(g => g.id)).size, groups.length);
    for (const group of groups) assert.match(group.id, /^[a-z0-9-]+$/);
  }
  const page = findAnalysisPage("scientific", "recalibration");
  const hidden = (...ids) => ({ order: [], hidden: ids });
  const all = directorYearRequests(page);
  assert.equal(all.length, 1);
  assert.equal(directorYearRequests(page, "mrb", "", {
    "view.scientific.recalibration.main": hidden("mrb-recalibration"),
  }).length, 1, "the second chart shares the first chart's source");
  assert.deepEqual(directorYearRequests(page, "mrb", "", {
    "view.scientific.recalibration": hidden("main"),
  }), []);
  assert.deepEqual(directorYearRequests(page, "mrb", "", {
    "view.scientific.recalibration.main": hidden("mrb-recalibration", "mrb-recalibration-lab"),
  }), []);
  assert.deepEqual(directorYearRequests(findAnalysisPage("financial", "budget"), "mrb", "", {
    "view.financial.budget": hidden("mrb-budget", "budget-ro"),
  }), []);
  const tat = findAnalysisPage("services", "turnaround-time");
  const monitoring = directorYearRequests(tat, "mrb", "", {
    "view.services.turnaround-time": hidden("timing"),
  });
  assert.ok(monitoring.length && monitoring.every(path => !path.includes("service-timing")));
  assert.deepEqual(directorYearRequests(tat, "mrb", "", {
    "view.services.turnaround-time": hidden("monitoring", "timing"),
  }), []);
});

test("TAT year discovery shares authorization years and retains distinct registration years", () => {
  const page = findAnalysisPage("services", "turnaround-time");
  const sources = directorYearRequests(page, "mrb").map(path => new URL(path, "https://portal.test").searchParams);
  const requests = sources.filter(params => params.get("metric") === "service-timing");
  assert.deepEqual(sources.filter(q => q.get("projection") === "years").map(q => q.get("metric")),
    ["service-stages", "service-timing", "service-timing"]);
  assert.deepEqual(directorResponseYears({years: ["2021","2026"]}), ["2021","2026"]);
  assert.ok(page.charts.every(chart => !("projection" in directorAnalysisSource(chart, "massa", "2026"))));
  assert.deepEqual(requests.map(params => params.get("timing")), ["duration", "measurement"]);
  assert.deepEqual(requests.map(params => params.get("group")), ["Rentang durasi", "Bidang"]);
  assert.ok(requests.every(params => params.get("view") === "services" && params.get("year") === "0"));
});

test("year discovery never competes with visible charts beyond its two slots", async () => {
  const pending = new Map(), started = [];
  let active = true;
  const result = directorYearResults(["one", "two", "three", "four"], url => new Promise(resolve => {
    started.push(url); pending.set(url, resolve);
  }), () => active, 2);
  assert.deepEqual(started, ["one", "two"]);
  pending.get("two")(["2025"]);
  await Promise.resolve();
  assert.deepEqual(started, ["one", "two", "three"]);
  active = false;
  pending.get("one")(["2024"]);
  pending.get("three")(["2026"]);
  assert.deepEqual((await result).map(item => item.value), [["2024"], ["2025"], ["2026"]]);
  assert.equal(started.includes("four"), false);
});

test("secondary TAT year reads stay bounded and preserve partial source failures", async () => {
  const started = [], pending = new Map();
  let active = 0, peak = 0;
  const done = directorYearResults(["a", "b", "c", "d"], url => new Promise((resolve, reject) => {
    started.push(url); active++; peak = Math.max(peak, active);
    pending.set(url, { resolve: value => { active--; resolve(value); }, reject: error => { active--; reject(error); } });
  }));
  assert.deepEqual(started, ["a"]);
  const unavailable = new Error("Source unavailable");
  pending.get("a").resolve(["2025"]);
  await Promise.resolve();
  assert.deepEqual(started, ["a", "b"]);
  pending.get("b").reject(unavailable);
  await Promise.resolve();
  assert.deepEqual(started, ["a", "b", "c"]);
  assert.equal(active, 1);
  pending.get("c").resolve(["2026"]);
  await Promise.resolve();
  assert.deepEqual(started, ["a", "b", "c", "d"]);
  pending.get("d").resolve(["2024"]);
  const results = await done;
  assert.equal(peak, 1);
  assert.deepEqual(results, [
    { status: "fulfilled", value: ["2025"] }, { status: "rejected", reason: unavailable },
    { status: "fulfilled", value: ["2026"] }, { status: "fulfilled", value: ["2024"] },
  ]);
});

test("leaving a TAT scope stops queued metadata reads without aborting a shared cache entry", async () => {
  const started = [];
  let active = true, finish;
  const done = directorYearResults(["old-a", "old-b", "old-c"], url => {
    started.push(url);
    return new Promise(resolve => { finish = resolve; });
  }, () => active);
  assert.deepEqual(started, ["old-a"]);
  active = false;
  finish(["2025"]);
  assert.deepEqual(await done, [{ status: "fulfilled", value: ["2025"] }]);
  assert.deepEqual(started, ["old-a"]);
});
test("PNBP year discovery follows the selected reporting directorate",()=>{
  const pnbp=findAnalysisPage("financial","pnbp");
  assert.equal(directorYearRequests(pnbp,"tk").length,3);
  for(const scope of ["mrb","tk",""]) for(const path of directorYearRequests(pnbp,scope)) assert.equal(new URL(path,"https://portal.test").searchParams.get("directorate"),scope);
  assert.ok(directorYearRequests(pnbp,"mrb").some(path=>new URL(path,"https://portal.test").searchParams.get("metric")==="pnbp-quarterly"));
});

test("Massa revision year discovery and drilldowns use the same canonical event source", () => {
  const page = findAnalysisPage("services", "certificate-accuracy");
  const sources = directorYearRequests(page, "mrb", "massa").map(path => new URL(path, "https://portal.test").searchParams);
  const revisions = sources.filter(params => params.get("view") === "validated");
  assert.equal(revisions.length, 1);
  assert.equal(revisions[0].get("metric"), "service-revisions");
  assert.equal(revisions[0].get("field"), "massa");
  assert.equal(revisions[0].get("year"), "0");
  for (const year of ["2026", "2025", "0"]) {
    for (const chart of analysisGroups(page, "massa").flatMap(group => group.charts)) {
      const source = certificateAnalysisSource(page, directorAnalysisSource(chart, "massa", year));
      assert.equal(source.metric, "service-revisions");
      assert.equal(source.year, year);
      assert.equal(certificateAnalysisSource(page, analysisSource(chart, "massa", year)).year, year);
      const detail = new URL(directorDetailPath(page, chart, "massa", year), "https://portal.test");
      assert.equal(detail.searchParams.get("year"), year);
    }
    assert.ok(analysisOverviewGroups(page, "massa", year).every(group => group.year === year));
  }
  for (const lab of ["", "panjang"]) {
    for (const path of directorYearRequests(page, "mrb", lab)) {
      assert.equal(new URL(path, "https://portal.test").searchParams.has("metric"), false);
    }
  }
});

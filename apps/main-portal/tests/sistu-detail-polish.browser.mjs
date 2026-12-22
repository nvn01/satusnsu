import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { cpSync, existsSync, mkdirSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { setTimeout as pause } from "node:timers/promises";
import { chromium } from "playwright";
import { massaLab, inventoryAssets, originalPlans, groupPlanId } from "./fixtures/sistu-recalibration-links.mjs";
import { workflowDocuments, evidenceOption } from "./fixtures/sistu-recalibration-workflow.mjs";
import { assertBrowserTestEnvironment } from "./browser-test-environment.mjs";

// Compiled app, explicitly synthetic records, loopback API. No production requests.
const origin="http://127.0.0.1:3416",api="http://127.0.0.1:8080",out="sistu-detail-polish-browser-evidence";
assertBrowserTestEnvironment([origin,api]);
const strict=process.argv.includes("--assert-polish"),errors=[],captures=[],checks=[],writes=[],unexpectedWrites=[];
const assets=structuredClone(inventoryAssets.filter(a=>a.laboratoryId===massaLab.id));
Object.assign(assets[0],{name:"Barometer",manufacturer:"Ahlborn",model:"ALMEMO",serial:"CI-16090299",location:"R.1.25",fields:["Massa","Aliran"],notes:"Sumber inventaris belum menetapkan jenis pelaksanaan kalibrasi.",source:"6.4 Peralatan/1. Daftar Peralatan/Massa/Daftar standar dan alat.docx | tabel 1 baris 51"});
const docs=workflowDocuments().filter(d=>d.item.laboratoryId===massaLab.id);
for(let i=0;i<14;i++){
 const d=structuredClone(docs[0]);d.item.id="42000000-0000-4000-8000-"+String(i+1).padStart(12,"0");
 d.item.title=i<2?"Salinan profil personel laboratorium.pdf":"Bukti kompetensi laboratorium "+(i+1)+".pdf";
 d.item.latest={...d.item.latest,id:d.item.id.replace(/^4/,"5"),source:"Salinan byte-identik versi katalog a315683b-78c9-5c8d-95fc-c1ad2aca2cda; sumber: 6.2 Personel/1. CV/"+d.item.title+"; unggahan: b7f3ad8f-1105-5541-89ee-33f7e5b83dbf/"+d.item.title};
 d.versions=[d.item.latest];docs.push(d);
}
const person={id:"90000000-0000-4000-8000-000000000001",laboratoryId:massaLab.id,name:"Personel contoh",role:"",fields:["Gaya & Torsi"],year:2023,state:"DRAFT",revision:1,documentId:docs[3].item.id,source:"6.2 Personel/1. CV/Salinan profil personel laboratorium.pdf",notes:"Kandidat identitas dari arsip personel; nama/periode, keaktifan, peran dan lingkup perlu ditinjau PIC. Tidak diturunkan menjadi akun atau kewenangan teknis.",competenceCount:0,updatedAt:"2026-11-06T00:00:00Z"};
const calibration={id:"a0000000-0000-4000-8000-000000000001",function:"Tekanan",calibratedAt:"",calibratedYear:2025,dueAt:"",dueYear:2027,dueText:"2027",calibrationType:"UNKNOWN",certificate:"S.25-1985",provider:"",result:"",source:assets[0].source,notes:"Kalibrasi/jadwal terlapor pada inventaris sumber. Tahun saja tetap tahun; kelayakan dan hasil belum dinyatakan.",recordedAt:"2026-11-04T00:00:00Z"};
assets[0].schedules=[calibration];
const plans=structuredClone(originalPlans);
Object.assign(plans[1].data,{name:"Molbloc-L Laminar Element",dueYear:2029,provider:"KRISS KOREA",costRupiah:60543846,notes:"Satu rencana gabungan memiliki satu jadwal dan biaya."});
plans[1].data.recalibration.members.forEach((m,i)=>Object.assign(m,{name:"Molbloc-L Laminar Element",manufacturer:"Fluke Calibration",serial:["8208","8207","8206","4422"][i],specification:i<3?"0–30 LPM":"100 sccm",assetId:assets[i%2].id}));
const summary={laboratories:[massaLab],labs:[],years:[2026,2027,2029],year:2026,schedule:[],environment:[],subscopes:{options:[]}};
let failSave=true;
const mock=createServer((request,response)=>{
 const url=new URL(request.url,api),path=url.pathname.replace(/^\/main-portal/,"");
 const send=(body,status=200)=>{response.writeHead(status,{"Content-Type":"application/json","Cache-Control":"no-store"});response.end(JSON.stringify(body));};
 if(request.method!=="GET"){
  if(path==="/api/sistu/personnel/"+person.id){let raw="";request.on("data",c=>raw+=c);request.on("end",()=>{const body=JSON.parse(raw);writes.push(body);if(failSave){failSave=false;return send({error:"Koneksi terputus. Isian belum tersimpan; coba simpan kembali."},503);}return send({id:person.id});});return;}
  if(path.startsWith("/api/sistu/"))unexpectedWrites.push({method:request.method,path});return send({error:"Fixture hanya mengizinkan jalur simpan profil uji."},405);
 }
 if(path==="/api/auth/me")return send({username:"ci-details",displayName:"PIC laboratorium contoh",profile:"lab",role:"laboratory_manager",laboratories:[massaLab],sessionExpiresAt:"2099-12-31T00:00:00Z"});
 if(path==="/api/sistu")return send({laboratories:[massaLab],assets,documents:docs.map(d=>d.item)});
 if(path==="/api/sistu/workspaces")return send({laboratories:[massaLab]});
 if(path==="/api/sistu/summary")return send(summary);
 if(path==="/api/sistu/subscopes")return send({options:[],selected:{subscope:"",measurement:""},rows:[],coverage:[],monthly:[],periods:{},notes:[]});
 if(path==="/api/sistu/personnel")return send({items:[person]});
 if(path==="/api/sistu/environment")return send({items:[]});
 if(path==="/api/sistu/capabilities"||path==="/api/sistu/works")return send({items:[],fields:[],years:[2026],total:0,page:1,pages:1});
 if(path==="/api/sistu/personnel/"+person.id)return send({item:person,competence:[],history:[]});
 if(path==="/api/sistu/assets/"+assets[0].id)return send({item:assets[0],calibrations:[calibration],documents:docs.slice(0,2).map(d=>d.item),history:[],canEdit:true,relatedPlans:[]});
 if(path==="/api/sistu/maintenance")return send({items:plans,assets,notes:[]});
 if(path.startsWith("/api/sistu/maintenance/")){const item=plans.find(p=>p.id===path.split("/")[4]);return send({item,history:[{revision:1,reason:"Source fixture preserved",data:item.data,recordedAt:item.recordedAt}]});}
 if(path==="/api/sistu/evidence/options")return send({items:docs.flatMap(d=>d.versions.map(v=>evidenceOption(d,v))),more:false});
 if(path.startsWith("/api/sistu/documents/")){const d=docs.find(d=>d.item.id===path.split("/")[4]);return send(d||{});}
 return send({});
});
let server,browser,lastPage;
try{
 mkdirSync(out,{recursive:true});cpSync(".next/static",".next/standalone/.next/static",{recursive:true});if(existsSync("public"))cpSync("public",".next/standalone/public",{recursive:true});
 await new Promise((resolve,reject)=>{mock.once("error",reject);mock.listen(8080,"127.0.0.1",resolve);});
 server=spawn(process.execPath,[".next/standalone/server.js"],{env:{...process.env,PORT:"3416",HOSTNAME:"127.0.0.1",API_INTERNAL_URL:api},stdio:"inherit"});
 for(let i=0;i<120;i++){if(await fetch(origin+"/login").then(r=>r.ok).catch(()=>false))break;if(i===119||server.exitCode!==null)throw Error("Compiled app did not start");await pause(200);}
 browser=await chromium.launch({headless:true});
 for(const [width,height]of [[1440,900],[1366,768],[390,844],[390,500]]){
  const viewport=width+"x"+height;failSave=true;
  const context=await browser.newContext({viewport:{width,height},locale:"id-ID",reducedMotion:"reduce"});
  await context.addCookies([{name:"satusnsu_main_session",value:"ci-details-fixture",url:origin}]);
  const page=await context.newPage();lastPage=page;page.on("pageerror",e=>errors.push(e.message));
  async function ready(){await page.locator("main h1").waitFor();await page.waitForFunction(()=>document.fonts.status==="loaded");await pause(150);}
  async function shot(name){await ready();await page.mouse.move(1,1);const file=out+"/"+name+"-"+viewport+".png";await page.screenshot({path:file,animations:"disabled"});const geometry=await page.evaluate(()=>({url:location.pathname,viewport:[innerWidth,innerHeight],pageWidth:document.documentElement.scrollWidth,dialog:!!document.querySelector("dialog[open]"),buttons:[...document.querySelectorAll("dialog[open] [data-editor-footer] button,dialog[open] [data-maintenance-footer] button")].filter(n=>/^(Batal|Simpan)/.test(n.textContent.trim())).map(n=>{const r=n.getBoundingClientRect();return{text:n.textContent.trim(),visible:r.top>=0&&r.bottom<=innerHeight&&r.left>=0&&r.right<=innerWidth};})}));captures.push({name,file,...geometry});if(strict){assert.ok(geometry.pageWidth<=width+1,"No page overflow at "+name);if(geometry.dialog&&geometry.buttons.length)assert.ok(geometry.buttons.every(b=>b.visible),"Save and cancel visible at "+name+" "+viewport);}writeFileSync(out+"/captures.json",JSON.stringify({source:process.env.GITHUB_SHA,synthetic:true,captures,checks,errors},null,2));}
  async function close(){const accept=d=>d.accept();page.on("dialog",accept);try{await page.locator("dialog[open]").getByRole("button",{name:/^(Tutup|×)/}).first().click();await page.locator("dialog[open]").waitFor({state:"detached"});}finally{page.off("dialog",accept);}}
  async function bottom(){const d=page.locator("dialog[open]");const scroll=d.locator("[data-editor-scroll],[data-maintenance-scroll]").first();await(scroll.count().then(n=>n?scroll:d)).then(l=>l.evaluate(n=>n.scrollTo(0,n.scrollHeight)));await pause(80);}
  await page.goto(origin+"/sistu/personnel?"+new URLSearchParams({lab:massaLab.id,person:person.id}));await page.getByRole("heading",{name:person.name,exact:true}).waitFor();await shot("personnel-detail");
  if(strict){const tabs=page.getByRole("tablist",{name:"Bagian rekaman personel"});assert.equal(await tabs.locator('[tabindex="0"]').count(),1);await tabs.getByRole("tab").first().focus();await page.keyboard.press("End");assert.equal(await tabs.getByRole("tab").last().getAttribute("aria-selected"),"true");await page.keyboard.press("Home");await page.keyboard.press("Tab");assert.equal(await page.evaluate(()=>document.activeElement?.getAttribute("role")),"tabpanel");checks.push(viewport+": personnel keyboard tabs enter selected panel");}
  await page.getByRole("button",{name:"Edit profil",exact:true}).click();await shot("personnel-edit-top");
  const search=page.getByRole("searchbox",{name:"Cari bukti",exact:true});if(await search.count()){await search.fill("tidak-ada-dokumen");await search.scrollIntoViewIfNeeded();await shot("evidence-empty-search");await search.fill("");}
  await bottom();await shot("personnel-edit-bottom");
  await page.getByRole("textbox",{name:"Nama personel",exact:true}).fill("Personel contoh — perubahan");
  await page.locator("dialog[open]").getByRole("button",{name:/^Simpan/}).click();await page.getByRole("alert").filter({hasText:"Koneksi terputus"}).waitFor();await shot("personnel-save-error");
  assert.equal(await page.getByRole("textbox",{name:"Nama personel",exact:true}).inputValue(),"Personel contoh — perubahan");
  await page.locator("dialog[open]").getByRole("button",{name:/^Simpan/}).click();await page.locator("dialog[open]").waitFor({state:"detached"});
  assert.equal(writes.at(-1).requestId,writes.at(-2).requestId,"Failed save retry keeps the idempotency key");checks.push(viewport+": save retry retains values and requestId");
  await page.getByRole("button",{name:/^Tambah rekaman kompetensi$/}).click();await shot("competence-form-top");await bottom();await shot("competence-form-bottom");await close();
  await page.goto(origin+"/sistu/equipment?"+new URLSearchParams({lab:massaLab.id,asset:assets[0].id}));await page.getByRole("heading",{name:"Barometer",exact:true}).waitFor();await shot("equipment-detail");
  const editIdentity = page.getByRole("button", { name: "Edit identitas", exact: true });
  const recordCalibration = page.getByRole("button", { name: "Catat kalibrasi", exact: true });
  const identityPath = new URL(page.url()).pathname;
  await page.locator("#asset-tab-label").click();
  await page.waitForURL(url => url.pathname.endsWith("/label"));
  await page.locator("#asset-panel-label").waitFor();
  if (strict) {
    const label = page.locator("[data-sistu-label]");
    assert.match(await label.textContent(), /Tekanan · 2027 \(tahun saja\)/, "Label separates the function, year and precision");
    await page.emulateMedia({ media: "print" });
    await page.evaluate(() => document.body.classList.add("sistu-print-label"));
    assert.equal(await label.isVisible(), true);
    assert.equal(await page.getByText("Riwayat pencatatan", { exact: true }).evaluate(node => node.getClientRects().length), 0,
      "History consumes no printed pages behind the label");
    await page.evaluate(() => document.body.classList.remove("sistu-print-label"));
    await page.emulateMedia({ media: "screen" });
  }
  // Hold the route response, not the tab click. The optimistic panel is
  // visible before the destination can safely own a new form.
  let releaseIdentity;
  const held = new Promise(resolve => { releaseIdentity = resolve; });
  const identityRoute = url => url.pathname === identityPath;
  const holdRoute = async route => {
    if (route.request().headers().rsc === "1") await held;
    await route.continue();
  };
  await page.route(identityRoute, holdRoute);
  try {
    const requested = page.waitForRequest(request => identityRoute(new URL(request.url())) && request.headers().rsc === "1");
    await page.locator("#asset-tab-identity").click();
    await requested;
    await page.locator("#asset-panel-identity").waitFor();
    assert.equal(await editIdentity.isDisabled(), true, "The outgoing record cannot open a draft");
    assert.equal(await recordCalibration.isDisabled(), true, "Calibration waits for the destination record");
  } finally {
    releaseIdentity();
  }
  // Unrouting a held request can resume it before route.continue() runs.
  // Keep the handler until the response has committed the new URL.
  await page.waitForURL(identityRoute);
  await page.unroute(identityRoute, holdRoute);
  await editIdentity.click();
  await page.locator("dialog[open]").waitFor();
  checks.push(viewport + ": editor opens on the destination after a delayed tab change");
  await shot("equipment-edit");await close();
  await page.getByRole("tab", { name: "Identitas", exact: true }).focus();
  await page.keyboard.press("ArrowRight");
  await page.waitForURL(url => url.pathname.endsWith("/calibration"));
  await shot("equipment-calibration-history");
  if (strict) {
    await page.locator("#asset-tab-calibration:focus").waitFor();
    await page.keyboard.press("Tab");
    assert.equal(await page.evaluate(() => document.activeElement?.id), "asset-panel-calibration", "Tab enters the panel after a routed keyboard change");
    const facts = page.locator("#asset-panel-calibration article").first();
    assert.equal(await facts.getByText("2027", { exact: true }).count(), 1, "An identical source year is not repeated as a second fact");
  }
  await page.getByRole("button",{name:"Catat kalibrasi",exact:true}).click();await shot("calibration-form-top");if(strict&&height===500){assert.equal(await page.getByRole("combobox",{name:"Tanggal kalibrasi yang diketahui",exact:true}).evaluate(n=>{const r=n.getBoundingClientRect(),b=n.closest("[data-editor-scroll]").getBoundingClientRect();return r.top>=b.top&&r.bottom<=b.bottom;}),true,"Calibration date choice visible at 390x500");}await bottom();await shot("calibration-form-bottom");
  if (strict && height === 500) {
    const guide = page.getByRole("combobox", { name: "Lompat ke bagian formulir" });
    await guide.selectOption("0");
    assert.equal(await page.evaluate(() => document.activeElement?.getAttribute("name")), "calibrationType");
    assert.equal(await page.locator("[data-editor-scroll]").evaluate(node => node.scrollTop), 0);
    await page.getByRole("button", { name: /Ke isian wajib yang kosong/ }).click();
    assert.equal(await page.evaluate(() => document.activeElement?.getAttribute("name")), "source");
    await page.getByRole("combobox", { name: "Tanggal kalibrasi yang diketahui", exact: true }).selectOption("year");
    await page.getByRole("combobox", { name: "Jadwal berikutnya yang diketahui", exact: true }).selectOption("year");
    const calibrated = page.getByRole("spinbutton", { name: "Tahun kalibrasi", exact: true });
    const due = page.getByRole("spinbutton", { name: "Tahun jadwal berikutnya", exact: true });
    await page.getByRole("button", { name: /Ke isian wajib yang kosong, 3 tersisa/ }).click();
    assert.equal(await calibrated.evaluate(input => document.activeElement === input), true);
    await calibrated.fill("2025");
    await page.getByRole("button", { name: /Ke isian wajib yang kosong, 2 tersisa/ }).click();
    assert.equal(await due.evaluate(input => document.activeElement === input), true);
    assert.equal(await due.inputValue(), "", "Do not infer the next schedule from the calibration year");
    await shot("calibration-form-years");
  }
  await close();
  await page.goto(origin+"/labs/snsu-massa/recalibration");await page.getByRole("button",{name:"Buat rencana",exact:true}).waitFor();await shot("recalibration-register");
  await page.getByText("Ekspor & impor",{exact:true}).click();await shot("recalibration-utilities");
  if (strict && width === 390 && height === 844) {
    await page.setViewportSize({ width: 320, height });
    const narrowMenu = await page.locator("details[open]").filter({ hasText: "Unduh Excel" }).locator("div").first().boundingBox();
    assert.ok(narrowMenu && narrowMenu.x >= 0 && narrowMenu.x + narrowMenu.width <= 320, "The export menu stays inside a narrow phone");
    await page.setViewportSize({ width, height });
  }
  if(strict){const menu=page.locator("details[open]").filter({hasText:"Unduh Excel"}).first();const b=await menu.locator("div").first().boundingBox();assert.ok(b&&b.x>=0&&b.x+b.width<=width,"Utility menu stays inside viewport");}
  await page.getByText("Ekspor & impor",{exact:true}).click();
  await page.getByRole("button",{name:"Buat rencana",exact:true}).click();await shot("new-plan-top");
  if(strict){
   const picker=page.locator("dialog[open] [data-maintenance-asset-picker]");
   const search=picker.getByRole("searchbox",{name:"Cari alat inventaris untuk jadwal",exact:true});
   await search.fill(assets[0].serial);await picker.locator(`button[data-asset-id="${assets[0].id}"]`).waitFor();
   assert.equal(await picker.getByRole("combobox").count(),0,"Equipment is chosen directly from search results");
   assert.equal(await picker.locator("[data-selected-identity]").count(),0,"Typing a matching serial does not auto-select equipment");
   await search.scrollIntoViewIfNeeded();await shot("new-plan-asset-results");
   const firstResult=picker.locator(`button[data-asset-id="${assets[0].id}"]`);
   assert.equal(await firstResult.evaluate(n=>{const r=n.getBoundingClientRect(),b=n.closest("[data-maintenance-scroll]").getBoundingClientRect();return r.top>=b.top&&r.bottom<=b.bottom;}),true,"The first equipment result is visible above the footer while searching at "+viewport);
   await picker.locator(`button[data-asset-id="${assets[0].id}"]`).click();
   await picker.locator("[data-selected-identity]").getByText(assets[0].name,{exact:true}).waitFor();
   await shot("new-plan-asset-selected");checks.push(viewport+": explicit equipment result selection replaces the two-control picker");
  }
  await page.locator("dialog[open] details").evaluateAll(nodes=>nodes.forEach(n=>n.open=true));await bottom();await shot("new-plan-bottom");await close();
  await page.goto(origin+"/labs/snsu-massa/recalibration/"+groupPlanId);await page.getByRole("heading",{name:"Molbloc-L Laminar Element",exact:true}).waitFor();await shot("recalibration-detail");
  if(strict){
   const checklist=page.locator("details").filter({hasText:"Persiapan penyelesaian"}).first();await checklist.locator("summary").click();await shot("completion-prerequisites");
   await checklist.getByRole("button",{name:"Isi tanggal diterima",exact:true}).click();await page.waitForFunction(()=>document.activeElement?.matches('[data-process-date="receivedLab"]'));assert.equal(await page.locator("[data-process-stage]").inputValue(),"UNKNOWN");await shot("prerequisite-received-date");await close();
   await checklist.getByRole("button",{name:"Tautkan sertifikat",exact:true}).click();assert.equal(await page.getByRole("combobox",{name:"Kegunaan bukti",exact:true}).inputValue(),"CERTIFICATE");await shot("prerequisite-certificate");await close();await checklist.locator("summary").click();checks.push(viewport+": prerequisites open the requested date or certificate without changing stage");
  }
  assert.equal(await page.getByRole("button",{name:/^(Perbarui proses|Edit rencana)$/}).count(),0,"One action opens the complete recalibration editor");
  const savedPlan=structuredClone(plans[1].data);
  await page.getByRole("button",{name:"Edit rekalibrasi",exact:true}).click();
  const recalibrationEditor=page.getByRole("dialog",{name:"Edit rekalibrasi",exact:true});
  const recalibrationForm=recalibrationEditor.locator('[data-editor-intent="recalibration"]');await recalibrationForm.waitFor();
  if(strict){
   const reason=recalibrationEditor.getByRole("textbox",{name:"Alasan perubahan",exact:true});
   assert.equal(await reason.evaluate(n=>n.required&&!!n.closest("[data-maintenance-scroll]")),true,"Required change reason belongs to the scrolling draft");
   assert.equal(await recalibrationEditor.locator("[data-maintenance-footer]").getByRole("textbox").count(),0);
   assert.equal(await recalibrationEditor.getByRole("textbox",{name:"Nama alat / standar",exact:true}).inputValue(),savedPlan.name);
   assert.equal(await recalibrationEditor.getByText("Sel sumber Excel",{exact:true}).count(),1,"One editor retains source disclosures alongside process controls");
   assert.deepEqual(await recalibrationForm.evaluate(form=>[...form.elements].filter(n=>n instanceof HTMLButtonElement&&n.type==="submit").map(n=>n.textContent.trim())),["Simpan rekalibrasi"]);
  }
  await shot("recalibration-editor-top");
  const processSection=recalibrationEditor.locator("[data-external-calibration-stage]");
  const stage=processSection.locator("[data-process-stage]");
  async function revealStage(){await stage.evaluate(n=>{const body=n.closest("[data-maintenance-scroll]");body.scrollTop+=n.getBoundingClientRect().top-body.getBoundingClientRect().top-24;});await pause(80);}
  await revealStage();await shot("process-form-top");await stage.selectOption("CALIBRATION");await revealStage();
  await shot("process-form-with-date");
  if(strict&&height===500){assert.equal(await processSection.locator('[data-process-stage],[data-process-date="calibration"]').evaluateAll(nodes=>nodes.length===2&&nodes.every(n=>{const r=n.getBoundingClientRect(),b=n.closest('[data-maintenance-scroll]').getBoundingClientRect();return r.top>=b.top&&r.bottom<=b.bottom;})),true,"Process stage and its date both fit in the unified scrolling form at 390x500");}
  await processSection.locator("details").evaluateAll(nodes=>nodes.forEach(n=>n.open=true));
  const costs=processSection.locator("summary").filter({hasText:/^Rincian biaya rupiah/});
  await costs.getByText("Belum ada biaya aktual",{exact:true}).waitFor();await costs.scrollIntoViewIfNeeded();await shot("process-costs");
  await bottom();await shot("process-form-bottom");
  if(strict){
   const proofs=processSection.locator("[data-process-proofs]");await proofs.getByRole("button",{name:"Tambah bukti",exact:true}).click();
   await proofs.getByRole("combobox",{name:"Sumber bukti",exact:true}).selectOption("existing");
   const versions=proofs.getByRole("combobox",{name:"Versi dokumen tersimpan",exact:true});
   await versions.locator('option[value="'+docs[0].versions[0].id+'"]').waitFor({state:"attached"});await versions.selectOption(docs[0].versions[0].id);
   await versions.scrollIntoViewIfNeeded();await shot("proof-version-picker");await proofs.getByRole("button",{name:"Pilih versi bukti",exact:true}).click();
   await page.locator("[data-maintenance-footer]").getByText("Perubahan tautan bukti belum disimpan.",{exact:true}).waitFor();
   await proofs.getByText(/Bukti sudah dipilih.*Simpan rekalibrasi/).waitFor();
   await proofs.locator("li").first().scrollIntoViewIfNeeded();await shot("proof-ready-to-save");
   assert.equal(await stage.inputValue(),"CALIBRATION","Selecting evidence does not reset the stage");
   assert.equal(await recalibrationEditor.getByRole("textbox",{name:"Nama alat / standar",exact:true}).inputValue(),savedPlan.name);
   assert.equal(await recalibrationEditor.getByLabel("Dokumen acuan jadwal",{exact:true}).inputValue(),savedPlan.source);
   checks.push(viewport+": immutable proof selection marks its unsaved link and preserves identity, source and stage");
  }await close();assert.deepEqual(plans[1].data,savedPlan,"Discarded unified edits preserve saved schedule, costs, source and evidence");
  if(strict){await page.getByRole("button",{name:"Edit rekalibrasi",exact:true}).click();const input=page.getByRole("dialog",{name:"Edit rekalibrasi",exact:true}).getByRole("textbox",{name:"Nama alat / standar",exact:true});await input.fill("Perubahan belum disimpan");page.once("dialog",d=>d.dismiss());await page.keyboard.press("Escape");assert.equal(await page.locator("dialog[open]").count(),1,"Dismissing discard keeps form open");assert.equal(await input.inputValue(),"Perubahan belum disimpan");checks.push(viewport+": dirty Escape preserves form");await close();}
  if(strict&&(width===1440||height===500)){
   await page.goto(origin+"/sistu/environment?"+new URLSearchParams({lab:massaLab.id}));await page.getByRole("button",{name:"Catat pengamatan",exact:true}).click();await shot("environment-form-top");await bottom();await shot("environment-form-bottom");await close();
   await page.goto(origin+"/sistu/capabilities?"+new URLSearchParams({lab:massaLab.id,view:"methods"}));await page.getByRole("button",{name:"Tambah metode",exact:true}).click();await shot("method-form-top");await bottom();await shot("method-form-bottom");await close();
   await page.goto(origin+"/sistu/quality?"+new URLSearchParams({lab:massaLab.id}));await page.getByRole("button",{name:"Tambah tindakan",exact:true}).click();await shot("quality-form-top");await bottom();await shot("quality-form-bottom");await close();
  }
  await context.close();
 }
 assert.deepEqual(errors,[],"No app JavaScript errors");
 assert.deepEqual(unexpectedWrites,[],"Recalibration selection, evidence and dismiss checks do not auto-save business records");
 writeFileSync(out+"/result.json",JSON.stringify({source:process.env.GITHUB_SHA,synthetic:true,strict,captures:captures.length,checks,errors,personnelSaveAttempts:writes.length},null,2));
}catch(error){if(lastPage)await lastPage.screenshot({path:out+"/failure.png"}).catch(()=>{});throw error;}
finally{await browser?.close();server?.kill();await new Promise(resolve=>mock.close(resolve));}

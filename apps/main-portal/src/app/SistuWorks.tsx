"use client";
import Link from "./PortalRouting";
import { useRouter, useSearchParams } from "./PortalRouting";
import { useState } from "react";
import { Download, Plus } from "lucide-react";
import { apiFetch } from "../lib/portal-api";
import { sistuDate,stateLabels,type SistuLab } from "../lib/sistu";
import { inventoryReviewQuery,returnCoverage,returnLabels,proofPurposes,workKinds,workPhases,workOriginHref,type WorkVersion,type WorkDetail,type WorkList } from "../lib/sistu-works";
import { useSistuRequest } from "../lib/use-sistu";
import { sourceHref } from "../lib/sistu";
import SistuWorkEditor from "./SistuWorkEditor";
import styles from "./sistu.module.css";
import SistuInfo from "./SistuInfo";
import { preserveSubscopeHref, scopeParameters } from "../lib/sistu-subscopes";
import { WorkspaceRegister } from "./WorkspaceLayout";
import { SistuActiveFilters, SistuFilterDetails, SistuSearch } from "./SistuRegisterFilters";
import { SistuPager, useSistuRegisterFocus } from "./SistuRegisterNavigation";

export default function SistuWorks({lab,insitu=false}:{lab:SistuLab;insitu?:boolean}){
 const params=useSearchParams(),router=useRouter();const [refresh,setRefresh]=useState(0),[editing,setEditing]=useState(false),[notice,setNotice]=useState(""),[busy,setBusy]=useState(false),[tab,setTab]=useState("summary");
 const base=insitu?"/sistu/equipment":"/sistu/quality";const selected=params.get("work")||"";
 const filters={kind:insitu?"INSITU":params.get("kind")||"QUALITY",q:params.get("q")||"",field:params.get("field")||"",phase:params.get("phase")||"",state:params.get("state")||"",year:params.get("year")||"",p:params.get("p")||"1"};
 const inventoryOnly = !insitu && filters.q.toUpperCase() === inventoryReviewQuery;
 const query=new URLSearchParams({lab:lab.id,...filters,...scopeParameters(params)});const list=useSistuRequest<WorkList>(selected ? null : "/api/sistu/works?"+query,refresh);const detail=useSistuRequest<WorkDetail>(selected?"/api/sistu/works/"+encodeURIComponent(selected)+"?"+new URLSearchParams({lab:lab.id}):null,refresh);
 const registerPage = list.data?.page || Number(filters.p) || 1;
 const registerContext = new URLSearchParams(query); registerContext.delete("p");
 const { anchor: registerRef, requestPageFocus } = useSistuRegisterFocus(registerPage, Boolean(list.data) && !selected, registerContext.toString() + ":" + selected);
 function changePage(next: number) { requestPageFocus(next); navigate({ p: String(next) }); }
 const requestedVersion = params.get("version");
 const v = requestedVersion ? detail.data?.versions.find(version => version.id === requestedVersion) : detail.data?.versions[0];
 function href(patch:Record<string,string>){const q=new URLSearchParams({lab:lab.id,...(insitu?{view:"insitu"}:{}),...Object.fromEntries(params)});Object.entries(patch).forEach(([k,v])=>v?q.set(k,v):q.delete(k));return base+"?"+q;}
 function navigate(patch:Record<string,string>){router.replace(href(patch),{scroll:false});}
 async function download(){setBusy(true);setNotice("");try{const r=await apiFetch("/api/sistu/works/export?"+query,{credentials:"same-origin",cache:"no-store"});if(!r.ok){const data=await r.json();throw new Error(data.error||"Ekspor belum tersedia");}const url=URL.createObjectURL(await r.blob()),a=document.createElement("a");a.href=url;a.download=insitu?"insitu-sistu.xlsx":"tindakan-mutu-sistu.xlsx";document.body.append(a);a.click();a.remove();window.setTimeout(()=>URL.revokeObjectURL(url),1000);setNotice("Unduhan seluruh versi sesuai filter dimulai.");}catch(e){setNotice(e instanceof Error?e.message:"Ekspor gagal.");}finally{setBusy(false);}}
 function saved(id:string){setEditing(false);setRefresh(n=>n+1);setNotice("Versi baru disimpan; rekaman dan bukti sebelumnya tetap tersedia.");navigate({work:id,version:""});}
 const common=detail.data?.item;
 const historical = v && v.id !== detail.data?.versions[0]?.id;
 const versionPicker = v && detail.data && <label className={styles.versionPicker}>Versi tersimpan<select value={v.id} onChange={event => navigate({ version: event.target.value })}>
   {detail.data.versions.map(version => <option key={version.id} value={version.id}>{version.sequence} · {sistuDate(version.recordedAt)} · {stateLabels[version.state]}</option>)}
 </select></label>;
 const originalInventory = common?.code.startsWith(inventoryReviewQuery) ? detail.data?.versions.find(version => version.sequence === 1) : undefined;
 return <><p role="status" className={styles.notice}>{notice}</p>{selected?<>
 <Link className={styles.back} href={href({work:"",version:""})}>← Daftar {insitu?"kegiatan insitu":"tindakan mutu"}</Link>
 {detail.error?<p role="alert" className={styles.error}>{detail.error}</p>:detail.data && !v ? <p className={styles.error} role="alert">Versi pada tautan tidak tersedia.</p> : !common||!v?<p role="status">Memuat rekaman…</p>:<><div className={styles.detailHeading}><div><p className={styles.note}>{originalInventory ? "Pemeriksaan identitas alat" : common.code + " · " + workKinds[common.kind]}</p><h2>{v.title}</h2><p><span className={styles.tag} data-state={v.state}>{stateLabels[v.state]}</span> · {workPhases[v.phase]}</p></div>{historical ? <Link className={styles.button} href={href({ version: "" })}>Buka versi terbaru untuk mencatat hasil</Link> : <button className={styles.primary} onClick={()=>setEditing(true)}>{originalInventory ? "Catat hasil tinjauan" : insitu ? "Perbarui catatan kegiatan" : "Catat versi / perbaikan"}</button>}</div>
 {!originalInventory && versionPicker}
 <div role="tablist" aria-label="Rincian kegiatan dan tindakan" className={styles.tabs}>{[["summary","Ringkasan"],["equipment",insitu?"Alat & order":"Rencana & realisasi"],["proofs","Bukti"],["history","Riwayat"]].map(([key,label])=><button key={key} type="button" role="tab" aria-selected={tab===key} aria-controls={"work-panel-"+key} id={"work-tab-"+key} onClick={()=>setTab(key)}>{label}</button>)}</div>
 <section className={styles.section} role="tabpanel" id={"work-panel-"+tab} aria-labelledby={"work-tab-"+tab}>
 {tab==="summary"&&<>{originalInventory && <InventoryReview version={v} lab={lab.id} />}<Facts rows={[["Lingkup",v.fields.join(" · ")],["Tanggal / tahun sumber",sistuDate(v.date,v.year)],...(v.insitu?[["Tujuan",v.insitu.destination],["Keperluan",v.insitu.purpose],["Keluar — teks sumber",v.insitu.departureText],["Kembali — tanggal tercatat",sistuDate(v.insitu.returnDate)],["Kembali — teks sumber",v.insitu.returnText],["Tim pada sumber",v.insitu.team],["Persetujuan pada sumber",v.insitu.approval],["Nomor berita acara",v.insitu.minutesNumber]] as [string,string][]:[]) ,["Sumber",v.source],...(!originalInventory ? [["Catatan / alasan perbaikan",v.notes] as [string, string]] : [])]}/>{v.origin&&<p className={styles.source}>Asal: <Link href={preserveSubscopeHref(workOriginHref(v.origin,lab.id),params)}>{v.origin.title} · {v.origin.label}</Link></p>}{v.insitu&&<p className={styles.sourceNote}>{returnLabels[returnCoverage(v.equipment)]}. Tanggal kembali pada form belum membuktikan setiap alat sudah diperiksa.</p>}<Verification v={v}/></>}
 {tab==="equipment"&&(v.insitu?<><h3>Peralatan lab yang dibawa</h3>{v.equipment.length?v.equipment.map((a,i)=><article className={styles.record} key={i}><h4>{a.name}</h4><Facts rows={[["Identitas sumber",a.identity],["Jumlah sumber",a.quantity],["Kondisi keluar",a.outgoingCondition],["Pemeriksa keluar",a.outgoingInspector],["Kondisi kembali",a.returningCondition],["Pemeriksa kembali",a.returningInspector],["Sumber",a.source]]}/>{a.assetId&&<Link href={preserveSubscopeHref("/sistu/equipment?"+new URLSearchParams({lab:lab.id,asset:a.assetId}),params)}>Buka identitas alat →</Link>}</article>):<p className={styles.empty}>Baris alat lab belum tersedia. Alat pelanggan pada berita acara tidak otomatis menjadi inventaris lab.</p>}<h3>Entri order terhubung</h3><Orders v={v}/></>:<>{v.quality&&<Facts rows={[["Masalah / peluang",v.quality.problem],["Tujuan",v.quality.objective],["Rencana",v.quality.plan],["Sumber daya",v.quality.resources],["Penanggung jawab",v.quality.assignee],["Target tanggal",sistuDate(v.quality.dueDate)],["Jadwal — teks sumber",v.quality.scheduleText],["Tindakan aktual",v.quality.action],["Akar masalah",v.quality.rootCause],["Pemeriksaan efektivitas",v.quality.effectiveness]]}/>}<Verification v={v}/><Orders v={v}/></>)}
 {tab==="proofs"&&<><h3>Bukti pada versi ini</h3>{v.proofs.length?v.proofs.map((p,i)=><article className={styles.record} key={i}><strong>{p.target.title}</strong><p>{proofPurposes[p.purpose]} · {p.target.label}</p><p className={styles.source}>{p.section}</p><Link href={preserveSubscopeHref("/sistu/documents?"+new URLSearchParams({lab:lab.id,document:p.target.parentId,version:p.documentVersionId}),params)}>Buka dokumen →</Link>{sourceHref(p.target.sourceUrl)&&<p><a href={sourceHref(p.target.sourceUrl)} target="_blank" rel="noopener noreferrer">Buka versi sumber ↗</a></p>}{p.target.hasFile&&<p><a href={"/api/sistu/documents/"+p.target.parentId+"/versions/"+p.target.id+"/file"} download>Unduh bukti</a></p>}<SistuInfo label="Sumber dan identitas versi"><p>{p.target.source}</p><p className={styles.checksum}>{p.target.checksum||"Checksum belum tersedia"}</p></SistuInfo></article>):<p className={styles.empty}>Belum ada bukti pada versi ini.</p>}<p className={styles.note}>{originalInventory ? "Gunakan Catat hasil tinjauan untuk menambah bukti. Tautan sumber awal tetap tersimpan." : "Tautkan atau koreksi bukti melalui Catat versi / perbaikan."}</p></>}
 {tab==="history"&&<><h3>Riwayat pencatatan</h3><ol className={styles.history}>{detail.data?.history.map(e=><li key={e.id}><strong>{e.kind==="SOURCE_IMPORTED"?"Draf sumber diimpor":"Versi / perbaikan dicatat"}</strong><p>{sistuDate(e.recordedAt)} · {e.actor}</p><p>{String(e.snapshot.notes||"")}</p></li>)}</ol></>}
 </section>
 {originalInventory && originalInventory.id !== v.id && <details className={styles.section}><summary>Baris sumber awal · versi {originalInventory.sequence}</summary><InventoryReview version={originalInventory} lab={lab.id} /></details>}
 {originalInventory && <details className={styles.section}><summary>Pilih versi rekaman</summary>{versionPicker}</details>}
 </>}
 </>:<>
 {!insitu && <nav className={styles.workTabs} aria-label="Bagian Tindakan Mutu">
   <Link href={href({ q: "", p: "", kind: "", phase: "", state: "", year: "", field: "" })} aria-current={!inventoryOnly ? "page" : undefined}>Semua tindakan</Link>
   <Link href={href({ q: inventoryReviewQuery, p: "", kind: "", phase: "", state: "", year: "", field: "" })} aria-current={inventoryOnly ? "page" : undefined}>Pemeriksaan identitas</Link>
 </nav>}
 <WorkspaceRegister title={insitu ? "Daftar kegiatan insitu" : inventoryOnly ? "Periksa identitas alat" : "Daftar tindakan mutu"} count={list.data?.total}
   description={insitu ? "Cari order atau berita acara untuk melanjutkan catatan alat yang dibawa dan diperiksa saat kembali." : inventoryOnly ? "Buka kelompok baris sumber, cocokkan identitas dengan inventaris, lalu catat hasil tinjauan." : "Tahap, jadwal, dan bukti yang tercatat pada tindakan."}
   actions={<><button className={styles.button} disabled={busy || !list.data} onClick={download}><Download size={15} aria-hidden="true" />Unduh Excel</button>{!inventoryOnly && <button className={styles.primary} onClick={() => setEditing(true)}><Plus size={15} aria-hidden="true" />{insitu ? "Catat kegiatan" : "Tambah tindakan"}</button>}</>}
   filters={<form className={styles.registerFilters} key={params.toString()} onSubmit={event => {
     event.preventDefault();
     const next = Object.fromEntries([...new FormData(event.currentTarget)].map(([key, value]) => [key, String(value)]));
     navigate({ ...next, p: "", work: "", version: "" });
   }}>
     {inventoryOnly ? <input type="hidden" name="q" value={inventoryReviewQuery} /> :
       <SistuSearch label={insitu ? "Cari kegiatan" : "Cari tindakan"}><input type="search" name="q" maxLength={200} defaultValue={filters.q} placeholder={insitu ? "Nomor order, berita acara, atau tujuan" : "Kode, masalah, atau sumber"} /></SistuSearch>}
     <label>Tahap<select name="phase" defaultValue={filters.phase}><option value="">Semua tahap</option>{Object.entries(workPhases).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
     {inventoryOnly && <button type="submit" className={styles.button}>Terapkan tahap</button>}
     <SistuFilterDetails open={Boolean(filters.field || filters.year || filters.state || !insitu && filters.kind !== "QUALITY")}>
       {!insitu && <label>Jenis<select name="kind" defaultValue={filters.kind}><option value="QUALITY">Peningkatan &amp; perbaikan</option><option value="IMPROVEMENT">Peningkatan</option><option value="CORRECTION">Perbaikan</option></select></label>}
       {Boolean(list.data?.fields.length) && <label>Lingkup tercatat<select name="field" defaultValue={filters.field}><option value="">Semua lingkup</option>{list.data?.fields.map(field => <option key={field}>{field}</option>)}</select></label>}
       <label>Tahun sumber<select name="year" defaultValue={filters.year}><option value="">Semua tahun</option>{[...new Set([filters.year, ...(list.data?.years.map(String) || [])])].filter(Boolean).sort((a,b) => Number(b)-Number(a)).map(year => <option key={year}>{year}</option>)}</select></label>
       <label>Status<select name="state" defaultValue={filters.state}><option value="">Belum diarsipkan</option>{Object.entries(stateLabels).map(([key, label]) => <option key={key} value={key}>{label}</option>)}</select></label>
       <button type="submit" className={styles.button}>Terapkan filter</button>
     </SistuFilterDetails>
     <SistuActiveFilters values={[!inventoryOnly && filters.q && `Pencarian: ${filters.q}`, filters.phase && `Tahap: ${workPhases[filters.phase] || filters.phase}`, filters.field && `Lingkup: ${filters.field}`, filters.year && `Tahun: ${filters.year}`, filters.state && `Status: ${stateLabels[filters.state] || filters.state}`, !insitu && filters.kind !== "QUALITY" && `Jenis: ${workKinds[filters.kind] || filters.kind}`]} onReset={() => navigate({ q: inventoryOnly ? inventoryReviewQuery : "", phase: "", field: "", year: "", state: "", kind: "", p: "" })} />
   </form>}>
 {list.error?<p role="alert" className={styles.error}>{list.error}</p>:!list.data?<p role="status">Memuat rekaman…</p>:<div ref={registerRef} className={styles.registerAnchor}><SistuPager page={list.data.page} total={list.data.total} position="top" label="Halaman kegiatan dan tindakan" onChange={changePage} />{list.data.items.length?<table className={`${styles.table} ${styles.qualityTable}`}><thead><tr><th scope="col">{insitu?"Kegiatan / tujuan":"Tindakan / jenis"}</th><th scope="col">{insitu?"Pemeriksaan kembali":"Tahap / bukti"}</th><th scope="col">{insitu?"Periode sumber":"PIC / jadwal"}</th><th scope="col">Status rekaman</th><th scope="col">Aksi</th></tr></thead><tbody>{list.data.items.map(w=>{const v=w.latest;return <tr key={w.id}><td><strong>{v.title}</strong><small>{/^MIG-ID-/i.test(w.code) ? "" : w.code + " · "}{insitu ? [v.insitu?.minutesNumber, ...v.orders.map(order => order.order), ...v.fields].filter(Boolean).join(" · ") : workKinds[w.kind]}</small></td><td data-label={insitu?"Kembali":"Tahap"}><span>{insitu?returnLabels[returnCoverage(v.equipment)]:workPhases[v.phase]}<small>{insitu?v.equipment.length+" baris alat · "+v.orders.length+" entri order":v.proofs.length+" bukti"}</small></span></td><td data-label={insitu?"Periode":"PIC / jadwal"}><span>{insitu?sistuDate(v.date,v.year):v.quality?.assignee||"PIC belum tercantum"}<small>{insitu?v.insitu?.returnText ? "Kembali (teks sumber): " + v.insitu.returnText : "Kembali belum tercatat":v.quality?.dueDate?sistuDate(v.quality.dueDate):v.quality?.scheduleText||"Jadwal belum tercatat"}</small></span></td><td data-label="Rekaman"><span className={styles.tag} data-state={v.state}>{stateLabels[v.state]}</span><small>{w.versionCount} versi</small></td><td><Link href={href({work:w.id,version:""})}>{inventoryOnly ? "Tinjau" : "Buka"}</Link></td></tr>;})}</tbody></table>:<p className={styles.empty}>{insitu?"Belum ada kegiatan sesuai filter.": inventoryOnly ? "Belum ada kelompok pemeriksaan identitas pada filter ini." : "Belum ada tindakan mutu sesuai filter."}</p>}<SistuPager page={list.data.page} total={list.data.total} label="Halaman kegiatan dan tindakan" onChange={changePage} /><footer><p className={styles.sourceNote}>Draf arsip perlu ditinjau PIC. Rekaman yang belum lengkap tidak otomatis menjadi kegiatan belum selesai atau alat terlambat kembali.</p></footer></div>}
 </WorkspaceRegister></>}
 {editing && !historical && <SistuWorkEditor key={(common?.id||"new")+":"+(v?.id||"")} lab={lab} insitu={insitu} inventoryReview={Boolean(originalInventory)} work={selected?common:undefined} version={selected?v:undefined} onClose={()=>setEditing(false)} onSaved={saved}/>}</>;
}
function InventoryReview({ version, lab }: { version: WorkVersion; lab: string }) {
 const rows = version.notes.trim().split(/\r?\n(?=(?:[^\n|]+![A-Z]+\d+:[A-Z]+\d+|tabel \d+ baris \d+) \| )/i).map(line => line.split(" | "));
 const structured = rows.length > 0 && rows.every(row => row.length === 4 && row[2].startsWith("serial: "));
 const sources = version.proofs.filter(proof => proof.purpose === "SOURCE");
 return <div className={styles.identityReview} data-inventory-review-version={version.id}>
   <div className={styles.sectionHead}><div><h3>Cocokkan baris dengan inventaris</h3><p className={styles.note}>Gunakan sumber dan label fisik sebelum memperbarui rekaman alat.</p></div>
   </div>
   {sources.length > 0 && <div className={styles.reviewSources}><span className={styles.note}>Bukti sumber pada versi ini</span><ul>{sources.map((source, index) => <li key={source.documentVersionId + ":" + index}><Link data-source-version={source.documentVersionId} href={"/sistu/documents?" + new URLSearchParams({ lab, document: source.target.parentId, version: source.documentVersionId })}>Buka {source.target.title} →</Link><small>{source.target.label}</small></li>)}</ul></div>}
   {structured ? <div className={styles.observationValues} tabIndex={0} role="region" aria-label="Baris inventaris dari sumber">
     <table className={styles.table}><thead><tr><th scope="col">Baris &amp; alat sumber</th><th scope="col">Nomor seri</th><th scope="col">Temuan pada sumber</th><th scope="col">Aksi</th></tr></thead>
       <tbody>{rows.map(([ref, name, serial, reason], index) => {
         const number = serial.slice("serial: ".length);
         return <tr key={ref + ":" + index}><td><strong>{name}</strong><small>{ref}</small></td><td data-label="Nomor seri"><span className={styles.preserve}>{number}</span></td><td data-label="Temuan">{reason}</td>
           <td><Link href={"/sistu/equipment?" + new URLSearchParams({ lab, q: !/^(kosong|[-–—])$/i.test(number) && !number.includes("\n") ? number : name })}>Cari alat →</Link></td></tr>;
       })}</tbody>
     </table>
   </div> : <p className={styles.preserve}>{version.notes}</p>}
 </div>;
}
function Facts({rows}:{rows:[string,string][]}){return <dl className={styles.facts}>{rows.map(([k,v])=><div key={k}><dt>{k}</dt><dd>{v||"Belum tercatat"}</dd></div>)}</dl>;}
function Verification({v}:{v:WorkVersion}){return <><h3>Verifikasi yang dicatat PIC</h3><Facts rows={[["Hasil verifikasi",v.verification],["Tanggal",sistuDate(v.verifiedOn)],["Pemeriksa",v.verifier]]}/></>;}
function Orders({v}:{v:WorkVersion}){return <>{v.orders.length?v.orders.map(o=><article className={styles.record} key={o.id}><strong>{o.order||"Nomor order belum tersedia"} · {o.registration}</strong><p>{o.customer} · {o.instrument} · {o.serial}</p><p className={styles.note}>{o.source} / {o.sourceId} · {o.status}</p><p className={styles.note}>Pengukuran sumber: {sistuDate(o.start)}–{sistuDate(o.finish)}. {o.insitu===true?"Insitu pada sumber.":o.insitu===false?"Sumber tidak menandai insitu.":"Lokasi belum diketahui pada sumber."}</p></article>):<p className={styles.empty}>Belum ada entri order yang ditautkan. Nomor pada nama berkas tidak otomatis menghubungkan SPARTA.</p>}</>;}

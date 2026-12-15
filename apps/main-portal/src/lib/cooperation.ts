export function cooperationSummaryUrl(slug: string, directorate: string, year: string) {
  const area = slug === "national-cooperation" ? "NATIONAL" : "INTERNATIONAL";
  const query = new URLSearchParams({ directorate, year });
  if (slug !== "international-representation") query.set("area", area);
  return "/api/cooperation/summary?" + query;
}

export type CooperationKind = "AGREEMENT" | "REPRESENTATION" | "ACTIVITY";
export type CooperationScope = "SNSU_MRB" | "SNSU_TK" | "SNSU";
export type CooperationData = {
 title: string; partner: string; area: string; number: string; partnerNumber: string;
 organization: string; committee: string; person: string; subjectId: string; pic: string;
 status: string; state: string; startsOn: string; endsOn: string; confirmedOn: string;
 termMonths: number; year: number; source: string; result: string; notes: string;
};
export type CooperationProof = { id: string; name: string; checksum: string; reference: string };
export type CooperationVersion = { id: string; sequence: number; parentId: string; data: CooperationData; reason: string; actor: string; recordedAt: string; proofs: CooperationProof[] };
export type CooperationRecord = { id: string; kind: CooperationKind; scope: CooperationScope; sourceKey: string; revision: number; current: CooperationVersion };
export type CooperationCount = { label: string; count: number };
export type CooperationSummary = {
 scope: string; year: number; years: number[]; representationYears: number[];
 agreements: CooperationCount[]; agreementStages: CooperationCount[];
 terms: { partner: string; start: string; end: string; derivedEnd: boolean; status: string; draft: boolean }[];
 partners: { name: string; status: string; scope: string; documented: boolean }[];
 representation: { people: number; memberships: CooperationCount[]; unknownCurrent: number; activeConfirmed: number };
 activities: CooperationCount[]; coverage: CooperationCount[]; drafts: number; unknownYear: number; sharedRecords: number; asOf: string;
};
export const cooperationKinds: Record<CooperationKind,string> = { AGREEMENT: "Perjanjian", REPRESENTATION: "Representasi", ACTIVITY: "Kegiatan" };
export const cooperationScopes: Record<CooperationScope,string> = { SNSU_MRB: "SNSU MRB", SNSU_TK: "SNSU TK", SNSU: "SNSU bersama · belum dipilah direktorat" };
export const cooperationStatuses: Record<CooperationKind, { value: string; label: string }[]> = {
 AGREEMENT: [{value:"MENTION",label:"Mitra disebut; dokumen belum tercatat"},{value:"PREPARATION",label:"Persiapan perjanjian"},{value:"SIGNED",label:"Dokumen ditandatangani"},{value:"ENDED",label:"Berakhir menurut catatan"}],
 REPRESENTATION: [{value:"UNKNOWN",label:"Keaktifan belum dikonfirmasi"},{value:"ACTIVE",label:"Aktif menurut bukti konfirmasi"},{value:"ENDED",label:"Berakhir menurut catatan"}],
 ACTIVITY: [{value:"PLANNED",label:"Direncanakan"},{value:"IN_PROGRESS",label:"Berjalan"},{value:"COMPLETED",label:"Selesai dengan bukti"},{value:"CANCELLED",label:"Dibatalkan"}],
};
export function cooperationStatus(kind: CooperationKind, value: string) { return cooperationStatuses[kind].find(s=>s.value===value)?.label ?? value; }
export const cooperationState = (value: string) => (({DRAFT:"Draf",RECORDED:"Dicatat",ARCHIVED:"Diarsipkan"} as Record<string,string>)[value] ?? value);
export function cooperationMatchesQuery(data: CooperationData, query: string) {
 return Object.values(data).join(" ").toLocaleLowerCase("id").includes(query.trim().toLocaleLowerCase("id"));
}
export function newCooperationData(kind: CooperationKind): CooperationData { return {title:"",partner:"",area:kind==="AGREEMENT"?"NATIONAL":"",number:"",partnerNumber:"",organization:"",committee:"",person:"",subjectId:"",pic:"",status:cooperationStatuses[kind][0].value,state:"DRAFT",startsOn:"",endsOn:"",confirmedOn:"",termMonths:0,year:0,source:"",result:"",notes:""}; }
export function cooperationPeople(records: CooperationRecord[],scope: string) {
 const people = new Map<string,{id:string;name:string}>();
 for(const record of records) if(record.kind==="REPRESENTATION"&&record.scope===scope&&record.current.data.subjectId) people.set(record.current.data.subjectId,{id:record.current.data.subjectId,name:record.current.data.person});
 return [...people.values()].sort((a,b)=>a.name.localeCompare(b.name,"id"));
}
export function cooperationTimeline(terms: CooperationSummary["terms"]) {
 const dates=terms.flatMap(t=>[t.start,t.end]).filter(Boolean).map(s=>new Date(s+"T00:00:00Z").getTime()).filter(Number.isFinite);
 if(!dates.length) return null;
 const first=new Date(Math.min(...dates)).getUTCFullYear(),last=new Date(Math.max(...dates)).getUTCFullYear();
 const start=Date.UTC(first,0,1),end=Date.UTC(last+1,0,1);
 return {first,last,start,end,position:(s:string)=>Math.max(0,Math.min(100,(Date.parse(s+"T00:00:00Z")-start)/(end-start)*100))};
}

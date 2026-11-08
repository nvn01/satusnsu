import type { EvidenceOption } from "./sistu-capabilities";
import type { SistuEvent } from "./sistu";

export const workKinds: Record<string,string>={INSITU:"Insitu",IMPROVEMENT:"Peningkatan",CORRECTION:"Perbaikan"};
export const inventoryReviewQuery = "MIG-ID-";
export const workPhases: Record<string,string>={UNCONFIRMED:"Belum dikonfirmasi",RECORDED:"Tercatat",IN_PROGRESS:"Ditangani",WAITING:"Menunggu verifikasi",VERIFIED:"Selesai terverifikasi",CANCELLED:"Dibatalkan"};
export const proofPurposes: Record<string,string>={SOURCE:"Sumber utama",MOVEMENT:"Alat keluar–kembali",MINUTES:"Berita acara",ACTION:"Bukti tindakan",VERIFICATION:"Bukti verifikasi"};
export const returnLabels: Record<string,string>={NO_ITEMS:"Baris alat belum tersedia",RECORDED:"Pemeriksaan kembali tercatat",PARTIAL:"Sebagian pemeriksaan kembali",UNKNOWN:"Pemeriksaan kembali belum tercatat"};
export type WorkEquipment={assetId:string;name:string;identity:string;quantity:string;outgoingCondition:string;outgoingInspector:string;returningCondition:string;returningInspector:string;source:string};
export type WorkOrder={id:string;order:string;registration:string;customer:string;instrument:string;serial:string;insitu:boolean|null;registered:string;start:string;finish:string;status:string;source:string;sourceId:string};
export type WorkProof={documentVersionId:string;purpose:string;section:string;target:EvidenceOption};
export type InsituContent={destination:string;purpose:string;departureText:string;returnDate:string;returnText:string;team:string;approval:string;minutesNumber:string};
export type QualityContent={problem:string;objective:string;plan:string;resources:string;assignee:string;dueDate:string;scheduleText:string;action:string;rootCause:string;effectiveness:string};
export type WorkVersion={id:string;sequence:number;recordedAt:string;title:string;fields:string[];state:string;phase:string;date:string;year:number;source:string;notes:string;verification:string;verifiedOn:string;verifier:string;insitu:InsituContent|null;quality:QualityContent|null;origin:EvidenceOption|null;equipment:WorkEquipment[];orders:WorkOrder[];proofs:WorkProof[]};
export type SistuWork={id:string;laboratoryId:string;kind:string;code:string;revision:number;versionCount:number;latest:WorkVersion};
export type WorkDetail={item:SistuWork;versions:WorkVersion[];history:SistuEvent[]};
export type WorkList={items:SistuWork[];total:number;pages:number;page:number;fields:string[];years:number[]};
export type WorkSummary={phases:{kind:string;phase:string;state:string;count:number}[];returnCoverage:{coverage:string;count:number}[]};
export function returnCoverage(rows:WorkEquipment[]){if(!rows.length)return "NO_ITEMS";if(rows.every(r=>r.returningCondition.trim()&&r.returningInspector.trim()))return "RECORDED";return rows.some(r=>r.returningCondition.trim()||r.returningInspector.trim())?"PARTIAL":"UNKNOWN";}
export function workOriginHref(origin:EvidenceOption,lab:string){if(origin.kind==="FEEDBACK")return "/services/feedback-followup?feedback="+encodeURIComponent(origin.parentId);const p=new URLSearchParams({lab});if(origin.kind==="ASSET"){p.set("asset",origin.id);return "/sistu/equipment?"+p;}if(origin.kind==="ENVIRONMENT"){p.set("series",origin.id);if(origin.year)p.set("year",String(origin.year));if(origin.month)p.set("month",String(origin.month));if(origin.room)p.set("room",origin.room);if(origin.parameter)p.set("parameter",origin.parameter);if(origin.state==="ARCHIVED")p.set("state","ARCHIVED");return "/sistu/environment?"+p;}p.set("view",origin.kind==="ASSURANCE"?"assurance":origin.kind==="SCOPE"?"scopes":"methods");p.set("record",origin.parentId);p.set("version",origin.id);return "/sistu/capabilities?"+p;}

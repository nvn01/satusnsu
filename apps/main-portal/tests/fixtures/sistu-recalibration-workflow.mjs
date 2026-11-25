import { createHash } from "node:crypto";
import { inventoryAssets, massaLab, originalPlans, panjangLab, groupPlanId, singlePlanId } from "./sistu-recalibration-links.mjs";
export { inventoryAssets, massaLab, panjangLab, groupPlanId, singlePlanId };
export const sourcePlans = structuredClone(originalPlans).map(plan => ({ ...plan, data: { ...plan.data, state: "REPORTED", costKind: "UNKNOWN", costRupiah: 100958000 } }));
export const workflowStages = ["PLANNING", "QUOTATION", "OUTBOUND_SHIPPING", "CALIBRATION", "CALIBRATION_COMPLETE", "CERTIFICATE_ISSUED", "RETURN_SHIPPING", "RECEIVED_LAB"];
export const workflowDateKeys = ["planning", "quotation", "outboundShipping", "calibration", "calibrationComplete", "certificateIssued", "returnShipping", "receivedLab"];
export const workflowLabels = ["Perencanaan", "Penawaran", "Pengiriman keluar", "Proses kalibrasi", "Kalibrasi selesai", "Sertifikat terbit", "Pengiriman kembali", "Diterima lab"];
export const quoteFile = Buffer.from("%PDF-1.4\nCI quotation immutable original\n%%EOF");
export const certificateFile = Buffer.from("%PDF-1.4\nCI certificate uploaded actual bytes\n%%EOF");
const hash = value => createHash("sha256").update(value).digest("hex");
export const quoteVersionId = "51000000-0000-4000-8000-000000000001";
export const existingCertificateVersionId = "51000000-0000-4000-8000-000000000003";
export const uploadedCertificateVersionId = "51000000-0000-4000-8000-000000000004";
const version = (id, label, content, fields = {}) => ({ id, sequence: 1, label, issuedAt: "2026-11-01", issuedYear: 0, sourceUrl: "", source: "Fixture bukti tersimpan", checksum: hash(content), fileName: label + ".pdf", hasFile: true, recordedAt: "2026-11-25T00:00:00Z", ...fields });
const document = (id, title, versions, fields = {}) => ({ item: { id, laboratoryId: massaLab.id, labName: massaLab.name, title, code: "", kind: "RECORD", state: "RECORDED", revision: 2, fields: [], notes: "", updatedAt: "2026-11-25T00:00:00Z", latest: versions[0], assetCount: 0, ...fields }, versions, assets: [], history: [], canEdit: true });
export function workflowDocuments() {
  return [
    document("41000000-0000-4000-8000-000000000001", "Penawaran NMI", [version("51000000-0000-4000-8000-000000000002", "Penawaran revisi baru", Buffer.from("%PDF-1.4\nnew quotation\n%%EOF"), { sequence: 2 }), version(quoteVersionId, "Penawaran asli", quoteFile)]),
    document("41000000-0000-4000-8000-000000000002", "Sertifikat fungsi pertama", [version(existingCertificateVersionId, "Sertifikat Rev A", Buffer.from("%PDF-1.4\nexisting certificate\n%%EOF"))]),
    document("41000000-0000-4000-8000-000000000003", "Katalog tanpa berkas", [version("51000000-0000-4000-8000-000000000005", "Metadata saja", Buffer.from(""), { hasFile: false, checksum: "", fileName: "" })]),
    document("41000000-0000-4000-8000-000000000004", "Bukti lab lain", [version("51000000-0000-4000-8000-000000000006", "Bukti asing", Buffer.from("%PDF-1.4\notherlab\n%%EOF"))], { laboratoryId: panjangLab.id }),
  ];
}
export function evidenceOption(doc, version) {
  return { id: version.id, kind: "DOCUMENT", title: doc.item.title, label: version.label, parentId: doc.item.id, source: version.source, state: doc.item.state, revision: doc.item.revision, checksum: version.checksum, sourceUrl: version.sourceUrl, hasFile: version.hasFile };
}

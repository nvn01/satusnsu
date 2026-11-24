export const massaLab = { id: "10000000-0000-4000-8000-000000000002", code: "SNSU-MASSA", name: "Laboratorium SNSU Massa", directorate: "SNSU_MRB", canEdit: true };
export const panjangLab = { ...massaLab, id: "10000000-0000-4000-8000-000000000003", code: "SNSU-PANJANG", name: "Laboratorium SNSU Panjang" };
const asset = (id, name, fields = {}) => ({ id, laboratoryId: massaLab.id, labName: massaLab.name, name, assetCode: "INV-" + id.slice(-3), manufacturer: "Pabrikan inventaris", model: "Model inventaris", serial: "SN-" + id.slice(-3), location: "Ruang 052", category: "Standar", range: "0–100", unit: "unit sumber", condition: "ACTIVE", state: "RECORDED", revision: 1, fields: ["Aliran"], source: "Fixture daftar peralatan · acuan inventaris", notes: "", updatedAt: "2026-11-24T00:00:00Z", latest: null, schedules: [], ...fields });
export const inventoryAssets = [
  asset("20000000-0000-4000-8000-000000000001", "Vacuum Gauge inventaris", { model: "VG-100", serial: "INV-SERIAL-001", location: "Ruang 051" }),
  asset("20000000-0000-4000-8000-000000000002", "Molbloc-L inventaris untuk beberapa fungsi pengukuran", { model: "Molbloc-L", serial: "INV-SERIAL-002", location: "Ruang 052 · Laboratorium Aliran" }),
  asset("20000000-0000-4000-8000-000000000003", "Standar diarsipkan", { state: "ARCHIVED" }),
  asset("20000000-0000-4000-8000-000000000004", "Standar Panjang", { laboratoryId: panjangLab.id, labName: panjangLab.name }),
];
const source = { workbook: "Fixture Kalender Rekal.xlsx", cell: "G23", range: "G23:J23", status: "Rencana", value: "1.234.567", formula: "=SUM(G23:H23)", note: "Catatan literal sumber dipertahankan" };
const plan = (id, name, fields = {}) => ({ id, versionId: id.replace(/^3/, "6"), laboratoryId: massaLab.id, labName: massaLab.name, kind: "RECALIBRATION_PLAN", sourceKey: "ci:recalibration:" + id, revision: 1, recordedAt: "2026-11-24T00:00:00Z", hash: "a".repeat(64), data: { name, assetId: "", year: 2026, at: "", period: "Periode literal sumber", dueAt: "", dueYear: 2026, manufacturer: "Pabrikan sumber", specification: "Spesifikasi literal sumber", provider: "NMI sumber", state: "PLANNED", costKind: "ESTIMATE", costRupiah: 1234567, currencyText: "Rupiah", foreignFeeText: "Fee literal sumber", source: "Fixture sumber jadwal; bukan data produksi", sourceChecksum: "b".repeat(64), sourceSheet: "Kalender Rekal", sourceRow: 23, notes: "Catatan literal rencana", recalibration: { month: 11, serial: "SOURCE-SERIAL-001", intervalYears: 5, source: { ...source } }, ...fields } });
export const singlePlanId = "30000000-0000-4000-8000-000000000001";
export const groupPlanId = "30000000-0000-4000-8000-000000000002";
export const futurePlanId = "30000000-0000-4000-8000-000000000003";
const members = Array.from({ length: 4 }, (_, index) => ({ name: "Molbloc-L / fungsi sumber " + (index + 1), specification: ["100 sccm", "1 slm", "10 slm", "100 slm"][index], manufacturer: "Pabrikan sumber", serial: "SOURCE-MEMBER-" + (index + 1), intervalYears: 5, provider: "NMI sumber" }));
export const originalPlans = [
  plan(singlePlanId, "Vacuum Gauge · nama pada sumber"),
  plan(groupPlanId, "Molbloc-L gabungan", { recalibration: { month: 11, members, source: { ...source } } }),
  plan(futurePlanId, "Molbloc-L gabungan · rencana 2027", { year: 2027, dueYear: 2027, recalibration: { month: 11, members: [{ ...members[0], assetId: inventoryAssets[1].id }], source: { ...source } } }),
];

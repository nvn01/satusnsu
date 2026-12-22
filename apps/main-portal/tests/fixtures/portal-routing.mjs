import { inventoryAssets, massaLab, originalPlans as sourcePlans, singlePlanId } from "./sistu-recalibration-links.mjs";
export { inventoryAssets, massaLab, singlePlanId };
export const originalPlans = sourcePlans.map(plan => plan.id === singlePlanId ? { ...plan, data: { ...plan.data, assetId: inventoryAssets[0].id } } : plan);

export const kimia = {
  id: "10000000-0000-4000-8000-000000000005",
  code: "SNSU-KIMIA",
  name: "Laboratorium SNSU Kimia",
  directorate: "SNSU_TK",
  canEdit: true,
  canReview: true,
};
const roles = {
  mrb: { profile: "mrb", role: "snsu_mrb_director", label: "Direktur MRB" },
  tk: { profile: "tk", role: "snsu_tk_director", label: "Direktur TK" },
  deputy: { profile: "deputy", role: "snsu_deputy", label: "Deputi SNSU" },
  lab: { profile: "lab", role: "lab_staff", label: "PIC laboratorium" },
  kimia: { profile: "lab", role: "lab_staff", label: "PIC Kimia" },
  service: { profile: "service", role: "service_followup_mrb", label: "Tim Layanan MRB" },
  cooperation: { profile: "cooperation", role: "cooperation_snsu", label: "Tim Kerja Sama" },
  cooperationMrb: { profile: "cooperation", role: "cooperation_mrb", label: "Tim Kerja Sama MRB" },
  admin: { profile: "admin", role: "admin_data_manager", label: "Admin Data" },
  akip: { profile: "akip", role: "akip_operator", label: "Tim AKIP" },
  up: { profile: "up", role: "up_pic", label: "PIC UP" },
};
export const sessionCookie = "satusnsu_main_session";
export const contextCookie = "satusnsu_role_context";
export function accountFor(owner, selectedRole) {
  if (!Object.hasOwn(roles, owner)) return null;
  const alternates = { lab: [roles.service], mrb: [roles.cooperationMrb], admin: [roles.akip, roles.up] };
  const granted = [roles[owner], ...(alternates[owner] ?? [])];
  const selected = granted.find(item => item.role === selectedRole) || granted[0];
  return {
    ...selected, username: "ci-routing-" + owner, displayName: "Fixture " + selected.label, jobTitle: selected.label,
    laboratories: selected.profile === "up" || owner === "kimia" ? [kimia] : selected.profile === "lab" ? [massaLab] : [],
    roles: granted, sessionExpiresAt: "2099-12-31T00:00:00Z",
  };
}

const cutoff = "2026-11-24T00:00:00Z";
const certificateYear = { year: 2026, total: 7, mrb: 4, tk: 3, massa: 4, external: 5, internal: 2, interlab: 0 };
const executive = {
  certificates: 7, requests: 9, customers: 5, queue: 2, cutoff,
  annual: [certificateYear], monthly: [{ ...certificateYear, year: 11 }],
  directorates: [{ code: "SNSU_TK", certificates: 3, customers: 2, amount: 300000, missingAmount: 0, requests: 4 }],
  fields: [{ label: "Kimia", count: 3 }], kinds: [{ label: "Kalibrasi", count: 7 }],
};
const sparta = {
  total: 4, monthly: [0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 4], divisions: [{ name: "massa", count: 4 }],
  distinctCustomers: 2, distinctInstruments: 1, topCustomers: [], topInstruments: [], statuses: [], durationBuckets: [],
  medianDays: 0, targetKnown: 0, onTime: 0, late: 0, targetByDivision: [], surveyFilled: 0, sourceAsOf: cutoff,
};
const unit = { records: 0, assets: 0 };
const overview = {
  laboratoryId: massaLab.id, asOf: cutoff, dueWithinDays: 90,
  assets: { active: 2, draft: 0, recorded: 2, withoutCalibration: 2 },
  schedules: { total: 0, uniqueAssets: 0, overdue: unit, due90: unit, later: unit, yearOnly: unit, unknown: unit },
  calibrationTypes: { total: 0, uniqueAssets: 0, grain: "Fixture", internal: unit, external: unit, unknown: unit },
  plans: { total: 3, grouped: 2, single: 1, completed: 0, awaitingCompletion: 0,
    stages: [{ stage: "UNKNOWN", count: 3 }], totalSourceMembers: 6, linkedSourceMembers: 1,
    unresolvedSourceMembers: 5, unresolvedPlans: 2, distinctLinkedAssets: 1 },
  items: [], itemsTruncated: false, notes: [],
};
const akipAccess = { canRead: true, canEdit: true, canReview: true, canPublish: false, aggregateOnly: false, scopes: ["SNSU"] };
const executiveAkipAccess = { ...akipAccess, canEdit: false, canReview: false, aggregateOnly: true, scopes: ["MRB"] };
const akipKinds = [{ code: "RO_ACTIVITY", label: "Kegiatan RO" }, { code: "RO_FINANCE", label: "Keuangan RO" }];
const akipSummary = {
  access: akipAccess, year: 2026, period: "", scope: "SNSU", indicators: [], counts: { records: 0, published: 0, reviewRequired: 0, imports: 0 },
  coverage: [], notices: [], sourceReferences: [],
};
const id = (prefix, index) => prefix + "-0000-4000-8000-" + String(index).padStart(12, "0");
const akipRecords = Array.from({ length: 51 }, (_, index) => {
  const serial = index + 1, title = "Kegiatan foo " + serial;
  return { id: id("61000000", serial), kind: "RO_ACTIVITY", scope: "SNSU", year: 2026, period: "", sourceKey: "ro:" + serial,
    revision: 1, versionId: id("62000000", serial), title, state: "DRAFT", updatedAt: cutoff, source: "Sumber kegiatan RO CI",
    data: { title, roCode: "RO-CI", componentCode: "", status: "REPORTED", evidence: [] } };
});
export const akipRecord = akipRecords[50];
const adminPermissions = { maintenance: false, publish: false, rollback: false };
const adminJobs = Array.from({ length: 11 }, (_, index) => ({
  id: id("51000000", index + 1), fileName: `backup-fixture-${index + 1}.sql`, fileSize: 4160, checksum: "f".repeat(64),
  status: "inspected", stage: "inspection_complete", createdAt: cutoff, updatedAt: cutoff, finishedAt: cutoff, attempt: 1,
  progressCompleted: 1, progressTotal: null, progressUnit: "", report: {
    format: "sql", classification: "legacy", tables: 1, dataTables: 1, insertStatements: 2, schemaOnly: false,
    warnings: [], findings: [{ name: "tabel_sumber_fixture", hasData: true, insertStatements: 2 }],
  },
}));
export const adminJob = adminJobs[10];
const coop = Array.from({ length: 12 }, (_, index) => {
  const serial = index + 1;
  const data = { title: "Kegiatan fixture " + serial, partner: "Mitra uji", area: "", number: "", partnerNumber: "",
    organization: "", committee: "", person: "", subjectId: "", pic: "", status: "PLANNED", state: "RECORDED",
    startsOn: "", endsOn: "", confirmedOn: "", termMonths: 0, year: 2026, source: "Referensi kerja sama CI", result: "", notes: "" };
  return { id: id("81000000", serial), kind: "ACTIVITY", scope: "SNSU_MRB", sourceKey: "coop:" + serial, revision: 1,
    current: { id: id("82000000", serial), sequence: 1, parentId: "", data, reason: "Fixture", actor: "CI", recordedAt: cutoff, proofs: [] } };
});
const up = Array.from({ length: 52 }, (_, index) => {
  const serial = index + 1;
  return { id: id("91000000", serial), laboratoryId: kimia.id, laboratory: kimia.name, sourceKey: "up:" + serial, revision: 1,
    versionId: id("92000000", serial), reviewedVersionId: "", state: "DRAFT", conflicts: 0, included: false, updatedAt: cutoff,
    data: { sourceYear: 2025, orderNumber: "FIXTURE-" + serial, scheme: "Skema fixture " + serial, customer: "Pelanggan CI",
      customerKind: "EXTERNAL", registeredAt: "", certificateNumber: "", authorizedAt: "", billedRupiah: null,
      paidAt: "", sourceReference: "Referensi UP CI", sourceUrl: "", notes: "", withdrawn: false } };
});
export const cooperationRecord = coop[10];
export const upRecord = up[50];
export const environmentSeries = {
  id: id("71000000", 1), laboratoryId: massaLab.id, room: "Ruang pengamatan fixture", parameter: "TEMPERATURE",
  unit: "°C", sensor: "Sensor fixture tersedia", assetId: "", year: 2026, month: 11, timePrecision: "ORDER",
  lower: null, upper: null, criteria: "", source: "Referensi seri CI", documentId: "", state: "RECORDED", revision: 1,
  notes: "", count: 1, valid: 1, outside: 0, minimum: 22, maximum: 22, mean: 22, updatedAt: cutoff,
};
export const missingEnvironmentID = id("71000000", 2);
export const feedback = {
  key: "a".repeat(64), lab: massaLab.name, field: "massa", directorate: "SNSU_MRB", year: "2026", date: "2026-11-24",
  registration: "REG-FIXTURE", order: "ORDER-FIXTURE", comment: "Masukan fixture untuk Lab Massa", status: "UNTRACKED",
  revision: 0, sources: [], latest: null,
};

export function respondToFixture({ path, query, account }, send) {
  if (path === "/api/cooperation/summary" && account.profile === "mrb") return send({
    asOf: "2026-11-01", sharedRecords: 0, drafts: 0, partners: [], activities: [], terms: [],
    representationYears: [2026], representation: { memberships: [] },
  });
  if (path === "/api/analytics/recalibration-calendar" && account.profile === "mrb") return send({ labs: [massaLab], items: [] });
  if (path === "/api/cmc/insights" && account.profile === "mrb") {
    const laboratories = ["Akustik dan Vibrasi", "Biologi", "Massa", "Panjang", "Radiasi Pengion"]
      .map((name, i) => ({ id: "lab-" + i, name, field: name.toLowerCase(), directorate: "SNSU_MRB" }));
    const stock = [[17, 4, 22, 5, 1], [19, null, 28, 7, 0]].flatMap((values, index) => values.map((value, i) =>
      ({ laboratoryId: laboratories[i].id, year: 2025 + index, value })));
    const records = ["PUBLISHED", "PUBLISHED", "UNDER_REVIEW", "RMO_SUBMITTED", "RMO_SUBMITTED", "RMO_SUBMITTED", "TCQS_SUBMITTED"]
      .map((status, i) => ({ id: "record-" + i, submissionYear: 2026, laboratoryId: laboratories[2].id, events: [{ setsCurrent: true, status }] }));
    return send({ laboratories, years: [2025, 2026], stock, records, inventory: [{ identifier: "TEST" }], inventoryAsOf: "2026-10-21" });
  }
  if (path === "/api/analytics/executive") return send(executive);
  if (path === "/api/certificates/history") return send({ years: [certificateYear] });
  if (path === "/api/sparta/insights") return send(sparta);
  if (path === "/api/analytics/mrb-performance") return send({ charts: [
    ["personnel", "Jumlah personel per tim", "column"], ["gender", "Gender per tim", "grouped-column"],
    ["education", "Kualifikasi pendidikan", "pie"], ["positions", "Jabatan fungsional", "column"],
  ].map(([id, title, type]) => ({
    id, title, type, unit: "orang", note: "",
    categories: id === "education" ? ["S1", "S2", "S3"] : id === "positions" ? ["Metrolog Utama", "Metrolog Madya", "Metrolog Muda"] : ["Massa", "Panjang", "Biologi"],
    series: id === "gender" ? [{label:"Laki-laki",color:"056992",values:[2,4,3]}, {label:"Perempuan",color:"dc5b41",values:[2,3,1]}] : [{label:"Jumlah",color:"056992",values:[4,7,4]}],
  })), unavailable: [], checks: { personnelDetail: 0, educationManualSummary: 0, functionalDetail: 0 }, source: { label: "Fixture", sourceRows: 0, sheets: 0, cutoff } });
  if (path === "/api/table-view") return send({ chart: { title: "Fixture CI", type: "bar", group: query.get("group"), points: [] }, period: { label: "Tahun sumber 2026", basis: "Tahun sumber", years: ["2026"] }, total: 0, records: [], metrics: [] });
  if (path === "/api/feedback-followup") {
    const field = query.get("field");
    if (field && !["massa", "panjang"].includes(field)) return send({ error: "Laboratorium tidak valid" }, 400);
    if (account.profile === "lab" && field && field !== "massa") return send({ error: "Laboratorium di luar akses akun" }, 403);
    const items = field === "panjang" ? [] : [feedback];
    return send({ items, total: items.length, cohortTotal: items.length, page: 1, pages: 1,
      statuses: [{ code: "UNTRACKED", label: "Belum ada catatan tindak lanjut", count: items.length }],
      laboratories: [{ id: massaLab.id, field: "massa", name: massaLab.name, count: 1, tracked: 0 }],
      years: ["2026"], canEdit: account.profile === "service", operators: [], source: "Fixture", scope: "mrb", sourceNote: "" });
  }
  if (path.startsWith("/api/admin-data/") && account.profile !== "admin") return send({ error: "Akses Admin Data diperlukan" }, 403);
  if (path === "/api/admin-data/overview") return send({ checks: [], issues: [], recentJobs: [], activeSource: null, mode: "fixture", telemetry: { complete: true, dropped: 0, requests: 0, errors: 0, series: [] } });
  if (path === "/api/admin-data/system") return send({ checks: [], capabilities: [], limits: { revision: 1, maxUploadBytes: 1048576, retentionDays: 30, storageQuotaBytes: 10485760, maxFiles: 20 }, version: "fixture", mode: "fixture", serverUploadCeiling: 1048576, storageUsage: null, permissions: adminPermissions, host: null });
  if (path === "/api/admin-data/imports") {
    const page = Number(query.get("page")) || 1, pageSize = Number(query.get("pageSize")) || 10;
    return send({ items: adminJobs.slice((page - 1) * pageSize, page * pageSize), page, pageSize, total: adminJobs.length });
  }
  if (path.startsWith("/api/admin-data/imports/")) {
    const job = adminJobs.find(item => item.id === path.split("/").at(-1));
    return job ? send({ job, events: [], candidate: null }) : send({ error: "Pekerjaan tidak ditemukan" }, 404);
  }
  if (["/api/admin-data/publications", "/api/admin-data/source-actions", "/api/admin-data/events", "/api/admin-data/issues"].includes(path)) {
    return send({ items: [], total: 0, page: Number(query.get("page")) || 1, pageSize: Number(query.get("pageSize")) || 20, revision: 1, permissions: adminPermissions });
  }
  if (path === "/api/akip/access") return send({ access: account.profile === "akip" ? akipAccess : executiveAkipAccess, years: [2026], kinds: akipKinds, templates: [] });
  if (path === "/api/akip/summary") return send(account.profile === "akip" ? akipSummary : { ...akipSummary, access: executiveAkipAccess, scope: "MRB" });
  if (path === "/api/akip/workbench") return send({ counts: {}, rows: [] });
  if (path.startsWith("/api/akip/records") && account.profile !== "akip") return send({ error: "Rincian operasional AKIP memerlukan hak pengelola" }, 403);
  if (path === "/api/akip/records") {
    const page = Number(query.get("page")) || 1, pageSize = 50;
    const records = akipRecords.filter(row => (!query.get("state") || row.state === query.get("state"))
      && (!query.get("kind") || row.kind === query.get("kind")) && (!query.get("q") || row.title.toLowerCase().includes(query.get("q").toLowerCase())));
    return send({ access: akipAccess, rows: records.slice((page - 1) * pageSize, page * pageSize), total: records.length, page, pageSize, kinds: akipKinds });
  }
  if (path.startsWith("/api/akip/records/")) {
    const record = akipRecords.find(item => item.id === path.split("/").at(-1));
    if (!record) return send({ error: "Rekaman tidak ditemukan" }, 404);
    const version = { id: record.versionId, sequence: 1, data: record.data, source: record.source, recordedAt: cutoff, reviewState: "DRAFT", published: false };
    return send({ access: akipAccess, record, versions: [version], history: [] });
  }
  if (path.startsWith("/api/cooperation/records") && account.profile !== "cooperation") return send({ error: "Rincian kerja sama dikelola tim yang berwenang" }, 403);
  if (path === "/api/cooperation/records") return send({ items: coop, scope: account.role === "cooperation_mrb" ? "SNSU_MRB" : "", editable: true, total: coop.length });
  if (path.startsWith("/api/cooperation/records/")) {
    const record = coop.find(item => item.id === path.split("/").at(-1));
    return record ? send({ record, history: [record.current] }) : send({ error: "Rekaman tidak tersedia pada cakupan ini" }, 404);
  }
  if (path.startsWith("/api/manual-up/") && !["up", "akip"].includes(account.profile)) return send({ error: "Akses UP diperlukan" }, 403);
  if (path === "/api/manual-up/access") return send({ laboratories: [kimia], years: [2025, 2026], notices: [] });
  if (path === "/api/manual-up/records") {
    if (query.has("lab") && query.get("lab") !== kimia.id) return send({ error: "Laboratorium di luar akses akun" }, 403);
    const page = Number(query.get("page")) || 1, pageSize = 50;
    const rows = up.filter(item => (!query.get("state") || item.state === query.get("state"))
      && (!query.get("year") || query.get("year") === "0" || String(item.data.sourceYear) === query.get("year"))
      && (!query.get("search") || item.data.scheme.toLowerCase().includes(query.get("search").toLowerCase())));
    return send({ rows: rows.slice((page - 1) * pageSize, page * pageSize), page, pageSize, total: rows.length });
  }
  if (path.startsWith("/api/manual-up/records/")) {
    const record = up.find(item => item.id === path.split("/").at(-1));
    return record ? send({ record, laboratory: kimia, versions: [], canReview: false, conflicts: [], notices: [] }) : send({ error: "Rekaman tidak ditemukan pada akses akun" }, 404);
  }
  if (path === "/api/manual-up/summary") return send({ reviewedRecords: 0, registeredRecords: 0, certificates: 0, unknownRegistrationDates: 0, unknownApprovalDates: 0, quarters: [], notices: [] });
  if (path === "/api/sistu/workspaces") return send({ laboratories: account.laboratories });
  if (path === "/api/sistu/workbench") return send({ review: [], reviewTotal: 0, recent: [] });
  if (path === "/api/sistu/works") return send({ items: [], total: 0, page: 1, pages: 1, fields: [], years: [] });
  if (path === "/api/sistu/recalibration/overview") return send(overview);
  if (path === "/api/sistu/environment") return send({ items: query.get("subscope") === "gaya-torsi" ? [] : [environmentSeries] });
  if (path.startsWith("/api/sistu/environment/")) {
    if (query.get("lab") !== massaLab.id) return send({ error: "Seri tidak ditemukan dalam akses akun" }, 404);
    if (path.endsWith("/" + environmentSeries.id)) return send({ item: environmentSeries, points: [{ sequence: 1, at: "", label: "Pengamatan fixture", value: 22, derived: false, cell: "B2" }], history: [] });
    return send({ error: "Seri tidak ditemukan dalam akses akun" }, 404);
  }
  if (path === "/api/sistu") return send({ laboratories: account.laboratories, assets: inventoryAssets.filter(item => account.laboratories.some(lab => lab.id === item.laboratoryId)), documents: [] });
  if (path === "/api/sistu/capabilities") return send({ items: [], fields: [], years: [], total: 0, page: 1, pages: 1 });
  if (path === "/api/sistu/summary" && query.get("projection") === "options") return send({ laboratories: account.laboratories, subscopes: {
    options: query.get("lab") === kimia.id ? [{ laboratoryId: kimia.id, code: "test-gas", name: "Gas uji", measurements: [] }] : [],
  } });
  if (path === "/api/sistu/subscopes") return send({ options: [], selected: { subscope: "", measurement: "" }, rows: [], coverage: [], monthly: [], notes: [] });
  if (path === "/api/sistu/maintenance") return send({ items: originalPlans.filter(plan => plan.kind === query.get("kind")), assets: inventoryAssets, notes: [] });
  if (path.startsWith("/api/sistu/maintenance/")) {
    const item = originalPlans.find(plan => plan.id === path.split("/").at(-1));
    return item ? send({ item, history: [{ revision: item.revision, data: item.data, recordedAt: cutoff, reason: "Impor fixture" }] }) : send({ error: "Rencana tidak tersedia" }, 404);
  }
  if (path.startsWith("/api/sistu/assets/")) {
    const item = inventoryAssets.find(asset => asset.id === path.split("/").at(-1));
    return item ? send({ item, calibrations: [], documents: [], history: [], canEdit: true, relatedPlans: [] }) : send({ error: "Alat tidak tersedia" }, 404);
  }
  if (path === "/api/sistu/evidence/options") return send({ items: [], more: false });
  return false;
}

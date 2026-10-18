import { analysisDetailPath, analysisYears, type AnalysisOption, type AnalysisPage } from "./analysis-pages.ts";

export type Insight = {
  key: string;
  title: string;
  pageLabel: string;
  section: string;
  description: string;
  page: AnalysisPage;
  chart: AnalysisOption;
  terms: Map<string, number>;
};
export type InsightMatch = { insight: Insight; href: string; score: number; context: string[] };
export type SearchLab = { field: string; label: string };

// Search describes existing insights; it never creates a new metric or infers
// a value. In particular, billing, PNBP, queue age and late tools stay distinct.
const vocabulary = [
  ["pegawai", "karyawan", "personel", "personil", "staff", "staf", "employee", "employees", "personnel", "sdm", "hr"],
  ["gender", "kelamin", "pria", "wanita", "perempuan", "lelaki", "laki"],
  ["pendidikan", "education", "ijazah", "lulusan", "gelar", "sarjana"],
  ["jabatan", "position", "positions", "pangkat", "fungsional", "metrolog"],
  ["pelatihan", "training", "kompetensi", "diklat", "kursus"],
  ["laboratorium", "laboratory", "laboratories", "lab", "bidang"],
  ["sertifikat", "certificate", "certificates", "sertipikat"],
  ["antrean", "antrian", "queue", "backlog", "menunggu", "nunggu", "tertunda", "pending"],
  ["terlambat", "telat", "keterlambatan", "delay", "delayed", "late", "overdue"],
  ["durasi", "duration", "lama", "lamanya", "turnaround", "tat"],
  ["mundur", "dimundurkan", "pengunduran", "postponed", "penundaan", "undur", "diundur"],
  ["target", "tenggat", "deadline", "tenggatnya"],
  ["perubahan", "berubah", "diubah", "change", "pergeseran", "reschedule"],
  ["alasan", "alasannya", "kendala", "penyebab", "reason", "cause"],
  ["penolakan", "ditolak", "rejection", "rejected"],
  ["pembatalan", "dibatalkan", "batal", "cancellation", "cancelled", "canceled"],
  ["revisi", "revision", "revisions", "koreksi", "ralat", "direvisi", "diperbaiki", "kesalahan", "accuracy"],
  ["permohonan", "permintaan", "pendaftaran", "request", "requests", "order", "pesanan"],
  ["pelanggan", "customer", "customers", "klien", "client", "pemilik"],
  ["tagihan", "billing", "invoice", "pendapatan", "revenue", "pemasukan", "uang", "rupiah"],
  ["terbesar", "terbanyak", "tertinggi", "top", "besar", "banyak", "ranking", "peringkat"],
  ["anggaran", "budget", "pagu", "serapan", "penyerapan", "belanja"],
  ["pnbp", "penerimaan"],
  ["iku", "kpi", "indikator", "kinerja", "capaian", "achievement"],
  ["ilmiah", "paper", "papers", "publikasi", "jurnal", "penelitian", "karya"],
  ["pengembangan", "development", "inovasi", "kemampuan"],
  ["perbandingan", "comparison", "banding", "ilc", "komparasi"],
  ["profisiensi", "proficiency", "up"],
  ["panduan", "guideline", "guidelines", "pedoman"],
  ["pemeliharaan", "maintenance", "perawatan", "kerusakan", "rusak"],
  ["rekalibrasi", "recalibration", "kalibrasiulang"],
  ["survei", "survey", "surveys", "kepuasan", "satisfaction", "feedback", "masukan", "keluhan", "komplain", "saran"],
  ["provinsi", "province", "wilayah", "daerah", "lokasi", "domisili", "alamat"],
  ["instansi", "pemerintah", "government", "kementerian", "ptn"],
  ["bulanan", "bulan", "monthly", "month", "tren", "trend"],
  ["tahunan", "tahun", "annual", "year", "riwayat", "history"],
  ["jumlah", "banyaknya", "count", "total"],
];
const synonyms = new Map(vocabulary.flatMap(([canonical, ...words]) => [canonical, ...words].map(word => [word, canonical] as const)));
const synonymVariants = new Map(vocabulary.map(words => [words[0], words]));
const stopwords = new Set("saya aku gw gue kami kita mau ingin pengen tahu tau liat lihat melihat cari carikan mencari tolong dong tentang data insight insights chart charts diagram grafik yang yg dan atau dengan untuk dari pada di ke itu ini nya apakah bagaimana kenapa mana apa siapa berapa berapakah the a an of for to how what which want know show me us please can you is are do does we have many much about per menurut ada sudah masih belum bisa sampai setiap tiap semua paling selama sejak antara terhadap secara pakai pakainya dalam terkait berdasarkan".split(" "));
export function normalizeInsightQuery(value: string) {
  return value.normalize("NFKD").replace(/[\u0300-\u036f]/g, "").toLowerCase().replace(/[^a-z0-9]+/g, " ").trim();
}
function lexicalTokens(value: string) {
  return [...new Set(normalizeInsightQuery(value).split(/\s+/).filter(word => word && !stopwords.has(word)))];
}
function tokens(value: string) {
  // Deduplicate concepts, but match the spelling the user is typing. A complete
  // synonym ("top", "karya") can also begin a different word ("topik", "karyawan").
  return [...new Map(lexicalTokens(value).map(word => [synonyms.get(word) ?? word, word])).values()];
}

function meaning(chart: AnalysisOption): [string, string] {
  const s = chart.source, metric = String(s.metric ?? ""), view = s.view;
  if (view === "services" && metric === "request-outcomes") return ["Status sumber, penolakan, pembatalan dan alasan asli tiap pendaftaran kalibrasi.", "penolakan pembatalan ditolak dibatalkan rejection cancellation alasan kalibrasi"];
  if (view === "delays") return ["Alat yang melewati target terakhir; jumlah dan lama keterlambatan.", "alat telat terlambat lewat tenggat overdue keterlambatan"];
  if (view === "deadlines" && chart.group === "Pelaksana individu") return ["Jumlah kejadian target dimundurkan pada pekerjaan terkait setiap pelaksana individu; event bersama tetap unik.", "pelaksana individu orang frekuensi berapa kali kejadian pengunduran target mundur"];
  if (view === "deadlines" && chart.group === "Indikasi tahap saat pengunduran") return ["Indikasi tahap pada tanggal target dimundurkan, dengan kasus tanggal yang belum pasti tetap terlihat.", "tahap verifikasi persetujuan pengesahan penyelia kepala lab direktur belum acc pengunduran target"];
  if (view === "deadlines" && chart.preview === "postponement-register") return ["Alasan pengunduran, pelaksana terkait alat, dan tanggal pengukuran untuk peninjauan.", "target mundur diundur alasan pelaksana petugas peninjauan pengukuran kenapa"];
  if (view === "deadlines") return s.direction === "postponed"
    ? ["Kejadian target selesai dimundurkan, menurut lab atau alasan yang dicatat.", "target mundur diundur jadwal molor alasan pengunduran"]
    : ["Riwayat perubahan target selesai: dimundurkan maupun dimajukan.", "perubahan target tenggat jadwal ganti reschedule"];
  if (view === "validated" || view === "activities") {
    if (s.kind === "revisi") return ["Catatan revisi sertifikat. Jumlah revisi belum sama dengan tingkat kesalahan.", "revisi ralat koreksi sertifikat kesalahan accuracy"];
    if (s.kind === "pelaksana") return ["Catatan kegiatan pelaksanaan layanan dan petugas pelaksana.", "pelaksana petugas pengerjaan teknisi"];
    if (s.kind === "penyelia") return ["Catatan penyeliaan layanan dan petugas penyelia.", "penyelia supervisor pemeriksaan"];
    return ["Aktivitas pencatatan tagihan pada layanan.", "aktivitas billing catatan tagihan"];
  }
  const mrbMeaning: Record<string, [string, string]> = {
    personnel: ["Jumlah pegawai menurut tim kerja.", "pegawai karyawan personel sumber daya manusia tim"],
    gender: ["Komposisi laki-laki dan perempuan pada setiap tim.", "pegawai gender kelamin laki perempuan"],
    education: ["Pendidikan pegawai: di bawah S1, S1, S2, dan S3.", "pegawai pendidikan lulusan sarjana s1 s2 s3"],
    positions: ["Jumlah pegawai menurut jabatan fungsional; nama mengikuti kelengkapan sumber.", "pegawai jabatan fungsional metrolog ahli madya muda pertama"],
    training: ["Program pengembangan kompetensi sumber daya manusia.", "pegawai pelatihan kompetensi training diklat"],
    iku: ["Perbandingan target dan realisasi indikator kinerja.", "iku kpi target realisasi kinerja pencapaian sasaran renstra"],
    pnbp: ["Target dan capaian PNBP yang dilaporkan MRB.", "pnbp penerimaan pendapatan target realisasi keuangan"],
    "pnbp-monthly": ["Perkembangan PNBP MRB menurut bulan.", "pnbp penerimaan pendapatan bulanan tren keuangan"],
    budget: ["Pagu dan penggunaan anggaran yang bersumber dari PNBP.", "anggaran budget pagu serapan penggunaan realisasi belanja"],
    development: ["Topik pengembangan kemampuan laboratorium beserta statusnya.", "pengembangan kemampuan inovasi layanan baru development"],
    papers: ["Karya ilmiah, publikasi, presentasi, dan status pengerjaannya.", "ilmiah paper publikasi jurnal penulis penelitian"],
    ilc: ["Partisipasi dan status kegiatan perbandingan antar-laboratorium.", "perbandingan key comparison supplementary pilot study ilc"],
    guidelines: ["Jumlah panduan SNSU yang diterbitkan menurut lab.", "panduan guideline pedoman terbit"],
    sni: ["Catatan dukungan perumusan Standar Nasional Indonesia.", "sni standar nasional perumusan dukungan"],
    recalibration: ["Tahap pelaksanaan rekalibrasi peralatan standar.", "rekalibrasi kalibrasi ulang standar alat"],
    maintenance: ["Status pemeliharaan sarana dan prasarana.", "pemeliharaan perawatan kerusakan alat sarana prasarana"],
    "maintenance-estimates": ["Estimasi kebutuhan biaya pemeliharaan.", "pemeliharaan biaya perawatan kerusakan"],
    "cmc-count": ["Jumlah kemampuan kalibrasi dan pengukuran yang dilaporkan.", "cmc calibration measurement capabilities kemampuan kalibrasi pengukuran"],
    "cmc-profile": ["Perbandingan kemampuan kalibrasi dan pengukuran antar-lab dan tahun.", "cmc calibration measurement capabilities kemampuan kalibrasi pengukuran tahunan"],
    certificates: ["Jumlah sertifikat dalam rekap pelaporan MRB.", "sertifikat jumlah tahunan pelaporan"],
  };
  if (view === "mrb" && mrbMeaning[metric]) return mrbMeaning[metric];
  if (metric === "queue") return ["Permohonan yang masih diproses dan umur antreannya pada snapshot sumber.", "antrean belum selesai masih diproses menunggu order numpuk umur"];
  if (chart.id === "sparta-duration") return ["Lama proses dari pendaftaran sampai sertifikat disahkan.", "durasi berapa lama proses kalibrasi selesai hari pengerjaan"];
  if (chart.id === "sparta-target") return ["Pengesahan sertifikat dibandingkan dengan tanggal target pada ekspor.", "ketepatan waktu tepat waktu target selesai sertifikat"];
  if (view === "survey" && metric === "scores") return ["Rata-rata dan sebaran skor 1–4 tiap pertanyaan, dalam satu pola isian survei.", "survei kepuasan pelanggan nilai skor score pertanyaan penilaian rata rata rendah 1 4"];
  if (view === "survey") return ["Isian survei, penilaian, dan masukan pelanggan sesuai bentuk sumbernya.", "survei kepuasan pelanggan keluhan komplain saran feedback"];
  if (metric === "up" || s.kind === "uji_profisiensi") return ["Pendaftaran dan bahan uji pada layanan uji profisiensi.", "uji profisiensi proficiency testing bahan uji peserta"];
  if (metric === "materials") return ["Produk dan nilai pesanan bahan acuan yang tercatat.", "bahan acuan crm certified reference material kimia produk"];
  if (metric === "locations" || /province/.test(chart.id)) return ["Sebaran lokasi pelanggan berdasarkan permohonan layanan.", "pelanggan provinsi wilayah daerah alamat lokasi peta"];
  if (view === "recap") {
    const descriptions: Record<string, string> = {
      frequency: "Frekuensi layanan pelanggan berdasarkan jumlah sertifikat.",
      contribution: "Kontribusi pelanggan menurut kelompok nilai tagihan.",
      price: "Distribusi sertifikat berdasarkan rentang nilai tagihan.",
      government: "Layanan instansi pemerintah dan perguruan tinggi negeri.",
      customers: "Daftar pelanggan dengan nilai tagihan terbesar.",
    };
    const amount = s.value === "amount";
    return [(descriptions[metric] ?? chart.title) + (amount ? " Nilai tagihan, bukan penerimaan kas." : ""),
      `${descriptions[metric] ?? ""} ${amount ? "tagihan pendapatan rupiah nilai" : "jumlah pelanggan sertifikat"}`];
  }
  if (view === "mrq" && metric === "pnbp") return ["Tagihan layanan Massa berdasarkan catatan sumber; berbeda dari realisasi PNBP.", "tagihan massa pendapatan sublingkup nilai rupiah billing"];
  if (metric === "requests") return ["Permohonan layanan menurut jenis, lab, atau status yang tercatat.", "permohonan pendaftaran order layanan status proses batal ditolak"];
  if (metric === "measurement") return ["Alat dengan tanggal mulai dan akhir pengukuran yang lengkap.", "pengukuran alat tanggal durasi pelaksanaan"];
  if (view === "history" || chart.id.startsWith("sparta-month") || chart.id.startsWith("sparta-division")) return ["Jumlah sertifikat yang disahkan, menurut periode atau laboratorium.", "sertifikat terbit disahkan pengesahan jumlah riwayat"];
  return [chart.title + ".", chart.title];
}

export function buildInsightCatalogue(pages: AnalysisPage[]): Insight[] {
  const seen = new Set<string>();
  // Prefer the dedicated page over a copy in the laboratory overview.
  return [...pages.filter(page => !page.labEntry), ...pages.filter(page => page.labEntry)].flatMap(page => page.charts.flatMap(chart => {
    if (chart.id === "customer-province-map") return []; // Removed overview; legacy URL remains valid.
    const signature = JSON.stringify([chart.source.view, chart.source.metric, chart.source.chartId, chart.source.kind, chart.source.value ?? "count", chart.source.direction, chart.source.form, chart.group, chart.fixedLab]);
    if (seen.has(signature)) return [];
    seen.add(signature);
    const [description, aliases] = meaning(chart);
    const terms = new Map<string, number>();
    for (const [text, weight] of [[chart.title, 8], [aliases, 6], [page.label, 2], [chart.group, 2]] as const) {
      // Keep complete spellings in the index: canonical-only terms lose valid
      // prefixes such as "pengun", "karyaw" and "employ" while typing.
      for (const word of lexicalTokens(text)) {
        for (const token of synonymVariants.get(synonyms.get(word) ?? word) ?? [word]) {
          terms.set(token, Math.max(terms.get(token) ?? 0, weight));
        }
      }
    }
    return [{ key: `${page.section}/${page.slug}/${chart.id}`, title: chart.title, pageLabel: page.label, section: page.section, description, page, chart, terms }];
  }));
}

// Bounded Damerau-Levenshtein also recognizes a common swapped-letter typo.
function distance(a: string, b: string) {
  const grid = Array.from({ length: a.length + 1 }, (_, i) => [i, ...Array<number>(b.length).fill(0)]);
  for (let j = 0; j <= b.length; j++) grid[0][j] = j;
  for (let i = 1; i <= a.length; i++) for (let j = 1; j <= b.length; j++) {
    grid[i][j] = Math.min(grid[i - 1][j] + 1, grid[i][j - 1] + 1, grid[i - 1][j - 1] + Number(a[i - 1] !== b[j - 1]));
    if (i > 1 && j > 1 && a[i - 1] === b[j - 2] && a[i - 2] === b[j - 1]) grid[i][j] = Math.min(grid[i][j], grid[i - 2][j - 2] + 1);
  }
  return grid[a.length][b.length];
}
function wordScore(query: string, terms: Map<string, number>) {
  if (terms.has(query)) return terms.get(query)!;
  let best = 0;
  for (const [word, weight] of terms) {
    if (query.length >= 3 && word.startsWith(query)) best = Math.max(best, weight * .75);
    else if (query.length >= 4 && word.length >= 4 && Math.abs(word.length - query.length) <= 2) {
      const limit = Math.min(query.length, word.length) >= 7 ? 2 : 1;
      if (distance(query, word) <= limit) best = Math.max(best, weight * .55);
    }
  }
  return best;
}
const labTerms: Record<string, string[]> = {
  massa: ["massa"], panjang: ["panjang"], akustik: ["akustik", "vibrasi"], radiasipengion: ["radiasi", "pengion"], biologi: ["biologi"],
  pr: ["fotometri", "radiometri"], kelistrikan: ["kelistrikan", "listrik"], "waktu&frekuensi": ["waktu frekuensi", "waktu dan frekuensi"], suhu: ["suhu", "temperatur"], metkim: ["kimia"],
};

export function searchInsights(catalogue: Insight[], query: string, labs: SearchLab[], section = ""): InsightMatch[] {
  let normalized = normalizeInsightQuery(query.slice(0, 240));
  const years = [...new Set(normalized.match(/\b20\d{2}\b/g) ?? [])];
  const year = years.length === 1 ? years[0] : "";
  const matchingLabs = labs.filter(lab => labTerms[lab.field]?.some(term => ` ${normalized} `.includes(` ${term} `)));
  const lab = matchingLabs.length === 1 ? matchingLabs[0] : undefined;
  if (lab) for (const term of labTerms[lab.field]) normalized = (` ${normalized} `).replaceAll(` ${term} `, " ").trim();
  normalized = normalized.replace(/\b20\d{2}\b/g, " ");
  const words = tokens(normalized).slice(0, 24);
  // A standalone fragment can also be a filler word ("per" in
  // "perbandingan"). Keep it searchable without restoring sentence filler.
  const fragment = normalized.trim();
  if (!words.length && /^[a-z]{3,}$/.test(fragment) && catalogue.some(insight => [...insight.terms.keys()].some(term => term.startsWith(fragment)))) words.push(fragment);
  const hasQuery = !!normalizeInsightQuery(query);
  // A sentence consisting only of filler is not a match for every insight.
  if (hasQuery && !words.length && !year && !lab && !years.length) return [];
  const matches: InsightMatch[] = [];
  for (const insight of catalogue) {
    const chart = insight.chart;
    if (section && insight.section !== section) continue;
    if (lab && (chart.fixedLab ? chart.fixedLab !== lab.field : !chart.labs || chart.combinedOnly)) continue;
    const fixedYear = chart.title.match(/\b20\d{2}\b/)?.[0] ?? (["sparta", "validated", "activities", "deadlines", "delays"].includes(String(chart.source.view)) ? "2026" : "");
    if (year && (chart.years ? !analysisYears(chart).includes(year) : fixedYear !== year)) continue;
    if (years.length > 1 && !chart.years) continue;
    let score = 0, matched = 0;
    for (const word of words) {
      const value = wordScore(word, insight.terms);
      if (value > 0) matched++;
      score += value;
    }
    if (words.length && (!matched || matched / words.length < .5)) continue;
    if (words.length) score = score * (matched / words.length) + (matched === words.length ? 12 : 0);
    if (normalized && normalizeInsightQuery(insight.title).includes(normalized.trim())) score += 20;
    const context = [insight.pageLabel];
    if (lab) context.push(lab.label);
    if (year) context.push(year);
    else if (years.length > 1) context.push("Semua tahun");
    matches.push({ insight, href: analysisDetailPath(insight.page, chart, lab?.field ?? "", year || "0"), score, context });
  }
  return matches.sort((a, b) => b.score - a.score || catalogue.indexOf(a.insight) - catalogue.indexOf(b.insight));
}

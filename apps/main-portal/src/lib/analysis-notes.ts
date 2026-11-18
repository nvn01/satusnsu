import type { AnalysisOption, AnalysisPage } from "./analysis-pages";

export const pageDataNotes: Record<string, string> = {
  cmc: "CMC menjelaskan kemampuan kalibrasi dan pengukuran laboratorium. Grafik menunjukkan stok CMC yang dilaporkan tiap lab pada 2026, bukan jumlah pengajuan CMC baru.",
  "key-comparison": "Grafik menunjukkan keikutsertaan laboratorium dalam perbandingan hasil pengukuran dengan laboratorium lain. Status mengikuti laporan kegiatan; pengukuran yang selesai belum tentu sudah memiliki hasil akhir yang diterbitkan.",
  "new-development": "Grafik merangkum topik pengembangan kemampuan laboratorium dan kemajuan pekerjaannya. Topik yang tercatat selesai belum tentu sudah menjadi layanan baru yang dapat dipesan pelanggan.",
  recalibration: "Grafik merangkum kegiatan kalibrasi ulang alat standar milik laboratorium. Tahap pengiriman, penerimaan alat dan pekerjaan yang selesai ditampilkan sesuai catatan laporan.",
  "snsu-guideline": "Grafik menunjukkan jumlah panduan SNSU yang sudah diterbitkan oleh tiap lab. Rencana meninjau atau memperbarui panduan tidak dihitung sebagai panduan baru.",
  "scientific-paper": "Grafik merangkum karya ilmiah yang dicatat tiap lab dan tahun. Daftar ini mencakup karya yang sudah terbit, dipresentasikan, atau belum memiliki status. Judul dan penulis dapat dibuka melalui Lihat data.",
  sni: "Grafik merangkum SNI yang penyusunannya melibatkan laboratorium, berdasarkan tahun penetapan yang tercatat. Rencana dukungan yang belum memiliki tahun penetapan tetap tersedia dalam laporan, tetapi tidak masuk hitungan grafik ini.",
  "human-resources": "Grafik menunjukkan jumlah personel, gender, pendidikan, jabatan fungsional dan program pengembangan kompetensi pada laporan MRB. Ini adalah rekap jumlah, bukan daftar pegawai lengkap. Nama pada rincian jabatan mengikuti catatan sumber yang tersedia. Tanggal pembaruan SDM belum tercatat.",
  laboratories: "Halaman ini merangkum permohonan, sertifikat, waktu layanan, pelanggan dan tagihan untuk lab yang dipilih. Tiap grafik menjelaskan periode dan cara hitungnya melalui Catatan data. Isian yang belum tersedia tetap kosong.",
  "certificate-issued": "Halaman ini menunjukkan jumlah sertifikat menurut laporan MRB dan data sertifikat yang sudah masuk ke aplikasi. Keduanya ditampilkan terpisah karena periode pembaruan dan rincian datanya berbeda.",
  "turnaround-time": "Kejadian pengunduran target (tahun perubahan) dipisahkan dari entri alat yang disahkan melewati target terakhir (tahun pengesahan). Frekuensi hasil filter berbeda dari riwayat tersimpan per permohonan. Tanggal pengukuran berasal dari snapshot, bukan bukti tahap atau penyebab keterlambatan; pengubah target belum tersedia. Selisih adalah hari kalender, cutoff resmi belum tersedia.",
  "backlog-rate": "Grafik menunjukkan permohonan kalibrasi yang masih berstatus diproses dan berapa lama permohonan itu sudah menunggu pada data terakhir. Ini jumlah antrean yang tersimpan, belum persentase backlog resmi atau antrean langsung dari SPARTA saat ini.",
  "satisfaction-score": "Skor setiap pertanyaan menggunakan skala 1–4: semakin tinggi semakin baik. Pola P1–P9, P1–P10, dan P1–P19 dianalisis terpisah. Rata-rata memakai jawaban valid; nilai kosong dan di luar skala tetap tersedia di rincian. Isian terhubung lewat pasangan registrasi/order, dan kode pertanyaan dipakai sampai teks pertanyaannya tersedia.",
  "certificate-accuracy": "Grafik menghitung aktivitas revisi pada tahun kejadiannya, termasuk sertifikat yang disahkan pada tahun sebelumnya. Tanggal pengesahan asal dan tanggal revisi tersedia terpisah; tanggal yang belum diketahui tetap ditandai. Satu sertifikat dapat mengalami beberapa revisi. Revisi belum menjadi tingkat kesalahan tanpa klasifikasi alasan dan denominator yang disepakati.",
  customers: "Halaman ini merangkum lokasi pelanggan, frekuensi layanan dan nilai tagihannya. Peta menghitung permohonan, bukan pelanggan unik. Nilai tagihan menunjukkan jumlah yang ditagihkan, bukan penerimaan PNBP yang sudah dikonfirmasi.",
  pt: "Grafik menunjukkan pendaftaran uji profisiensi (UP) dan bahan uji atau skema yang dipilih. Satu peserta dapat mendaftar beberapa kali, sehingga jumlah pendaftaran tidak sama dengan jumlah peserta unik. Hasil uji belum tersedia di sini.",
  operations: "Grafik merangkum permohonan layanan MRB beserta statusnya, serta kegiatan pelaksana, penyelia dan penagihan. Kegiatan yang terhubung ke sertifikat dan riwayat ekspor sumber ditampilkan terpisah karena mencakup catatan yang berbeda.",
  performance: "Grafik membandingkan capaian setiap indikator dengan targetnya sendiri. Garis 100% berarti target tercapai. Nilai yang belum diisi tetap kosong. Penyesuaian dengan lima indikator Perjanjian Kinerja yang diminta mentor masih perlu dikonfirmasi.",
  budget: "Grafik membandingkan pagu anggaran yang bersumber dari PNBP dengan penggunaannya. Angka ini mengikuti rekap MRB dan belum mencakup seluruh sumber anggaran direktorat.",
  pnbp: "Grafik menunjukkan target dan capaian PNBP yang dilaporkan MRB, termasuk rincian bulanan seluruh lab. Capaian 2026 baru tersedia sampai 6 Agustus. Nilai tagihan SPARTA ditampilkan terpisah dan tidak dianggap sebagai penerimaan PNBP.",
  maintenance: "Grafik merangkum pekerjaan pemeliharaan sarana dan prasarana beserta status dan perkiraan biayanya. Status pekerjaan selesai tidak selalu berarti sudah dibayar; perkiraan biaya juga belum menjadi realisasi pengeluaran.",
};

const mrbNotes: Record<string, string> = {
  personnel: "Menunjukkan jumlah personel pada setiap tim dalam laporan SDM. Angka ini adalah rekap jumlah orang, bukan daftar nama pegawai. Tanggal pembaruan laporan belum tercatat.",
  gender: "Membandingkan jumlah personel laki-laki dan perempuan pada setiap tim, sesuai rincian laporan SDM.",
  education: "Menunjukkan jumlah personel menurut pendidikan terakhir. Hitungan dijumlahkan dari rincian setiap tim; total manual pada laporan berbeda dan tidak dipakai pada grafik.",
  positions: "Menunjukkan jumlah personel pada tiap jabatan fungsional yang tercatat, bukan daftar pegawai lengkap. Rincian hanya menampilkan nama bila dicantumkan pada sumber; nama yang belum dicantumkan tidak diartikan sebagai tidak ada pegawai. Cakupan rincian jabatan berbeda dari rekap seluruh personel.",
  training: "Menunjukkan jumlah program pengembangan kompetensi yang dicatat tiap tahun. Yang dihitung adalah program, bukan peserta atau pegawai unik.",
  "cmc-profile": "Membandingkan jumlah CMC yang dilaporkan setiap laboratorium pada 2025 dan 2026. Setiap lab berdiri sendiri. CMC adalah kemampuan kalibrasi dan pengukuran, bukan jumlah pesanan pelanggan.",
  "cmc-count": "Menunjukkan jumlah CMC yang dilaporkan tiap lab untuk 2026. Ini jumlah kemampuan yang sudah tercatat, bukan jumlah pengajuan baru.",
  ilc: "Menunjukkan jumlah kegiatan perbandingan hasil pengukuran yang diikuti laboratorium. Nama kegiatan dan statusnya tersedia pada rincian; status pengukuran selesai belum berarti hasil akhirnya sudah diterbitkan.",
  development: "Menghitung topik pengembangan kemampuan laboratorium dan mengelompokkannya menurut status pekerjaan yang tertulis. Status selesai belum membuktikan layanan baru sudah tersedia bagi pelanggan.",
  recalibration: "Menghitung catatan alat pada kegiatan kalibrasi ulang 2025–2026. Tahap alat dikirim, diterima dan selesai dibedakan sesuai laporan; daftar rencana beberapa tahun tidak dihitung ulang.",
  guidelines: "Menunjukkan jumlah panduan SNSU yang sudah diterbitkan tiap lab. Rencana peninjauan panduan pada 2026 tidak menambah hitungan panduan terbit.",
  papers: "Menghitung judul karya ilmiah yang dicatat tiap lab dan tahun. Tidak semua judul sudah terbit; status publikasi, presentasi dan isian yang masih kosong dapat dilihat pada rincian.",
  sni: "Menghitung daftar SNI yang penyusunannya melibatkan laboratorium Biologi, menurut tahun penetapan. Daftar potensi dukungan tanpa tahun tidak ikut dihitung.",
  certificates: "Membandingkan jumlah sertifikat dalam laporan MRB untuk 2021–2025. Rincian Biologi masih berupa rekap tahunan, sehingga tidak semua angkanya memiliki nomor sertifikat individual di aplikasi.",
  pnbp: "Membandingkan target dengan capaian PNBP yang dilaporkan MRB pada 2022–2026. Capaian 2026 baru sampai 6 Agustus; belum dapat dibandingkan sebagai hasil satu tahun penuh.",
  "pnbp-monthly": "Membandingkan capaian PNBP MRB pada bulan yang sama di 2025 dan 2026. Bulan yang belum dilaporkan tetap kosong. Capaian 2026 baru sampai 6 Agustus.",
  iku: "Membandingkan capaian tiap indikator dengan targetnya. Garis 100% berarti tepat mencapai target; angka di atasnya berarti target terlampaui. Capaian 2026 yang belum diisi tetap kosong.",
  budget: "Membandingkan pagu dan penggunaan anggaran yang bersumber dari PNBP. Angka mengikuti laporan MRB, belum seluruh sumber anggaran direktorat.",
  maintenance: "Menghitung kegiatan pemeliharaan pada 2025–2026 menurut status pekerjaannya. Status selesai mengikuti laporan pekerjaan dan belum membuktikan pembayaran sudah dilakukan.",
  "maintenance-estimates": "Membandingkan perkiraan biaya pekerjaan pemeliharaan pada 2025–2026. Pilih tahun untuk meninjau catatan sebelumnya. Sumber masih tahunan; rincian bulan belum tersedia. Nilai yang belum diisi tetap kosong; ini belum realisasi pembayaran.",
};

const spartaNotes: Record<string, string> = {
  "sparta-months": "Menghitung sertifikat yang disahkan pada setiap bulan di 2026, sesuai data yang sudah masuk ke aplikasi. Bulan setelah pembaruan terakhir belum menggambarkan hasil satu tahun penuh.",
  "sparta-divisions": "Menghitung sertifikat yang disahkan pada 2026 menurut laboratorium. Satu order yang berisi beberapa sertifikat dapat dihitung lebih dari sekali.",
  "sparta-instruments": "Menunjukkan jenis alat pelanggan yang paling banyak memiliki sertifikat pada data 2026. Hitungan berdasarkan sertifikat, bukan jumlah pelanggan atau order unik.",
  "sparta-status": "Mengelompokkan sertifikat 2026 menurut status layanan yang tertulis pada data SPARTA. Status ini mengikuti data yang sudah diimpor, bukan pembaruan langsung saat ini.",
  "sparta-duration": "Menunjukkan berapa hari dari tanggal pendaftaran sampai sertifikat disahkan pada data 2026. Waktu ini mencakup seluruh proses layanan, bukan hanya waktu pengukuran di laboratorium.",
  "sparta-target": "Membandingkan tanggal pengesahan sertifikat 2026 dengan target selesai yang tercatat pada ekspor sertifikat. Target ini bisa sudah berubah dari tenggat yang pertama diberikan kepada pelanggan. Jadi, sertifikat yang memenuhi target pada ekspor tetap bisa melewati target sebelumnya. Grafik ini hanya mencakup sertifikat yang sudah terbit dan masuk ke data ekspor, bukan semua order atau seluruh riwayat perubahan target. Target kosong tidak dihitung sebagai tepat waktu. Untuk memeriksa target sebelum dan sesudah diubah, buka Tracking perubahan tenggat order di Turnaround Time. Perubahan tanggal belum tentu berarti layanan terlambat; alasannya perlu diperiksa. Ini belum ukuran SLA resmi pada Perjanjian Kinerja.",
  "sparta-survey": "Menghitung sertifikat yang sudah dan belum memiliki tanggal pengisian survei pada data 2026. Tanggal survei tidak menunjukkan nilai kepuasan pelanggan.",
  "sparta-customers": "Menunjukkan kantor pelanggan eksternal (kode E) dengan jumlah sertifikat terbanyak pada data 2026. Internal/antarlaboratorium dan klasifikasi kosong tidak masuk peringkat. Nama kantor mengikuti sumber; nama berbeda belum tentu pelanggan berbeda.",
};

export function sourceDataNote(source: Record<string, string | number>, group = ""): string {
  const view = String(source.view), metric = String(source.metric ?? ""), id = String(source.chartId ?? "");
  if (view === "services" && metric.startsWith("customer-")) {
    if (["customer-orders", "customer-locations"].includes(metric)) return "Satu baris adalah satu permohonan menurut tahun daftar, termasuk order tanpa nomor atau tanpa pengesahan. Nama dan alamat mengikuti catatan pemilik pada order. ID master dan nilai wilayah sumber tersedia pada rincian; provinsi peta mengikuti teks alamat.";
    const grain = ["customer-frequency", "customer-contribution", "customer-billing"].includes(metric)
      ? "Nama pemilik dikelompokkan per tahun pengesahan sertifikat. Jumlah nama berbeda dari pemilik unik. Rincian memuat sertifikat serta ID permohonan pembentuk."
      : "Satu baris adalah satu sertifikat unik menurut tanggal pengesahan, dengan pemilik yang tertaut pada order.";
    return grain + " Asal pelanggan memakai kode sertifikat yang cocok, lalu penanda internal pendaftaran jika kode kosong. Tagihan menjumlahkan isian yang tersedia; nilai kosong, nol dan jumlah yang belum tercatat tetap dipisahkan." + (metric === "customer-government" ? " Instansi pemerintah dan PTN dihitung hanya dari klasifikasi sumber yang tersedia." : "");
  }
  if (view === "services" && metric === "backlog-v2") return "Pendaftaran Massa pada backup terbaru, termasuk nomor order kosong. Tahun mengikuti tanggal daftar. Status dalam proses memakai kode 3 dan 5–12. Pilihan cakupan umur dapat memasukkan status 13 yang sudah disahkan. Umur memakai hari kalender dengan acuan yang tercatat pada rincian sumber. Cutoff kosong tetap ditandai. Definisi persentase Backlog Rate menunggu konfirmasi Lab Massa.";
  if (view === "services" && metric === "operations") return "Satu baris adalah satu order dengan tanggal tahap tercatat. Tahun dan bulan mengikuti tanggal tahap, termasuk order yang didaftarkan pada tahun lain. Tanggal kosong tidak dihitung sebagai kegiatan. Jumlah order bukan jumlah petugas atau penugasan.";
  if (view === "services" && metric === "service-stages") return "Durasi dari pasangan parameter tanggal asli SPARTA, dalam hari kalender. Tahun mengikuti pendaftaran; median hanya memakai pasangan tanggal valid. Tanggal kosong, tidak valid atau terbalik tetap dipisahkan. Belum menghitung SLA per peran atau putaran pengembalian laporan.";
  if (view === "services" && metric === "request-outcomes") return "Satu baris adalah satu ID pendaftaran kalibrasi. Status dan alasan mengikuti parameter sumber, tanpa pengelompokan sebab dari kata kunci. Alasan kosong tetap belum tersedia. Tahun mengikuti pendaftaran. Aktor keputusan tidak ditentukan dari staf, penyelia atau pengirim pesan.";
  if (view === "mrb") return mrbNotes[metric] ?? "Grafik merangkum catatan dalam laporan MRB. Rincian menunjukkan data yang ikut dihitung; isian kosong berarti data belum tersedia.";
  if (view === "sparta") return spartaNotes[id] ?? "Grafik merangkum sertifikat 2026 yang sudah masuk ke aplikasi. Rincian sertifikat tersedia melalui Lihat data.";
  if (view === "survey") {
    if (metric === "scores") return "Rata-rata dan sebaran nilai setiap pertanyaan menggunakan skala 1–4; semakin tinggi semakin baik. Jawaban kosong dan di luar skala tidak masuk rata-rata. Setiap pola isian dianalisis terpisah; kode pertanyaan mengikuti sumber. Klik pertanyaan untuk melihat jawaban pembentuknya.";
    if (metric === "comments" || metric === "topics") return "Masukan berasal dari kritik dan saran tertulis pada survei yang terhubung ke order dan laboratorium. Kategori topik tidak tersedia di sumber sehingga tidak disimpulkan dari teks. Komentar yang sama pada order, lab dan tahun yang sama dihitung sekali, bukan pelanggan unik. Ini belum menjadi skor kepuasan.";
    const pattern = ({ p9: "P1–P9", p10: "P1–P10", p19: "P1–P19" } as Record<string,string>)[String(source.form)] ?? "P1–P9 lintas pola isian";
    return (metric === "answers" ? `Menghitung jawaban pada ${pattern}. Satu isian menghasilkan satu baris untuk setiap pertanyaan yang ditampilkan. Filter Pertanyaan memilih kolom; Nilai Jawaban memilih angka yang tersimpan. ` : "Menghitung isian survei yang nomor registrasi dan ordernya cocok dengan satu permohonan kalibrasi. Satu pelanggan dapat mengisi beberapa kali, jadi ini bukan pelanggan unik. Rincian memuat P1–P19 dan pola isian. ") + "Pola dibedakan dari kolom jawaban yang terisi, bukan perkiraan berdasarkan tahun. Definisi pertanyaan dan arti angka belum lengkap di database, sehingga angka ditampilkan apa adanya tanpa label puas/tidak puas atau IKM resmi. Periode mengikuti Tahun Survei pada sumber. Ini data yang sudah diimpor, bukan pembaruan langsung SPARTA.";
  }
  if (view === "history") return "Menghitung sertifikat yang sudah masuk ke database aplikasi, berdasarkan tanggal pengesahannya. Periode mengikuti pilihan tahun. Tahun yang masih berjalan belum dapat dibandingkan sebagai satu tahun penuh.";
  if (view === "delays") return "Target selesai SPARTA adalah batas pengesahan sertifikat. Menghitung entri alat pada satu permohonan yang sertifikat terakhirnya disahkan setelah target selesai terakhir pada snapshot SPARTA. Bukan alat fisik unik lintas pendaftaran atau kejadian perubahan target. Tahun mengikuti pengesahan terakhir; selisih hari kalender, bukan SLA resmi/hari kerja. Permohonan tanpa sertifikat tidak masuk kohort dan tidak otomatis masih terbuka/terlambat. Pola pengukuran memakai tanggal snapshot, bukan riwayat tahap atau bukti sebab/PIC keterlambatan. Selisih selesai ukur ke pengesahan hanya dihitung jika tanggal lengkap dan urutannya valid. Cutoff resmi belum tersedia, bukan data live atau cakupan tahun penuh. Rincian mempertahankan sumber dan field lengkap.";
  if (view === "deadlines") {
    if (group === "Pelaksana individu") return "Jumlah kejadian target dimundurkan pada permohonan yang terkait setiap ID pelaksana. Satu kejadian bersama dihitung sekali untuk tiap orang; jumlah antarbatang tidak aditif. Tabel tetap satu baris per kejadian unik. Penugasan snapshot bukan bukti pengubah target atau penyebab. Nama dan ID sumber dipertahankan pada ekspor; cutoff resmi belum tersedia.";
    if (group === "Indikasi tahap saat pengunduran") return "Atribusi tahap/peran dihentikan. Tanggal snapshot bukan log serah-terima, keputusan dan pengembalian tiap putaran.";
    const notes: Record<string, string> = {
      Bidang: "Menunjukkan berapa kali target selesai diubah pada setiap lab. Satu alat dapat mengalami beberapa perubahan, sehingga jumlah perubahan tidak sama dengan jumlah alat atau order.",
      Alasan: "Mengelompokkan perubahan target berdasarkan alasan yang ditulis petugas di SPARTA. Alasan kosong ditandai Belum diisi. Grafik menampilkan 12 alasan terbanyak dan menggabungkan sisanya; seluruh alasan tetap tersedia pada Lihat data.",
      "Arah Perubahan": "Menunjukkan berapa perubahan yang membuat target selesai menjadi lebih lambat, lebih awal atau tetap. Perubahan tanpa pasangan tanggal lengkap ditampilkan terpisah.",
      "Status Sertifikat": "Menunjukkan perubahan target pada alat yang sudah atau belum memiliki sertifikat terhubung di aplikasi. Satu alat yang targetnya diubah beberapa kali tetap menghasilkan beberapa catatan perubahan.",
      "Ketepatan Target": "Membandingkan tanggal pengesahan sertifikat dengan target sebelum dan sesudah diubah. Alat yang melewati target lama tetap terlihat meskipun memenuhi target baru. Hitungan adalah catatan perubahan, bukan sertifikat unik; perubahan tanggal saja belum menjelaskan penyebab keterlambatan.",
    };
    return (source.direction === "postponed" ? "Hanya perubahan dengan pasangan tanggal valid yang membuat target baru lebih lambat dari target lama dihitung. " : "") + (notes[group] ?? "Menunjukkan riwayat perubahan target pada alat, termasuk yang belum memiliki sertifikat terhubung.") + " Tahun mengikuti tanggal perubahan; hari kalender, bukan SLA resmi/hari kerja. Hitungan perubahan bukan jumlah alat terlambat. Satu alat berarti entri alat pada satu permohonan, bukan alat fisik unik lintas pendaftaran. Frekuensi hasil filter berbeda dari frekuensi seluruh riwayat tersimpan pada Rincian. Event pada hari sama tidak mempunyai jam/urutan yang dapat dibuktikan. Tanggal tidak terpetakan/tahun tidak wajar tidak dihitung; literal sumber dipertahankan. Pelaksana dan penyelia bukan pengubah target atau bukti penyebab. Cutoff resmi belum tersedia, bukan data live atau tahun penuh.";
  }
  if (view === "validated" || view === "activities") {
    const kind = String(source.kind), subject = ({ pelaksana: "kegiatan pelaksana kalibrasi", penyelia: "kegiatan penyeliaan", revisi: "revisi sertifikat", billing: "catatan penagihan" } as Record<string, string>)[kind] ?? "kegiatan layanan";
    if (view === "validated" && kind === "revisi") return "Menghitung aktivitas revisi berdasarkan tanggal kejadiannya, termasuk sertifikat yang disahkan pada tahun sebelumnya. Tanggal dan tahun pengesahan asal tersedia di rincian; yang belum diketahui tetap ditandai. Satu sertifikat dapat direvisi beberapa kali. Jumlah revisi bukan tingkat kesalahan tanpa klasifikasi alasan dan denominator yang disepakati.";
    return view === "validated"
      ? `Menghitung ${subject} yang memiliki tanggal dan terhubung ke sertifikat terbit 2026. Satu sertifikat dapat memiliki beberapa kegiatan. Bagian riwayat ekspor sumber mencakup catatan yang berbeda dan tidak dijumlahkan dengan grafik ini.`
      : `Menghitung ${subject} pada riwayat ekspor SPARTA yang dapat dikaitkan ke MRB. Grafik bulanan menggabungkan bulan kalender pada tahun-tahun yang tersedia. Catatan tanpa tanggal tetap ada di rincian. Hitungan ini terpisah dari kegiatan yang terhubung ke sertifikat 2026.`;
  }
  if (view === "services") {
    if (metric === "locations") return group === "Penanda Insitu"
      ? "Menghitung permohonan kalibrasi menurut penanda pekerjaan di lokasi pelanggan (insitu). Penanda yang belum diisi ditampilkan terpisah, bukan dianggap pekerjaan di laboratorium."
      : "Menghitung permohonan kalibrasi berdasarkan provinsi pada alamat pelanggan. Ini jumlah permohonan, bukan pelanggan unik. Alamat yang belum dikenali tetap tersedia melalui Lihat data.";
    if (metric === "queue") return "Menghitung permohonan kalibrasi yang masih berstatus diproses pada data tersimpan. Lama menunggu dihitung sejak pendaftaran sampai tanggal kegiatan terakhir yang tersedia pada sumber, bukan sampai hari ini.";
    if (metric === "measurement") return "Menghitung catatan alat yang memiliki tanggal mulai dan selesai pengukuran yang dapat digunakan. Selisih kedua tanggal menunjukkan lama pengukuran, bukan lama seluruh proses penerbitan sertifikat.";
    if (metric === "up") return "Menghitung pendaftaran uji profisiensi menurut tahun pendaftaran yang tercatat. Satu peserta dapat mendaftar beberapa kali; grafik ini belum menunjukkan peserta unik atau hasil uji.";
    if (metric === "materials") return "Menunjukkan produk dan nilai pada rincian pesanan bahan acuan yang sudah terhubung dengan datanya. Pesanan tanpa rincian terhubung tidak dianggap bernilai nol.";
    return "Menghitung permohonan alat atau layanan yang terdaftar di SPARTA, menurut kelompok pada grafik. Satu order dapat berisi beberapa permohonan. Tahun mengikuti tanggal pendaftaran atau tahun yang dicatat pada sumber.";
  }
  if (view === "recap") {
    const amount = source.value === "amount";
    const subjects: Record<string, string> = {
      frequency: "Mengelompokkan nama pelanggan menurut banyaknya sertifikat dalam satu tahun. Nama yang sama pada tahun berbeda dihitung pada kelompok tahunnya masing-masing.",
      contribution: amount ? "Menjumlahkan nilai tagihan pada setiap kelompok kontribusi pelanggan. Kelompok ditentukan dari total tagihan pelanggan dalam satu tahun." : "Menghitung pelanggan dalam setiap kelompok nilai tagihan tahunan. Nama yang sama pada tahun berbeda menjadi catatan terpisah.",
      price: amount ? "Menjumlahkan nilai tagihan sertifikat pada setiap rentang harga." : "Menghitung sertifikat pada setiap rentang nilai tagihan.",
      government: amount ? "Menjumlahkan tagihan layanan untuk instansi pemerintah dan perguruan tinggi negeri yang tercatat." : "Menghitung sertifikat untuk instansi pemerintah dan perguruan tinggi negeri yang tercatat.",
      customers: "Menampilkan pelanggan dengan nilai tagihan terbesar, berdasarkan nama pemilik pada sumber.",
    };
    const period = source.snapshot === "july" ? " Rekap Juli 2026 memakai sertifikat pelanggan eksternal; tahun mengikuti nomor sertifikat." : " Data memakai sertifikat pelanggan eksternal pada versi data yang dipilih.";
    return (subjects[metric] ?? "Merangkum pelanggan dan tagihan sertifikat.") + period + " Nilai tagihan belum berarti uangnya sudah diterima sebagai PNBP.";
  }
  if (view === "mrq") return (id === "mrq-order-customers" || id === "mrq-paid-customers" ? "Peringkat pelanggan eksternal memakai penanda order E pada sumber. Order internal dan belum terklasifikasi tetap masuk total layanan, tetapi tidak masuk peringkat ini. " : "") + "Menunjukkan rincian layanan khusus Laboratorium Massa, sesuai jenis dan periode grafik. Sublingkup berasal dari katalog layanan yang sudah dipetakan. Rincian tagihan bertanggal bayar mengikuti catatan sumber dan belum menjadi laporan penerimaan PNBP resmi.";
  return "Grafik menunjukkan data yang sudah tersedia di aplikasi. Lihat data membuka rincian yang ikut dihitung; isian kosong berarti datanya belum tersedia.";
}

export function chartDataNote(page: AnalysisPage, chart: AnalysisOption): string {
  return sourceDataNote(chart.source, chart.group) || page.note || "";
}

package portal

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

// Exact normalized texts reviewed against the original SPARTA snapshot on
// 10 October 2026. This is dashboard-authored topic coding, not the survey's
// question dictionary, a satisfaction score or automatic sentiment analysis.
// Unreviewed comments remain visible and explicitly unclassified.
var reviewedSurveyTopics = map[string][]string{
	"3ee0f784e9c9dcbb6644057ebae0f3a6d2313f522249d3e596e36345689b4dd6": {"Pelayanan umum"},
	"59c44e857ee565321b6feba6bc0319f190271ab5f5bc706fbd8c9f19497b2da4": {"Pelayanan umum"},
	"853257c2e27bfe0e48dcbda212e7e2fd0f63583d68afc627e0365fa34f9c9505": {"Cakupan & kapasitas layanan"},
	"6d785acc7d4ce49fe4e4bbf276dc73f1cf7c20094d3e96fe84ef79fbebcaf88a": {"Pelayanan umum"},
	"770e607624d689265ca6c44884d0807d9b054d23c473c106c72be9de08b7376c": {"Pelayanan umum"},
	"945a2281c0f6c5416ec16412df648aaf238f774ed740e04ad8c3f07714f200c9": {"Komunikasi & informasi", "Administrasi & pembayaran"},
	"d3c3e3ddc166f5911251a35b53a88575457fcb3c145bf4102fa0c7a6b0d4dd3a": {"Pelayanan umum"},
	"03c5b5bdae5bff038d87a979f8fd21ca7812b25643750364efe4221a3098c3d2": {"Pelayanan umum"},
	"bcb3ad15f1b582045a696faf9f2aade92e774a395552d2da8ab120ef45e4228b": {"Peralatan & fasilitas"},
	"fd29fa20c8b45fe5a69c4697097cbf3edfa9a9961d6c4733e3b6eb1e643459fd": {"Cakupan & kapasitas layanan", "Peralatan & fasilitas"},
	"d2acb13c7739849f4177c015008a36855de727bc642db422540f5637b94b9968": {"Cakupan & kapasitas layanan", "Peralatan & fasilitas"},
	"477775bf86a2507767a87d4c1398bcf7a748d2155e8af4e9172b1aedf17136b6": {"Waktu penyelesaian"},
	"b13c0ea15587743a7971f9266557adce3406f98ddaf51d03c29de255eae16606": {"Pelayanan umum"},
	"1055aab74feac6179d57b977e8c0d0355c2006da9c464b5c8cb8bf089257f89e": {"Pelayanan umum"},
	"8b6a0f9c645879e0be3adb2f5a7f8c9c2ede266e1aed40cb6924d586df6345f1": {"Pelayanan umum"},
	"cfd35b60beff37f31091bcb4289d494356d9e056e35166aa3cf42f2e0caf361f": {"Pelayanan umum"},
	"45f83e7c37c9bf0131fead5781f5130dec55ea00b6ac4c74c62df8583ab8881f": {"Cakupan & kapasitas layanan"},
	"de7606489a5b5dbded901193d12b6f2c6c9b06e32bd01efe10f97da0b08a6149": {"Pelayanan umum"},
	"a6e5be64bd3146ed3108f52f1459d1004d3e6e7ca24c117df6f56e007f884002": {"Pelayanan umum"},
	"0c957ac82fc53b4abe2fd6a67f0b4a5b64e09a08ada2671a154a1a0a79aabcee": {"Pelayanan umum"},
	"b0a7f8308a47543351e02680f94c4f2cdcb608e995de760ac3abda79bbd23cb2": {"Waktu penyelesaian", "Komunikasi & informasi"},
	"c4e65e4328bceb30f000f64b36a494bb9a3ce43ebc1ff5012194b7ec56ba0502": {"Pelayanan umum"},
	"0a427563aa9d76188bf4bff333c64fa9365a0dec6bcb406f0611ff08f4934bb0": {"Pelayanan umum"},
	"b91ea78e75f993ec49c5b2bcc02c09c755c0bfc4c2b22e577f494234a97038ef": {"Peralatan & fasilitas"},
	"15611394a9ce8950fc40d2acab122657a5e3cf923d165d8672fe338a31d254af": {"Peralatan & fasilitas"},
	"1b32791944b7530a5a3409c351a9bc6ce71d373832d15003c69ddeadbdbe1eab": {"Pelayanan umum"},
	"95dd051f5706b2145072ca829177e94dcedef2e1b2184c5611c79ee7326ff582": {"Cakupan & kapasitas layanan"},
	"9c72cf06e593cbebddb21d15e888ee81d75d8fea2c6029257afa12a0768a21af": {"Cakupan & kapasitas layanan"},
	"ad395ef3aebade7ad1faabdd84061b500d48577e191455fb86a29672aac0129a": {"Pelayanan umum"},
	"1ecbe734295d04a870f389dbdc8377e745fe4e34df54f5e2a332021899b87540": {"Aplikasi SPARTA & survei"},
	"5ba2c78fcc9644b6536b942449aae6fbd346476698e9025c31ee6aa1ff55e7fe": {"Administrasi & pembayaran", "Aplikasi SPARTA & survei"},
	"d531744bba0ad6b2d8154aab44b41fc002e1065a3f2314df9cff4503b15de9df": {"Pelayanan umum"},
	"951a3b05add87e3cf4305a517db19924f4569e966b9b242081c3d5066e4b2308": {"Administrasi & pembayaran"},
	"9a3e1122a3e52382479b6458caba9fd5bf570459ab3b2dada171d3c8a6051711": {"Pelayanan umum"},
	"c680beefed954b7426ec551daee1d71a56ba0d561501f2b1f03aacecf7707948": {"Aplikasi SPARTA & survei"},
	"b2bf10c8429238e478db04548240637cd178534a0a76887aa4bda69f5f7a465a": {"Aplikasi SPARTA & survei"},
}

func normalizedSurveyComment(comment string) string {
	return strings.ToLower(strings.Join(strings.Fields(comment), " "))
}

func surveyCommentTopics(comment string) []string {
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(normalizedSurveyComment(comment))))
	if topics, ok := reviewedSurveyTopics[digest]; ok {
		return topics
	}
	return []string{"Belum dikelompokkan"}
}

func usableSurveyComment(comment string) bool {
	switch normalizedSurveyComment(comment) {
	case "", "null", "-", "n/a", "na":
		return false
	default:
		return true
	}
}

func surveyFeedbackID(item surveyResponse) string {
	// Repeated text on different orders is kept distinct. Repeated identical
	// text on tools in the same order/lab/year is one feedback item; forming
	// survey rows remain available for inspection and export.
	key := strings.Join([]string{item.Directorate, item.Field, item.Order, item.Year, normalizedSurveyComment(item.Comment)}, "\x00")
	return fmt.Sprintf("%x", sha256.Sum256([]byte(key)))
}

func buildSurveyFeedbackTable(items []surveyResponse, metric, scope string) *tableData {
	columns := []tableColumn{{"Tanggal Survei", "date"}, {"Bidang", "text"}, {"No. Order", "text"}, {"Masukan Pelanggan", "text"}, {"Topik", "text"}}
	groups := []string{"Bidang", "Jenis Order", "Tahun Survei", "Bulan"}
	title := "Masukan pelanggan · " + scope
	if metric == "topics" {
		title = "Topik masukan pelanggan (olahan) · " + scope
		groups = append([]string{"Topik"}, groups...)
	}
	data := newExplorationTable(title, "Tanggal pengisian survei", columns, groups)
	data.DateCol = 0
	data.SourceLabel = "SPARTA · tb_umpanbalik · topik olahan dashboard"
	data.GrainNote = "Komentar berasal dari kolom kritik dan saran pada isian survei yang terhubung ke order dan laboratorium. Ini masukan pelanggan, bukan skor kepuasan. Komentar yang sama pada order, lab, dan tahun yang sama dihitung sekali di grafik; seluruh isian sumber tetap tersedia di tabel."
	if metric == "topics" {
		data.GrainNote += " Topik adalah pengelompokan teks yang ditinjau untuk dashboard, bukan kategori asli formulir. Satu masukan bisa membahas beberapa topik sehingga jumlah antarbatang tidak dijumlahkan sebagai jumlah pelanggan. Komentar yang belum ditinjau masuk Belum dikelompokkan."
	} else {
		data.GrainNote += " Daftar diurutkan dari tanggal survei terbaru. Topik merupakan olahan dashboard; komentar yang belum ditinjau belum dikelompokkan."
	}
	ordered := append([]surveyResponse(nil), items...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Date == ordered[j].Date {
			return ordered[i].SourceID > ordered[j].SourceID
		}
		return ordered[i].Date > ordered[j].Date
	})
	for _, item := range ordered {
		if !usableSurveyComment(item.Comment) {
			continue
		}
		topics := surveyCommentTopics(item.Comment)
		rowTopics := []string{strings.Join(topics, "; ")}
		if metric == "topics" {
			rowTopics = topics
		}
		extras := map[string]string{
			"ID Survei":      item.SourceID,
			"ID Masukan":     surveyFeedbackID(item),
			"No. Registrasi": item.Registration,
			"Tahun Survei":   item.Year,
			"Direktorat":     item.Directorate,
			"Topik lengkap":  strings.Join(topics, "; "),
			"Asal topik":     "Olahan teks yang ditinjau untuk dashboard",
		}
		if topics[0] == "Belum dikelompokkan" {
			extras["Asal topik"] = "Teks belum ditinjau untuk pengelompokan"
		}
		for i, topic := range rowTopics {
			cells := []any{item.Date, explorationLabName(item.Field), item.Order, strings.TrimSpace(item.Comment), topic}
			addExplorationRow(data, fmt.Sprintf("survey-comment:%s:%d", item.ID, i), "tb_umpanbalik", item.SourceID, item.Date, cells, extras)
		}
	}
	return data
}

func configureSurveyFeedbackChart(data *tableData) {
	feedback := map[string]map[string]bool{}
	all := map[string]bool{}
	for _, row := range data.Records {
		label := row.Groups[data.Chart.Group]
		if strings.TrimSpace(label) == "" {
			label = "Tidak tercatat"
		}
		if feedback[label] == nil {
			feedback[label] = map[string]bool{}
		}
		id := row.Groups["ID Masukan"]
		feedback[label][id], all[id] = true, true
	}
	points := []tablePoint{}
	for label, ids := range feedback {
		points = append(points, tablePoint{Label: label, Value: float64(len(ids)), Color: "056992"})
	}
	sort.Slice(points, func(i, j int) bool {
		if points[i].Value == points[j].Value {
			return points[i].Label < points[j].Label
		}
		return points[i].Value > points[j].Value
	})
	data.Chart.Points = points
	data.Chart.RecordCount = len(all)
	data.Chart.ValueLabel = "Jumlah masukan berbeda"
}

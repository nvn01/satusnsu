package portal

import (
	"database/sql"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The MRQ view groups the existing request, certificate, payment, and staff
// grains. SPARTA identifies the origin of the rows, not a separate domain.
type mrqValue struct {
	Name  string `json:"name"`
	Value int64  `json:"value"`
}

type mrqPerson struct {
	Name      string   `json:"name"`
	Total     int64    `json:"total"`
	Quarterly [4]int64 `json:"quarterly"`
}

type mrqScopeMonth struct {
	Name   string    `json:"name"`
	Months [12]int64 `json:"months"`
}

type mrqDashboardData struct {
	Year                  int                         `json:"year"`
	ScopeBasis            string                      `json:"scopeBasis"`
	RequestThrough        string                      `json:"requestThrough"`
	CertificateThrough    string                      `json:"certificateThrough"`
	ActivityThrough       string                      `json:"activityThrough"`
	RequestTotal          int64                       `json:"requestTotal"`
	RequestMonthly        [12]int64                   `json:"requestMonthly"`
	RequestStatus         []mrqValue                  `json:"requestStatus"`
	RequestByScope        []mrqValue                  `json:"requestByScope"`
	CertificateTotal      int64                       `json:"certificateTotal"`
	CertificateMonthly    [12]int64                   `json:"certificateMonthly"`
	CertificateByScope    []mrqValue                  `json:"certificateByScope"`
	CertificateScopeMonth []mrqScopeMonth             `json:"certificateScopeMonth"`
	CustomerTypes         map[string]map[string]int64 `json:"customerTypes"`
	InsituByScope         []mrqValue                  `json:"insituByScope"`
	InsituKnown           int64                       `json:"insituKnown"`
	PaidBillingTotal      int64                       `json:"paidBillingTotal"`
	PaidBillingCount      int64                       `json:"paidBillingCount"`
	PaidBillingByScope    []mrqValue                  `json:"paidBillingByScope"`
	TopPaidCustomers      []mrqValue                  `json:"topPaidCustomers"`
	PaidCustomerCoverage  mrqPaidCustomerCoverage     `json:"paidCustomerCoverage"`
	TopOrderCustomers     []mrqValue                  `json:"topOrderCustomers"`
	ProvinceKnown         int64                       `json:"provinceKnown"`
	ProvinceUnknown       int64                       `json:"provinceUnknown"`
	OrdersByProvince      []mrqValue                  `json:"ordersByProvince"`
	Executors             []mrqPerson                 `json:"executors"`
	Supervisors           []mrqPerson                 `json:"supervisors"`
}

type mrqField struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type mrqRecordRow struct {
	ID          string     `json:"id"`
	SourceTable string     `json:"sourceTable"`
	SourceID    string     `json:"sourceId"`
	Cells       []string   `json:"cells"`
	Details     []mrqField `json:"details"`
}

type mrqRecordResponse struct {
	Total       int            `json:"total"`
	TotalAmount int64          `json:"totalAmount,omitempty"`
	Page        int            `json:"page"`
	PageSize    int            `json:"pageSize"`
	Columns     []string       `json:"columns"`
	Records     []mrqRecordRow `json:"records"`
}

var mrqScopeOrder = []string{"Massa", "Tekanan", "Gaya", "Volume", "Torsi", "Densitas", "Flow", "Lainnya"}

func mrqScope(catalogue string) string {
	s := strings.ToLower(catalogue)
	switch {
	case strings.Contains(s, "flowmeter"), strings.Contains(s, "flow meter"), strings.Contains(s, "ventilator"):
		return "Flow"
	case strings.Contains(s, "hidrometer"), strings.Contains(s, "density"):
		return "Densitas"
	case strings.Contains(s, "torque"), strings.Contains(s, "torsi"):
		return "Torsi"
	case strings.Contains(s, "pipet"), strings.Contains(s, "buret"), strings.Contains(s, "labu ukur"), strings.Contains(s, "gelas ukur"), strings.Contains(s, "infusion"):
		return "Volume"
	case strings.Contains(s, "load cell"), strings.Contains(s, "testing machine"), strings.Contains(s, "proving ring"):
		return "Gaya"
	case strings.Contains(s, "pressure"):
		return "Tekanan"
	case strings.Contains(s, "timbangan"), strings.Contains(s, "dwt"):
		return "Massa"
	default:
		return "Lainnya"
	}
}

// Pass 1 checks explicit province names in the address so street names such as
// "Jl. Sumatra ... Surabaya, Jawa Timur" resolve to Jawa Timur first.
var mrqExplicitProvinceAliases = []struct {
	Name  string
	Terms []string
}{
	{"Kepulauan Riau", []string{"kepulauan riau", "kepri"}},
	{"DKI Jakarta", []string{"dki jakarta", "daerah khusus ibukota jakarta", "jakarta selatan", "jakarta barat", "jakarta timur", "jakarta pusat", "jakarta utara", "south jakarta", "north jakarta", "west jakarta", "east jakarta", "central jakarta"}},
	{"DI Yogyakarta", []string{"di yogyakarta", "d.i. yogyakarta", "daerah istimewa yogyakarta"}},
	{"Sumatera Utara", []string{"sumatera utara", "sumatra utara"}},
	{"Sumatera Barat", []string{"sumatera barat", "sumatra barat"}},
	{"Sumatera Selatan", []string{"sumatera selatan", "sumatra selatan"}},
	{"Kalimantan Utara", []string{"kalimantan utara"}},
	{"Kalimantan Barat", []string{"kalimantan barat"}},
	{"Kalimantan Tengah", []string{"kalimantan tengah"}},
	{"Kalimantan Selatan", []string{"kalimantan selatan"}},
	{"Kalimantan Timur", []string{"kalimantan timur"}},
	{"Sulawesi Utara", []string{"sulawesi utara"}},
	{"Sulawesi Tengah", []string{"sulawesi tengah"}},
	{"Sulawesi Selatan", []string{"sulawesi selatan"}},
	{"Sulawesi Tenggara", []string{"sulawesi tenggara"}},
	{"Sulawesi Barat", []string{"sulawesi barat"}},
	{"Nusa Tenggara Barat", []string{"nusa tenggara barat", "ntb"}},
	{"Nusa Tenggara Timur", []string{"nusa tenggara timur", "ntt"}},
	{"Papua Barat Daya", []string{"papua barat daya"}},
	{"Papua Pegunungan", []string{"papua pegunungan"}},
	{"Papua Selatan", []string{"papua selatan"}},
	{"Papua Tengah", []string{"papua tengah"}},
	{"Papua Barat", []string{"papua barat"}},
	{"Jawa Barat", []string{"jawa barat", "west java"}},
	{"Jawa Tengah", []string{"jawa tengah", "jawatengah", "central java"}},
	{"Jawa Timur", []string{"jawa timur", "east java"}},
	{"Banten", []string{"banten"}},
	{"Bali", []string{"provinsi bali", "bali"}},
	{"Aceh", []string{"provinsi aceh", "banda aceh", "aceh"}},
	{"Bengkulu", []string{"provinsi bengkulu", "bengkulu"}},
	{"Gorontalo", []string{"provinsi gorontalo", "gorontalo"}},
	{"Jambi", []string{"provinsi jambi", "jambi"}},
	{"Lampung", []string{"provinsi lampung", "lampung selatan", "bandar lampung", "lampung"}},
	{"Riau", []string{"provinsi riau", "kab. indragiri", "indragiri hilir"}},
	{"Bangka Belitung", []string{"bangka belitung"}},
	{"Maluku Utara", []string{"maluku utara"}},
	{"Maluku", []string{"provinsi maluku"}},
	{"Papua", []string{"provinsi papua"}},
}

// Pass 2 maps unambiguous Indonesian cities, regencies, and industrial estates
// when the address omits the word "Provinsi".
var mrqCityProvinceAliases = []struct {
	Name  string
	Terms []string
}{
	{"Kepulauan Riau", []string{"batam", "bintan", "tanjungpinang", "karimun"}},
	{"DKI Jakarta", []string{"ciracas", "pasar rebo", "ps. rebo", "percetakan negara", "abdul muis", "pluit", "pantai indah kapuk", "kapuk muara", "kemayoran", "menteng", "kebon jeruk", "kebayoran", "lenteng agung", "tebet", "pulogadung", "pulo gebang", "cakung", "penjaringan", "mampang", "kelapa gading", "ancol", "kembangan", "palmerah", "jakarta"}},
	{"Banten", []string{"tangerang selatan", "tangsel", "kota tangerang", "kab. tangerang", "tangerang", "serpong", "bj habibie", "b.j. habibie", "bj haibie", "puspiptek", "puspitek", "soekarno hatta", "cilegon", "serang", "cisauk", "jatiuwung", "snsu biologi", "snsu bsn", "snsu massa", "snsu kimia", "snsu panjang", "snsu suhu"}},
	{"Jawa Barat", []string{"kota bekasi", "kab. bekasi", "kabupaten bekasi", "bekasi", "cikarang", "cibitung", "jababeka", "deltamas", "delta silicon", "lippo cikarang", "bandung barat", "kota bandung", "bandung", "kopo mas", "kopomas", "pasir kaliki", "pasirkaliki", "sangkuriang", "dago", "cimahi", "padalarang", "batujajar", "kota bogor", "kab. bogor", "kabupaten bogor", "bogor", "citeureup", "cileungsi", "gunung putri", "gunung sindur", "tajurhalang", "tanjunghalang", "kota depok", "depok", "cimanggis", "universitas indonesia", "karawang", "cikampek", "indotaisei", "sumedang", "rancaekek", "iwaki glass", "purwakarta", "subang", "cirebon", "sukabumi", "tasikmalaya", "garut"}},
	{"Jawa Tengah", []string{"kota semarang", "semarang", "srondol", "banyumanik", "gaharu barat dalam", "surakarta", "solo", "karanganyar", "kendal", "kaliwungu", "magelang", "pekalongan", "tegal", "cilacap", "kudus", "jepara", "purwokerto"}},
	{"DI Yogyakarta", []string{"yogyakarta", "jogja", "bantul", "sleman", "kulon progo", "gunungkidul", "kaliurang", "sokonandi", "umbulharjo"}},
	{"Jawa Timur", []string{"kota surabaya", "surabaya", "wonocolo", "tandes", "karangmenjangan", "gresik", "sidoarjo", "kahuripan nirwana", "mojokerto", "malang", "pasuruan", "probolinggo", "kediri", "jember", "banyuwangi", "lamongan", "tuban"}},
	{"Sumatera Utara", []string{"kota medan", "medan", "deli serdang", "binjai", "pematangsiantar"}},
	{"Sumatera Barat", []string{"kota padang", "padang", "bukittinggi"}},
	{"Sumatera Selatan", []string{"kota palembang", "palembang", "muara enim", "banyuasin"}},
	{"Riau", []string{"pekanbaru", "dumai", "siak", "kampar", "bengkalis", "riau"}},
	{"Lampung", []string{"natar", "metro"}},
	{"Kalimantan Selatan", []string{"banjarbaru", "banjarmasin", "tabalong", "tanah bumbu"}},
	{"Kalimantan Timur", []string{"samarinda", "balikpapan", "bontang", "kutai"}},
	{"Kalimantan Barat", []string{"pontianak", "kubu raya", "singkawang"}},
	{"Kalimantan Tengah", []string{"palangkaraya", "palangka raya", "kotawaringin"}},
	{"Kalimantan Utara", []string{"tarakan", "bulungan"}},
	{"Sulawesi Selatan", []string{"makassar", "maros", "gowa", "parepare"}},
	{"Sulawesi Tengah", []string{"morowali", "palu", "poso", "bangga"}},
	{"Sulawesi Utara", []string{"manado", "bitung", "minahasa"}},
	{"Sulawesi Tenggara", []string{"kendari", "kolaka", "konawe"}},
	{"Sulawesi Barat", []string{"mamuju"}},
	{"Bali", []string{"denpasar", "badung", "gianyar", "tabanan"}},
	{"Nusa Tenggara Barat", []string{"mataram", "lombok", "sumbawa"}},
	{"Nusa Tenggara Timur", []string{"kupang"}},
	{"Bangka Belitung", []string{"pangkalpinang", "bangka", "belitung"}},
	{"Maluku Utara", []string{"ternate", "tidore", "halmahera"}},
	{"Maluku", []string{"ambon", "maluku"}},
	{"Papua Barat Daya", []string{"sorong"}},
	{"Papua Barat", []string{"manokwari", "fakfak", "bintuni"}},
	{"Papua Tengah", []string{"timika", "mimika", "nabire"}},
	{"Papua Pegunungan", []string{"wamena", "jayawijaya"}},
	{"Papua Selatan", []string{"merauke"}},
	{"Papua", []string{"jayapura", "papua"}},
}

func mrqProvince(address string) string {
	s := strings.ToLower(strings.TrimSpace(address))
	if s == "" {
		return ""
	}
	for _, province := range mrqExplicitProvinceAliases {
		for _, alias := range province.Terms {
			if strings.Contains(s, alias) {
				return province.Name
			}
		}
	}
	for _, province := range mrqCityProvinceAliases {
		for _, alias := range province.Terms {
			if strings.Contains(s, alias) {
				return province.Name
			}
		}
	}
	return ""
}

func mrqRelationLabel(code string) string {
	switch strings.TrimSpace(code) {
	case "E":
		return "Eksternal"
	case "I", "IL", "AL":
		return "Internal/antar lab"
	default:
		return "Tidak diketahui"
	}
}

func mrqValues(values map[string]int64, limit int) []mrqValue {
	items := make([]mrqValue, 0, len(values))
	for name, value := range values {
		if value > 0 {
			items = append(items, mrqValue{Name: name, Value: value})
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Value == items[j].Value {
			return items[i].Name < items[j].Name
		}
		return items[i].Value > items[j].Value
	})
	if limit > 0 && len(items) > limit {
		return items[:limit]
	}
	return items
}

func mrqOrderedScopes(values map[string]int64) []mrqValue {
	items := make([]mrqValue, 0, len(mrqScopeOrder))
	for _, scope := range mrqScopeOrder {
		items = append(items, mrqValue{Name: scope, Value: values[scope]})
	}
	return items
}

func mrqPeople(values map[string]*mrqPerson) []mrqPerson {
	items := make([]mrqPerson, 0, len(values))
	for _, item := range values {
		items = append(items, *item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Total == items[j].Total {
			return items[i].Name < items[j].Name
		}
		return items[i].Total > items[j].Total
	})
	return items
}

func mrqMaxDate(current string, date time.Time) string {
	s := date.Format("2006-01-02")
	if s > current {
		return s
	}
	return current
}

func mrqFormatDate(day time.Time) string {
	if day.IsZero() {
		return "–"
	}
	return day.Format("2006-01-02")
}

func mrqFormatRupiah(amount int64) string {
	s := strconv.FormatInt(amount, 10)
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	return "Rp " + string(out)
}

func mrqMatchesQuery(q string, values ...string) bool {
	if q == "" {
		return true
	}
	for _, v := range values {
		if strings.Contains(strings.ToLower(v), q) {
			return true
		}
	}
	return false
}

func mrqPaginate(rows []mrqRecordRow, page, pageSize int, columns []string, totalAmount int64) mrqRecordResponse {
	if page < 1 {
		page = 1
	}
	total := len(rows)
	startIdx := (page - 1) * pageSize
	if startIdx > total {
		startIdx = total
	}
	endIdx := startIdx + pageSize
	if endIdx > total {
		endIdx = total
	}
	return mrqRecordResponse{
		Total:       total,
		TotalAmount: totalAmount,
		Page:        page,
		PageSize:    pageSize,
		Columns:     columns,
		Records:     rows[startIdx:endIdx],
	}
}

func (api *spartaAPI) mrqDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	const start, end = "2026-01-01", "2027-01-01"
	catalogueScopes, err := api.mrqCatalogueScopes(r.Context())
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Pemetaan sublingkup belum tersedia"})
		return
	}
	data := mrqDashboardData{
		Year: 2026, CustomerTypes: map[string]map[string]int64{},
		ScopeBasis:    "Pemetaan katalog berdasarkan ID sumber; Lainnya mencakup belum terpetakan atau ambigu",
		RequestStatus: []mrqValue{}, RequestByScope: []mrqValue{}, CertificateByScope: []mrqValue{},
		CertificateScopeMonth: []mrqScopeMonth{}, InsituByScope: []mrqValue{},
		PaidBillingByScope: []mrqValue{}, TopPaidCustomers: []mrqValue{},
		TopOrderCustomers: []mrqValue{}, OrdersByProvince: []mrqValue{},
		Executors: []mrqPerson{}, Supervisors: []mrqPerson{},
	}
	requestScopes, statuses, insitu, orderCustomers, provinces := map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}
	rows, err := api.db.Query(r.Context(), `SELECT p.tanggal_daftar,COALESCE(k.nama,''),COALESCE(p.status_analitik,'tidak_diketahui'),
		COALESCE(p.nama_pemilik,''),COALESCE(p.alamat_pemilik,''),p.insitu,COALESCE(p.katalog_layanan_id::text,''),COALESCE(p.nomor_pesanan,'')
		FROM sparta_permohonan_aktif p LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id
		WHERE p.bidang_sumber='massa' AND p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber
		AND p.tanggal_daftar >= $1::date AND p.tanggal_daftar < $2::date`, start, end)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data permohonan belum tersedia"})
		return
	}
	for rows.Next() {
		var day time.Time
		var catalogue, status, customer, address, catalogueID, orderNo string
		var onsite sql.NullBool
		if err = rows.Scan(&day, &catalogue, &status, &customer, &address, &onsite, &catalogueID, &orderNo); err != nil {
			break
		}
		scope := mrqCatalogueScope(catalogueScopes, catalogueID)
		data.RequestTotal++
		data.RequestMonthly[int(day.Month())-1]++
		data.RequestThrough = mrqMaxDate(data.RequestThrough, day)
		requestScopes[scope]++
		statuses[status]++
		if onsite.Valid {
			data.InsituKnown++
			if onsite.Bool {
				insitu[scope]++
			}
		}
		if customer = rankingCustomer(customer); customer != "" && externalOrderCustomer(orderNo) {
			orderCustomers[customer]++
		}
		if province := mrqProvince(address + " " + customer); province != "" {
			provinces[province]++
			data.ProvinceKnown++
		} else {
			data.ProvinceUnknown++
		}
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data permohonan belum tersedia"})
		return
	}
	data.RequestByScope = mrqOrderedScopes(requestScopes)
	data.RequestStatus = mrqValues(statuses, 0)
	data.InsituByScope = mrqOrderedScopes(insitu)
	data.TopOrderCustomers = mrqValues(orderCustomers, 10)
	data.OrdersByProvince = mrqValues(provinces, 0)

	certificateScopes := map[string]int64{}
	monthlyScopes := map[string][12]int64{}
	rows, err = api.db.Query(r.Context(), `SELECT c.tanggal_pengesahan,COALESCE(k.nama,''),COALESCE(c.kode_relasi_pelanggan,''),COALESCE(p.katalog_layanan_id::text,'')
		FROM fakta_sertifikat c JOIN sparta_permohonan_aktif p ON p.id=c.permohonan_id
		LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id
		WHERE c.bidang_pengukuran='massa'
		AND c.tanggal_pengesahan >= $1::date AND c.tanggal_pengesahan < $2::date`, start, end)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data sertifikat belum tersedia"})
		return
	}
	for rows.Next() {
		var day time.Time
		var catalogue, relation, catalogueID string
		if err = rows.Scan(&day, &catalogue, &relation, &catalogueID); err != nil {
			break
		}
		scope := mrqCatalogueScope(catalogueScopes, catalogueID)
		month := int(day.Month()) - 1
		data.CertificateTotal++
		data.CertificateMonthly[month]++
		data.CertificateThrough = mrqMaxDate(data.CertificateThrough, day)
		certificateScopes[scope]++
		arr := monthlyScopes[scope]
		arr[month]++
		monthlyScopes[scope] = arr
		if data.CustomerTypes[scope] == nil {
			data.CustomerTypes[scope] = map[string]int64{}
		}
		data.CustomerTypes[scope][mrqRelationLabel(relation)]++
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data sertifikat belum tersedia"})
		return
	}
	data.CertificateByScope = mrqOrderedScopes(certificateScopes)
	for _, scope := range mrqScopeOrder {
		data.CertificateScopeMonth = append(data.CertificateScopeMonth, mrqScopeMonth{Name: scope, Months: monthlyScopes[scope]})
	}

	paidScopes := map[string]int64{}
	paidAttributions := map[string]mrqBillingAttribution{}
	seenBilling := map[string]bool{}
	rows, err = api.db.Query(r.Context(), `SELECT a.id_sumber,COALESCE(a.kode_tagihan,''),a.jumlah_rupiah,
		COALESCE(k.nama,''),COALESCE(p.nama_pemilik,''),a.tanggal_bayar,COALESCE(p.katalog_layanan_id::text,''),COALESCE(p.nomor_pesanan,'')
		FROM sparta_aktivitas_aktif a JOIN sparta_permohonan_aktif p ON p.id=a.permohonan_id
		LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id
		WHERE a.jenis='tagihan' AND NOT a.dihapus_di_sumber AND NOT p.dihapus_di_sumber
		AND p.bidang_sumber='massa' AND a.tanggal_bayar >= $1::date AND a.tanggal_bayar < $2::date
		AND a.jumlah_rupiah IS NOT NULL AND a.jumlah_rupiah > 0
		ORDER BY a.tanggal_bayar DESC, a.id_sumber ASC`, start, end)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data tagihan belum tersedia"})
		return
	}
	for rows.Next() {
		var sourceID, code, catalogue, customer, catalogueID, orderNo string
		var amount int64
		var day time.Time
		if err = rows.Scan(&sourceID, &code, &amount, &catalogue, &customer, &day, &catalogueID, &orderNo); err != nil {
			break
		}
		key := code
		if key == "" {
			key = "row:" + sourceID
		}
		observeBillingCustomer(paidAttributions, key, customer, orderNo, amount)
		if seenBilling[key] {
			continue
		}
		seenBilling[key] = true
		data.PaidBillingCount++
		data.PaidBillingTotal += amount
		paidScopes[mrqCatalogueScope(catalogueScopes, catalogueID)] += amount
		data.ActivityThrough = mrqMaxDate(data.ActivityThrough, day)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data tagihan belum tersedia"})
		return
	}
	data.PaidBillingByScope = mrqOrderedScopes(paidScopes)
	paidCustomers, coverage := summarizeBillingCustomers(paidAttributions)
	data.PaidCustomerCoverage = coverage
	data.TopPaidCustomers = mrqValues(paidCustomers, 10)

	executors, supervisors := map[string]*mrqPerson{}, map[string]*mrqPerson{}
	rows, err = api.db.Query(r.Context(), `SELECT a.jenis,COALESCE(a.nama_aktor,''),a.tanggal_kejadian
		FROM sparta_aktivitas_aktif a JOIN sparta_permohonan_aktif p ON p.id=a.permohonan_id
		WHERE a.jenis IN ('pelaksana','penyelia') AND NOT a.dihapus_di_sumber AND NOT p.dihapus_di_sumber
		AND p.bidang_sumber='massa' AND a.tanggal_kejadian >= $1::date AND a.tanggal_kejadian < $2::date`, start, end)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data petugas belum tersedia"})
		return
	}
	for rows.Next() {
		var kind, name string
		var day time.Time
		if err = rows.Scan(&kind, &name, &day); err != nil {
			break
		}
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		people := executors
		if kind == "penyelia" {
			people = supervisors
		}
		item := people[name]
		if item == nil {
			item = &mrqPerson{Name: name}
			people[name] = item
		}
		item.Total++
		item.Quarterly[(int(day.Month())-1)/3]++
		data.ActivityThrough = mrqMaxDate(data.ActivityThrough, day)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data petugas belum tersedia"})
		return
	}
	data.Executors, data.Supervisors = mrqPeople(executors), mrqPeople(supervisors)
	writeJSON(w, http.StatusOK, data)
}

func (api *spartaAPI) mrqDashboardRecords(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	const start, end = "2026-01-01", "2027-01-01"
	catalogueScopes, mappingErr := api.mrqCatalogueScopes(r.Context())
	if mappingErr != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Pemetaan sublingkup belum tersedia"})
		return
	}
	pageSize := recordPageSize(r)
	metric := strings.TrimSpace(r.URL.Query().Get("metric"))
	scopeFilter := strings.TrimSpace(r.URL.Query().Get("scope"))
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	relationFilter := strings.TrimSpace(r.URL.Query().Get("relation"))
	customerFilter := strings.TrimSpace(r.URL.Query().Get("customer"))
	provinceFilter := strings.TrimSpace(r.URL.Query().Get("province"))
	actorFilter := strings.TrimSpace(r.URL.Query().Get("actor"))
	queryFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	monthFilter, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("month")))
	quarterFilter, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("quarter")))
	page, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("page")))
	if page < 1 {
		page = 1
	}

	switch metric {
	case "requests", "insitu":
		rows, err := api.db.Query(r.Context(), `SELECT p.id_sumber,COALESCE(p.nomor_pesanan,'–'),
			COALESCE(k.nama,''),COALESCE(p.nama_alat,''),COALESCE(p.merek,''),COALESCE(p.model,''),
			COALESCE(p.nomor_seri,''),COALESCE(p.nama_pemilik,''),COALESCE(p.alamat_pemilik,''),
			COALESCE(p.status_analitik,'tidak_diketahui'),COALESCE(p.status_sumber,''),
			p.tanggal_daftar,p.target_selesai,COALESCE(p.nomor_sertifikat_sumber,''),p.insitu,COALESCE(p.katalog_layanan_id::text,'')
			FROM sparta_permohonan_aktif p LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id
			WHERE p.bidang_sumber='massa' AND p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber
			AND p.tanggal_daftar >= $1::date AND p.tanggal_daftar < $2::date
			ORDER BY p.tanggal_daftar DESC, p.id_sumber DESC`, start, end)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian permohonan belum tersedia"})
			return
		}
		defer rows.Close()
		var list []mrqRecordRow
		for rows.Next() {
			var sourceID, orderNo, catalogue, instrument, brand, model, serial, customer, address, status, rawStatus, certNo, catalogueID string
			var regDate time.Time
			var targetDate sql.NullTime
			var onsite sql.NullBool
			if err := rows.Scan(&sourceID, &orderNo, &catalogue, &instrument, &brand, &model, &serial, &customer, &address, &status, &rawStatus, &regDate, &targetDate, &certNo, &onsite, &catalogueID); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian permohonan belum tersedia"})
				return
			}
			if metric == "insitu" && (!onsite.Valid || !onsite.Bool) {
				continue
			}
			if (r.URL.Query().Get("chartId") == "mrq-order-customers" || r.URL.Query().Get("externalOnly") == "true") && !externalOrderCustomer(orderNo) {
				continue
			}
			scope := mrqCatalogueScope(catalogueScopes, catalogueID)
			if scopeFilter != "" && scope != scopeFilter {
				continue
			}
			if statusFilter != "" && status != statusFilter {
				continue
			}
			if monthFilter >= 1 && monthFilter <= 12 && int(regDate.Month()) != monthFilter {
				continue
			}
			trimmedCustomer := rankingCustomer(customer)
			if r.URL.Query().Get("chartId") == "mrq-order-customers" && trimmedCustomer == "" {
				continue
			}
			if customerFilter != "" && trimmedCustomer != customerFilter {
				continue
			}
			prov := mrqProvince(address + " " + trimmedCustomer)
			provDisplay := prov
			if provDisplay == "" {
				provDisplay = "Belum terpetakan"
			}
			if provinceFilter != "" && provDisplay != provinceFilter {
				continue
			}
			serviceLabel := catalogue
			if serviceLabel == "" {
				serviceLabel = instrument
			}
			if !mrqMatchesQuery(queryFilter, sourceID, orderNo, scope, serviceLabel, instrument, trimmedCustomer, address, provDisplay, status, certNo, mrqFormatDate(regDate)) {
				continue
			}
			targetStr := "–"
			if targetDate.Valid {
				targetStr = mrqFormatDate(targetDate.Time)
			}
			insituStr := "Tidak ditandai"
			if onsite.Valid && onsite.Bool {
				insituStr = "Ya (Insitu)"
			}
			list = append(list, mrqRecordRow{
				ID:          "permohonan:" + sourceID,
				SourceTable: "permohonan_layanan",
				SourceID:    sourceID,
				Cells: []string{
					orderNo,
					scope,
					serviceLabel,
					trimmedCustomer,
					provDisplay,
					mrqFormatDate(regDate),
					status,
				},
				Details: []mrqField{
					{"No. Order", orderNo},
					{"ID Permohonan (SPARTA)", sourceID},
					{"Sublingkup MRQ", scope},
					{"Layanan Katalog", catalogue},
					{"Nama Alat pada Sertifikat", instrument},
					{"Merek / Model", strings.TrimSpace(brand + " / " + model)},
					{"Nomor Seri", serial},
					{"Nama Pemilik", trimmedCustomer},
					{"Provinsi Terpetakan", provDisplay},
					{"Alamat Pemilik", address},
					{"Tanggal Daftar", mrqFormatDate(regDate)},
					{"Target Selesai", targetStr},
					{"Status Analitik", status},
					{"Status Sumber SPARTA", rawStatus},
					{"Penanda Insitu", insituStr},
					{"No. Sertifikat Terkait", certNo},
				},
			})
		}
		if rows.Err() != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian permohonan belum tersedia"})
			return
		}
		columns := []string{"No. Order", "Sublingkup", "Layanan / Alat", "Pelanggan", "Provinsi", "Tgl Daftar", "Status"}
		writeJSON(w, http.StatusOK, mrqPaginate(list, page, pageSize, columns, 0))

	case "certificates":
		rows, err := api.db.Query(r.Context(), `SELECT c.nomor_sertifikat,COALESCE(c.nomor_pesanan,p.nomor_pesanan,'–'),
			p.id_sumber,COALESCE(k.nama,''),COALESCE(p.nama_alat,''),COALESCE(p.merek,''),COALESCE(p.model,''),
			COALESCE(c.nama_pemilik,p.nama_pemilik,''),COALESCE(p.alamat_pemilik,''),
			COALESCE(c.kode_relasi_pelanggan,''),p.tanggal_daftar,c.tanggal_pengesahan,COALESCE(p.katalog_layanan_id::text,'')
			FROM fakta_sertifikat c JOIN sparta_permohonan_aktif p ON p.id=c.permohonan_id
			LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id
			WHERE c.bidang_pengukuran='massa'
			AND c.tanggal_pengesahan >= $1::date AND c.tanggal_pengesahan < $2::date
			ORDER BY c.tanggal_pengesahan DESC, c.nomor_sertifikat DESC`, start, end)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian sertifikat belum tersedia"})
			return
		}
		defer rows.Close()
		var list []mrqRecordRow
		for rows.Next() {
			var certNo, orderNo, reqID, catalogue, instrument, brand, model, customer, address, relation, catalogueID string
			var regDate sql.NullTime
			var authDate time.Time
			if err := rows.Scan(&certNo, &orderNo, &reqID, &catalogue, &instrument, &brand, &model, &customer, &address, &relation, &regDate, &authDate, &catalogueID); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian sertifikat belum tersedia"})
				return
			}
			scope := mrqCatalogueScope(catalogueScopes, catalogueID)
			if scopeFilter != "" && scope != scopeFilter {
				continue
			}
			if monthFilter >= 1 && monthFilter <= 12 && int(authDate.Month()) != monthFilter {
				continue
			}
			relLabel := mrqRelationLabel(relation)
			if relationFilter != "" && relLabel != relationFilter {
				continue
			}
			serviceLabel := catalogue
			if serviceLabel == "" {
				serviceLabel = instrument
			}
			regStr := "–"
			if regDate.Valid {
				regStr = mrqFormatDate(regDate.Time)
			}
			if !mrqMatchesQuery(queryFilter, certNo, orderNo, scope, serviceLabel, instrument, customer, relLabel, mrqFormatDate(authDate)) {
				continue
			}
			list = append(list, mrqRecordRow{
				ID:          "sertifikat:" + certNo,
				SourceTable: "fakta_sertifikat",
				SourceID:    certNo,
				Cells: []string{
					certNo,
					orderNo,
					scope,
					serviceLabel,
					customer,
					relLabel,
					mrqFormatDate(authDate),
				},
				Details: []mrqField{
					{"No. Sertifikat", certNo},
					{"No. Order", orderNo},
					{"ID Permohonan (SPARTA)", reqID},
					{"Sublingkup MRQ", scope},
					{"Layanan Katalog", catalogue},
					{"Nama Alat", instrument},
					{"Merek / Model", strings.TrimSpace(brand + " / " + model)},
					{"Nama Pemilik", customer},
					{"Alamat Pemilik", address},
					{"Jenis Pelanggan", relLabel},
					{"Tanggal Daftar", regStr},
					{"Tanggal Pengesahan", mrqFormatDate(authDate)},
				},
			})
		}
		if rows.Err() != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian sertifikat belum tersedia"})
			return
		}
		columns := []string{"No. Sertifikat", "No. Order", "Sublingkup", "Layanan / Alat", "Pelanggan", "Jenis Pelanggan", "Tgl Pengesahan"}
		writeJSON(w, http.StatusOK, mrqPaginate(list, page, pageSize, columns, 0))

	case "pnbp":
		ranking := r.URL.Query().Get("chartId") == "mrq-paid-customers" || r.URL.Query().Get("externalOnly") == "true"
		attributions := map[string]mrqBillingAttribution{}
		if ranking {
			var attributionErr error
			attributions, attributionErr = api.mrqBillingCustomerAttributions(r.Context(), start, end)
			if attributionErr != nil {
				writeJSON(w, 503, map[string]string{"error": "Atribusi pelanggan tagihan belum tersedia"})
				return
			}
		}
		rows, err := api.db.Query(r.Context(), `SELECT a.id_sumber,COALESCE(a.kode_tagihan,''),a.jumlah_rupiah,
			COALESCE(k.nama,''),COALESCE(p.nama_alat,''),COALESCE(p.nama_pemilik,''),
			COALESCE(p.nomor_pesanan,'–'),p.id_sumber,COALESCE(p.nomor_sertifikat_sumber,'–'),
			a.tanggal_kejadian,a.tanggal_bayar,COALESCE(a.urutan_tagihan,1),COALESCE(p.katalog_layanan_id::text,'')
			FROM sparta_aktivitas_aktif a JOIN sparta_permohonan_aktif p ON p.id=a.permohonan_id
			LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id
			WHERE a.jenis='tagihan' AND NOT a.dihapus_di_sumber AND NOT p.dihapus_di_sumber
			AND p.bidang_sumber='massa' AND a.tanggal_bayar >= $1::date AND a.tanggal_bayar < $2::date
			AND a.jumlah_rupiah IS NOT NULL AND a.jumlah_rupiah > 0
			ORDER BY a.tanggal_bayar DESC, a.id_sumber ASC`, start, end)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian tagihan belum tersedia"})
			return
		}
		defer rows.Close()
		seenBilling := map[string]bool{}
		var list []mrqRecordRow
		var totalAmount int64
		for rows.Next() {
			var actID, billCode, catalogue, instrument, customer, orderNo, reqID, certNo, catalogueID string
			var amount int64
			var billDate sql.NullTime
			var paidDate time.Time
			var seq int
			if err := rows.Scan(&actID, &billCode, &amount, &catalogue, &instrument, &customer, &orderNo, &reqID, &certNo, &billDate, &paidDate, &seq, &catalogueID); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian tagihan belum tersedia"})
				return
			}
			key := billCode
			if key == "" {
				key = "row:" + actID
			}
			if seenBilling[key] {
				continue
			}
			seenBilling[key] = true
			if ranking && !attributions[key].Eligible {
				continue
			}
			scope := mrqCatalogueScope(catalogueScopes, catalogueID)
			if scopeFilter != "" && scope != scopeFilter {
				continue
			}
			trimmedCustomer := rankingCustomer(customer)
			if r.URL.Query().Get("chartId") == "mrq-paid-customers" && trimmedCustomer == "" {
				continue
			}
			if customerFilter != "" && trimmedCustomer != customerFilter {
				continue
			}
			displayCode := billCode
			if displayCode == "" {
				displayCode = "ID-" + actID
			}
			serviceLabel := catalogue
			if serviceLabel == "" {
				serviceLabel = instrument
			}
			amountStr := mrqFormatRupiah(amount)
			if !mrqMatchesQuery(queryFilter, displayCode, orderNo, scope, serviceLabel, trimmedCustomer, certNo, mrqFormatDate(paidDate), amountStr) {
				continue
			}
			totalAmount += amount
			billDateStr := "–"
			if billDate.Valid {
				billDateStr = mrqFormatDate(billDate.Time)
			}
			list = append(list, mrqRecordRow{
				ID:          "tagihan:" + key,
				SourceTable: "aktivitas_layanan",
				SourceID:    actID,
				Cells: []string{
					displayCode,
					orderNo,
					scope,
					serviceLabel,
					trimmedCustomer,
					mrqFormatDate(paidDate),
					amountStr,
				},
				Details: []mrqField{
					{"Kode Billing", displayCode},
					{"ID Aktivitas (SPARTA)", actID},
					{"No. Order", orderNo},
					{"ID Permohonan (SPARTA)", reqID},
					{"Sublingkup MRQ", scope},
					{"Layanan Katalog", catalogue},
					{"Nama Alat", instrument},
					{"Nama Pemilik", trimmedCustomer},
					{"Tagihan Ke", strconv.Itoa(seq)},
					{"Tanggal Tagih", billDateStr},
					{"Tanggal Bayar", mrqFormatDate(paidDate)},
					{"Nilai Tagihan", amountStr},
					{"No. Sertifikat Terkait", certNo},
				},
			})
		}
		if rows.Err() != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian tagihan belum tersedia"})
			return
		}
		columns := []string{"Kode Billing", "No. Order", "Sublingkup", "Layanan / Alat", "Pelanggan", "Tgl Bayar", "Nilai Tagihan"}
		writeJSON(w, http.StatusOK, mrqPaginate(list, page, pageSize, columns, totalAmount))

	case "executor", "supervisor":
		kind := "pelaksana"
		roleLabel := "Pelaksana"
		if metric == "supervisor" {
			kind = "penyelia"
			roleLabel = "Penyelia"
		}
		rows, err := api.db.Query(r.Context(), `SELECT a.id_sumber,COALESCE(a.nama_aktor,''),a.tanggal_kejadian,
			a.tanggal_mulai,a.tanggal_selesai,a.tanggal_laporan,
			COALESCE(p.nomor_pesanan,'–'),p.id_sumber,COALESCE(k.nama,''),COALESCE(p.nama_alat,''),
			COALESCE(p.nama_pemilik,''),COALESCE(p.nomor_sertifikat_sumber,'–'),COALESCE(p.katalog_layanan_id::text,'')
			FROM sparta_aktivitas_aktif a JOIN sparta_permohonan_aktif p ON p.id=a.permohonan_id
			LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id
			WHERE a.jenis=$1 AND NOT a.dihapus_di_sumber AND NOT p.dihapus_di_sumber
			AND p.bidang_sumber='massa' AND a.tanggal_kejadian >= $2::date AND a.tanggal_kejadian < $3::date
			ORDER BY a.tanggal_kejadian DESC, a.id_sumber DESC`, kind, start, end)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian aktivitas petugas belum tersedia"})
			return
		}
		defer rows.Close()
		var list []mrqRecordRow
		for rows.Next() {
			var actID, actor, orderNo, reqID, catalogue, instrument, customer, certNo, catalogueID string
			var eventDate time.Time
			var startDate, endDate, reportDate sql.NullTime
			if err := rows.Scan(&actID, &actor, &eventDate, &startDate, &endDate, &reportDate, &orderNo, &reqID, &catalogue, &instrument, &customer, &certNo, &catalogueID); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian aktivitas petugas belum tersedia"})
				return
			}
			actor = strings.TrimSpace(actor)
			if actor == "" {
				continue
			}
			if actorFilter != "" && actor != actorFilter {
				continue
			}
			qtr := (int(eventDate.Month())-1)/3 + 1
			if quarterFilter >= 1 && quarterFilter <= 4 && qtr != quarterFilter {
				continue
			}
			scope := mrqCatalogueScope(catalogueScopes, catalogueID)
			if scopeFilter != "" && scope != scopeFilter {
				continue
			}
			serviceLabel := catalogue
			if serviceLabel == "" {
				serviceLabel = instrument
			}
			qtrLabel := fmt.Sprintf("TW%d", qtr)
			if !mrqMatchesQuery(queryFilter, actor, roleLabel, qtrLabel, orderNo, scope, serviceLabel, customer, certNo, mrqFormatDate(eventDate)) {
				continue
			}
			startStr, endStr, reportStr := "–", "–", "–"
			if startDate.Valid {
				startStr = mrqFormatDate(startDate.Time)
			}
			if endDate.Valid {
				endStr = mrqFormatDate(endDate.Time)
			}
			if reportDate.Valid {
				reportStr = mrqFormatDate(reportDate.Time)
			}
			list = append(list, mrqRecordRow{
				ID:          kind + ":" + actID,
				SourceTable: "aktivitas_layanan",
				SourceID:    actID,
				Cells: []string{
					actor,
					roleLabel,
					mrqFormatDate(eventDate),
					qtrLabel,
					orderNo,
					scope,
					serviceLabel,
					customer,
				},
				Details: []mrqField{
					{"Nama Petugas", actor},
					{"Peran", roleLabel},
					{"ID Aktivitas (SPARTA)", actID},
					{"Tanggal Kegiatan", mrqFormatDate(eventDate)},
					{"Triwulan", qtrLabel},
					{"Tanggal Mulai", startStr},
					{"Tanggal Selesai", endStr},
					{"Tanggal Laporan", reportStr},
					{"No. Order", orderNo},
					{"ID Permohonan (SPARTA)", reqID},
					{"Sublingkup MRQ", scope},
					{"Layanan Katalog", catalogue},
					{"Nama Alat", instrument},
					{"Nama Pemilik", customer},
					{"No. Sertifikat Terkait", certNo},
				},
			})
		}
		if rows.Err() != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Rincian aktivitas petugas belum tersedia"})
			return
		}
		columns := []string{"Nama Petugas", "Peran", "Tgl Kegiatan", "Triwulan", "No. Order", "Sublingkup", "Layanan / Alat", "Pelanggan"}
		writeJSON(w, http.StatusOK, mrqPaginate(list, page, pageSize, columns, 0))

	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Jenis rincian MRQ tidak dikenali"})
	}
}

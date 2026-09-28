package portal

import (
	"database/sql"
	"net/http"
	"sort"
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
	TopOrderCustomers     []mrqValue                  `json:"topOrderCustomers"`
	ProvinceKnown         int64                       `json:"provinceKnown"`
	ProvinceUnknown       int64                       `json:"provinceUnknown"`
	OrdersByProvince      []mrqValue                  `json:"ordersByProvince"`
	Executors             []mrqPerson                 `json:"executors"`
	Supervisors           []mrqPerson                 `json:"supervisors"`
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

// Province is recognized only when the address explicitly names a province.
// Unknown addresses remain outside the mapped numerator.
var mrqProvinceAliases = []struct {
	Name  string
	Terms []string
}{
	{"Kepulauan Riau", []string{"kepulauan riau", "kepri"}},
	{"DKI Jakarta", []string{"dki jakarta", "jakarta"}},
	{"DI Yogyakarta", []string{"di yogyakarta", "d.i. yogyakarta", "yogyakarta"}},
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
	{"Jawa Barat", []string{"jawa barat"}},
	{"Jawa Tengah", []string{"jawa tengah"}},
	{"Jawa Timur", []string{"jawa timur"}},
	{"Banten", []string{"banten"}},
	{"Bali", []string{"bali"}},
	{"Aceh", []string{"aceh"}},
	{"Bengkulu", []string{"bengkulu"}},
	{"Gorontalo", []string{"gorontalo"}},
	{"Jambi", []string{"jambi"}},
	{"Lampung", []string{"lampung"}},
	{"Riau", []string{"riau"}},
	{"Bangka Belitung", []string{"bangka belitung"}},
	{"Maluku Utara", []string{"maluku utara"}},
	{"Maluku", []string{"maluku"}},
	{"Papua", []string{"papua"}},
}

func mrqProvince(address string) string {
	s := strings.ToLower(address)
	for _, province := range mrqProvinceAliases {
		for _, alias := range province.Terms {
			if strings.Contains(s, alias) {
				return province.Name
			}
		}
	}
	return ""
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

func (api *spartaAPI) mrqDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if _, err := api.currentUser(r.Context(), r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Silakan masuk"})
		return
	}
	const start, end = "2026-01-01", "2027-01-01"
	data := mrqDashboardData{
		Year: 2026, CustomerTypes: map[string]map[string]int64{},
		RequestStatus: []mrqValue{}, RequestByScope: []mrqValue{}, CertificateByScope: []mrqValue{},
		CertificateScopeMonth: []mrqScopeMonth{}, InsituByScope: []mrqValue{},
		PaidBillingByScope: []mrqValue{}, TopPaidCustomers: []mrqValue{},
		TopOrderCustomers: []mrqValue{}, OrdersByProvince: []mrqValue{},
		Executors: []mrqPerson{}, Supervisors: []mrqPerson{},
	}
	requestScopes, statuses, insitu, orderCustomers, provinces := map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}
	rows, err := api.db.Query(r.Context(), `SELECT p.tanggal_daftar,COALESCE(k.nama,''),COALESCE(p.status_analitik,'tidak_diketahui'),
		COALESCE(p.nama_pemilik,''),COALESCE(p.alamat_pemilik,''),p.insitu
		FROM permohonan_layanan p LEFT JOIN katalog_layanan k ON k.id=p.katalog_layanan_id
		WHERE p.bidang_sumber='massa' AND p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber
		AND p.tanggal_daftar >= $1::date AND p.tanggal_daftar < $2::date`, start, end)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data permohonan belum tersedia"})
		return
	}
	for rows.Next() {
		var day time.Time
		var catalogue, status, customer, address string
		var onsite sql.NullBool
		if err = rows.Scan(&day, &catalogue, &status, &customer, &address, &onsite); err != nil {
			break
		}
		scope := mrqScope(catalogue)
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
		if customer = strings.TrimSpace(customer); customer != "" {
			orderCustomers[customer]++
		}
		if province := mrqProvince(address); province != "" {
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
	rows, err = api.db.Query(r.Context(), `SELECT c.tanggal_pengesahan,COALESCE(k.nama,''),COALESCE(c.kode_relasi_pelanggan,'')
		FROM fakta_sertifikat c JOIN permohonan_layanan p ON p.id=c.permohonan_id
		LEFT JOIN katalog_layanan k ON k.id=p.katalog_layanan_id
		WHERE c.bidang_pengukuran='massa'
		AND c.tanggal_pengesahan >= $1::date AND c.tanggal_pengesahan < $2::date`, start, end)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data sertifikat belum tersedia"})
		return
	}
	for rows.Next() {
		var day time.Time
		var catalogue, relation string
		if err = rows.Scan(&day, &catalogue, &relation); err != nil {
			break
		}
		scope := mrqScope(catalogue)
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
		switch relation {
		case "E":
			data.CustomerTypes[scope]["Eksternal"]++
		case "IL", "AL":
			data.CustomerTypes[scope]["Internal/antar lab"]++
		default:
			data.CustomerTypes[scope]["Tidak diketahui"]++
		}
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

	paidScopes, paidCustomers := map[string]int64{}, map[string]int64{}
	seenBilling := map[string]bool{}
	rows, err = api.db.Query(r.Context(), `SELECT a.id_sumber,COALESCE(a.kode_tagihan,''),a.jumlah_rupiah,
		COALESCE(k.nama,''),COALESCE(p.nama_pemilik,''),a.tanggal_bayar
		FROM aktivitas_layanan a JOIN permohonan_layanan p ON p.id=a.permohonan_id
		LEFT JOIN katalog_layanan k ON k.id=p.katalog_layanan_id
		WHERE a.jenis='tagihan' AND NOT a.dihapus_di_sumber AND NOT p.dihapus_di_sumber
		AND p.bidang_sumber='massa' AND a.tanggal_bayar >= $1::date AND a.tanggal_bayar < $2::date
		AND a.jumlah_rupiah IS NOT NULL AND a.jumlah_rupiah > 0`, start, end)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Data tagihan belum tersedia"})
		return
	}
	for rows.Next() {
		var sourceID, code, catalogue, customer string
		var amount int64
		var day time.Time
		if err = rows.Scan(&sourceID, &code, &amount, &catalogue, &customer, &day); err != nil {
			break
		}
		key := code
		if key == "" {
			key = "row:" + sourceID
		}
		if seenBilling[key] {
			continue
		}
		seenBilling[key] = true
		data.PaidBillingCount++
		data.PaidBillingTotal += amount
		paidScopes[mrqScope(catalogue)] += amount
		if customer = strings.TrimSpace(customer); customer != "" {
			paidCustomers[customer] += amount
		}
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
	data.TopPaidCustomers = mrqValues(paidCustomers, 10)

	executors, supervisors := map[string]*mrqPerson{}, map[string]*mrqPerson{}
	rows, err = api.db.Query(r.Context(), `SELECT a.jenis,COALESCE(a.nama_aktor,''),a.tanggal_kejadian
		FROM aktivitas_layanan a JOIN permohonan_layanan p ON p.id=a.permohonan_id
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

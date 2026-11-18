package portal

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

const customerMetricPrefix = "customer-"

func isCustomerMetric(metric string) bool {
	switch metric {
	case "customer-orders", "customer-locations", "customer-certificates", "customer-frequency", "customer-contribution", "customer-price", "customer-government", "customer-billing":
		return true
	}
	return false
}

const serviceCustomerSQL = `WITH selected AS (
 SELECT p.*,count(*) FILTER(WHERE NULLIF(btrim(p.nomor_sertifikat_sumber),'') IS NOT NULL AND p.tanggal_pengesahan_sumber IS NOT NULL)
 OVER(PARTITION BY btrim(p.nomor_sertifikat_sumber)) certificate_occurrences
 FROM sparta_pelanggan_aktif p JOIN laboratorium l ON l.id=p.laboratorium_id
 WHERE p.sumber='SPARTA' AND p.jenis_layanan='kalibrasi' AND NOT p.dihapus_di_sumber
 AND l.kode='SNSU-MASSA' AND l.kode_direktorat='SNSU_MRB'
)
SELECT p.id::text,COALESCE(p.nomor_pesanan,''),COALESCE(btrim(p.nomor_sertifikat_sumber),''),
 COALESCE(p.nama_pemilik,''),COALESCE(p.alamat_pemilik,''),COALESCE(p.tanggal_daftar::text,''),
 COALESCE(p.tanggal_pengesahan_sumber::text,''),COALESCE(p.relasi_pelanggan_terpadu,''),
 p.tagihan_sertifikat,COALESCE(p.jenis_instansi_order,''),COALESCE(p.kategori_instansi_sertifikat,''),
 COALESCE(p.instansi_sertifikat,''),COALESCE(p.pemilik_master_sumber,''),COALESCE(p.alat_master_sumber,''),
 COALESCE(p.nama_master_pemilik,''),COALESCE(p.alamat_master_pemilik,''),COALESCE(p.provinsi_sumber,''),
 COALESCE(p.kota_sumber,''),COALESCE(p.penanda_internal_sumber,''),p.asal_klasifikasi_pelanggan,
 COALESCE(p.pelanggan_registration_row_id::text,''),COALESCE(p.pelanggan_equipment_row_id::text,''),
 COALESCE(p.pelanggan_owner_row_id::text,''),COALESCE(p.sertifikat_baris_sumber::text,''),p.certificate_occurrences
 FROM selected p
 WHERE ($2 OR (NULLIF(btrim(p.nomor_sertifikat_sumber),'') IS NOT NULL AND p.tanggal_pengesahan_sumber IS NOT NULL))
 AND ($1=0 OR ((CASE WHEN $2 THEN p.tanggal_daftar ELSE p.tanggal_pengesahan_sumber END)>=make_date(NULLIF($1,0),1,1)
 AND (CASE WHEN $2 THEN p.tanggal_daftar ELSE p.tanggal_pengesahan_sumber END)<make_date(NULLIF($1,0)+1,1,1)))
 ORDER BY p.id`

type serviceCustomer struct {
	ID, Order, Certificate, Owner, Address, Registered, Authorized, Relation string
	Amount                                                                   *int64
	OrderCategory, CertificateCategory, Agency, OwnerKey, InstrumentKey      string
	MasterOwner, MasterAddress, Province, City, Internal, Classification     string
	RegistrationRow, EquipmentRow, OwnerRow, CertificateRow                  string
}

type customerReview struct {
	Records          int    `json:"records"`
	NamesPerYear     int    `json:"namesPerYear"`
	OwnerMissing     int    `json:"ownerMissing"`
	AddressMissing   int    `json:"addressMissing"`
	PriceKnown       int    `json:"priceKnown"`
	PriceMissing     int    `json:"priceMissing"`
	UnknownRelation  int    `json:"unknownRelation"`
	UnmappedProvince int    `json:"unmappedProvince"`
	Basis            string `json:"basis"`
}

func customerRelation(code string) string {
	switch code {
	case "E":
		return "Eksternal"
	case "I", "IL", "AL":
		return "Internal/antar lab"
	default:
		return "Tidak diketahui"
	}
}

func (c serviceCustomer) category() string {
	if c.OrderCategory != "" {
		return c.OrderCategory
	}
	return c.CertificateCategory
}

func (c serviceCustomer) government() bool {
	return c.OrderCategory == "Pemerintah" || isRecapGovernment(recapCertificate{Agency: c.Agency, Category: c.CertificateCategory})
}

func (c serviceCustomer) agency() string {
	if c.Agency != "" {
		return c.Agency
	}
	if c.OrderCategory == "Pemerintah" && c.Owner != "" {
		return c.Owner
	}
	return "Instansi belum diisi"
}

func customerEvidence(c serviceCustomer) map[string]string {
	return map[string]string{"ID Permohonan": c.ID, "ID Master Pemilik (sumber)": c.OwnerKey,
		"ID Master Alat (sumber)": c.InstrumentKey, "Baris Pendaftaran": c.RegistrationRow, "Baris Pemilik pada Order": c.EquipmentRow,
		"Baris Master Pemilik": c.OwnerRow, "Baris Tagihan Sertifikat": c.CertificateRow,
		"Nama pada Master Pemilik": c.MasterOwner, "Alamat pada Master Pemilik": c.MasterAddress,
		"Provinsi pada Order (sumber)": c.Province, "Kota pada Order (sumber)": c.City,
		"Penanda Internal (sumber)": c.Internal, "Sumber Asal Pelanggan": c.Classification,
		"Kategori Instansi pada Order": c.OrderCategory, "Kategori Instansi pada Sertifikat": c.CertificateCategory}
}

func (api *spartaAPI) customerTable(r *http.Request, year int, field string) (*tableData, int, error) {
	if directorateScope(r.Context()) == "SNSU_TK" {
		return nil, 403, fmt.Errorf("Pelanggan Massa berada di luar cakupan TK")
	}
	if field != "massa" {
		return nil, 400, fmt.Errorf("Pilih Lab Massa untuk pelanggan terpadu")
	}
	if err := validateCustomerTypeFilter(r.URL.Query()); err != nil {
		return nil, 400, err
	}
	resolver, err := api.serviceSubscopeResolver(r, "massa")
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, 400, err
		}
		return nil, 503, fmt.Errorf("Pemetaan pelanggan belum dapat dimuat")
	}
	metric := r.URL.Query().Get("metric")
	orders := metric == "customer-orders" || metric == "customer-locations"
	rows, err := api.db.Query(r.Context(), serviceCustomerSQL, year, orders)
	if err != nil {
		return nil, 503, fmt.Errorf("Data pelanggan layanan belum dapat dimuat")
	}
	defer rows.Close()
	items := []serviceCustomer{}
	seenCertificates := map[string]bool{}
	for rows.Next() {
		var c serviceCustomer
		var occurrences int
		if err := rows.Scan(&c.ID, &c.Order, &c.Certificate, &c.Owner, &c.Address, &c.Registered, &c.Authorized, &c.Relation, &c.Amount,
			&c.OrderCategory, &c.CertificateCategory, &c.Agency, &c.OwnerKey, &c.InstrumentKey, &c.MasterOwner, &c.MasterAddress,
			&c.Province, &c.City, &c.Internal, &c.Classification, &c.RegistrationRow, &c.EquipmentRow, &c.OwnerRow, &c.CertificateRow, &occurrences); err != nil {
			return nil, 503, fmt.Errorf("Data pelanggan layanan belum dapat dimuat")
		}
		if !resolver.Match("REQUEST", c.ID) {
			continue
		}
		day := c.Authorized
		if orders {
			day = c.Registered
		} else {
			if c.Certificate == "" || day == "" {
				continue
			}
			if occurrences > 1 || seenCertificates[c.Certificate] {
				return nil, 503, fmt.Errorf("Nomor sertifikat berulang perlu diperiksa")
			}
			seenCertificates[c.Certificate] = true
		}
		if day == "" || year != 0 && !strings.HasPrefix(day, strconv.Itoa(year)+"-") {
			continue
		}
		if choice := r.URL.Query().Get("customerType"); choice != "" && customerRelationType(customerRelation(c.Relation)) != choice {
			continue
		}
		items = append(items, c)
	}
	if rows.Err() != nil {
		return nil, 503, fmt.Errorf("Data pelanggan layanan belum dapat dimuat")
	}
	data := buildCustomerTable(items, metric, r.URL.Query().Get("value"))
	return data, 200, nil
}

func buildCustomerTable(items []serviceCustomer, metric, value string) *tableData {
	orders := metric == "customer-orders" || metric == "customer-locations"
	dateLabel := "Tanggal pengesahan"
	if orders {
		dateLabel = "Tanggal daftar"
	}
	data := newExplorationTable("Pelanggan layanan Massa", dateLabel,
		[]tableColumn{{"No. Sertifikat", "text"}, {"No. Order", "text"}, {"Nama Pemilik", "text"}, {"Alamat Pemilik", "text"},
			{"Jenis Pelanggan", "text"}, {"Instansi", "text"}, {"Kategori Instansi", "text"}, {"Tanggal Pengesahan", "date"},
			{"Nilai Tagihan", "currency"}, {"Rentang Tagihan", "text"}, {"Provinsi", "text"}, {"Tanggal Daftar", "date"}},
		[]string{"Jenis Pelanggan", "Nama Pemilik", "Instansi", "Kategori Instansi", "Rentang Tagihan", "Provinsi", "Tahun", "Bulan"})
	data.DateCol = 7
	data.SourceLabel = "SPARTA · pelanggan layanan terpadu"
	data.GrainNote = "Satu baris adalah satu sertifikat unik dengan tanggal pengesahan. Nama/alamat mengikuti catatan pada order; master disimpan untuk penelusuran. Tagihan kosong tetap belum tercatat."
	if orders {
		data.Columns = []tableColumn{{"No. Order", "text"}, {"Nama Pemilik", "text"}, {"Alamat Pemilik", "text"}, {"Jenis Pelanggan", "text"},
			{"Provinsi", "text"}, {"Tanggal Daftar", "date"}, {"No. Sertifikat", "text"}, {"Tanggal Pengesahan", "date"}}
		data.Groups = []string{"Nama Pemilik", "Jenis Pelanggan", "Provinsi", "Tahun", "Bulan"}
		data.DateCol = 5
		data.GrainNote = "Satu baris adalah satu permohonan menurut tanggal daftar, termasuk order tanpa nomor atau tanpa tanggal pengesahan. Provinsi dipetakan dari teks alamat; nilai wilayah sumber tetap ada pada rincian."
	}
	if metric == "customer-frequency" || metric == "customer-contribution" || metric == "customer-billing" {
		return buildCustomerGroups(items, metric, value)
	}
	for _, c := range items {
		if metric == "customer-government" && !c.government() {
			continue
		}
		province := mrqProvince(c.Address)
		if province == "" {
			province = "Belum terpetakan"
		}
		extras := customerEvidence(c)
		day, id := c.Authorized, "certificate:"
		var amount any
		priceBin := "Belum tercatat"
		if c.Amount != nil {
			amount = *c.Amount
			if i := recapBinIndex(certificatePriceBins(), float64(*c.Amount)); i >= 0 {
				priceBin = certificatePriceBins()[i].Label
			} else {
				priceBin = "Nilai di luar rentang"
			}
		}
		cells := []any{c.Certificate, c.Order, c.Owner, c.Address, customerRelation(c.Relation), c.agency(), c.category(), c.Authorized, amount, priceBin, province, c.Registered}
		if orders {
			day, id = c.Registered, "request:"
			cells = []any{c.Order, c.Owner, c.Address, customerRelation(c.Relation), province, c.Registered, c.Certificate, c.Authorized}
		}
		extras["Tahun"] = day[:4]
		addExplorationRow(data, id+c.ID, "permohonan_layanan", c.ID, day, cells, extras)
	}
	if value == "amount" && !orders {
		data.AmountCol = 8
	}
	return data
}

type customerGroup struct {
	ID, Owner, Year                                        string
	Count, Known, Missing, UnknownRelation, AddressMissing int
	Amount                                                 int64
	Certificates, Requests                                 []string
	Relations                                              map[string]bool
}

func buildCustomerGroups(items []serviceCustomer, metric, value string) *tableData {
	data := newExplorationTable("Pelanggan layanan Massa", "Tahun pengesahan sertifikat (agregat nama)",
		[]tableColumn{{"Nama Pemilik", "text"}, {"Tahun", "text"}, {"Jumlah Sertifikat", "number"}, {"Nilai Tagihan", "currency"},
			{"Kelompok Pelanggan", "text"}, {"Tagihan Terisi", "number"}, {"Tagihan Belum Tercatat", "number"}, {"Jenis Pelanggan", "text"}},
		[]string{"Kelompok Pelanggan", "Nama Pemilik", "Tahun", "Jenis Pelanggan"})
	data.SourceLabel = "SPARTA · pelanggan layanan terpadu"
	data.GrainNote = "Satu baris adalah satu nama pemilik dalam satu tahun pengesahan. Nama kosong dipisah per permohonan. Ini jumlah nama-tahun, bukan pemilik unik. Nilai tagihan menjumlahkan isian yang tersedia; jumlah yang belum tercatat tetap ditampilkan."
	groups := map[string]*customerGroup{}
	for _, c := range items {
		key := c.Authorized[:4] + "\x00" + strings.ToLower(strings.TrimSpace(c.Owner))
		if strings.TrimSpace(c.Owner) == "" {
			key += "\x00" + c.ID
		}
		g := groups[key]
		if g == nil {
			hash := sha256.Sum256([]byte("massa\x00" + key))
			g = &customerGroup{ID: fmt.Sprintf("service-customer:%x", hash), Owner: c.Owner, Year: c.Authorized[:4], Relations: map[string]bool{}}
			groups[key] = g
		}
		g.Count++
		if strings.TrimSpace(c.Address) == "" {
			g.AddressMissing++
		}
		if c.Amount != nil {
			g.Known++
			g.Amount += *c.Amount
		} else {
			g.Missing++
		}
		if customerRelation(c.Relation) == "Tidak diketahui" {
			g.UnknownRelation++
		}
		g.Certificates = append(g.Certificates, c.Certificate)
		g.Requests = append(g.Requests, c.ID)
		g.Relations[customerRelation(c.Relation)] = true
	}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		g := groups[key]
		sort.Strings(g.Certificates)
		sort.Strings(g.Requests)
		relation := "Beragam asal"
		if len(g.Relations) == 1 {
			for label := range g.Relations {
				relation = label
			}
		}
		label := "Belum tercatat"
		bins := frequencyBins("massa")
		number := float64(g.Count)
		if metric == "customer-contribution" {
			bins = contributionBins("massa")
			number = float64(g.Amount)
			if g.Missing > 0 {
				label = "Tagihan belum lengkap"
			} else if i := recapBinIndex(bins, number); i >= 0 {
				label = bins[i].Label
			} else {
				label = "Nilai tidak positif"
			}
		} else if i := recapBinIndex(bins, number); i >= 0 {
			label = bins[i].Label
		}
		var amount any
		if g.Known > 0 {
			amount = g.Amount
		}
		extras := map[string]string{"ID Permohonan Pembentuk": strings.Join(g.Requests, ", "), "Sertifikat pembentuk": strings.Join(g.Certificates, ", "),
			"Asal Pelanggan Belum Diketahui": strconv.Itoa(g.UnknownRelation), "Alamat Belum Tercatat": strconv.Itoa(g.AddressMissing)}
		addExplorationRow(data, g.ID, "agregat permohonan_layanan", g.ID, "", []any{g.Owner, g.Year, float64(g.Count), amount, label, float64(g.Known), float64(g.Missing), relation}, extras)
	}
	if value == "amount" {
		data.AmountCol = 3
	}
	return data
}

func summarizeCustomers(data *tableData, q url.Values) *customerReview {
	metric := q.Get("metric")
	if !isCustomerMetric(metric) {
		return nil
	}
	result := &customerReview{Basis: "Tanggal pengesahan"}
	orders := metric == "customer-orders" || metric == "customer-locations"
	if orders {
		result.Basis = "Tanggal daftar"
	}
	names := map[string]bool{}
	for _, row := range data.Records {
		owner := strings.TrimSpace(tableFacetValue(data, row, "Nama Pemilik"))
		year := tableFacetValue(data, row, "Tahun")
		if owner != "" {
			names[year+"\x00"+strings.ToLower(owner)] = true
		}
		if metric == "customer-frequency" || metric == "customer-contribution" || metric == "customer-billing" {
			result.Records += int(tableNumber(row.Cells[2]))
			result.PriceKnown += int(tableNumber(row.Cells[5]))
			result.PriceMissing += int(tableNumber(row.Cells[6]))
			if owner == "" {
				result.OwnerMissing += int(tableNumber(row.Cells[2]))
			}
			missing, _ := strconv.Atoi(tableFacetValue(data, row, "Alamat Belum Tercatat"))
			result.AddressMissing += missing
			unknown, _ := strconv.Atoi(tableFacetValue(data, row, "Asal Pelanggan Belum Diketahui"))
			result.UnknownRelation += unknown
		} else {
			result.Records++
			if tableFacetValue(data, row, "Provinsi") == "Belum terpetakan" {
				result.UnmappedProvince++
			}
			if owner == "" {
				result.OwnerMissing++
			}
			if strings.TrimSpace(tableFacetValue(data, row, "Alamat Pemilik")) == "" {
				result.AddressMissing++
			}
			if customerRelationType(tableFacetValue(data, row, "Jenis Pelanggan")) == "unknown" {
				result.UnknownRelation++
			}
			if !orders {
				if _, available := parseTableNumber(row.Cells[8]); available {
					result.PriceKnown++
				} else {
					result.PriceMissing++
				}
			}
		}
	}
	result.NamesPerYear = len(names)
	return result
}

func customerTableMetrics(data *tableData, q url.Values) []tableMetric {
	review := summarizeCustomers(data, q)
	label := "Sertifikat pembentuk"
	orders := q.Get("metric") == "customer-orders" || q.Get("metric") == "customer-locations"
	if orders {
		label = "Permohonan"
	}
	metrics := []tableMetric{{Label: label, Value: float64(review.Records)},
		{Label: "Nama per tahun", Value: float64(review.NamesPerYear)},
		{Label: "Asal pelanggan belum diketahui", Value: float64(review.UnknownRelation)}}
	if orders {
		metrics = append(metrics, tableMetric{Label: "Nama belum tercatat", Value: float64(review.OwnerMissing)},
			tableMetric{Label: "Alamat belum tercatat", Value: float64(review.AddressMissing)},
			tableMetric{Label: "Provinsi belum terpetakan", Value: float64(review.UnmappedProvince)})
	} else {
		metrics = append(metrics, tableMetric{Label: "Tagihan terisi", Value: float64(review.PriceKnown)},
			tableMetric{Label: "Tagihan belum tercatat", Value: float64(review.PriceMissing)})
	}
	return metrics
}

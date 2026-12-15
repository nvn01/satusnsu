package portal

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

type executiveAnnual struct {
	Year     int `json:"year"`
	MRB      int `json:"mrb"`
	TK       int `json:"tk"`
	Unmapped int `json:"unmapped"`
	Total    int `json:"total"`
}
type executiveCount struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}
type executiveDirectorate struct {
	Code          string  `json:"code"`
	Certificates  int     `json:"certificates"`
	Customers     int     `json:"customers"`
	Amount        float64 `json:"amount"`
	MissingAmount int     `json:"missingAmount"`
	Requests      int     `json:"requests"`
	Queue         int     `json:"queue"`
}
type executiveData struct {
	Scope          string                 `json:"scope"`
	Year           int                    `json:"year"`
	Cutoff         string                 `json:"cutoff"`
	QueueReference string                 `json:"queueReference"`
	Certificates   int                    `json:"certificates"`
	Customers      int                    `json:"customers"`
	Amount         float64                `json:"amount"`
	MissingAmount  int                    `json:"missingAmount"`
	Unmapped       int                    `json:"unmapped"`
	Requests       int                    `json:"requests"`
	Queue          int                    `json:"queue"`
	Annual         []executiveAnnual      `json:"annual"`
	Monthly        []executiveAnnual      `json:"monthly"`
	Directorates   []executiveDirectorate `json:"directorates"`
	Fields         []executiveCount       `json:"fields"`
	Relations      []executiveCount       `json:"relations"`
	Kinds          []executiveCount       `json:"kinds"`
	Notes          []string               `json:"notes"`
}

func executiveScopeLabel(code string) string {
	switch code {
	case "SNSU_MRB":
		return "SNSU MRB"
	case "SNSU_TK":
		return "SNSU TK"
	default:
		return "SNSU · MRB dan TK"
	}
}

func aggregateExecutive(items []reportCertificate, requests []explorationRequest, year int, scope, reference string) executiveData {
	return summarizeExecutive(items, executiveGroups(requests), year, scope, reference)
}

func summarizeExecutive(items []reportCertificate, requests []executiveRequests, year int, scope, reference string) executiveData {
	d := executiveData{Scope: executiveScopeLabel(scope), Year: year, QueueReference: reference, Annual: []executiveAnnual{}, Monthly: []executiveAnnual{}, Directorates: []executiveDirectorate{}, Fields: []executiveCount{}, Relations: []executiveCount{}, Kinds: []executiveCount{}, Notes: []string{
		"Sertifikat memakai tahun tanggal pengesahan; rekap pelanggan Rekap2 memakai tahun nomor sertifikat dan snapshot Juli 2026. Kedua kohort tidak dicampur.",
		"2026 adalah periode berjalan. Jangan membaca perbandingannya dengan tahun penuh sebagai pertumbuhan tahunan.",
		"Tagihan adalah nilai pada sertifikat, bukan penerimaan PNBP yang telah direkonsiliasi. Nilai yang kosong tidak dianggap nol.",
		"Pelanggan unik adalah nama pemilik eksternal (E), tanpa membedakan huruf besar/kecil. Total SNSU dideduplikasi lintas direktorat dan tidak menjumlahkan pelanggan MRB dan TK.",
		"Permohonan mengikuti tahun tanggal daftar atau tahun sumber bila tanggal kosong. Antrean adalah status diproses pada snapshot, bukan backlog real-time.",
		"Laporan tambahan SDM, IKU, kegiatan ilmiah, dan anggaran baru tersedia untuk MRB; belum dijadikan indikator gabungan SNSU/TK.",
	}}
	annual := map[int]*executiveAnnual{}
	monthly := map[int]*executiveAnnual{}
	directors := map[string]*executiveDirectorate{}
	owners := map[string]bool{}
	byDirectorOwners := map[string]map[string]bool{}
	fields, relations, kinds := map[string]int{}, map[string]int{}, map[string]int{}
	addCount := func(a *executiveAnnual, code string) {
		a.Total++
		switch code {
		case "SNSU_MRB":
			a.MRB++
		case "SNSU_TK":
			a.TK++
		default:
			a.Unmapped++
		}
	}
	director := func(code string) *executiveDirectorate {
		if code == "" {
			code = "Belum terpetakan"
		}
		if directors[code] == nil {
			directors[code] = &executiveDirectorate{Code: code}
			byDirectorOwners[code] = map[string]bool{}
		}
		return directors[code]
	}
	for _, item := range items {
		f := item.Fact
		if scope != "" && reportCertificateDirectorate(item) != scope {
			continue
		}
		date := textValue(f["tanggal_pengesahan"])
		if len(date) < 10 {
			continue
		}
		y, err := strconv.Atoi(date[:4])
		if err != nil {
			continue
		}
		if date > d.Cutoff {
			d.Cutoff = date[:10]
		}
		code := reportCertificateDirectorate(item)
		if annual[y] == nil {
			annual[y] = &executiveAnnual{Year: y}
		}
		addCount(annual[y], code)
		if year != 0 && y != year {
			continue
		}
		m, _ := strconv.Atoi(date[5:7])
		if monthly[m] == nil {
			monthly[m] = &executiveAnnual{Year: m}
		}
		addCount(monthly[m], code)
		g := director(code)
		g.Certificates++
		d.Certificates++
		if code == "" {
			d.Unmapped++
		}
		fields[explorationLabName(textValue(f["bidang_pengukuran"]))]++
		relation := map[string]string{"E": "Eksternal", "IL": "Internal laboratorium", "AL": "Antarlaboratorium"}[textValue(f["kode_relasi_pelanggan"])]
		if relation == "" {
			relation = "Belum diklasifikasi"
		}
		relations[relation]++
		if amount, ok := f["harga_tagihan_rupiah"].(float64); ok {
			g.Amount += amount
			d.Amount += amount
		} else {
			g.MissingAmount++
			d.MissingAmount++
		}
		if textValue(f["kode_relasi_pelanggan"]) == "E" {
			owner := strings.ToLower(strings.TrimSpace(textValue(f["nama_pemilik"])))
			if owner != "" {
				owners[owner] = true
				byDirectorOwners[g.Code][owner] = true
			}
		}
	}
	for _, p := range requests {
		if scope != "" && p.Directorate != scope {
			continue
		}
		if year != 0 && p.Year != year {
			continue
		}
		g := director(p.Directorate)
		g.Requests += p.Total
		d.Requests += p.Total
		kinds[serviceKindNames[p.Kind]] += p.Total
		g.Queue += p.Queue
		d.Queue += p.Queue
	}
	d.Customers = len(owners)
	years := []int{}
	for y := range annual {
		years = append(years, y)
	}
	sort.Ints(years)
	for _, y := range years {
		d.Annual = append(d.Annual, *annual[y])
	}
	for m := 1; m <= 12; m++ {
		a := monthly[m]
		if a == nil {
			a = &executiveAnnual{Year: m}
		}
		d.Monthly = append(d.Monthly, *a)
	}
	for _, code := range []string{"SNSU_MRB", "SNSU_TK", "Belum terpetakan"} {
		if scope != "" && code != scope {
			continue
		}
		g := directors[code]
		if g == nil {
			g = &executiveDirectorate{Code: code}
		}
		g.Customers = len(byDirectorOwners[code])
		d.Directorates = append(d.Directorates, *g)
	}
	counts := func(src map[string]int) []executiveCount {
		v := []executiveCount{}
		for label, n := range src {
			v = append(v, executiveCount{label, n})
		}
		sort.Slice(v, func(i, j int) bool {
			if v[i].Count == v[j].Count {
				return v[i].Label < v[j].Label
			}
			return v[i].Count > v[j].Count
		})
		return v
	}
	d.Fields = counts(fields)
	d.Relations = counts(relations)
	d.Kinds = counts(kinds)
	return d
}

func (api *spartaAPI) fetchExecutiveCertificates(ctx context.Context) ([]reportCertificate, error) {
	rows, err := api.db.Query(ctx, `SELECT tanggal_pengesahan::text,COALESCE(kode_direktorat::text,''),bidang_pengukuran,
  COALESCE(kode_relasi_pelanggan,''),COALESCE(nama_pemilik,''),harga_tagihan_rupiah::double precision
  ,COALESCE(`+certificateDirectorateSQL("f")+`,'')
  FROM fakta_sertifikat f WHERE `+certificateScopeSQL("f", 1)+` ORDER BY nomor_sertifikat`, directorateScope(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []reportCertificate{}
	for rows.Next() {
		var date, dir, field, relation, owner, resolved string
		var amount *float64
		if err := rows.Scan(&date, &dir, &field, &relation, &owner, &amount, &resolved); err != nil {
			return nil, err
		}
		f := map[string]any{"tanggal_pengesahan": date, "kode_direktorat": dir, "bidang_pengukuran": field, "kode_relasi_pelanggan": relation, "nama_pemilik": owner}
		if amount != nil {
			f["harga_tagihan_rupiah"] = *amount
		}
		result = append(result, reportCertificate{Fact: f, Directorate: resolved})
	}
	return result, rows.Err()
}
func executiveYear(r *http.Request) (int, error) {
	year := 2026
	var err error
	if r.URL.Query().Get("year") != "" {
		year, err = strconv.Atoi(r.URL.Query().Get("year"))
	}
	if err != nil || year < 2020 || year > 2026 {
		return 0, strconv.ErrSyntax
	}
	return year, nil
}
func (api *spartaAPI) executiveSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if status, err := api.authorizeExploration(r); err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	year, err := executiveYear(r)
	if r.URL.Query().Has("years") {
		year, err = 0, nil
	}
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "Tahun tidak valid"})
		return
	}
	items, err := api.fetchExecutiveCertificates(r.Context())
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Rekap sertifikat belum tersedia"})
		return
	}
	requests, reference, err := api.fetchExecutiveRequests(r.Context())
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Rekap permohonan belum tersedia"})
		return
	}
	if raw, ok := r.URL.Query()["years"]; ok {
		if len(raw) != 1 {
			writeJSON(w, 400, map[string]string{"error": "Pilihan tahun tidak valid"})
			return
		}
		data, err := aggregateExecutivePeriod(items, requests, raw[0], directorateScope(r.Context()), reference)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, data)
		return
	}
	writeJSON(w, 200, summarizeExecutive(items, requests, year, directorateScope(r.Context()), reference))
}

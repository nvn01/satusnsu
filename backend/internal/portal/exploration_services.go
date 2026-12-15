package portal

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

type explorationRequest struct {
	ID, SourceID, SourceTable, Kind, Field, Directorate, Order, Registration, Customer, Instrument, Parameter, Status, AnalyticalStatus string
	Registered, Started, Finished, Reported, Verified, CertificateDate                                                                  string
	Year                                                                                                                                int
	Address                                                                                                                             string
	Insitu                                                                                                                              *bool
	Manufacturer, Model, Serial, Certificate                                                                                            string
	CurrentSnapshot                                                                                                                     bool
	Supervised, HandedOver                                                                                                              string
}
type servicePoint struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}
type serviceDuration struct {
	Label  string  `json:"label"`
	Count  int     `json:"count"`
	Median float64 `json:"median"`
}

var serviceKindNames = map[string]string{"kalibrasi": "Kalibrasi", "bahan_acuan": "Bahan acuan", "uji_profisiensi": "Uji profisiensi", "pelatihan": "Pelatihan"}
var requestStatusNames = map[string]string{"bersertifikat": "Bersertifikat menurut SPARTA", "diproses": "Masih diproses", "menunggu_konfirmasi": "Menunggu konfirmasi", "ditolak": "Ditolak", "dibatalkan": "Dibatalkan", "tidak_diketahui": "Tidak diketahui"}

func explorationLabName(field string) string {
	if field == "" {
		return "Belum terpetakan"
	}
	if name, ok := explorationFieldNames[field]; ok {
		return name
	}
	return field
}

func sourceField(field string) string {
	switch field {
	case "kimia":
		return "metkim"
	case "tf":
		return "waktu&frekuensi"
	}
	return strings.ToLower(field)
}
func (api *spartaAPI) fetchServiceRequests(ctx context.Context) ([]explorationRequest, string, error) {
	type source struct {
		items     []explorationRequest
		reference string
	}
	result, err := cachedReportSource(ctx, "service-requests", func() (source, error) {
		items, reference, err := api.fetchServiceRequestsUncached(ctx)
		return source{items, reference}, err
	})
	return result.items, result.reference, err
}

func (api *spartaAPI) fetchServiceRequestsUncached(ctx context.Context) ([]explorationRequest, string, error) {
	var reference string
	// The last observed workflow date is an age reference, not a claimed live
	// SPARTA snapshot date. Never age queues against the browser's current day.
	err := api.db.QueryRow(ctx, `SELECT GREATEST(max(p.tanggal_daftar),max(p.tanggal_selesai_pengukuran),max(p.tanggal_selesai_laporan),max(p.tanggal_verifikasi))::text FROM sparta_permohonan_aktif p LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id LEFT JOIN laboratorium l ON l.id=COALESCE(p.laboratorium_id,k.laboratorium_id) WHERE NOT p.dihapus_di_sumber AND ($1='' OR l.kode_direktorat::text=$1)`, directorateScope(ctx)).Scan(&reference)
	if err != nil {
		return nil, "", err
	}
	rows, err := api.db.Query(ctx, `SELECT p.id::text,p.id_sumber,COALESCE(p.tabel_sumber,''),p.jenis_layanan,
        COALESCE(NULLIF(p.bidang_sumber,''),k.bidang_sumber,''),COALESCE(l.kode_direktorat::text,''),COALESCE(p.nomor_pesanan,''),COALESCE(p.nomor_registrasi,''),
        COALESCE(p.nama_pemilik,''),COALESCE(p.nama_alat,''),COALESCE(p.parameter,''),COALESCE(p.status_sumber,''),COALESCE(p.status_analitik,''),
        COALESCE(p.tanggal_daftar::text,''),COALESCE(p.tanggal_mulai_pengukuran::text,''),COALESCE(p.tanggal_selesai_pengukuran::text,''),
        COALESCE(p.tanggal_selesai_laporan::text,''),COALESCE(p.tanggal_verifikasi::text,''),COALESCE(p.tanggal_pengesahan_sumber::text,''),
        COALESCE(EXTRACT(year FROM p.tanggal_daftar)::int,p.tahun_sumber,0),COALESCE(p.alamat_pemilik,''),p.insitu,
        COALESCE(p.merek,''),COALESCE(p.model,''),COALESCE(p.nomor_seri,''),COALESCE(p.nomor_sertifikat_sumber,''),
        binding.permohonan_id IS NOT NULL,COALESCE(p.tanggal_penyeliaan::text,''),COALESCE(p.tanggal_serah_alat::text,'')
        FROM sparta_permohonan_aktif p LEFT JOIN sparta_katalog_aktif k ON k.id=p.katalog_layanan_id LEFT JOIN laboratorium l ON l.id=COALESCE(p.laboratorium_id,k.laboratorium_id)
        LEFT JOIN sparta_proyeksi_order binding ON binding.permohonan_id=p.id AND binding.publication_id=(
          SELECT COALESCE(publication.evidence_origin_id,publication.id)
          FROM sparta_aktif active JOIN sparta_publikasi publication ON publication.id=active.publication_id
          WHERE active.singleton)
		WHERE NOT p.dihapus_di_sumber AND ($1='' OR l.kode_direktorat::text=$1) ORDER BY p.id`, directorateScope(ctx))
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	result := []explorationRequest{}
	for rows.Next() {
		var p explorationRequest
		if err := rows.Scan(&p.ID, &p.SourceID, &p.SourceTable, &p.Kind, &p.Field, &p.Directorate, &p.Order, &p.Registration, &p.Customer, &p.Instrument, &p.Parameter, &p.Status, &p.AnalyticalStatus, &p.Registered, &p.Started, &p.Finished, &p.Reported, &p.Verified, &p.CertificateDate, &p.Year, &p.Address, &p.Insitu, &p.Manufacturer, &p.Model, &p.Serial, &p.Certificate, &p.CurrentSnapshot, &p.Supervised, &p.HandedOver); err != nil {
			return nil, "", err
		}
		p.Field = sourceField(p.Field)
		result = append(result, p)
	}
	return result, reference, rows.Err()
}
func selectServiceRequests(items []explorationRequest, year int, field, kind string) []explorationRequest {
	result := []explorationRequest{}
	for _, p := range items {
		if (year == 0 || p.Year == year) && (field == "" || p.Field == field) && (kind == "" || p.Kind == kind) {
			result = append(result, p)
		}
	}
	return result
}

// This matches subscope aggregate requests: a recorded registration date is
// required. Generic historical service tables keep their existing year fallback.
func selectRegisteredServiceRequests(items []explorationRequest) []explorationRequest {
	result := []explorationRequest{}
	for _, item := range items {
		if item.Registered != "" {
			result = append(result, item)
		}
	}
	return result
}
func countedServicePoints(items []explorationRequest, label func(explorationRequest) string) []servicePoint {
	counts := map[string]int{}
	for _, p := range items {
		key := label(p)
		if key == "" {
			key = "Tidak tercatat"
		}
		counts[key]++
	}
	points := []servicePoint{}
	for label, count := range counts {
		points = append(points, servicePoint{Label: label, Count: count})
	}
	sort.Slice(points, func(i, j int) bool {
		if points[i].Count == points[j].Count {
			return points[i].Label < points[j].Label
		}
		return points[i].Count > points[j].Count
	})
	return points
}
func requestAge(p explorationRequest, reference string) (string, *float64) {
	start, e1 := time.Parse("2006-01-02", p.Registered)
	end, e2 := time.Parse("2006-01-02", reference)
	if e1 != nil || e2 != nil || end.Before(start) {
		return "Tanggal tidak valid / belum diisi", nil
	}
	age := end.Sub(start).Hours() / 24
	label := ">180 hari"
	switch {
	case age <= 30:
		label = "0–30 hari"
	case age <= 60:
		label = "31–60 hari"
	case age <= 90:
		label = "61–90 hari"
	case age <= 180:
		label = "91–180 hari"
	}
	return label, &age
}
func measurementDays(p explorationRequest) (float64, bool) {
	start, e1 := time.Parse("2006-01-02", p.Started)
	end, e2 := time.Parse("2006-01-02", p.Finished)
	if e1 != nil || e2 != nil || end.Before(start) {
		return 0, false
	}
	return end.Sub(start).Hours() / 24, true
}

func (api *spartaAPI) serviceExploration(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if status, err := api.authorizeExploration(r); err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	year, field, err := explorationFilter(r.URL.Query(), 2017, true)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	items, reference, err := api.fetchServiceRequests(r.Context())
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Data layanan belum dapat dimuat"})
		return
	}
	selected := selectServiceRequests(items, year, field, "")
	calibration := selectServiceRequests(selected, 0, "", "kalibrasi")
	queue := []explorationRequest{}
	dated, parameters := 0, 0
	for _, p := range selected {
		if p.Registered != "" {
			dated++
		}
		if p.Parameter != "" {
			parameters++
		}
	}
	durations := map[string][]float64{}
	for _, p := range calibration {
		if p.AnalyticalStatus == "diproses" {
			queue = append(queue, p)
		}
		if d, ok := measurementDays(p); ok {
			durations[p.Field] = append(durations[p.Field], d)
		}
	}
	measurement := []serviceDuration{}
	for f, days := range durations {
		sort.Float64s(days)
		n := len(days)
		median := days[n/2]
		if n%2 == 0 {
			median = (days[n/2-1] + days[n/2]) / 2
		}
		measurement = append(measurement, serviceDuration{Label: explorationFieldNames[f], Count: n, Median: median})
	}
	sort.Slice(measurement, func(i, j int) bool { return measurement[i].Label < measurement[j].Label })
	upTrend := []servicePoint{}
	for y := 2017; y <= 2026; y++ {
		n := len(selectServiceRequests(items, y, field, "uji_profisiensi"))
		upTrend = append(upTrend, servicePoint{Label: strconv.Itoa(y), Count: n})
	}
	materials, err := api.materialTable(r.Context(), year, field)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Rincian bahan acuan belum dapat dimuat"})
		return
	}
	materialSummary := materialPoints(materials)
	sort.Slice(materialSummary, func(i, j int) bool {
		if materialSummary[i].Count == materialSummary[j].Count {
			return materialSummary[i].Label < materialSummary[j].Label
		}
		return materialSummary[i].Count > materialSummary[j].Count
	})
	writeJSON(w, 200, map[string]any{
		"source": explorationSource{Label: "Permohonan dan rincian SPARTA", Cutoff: reference, SourceRows: len(items), Notes: []string{
			"Tanggal cutoff dump belum diketahui. Umur permohonan memakai tanggal kejadian terakhir yang tercatat, bukan kondisi hari ini.",
			"Kalibrasi dan bahan acuan: tahun tanggal daftar. Uji profisiensi dan pelatihan: tahun sumber; tanggal pendaftaran tidak tersedia.",
			"Satu baris = satu ID permohonan, bukan jumlah peserta, sertifikat, atau barang. Baris yang dihapus di sumber dikecualikan.",
			"Nama pada permohonan mengikuti teks sumber; pada UP dapat berisi nama skema. Identitas peserta unik tidak disimpulkan dari kolom ini.",
			"Antrean hanya status analitik diproses. Lama pengukuran adalah selisih kalender mulai–selesai dengan pasangan valid; bukan SLA atau TAT menyeluruh.",
		}},
		"total": len(selected), "dated": dated, "parameters": parameters, "queueTotal": len(queue),
		"kinds":     countedServicePoints(selected, func(p explorationRequest) string { return serviceKindNames[p.Kind] }),
		"labs":      countedServicePoints(selected, func(p explorationRequest) string { return explorationLabName(p.Field) }),
		"statuses":  countedServicePoints(calibration, func(p explorationRequest) string { return requestStatusNames[p.AnalyticalStatus] }),
		"queueLabs": countedServicePoints(queue, func(p explorationRequest) string { return explorationLabName(p.Field) }),
		"queueAge":  countedServicePoints(queue, func(p explorationRequest) string { label, _ := requestAge(p, reference); return label }),
		"upTrend":   upTrend, "measurement": measurement,
		"materials":   materialSummary,
		"upMaterials": countedServicePoints(selectServiceRequests(selected, 0, "", "uji_profisiensi"), func(p explorationRequest) string { return p.Parameter }),
	})
}

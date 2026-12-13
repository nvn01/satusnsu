package portal

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

type servicePhaseDefinition struct{ Code, Label, From, To string }

// These are intervals between literal SPARTA parameters. They do not assign an
// actor, a cause, an active workflow state or an SLA breach to a request.
var servicePhases = []servicePhaseDefinition{
	{"lab-total", "Penerimaan lab → pengesahan", "attr_diterima_lab", "attr_pengesahan"},
	{"receipt", "Penerimaan UPK → penerimaan lab", "attr_diterima_upk", "attr_diterima_lab"},
	{"function-check", "Penerimaan lab → cek fungsi", "attr_diterima_lab", "attr_dicek_lab"},
	{"measurement-start", "Cek fungsi → mulai pengukuran", "attr_dicek_lab", "attr_mulai_pengukuran"},
	{"measurement", "Mulai → selesai pengukuran", "attr_mulai_pengukuran", "attr_selesai_pengukuran"},
	{"report", "Selesai pengukuran → selesai laporan", "attr_selesai_pengukuran", "attr_selesai_laporan"},
	{"verification", "Selesai laporan → verifikasi", "attr_selesai_laporan", "attr_verifikasi"},
	{"approval", "Verifikasi → persetujuan", "attr_verifikasi", "attr_persetujuan"},
	{"authorization", "Persetujuan → pengesahan", "attr_persetujuan", "attr_pengesahan"},
	{"ready", "Pengesahan → alat dapat diambil", "attr_pengesahan", "attr_alat_dapat_diambil"},
	{"collection", "Alat dapat diambil → sudah diambil", "attr_alat_dapat_diambil", "attr_alat_sudah_diambil"},
}

type serviceStageRequest struct {
	ID, SourceID, Order, Field, Registered, Instrument, Customer, Status string
	Raw                                                                  map[string]string
}

type servicePhaseSummary struct {
	Code       string   `json:"code"`
	Label      string   `json:"label"`
	From       string   `json:"from"`
	To         string   `json:"to"`
	Valid      int      `json:"valid"`
	Missing    int      `json:"missing"`
	Invalid    int      `json:"invalid"`
	MedianDays *float64 `json:"medianDays"`
}

type serviceStageReview struct {
	Requests int                   `json:"requests"`
	Phases   []servicePhaseSummary `json:"phases"`
	Unit     string                `json:"unit"`
}

func servicePhase(code string) (servicePhaseDefinition, bool) {
	if code == "" {
		code = "lab-total"
	}
	for _, phase := range servicePhases {
		if phase.Code == code {
			return phase, true
		}
	}
	return servicePhaseDefinition{}, false
}

func sourcePhaseDay(raw string) string {
	for _, layout := range []string{"2006-01-02", "02-01-2006"} {
		if day, err := time.Parse(layout, strings.TrimSpace(raw)); err == nil && day.Year() >= 2000 && day.Year() <= 2099 {
			return day.Format("2006-01-02")
		}
	}
	return ""
}

func servicePhaseDuration(from, to string) (*float64, string) {
	a, b := sourcePhaseDay(from), sourcePhaseDay(to)
	if a == "" || b == "" {
		for _, raw := range []string{from, to} {
			if outcomeText(raw) != "" && raw != "0000-00-00" && sourcePhaseDay(raw) == "" {
				return nil, "Tanggal tidak valid"
			}
		}
		return nil, "Tanggal belum lengkap"
	}
	start, _ := time.Parse("2006-01-02", a)
	end, _ := time.Parse("2006-01-02", b)
	if end.Before(start) {
		return nil, "Urutan tanggal terbalik"
	}
	days := end.Sub(start).Hours() / 24
	return &days, "Pasangan tanggal valid"
}

func (api *spartaAPI) serviceStageTable(r *http.Request) (*tableData, int, error) {
	year, field, err := explorationFilter(r.URL.Query(), 2017, true)
	if err != nil {
		return nil, 400, err
	}
	phase, ok := servicePhase(r.URL.Query().Get("phase"))
	if !ok {
		return nil, 400, errors.New("Interval tanggal layanan tidak valid")
	}
	resolver, err := api.serviceSubscopeResolver(r, field)
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, 400, err
		}
		return nil, 503, errors.New("Pemetaan sublingkup layanan belum dapat dimuat")
	}
	rows, err := api.db.Query(r.Context(), `SELECT p.id::text,p.id_sumber,COALESCE(p.nomor_pesanan,''),COALESCE(p.bidang_sumber,''),
	 COALESCE(p.tanggal_daftar::text,''),COALESCE(p.nama_alat,''),COALESCE(p.nama_pemilik,''),COALESCE(p.status_sumber,''),
	 jsonb_build_object(
	   'attr_diterima_upk',COALESCE(CASE WHEN p.kode_status_sumber IS NOT NULL THEN p.tanggal_terima_upk::text ELSE legacy.attr_diterima_upk END,''),
	   'attr_diterima_lab',COALESCE(CASE WHEN p.kode_status_sumber IS NOT NULL THEN p.tanggal_terima_lab::text ELSE legacy.attr_diterima_lab END,''),
	   'attr_dicek_lab',COALESCE(legacy.attr_dicek_lab,''),
	   'attr_mulai_pengukuran',COALESCE(CASE WHEN p.kode_status_sumber IS NOT NULL THEN p.tanggal_mulai_pengukuran::text ELSE legacy.attr_mulai_pengukuran END,''),
	   'attr_selesai_pengukuran',COALESCE(CASE WHEN p.kode_status_sumber IS NOT NULL THEN p.tanggal_selesai_pengukuran::text ELSE legacy.attr_selesai_pengukuran END,''),
	   'attr_selesai_laporan',COALESCE(CASE WHEN p.kode_status_sumber IS NOT NULL THEN p.tanggal_selesai_laporan::text ELSE legacy.attr_selesai_laporan END,''),
	   'attr_verifikasi',COALESCE(CASE WHEN p.kode_status_sumber IS NOT NULL THEN p.tanggal_verifikasi::text ELSE legacy.attr_verifikasi END,''),
	   'attr_persetujuan',COALESCE(CASE WHEN p.kode_status_sumber IS NOT NULL THEN p.tanggal_persetujuan::text ELSE legacy.attr_persetujuan END,''),
	   'attr_pengesahan',COALESCE(CASE WHEN p.kode_status_sumber IS NOT NULL THEN p.tanggal_pengesahan_sumber::text ELSE legacy.attr_pengesahan END,''),
	   'attr_alat_dapat_diambil',COALESCE(legacy.attr_alat_dapat_diambil,''),
	   'attr_alat_sudah_diambil',COALESCE(legacy.attr_alat_sudah_diambil,''))
	 FROM sparta_permohonan_aktif p JOIN laboratorium l ON l.id=p.laboratorium_id
	 -- Only unprojected requests use legacy dates. A missing projected date
	 -- stays blank even when an earlier source row contains a value.
	 LEFT JOIN baris_impor raw ON p.kode_status_sumber IS NULL
	 AND raw.batch_impor_id=p.batch_impor_id AND raw.lembar_sumber=p.tabel_sumber
	 AND raw.nomor_baris_sumber=CASE WHEN p.id_sumber~'^[0-9]+$' THEN p.id_sumber::int END
	 AND raw.data_mentah->>'id_pendaftarankalibrasi'=p.id_sumber
	 LEFT JOIN LATERAL jsonb_to_record(raw.data_mentah) AS legacy(
	   attr_diterima_upk text,attr_diterima_lab text,attr_dicek_lab text,attr_mulai_pengukuran text,
	   attr_selesai_pengukuran text,attr_selesai_laporan text,attr_verifikasi text,attr_persetujuan text,
	   attr_pengesahan text,attr_alat_dapat_diambil text,attr_alat_sudah_diambil text
	 ) ON true
	 WHERE NOT p.dihapus_di_sumber AND p.jenis_layanan='kalibrasi'
	 AND ($1='' OR l.kode_direktorat::text=$1) AND ($2=0 OR EXTRACT(year FROM p.tanggal_daftar)::int=$2)
	 ORDER BY p.id`, directorateScope(r.Context()), year)
	if err != nil {
		return nil, 503, errors.New("Tanggal tahapan SPARTA belum dapat dimuat")
	}
	defer rows.Close()
	items := []serviceStageRequest{}
	for rows.Next() {
		var item serviceStageRequest
		var raw []byte
		if err := rows.Scan(&item.ID, &item.SourceID, &item.Order, &item.Field, &item.Registered, &item.Instrument, &item.Customer, &item.Status, &raw); err != nil {
			return nil, 503, errors.New("Tanggal tahapan SPARTA belum dapat dibaca")
		}
		if json.Unmarshal(raw, &item.Raw) != nil {
			return nil, 503, errors.New("Parameter tanggal SPARTA belum dapat dibaca")
		}
		item.Field = sourceField(item.Field)
		if (field == "" || field == item.Field) && resolver.Match("REQUEST", item.ID) {
			items = append(items, item)
		}
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Tanggal tahapan SPARTA belum dapat dibaca")
	}
	return buildServiceStageTable(items, phase), 200, nil
}

func buildServiceStageTable(items []serviceStageRequest, phase servicePhaseDefinition) *tableData {
	data := newExplorationTable(phase.Label, "Tanggal pendaftaran", []tableColumn{
		{"No. Order", "text"}, {"Bidang", "text"}, {"Alat", "text"}, {"Tanggal Pendaftaran", "date"},
		{"Tanggal Awal", "date"}, {"Tanggal Akhir", "date"}, {"Durasi (hari kalender)", "number"}, {"Kelengkapan tanggal", "text"},
		{"Status SPARTA", "text"}, {"Pelanggan", "text"},
	}, []string{"Kelengkapan tanggal", "Bidang", "Status SPARTA", "Bulan"})
	data.DateCol = 3
	data.SourceLabel = "SPARTA · tanggal tahapan layanan"
	data.GrainNote = "Satu baris adalah satu order di aplikasi. Tahun mengikuti tanggal pendaftaran. Durasi memakai hari kalender antara dua tanggal tahap, bukan jam kerja, SLA atau penyebab keterlambatan. Tanggal kosong/tidak valid/terbalik tidak diganti nol. Tahap yang belum punya padanan tanggal terverifikasi tetap kosong. Standar peran memerlukan satuan hari dan pemetaan peran-ke-parameter yang terkonfirmasi sebelum evaluasi SLA."
	seen := map[string]bool{}
	for _, item := range items {
		if seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		value, quality := servicePhaseDuration(item.Raw[phase.From], item.Raw[phase.To])
		var days any
		if value != nil {
			days = *value
		}
		extras := map[string]string{"ID Permohonan": item.ID, "Parameter awal": phase.From, "Parameter akhir": phase.To, "Interval tanggal": phase.Label}
		for key, raw := range item.Raw {
			extras["SPARTA "+key] = raw
		}
		addExplorationRow(data, "stage-request:"+item.ID, "tb_pendaftarankalibrasi", item.SourceID, item.Registered, []any{
			item.Order, explorationLabName(item.Field), item.Instrument, item.Registered, sourcePhaseDay(item.Raw[phase.From]), sourcePhaseDay(item.Raw[phase.To]), days, quality, item.Status, item.Customer,
		}, extras)
	}
	return data
}

// Recompute after the same filters as the detail table, before pagination.
func summarizeServiceStages(data *tableData) *serviceStageReview {
	review := &serviceStageReview{Requests: len(data.Records), Phases: []servicePhaseSummary{}, Unit: "hari kalender"}
	for _, phase := range servicePhases {
		summary := servicePhaseSummary{Code: phase.Code, Label: phase.Label, From: phase.From, To: phase.To}
		values := []float64{}
		for _, row := range data.Records {
			value, quality := servicePhaseDuration(row.Groups["SPARTA "+phase.From], row.Groups["SPARTA "+phase.To])
			if value != nil {
				values = append(values, *value)
			} else if quality == "Tanggal belum lengkap" {
				summary.Missing++
			} else {
				summary.Invalid++
			}
		}
		summary.Valid = len(values)
		if len(values) > 0 {
			sort.Float64s(values)
			median := values[len(values)/2]
			if len(values)%2 == 0 {
				median = (values[len(values)/2-1] + median) / 2
			}
			summary.MedianDays = &median
		}
		review.Phases = append(review.Phases, summary)
	}
	return review
}

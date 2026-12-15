package portal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	reportComposerMaxSections = 8
	reportComposerMaxRows     = 50000
	reportComposerMaxCells    = 1500000
	reportComposerMaxBytes    = 32 << 20
)

type reportComposerSection struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Field       bool     `json:"supportsLaboratory"`
	Subscope    bool     `json:"supportsSubscope"`
	MRBOnly     bool     `json:"mrbOnly,omitempty"`
	Available   bool     `json:"available"`
	Reason      string   `json:"reason,omitempty"`
	Queries     []string `json:"-"`
}

func reportComposerSections() []reportComposerSection {
	return []reportComposerSection{
		{ID: "laboratories", Title: "Laboratorium", Category: "Layanan", Description: "Permohonan dan sertifikat menurut laboratorium.", Field: true, Subscope: true, Queries: []string{"view=services&metric=requests&group=Bidang", "view=history&group=Bidang"}},
		{ID: "certificates", Title: "Sertifikat dan penyelesaian", Category: "Layanan", Description: "Sertifikat per triwulan beserta catatan cakupan sumber.", Field: true, Subscope: true, Queries: []string{"view=history&chartId=history-quarters&group=Triwulan"}},
		{ID: "operations", Title: "Permohonan dan antrean", Category: "Layanan", Description: "Status permohonan serta antrean pada snapshot tersimpan.", Field: true, Subscope: true, Queries: []string{"view=services&metric=requests&group=Status+Analitik", "view=services&metric=queue&group=Bidang"}},
		{ID: "rejections", Title: "Penolakan dan pembatalan", Category: "Layanan", Description: "Status dan alasan sumber, mengikuti tahun pendaftaran.", Field: true, Queries: []string{"view=services&metric=request-outcomes&group=Status+sumber"}},
		{ID: "proficiency", Title: "Uji profisiensi", Category: "Layanan", Description: "Pendaftaran UP; bukan peserta unik atau sertifikat hasil.", Field: true, Subscope: true, Queries: []string{"view=services&metric=up&group=Tahun+Sumber"}},
		{ID: "revisions", Title: "Revisi sertifikat", Category: "Layanan", Description: "Tahun kejadian revisi; pengesahan asal tetap dapat lintas tahun.", Field: true, Queries: []string{"view=validated&kind=revisi&group=Bidang&chartType=bar"}},
		{ID: "surveys", Title: "Survei pelanggan", Category: "Pelanggan", Description: "Isian survei menurut laboratorium, mengikuti tanggal sumber.", Field: true, Queries: []string{"view=survey&metric=responses&group=Bidang"}},
		{ID: "locations", Title: "Lokasi pelanggan", Category: "Pelanggan", Description: "Provinsi pada permohonan; bukan pelanggan unik.", Field: true, Subscope: true, Queries: []string{"view=services&metric=locations&group=Provinsi"}},
		{ID: "pnbp", Title: "PNBP pelaporan", Category: "Keuangan", Description: "PNBP triwulan sesuai cakupan; sel kosong dan batas sumber dipertahankan.", Field: true, Queries: []string{"view=mrb&metric=pnbp-quarterly&group=Kategori"}},
		{ID: "budget", Title: "Anggaran PNBP MRB", Category: "Keuangan MRB", Description: "Pagu dan penggunaan anggaran pada rekap tahunan MRB.", MRBOnly: true, Queries: []string{"view=mrb&metric=budget&group=Kategori"}},
		{ID: "maintenance", Title: "Pemeliharaan MRB", Category: "Keuangan MRB", Description: "Status dan estimasi biaya dalam laporan MRB; bukan realisasi biaya.", MRBOnly: true, Queries: []string{"view=mrb&metric=maintenance&group=Kategori", "view=mrb&metric=maintenance-estimates&group=Kategori"}},
	}
}

type reportComposerSelection struct {
	Year        string
	Scope       string
	Field       string
	Subscope    string
	Measurement string
	Sections    []reportComposerSection
}

func reportComposerChoice(q url.Values, scope string, requireSections bool) (reportComposerSelection, int, error) {
	choice := reportComposerSelection{Year: q.Get("year"), Scope: scope, Field: q.Get("field"), Subscope: q.Get("subscope"), Measurement: q.Get("measurement")}
	allowed := map[string]bool{"year": true, "directorate": true, "field": true, "subscope": true, "measurement": true, "sections": true}
	for key, values := range q {
		if !allowed[key] || len(values) != 1 || len(values[0]) > 512 {
			return choice, 400, errors.New("Pilihan laporan tidak valid")
		}
	}
	if choice.Year == "" {
		choice.Year = strconv.Itoa(time.Now().In(time.FixedZone("WIB", 7*60*60)).Year())
	}
	if choice.Year != "0" {
		year, err := strconv.Atoi(choice.Year)
		if err != nil || len(choice.Year) != 4 || year < 2000 || year > 2100 {
			return choice, 400, errors.New("Pilih satu tahun laporan atau semua tahun")
		}
	}
	if choice.Field != "" {
		if _, ok := serviceLaboratoryCodes[choice.Field]; !ok {
			return choice, 400, errors.New("Laboratorium laporan tidak valid")
		}
		if scope != "" && fieldDirectorate(choice.Field) != scope {
			return choice, 403, errors.New("Laboratorium di luar akses laporan")
		}
	}
	if choice.Subscope != "" && choice.Field == "" || choice.Measurement != "" && (choice.Field == "" || choice.Subscope == "") {
		return choice, 400, errors.New("Pilih laboratorium dan sublingkup sebelum detail pengukuran")
	}
	if !requireSections {
		return choice, 200, nil
	}
	ids := strings.Split(q.Get("sections"), ",")
	if q.Get("sections") == "" || len(ids) > reportComposerMaxSections {
		return choice, 400, fmt.Errorf("Pilih 1–%d submenu laporan", reportComposerMaxSections)
	}
	byID := map[string]reportComposerSection{}
	for _, section := range reportComposerSections() {
		byID[section.ID] = section
	}
	seen := map[string]bool{}
	for _, id := range ids {
		section, ok := byID[id]
		if !ok || seen[id] {
			return choice, 400, errors.New("Submenu laporan tidak dikenal atau dipilih berulang")
		}
		seen[id] = true
		section = reportComposerAvailability(section, choice)
		if !section.Available {
			status := 400
			if section.MRBOnly && (scope == "SNSU_TK" || fieldDirectorate(choice.Field) == "SNSU_TK") {
				status = 403
			}
			return choice, status, fmt.Errorf("%s: %s", section.Title, section.Reason)
		}
		choice.Sections = append(choice.Sections, section)
	}
	return choice, 200, nil
}

func reportComposerAvailability(section reportComposerSection, choice reportComposerSelection) reportComposerSection {
	section.Available = true
	switch {
	case section.MRBOnly && (choice.Scope == "SNSU_TK" || fieldDirectorate(choice.Field) == "SNSU_TK"):
		section.Available, section.Reason = false, "Sumber submenu ini hanya mencakup MRB. Laporan TK tidak digantikan dengan angka MRB."
	case (choice.Subscope != "" || choice.Measurement != "") && !section.Subscope:
		section.Available, section.Reason = false, "Sumber submenu ini belum mendukung filter sublingkup. Kosongkan filter tersebut untuk memilihnya."
	case choice.Field != "" && !section.Field:
		section.Available, section.Reason = false, "Sumber submenu ini belum mendukung filter laboratorium. Pilih seluruh laboratorium untuk menyertakannya."
	}
	return section
}

func (api *spartaAPI) reportComposerAccess(r *http.Request) (*http.Request, int, error) {
	if api.application != "main-portal" {
		return r, 403, errors.New("Pelaporan tersedia melalui portal SNSU")
	}
	user, err := api.currentUser(r.Context(), r)
	if err != nil {
		status, message := sessionProblem(err)
		return r, status, errors.New(message)
	}
	scope, status, err := resolvePortalScope(user.Profile, r.URL.Query())
	if err != nil {
		return r, status, err
	}
	ctx := context.WithValue(r.Context(), portalUserKey{}, user)
	ctx = context.WithValue(ctx, directorateScopeKey{}, scope)
	return r.WithContext(ctx), 200, nil
}

type reportComposerLab struct {
	Field string `json:"field"`
	Label string `json:"label"`
}
type reportComposerMeasurement struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
type reportComposerSubscope struct {
	Code         string                      `json:"code"`
	Name         string                      `json:"name"`
	Measurements []reportComposerMeasurement `json:"measurements"`
}

func (api *spartaAPI) reportComposerOptions(r *http.Request, choice reportComposerSelection) ([]reportComposerSubscope, error) {
	options := []reportComposerSubscope{}
	if choice.Field == "" {
		return options, nil
	}
	rows, err := api.db.Query(r.Context(), `SELECT s.kode,s.nama,COALESCE(m.kode,''),COALESCE(m.nama,'') FROM sub_lingkup_laboratorium s JOIN laboratorium l ON l.id=s.laboratorium_id LEFT JOIN jenis_pengukuran_sublingkup m ON m.sub_lingkup_id=s.id WHERE l.aktif AND s.aktif AND l.kode=$1 AND ($2='' OR l.kode_direktorat::text=$2) ORDER BY s.urutan,s.kode,m.urutan,m.kode`, serviceLaboratoryCodes[choice.Field], choice.Scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	indices := map[string]int{}
	for rows.Next() {
		var code, name, measurement, label string
		if err = rows.Scan(&code, &name, &measurement, &label); err != nil {
			return nil, err
		}
		index, ok := indices[code]
		if !ok {
			index = len(options)
			indices[code] = index
			options = append(options, reportComposerSubscope{Code: code, Name: name, Measurements: []reportComposerMeasurement{}})
		}
		if measurement != "" {
			options[index].Measurements = append(options[index].Measurements, reportComposerMeasurement{measurement, label})
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	options = append(options, reportComposerSubscope{Code: "unmapped", Name: "Belum terpetakan", Measurements: []reportComposerMeasurement{}})
	return options, nil
}

func (api *spartaAPI) reportComposerCatalogue(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r, status, err := api.reportComposerAccess(r)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	choice, status, err := reportComposerChoice(r.URL.Query(), directorateScope(r.Context()), false)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	labs := []reportComposerLab{}
	for field := range serviceLaboratoryCodes {
		if choice.Scope == "" || fieldDirectorate(field) == choice.Scope {
			labs = append(labs, reportComposerLab{field, tableDivisionNames[field]})
		}
	}
	sort.Slice(labs, func(i, j int) bool { return labs[i].Label < labs[j].Label })
	options, err := api.reportComposerOptions(r, choice)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Pilihan sublingkup belum dapat dimuat"})
		return
	}
	coverage, err := api.certificateQuarterCoverage(r.Context(), choice.Field)
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Pilihan tahun laporan belum dapat dimuat"})
		return
	}
	yearSet := map[string]bool{strconv.Itoa(time.Now().In(time.FixedZone("WIB", 7*60*60)).Year()): true}
	for year := range coverage {
		yearSet[year] = true
	}
	years := []string{}
	for year := range yearSet {
		years = append(years, year)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(years)))
	sections := reportComposerSections()
	for i := range sections {
		sections[i] = reportComposerAvailability(sections[i], choice)
	}
	writeJSON(w, 200, map[string]any{"sections": sections, "laboratories": labs, "subscopes": options, "years": years, "maxSections": reportComposerMaxSections, "maxRows": reportComposerMaxRows, "scope": choice.Scope})
}

type reportComposerPart struct {
	Section reportComposerSection
	Data    *tableData
}

func reportComposerQuery(choice reportComposerSelection, section reportComposerSection, raw string) (url.Values, error) {
	q, err := url.ParseQuery(raw)
	if err != nil {
		return nil, err
	}
	q.Set("year", choice.Year)
	q.Set("pageSize", "100")
	q.Set("exportScope", "all")
	if choice.Scope != "" {
		q.Set("directorate", map[string]string{"SNSU_MRB": "mrb", "SNSU_TK": "tk"}[choice.Scope])
	}
	if section.MRBOnly {
		q.Set("directorate", "mrb")
	}
	for key, value := range map[string]string{"field": choice.Field, "subscope": choice.Subscope, "measurement": choice.Measurement} {
		if value != "" {
			q.Set(key, value)
		}
	}
	return q, nil
}

func (api *spartaAPI) loadReportComposer(r *http.Request, choice reportComposerSelection) ([]reportComposerPart, int, error) {
	parts := []reportComposerPart{}
	rows, cells := 0, 0
	for _, section := range choice.Sections {
		for _, raw := range section.Queries {
			q, err := reportComposerQuery(choice, section, raw)
			if err != nil {
				return nil, 400, errors.New("Pilihan submenu tidak valid")
			}
			ctx := r.Context()
			if section.MRBOnly {
				ctx = context.WithValue(ctx, directorateScopeKey{}, "SNSU_MRB")
			}
			request := r.Clone(ctx)
			u := *r.URL
			request.URL = &u
			request.URL.RawQuery = q.Encode()
			data, status, err := api.loadPresentedTable(request)
			if err != nil {
				return nil, status, fmt.Errorf("%s: %s", section.Title, err.Error())
			}
			// All forming rows are loaded by the existing source adapter. Never
			// silently turn a page, or an overly large cohort, into a full report.
			if data.Total != len(data.Records) {
				return nil, 503, errors.New("Rincian belum lengkap. Persempit tahun atau pilihan submenu.")
			}
			columns, _ := tableExportRows(data)
			rows += len(data.Records)
			cells += (len(data.Records) + 1) * len(columns)
			if rows > reportComposerMaxRows || cells > reportComposerMaxCells {
				return nil, 413, fmt.Errorf("Laporan terlalu besar. Pilih satu tahun atau kurangi submenu (maksimal %d baris pembentuk).", reportComposerMaxRows)
			}
			parts = append(parts, reportComposerPart{section, data})
		}
	}
	return parts, 200, nil
}

func (api *spartaAPI) reportComposerExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	r, status, err := api.reportComposerAccess(r)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	if len(r.URL.RawQuery) > 4096 {
		writeJSON(w, 400, map[string]string{"error": "Pilihan laporan terlalu panjang"})
		return
	}
	choice, status, err := reportComposerChoice(r.URL.Query(), directorateScope(r.Context()), true)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	select {
	case reportExportLimit <- struct{}{}:
		defer func() { <-reportExportLimit }()
	default:
		w.Header().Set("Retry-After", "5")
		writeJSON(w, 429, map[string]string{"error": "Ekspor lain sedang disiapkan. Coba lagi sesaat."})
		return
	}
	if err = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(90 * time.Second)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		writeJSON(w, 503, map[string]string{"error": "Laporan belum dapat disiapkan"})
		return
	}
	r = r.WithContext(withReportSourceCache(r.Context()))
	// A canonical subscope may narrow service cohorts only; validate even if
	// the selected source has no observations in this year.
	if choice.Subscope != "" || choice.Measurement != "" {
		if _, err = api.serviceSubscopeResolver(r, choice.Field); err != nil {
			writeJSON(w, 400, map[string]string{"error": "Sublingkup atau detail pengukuran tidak valid"})
			return
		}
	}
	parts, status, err := api.loadReportComposer(r, choice)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	book, err := reportComposerWorkbook(choice, parts, time.Now())
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Laporan belum dapat disusun. Kurangi pilihan atau coba lagi."})
		return
	}
	defer book.Close()
	buffer, err := book.WriteToBuffer()
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Laporan belum dapat ditulis"})
		return
	}
	if buffer.Len() > reportComposerMaxBytes {
		writeJSON(w, 413, map[string]string{"error": "Berkas terlalu besar. Kurangi tahun atau submenu laporan."})
		return
	}
	scope := map[string]string{"": "snsu", "SNSU_MRB": "mrb", "SNSU_TK": "tk"}[choice.Scope]
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="laporan-snsu-%s-%s.xlsx"`, scope, choice.Year))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Report-Sections", strconv.Itoa(len(choice.Sections)))
	_, _ = w.Write(buffer.Bytes())
}

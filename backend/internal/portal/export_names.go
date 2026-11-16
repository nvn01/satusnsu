package portal

import (
	"net/url"
	"strings"
	"time"
)

var exportTimezone = time.FixedZone("WIB", 7*60*60)

func exportSlug(value string, limit int) string {
	var name strings.Builder
	separator := false
	for _, ch := range strings.ToLower(value) {
		if ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' {
			if separator && name.Len() > 0 {
				name.WriteByte('-')
			}
			name.WriteRune(ch)
			separator = false
		} else {
			separator = true
		}
	}
	result := name.String()
	if len(result) > limit {
		result = strings.TrimRight(result[:limit], "-")
	}
	return result
}

func datedExportFilename(title string, context []string, extension string, now time.Time) string {
	name := exportSlug(title, 100)
	if name == "" {
		name = "data"
	}
	parts := []string{"satu-snsu", name}
	for _, value := range context {
		if part := exportSlug(value, 32); part != "" {
			parts = append(parts, part)
		}
	}
	stem := strings.Join(parts, "-")
	if len(stem) > 175 {
		stem = strings.TrimRight(stem[:175], "-")
	}
	return stem + "-" + now.In(exportTimezone).Format("2006-01-02") + "." + extension
}

func tableExportFilename(data *tableData, extension string, now time.Time) string {
	title := data.Chart.Title
	if title == "" {
		title = data.Title
	}
	q := data.Query
	if name := explorationExportTitle(q); name != "" {
		title = name
	}
	context := []string{}
	if years := q.Get("years"); q.Get("compareYears") == "1" && years != "" && years != "0" {
		title = strings.ReplaceAll(title, "seluruh tahun", "tahun terpilih")
		context = append(context, "pilihan-"+strings.ReplaceAll(years, ",", "-"))
	} else if year := q.Get("year"); len(year) == 4 && !strings.Contains(title, year) {
		context = append(context, year)
	}
	if q.Get("directorate") == "mrb" {
		context = append(context, "SNSU-MRB")
	}
	if field := q.Get("field"); field != "" {
		context = append(context, "lab-"+field)
	}
	if snapshot := q.Get("snapshot"); snapshot != "" {
		context = append(context, recapSnapshotFilename(snapshot))
	}
	scope := "hasil-filter"
	switch q.Get("exportScope") {
	case "all":
		scope = "seluruh-data"
	case "selected":
		scope = "baris-terpilih"
	}
	context = append(context, scope)
	return datedExportFilename(title, context, extension, now)
}

// Several exploration charts share their source-table title and group. Use the
// displayed analysis meaning so count/amount and queue/request exports differ.
func explorationExportTitle(q url.Values) string {
	amount := q.Get("value") == "amount"
	if q.Get("view") == "recap" {
		switch q.Get("metric") {
		case "frequency":
			return "Rekap2 frekuensi layanan per pelanggan"
		case "contribution":
			if amount {
				return "Rekap2 tagihan menurut kelompok pelanggan"
			}
			return "Rekap2 pelanggan menurut kontribusi tagihan"
		case "price":
			if amount {
				return "Rekap2 nilai tagihan per rentang sertifikat"
			}
			return "Rekap2 sertifikat menurut rentang tagihan"
		case "government":
			if amount {
				return "Rekap2 tagihan instansi pemerintah dan PTN"
			}
			return "Rekap2 layanan instansi pemerintah dan PTN"
		case "customers":
			return "Rekap2 pelanggan dengan tagihan terbesar"
		}
	}
	if q.Get("view") == "services" {
		switch q.Get("metric") {
		case "requests":
			switch q.Get("group") {
			case "Jenis Layanan":
				return "Portofolio layanan"
			case "Status Analitik":
				if q.Get("kind") == "kalibrasi" {
					return "Status permohonan kalibrasi"
				}
				return "Status permohonan layanan"
			case "Alat / Skema":
				if q.Get("kind") == "uji_profisiensi" {
					return "Bahan uji yang didaftarkan untuk UP"
				}
				return "Permohonan menurut alat dan skema"
			case "Bidang":
				return "Permohonan menurut laboratorium"
			}
		case "queue":
			if q.Get("group") == "Kelompok Umur" {
				return "Umur permohonan dalam antrean"
			}
			if q.Get("group") == "Bidang" {
				return "Antrean kalibrasi per lab"
			}
		case backlogV2Metric:
			return "Backlog Massa SPARTA V2"
		case "up":
			return "Pendaftaran uji profisiensi 2017-2026"
		case "materials":
			if amount {
				return "Subtotal pesanan bahan acuan"
			}
			return "Produk pada pesanan bahan acuan"
		case "measurement":
			return "Lama pengukuran per lab"
		}
	}
	return ""
}

func recapSnapshotFilename(mode string) string {
	if mode == "july" {
		return "snapshot-juli-2026"
	}
	return "snapshot-terbaru"
}

func reportExportNames(now time.Time) map[string]string {
	return map[string]string{
		"mrb":          datedExportFilename("Rekap capaian SNSU MRB", []string{"database-lengkap"}, "xlsx", now),
		"certificates": datedExportFilename("Analisis rekap sertifikat dan SNSU 2020-2026", []string{"database-lengkap"}, "xlsx", now),
		"all":          datedExportFilename("Rekap capaian MRB dan analisis sertifikat", []string{"database-lengkap"}, "zip", now),
	}
}

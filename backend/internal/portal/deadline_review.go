package portal

import (
	"strings"
	"time"
	"unicode"
)

func deadlineReasonQuality(reason string) string {
	lower := strings.ToLower(strings.Join(strings.Fields(reason), " "))
	if !strings.ContainsFunc(lower, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) || lower == "-" {
		return "Alasan belum rinci"
	}
	switch lower {
	case "null", "n/a", "na", "none":
		return "Alasan belum rinci"
	case "proses kalibrasi", "masih proses kalibrasi", "kalibrasi", "proses", "pengukuran":
		return "Alasan umum"
	}
	return "Alasan terisi"
}

func deadlineReasonGroup(reason string) string {
	if deadlineReasonQuality(reason) == "Alasan belum rinci" {
		return "Alasan belum rinci"
	}
	lower := strings.ToLower(reason)
	contains := func(terms ...string) bool {
		for _, term := range terms {
			if strings.Contains(lower, term) {
				return true
			}
		}
		return false
	}
	switch {
	case contains("pelanggan", "customer", "pemohon"):
		return "Kebutuhan / kelengkapan pelanggan"
	case contains("utilitas", "perbaikan", "rekalib", "dikalibrasi ulang", "standar utama", "mesin", "kerusakan"):
		return "Peralatan dan fasilitas"
	case contains("penugasan", "ditugaskan", "cuti", "libur", "dinas", "pelaksana", "personel"):
		return "Ketersediaan / penugasan petugas"
	case contains("laporan", "ketidakpastian", "verifik", "validasi", "penyelia", "tte", "bsre", "sertifikat"):
		return "Laporan dan pengesahan"
	case contains("kalibrasi", "pengukuran", "setting", "analisis", "olah data"):
		return "Pengukuran dan analisis"
	default:
		return "Alasan lainnya"
	}
}

func reviewTargetDay(value string) (time.Time, bool) {
	day, err := time.Parse("2006-01-02", value)
	return day, err == nil && day.Year() >= 2000 && day.Year() <= 2099
}

func deadlineMeasurementContext(item deadlineEvent) string {
	target, valid := reviewTargetDay(item.OldTarget)
	if !valid {
		return "Tanggal target perlu diperiksa"
	}
	start, startValid := reviewTargetDay(item.MeasurementStart)
	end, endValid := reviewTargetDay(item.MeasurementEnd)
	if !startValid || !endValid {
		return "Tanggal pengukuran belum lengkap"
	}
	if end.Before(start) {
		return "Urutan tanggal pengukuran perlu diperiksa"
	}
	if start.After(target) {
		return "Mulai setelah target lama"
	}
	if end.After(target) {
		return "Selesai setelah target lama"
	}
	return "Selesai paling lambat target lama"
}

func deadlineChangeTiming(item deadlineEvent) string {
	target, valid := reviewTargetDay(item.OldTarget)
	day, dayValid := reviewTargetDay(item.Day)
	if !valid || !dayValid {
		return "Tanggal pembanding belum lengkap / perlu diperiksa"
	}
	if day.After(target) {
		return "Sesudah target lama"
	}
	return "Paling lambat target lama"
}

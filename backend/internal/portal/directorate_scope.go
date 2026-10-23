package portal

import (
	"context"
	"fmt"
	"net/http"
)

type directorateScopeKey struct{}

// Internal cohort validation only. Public routes use api.scoped, which also
// derives and enforces the current user's authorized directorate.
func withDirectorateScope(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := ""
		switch r.URL.Query().Get("directorate") {
		case "":
		case "mrb":
			code = "SNSU_MRB"
		case "tk":
			code = "SNSU_TK"
		default:
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Cakupan direktorat tidak valid"})
			return
		}
		if field := r.URL.Query().Get("field"); code != "" && field != "" && fieldDirectorate(field) != code {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Laboratorium di luar cakupan direktorat"})
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), directorateScopeKey{}, code)))
	}
}

func (api *spartaAPI) reportField(r *http.Request) string {
	if api.division != "" {
		return api.division
	}
	return r.URL.Query().Get("field")
}

// The older workbook events have no FK to the SQL event table. Use source IDs
// where supplied; otherwise an order can establish a directorate only when
// every matching request belongs to it. Never choose a request by order alone.
func workbookActivityScopeSQL(parameter int) string {
	return fmt.Sprintf(`($%[1]d::text='' OR CASE
        WHEN COALESCE(data_mentah->>'ID Pendaftarankalibrasi','')<>'' THEN
            EXISTS (SELECT 1 FROM sparta_permohonan_aktif p JOIN laboratorium l ON l.id=p.laboratorium_id
                WHERE p.sumber='SPARTA' AND p.tabel_sumber='tb_pendaftarankalibrasi'
                AND p.id_sumber=data_mentah->>'ID Pendaftarankalibrasi' AND l.kode_direktorat::text=$%[1]d)
        WHEN COALESCE(data_mentah->>'ID Pendaftarankalibrasi Detil','')<>'' THEN
            EXISTS (SELECT 1 FROM sparta_rincian_aktif d JOIN sparta_permohonan_aktif p ON p.id=d.permohonan_id
                JOIN laboratorium l ON l.id=p.laboratorium_id WHERE d.sumber='SPARTA'
                AND d.tabel_sumber='tb_pendaftarankalibrasi_detil'
                AND d.id_sumber=data_mentah->>'ID Pendaftarankalibrasi Detil' AND l.kode_direktorat::text=$%[1]d)
        ELSE COALESCE(data_mentah->>'No. Order','')<>'' AND data_mentah->>'No. Order' IN
            (SELECT p.nomor_pesanan FROM sparta_permohonan_aktif p LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
             WHERE p.sumber='SPARTA' AND p.jenis_layanan='kalibrasi' GROUP BY p.nomor_pesanan
             HAVING bool_and(COALESCE(l.kode_direktorat::text,'')=$%[1]d)) END)`, parameter)
}

func directorateScope(ctx context.Context) string {
	code, _ := ctx.Value(directorateScopeKey{}).(string)
	return code
}

func explorationScopeName(ctx context.Context, field string) string {
	if field == "" && directorateScope(ctx) == "SNSU_MRB" {
		return "SNSU MRB"
	}
	if field == "" && directorateScope(ctx) == "SNSU_TK" {
		return "SNSU TK"
	}
	return explorationFieldNames[field]
}

func scopeMrbPerformance(data mrbPerformanceData) mrbPerformanceData {
	charts := make([]mrbPlot, len(data.Charts))
	for i, plot := range data.Charts {
		scoped := mrbScopedPlot(plot)
		if plot.ID == "cmc-profile" || plot.ID == "cmc-count" {
			scoped.Note = "Stok CMC laboratorium MRB yang dilaporkan, bukan jumlah pengajuan baru. Laboratorium dibandingkan sebagai kategori terpisah, dengan tahun dipisahkan per seri."
			scoped.Observations = nil
			for _, observation := range plot.Observations {
				for _, category := range scoped.Categories {
					if observation.Category == category {
						scoped.Observations = append(scoped.Observations, observation)
						break
					}
				}
			}
		}
		charts[i] = scoped
	}
	data.Charts = charts
	return data
}

package portal

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type portalUserKey struct{}

func portalProfile(role string) string {
	switch role {
	case "admin_data_manager", "admin_data_technical":
		return "admin"
	case "snsu_deputy":
		return "deputy"
	case "snsu_tk_director", "snsu_tk_viewer":
		return "tk"
	case "snsu_mrb_director", "director_viewer":
		return "mrb"
	case "lab_staff", "lab_head", "lab_executor", "lab_supervisor":
		return "lab"
	case "up_pic":
		return "up"
	case "akip_operator", "akip_reviewer":
		return "akip"
	case "service_followup_mrb":
		return "service"
	case "cooperation_mrb", "cooperation_tk", "cooperation_snsu":
		return "cooperation"
	default:
		return ""
	}
}

func fieldDirectorate(field string) string {
	switch field {
	case "massa", "panjang", "akustik", "radiasipengion", "biologi":
		return "SNSU_MRB"
	case "pr", "kelistrikan", "waktu&frekuensi", "suhu", "metkim", "kimia":
		return "SNSU_TK"
	default:
		return ""
	}
}

// A query can narrow an authorized cohort, never widen it. Missing directorate
// defaults to the director's own scope; only the deputy can read both.
func resolvePortalScope(profile string, query url.Values) (string, int, error) {
	requested := ""
	switch query.Get("directorate") {
	case "":
	case "mrb":
		requested = "SNSU_MRB"
	case "tk":
		requested = "SNSU_TK"
	default:
		return "", 400, fmt.Errorf("Cakupan direktorat tidak valid")
	}
	scope := requested
	switch profile {
	case "deputy":
	case "mrb", "tk":
		scope = map[string]string{"mrb": "SNSU_MRB", "tk": "SNSU_TK"}[profile]
		if requested != "" && requested != scope {
			return "", 403, fmt.Errorf("Direktorat di luar akses akun")
		}
	default:
		return "", 403, fmt.Errorf("Role portal belum tersedia untuk akun ini")
	}
	for _, key := range []string{"field", "division"} {
		if field := query.Get(key); field != "" {
			code := fieldDirectorate(field)
			if code == "" {
				return "", 400, fmt.Errorf("Laboratorium tidak valid")
			}
			if scope != "" && scope != code {
				return "", 403, fmt.Errorf("Laboratorium di luar akses akun")
			}
		}
	}
	return scope, 200, nil
}

func restrictedMRBSource(path string, query url.Values) bool {
	return query.Get("view") == "mrb" && !isPNBPMetric(query.Get("metric")) || query.Get("view") == "mrq" ||
		path == "/api/analytics/mrb-performance" || path == "/api/analytics/mrq-dashboard" || path == "/api/analytics/mrq-dashboard/records" ||
		path == "/api/analytics/budget-outputs" || path == "/api/analytics/budget-outputs/export" ||
		path == "/api/analytics/mrb-performance/export" && query.Get("workbook") != "certificates"
}

func (api *spartaAPI) scoped(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := api.currentUser(r.Context(), r)
		if err != nil {
			writeJSON(w, 401, map[string]string{"error": "Silakan masuk"})
			return
		}
		profile := user.Profile
		scope, status, err := resolvePortalScope(profile, r.URL.Query())
		if err != nil {
			writeJSON(w, status, map[string]string{"error": err.Error()})
			return
		}
		if scope == "SNSU_TK" && restrictedMRBSource(r.URL.Path, r.URL.Query()) {
			writeJSON(w, 403, map[string]string{"error": "Sumber MRB tidak tersedia untuk cakupan TK"})
			return
		}
		ctx := context.WithValue(r.Context(), portalUserKey{}, user)
		ctx = context.WithValue(ctx, directorateScopeKey{}, scope)
		next(w, r.WithContext(ctx))
	}
}

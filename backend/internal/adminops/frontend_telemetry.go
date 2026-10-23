package adminops

import (
	"net/http"
	"regexp"
	"strings"
	"time"
)

var observedPage = regexp.MustCompile(`^/(?:scientific|qms|services|financial|cooperation|sistu|admin-data)/[a-z][a-z-]{0,47}$`)

func validObservedPage(v string) bool {
	return v == "/" || v == "/admin-data" || v == "/cooperation" || observedPage.MatchString(v)
}

type uiAllowance struct {
	minute int64
	count  int
}

func (h *Handler) acceptFrontend(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if h.cfg.AuthorizeFrontend == nil {
		fail(w, 403, "SESSION_REQUIRED", "Sesi aplikasi diperlukan")
		return
	}
	actor, ok := h.cfg.AuthorizeFrontend(w, r)
	if !ok {
		return
	}
	if !sameOrigin(r, h.cfg.PublicOrigin) {
		fail(w, 403, "ORIGIN_REJECTED", "Asal permintaan tidak diizinkan")
		return
	}
	var in struct {
		Page      string `json:"page"`
		Event     string `json:"event"`
		Code      string `json:"code"`
		RequestID string `json:"requestId"`
	}
	if !decodeAction(w, r, &in) {
		return
	}
	if !validObservedPage(in.Page) || !containsWord(in.Event, []string{"page_view", "frontend_error", "export_requested"}) || strings.ToLower(in.Event) != in.Event || (in.RequestID != "" && !validID(in.RequestID)) || (in.Event != "frontend_error" && (in.Code != "" || in.RequestID != "")) || (in.Event == "frontend_error" && !containsWord(in.Code, []string{"UI_LOAD_FAILED", "UNHANDLED_FRONTEND_ERROR", "EXPORT_FAILED"})) {
		fail(w, 400, "INVALID_OBSERVATION", "Observasi halaman tidak didukung")
		return
	}
	now := time.Now().UTC()
	minute := now.Unix() / 60
	h.uiMutex.Lock()
	if h.uiLimits == nil {
		h.uiLimits = map[string]uiAllowance{}
	}
	if len(h.uiLimits) >= 1024 {
		for id, value := range h.uiLimits {
			if value.minute < minute {
				delete(h.uiLimits, id)
			}
		}
	}
	allowance, exists := h.uiLimits[actor.ID]
	accepted := true
	if !exists && len(h.uiLimits) >= 1024 {
		accepted = false
	} else {
		if allowance.minute != minute {
			allowance = uiAllowance{minute: minute}
		}
		if allowance.count >= 60 {
			accepted = false
		} else {
			allowance.count++
			h.uiLimits[actor.ID] = allowance
		}
	}
	h.uiMutex.Unlock()
	if !accepted {
		h.dropped.Add(1)
		respond(w, 202, map[string]bool{"accepted": false})
		return
	}
	observation := requestObservation{At: now, Route: in.Page, RequestID: in.RequestID, Kind: "frontend", UIEvent: in.Event, Code: in.Code}
	select {
	case h.telemetry <- observation:
		respond(w, 202, map[string]bool{"accepted": true})
	default:
		h.dropped.Add(1)
		respond(w, 202, map[string]bool{"accepted": false})
	}
}

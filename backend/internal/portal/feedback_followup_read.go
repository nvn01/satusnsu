package portal

import (
	"context"
	"fmt"
	"net/http"
	"sort"
)

type feedbackAccess struct {
	user     signedInUser
	scope    string
	labs     []feedbackLab
	editable bool
}

func (a feedbackAccess) allows(id string) bool {
	for _, l := range a.labs {
		if l.ID == id {
			return true
		}
	}
	return false
}
func feedbackRespondError(w http.ResponseWriter, err error) {
	code, message := feedbackErrorCode(err)
	writeJSON(w, code, map[string]string{"error": message})
}
func (api *spartaAPI) feedbackAuthorize(r *http.Request) (feedbackAccess, error) {
	a := feedbackAccess{labs: []feedbackLab{}}
	user, err := api.currentUser(r.Context(), r)
	if err != nil {
		status, message := sessionProblem(err)
		return a, feedbackFail(status, message)
	}
	a.user = user
	switch user.Profile {
	case "service":
		a.scope = "SNSU_MRB"
		a.editable = user.Role == "service_followup_mrb"
		if d := r.URL.Query().Get("directorate"); d != "" && d != "mrb" {
			return a, feedbackFail(403, "Tim Layanan ini menangani masukan MRB")
		}
	case "lab":
		if r.URL.Query().Get("directorate") != "" {
			return a, feedbackFail(403, "Gunakan cakupan laboratorium akun")
		}
	default:
		scope, status, e := resolvePortalScope(user.Profile, r.URL.Query())
		if e != nil {
			return a, feedbackFail(status, e.Error())
		}
		a.scope = scope
	}
	rows, err := api.db.Query(r.Context(), `SELECT id::text,kode,nama,kode_direktorat::text FROM laboratorium WHERE aktif AND ($1='' OR kode_direktorat::text=$1) ORDER BY nama`, a.scope)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	for rows.Next() {
		var l feedbackLab
		if err = rows.Scan(&l.ID, &l.Code, &l.Name, &l.Directorate); err != nil {
			return a, err
		}
		if user.Profile == "lab" {
			allowed := false
			for _, m := range user.Laboratories {
				if m.ID == l.ID {
					allowed = true
				}
			}
			if !allowed {
				continue
			}
		}
		// Use the same canonical field as the imported request, without deriving access from it.
		l.Field = feedbackFieldForLab(l.Code)
		a.labs = append(a.labs, l)
	}
	if err = rows.Err(); err != nil {
		return a, err
	}
	if len(a.labs) == 0 {
		return a, feedbackFail(403, "Keanggotaan laboratorium belum tersedia")
	}
	return a, nil
}

// A stable native source link wins over a content key after re-import/correction.
// No survey text is copied into the operational tables.
func loadFeedbackItems(ctx context.Context, db feedbackDB, a feedbackAccess) ([]feedbackItem, error) {
	raw, err := loadSurveyFeedback(ctx, db, a.scope, 0, "", "")
	if err != nil {
		return nil, err
	}
	sourceIDs := []string{}
	scoped := []surveyResponse{}
	names := map[string]string{}
	for _, l := range a.labs {
		names[l.ID] = l.Name
	}
	for _, v := range raw {
		if a.allows(v.LabID) {
			scoped = append(scoped, v)
			sourceIDs = append(sourceIDs, v.SourceID)
		}
	}
	type link struct {
		id, key, lab string
		revision     int
		latest       *feedbackEvent
	}
	links := map[string]link{}
	rows, err := db.Query(ctx, `SELECT s.id_umpanbalik,c.id::text,c.kunci_awal,c.laboratorium_id::text,c.revisi
 FROM sumber_tindak_lanjut_masukan s JOIN tindak_lanjut_masukan c ON c.id=s.tindak_lanjut_id WHERE s.id_umpanbalik=ANY($1::text[])`, sourceIDs)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var native string
		var l link
		if err = rows.Scan(&native, &l.id, &l.key, &l.lab, &l.revision); err != nil {
			rows.Close()
			return nil, err
		}
		links[native] = l
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	groups := map[string][]surveyResponse{}
	keys := []string{}
	for _, v := range scoped {
		k := surveyFeedbackID(v)
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], v)
	}
	result := []feedbackItem{}
	index := map[string]int{}
	for _, contentKey := range keys {
		group := groups[contentKey]
		first := group[0]
		stored := link{}
		for _, v := range group {
			if l, ok := links[v.SourceID]; ok {
				if l.lab != v.LabID || stored.id != "" && stored.id != l.id {
					return nil, fmt.Errorf("feedback source identity conflict")
				}
				stored = l
			}
		}
		key := contentKey
		if stored.key != "" {
			key = stored.key
		}
		if _, ok := index[key]; ok {
			// Previously identical source rows now disagree. Do not silently pick
			// one comment/year/order or apply its saved handling to the other.
			return nil, fmt.Errorf("feedback source rows have diverged")
		}
		item := feedbackItem{Key: key, CaseID: stored.id, LabID: first.LabID, Lab: names[first.LabID], Field: first.Field, Directorate: first.Directorate, Year: first.Year, Date: first.Date, Registration: first.Registration, Order: first.Order, Comment: first.Comment, Status: "UNTRACKED", Revision: stored.revision, Sources: []feedbackSource{}}
		for _, v := range group {
			item.Sources = append(item.Sources, feedbackSource{v.SourceID, v.ID})
		}
		index[key] = len(result)
		result = append(result, item)
	}
	caseIDs := []string{}
	for _, v := range result {
		if v.CaseID != "" {
			caseIDs = append(caseIDs, v.CaseID)
		}
	}
	events, err := loadFeedbackEvents(ctx, db, caseIDs, true)
	if err != nil {
		return nil, err
	}
	for i := range result {
		if history := events[result[i].CaseID]; len(history) > 0 {
			e := history[0]
			result[i].Latest = &e
			result[i].Status = e.Status
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Date != result[j].Date {
			return result[i].Date > result[j].Date
		}
		return result[i].Key < result[j].Key
	})
	return result, nil
}
func loadFeedbackEvents(ctx context.Context, db feedbackDB, ids []string, latest bool) (map[string][]feedbackEvent, error) {
	result := map[string][]feedbackEvent{}
	query := `SELECT e.tindak_lanjut_id::text,e.id::text,e.revisi,e.kode_status,e.tanggapan,e.tindakan,e.referensi_bukti,e.catatan,
 COALESCE(e.tanggal_kejadian::text,''),e.dicatat_pada::text,e.aktor_id::text,u.nama_tampilan,e.penanggung_jawab_id::text,p.nama_tampilan
 FROM riwayat_tindak_lanjut_masukan e JOIN pengguna u ON u.id=e.aktor_id JOIN pengguna p ON p.id=e.penanggung_jawab_id
 WHERE e.tindak_lanjut_id=ANY($1::uuid[])`
	if latest {
		query += ` AND e.revisi=(SELECT max(x.revisi) FROM riwayat_tindak_lanjut_masukan x WHERE x.tindak_lanjut_id=e.tindak_lanjut_id)`
	}
	rows, err := db.Query(ctx, query+` ORDER BY e.revisi DESC`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var e feedbackEvent
		if err = rows.Scan(&id, &e.ID, &e.Revision, &e.Status, &e.Response, &e.Action, &e.Evidence, &e.Notes, &e.OccurredOn, &e.RecordedAt, &e.Actor.ID, &e.Actor.Name, &e.Assignee.ID, &e.Assignee.Name); err != nil {
			return nil, err
		}
		result[id] = append(result[id], e)
	}
	return result, rows.Err()
}
func feedbackOperators(ctx context.Context, db feedbackDB) ([]feedbackPerson, error) {
	result := []feedbackPerson{}
	rows, err := db.Query(ctx, `SELECT DISTINCT u.id::text,u.nama_tampilan FROM pengguna u JOIN hak_akses g ON g.pengguna_id=u.id
 JOIN peran p ON p.id=g.peran_id JOIN aplikasi a ON a.id=g.aplikasi_id
 WHERE u.status_akun='ACTIVE' AND g.aktif AND g.berlaku_mulai<=now() AND (g.berlaku_sampai IS NULL OR g.berlaku_sampai>now())
 AND a.kode='main-portal' AND a.aktif AND p.kode='service_followup_mrb' ORDER BY u.nama_tampilan`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p feedbackPerson
		if err = rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}
func feedbackFind(items []feedbackItem, key string) (feedbackItem, error) {
	for _, v := range items {
		if v.Key == key {
			return v, nil
		}
	}
	return feedbackItem{}, feedbackFail(404, "Masukan tidak ditemukan dalam cakupan akun")
}
func (api *spartaAPI) feedbackRead(r *http.Request) (feedbackAccess, []feedbackItem, error) {
	a, err := api.feedbackAuthorize(r)
	if err != nil {
		return a, nil, err
	}
	items, err := loadFeedbackItems(r.Context(), api.db, a)
	return a, items, err
}
func (api *spartaAPI) feedbackList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	a, items, err := api.feedbackRead(r)
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	f, err := parseFeedbackFilter(r.URL.Query())
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	if f.field != "" {
		found := false
		for _, v := range items {
			if v.Field == f.field {
				found = true
			}
		}
		if !found && fieldDirectorate(f.field) == "" {
			feedbackRespondError(w, feedbackFail(400, "Laboratorium tidak valid"))
			return
		}
		// Validate even empty labs using current lab code, never an arbitrary field filter.
		if !feedbackFieldAllowed(a, f.field) {
			feedbackRespondError(w, feedbackFail(403, "Laboratorium di luar akses akun"))
			return
		}
	}
	years := []string{}
	seen := map[string]bool{}
	for _, v := range items {
		if !seen[v.Year] {
			years = append(years, v.Year)
			seen[v.Year] = true
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(years)))
	cohort := filterFeedback(items, f, false)
	counts := append([]feedbackStatus{}, feedbackStatuses...)
	labs := append([]feedbackLab{}, a.labs...)
	for _, v := range cohort {
		for i := range counts {
			if counts[i].Code == v.Status {
				counts[i].Count++
			}
		}
		for i := range labs {
			if labs[i].ID == v.LabID {
				labs[i].Count++
				labs[i].Field = v.Field
				if v.Status != "UNTRACKED" {
					labs[i].Tracked++
				}
			}
		}
	}
	// Include canonical fields for laboratories without comments as selectable empty cohorts.
	for i := range labs {
		if labs[i].Field == "" {
			labs[i].Field = feedbackFieldForLab(labs[i].Code)
		}
	}
	filtered := filterFeedback(items, f, true)
	total := len(filtered)
	pages := (total + 19) / 20
	if pages < 1 {
		pages = 1
	}
	if f.page > pages {
		f.page = pages
	}
	start := (f.page - 1) * 20
	end := start + 20
	if end > total {
		end = total
	}
	operators := []feedbackPerson{}
	if a.editable {
		operators, err = feedbackOperators(r.Context(), api.db)
		if err != nil {
			feedbackRespondError(w, err)
			return
		}
	}
	writeJSON(w, 200, map[string]any{"items": filtered[start:end], "total": total, "cohortTotal": len(cohort), "page": f.page, "pages": pages, "statuses": counts, "laboratories": labs, "years": years, "canEdit": a.editable, "operators": operators, "source": "SPARTA · tb_umpanbalik · kritik dan saran", "scope": a.scope, "sourceNote": "Satu masukan per order, laboratorium, tahun dan teks yang sama. Baris sumber tetap ditautkan. Tanggal survei mengikuti sumber; status tindak lanjut berasal dari catatan Tim Layanan."})
}
func feedbackFieldForLab(code string) string {
	return map[string]string{"SNSU-MASSA": "massa", "SNSU-PANJANG": "panjang", "SNSU-AKUSTIK-VIBRASI": "akustik", "SNSU-RADIASI-PENGION": "radiasipengion", "SNSU-BIOLOGI": "biologi", "SNSU-SUHU": "suhu", "SNSU-KELISTRIKAN": "kelistrikan", "SNSU-FOTOMETRI-RADIOMETRI": "pr", "SNSU-WAKTU-FREKUENSI": "waktu&frekuensi", "SNSU-KIMIA": "metkim"}[code]
}
func feedbackFieldAllowed(a feedbackAccess, field string) bool {
	for _, l := range a.labs {
		if l.Field == field {
			return true
		}
	}
	return false
}
func (api *spartaAPI) feedbackDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	_, items, err := api.feedbackRead(r)
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	item, err := feedbackFind(items, r.PathValue("key"))
	if err != nil {
		feedbackRespondError(w, err)
		return
	}
	history := []feedbackEvent{}
	if item.CaseID != "" {
		all, e := loadFeedbackEvents(r.Context(), api.db, []string{item.CaseID}, false)
		if e != nil {
			feedbackRespondError(w, e)
			return
		}
		history = all[item.CaseID]
	}
	writeJSON(w, 200, map[string]any{"item": item, "history": history})
}

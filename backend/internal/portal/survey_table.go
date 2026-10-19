package portal

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type surveyRequest struct {
	Registration, Order, Field, Directorate string
}

type surveyResponse struct {
	ID, SourceID, OrderRef, Registration, Order, Field, Directorate, Date, Year string
	LabID                                                                       string
	Answers                                                                     [19]string
	Comment                                                                     string
}

// The source has no version id. Classify only by the question columns with
// recorded answers, never by an assumed changeover year or question wording.
func surveyForm(item surveyResponse) string {
	for _, value := range item.Answers[10:] {
		if strings.TrimSpace(value) != "" {
			return "p19"
		}
	}
	if strings.TrimSpace(item.Answers[9]) != "" {
		return "p10"
	}
	for _, value := range item.Answers[:9] {
		if strings.TrimSpace(value) != "" {
			return "p9"
		}
	}
	return "unknown"
}

func surveyFormLabel(form string) string {
	return map[string]string{"p9": "P1–P9", "p10": "P1–P10", "p19": "P1–P19", "unknown": "Belum dapat dikenali"}[form]
}

// attr_noorder contains attr_urut (the registration number), not the request's
// primary id. Require the complete registration/order pair and one matching
// request globally before applying the user's directorate scope.
var surveyOrderPattern = regexp.MustCompile(`^\s*([0-9]+)\s+([EI]-[0-9]{2}-[0-9]{2}-[0-9]+)\s*$`)

func linkSurveyResponses(raw []surveyResponse, requests []surveyRequest, scope string) []surveyResponse {
	pairs := map[string]surveyRequest{}
	counts := map[string]int{}
	for _, p := range requests {
		key := strings.TrimSpace(p.Registration) + "\x00" + strings.TrimSpace(p.Order)
		counts[key]++
		pairs[key] = p
	}
	ids := map[string]int{}
	for _, item := range raw {
		ids[item.SourceID]++
	}
	result := []surveyResponse{}
	for _, item := range raw {
		if item.SourceID == "" || ids[item.SourceID] != 1 {
			continue
		}
		match := surveyOrderPattern.FindStringSubmatch(item.OrderRef)
		if match == nil {
			continue
		}
		key := match[1] + "\x00" + match[2]
		p, exists := pairs[key]
		if !exists || counts[key] != 1 || p.Directorate == "" || scope != "" && p.Directorate != scope {
			continue
		}
		item.Registration, item.Order = match[1], match[2]
		item.Field, item.Directorate = p.Field, p.Directorate
		result = append(result, item)
	}
	return result
}

func (api *spartaAPI) surveyTable(r *http.Request) (*tableData, int, error) {
	year, field, err := explorationFilter(r.URL.Query(), 2021, true)
	if err != nil {
		return nil, 400, err
	}
	metric := r.URL.Query().Get("metric")
	if metric != "responses" && metric != "answers" && metric != "scores" && metric != "comments" && metric != "topics" {
		return nil, 400, errors.New("Metrik survei tidak valid")
	}
	form := r.URL.Query().Get("form")
	if form != "" && form != "p9" && form != "p10" && form != "p19" {
		return nil, 400, errors.New("Pola isian survei tidak valid")
	}
	if metric == "scores" && form == "" {
		return nil, 400, errors.New("Pilih satu pola isian untuk membandingkan skor pertanyaan")
	}
	if metric == "comments" || metric == "topics" {
		return api.surveyFeedbackTable(r, year, field, metric, form)
	}
	rows, err := api.db.Query(r.Context(), `
		SELECT COALESCE(p.nomor_registrasi,''),COALESCE(p.nomor_pesanan,''),
		       COALESCE(p.bidang_sumber,''),COALESCE(l.kode_direktorat::text,'')
		FROM permohonan_layanan p LEFT JOIN laboratorium l ON l.id=p.laboratorium_id
		WHERE p.sumber='SPARTA' AND p.tabel_sumber='tb_pendaftarankalibrasi' AND NOT p.dihapus_di_sumber`)
	if err != nil {
		return nil, 503, errors.New("Sumber permohonan survei belum dapat dimuat")
	}
	requests := []surveyRequest{}
	for rows.Next() {
		var p surveyRequest
		if err = rows.Scan(&p.Registration, &p.Order, &p.Field, &p.Directorate); err != nil {
			rows.Close()
			return nil, 503, errors.New("Sumber permohonan survei belum dapat dibaca")
		}
		p.Field = sourceField(p.Field)
		requests = append(requests, p)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, 503, errors.New("Sumber permohonan survei belum dapat dibaca")
	}
	// Read the latest complete imported table. Contacts and free-text customer
	// comments are not selected for raw response/answer analyses or their exports.
	rows, err = api.db.Query(r.Context(), `
		WITH latest AS (
		 SELECT c.batch_impor_id FROM cakupan_impor c JOIN batch_impor b ON b.id=c.batch_impor_id
		 WHERE c.tabel_sumber='tb_umpanbalik' AND b.sistem_sumber='SPARTA' AND b.status='APPLIED'
		 ORDER BY b.diterapkan_pada DESC NULLS LAST,b.id DESC LIMIT 1
		)
		SELECT r.id::text,COALESCE(d->>'id_umpanbalik',''),COALESCE(d->>'attr_noorder',''),
		       COALESCE(d->>'attr_tanggal_ikm',''),COALESCE(d->>'attr_tahun',''),
		       (SELECT jsonb_object_agg(k.key,k.value) FROM jsonb_each(d) k WHERE k.key ~ '^p([1-9]|1[0-9])$')
		FROM baris_impor r JOIN latest b ON b.batch_impor_id=r.batch_impor_id
		CROSS JOIN LATERAL (SELECT r.data_mentah d) x
		WHERE r.lembar_sumber='tb_umpanbalik' ORDER BY r.nomor_baris_sumber,r.id`)
	if err != nil {
		return nil, 503, errors.New("Jawaban survei belum dapat dimuat")
	}
	defer rows.Close()
	raw := []surveyResponse{}
	for rows.Next() {
		var item surveyResponse
		var answers []byte
		if err = rows.Scan(&item.ID, &item.SourceID, &item.OrderRef, &item.Date, &item.Year, &answers); err != nil {
			return nil, 503, errors.New("Jawaban survei belum dapat dibaca")
		}
		values := map[string]*string{}
		if err = json.Unmarshal(answers, &values); err != nil {
			return nil, 503, errors.New("Format jawaban survei belum dapat dibaca")
		}
		for i := range item.Answers {
			if value := values["p"+strconv.Itoa(i+1)]; value != nil {
				item.Answers[i] = strings.TrimSpace(*value)
			}
		}
		item.Date = tableDay(item.Date)
		raw = append(raw, item)
	}
	if err = rows.Err(); err != nil {
		return nil, 503, errors.New("Jawaban survei belum dapat dibaca")
	}
	items := linkSurveyResponses(raw, requests, directorateScope(r.Context()))
	selected := []surveyResponse{}
	for _, item := range items {
		if (year == 0 || item.Year == strconv.Itoa(year)) && (field == "" || item.Field == field) && (form == "" || surveyForm(item) == form) {
			selected = append(selected, item)
		}
	}
	return buildSurveyFormTable(selected, metric, explorationScopeName(r.Context(), field), form), 200, nil
}

func buildSurveyTable(items []surveyResponse, metric, scope string) *tableData {
	return buildSurveyFormTable(items, metric, scope, "")
}

func buildSurveyFormTable(items []surveyResponse, metric, scope, form string) *tableData {
	columns := []tableColumn{{"No. Order", "text"}, {"No. Registrasi", "text"}, {"Bidang", "text"}, {"Tanggal Survei", "date"}, {"Tahun Survei", "text"}}
	groups := []string{"Bidang", "Jenis Order", "Tahun Survei", "Pola Isian", "Bulan"}
	title := "Isian survei SPARTA · " + scope
	questions := 9 // Preserve the old explicitly P1–P9 endpoint for saved links.
	if form == "p10" {
		questions = 10
	}
	if form == "p19" {
		questions = 19
	}
	questionRange := "P1–P" + strconv.Itoa(questions)
	if metric == "answers" || metric == "scores" {
		columns = append(columns, tableColumn{"Pertanyaan", "text"}, tableColumn{"Nilai Jawaban", "text"})
		groups = append([]string{"Nilai Jawaban", "Pertanyaan"}, groups...)
		title = "Jawaban survei " + questionRange + " · " + scope
		if metric == "scores" {
			groups = []string{"Pertanyaan"}
			title = "Skor pertanyaan survei " + questionRange + " · " + scope
		}
	} else {
		for i := 1; i <= 19; i++ {
			columns = append(columns, tableColumn{"P" + strconv.Itoa(i), "text"})
		}
	}
	columns = append(columns, tableColumn{"Pola Isian", "text"})
	data := newExplorationTable(title, "Tanggal pengisian survei", columns, groups)
	data.SourceLabel = "SQL SPARTA · tb_umpanbalik"
	data.DateCol = 3
	data.GrainNote = "Isian survei dicocokkan dengan nomor registrasi dan nomor order yang sama pada satu permohonan. Jumlah isian bukan pelanggan unik."
	if metric == "answers" || metric == "scores" {
		data.GrainNote += " Satu baris adalah satu jawaban " + questionRange + " dari satu isian. Angka mengikuti database, tanpa label puas/tidak puas atau perhitungan IKM resmi."
	}
	data.GrainNote += " Pola isian dibedakan dari kolom yang memiliki jawaban: P10 terisi berarti P1–P10; jawaban P11–P19 berarti P1–P19; selebihnya P1–P9. Database belum menyediakan identitas versi formulir atau definisi angka yang lengkap."
	if metric == "scores" {
		data.GrainNote = "Satu baris adalah satu jawaban dari satu isian survei yang terkait satu pasangan registrasi/order. Skala 1–4: 1 terendah dan 4 tertinggi; nilai lebih tinggi berarti penilaian lebih baik sesuai konfirmasi mentor. Rata-rata per pertanyaan hanya memakai jawaban 1–4. Kosong dan nilai di luar skala tetap tersedia di rincian, tetapi tidak dihitung sebagai nol. Pola " + questionRange + " dianalisis tersendiri; kode pertanyaan belum dilengkapi teks pertanyaan. Ini rata-rata jawaban, bukan perhitungan IKM resmi."
	}
	for _, item := range items {
		if form != "" && surveyForm(item) != form {
			continue
		}
		base := []any{item.Order, item.Registration, explorationLabName(item.Field), item.Date, item.Year}
		extra := map[string]string{"ID Survei": item.SourceID, "Direktorat": item.Directorate}
		if metric == "answers" || metric == "scores" {
			for i, answer := range item.Answers[:questions] {
				value := answer
				if value == "" {
					value = "Belum diisi"
				}
				question := "P" + strconv.Itoa(i+1)
				var cell any = value
				if metric == "scores" {
					if parsed, err := strconv.ParseFloat(value, 64); err == nil {
						cell = parsed
					}
				}
				cells := append(append([]any{}, base...), question, cell, surveyFormLabel(surveyForm(item)))
				addExplorationRow(data, "survey:"+item.ID+":"+question, "tb_umpanbalik", item.SourceID, item.Date, cells, extra)
			}
		} else {
			cells := append([]any{}, base...)
			for _, value := range item.Answers {
				cells = append(cells, value)
			}
			cells = append(cells, surveyFormLabel(surveyForm(item)))
			addExplorationRow(data, "survey:"+item.ID, "tb_umpanbalik", item.SourceID, item.Date, cells, extra)
		}
	}
	return data
}

func configureSurveyChart(data *tableData, metric string) {
	if metric == "scores" {
		configureSurveyScores(data)
		return
	}
	if metric == "comments" || metric == "topics" {
		configureSurveyFeedbackChart(data)
		return
	}
	if metric == "responses" {
		data.Chart.ValueLabel = "Jumlah isian survei"
		return
	}
	data.Chart.ValueLabel = "Jumlah jawaban"
	if data.Chart.Group == "Nilai Jawaban" {
		order := map[string]int{"1": 1, "2": 2, "3": 3, "4": 4, "Belum diisi": 6}
		sortSurveyPoints(data.Chart.Points, order)
	} else if data.Chart.Group == "Pertanyaan" {
		order := map[string]int{}
		for i := 1; i <= 19; i++ {
			order["P"+strconv.Itoa(i)] = i
		}
		sortSurveyPoints(data.Chart.Points, order)
	}
}

func sortSurveyPoints(points []tablePoint, order map[string]int) {
	sort.SliceStable(points, func(i, j int) bool {
		a, b := order[points[i].Label], order[points[j].Label]
		if a == 0 {
			a = 5
		}
		if b == 0 {
			b = 5
		}
		if a == b {
			return points[i].Label < points[j].Label
		}
		return a < b
	})
}

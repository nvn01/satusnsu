package sistu

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Observation struct {
	Sequence int      `json:"sequence"`
	At       string   `json:"at"`
	Label    string   `json:"label"`
	Value    *float64 `json:"value"`
	Derived  bool     `json:"derived"`
	Cell     string   `json:"cell"`
}
type EnvironmentInput struct {
	Common
	Room          string        `json:"room"`
	Parameter     string        `json:"parameter"`
	Unit          string        `json:"unit"`
	Sensor        string        `json:"sensor"`
	AssetID       string        `json:"assetId"`
	Year          int           `json:"year"`
	Month         int           `json:"month"`
	TimePrecision string        `json:"timePrecision"`
	Lower         *float64      `json:"lower"`
	Upper         *float64      `json:"upper"`
	Criteria      string        `json:"criteria"`
	Source        string        `json:"source"`
	DocumentID    string        `json:"documentId"`
	State         string        `json:"state"`
	Notes         string        `json:"notes"`
	Points        []Observation `json:"points"`
}
type EnvironmentSeries struct {
	ID            string   `json:"id"`
	LaboratoryID  string   `json:"laboratoryId"`
	Room          string   `json:"room"`
	Parameter     string   `json:"parameter"`
	Unit          string   `json:"unit"`
	Sensor        string   `json:"sensor"`
	AssetID       string   `json:"assetId"`
	Year          int      `json:"year"`
	Month         int      `json:"month"`
	TimePrecision string   `json:"timePrecision"`
	Lower         *float64 `json:"lower"`
	Upper         *float64 `json:"upper"`
	Criteria      string   `json:"criteria"`
	Source        string   `json:"source"`
	DocumentID    string   `json:"documentId"`
	State         string   `json:"state"`
	Revision      int      `json:"revision"`
	Notes         string   `json:"notes"`
	Count         int      `json:"count"`
	Valid         int      `json:"valid"`
	Outside       int      `json:"outside"`
	Minimum       *float64 `json:"minimum"`
	Maximum       *float64 `json:"maximum"`
	Mean          *float64 `json:"mean"`
	UpdatedAt     string   `json:"updatedAt"`
}

const environmentQuery = `SELECT jsonb_build_object('id',s.id,'laboratoryId',s.laboratorium_id,'room',s.ruang,'parameter',s.parameter,'unit',s.satuan,'sensor',COALESCE(s.sensor,''),'assetId',COALESCE(s.alat_id::text,''),'year',s.tahun,'month',COALESCE(s.bulan,0),'timePrecision',s.ketelitian_waktu,'lower',s.batas_bawah,'upper',s.batas_atas,'criteria',COALESCE(s.referensi_batas,''),'source',s.referensi_sumber,'documentId',COALESCE(s.dokumen_id::text,''),'state',s.status_rekaman,'revision',s.revisi,'notes',COALESCE(s.catatan,''),'count',v.n,'valid',v.valid,'outside',v.outside,'minimum',v.minimum,'maximum',v.maximum,'mean',v.mean,'updatedAt',s.diperbarui_pada) FROM seri_lingkungan s CROSS JOIN LATERAL(SELECT count(*) n,count(nilai) valid,count(*) FILTER(WHERE nilai<s.batas_bawah OR nilai>s.batas_atas) outside,min(nilai) minimum,max(nilai) maximum,avg(nilai) mean FROM pengamatan_lingkungan WHERE seri_id=s.id) v WHERE s.laboratorium_id=ANY($1::uuid[]) ORDER BY s.tahun DESC,s.bulan DESC NULLS LAST,s.ruang,s.parameter,s.id`

var environmentUnits = map[string][]string{"TEMPERATURE": {"°C"}, "HUMIDITY": {"%"}, "PRESSURE": {"Pa", "hPa"}, "DENSITY": {"kg/m³"}}

func finite(v *float64) bool {
	return v == nil || (!math.IsNaN(*v) && !math.IsInf(*v, 0) && math.Abs(*v) <= 1e12)
}
func (v *EnvironmentInput) validate() error {
	v.Room = strings.TrimSpace(v.Room)
	if err := v.Common.validate(); err != nil {
		return err
	}
	if !text(v.Room, 240, true) || !slices.Contains(environmentUnits[v.Parameter], v.Unit) || !text(v.Sensor, 240, false) || !validDocumentID(v.AssetID) || !validDocumentID(v.DocumentID) || !dateValid("", v.Year) || v.Year == 0 || v.Month < 0 || v.Month > 12 || !slices.Contains([]string{"DATETIME", "ORDER"}, v.TimePrecision) || !slices.Contains(states, v.State) || !text(v.Source, 2000, true) || !text(v.Notes, 4000, v.State == "ARCHIVED") {
		return fail(400, "Ruang, parameter, satuan, periode atau sumber belum sesuai")
	}
	if !finite(v.Lower) || !finite(v.Upper) || v.Lower != nil && v.Upper != nil && *v.Lower > *v.Upper || !text(v.Criteria, 2000, v.Lower != nil || v.Upper != nil) {
		return fail(400, "Batas memerlukan rujukan yang berlaku pada ruang, parameter dan periode ini")
	}
	if len(v.Points) == 0 || len(v.Points) > 20000 {
		return fail(400, "Impor 1–20.000 pengamatan per seri")
	}
	seen := map[string]bool{}
	valid := 0
	zone := time.FixedZone("WIB", 7*3600)
	for i := range v.Points {
		p := &v.Points[i]
		p.Sequence = i + 1
		if !text(p.Label, 240, true) || !text(p.Cell, 120, true) || !finite(p.Value) {
			return fail(400, fmt.Sprintf("Label, sel atau nilai tidak valid pada baris %d", i+1))
		}
		if p.Value != nil {
			valid++
		}
		if v.TimePrecision == "DATETIME" {
			t, err := time.Parse(time.RFC3339, p.At)
			if err != nil || t.Nanosecond()%1000 != 0 || t.In(zone).Year() != v.Year || v.Month != 0 && int(t.In(zone).Month()) != v.Month {
				return fail(400, fmt.Sprintf("Waktu baris %d harus ISO 8601 dengan zona waktu, sesuai tahun/bulan seri", i+1))
			}
			key := t.UTC().Format(time.RFC3339Nano)
			if seen[key] {
				return fail(400, fmt.Sprintf("Waktu pengamatan berulang pada baris %d", i+1))
			}
			seen[key] = true
			p.At = key
		} else if p.At != "" {
			return fail(400, "Seri berurutan tanpa waktu pasti tidak boleh berisi tanggal rekaan")
		}
	}
	if valid == 0 {
		return fail(400, "Seri belum mempunyai nilai numerik")
	}
	return nil
}
func seriesKey(v EnvironmentInput) string {
	return requestHash("environment-series", struct {
		Room, Parameter, Unit, Sensor, Asset string
		Year, Month                          int
		Precision                            string
		Points                               []Observation
	}{strings.ToLower(v.Room), v.Parameter, v.Unit, strings.ToLower(v.Sensor), v.AssetID, v.Year, v.Month, v.TimePrecision, v.Points})
}
func existingEnvironment(ctx context.Context, db querier, v EnvironmentInput) (string, error) {
	raw, err := json.Marshal(v.Points)
	if err != nil {
		return "", err
	}
	var id string
	err = db.QueryRow(ctx, `SELECT COALESCE((SELECT s.id::text FROM seri_lingkungan s WHERE s.laboratorium_id=$1::uuid AND lower(trim(s.ruang))=lower(trim($2)) AND s.parameter=$3 AND s.satuan=$4 AND lower(trim(COALESCE(s.sensor,'')))=lower(trim($5)) AND s.tahun=$6 AND COALESCE(s.bulan,0)=$7 AND s.ketelitian_waktu=$8 AND (SELECT jsonb_agg(jsonb_build_array(extract(epoch FROM diamati_pada),nilai,turunan) ORDER BY urutan) FROM pengamatan_lingkungan WHERE seri_id=s.id)=(SELECT jsonb_agg(jsonb_build_array(extract(epoch FROM NULLIF(p->>'at','')::timestamptz),p->'value',p->'derived') ORDER BY n) FROM jsonb_array_elements($9::jsonb) WITH ORDINALITY v(p,n)) ORDER BY s.id LIMIT 1),'')`, v.LaboratoryID, v.Room, v.Parameter, v.Unit, v.Sensor, v.Year, v.Month, v.TimePrecision, raw).Scan(&id)
	return id, err
}
func (api *API) environment(w http.ResponseWriter, r *http.Request) {
	a, ids, err := api.scope(r)
	if err != nil {
		respondError(w, err)
		return
	}
	items, err := loadRows[EnvironmentSeries](r.Context(), api.db, environmentQuery, ids)
	if err == nil {
		items, err = filterCanonical(api, r, ids, items, "ENVIRONMENT", func(s EnvironmentSeries) string { return s.ID })
	}
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"laboratories": a.labs, "items": items})
}
func (api *API) getSeries(r *http.Request) (EnvironmentSeries, []Observation, error) {
	_, ids, err := api.scope(r)
	if err != nil {
		return EnvironmentSeries{}, nil, err
	}
	id, err := idValue(r)
	if err != nil {
		return EnvironmentSeries{}, nil, err
	}
	items, err := loadRows[EnvironmentSeries](r.Context(), api.db, strings.Replace(environmentQuery, "WHERE s.laboratorium_id=ANY($1::uuid[])", "WHERE s.laboratorium_id=ANY($1::uuid[]) AND s.id=$2::uuid", 1), ids, id)
	if err != nil {
		return EnvironmentSeries{}, nil, err
	}
	if len(items) != 1 {
		return EnvironmentSeries{}, nil, fail(404, "Seri tidak ditemukan dalam akses akun")
	}
	points, err := loadRows[Observation](r.Context(), api.db, `SELECT jsonb_build_object('sequence',urutan,'at',CASE WHEN diamati_pada IS NULL THEN '' ELSE replace((diamati_pada AT TIME ZONE 'UTC')::text,' ','T')||'Z' END,'label',label_sumber,'value',nilai,'derived',turunan,'cell',sel_sumber) FROM pengamatan_lingkungan WHERE seri_id=$1::uuid ORDER BY urutan`, id)
	return items[0], points, err
}
func (api *API) environmentDetail(w http.ResponseWriter, r *http.Request) {
	s, points, err := api.getSeries(r)
	if err != nil {
		respondError(w, err)
		return
	}
	history, err := historyM2(r.Context(), api.db, s.ID, "seri_lingkungan_id")
	if err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, map[string]any{"item": s, "points": points, "history": history})
}
func (api *API) previewEnvironment(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v EnvironmentInput
	if err := decode(w, r, &v); err != nil {
		respondError(w, err)
		return
	}
	if err := v.validate(); err != nil {
		respondError(w, err)
		return
	}
	a, err := api.authorize(r.Context(), r, api.db)
	if err == nil {
		err = a.writing(r, v.LaboratoryID)
	}
	if err == nil {
		err = relatedDocument(r.Context(), api.db, v.LaboratoryID, v.DocumentID)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	existing, err := existingEnvironment(r.Context(), api.db, v)
	if err != nil {
		respondError(w, err)
		return
	}
	valid, outside := 0, 0
	for _, p := range v.Points {
		if p.Value != nil {
			valid++
			if v.Lower != nil && *p.Value < *v.Lower || v.Upper != nil && *p.Value > *v.Upper {
				outside++
			}
		}
	}
	respond(w, 200, map[string]any{"count": len(v.Points), "valid": valid, "missing": len(v.Points) - valid, "outside": outside, "existingId": existing, "key": seriesKey(v), "preview": v.Points[:min(8, len(v.Points))]})
}
func (api *API) createEnvironment(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	var v EnvironmentInput
	if err := decode(w, r, &v); err != nil {
		respondError(w, err)
		return
	}
	if err := v.validate(); err != nil {
		respondError(w, err)
		return
	}
	if v.Revision != 0 {
		respondError(w, fail(409, "Seri baru dimulai dari revisi nol"))
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	err := relatedDocument(r.Context(), tx, v.LaboratoryID, v.DocumentID)
	if err == nil && v.AssetID != "" {
		var found bool
		err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM alat_laboratorium WHERE id=$1::uuid AND laboratorium_id=$2::uuid)`, v.AssetID, v.LaboratoryID).Scan(&found)
		if err == nil && !found {
			err = fail(400, "Sensor harus berasal dari laboratorium yang sama")
		}
	}
	if err != nil {
		respondError(w, err)
		return
	}
	key := seriesKey(v)
	_, err = tx.Exec(r.Context(), `SELECT pg_advisory_xact_lock(hashtextextended($1,12))`, v.LaboratoryID+":"+strings.ToLower(v.Room)+":"+v.Parameter+":"+v.Unit)
	var existing string
	if err == nil {
		existing, err = existingEnvironment(r.Context(), tx, v)
	}
	if err == nil && existing != "" {
		err = problem{status: 409, message: "Pengamatan yang sama sudah diimpor. Buka seri yang tersimpan.", existingID: existing}
	}
	if err != nil {
		respondError(w, err)
		return
	}
	var id string
	err = tx.QueryRow(r.Context(), `INSERT INTO seri_lingkungan(laboratorium_id,ruang,parameter,satuan,sensor,alat_id,tahun,bulan,ketelitian_waktu,batas_bawah,batas_atas,referensi_batas,referensi_sumber,kunci_rekaman_sumber,dokumen_id,status_rekaman,revisi,catatan) VALUES($1::uuid,$2,$3,$4,$5,$6::uuid,$7,$8,$9,$10,$11,$12,$13,$14,$15::uuid,$16,1,$17) RETURNING id::text`, v.LaboratoryID, v.Room, v.Parameter, v.Unit, nullable(v.Sensor), nullable(v.AssetID), v.Year, yearValue(v.Month), v.TimePrecision, v.Lower, v.Upper, nullable(v.Criteria), v.Source, key, nullable(v.DocumentID), v.State, nullable(v.Notes)).Scan(&id)
	if err == nil {
		var uuid pgtype.UUID
		_ = uuid.Scan(id)
		rows := make([][]any, 0, len(v.Points))
		for i, p := range v.Points {
			var at any
			if p.At != "" {
				at, _ = time.Parse(time.RFC3339, p.At)
			}
			rows = append(rows, []any{uuid, i + 1, at, p.Label, p.Value, p.Derived, p.Cell})
		}
		_, err = tx.CopyFrom(r.Context(), pgx.Identifier{"pengamatan_lingkungan"}, []string{"seri_id", "urutan", "diamati_pada", "label_sumber", "nilai", "turunan", "sel_sumber"}, pgx.CopyFromRows(rows))
	}
	// The event retains metadata and a content hash; immutable observations retain
	// all source values without duplicating thousands of them in an audit snapshot.
	if err == nil {
		snapshot := v
		snapshot.Points = nil
		err = eventM2(r, tx, a, v.Common, id, "ENVIRONMENT_IMPORTED", "seri_lingkungan_id", hash, map[string]any{"metadata": snapshot, "count": len(v.Points), "contentHash": key})
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, 1, 201)
}
func (api *API) updateEnvironment(w http.ResponseWriter, r *http.Request) {
	if !api.guard(w, r) {
		return
	}
	id, err := idValue(r)
	if err != nil {
		respondError(w, err)
		return
	}
	var v struct {
		Common
		State string `json:"state"`
		Notes string `json:"notes"`
	}
	if err = decode(w, r, &v); err == nil {
		err = v.Common.validate()
	}
	if err == nil && (!slices.Contains(states, v.State) || !text(v.Notes, 4000, v.State == "ARCHIVED")) {
		err = fail(400, "Status atau alasan pengarsipan belum sesuai")
	}
	if err != nil {
		respondError(w, err)
		return
	}
	hash := requestHash(r.URL.Path, v)
	tx, a, ok := api.begin(w, r, v.Common, hash)
	if !ok {
		return
	}
	defer tx.Rollback(r.Context())
	if err = lockedM2(r, tx, v.Common, id, "seri_lingkungan"); err == nil {
		_, err = tx.Exec(r.Context(), `UPDATE seri_lingkungan SET status_rekaman=$2,catatan=$3,revisi=revisi+1,diperbarui_pada=now() WHERE id=$1::uuid`, id, v.State, nullable(v.Notes))
	}
	if err == nil {
		err = eventM2(r, tx, a, v.Common, id, "ENVIRONMENT_UPDATED", "seri_lingkungan_id", hash, v)
	}
	if err != nil {
		respondError(w, err)
		return
	}
	complete(w, r, tx, id, v.Revision+1, 200)
}
func (api *API) exportEnvironment(w http.ResponseWriter, r *http.Request) {
	s, points, err := api.getSeries(r)
	if err != nil {
		respondError(w, err)
		return
	}
	rows := [][]string{}
	number := func(v *float64) string {
		if v == nil {
			return ""
		}
		return strconv.FormatFloat(*v, 'f', -1, 64)
	}
	for _, p := range points {
		kind := "Pengamatan"
		if p.Derived {
			kind = "Turunan sumber"
		}
		rows = append(rows, []string{s.Room, s.Parameter, s.Unit, p.At, p.Label, number(p.Value), kind, p.Cell, s.Source, s.State, number(s.Lower), number(s.Upper), s.Criteria})
	}
	if err = exportBook(w, "Lingkungan: blank tidak berarti nol; batas berlaku pada seri ini, bukan semua ruang/parameter. Jumlah sampel bukan durasi.", "lingkungan-sistu.xlsx", []string{"Ruang", "Parameter", "Satuan", "Waktu ISO", "Label sumber", "Nilai", "Asal nilai", "Sel sumber", "Sumber", "Status rekaman", "Batas bawah", "Batas atas", "Rujukan batas"}, rows); err != nil {
		respondError(w, err)
	}
}

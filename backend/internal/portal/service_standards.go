package portal

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

type serviceStandardDefinition struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	MasterLabel string `json:"masterLabel"`
	Days        *int   `json:"days"`
}

type serviceStandardObservation struct {
	SourceID    string `json:"sourceId"`
	Stage       string `json:"stage"`
	Target      int    `json:"target"`
	Realization int    `json:"realization"`
	Status      string `json:"status"`
}

type serviceStandardOrder struct {
	Laboratory     string                        `json:"laboratory"`
	LaboratoryCode string                        `json:"laboratoryCode"`
	SourceID       string                        `json:"sourceId"`
	Order          string                        `json:"order"`
	Registered     string                        `json:"registered"`
	StatusCode     string                        `json:"statusCode"`
	SourceStatus   string                        `json:"sourceStatus"`
	Certificate    string                        `json:"certificate"`
	ApplicationID  string                        `json:"applicationId"`
	Milestones     map[string]string             `json:"milestones"`
	Monitoring     []serviceStandardObservation  `json:"monitoring"`
	HasCertificate bool                          `json:"hasCertificate"`
	TargetChanges  []serviceStandardTargetChange `json:"targetChanges"`
}

type serviceStandardSource struct {
	PublicationID         string `json:"publicationId"`
	EvidencePublicationID string `json:"evidencePublicationId"`
	Revision              int64  `json:"revision"`
	BatchID               string `json:"batchId"`
	File                  string `json:"file"`
	Checksum              string `json:"sha256"`
	DeclaredSourceDate    string `json:"declaredSourceDate"`
	PilotFrom             string `json:"pilotFrom"`
	PilotThrough          string `json:"pilotThrough"`
}

type serviceStandardStage struct {
	serviceStandardDefinition
	Covered int `json:"covered"`
	Within  int `json:"within"`
	Late    int `json:"late"`
	Missing int `json:"missing"`
	Other   int `json:"other"`
}

type serviceStandardReview struct {
	Source         *serviceStandardSource      `json:"source"`
	Cohort         string                      `json:"cohort"`
	Orders         int                         `json:"orders"`
	CompleteReview int                         `json:"completeReview"`
	NoMonitoring   int                         `json:"noMonitoring"`
	Stages         []serviceStandardStage      `json:"stages"`
	Delay          serviceStandardDelaySummary `json:"delay"`
}

var serviceStandardLabels = []string{"Respons pendaftaran", "Pelaksanaan kalibrasi", "Penyeliaan", "Kalab", "Direktur"}

var serviceStandardDates = []struct{ Field, Label string }{
	{"tgl_konfirmasi_pendaftaran", "Konfirmasi pendaftaran"}, {"tgl_terima_upk", "Penerimaan UPK"},
	{"tgl_terima_lab", "Penerimaan lab"}, {"tgl_ukur_mulai", "Mulai pengukuran"},
	{"tgl_ukur_selesai", "Selesai pengukuran"}, {"tgl_laporan_selesai", "Selesai laporan"},
	{"tgl_penyeliaan", "Penyeliaan"}, {"tgl_draft_sertifikat", "Draf sertifikat"},
	{"tgl_verifikasi", "Verifikasi"}, {"tgl_persetujuan", "Persetujuan"},
	{"tgl_pengesahan", "Pengesahan"}, {"tgl_target_selesai", "Target selesai"},
	{"tgl_keluar_lab", "Keluar lab"}, {"tgl_serah_alat", "Serah alat"},
}

// This reader uses the published V2 evidence, including V2-only identities. It
// never substitutes V1 dates, candidate payloads, account roles or text reasons.
func (api *spartaAPI) serviceStandardTable(r *http.Request) (*tableData, int, error) {
	q := r.URL.Query()
	year, field, err := explorationFilter(q, 2017, true)
	if err != nil {
		return nil, 400, err
	}
	if field != "" && fieldDirectorate(field) != "SNSU_MRB" {
		return nil, 400, errors.New("Monitoring tahap tersedia untuk laboratorium MRB")
	}
	if directorateScope(r.Context()) == "SNSU_TK" {
		return nil, 403, errors.New("Monitoring MRB berada di luar cakupan TK")
	}
	if q.Get("customerType") != "" || q.Get("measurement") != "" && q.Get("subscope") == "" {
		return nil, 400, errors.New("Pilih sublingkup untuk jenis pengukuran; monitoring belum mendukung filter pelanggan")
	}
	cohort := q.Get("cohort")
	if cohort == "" {
		cohort = "pilot"
	}
	if cohort != "pilot" && cohort != "year" {
		return nil, 400, errors.New("Cakupan Standar Layanan tidak valid")
	}
	resolver, err := api.serviceSubscopeResolver(r, field)
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, 400, err
		}
		return nil, 503, errors.New("Pemetaan monitoring belum dapat dimuat")
	}
	var source serviceStandardSource
	err = api.db.QueryRow(r.Context(), `SELECT p.id::text,COALESCE(p.evidence_origin_id,p.id)::text,p.revision,
 b.id::text,b.nama_berkas_asli,b.checksum_berkas,COALESCE(p.declared_source_date::text,''),
 COALESCE((SELECT max(raw.data_mentah->>'tgl_pendaftaran') FROM sparta_identitas_aktif i
 JOIN baris_impor raw ON raw.id=i.source_row_id WHERE i.schema_version='V2'
 AND raw.data_mentah->>'tgl_pendaftaran' ~ '^20[0-9]{2}-[0-9]{2}-[0-9]{2}$'),'')
 FROM sparta_aktif a JOIN sparta_publikasi p ON p.id=a.publication_id
 JOIN batch_impor b ON b.id=p.v2_batch_id WHERE a.singleton`).Scan(&source.PublicationID, &source.EvidencePublicationID,
		&source.Revision, &source.BatchID, &source.File, &source.Checksum, &source.DeclaredSourceDate, &source.PilotThrough)
	if errors.Is(err, pgx.ErrNoRows) {
		return buildServiceStandardTable(nil, nil, nil, cohort), 200, nil
	}
	if err != nil {
		return nil, 503, errors.New("Versi monitoring SPARTA belum dapat dimuat")
	}
	latest, err := time.Parse(time.DateOnly, source.PilotThrough)
	if err != nil {
		return nil, 503, errors.New("Periode pilot monitoring belum dapat dibaca")
	}
	source.PilotFrom = time.Date(latest.Year(), latest.Month()-1, 1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	standards, err := api.db.Query(r.Context(), `SELECT id_sumber_teks,data_mentah->>'standar_layanan',
 NULLIF(data_mentah->>'hari','')::integer FROM baris_impor
 WHERE batch_impor_id=$1::uuid AND lembar_sumber='standar_layanan' ORDER BY id_sumber_teks`, source.BatchID)
	if err != nil {
		return nil, 503, errors.New("Standar sumber belum dapat dimuat")
	}
	definitions := []serviceStandardDefinition{}
	for standards.Next() {
		var definition serviceStandardDefinition
		if err = standards.Scan(&definition.ID, &definition.MasterLabel, &definition.Days); err != nil {
			break
		}
		id, parseErr := strconv.Atoi(definition.ID)
		if parseErr != nil || id < 1 || id > len(serviceStandardLabels) {
			err = errors.New("unknown source standard")
			break
		}
		definition.Label = serviceStandardLabels[id-1]
		definitions = append(definitions, definition)
	}
	readErr := standards.Err()
	standards.Close()
	if err != nil || readErr != nil || len(definitions) != len(serviceStandardLabels) {
		return nil, 503, errors.New("Standar sumber belum lengkap")
	}
	rows, err := api.db.Query(r.Context(), `WITH identities AS MATERIALIZED (
 SELECT * FROM sparta_identitas_aktif WHERE schema_version='V2'
), history AS MATERIALIZED (
 SELECT COALESCE(jsonb_object_agg(order_key,events),'{}'::jsonb) events FROM (
 SELECT h.data_mentah->>'kalibrasi_id' order_key,jsonb_agg(jsonb_build_object('sourceId',h.id_sumber_teks,
 'changedOn',h.data_mentah->>'tgl_perubahan','oldTarget',h.data_mentah->>'tgl_lama',
 'newTarget',h.data_mentah->>'tgl_baru','reason',h.data_mentah->>'ket_ubah',
 'approval',h.data_mentah->>'status_persetujuan','processedAt',h.data_mentah->>'diproses_pada')
 ORDER BY h.data_mentah->>'tgl_perubahan',length(h.id_sumber_teks),h.id_sumber_teks) events
 FROM baris_impor h WHERE h.batch_impor_id=$1::uuid AND h.lembar_sumber='kalibrasi_riwayat_ubah_target'
 AND h.data_mentah->>'kalibrasi_id' IS NOT NULL
 GROUP BY h.data_mentah->>'kalibrasi_id') histories)
 SELECT i.source_key,COALESCE(binding.permohonan_id::text,i.permohonan_id::text,''),
 raw.data_mentah,COALESCE(t.data_mentah,'{}'::jsonb),COALESCE(s.data_mentah->>'no_sertifikat',''),
 COALESCE(NULLIF(st.data_mentah->>'status_kalab',''),st.data_mentah->>'status_upk',''),
 COALESCE((SELECT jsonb_agg(jsonb_build_object('sourceId',m.source_key,'stage',m.stage_source_key,
 'target',m.target,'realization',m.realization,'status',m.source_status) ORDER BY m.stage_source_key)
 FROM sparta_monitoring_aktif m WHERE m.order_source_key=i.source_key),'[]'::jsonb),
 COALESCE(history.events->i.source_key,'[]'::jsonb),l.kode
 FROM identities i JOIN baris_impor raw ON raw.id=i.source_row_id
 LEFT JOIN sparta_proyeksi_order binding ON binding.publication_id=i.publication_id AND binding.source_table=i.source_table AND binding.source_key=i.source_key
 JOIN laboratorium l ON l.id=i.laboratorium_id AND l.kode_direktorat='SNSU_MRB' AND ($2='' OR l.kode=$2)
 CROSS JOIN history
 LEFT JOIN baris_impor t ON t.batch_impor_id=raw.batch_impor_id AND t.lembar_sumber='kalibrasi_pelaksanaan' AND t.id_sumber_teks=i.source_key
 LEFT JOIN baris_impor s ON s.batch_impor_id=raw.batch_impor_id AND s.lembar_sumber='kalibrasi_sertifikat' AND s.id_sumber_teks=i.source_key
 LEFT JOIN baris_impor st ON st.batch_impor_id=raw.batch_impor_id AND st.lembar_sumber='status_tracking' AND st.id_sumber_teks=raw.data_mentah->>'status_tracking_id'
 WHERE ($3::integer=0 OR left(raw.data_mentah->>'tgl_pendaftaran',4)=$3::text)
 ORDER BY i.source_key`, source.BatchID, serviceLaboratoryCodes[field], year)
	if err != nil {
		return nil, 503, errors.New("Monitoring layanan belum dapat dimuat")
	}
	defer rows.Close()
	orders := []serviceStandardOrder{}
	for rows.Next() {
		var order serviceStandardOrder
		var raw, timing, observations, changes []byte
		if err = rows.Scan(&order.SourceID, &order.ApplicationID, &raw, &timing, &order.Certificate, &order.SourceStatus, &observations, &changes, &order.LaboratoryCode); err != nil {
			return nil, 503, errors.New("Monitoring layanan belum dapat dibaca")
		}
		for candidate, code := range serviceLaboratoryCodes {
			if code == order.LaboratoryCode {
				order.Laboratory = explorationFieldNames[candidate]
			}
		}
		if resolver != nil && !resolver.Match("REQUEST", order.ApplicationID) {
			continue
		}
		var fields, timestamps map[string]json.RawMessage
		if json.Unmarshal(raw, &fields) != nil || json.Unmarshal(timing, &timestamps) != nil || json.Unmarshal(observations, &order.Monitoring) != nil || json.Unmarshal(changes, &order.TargetChanges) != nil {
			return nil, 503, errors.New("Nilai monitoring sumber belum dapat dibaca")
		}
		order.Order, err = serviceStandardScalar(fields["no_order"])
		if err != nil {
			return nil, 503, errors.New("Nomor order sumber belum dapat dibaca")
		}
		registered, parseErr := serviceStandardScalar(fields["tgl_pendaftaran"])
		if parseErr != nil {
			return nil, 503, errors.New("Tanggal daftar sumber belum dapat dibaca")
		}
		order.Registered = tableDay(registered)
		order.StatusCode, err = serviceStandardScalar(fields["status_tracking_id"])
		if err != nil {
			return nil, 503, errors.New("Status sumber belum dapat dibaca")
		}
		order.Milestones = map[string]string{}
		for _, milestone := range serviceStandardDates {
			value, parseErr := serviceStandardScalar(timestamps[milestone.Field])
			if parseErr != nil {
				return nil, 503, errors.New("Tanggal proses sumber belum dapat dibaca")
			}
			order.Milestones[milestone.Field] = value
		}
		order.HasCertificate = order.Certificate != ""
		if year != 0 && (len(order.Registered) < 4 || order.Registered[:4] != strconv.Itoa(year)) {
			continue
		}
		if cohort == "pilot" && (order.Registered < source.PilotFrom || order.Registered > source.PilotThrough) {
			continue
		}
		orders = append(orders, order)
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Monitoring layanan belum dapat dimuat")
	}
	data := buildServiceStandardTable(orders, definitions, &source, cohort)
	if err := filterServiceStandardDelays(data, q); err != nil {
		return nil, 400, err
	}
	return data, 200, nil
}

// Imported JSON preserves SQL number and string types. Read a scalar without
// passing source keys through float64, and ignore unrelated numeric date-row IDs.
func serviceStandardScalar(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text, nil
	}
	var number json.Number
	if err := json.Unmarshal(raw, &number); err == nil {
		return number.String(), nil
	}
	return "", errors.New("source field is not a scalar string or number")
}

func buildServiceStandardTable(orders []serviceStandardOrder, definitions []serviceStandardDefinition, source *serviceStandardSource, cohort string) *tableData {
	columns := []tableColumn{{"No. Order", "text"}, {"ID kalibrasi sumber", "text"}, {"Bidang", "text"},
		{"Tanggal Daftar", "date"}, {"No. Sertifikat", "text"}, {"Status SPARTA", "text"}, {"Kelengkapan monitoring review", "text"}}
	groups := []string{"Bidang", "Hasil target akhir", "Kelengkapan monitoring review", "Status SPARTA", "Bulan"}
	for _, stage := range definitions {
		columns = append(columns, tableColumn{"Status " + stage.Label, "text"}, tableColumn{stage.Label + " · target", "number"},
			tableColumn{stage.Label + " · realisasi", "number"}, tableColumn{stage.Label + " · ID monitoring", "text"})
		groups = append(groups, "Status "+stage.Label)
	}
	for _, milestone := range serviceStandardDates {
		columns = append(columns, tableColumn{"Tanggal " + milestone.Label, "date"})
	}
	columns = append(columns, tableColumn{"Tahap terlambat", "text"}, tableColumn{"Hasil target akhir", "text"},
		tableColumn{"Jumlah perubahan target", "number"}, tableColumn{"Riwayat target", "text"})
	data := newExplorationTable("Monitoring tahap layanan · MRB · SPARTA", "Tanggal Daftar", columns, groups)
	data.DateCol = 3
	data.SourceLabel = "SPARTA · monitoring layanan yang dipublikasikan"
	data.GrainNote = "Satu baris adalah satu ID kalibrasi sumber, termasuk order yang baru masuk ke aplikasi. Tahun dan rentang pilot mengikuti tanggal pendaftaran. Target, realisasi dan status mengikuti monitoring SPARTA. Monitoring yang belum tercatat tetap kosong, realisasi nol tetap nol. Satuan dan kalender perhitungan mengikuti sumber dan belum dikonfirmasi sebagai SLA resmi atau durasi per putaran revisi."
	if source != nil {
		data.SourceLabel += " · " + source.File
	}
	context := &serviceStandardReview{Source: source, Cohort: cohort, Stages: []serviceStandardStage{}}
	for _, definition := range definitions {
		context.Stages = append(context.Stages, serviceStandardStage{serviceStandardDefinition: definition})
	}
	data.ServiceStandardReview = context
	seen := map[string]bool{}
	sort.SliceStable(orders, func(i, j int) bool {
		if orders[i].Registered != orders[j].Registered {
			return orders[i].Registered > orders[j].Registered
		}
		if len(orders[i].SourceID) != len(orders[j].SourceID) {
			return len(orders[i].SourceID) > len(orders[j].SourceID)
		}
		return orders[i].SourceID > orders[j].SourceID
	})
	for _, order := range orders {
		if seen[order.SourceID] {
			continue
		}
		seen[order.SourceID] = true
		byStage := map[string]serviceStandardObservation{}
		for _, observation := range order.Monitoring {
			byStage[observation.Stage] = observation
		}
		quality := "Belum lengkap"
		if _, third := byStage["3"]; third {
			if _, fourth := byStage["4"]; fourth {
				if _, fifth := byStage["5"]; fifth {
					quality = "Lengkap"
				}
			}
		}
		if order.Laboratory == "" {
			order.Laboratory = "Laboratorium belum terpetakan"
		}
		order.TargetChanges = append([]serviceStandardTargetChange(nil), order.TargetChanges...)
		for i := range order.TargetChanges {
			order.TargetChanges[i].TimingContext = serviceStandardChangeContext(order, order.TargetChanges[i].ChangedOn)
		}
		cells := []any{order.Order, order.SourceID, order.Laboratory, order.Registered, order.Certificate, order.SourceStatus, quality}
		extras := map[string]string{"Kode status sumber": order.StatusCode, "Versi sumber": "SPARTA"}
		if order.ApplicationID != "" {
			extras["ID Permohonan tertaut"] = order.ApplicationID
		}
		if source != nil {
			extras["Publikasi aktif"], extras["Publikasi bukti"], extras["Batch sumber"] = source.PublicationID, source.EvidencePublicationID, source.BatchID
			extras["Berkas sumber"], extras["Checksum sumber"] = source.File, source.Checksum
		}
		for _, stage := range definitions {
			status := "Monitoring belum tercatat"
			var target, actual any
			key := ""
			if observation, available := byStage[stage.ID]; available {
				status, target, actual, key = observation.Status, observation.Target, observation.Realization, observation.SourceID
			}
			cells = append(cells, status, target, actual, key)
			extras[stage.Label+" · standar sumber"] = stage.MasterLabel
			extras[stage.Label+" · ID standar sumber"] = stage.ID
		}
		for _, milestone := range serviceStandardDates {
			cells = append(cells, tableDay(order.Milestones[milestone.Field]))
			extras[milestone.Field+" (literal sumber)"] = order.Milestones[milestone.Field]
		}
		cells = append(cells, serviceStandardLateLabels(order), serviceStandardFinalResult(order), len(order.TargetChanges), serviceStandardTargetHistory(order))
		extras["Tahap pemicu perubahan target"] = "Tidak tercatat pada riwayat sumber"
		extras["Cara membaca keterlambatan"] = "Status tahap mengikuti monitoring. Satu order bisa terlambat pada beberapa tahap. Riwayat target bukan bukti tahap penyebab atau tanggung jawab petugas."
		addExplorationRow(data, "v2:"+order.SourceID, "kalibrasi", order.SourceID, order.Registered, cells, extras)
		data.Records[len(data.Records)-1].ServiceStandards = &order
	}
	return data
}

// Summaries are calculated after the same search, facets, dates and selected
// rows used by the detail table and CSV/XLSX exports, and before pagination.
func summarizeServiceStandards(data *tableData) *serviceStandardReview {
	base := data.ServiceStandardReview
	review := &serviceStandardReview{Source: base.Source, Cohort: base.Cohort, Orders: len(data.Records), Stages: []serviceStandardStage{}}
	for _, item := range base.Stages {
		review.Stages = append(review.Stages, serviceStandardStage{serviceStandardDefinition: item.serviceStandardDefinition})
	}
	for _, row := range data.Records {
		if row.ServiceStandards != nil {
			review.Delay.add(*row.ServiceStandards)
		}
		if row.Groups["Kelengkapan monitoring review"] == "Lengkap" {
			review.CompleteReview++
		}
		if row.ServiceStandards != nil && len(row.ServiceStandards.Monitoring) == 0 {
			review.NoMonitoring++
		}
		for i := range review.Stages {
			stage := &review.Stages[i]
			switch row.Groups["Status "+stage.Label] {
			case "Monitoring belum tercatat":
				stage.Missing++
			case "Lebih Cepat", "Tepat Waktu":
				stage.Covered++
				stage.Within++
			case "Terlambat":
				stage.Covered++
				stage.Late++
			default:
				stage.Covered++
				stage.Other++
			}
		}
	}
	return review
}

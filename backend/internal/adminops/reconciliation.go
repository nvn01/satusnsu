package adminops

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

const reconciliationTable = "rekonsiliasi_order"

const (
	matchIdentical = "matched"
	matchConflict  = "conflict"
	matchV1Only    = "v1-only"
	matchV2Only    = "v2-only"
	matchUnclear   = "unclear"
)

type previewOrder struct {
	SourceID     string               `json:"sourceId"`
	Order        string               `json:"order"`
	Registration string               `json:"registration,omitempty"`
	Certificate  string               `json:"certificate"`
	Registered   string               `json:"registered"`
	Authorized   string               `json:"authorized"`
	SourceStatus string               `json:"sourceStatus"`
	StatusCode   string               `json:"statusCode,omitempty"`
	Lab          string               `json:"lab,omitempty"`
	ResolvedLab  *previewLab          `json:"resolvedLab,omitempty"`
	Milestones   map[string]string    `json:"milestones,omitempty"`
	Monitoring   []previewObservation `json:"monitoring,omitempty"`
	pilotMassa   bool
}

type previewLab struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	directorate string
}

var v2LabSlugs = map[string]string{
	"metrologi-akustik-vibrasi":      "lab-akustik-vibrasi",
	"metrologi-biologi":              "lab-biologi",
	"metrologi-kelistrikan":          "lab-kelistrikan",
	"metrologi-kimia":                "lab-kimia",
	"metrologi-massa":                "lab-massa",
	"metrologi-panjang":              "lab-panjang",
	"metrologi-radiasi-pengion":      "lab-radiasi-pengion",
	"metrologi-radiometri-fotometri": "lab-fotometri-radiometri",
	"metrologi-suhu":                 "lab-suhu",
	"metrologi-waktu-frekuensi":      "lab-waktu-frekuensi",
}

type previewObservation struct {
	SourceID    string `json:"sourceId"`
	Stage       int    `json:"stage"`
	Target      int    `json:"target"`
	Realization int    `json:"realization"`
	Status      string `json:"status"`
}

type previewStage struct {
	ID      int    `json:"id"`
	Label   string `json:"label"`
	Days    *int   `json:"days"`
	Covered int    `json:"covered"`
	Within  int    `json:"within"`
	Late    int    `json:"late"`
}

type previewPilot struct {
	From           string         `json:"from"`
	Through        string         `json:"through"`
	Orders         int            `json:"orders"`
	CompleteReview int            `json:"completeReview"`
	Stages         []previewStage `json:"stages"`
}

type reconciliationRow struct {
	Kind          string        `json:"kind"`
	Match         string        `json:"match,omitempty"`
	V1            *previewOrder `json:"v1"`
	V2            *previewOrder `json:"v2"`
	ApplicationID string        `json:"applicationId,omitempty"`
	Changes       []string      `json:"changes,omitempty"`
	Pilot         bool          `json:"pilot,omitempty"`
}

type reconciliationSummary struct {
	V1                    previewBackup  `json:"v1"`
	V2                    previewBackup  `json:"v2"`
	V1Orders              int            `json:"v1Orders"`
	V2Orders              int            `json:"v2Orders"`
	UnmappedV2Lab         int            `json:"unmappedV2Lab"`
	MonitoringRows        int            `json:"monitoringRows"`
	Counts                map[string]int `json:"counts"`
	CertificatePairs      int            `json:"certificatePairs"`
	CertificatesV1Only    int            `json:"certificatesV1Only"`
	CertificatesV2Only    int            `json:"certificatesV2Only"`
	RegistrationDateDiffs int            `json:"registrationDateDiffs"`
	AuthorizationDiffs    int            `json:"authorizationDiffs"`
	Pilot                 previewPilot   `json:"pilot"`
}

func sortedKeys[T any](rows map[string]T) []string {
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func previewV1Orders(data previewSourceRows, labs map[string]*previewLab) []previewOrder {
	rows := data[v1RequestTable]
	orders := make([]previewOrder, 0, len(rows))
	for _, key := range sortedKeys(rows) {
		row := rows[key]
		lab := previewText(row.text("attr_tipe_lab"), 96)
		orders = append(orders, previewOrder{
			SourceID: key, Order: previewText(row.text("attr_noorder"), 128), Registration: previewText(row.text("attr_urut"), 128),
			Certificate: previewText(row.text("attr_nosertifikat"), 128), Registered: row.day("attr_tanggal_daftar"), Authorized: row.day("attr_pengesahan"),
			SourceStatus: previewText(row.text("attr_status_detail"), 160), Lab: lab, ResolvedLab: labs[strings.ToLower(lab)],
		})
	}
	return orders
}

func previewV2Monitoring(data previewSourceRows) ([]previewStage, map[string][]previewObservation, error) {
	stages := make([]previewStage, 5)
	for i := range stages {
		id := i + 1
		row := data["standar_layanan"][strconv.Itoa(id)]
		label := previewText(row.text("standar_layanan"), 128)
		if label == "" {
			return nil, nil, fmt.Errorf("%w: monitoring stage", errSourceContract)
		}
		stages[i] = previewStage{ID: id, Label: label}
		if value := row.text("hari"); value != "" {
			days, err := strconv.Atoi(value)
			if err != nil || days < 0 {
				return nil, nil, fmt.Errorf("%w: monitoring standard", errSourceContract)
			}
			stages[i].Days = &days
		}
	}
	byOrder := make(map[string][]previewObservation)
	for key, row := range data["kalibrasi_monitoring"] {
		order := row.key("kalibrasi_id")
		stage, stageErr := strconv.Atoi(row.key("standar_layanan_id"))
		target, targetErr := strconv.Atoi(row.text("target"))
		actual, actualErr := strconv.Atoi(row.text("realisasi"))
		status := row.text("status")
		if data["kalibrasi"][order] == nil || stageErr != nil || stage < 1 || stage > len(stages) || targetErr != nil || target < 0 || actualErr != nil || actual < 0 || status != monitoringStatus(target, actual) {
			return nil, nil, fmt.Errorf("%w: monitoring observation", errSourceContract)
		}
		for _, item := range byOrder[order] {
			if item.Stage == stage {
				return nil, nil, fmt.Errorf("%w: multiple monitoring observations for one order and stage", errSourceContract)
			}
		}
		byOrder[order] = append(byOrder[order], previewObservation{key, stage, target, actual, status})
	}
	for _, items := range byOrder {
		sort.Slice(items, func(i, j int) bool { return items[i].Stage < items[j].Stage })
	}
	return stages, byOrder, nil
}

func monitoringStatus(target, actual int) string {
	if actual < target {
		return "Lebih Cepat"
	}
	if actual == target {
		return "Tepat Waktu"
	}
	return "Terlambat"
}

func previewV2Orders(data previewSourceRows, monitoring map[string][]previewObservation, labs map[string]*previewLab) []previewOrder {
	rows := data["kalibrasi"]
	orders := make([]previewOrder, 0, len(rows))
	for _, key := range sortedKeys(rows) {
		row := rows[key]
		catalogue := data["alat"][row.key("alat_id")]
		service := data["jenis_layanan"][catalogue.key("jenis_layanan_id")]
		directorate := data["direktorat"][service.key("direktorat_id")]
		lab := previewText(service.text("slug"), 96)
		alias := strings.ToUpper(directorate.text("alias"))
		scope := labs[v2LabSlugs[lab]]
		if scope != nil && scope.directorate != "SNSU_"+alias {
			scope = nil
		}
		code := row.key("status_tracking_id")
		state := data["status_tracking"][code]
		status := state.text("status_kalab")
		if status == "" {
			status = state.text("status_upk")
		}
		milestones := make(map[string]string)
		timing := data["kalibrasi_pelaksanaan"][key]
		for _, field := range v2PreviewTables["kalibrasi_pelaksanaan"].columns[1:] {
			if day := timing.day(field); day != "" {
				milestones[field] = day
			}
		}
		orders = append(orders, previewOrder{
			SourceID: key, Order: previewText(row.text("no_order"), 128), Certificate: previewText(data["kalibrasi_sertifikat"][key].text("no_sertifikat"), 128),
			Registered: row.day("tgl_pendaftaran"), Authorized: milestones["tgl_pengesahan"], SourceStatus: status, StatusCode: code,
			Lab: lab, ResolvedLab: scope, Milestones: milestones, Monitoring: monitoring[key],
			pilotMassa: lab == "metrologi-massa" && alias == "MRB",
		})
	}
	return orders
}

type previewIndex struct {
	id, certificate, order map[string][]*previewOrder
}

func indexPreviewOrders(orders []previewOrder) previewIndex {
	index := previewIndex{map[string][]*previewOrder{}, map[string][]*previewOrder{}, map[string][]*previewOrder{}}
	for i := range orders {
		row := &orders[i]
		index.id[row.SourceID] = append(index.id[row.SourceID], row)
		if row.Certificate != "" {
			index.certificate[row.Certificate] = append(index.certificate[row.Certificate], row)
		}
		if row.Order != "" {
			index.order[row.Order] = append(index.order[row.Order], row)
		}
	}
	return index
}

func (index previewIndex) hasAnchor(row *previewOrder) bool {
	return len(index.id[row.SourceID])+len(index.certificate[row.Certificate])+len(index.order[row.Order]) > 0
}

func reconcilePair(left, right *previewOrder, method, applicationID string) reconciliationRow {
	row := reconciliationRow{Kind: matchIdentical, Match: method, V1: left, V2: right, ApplicationID: applicationID}
	for _, field := range []struct{ code, v1, v2 string }{
		{"sourceId", left.SourceID, right.SourceID}, {"order", left.Order, right.Order}, {"certificate", left.Certificate, right.Certificate},
		{"registered", left.Registered, right.Registered}, {"authorized", left.Authorized, right.Authorized}, {"status", left.SourceStatus, right.SourceStatus},
	} {
		if field.v1 != field.v2 {
			row.Changes = append(row.Changes, field.code)
		}
	}
	if left.ResolvedLab != nil && right.ResolvedLab != nil && left.ResolvedLab.Slug != right.ResolvedLab.Slug {
		row.Changes = append(row.Changes, "lab")
	}
	if len(row.Changes) > 0 {
		row.Kind = matchConflict
	}
	return row
}

func comparePreviewOrders(v1, v2 []previewOrder, applicationIDs map[string]string, summary *reconciliationSummary) []reconciliationRow {
	left, right := indexPreviewOrders(v1), indexPreviewOrders(v2)
	summary.V1Orders, summary.V2Orders = len(v1), len(v2)
	for _, order := range v2 {
		if order.ResolvedLab == nil {
			summary.UnmappedV2Lab++
		}
	}
	for key := range left.certificate {
		if len(right.certificate[key]) == 0 {
			summary.CertificatesV1Only++
		}
	}
	for key := range right.certificate {
		if len(left.certificate[key]) == 0 {
			summary.CertificatesV2Only++
		}
	}
	pairedLeft, pairedRight := map[string]bool{}, map[string]bool{}
	rows := make([]reconciliationRow, 0, len(v1)+len(v2))
	addPair := func(a, b *previewOrder, method string) {
		pairedLeft[a.SourceID], pairedRight[b.SourceID] = true, true
		rows = append(rows, reconcilePair(a, b, method, applicationIDs[a.SourceID]))
	}
	for i := range v1 {
		a := &v1[i]
		if len(left.certificate[a.Certificate]) == 1 && len(right.certificate[a.Certificate]) == 1 {
			b := right.certificate[a.Certificate][0]
			addPair(a, b, "certificate")
			summary.CertificatePairs++
			if a.Registered != b.Registered {
				summary.RegistrationDateDiffs++
			}
			if a.Authorized != b.Authorized {
				summary.AuthorizationDiffs++
			}
		}
	}
	for i := range v1 {
		a := &v1[i]
		if pairedLeft[a.SourceID] {
			continue
		}
		if len(left.order[a.Order]) == 1 && len(right.order[a.Order]) == 1 {
			b := right.order[a.Order][0]
			if a.SourceID == b.SourceID && !pairedRight[b.SourceID] && (a.Certificate == "" || b.Certificate == "") {
				addPair(a, b, "source-id-and-order")
				continue
			}
		}
		kind := matchV1Only
		if right.hasAnchor(a) {
			kind = matchUnclear
		}
		rows = append(rows, reconciliationRow{Kind: kind, V1: a, ApplicationID: applicationIDs[a.SourceID]})
	}
	for i := range v2 {
		b := &v2[i]
		if pairedRight[b.SourceID] {
			continue
		}
		kind := matchV2Only
		if left.hasAnchor(b) {
			kind = matchUnclear
		}
		rows = append(rows, reconciliationRow{Kind: kind, V2: b})
	}
	return rows
}

func summarizePreviewPilot(rows []reconciliationRow, stages []previewStage) previewPilot {
	pilot := previewPilot{Stages: stages}
	for _, row := range rows {
		if row.V2 != nil && row.V2.Registered > pilot.Through {
			pilot.Through = row.V2.Registered
		}
	}
	latest, err := time.Parse(time.DateOnly, pilot.Through)
	if err != nil {
		return pilot
	}
	pilot.From = time.Date(latest.Year(), latest.Month()-1, 1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	for i := range rows {
		order := rows[i].V2
		if order == nil || !order.pilotMassa || order.Registered < pilot.From {
			continue
		}
		rows[i].Pilot = true
		pilot.Orders++
		reviews := 0
		for _, record := range order.Monitoring {
			stage := &pilot.Stages[record.Stage-1]
			stage.Covered++
			if record.Realization <= record.Target {
				stage.Within++
			} else {
				stage.Late++
			}
			if record.Stage >= 3 {
				reviews++
			}
		}
		if reviews == 3 {
			pilot.CompleteReview++
		}
	}
	return pilot
}

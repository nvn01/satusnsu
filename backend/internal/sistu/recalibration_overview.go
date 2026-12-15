package sistu

import (
	"net/http"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
)

type recalibrationCount struct {
	Records int `json:"records"`
	Assets  int `json:"assets"`
}

type recalibrationOverviewItem struct {
	AssetID         string `json:"assetId"`
	AssetCode       string `json:"assetCode"`
	Name            string `json:"name"`
	Serial          string `json:"serial"`
	AssetRevision   int    `json:"assetRevision"`
	State           string `json:"state"`
	Function        string `json:"function"`
	CalibrationID   string `json:"calibrationId"`
	HasCalibration  bool   `json:"hasCalibration"`
	CalibrationType string `json:"calibrationType"`
	CalibratedAt    string `json:"calibratedAt"`
	CalibratedYear  int    `json:"calibratedYear"`
	DueAt           string `json:"dueAt"`
	DueYear         int    `json:"dueYear"`
	DueText         string `json:"dueText"`
	Source          string `json:"source"`
	Category        string `json:"category"`
}

type recalibrationOverview struct {
	LaboratoryID  string `json:"laboratoryId"`
	AsOf          string `json:"asOf"`
	DueWithinDays int    `json:"dueWithinDays"`
	Assets        struct {
		Active             int `json:"active"`
		Draft              int `json:"draft"`
		Recorded           int `json:"recorded"`
		WithoutCalibration int `json:"withoutCalibration"`
	} `json:"assets"`
	Schedules struct {
		Total        int                `json:"total"`
		UniqueAssets int                `json:"uniqueAssets"`
		Overdue      recalibrationCount `json:"overdue"`
		Due90        recalibrationCount `json:"due90"`
		Later        recalibrationCount `json:"later"`
		YearOnly     recalibrationCount `json:"yearOnly"`
		Unknown      recalibrationCount `json:"unknown"`
	} `json:"schedules"`
	CalibrationTypes struct {
		Grain        string             `json:"grain"`
		Total        int                `json:"total"`
		UniqueAssets int                `json:"uniqueAssets"`
		Internal     recalibrationCount `json:"internal"`
		External     recalibrationCount `json:"external"`
		Unknown      recalibrationCount `json:"unknown"`
	} `json:"calibrationTypes"`
	Plans struct {
		Total                   int                       `json:"total"`
		Single                  int                       `json:"single"`
		Grouped                 int                       `json:"grouped"`
		Completed               int                       `json:"completed"`
		AwaitingCompletion      int                       `json:"awaitingCompletion"`
		Stages                  []recalibrationStageCount `json:"stages"`
		TotalSourceMembers      int                       `json:"totalSourceMembers"`
		LinkedSourceMembers     int                       `json:"linkedSourceMembers"`
		UnresolvedSourceMembers int                       `json:"unresolvedSourceMembers"`
		UnresolvedPlans         int                       `json:"unresolvedPlans"`
		DistinctLinkedAssets    int                       `json:"distinctLinkedAssets"`
	} `json:"plans"`
	Items          []recalibrationOverviewItem `json:"items"`
	ItemsTruncated bool                        `json:"itemsTruncated"`
	ItemsDeferred  bool                        `json:"itemsDeferred,omitempty"`
	Notes          []string                    `json:"notes"`
}

type recalibrationStageCount struct {
	Stage string `json:"stage"`
	Count int    `json:"count"`
}

func scheduleCategory(c Calibration, today, through string) string {
	if c.DueAt != "" {
		if c.DueAt < today {
			return "overdue"
		}
		if c.DueAt <= through {
			return "due90"
		}
		return "later"
	}
	if c.DueYear != 0 {
		return "yearOnly"
	}
	return "unknown"
}

func buildRecalibrationOverview(lab string, today time.Time, assets []Asset, plans []maintenanceRecord) recalibrationOverview {
	result := recalibrationOverview{LaboratoryID: lab, AsOf: today.Format("2006-01-02"), DueWithinDays: 90, Items: []recalibrationOverviewItem{}}
	result.CalibrationTypes.Grain = "latest_per_asset_function"
	through := today.AddDate(0, 0, 90).Format("2006-01-02")
	categoryAssets, typeAssets := map[string]map[string]bool{}, map[string]map[string]bool{}
	typeUnique := map[string]bool{}
	for _, key := range []string{"overdue", "due90", "later", "yearOnly", "unknown"} {
		categoryAssets[key] = map[string]bool{}
	}
	for _, key := range []string{"INTERNAL", "EXTERNAL", "UNKNOWN"} {
		typeAssets[key] = map[string]bool{}
	}
	for _, asset := range assets {
		if asset.State == "ARCHIVED" {
			continue
		}
		result.Assets.Active++
		if asset.State == "DRAFT" {
			result.Assets.Draft++
		} else if asset.State == "RECORDED" {
			result.Assets.Recorded++
		}
		schedules := asset.Schedules
		if len(schedules) == 0 {
			result.Assets.WithoutCalibration++
			schedules = []Calibration{{CalibrationType: "UNKNOWN", Source: asset.Source, DueText: asset.SourceScheduleText}}
		}
		for _, c := range schedules {
			category := scheduleCategory(c, result.AsOf, through)
			categoryAssets[category][asset.ID] = true
			result.Schedules.Total++
			switch category {
			case "overdue":
				result.Schedules.Overdue.Records++
			case "due90":
				result.Schedules.Due90.Records++
			case "later":
				result.Schedules.Later.Records++
			case "yearOnly":
				result.Schedules.YearOnly.Records++
			default:
				result.Schedules.Unknown.Records++
			}
			kind := c.CalibrationType
			if kind != "INTERNAL" && kind != "EXTERNAL" {
				kind = "UNKNOWN"
			}
			if c.ID != "" {
				result.CalibrationTypes.Total++
				typeUnique[asset.ID], typeAssets[kind][asset.ID] = true, true
				switch kind {
				case "INTERNAL":
					result.CalibrationTypes.Internal.Records++
				case "EXTERNAL":
					result.CalibrationTypes.External.Records++
				default:
					result.CalibrationTypes.Unknown.Records++
				}
			}
			result.Items = append(result.Items, recalibrationOverviewItem{AssetID: asset.ID, AssetCode: asset.AssetCode, Name: asset.Name, Serial: asset.Serial, AssetRevision: asset.Revision, State: asset.State, Function: c.Function, CalibrationID: c.ID, HasCalibration: c.ID != "", CalibrationType: kind, CalibratedAt: c.CalibratedAt, CalibratedYear: c.CalibratedYear, DueAt: c.DueAt, DueYear: c.DueYear, DueText: c.DueText, Source: c.Source, Category: category})
		}
	}
	result.Schedules.UniqueAssets = result.Assets.Active
	result.Schedules.Overdue.Assets = len(categoryAssets["overdue"])
	result.Schedules.Due90.Assets = len(categoryAssets["due90"])
	result.Schedules.Later.Assets = len(categoryAssets["later"])
	result.Schedules.YearOnly.Assets = len(categoryAssets["yearOnly"])
	result.Schedules.Unknown.Assets = len(categoryAssets["unknown"])
	result.CalibrationTypes.UniqueAssets = len(typeUnique)
	result.CalibrationTypes.Internal.Assets = len(typeAssets["INTERNAL"])
	result.CalibrationTypes.External.Assets = len(typeAssets["EXTERNAL"])
	result.CalibrationTypes.Unknown.Assets = len(typeAssets["UNKNOWN"])
	stages, linkedAssets := map[string]int{}, map[string]bool{}
	for _, plan := range plans {
		if plan.Kind != "RECALIBRATION_PLAN" || plan.Data.State == "ARCHIVED" {
			continue
		}
		result.Plans.Total++
		stage := "UNKNOWN"
		if workflow := plan.Data.ExternalCalibration; workflow != nil {
			for _, allowed := range externalCalibrationStages {
				if workflow.Stage == allowed {
					stage = allowed
				}
			}
			if stage == "RECEIVED_LAB" && workflow.Dates.ReceivedLab != "" && plan.Completion == nil && plan.Data.State != "CANCELLED" {
				result.Plans.AwaitingCompletion++
			}
		}
		stages[stage]++
		if plan.Completion != nil {
			result.Plans.Completed++
		}
		members := []string{plan.Data.AssetID}
		if details := plan.Data.Recalibration; details != nil && len(details.Members) > 0 {
			result.Plans.Grouped++
			members = nil
			for _, member := range details.Members {
				members = append(members, member.AssetID)
			}
		} else {
			result.Plans.Single++
		}
		unresolved := false
		for _, id := range members {
			result.Plans.TotalSourceMembers++
			if id == "" {
				unresolved = true
				result.Plans.UnresolvedSourceMembers++
			} else {
				result.Plans.LinkedSourceMembers++
				linkedAssets[id] = true
			}
		}
		if unresolved {
			result.Plans.UnresolvedPlans++
		}
	}
	result.Plans.DistinctLinkedAssets = len(linkedAssets)
	for _, stage := range externalCalibrationStages {
		result.Plans.Stages = append(result.Plans.Stages, recalibrationStageCount{Stage: stage, Count: stages[stage]})
	}
	priority := map[string]int{"overdue": 0, "due90": 1, "yearOnly": 2, "unknown": 3, "later": 4}
	sort.SliceStable(result.Items, func(i, j int) bool {
		a, b := result.Items[i], result.Items[j]
		if priority[a.Category] != priority[b.Category] {
			return priority[a.Category] < priority[b.Category]
		}
		if a.DueAt != b.DueAt {
			return a.DueAt < b.DueAt
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.AssetID != b.AssetID {
			return a.AssetID < b.AssetID
		}
		return a.Function < b.Function
	})
	if len(result.Items) > 1000 {
		result.Items, result.ItemsTruncated = result.Items[:1000], true
	}
	result.Notes = []string{
		"Jadwal memakai rekaman terbaru per alat dan fungsi. Jumlah fungsi dan jumlah alat fisik disajikan terpisah; satu alat dapat memiliki beberapa fungsi.",
		"Lewat jatuh tempo dan 90 hari hanya memakai tanggal lengkap, termasuk hari ini sampai 90 hari ke depan (Asia/Jakarta). Tahun saja dan jadwal belum diketahui tidak ditafsirkan menjadi tanggal.",
		"Alat aktif tanpa riwayat memiliki satu slot jadwal belum diketahui, tetapi tidak dihitung sebagai rekaman kalibrasi atau jenis UNKNOWN pada komposisi jenis kalibrasi.",
		"Jenis kalibrasi hanya berasal dari jenis yang dicatat pada riwayat terbaru per fungsi. Penyedia tidak menentukan jenis kalibrasi.",
		"Rencana dan biaya kelompok tetap satu rencana. Anggota menghitung baris sumber; UUID alat yang berulang dihitung sekali pada alat tertaut unik. Tidak ada penjumlahan biaya pada ringkasan ini.",
	}
	return result
}

// A collapsed dashboard should not transfer every instrument and source
// reference. Small sets open instantly. A larger schedule reloads its totals
// and records together when expanded, preserving the snapshot boundary.
func (result *recalibrationOverview) preview() {
	if len(result.Items) > 20 {
		result.Items = []recalibrationOverviewItem{}
		result.ItemsDeferred = true
	}
}

func (api *API) recalibrationOverview(w http.ResponseWriter, r *http.Request) {
	tx, err := api.db.BeginTx(r.Context(), pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		respondError(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	a, err := api.authorize(r.Context(), r, tx)
	if err != nil {
		respondError(w, err)
		return
	}
	requested := r.URL.Query().Get("lab")
	if requested == "" {
		requested = "SNSU-MASSA"
	}
	lab, ok := a.lab(requested)
	if !ok || !lab.CanEdit || lab.Code != "SNSU-MASSA" {
		respondError(w, fail(403, "Ringkasan rekalibrasi operasional tersedia untuk PIC Lab Massa"))
		return
	}
	assets, err := loadRows[Asset](r.Context(), tx, assetsQuery, []string{lab.ID})
	if err != nil {
		respondError(w, err)
		return
	}
	// No register limit: totals are computed over the full snapshot, while only
	// the explicitly flagged item list is bounded for the operational view.
	plans, err := loadRows[maintenanceRecord](r.Context(), tx, `SELECT jsonb_build_object('id',r.id,'kind',r.jenis,'data',v.data,'completion',`+recalibrationCompletionJSON+`) FROM rencana_pemeliharaan_lab r JOIN versi_rencana_pemeliharaan_lab v ON v.rekaman_id=r.id AND v.urutan=r.revisi WHERE r.laboratorium_id=$1::uuid AND r.jenis='RECALIBRATION_PLAN' AND v.data->>'state'<>'ARCHIVED'`, lab.ID)
	if err != nil {
		respondError(w, err)
		return
	}
	var today string
	if err = tx.QueryRow(r.Context(), `SELECT (now() AT TIME ZONE 'Asia/Jakarta')::date::text`).Scan(&today); err != nil {
		respondError(w, err)
		return
	}
	day, _ := time.Parse("2006-01-02", today)
	result := buildRecalibrationOverview(lab.ID, day, assets, plans)
	if r.URL.Query().Get("projection") == "preview" {
		result.preview()
	}
	if err = tx.Commit(r.Context()); err != nil {
		respondError(w, err)
		return
	}
	respond(w, 200, result)
}

package portal

import (
	"fmt"
	"sort"
	"strings"
)

const postponementPersonGroup = "Pelaksana individu"
const postponementStageGroup = "Indikasi tahap saat pengunduran"

type deadlinePerson struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type deadlineMilestone struct {
	Label string `json:"label"`
	Date  string `json:"date"`
}

type postponementStage struct {
	Code     string `json:"code"`
	Label    string `json:"label"`
	Certain  bool   `json:"certain"`
	Evidence string `json:"evidence"`
}

type deadlineChange struct {
	SourceID string `json:"sourceId"`
	Date     string `json:"date"`
	Old      string `json:"old"`
	New      string `json:"new"`
	Reason   string `json:"reason"`
}

type postponementEventContext struct {
	Executors   []deadlinePerson    `json:"executors"`
	Supervisors []deadlinePerson    `json:"supervisors"`
	Milestones  []deadlineMilestone `json:"milestones"`
	Stage       postponementStage   `json:"stage"`
	History     []deadlineChange    `json:"history"`
}

var postponementStages = []struct {
	Code, Label string
	Certain     bool
}{
	{"waiting-measurement", "Menunggu pengukuran", true},
	{"measurement", "Pengukuran", true},
	{"report", "Penyusunan laporan", true},
	{"verification", "Verifikasi", true},
	{"approval", "Persetujuan", true},
	{"authorization", "Pengesahan", true},
	{"same-day", "Peralihan tahap pada tanggal sama", false},
	{"insufficient", "Tanggal belum cukup untuk satu tahap", false},
	{"before-lab", "Sebelum penerimaan lab (rentang luas)", false},
	{"date-order", "Urutan tanggal perlu diperiksa", false},
	{"after-authorization", "Sesudah tanggal pengesahan tersimpan", false},
}

func stageIndication(code, evidence string) postponementStage {
	for _, stage := range postponementStages {
		if stage.Code == code {
			return postponementStage{code, stage.Label, stage.Certain, evidence}
		}
	}
	return postponementStage{}
}

func sourceMilestone(label, raw string) deadlineMilestone {
	date := ""
	if day, ok := reviewTargetDay(raw); ok {
		date = day.Format("2006-01-02")
	}
	return deadlineMilestone{label, date}
}

// Only strictly neighboring milestone intervals support a single indication.
// Missing dates are never bridged, and date-only ties never imply within-day order.
func indicatePostponementStage(item deadlineEvent) (postponementStage, []deadlineMilestone) {
	core := []deadlineMilestone{
		sourceMilestone("Penerimaan lab", item.ReceivedLab),
		sourceMilestone("Mulai pengukuran", item.MeasurementStart),
		sourceMilestone("Selesai pengukuran", item.MeasurementEnd),
		sourceMilestone("Selesai laporan", item.ReportEnd),
		sourceMilestone("Verifikasi", item.Verified),
		sourceMilestone("Persetujuan", item.Approval),
		sourceMilestone("Pengesahan sumber", item.SourceAuthorized),
	}
	milestones := append([]deadlineMilestone{sourceMilestone("Registrasi", item.Registered), sourceMilestone("Konfirmasi", item.Confirmation), sourceMilestone("Penerimaan UPK", item.ReceivedUPK)}, core...)
	event := sourceMilestone("Perubahan target", item.Day).Date
	if event == "" {
		return stageIndication("insufficient", "Tanggal kejadian belum tersedia atau perlu diperiksa."), milestones
	}
	last := ""
	for _, milestone := range core {
		if milestone.Date != "" {
			if last > milestone.Date {
				return stageIndication("date-order", "Ada tanggal milestone yang berlawanan dengan urutan alur. Tidak ditetapkan ke satu tahap."), milestones
			}
			last = milestone.Date
		}
	}
	for _, milestone := range core {
		if milestone.Date == event {
			return stageIndication("same-day", "Tanggal perubahan sama dengan satu atau lebih milestone. Jam dan urutan dalam hari yang sama tidak tersedia."), milestones
		}
	}
	if end := core[len(core)-1].Date; end != "" && event > end {
		return stageIndication("after-authorization", "Perubahan tercatat sesudah tanggal pengesahan sumber pada snapshot; perlu ditinjau, bukan tahap aktif yang pasti."), milestones
	}
	for i := 0; i+1 < len(core); i++ {
		a, b := core[i], core[i+1]
		if a.Date != "" && b.Date != "" && a.Date < event && event < b.Date {
			return stageIndication(postponementStages[i].Code, fmt.Sprintf("%s (%s) < perubahan (%s) < %s (%s). Indikasi dari dua milestone bertetangga pada snapshot.", a.Label, a.Date, event, b.Label, b.Date)), milestones
		}
	}
	if core[0].Date != "" && event < core[0].Date {
		return stageIndication("before-lab", "Perubahan mendahului penerimaan lab. Rincian registrasi/konfirmasi/persetujuan awal belum cukup untuk satu tahap pasti."), milestones
	}
	return stageIndication("insufficient", "Tidak tersedia dua milestone bertetangga yang membatasi tanggal perubahan secara ketat. Tanggal kosong tidak dianggap nol."), milestones
}

// Source IDs, never concatenated names, define a person. Missing IDs remain
// unidentifiable; no fuzzy/name fallback is used to invent an individual.
func uniqueDeadlinePeople(people []deadlinePerson) []deadlinePerson {
	byID := map[string]string{}
	for _, person := range people {
		id, name := strings.TrimSpace(person.ID), strings.TrimSpace(person.Name)
		if id == "" {
			continue
		}
		if name == "" {
			name = "Nama belum tercatat"
		}
		if existing, ok := byID[id]; !ok || name < existing {
			byID[id] = name
		}
	}
	result := []deadlinePerson{}
	for id, name := range byID {
		result = append(result, deadlinePerson{id, name})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name == result[j].Name {
			return result[i].ID < result[j].ID
		}
		return result[i].Name < result[j].Name
	})
	return result
}

func personMembership(person deadlinePerson) string {
	return person.Name + " [ID " + person.ID + "]"
}

func enrichPostponementRow(data *tableData, item deadlineEvent) {
	row := &data.Records[len(data.Records)-1]
	stage, milestones := indicatePostponementStage(item)
	people, supervisors := uniqueDeadlinePeople(item.ExecutorPeople), uniqueDeadlinePeople(item.SupervisorPeople)
	history := []deadlineChange{}
	if item.History != nil {
		history = item.History.Events
	}
	row.Postponement = &postponementEventContext{people, supervisors, milestones, stage, history}
	membership := []string{}
	for _, person := range people {
		membership = append(membership, personMembership(person))
	}
	if len(membership) == 0 {
		membership = append(membership, "Identitas pelaksana belum tersedia")
	}
	row.MultiGroups = map[string][]string{postponementPersonGroup: membership}
	row.Groups[postponementPersonGroup] = strings.Join(membership, "; ")
	row.Groups[postponementStageGroup] = stage.Label
	fields := map[string]string{
		postponementPersonGroup:            row.Groups[postponementPersonGroup],
		postponementStageGroup:             stage.Label,
		"Dasar indikasi tahap":             stage.Evidence,
		"Pemetaan peran tahap (sementara)": "Verifikasi → penyelia; persetujuan → kepala lab; pengesahan → direktur. Asumsi awal pengguna, dapat direvisi; bukan identitas pengubah atau bukti penyebab.",
		"Dasar relasi pelaksana":           "Penugasan tersimpan pada permohonan yang sama; tidak membuktikan penugasan saat setiap kejadian atau siapa yang mengubah target. Event bersama dihitung satu kali per ID pelaksana, sehingga total per orang tidak aditif.",
		"Status detail sumber (snapshot)":  item.StatusDetail,
		"Persetujuan (literal sumber)":     item.Approval,
		"Konfirmasi (literal sumber)":      item.Confirmation,
	}
	for _, milestone := range milestones {
		fields["Tanggal "+milestone.Label+" (snapshot)"] = milestone.Date
	}
	lines := []string{}
	for _, change := range history {
		lines = append(lines, fmt.Sprintf("%s · ID %s · %s → %s · %s", change.Date, change.SourceID, change.Old, change.New, change.Reason))
	}
	fields["Seluruh perubahan target (riwayat tersimpan)"] = strings.Join(lines, "\n")
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		row.Details = append(row.Details, mrqField{Label: key, Value: fields[key]})
		row.Groups[key] = fields[key]
	}
}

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
	{"not-attributed", "Penanggung jawab tidak diatribusikan", false},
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

// A date snapshot is not a handoff/return event log. Preserve its parameters but
// do not reconstruct an active role, responsibility or delay from their order.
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
	return stageIndication("not-attributed", "Tanggal snapshot tidak memuat log serah-terima, keputusan dan pengembalian setiap putaran. Peran atau penyebab keterlambatan tidak ditetapkan."), milestones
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
		postponementPersonGroup:           row.Groups[postponementPersonGroup],
		postponementStageGroup:            stage.Label,
		"Dasar indikasi tahap":            stage.Evidence,
		"Dasar atribusi peran":            "Tidak ditetapkan; tanggal snapshot dan penugasan bukan log serah-terima/keputusan/pengembalian tiap peran.",
		"Dasar relasi pelaksana":          "Penugasan tersimpan pada permohonan yang sama; tidak membuktikan penugasan saat setiap kejadian atau siapa yang mengubah target. Event bersama dihitung satu kali per ID pelaksana, sehingga total per orang tidak aditif.",
		"Status detail sumber (snapshot)": item.StatusDetail,
		"Persetujuan (literal sumber)":    item.Approval,
		"Konfirmasi (literal sumber)":     item.Confirmation,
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

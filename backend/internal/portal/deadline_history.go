package portal

import (
	"sort"
	"strconv"
	"strings"
)

type deadlineHistory struct {
	Changes, Postponements int
	First, Last            string
	Quality, Snapshot      string
	Events                 []deadlineChange
}

// Context uses every stored change for the same canonical registration/item,
// before year/direction/reason filters. It never claims a complete original history.
func deadlineHistories(items []deadlineEvent) map[string]deadlineHistory {
	grouped := map[string][]deadlineEvent{}
	for _, item := range items {
		if item.RequestID != "" {
			grouped[item.RequestID] = append(grouped[item.RequestID], item)
		}
	}
	result := map[string]deadlineHistory{}
	for id, events := range grouped {
		sort.SliceStable(events, func(i, j int) bool { return events[i].Day < events[j].Day })
		h := deadlineHistory{Changes: len(events)}
		missing, sameDay, gap := false, false, false
		for i, item := range events {
			h.Events = append(h.Events, deadlineChange{item.SourceID, item.Day, item.OldTarget, item.NewTarget, strings.TrimSpace(item.Reason)})
			_, dayOK := reviewTargetDay(item.Day)
			_, oldOK := reviewTargetDay(item.OldTarget)
			_, newOK := reviewTargetDay(item.NewTarget)
			missing = missing || !dayOK || !oldOK || !newOK
			if _, direction := targetDifference(item.OldTarget, item.NewTarget); direction == "Dimundurkan" {
				h.Postponements++
			}
			if dayOK {
				if h.First == "" {
					h.First = item.Day
				}
				h.Last = item.Day
			}
			if i > 0 && events[i-1].Day == item.Day {
				sameDay = true
			}
			// Date-only ties cannot be ordered by source IDs as if they were times.
			previousUnique := i > 0 && events[i-1].Day != item.Day && (i < 2 || events[i-2].Day != events[i-1].Day)
			currentUnique := i+1 == len(events) || events[i+1].Day != item.Day
			if previousUnique && currentUnique {
				_, previousOK := reviewTargetDay(events[i-1].NewTarget)
				_, previousDayOK := reviewTargetDay(events[i-1].Day)
				gap = gap || previousDayOK && dayOK && previousOK && oldOK && events[i-1].NewTarget != item.OldTarget
			}
		}
		flags := []string{}
		if missing {
			flags = append(flags, "Ada tanggal belum lengkap / perlu diperiksa")
		}
		if sameDay {
			flags = append(flags, "Urutan perubahan pada hari yang sama belum tersedia")
		}
		if gap {
			flags = append(flags, "Target antarcatatan beda tanggal tidak tersambung")
		}
		if len(flags) == 0 {
			flags = append(flags, "Catatan tersimpan tersambung; kelengkapan riwayat belum dapat dibuktikan")
		}
		h.Quality = strings.Join(flags, "; ")
		last := events[len(events)-1]
		_, lastDayOK := reviewTargetDay(last.Day)
		_, newOK := reviewTargetDay(last.NewTarget)
		_, snapshotOK := reviewTargetDay(last.CurrentTarget)
		h.Snapshot = "Pembanding terakhir belum lengkap / urutan belum diketahui"
		lastUnique := len(events) == 1 || events[len(events)-2].Day != last.Day
		if !missing && lastUnique && lastDayOK && newOK && snapshotOK {
			h.Snapshot = "Sama dengan target baru pada catatan terakhir"
			if last.NewTarget != last.CurrentTarget {
				h.Snapshot = "Berbeda dari target baru pada catatan terakhir"
			}
		}
		result[id] = h
	}
	return result
}

func deadlineHistoryFields(item deadlineEvent) map[string]string {
	fields := map[string]string{
		"Pengubah target":                    "Belum tersedia pada sumber",
		"Tahap saat perubahan":               "Tidak tercatat pada event sumber",
		"Target Lama (literal sumber)":       item.OldRaw,
		"Target Baru (literal sumber)":       item.NewRaw,
		"Tanggal Perubahan (literal sumber)": item.DayRaw,
		"Dasar frekuensi riwayat":            "Seluruh perubahan tersimpan untuk satu alat pada satu permohonan; bukan alat fisik unik lintas pendaftaran",
		"Batas riwayat":                      "Target paling awal yang tersimpan bukan bukti target original; tanggal perubahan tidak memuat jam",
		"Cakupan sumber":                     "Snapshot SPARTA tersimpan; cutoff resmi belum tersedia, bukan data live atau tahun penuh",
		"Satuan selisih":                     "Hari kalender, bukan hari kerja atau SLA resmi",
	}
	if item.History != nil {
		h := item.History
		fields["Perubahan target alat (riwayat tersimpan)"] = strconv.Itoa(h.Changes)
		fields["Pengunduran alat (riwayat tersimpan)"] = strconv.Itoa(h.Postponements)
		fields["Rentang tanggal riwayat tersimpan"] = h.First + " → " + h.Last
		fields["Kualitas sambungan riwayat"] = h.Quality
		fields["Target snapshot vs catatan terakhir"] = h.Snapshot
	}
	if _, direction := targetDifference(item.OldTarget, item.NewTarget); direction == "Tanggal target belum lengkap" || direction == "Tanggal target perlu diperiksa" {
		fields["Catatan hitung tanggal"] = "Selisih tidak dihitung dari target yang belum terpetakan atau tahun tidak wajar. Literal sumber dipertahankan, tanpa menebak tahun/format."
	}
	return fields
}

type postponementFrequency struct {
	Events      int `json:"events"`
	Instruments int `json:"instruments"`
}
type postponementReview struct {
	Events              int                        `json:"events"`
	Instruments         int                        `json:"instruments"`
	RepeatedInstruments int                        `json:"repeatedInstruments"`
	Frequency           []postponementFrequency    `json:"frequency"`
	Executors           []postponementPersonCount  `json:"executors"`
	Stages              []postponementStageCount   `json:"stages"`
	PersonEventPairs    int                        `json:"personEventPairs"`
	SharedEvents        int                        `json:"sharedEvents"`
	UnidentifiedEvents  int                        `json:"unidentifiedEvents"`
	BoundedStageEvents  int                        `json:"boundedStageEvents"`
	Monthly             []postponementMonthCount   `json:"monthly"`
	ExtensionBins       []postponementExtensionBin `json:"extensionBins"`
	MedianExtensionDays *float64                   `json:"medianExtensionDays"`
	ExtensionEvents     int                        `json:"extensionEvents"`
	UndatedEvents       int                        `json:"undatedEvents"`
	FirstDate           string                     `json:"firstDate"`
	LastDate            string                     `json:"lastDate"`
	LastMonthPartial    bool                       `json:"lastMonthPartial"`
}

type postponementPersonCount struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Events      int    `json:"events"`
	Instruments int    `json:"instruments"`
}

type postponementStageCount struct {
	Code    string `json:"code"`
	Label   string `json:"label"`
	Certain bool   `json:"certain"`
	Events  int    `json:"events"`
}

// Called after every active filter/selection and before paging. No grouping by
// order text, and no substitution of all-history counts for this filtered cohort.
func summarizePostponements(data *tableData) *postponementReview {
	counts := map[string]int{}
	for _, row := range data.Records {
		if id := row.Groups["ID Permohonan"]; id != "" {
			counts[id]++
		}
	}
	review := &postponementReview{Events: len(data.Records), Instruments: len(counts), Frequency: []postponementFrequency{}}
	review.Executors, review.Stages = []postponementPersonCount{}, []postponementStageCount{}
	people := map[string]*postponementPersonCount{}
	personRequests := map[string]map[string]bool{}
	stageCounts := map[string]int{}
	for _, row := range data.Records {
		if row.Postponement == nil {
			continue
		}
		context := row.Postponement
		stageCounts[context.Stage.Code]++
		if context.Stage.Certain {
			review.BoundedStageEvents++
		}
		if len(context.Executors) == 0 {
			review.UnidentifiedEvents++
		}
		if len(context.Executors) > 1 {
			review.SharedEvents++
		}
		for _, person := range context.Executors {
			if people[person.ID] == nil {
				people[person.ID] = &postponementPersonCount{ID: person.ID, Name: person.Name}
				personRequests[person.ID] = map[string]bool{}
			}
			people[person.ID].Events++
			personRequests[person.ID][row.Groups["ID Permohonan"]] = true
			review.PersonEventPairs++
		}
	}
	for id, person := range people {
		person.Instruments = len(personRequests[id])
		review.Executors = append(review.Executors, *person)
	}
	sort.Slice(review.Executors, func(i, j int) bool {
		a, b := review.Executors[i], review.Executors[j]
		if a.Events != b.Events {
			return a.Events > b.Events
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return a.ID < b.ID
	})
	for _, stage := range postponementStages {
		if stage.Certain || stageCounts[stage.Code] > 0 {
			review.Stages = append(review.Stages, postponementStageCount{stage.Code, stage.Label, stage.Certain, stageCounts[stage.Code]})
		}
	}
	bins := map[int]int{}
	for _, count := range counts {
		bins[count]++
		if count > 1 {
			review.RepeatedInstruments++
		}
	}
	for count, tools := range bins {
		review.Frequency = append(review.Frequency, postponementFrequency{count, tools})
	}
	sort.Slice(review.Frequency, func(i, j int) bool { return review.Frequency[i].Events < review.Frequency[j].Events })
	addPostponementInsights(review, data)
	return review
}

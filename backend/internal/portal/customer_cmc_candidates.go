package portal

import (
	"regexp"
	"sort"
	"strings"
	"time"
)

// These are retrieval hints from literal source labels, never technical reviews.
// A same-quantity CMC can use a different instrument/method, medium or uncertainty.
type customerCMCCandidateAssessment struct {
	Status      string   `json:"status"`
	Quantity    string   `json:"quantity"`
	Identifiers []string `json:"identifiers"`
	Basis       string   `json:"basis"`
	NeedsReview []string `json:"needsReview"`
}

var customerCMCWords = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func customerCMCQuantities(text string) []string {
	words := " " + customerCMCWords.ReplaceAllString(strings.ToLower(text), " ") + " "
	contains := func(values ...string) bool {
		for _, value := range values {
			if strings.Contains(words, " "+value+" ") {
				return true
			}
		}
		return false
	}
	// Generic words such as "flow" or "standard" alone are deliberately not
	// enough for a match. Mixed quantities remain ambiguous rather than choosing
	// whichever alias happens to appear first.
	quantities := []string{}
	if contains("torque", "torsi", "torque wrench", "kunci momen") {
		quantities = append(quantities, "TORQUE")
	}
	if contains("force", "gaya", "load cell", "loadcell", "proving ring", "force measuring device") {
		quantities = append(quantities, "FORCE")
	}
	if contains("pressure", "tekanan", "manometer", "pmd", "dead weight tester") {
		quantities = append(quantities, "PRESSURE")
	}
	if contains("water flowrate", "gas flowrate", "flow rate", "flowmeter", "flow meter", "aliran", "l min", "lpm") {
		quantities = append(quantities, "FLOW")
	}
	if contains("density", "densitas", "densimeter", "hidrometer", "hydrometer", "massa jenis", "mass density") {
		quantities = append(quantities, "DENSITY")
	}
	if contains("volume", "pipet", "pipette", "micropipet", "mikropipet", "buret", "burette", "labu ukur", "gelas ukur") {
		quantities = append(quantities, "VOLUME")
	}
	if contains("conventional mass", "mass standard", "anak timbangan", "timbangan", "mass", "massa", "balance", "weights") && !contains("massa jenis", "mass density") {
		quantities = append(quantities, "MASS")
	}
	return quantities
}

func customerCMCQuantity(text string) string {
	quantities := customerCMCQuantities(text)
	if len(quantities) == 1 {
		return quantities[0]
	}
	return ""
}

func customerCMCQuantityLabel(quantity string) string {
	return map[string]string{"MASS": "Massa", "PRESSURE": "Tekanan", "FORCE": "Gaya", "TORQUE": "Torsi", "FLOW": "Aliran", "VOLUME": "Volume", "DENSITY": "Densitas", "": "Belum dapat dikelompokkan"}[quantity]
}

func customerCMCCandidates(source customerCMCSource, catalog []customerCMCPublished) customerCMCCandidateAssessment {
	quantity := customerCMCQuantity(source.Parameter)
	// Catalogue names are explicit source labels, and only provide a quantity
	// hint. Never infer the quantity from the laboratory name or an organization.
	if quantity == "" && len(customerCMCQuantities(source.Parameter)) == 0 {
		quantity = customerCMCQuantity(source.CatalogName)
	}
	assessment := customerCMCCandidateAssessment{
		Status: "UNCLASSIFIED", Quantity: quantity, Identifiers: []string{},
		Basis:       "Besaran dari teks parameter atau nama katalog sumber; belum memeriksa kesetaraan alat, rentang, satuan, metode, kondisi atau ketidakpastian.",
		NeedsReview: []string{"Jenis alat dan parameter", "Rentang dan satuan permintaan", "Metode dan kondisi", "Kebutuhan ketidakpastian dan nilai CMC", "Bukti pengakuan pada tanggal layanan"},
	}
	date := source.AuthorizedAt
	if date == "" {
		date = source.RegisteredAt
	}
	serviceDate, dateErr := time.Parse("2006-01-02", date)
	labEntries, sameQuantity, dateUncertain := 0, 0, false
	for _, entry := range catalog {
		if entry.CMC.LaboratoryID != source.LaboratoryID || entry.CMC.Status != "PUBLISHED" {
			continue
		}
		labEntries++
		entryQuantity := entry.quantity
		if entryQuantity == "" {
			entryQuantity = customerCMCQuantity(entry.CMC.Title)
		}
		if quantity == "" || entryQuantity != quantity {
			continue
		}
		sameQuantity++
		if dateErr != nil || entry.CMC.PublishedOn == nil {
			dateUncertain = true
			continue
		}
		published, err := time.Parse("2006-01-02", (*entry.CMC.PublishedOn)[:min(10, len(*entry.CMC.PublishedOn))])
		if err != nil {
			dateUncertain = true
			continue
		}
		if !published.After(serviceDate) {
			assessment.Identifiers = append(assessment.Identifiers, entry.CMC.Identifier)
		}
	}
	sort.Strings(assessment.Identifiers)
	switch {
	case labEntries == 0:
		assessment.Status = "NO_CATALOG"
		assessment.Basis = "Snapshot KCDB yang tersedia belum memuat CMC published untuk laboratorium ini; bukan bukti tidak memiliki kemampuan."
	case quantity == "":
		assessment.Basis = "Parameter dan nama katalog belum dapat dikelompokkan secara pasti; pemetaan besaran perlu diperiksa dari dokumen permohonan."
	case len(assessment.Identifiers) > 0:
		assessment.Status = "CANDIDATES"
		assessment.Basis = "CMC pada laboratorium dan besaran yang sama, dengan tanggal publikasi tidak setelah tanggal layanan. Ini daftar kandidat, bukan cakupan teknis terverifikasi."
	case dateUncertain && sameQuantity > 0:
		assessment.Status = "DATE_UNKNOWN"
		assessment.Basis = "CMC sebesaran tersedia, tetapi tanggal layanan atau publikasi belum cukup untuk menetapkan kandidat historis."
	default:
		assessment.Status = "NO_CANDIDATE"
		assessment.Basis = "Belum ada kandidat sebesaran dengan tanggal publikasi yang mendukung layanan pada snapshot lab ini; perlu cek kelengkapan snapshot dan bukti lain, bukan celah terkonfirmasi."
	}
	return assessment
}

func customerCMCCandidateLabels() map[string]string {
	return map[string]string{"CANDIDATES": "Ada kandidat sebesaran", "NO_CANDIDATE": "Belum ada kandidat pada snapshot", "NO_CATALOG": "Snapshot CMC lab belum tersedia", "UNCLASSIFIED": "Besaran perlu dipetakan", "DATE_UNKNOWN": "Tanggal perlu dilengkapi"}
}

type customerCMCCandidateGroup struct {
	LaboratoryID string         `json:"laboratoryId"`
	LabName      string         `json:"labName"`
	Quantity     string         `json:"quantity"`
	Label        string         `json:"label"`
	Total        int            `json:"total"`
	Counts       map[string]int `json:"counts"`
}

type customerCMCCandidateSummaryResult struct {
	Counts     map[string]int               `json:"counts"`
	ByQuantity []*customerCMCCandidateGroup `json:"byQuantity"`
	Basis      string                       `json:"basis"`
	Method     string                       `json:"method"`
}

func customerCMCCandidateSummary(items []customerCMCItem) customerCMCCandidateSummaryResult {
	counts := map[string]int{}
	for key := range customerCMCCandidateLabels() {
		counts[key] = 0
	}
	groups := map[string]*customerCMCCandidateGroup{}
	for _, item := range items {
		counts[item.Candidate.Status]++
		key := item.Source.LaboratoryID + "\x1f" + item.Candidate.Quantity
		g := groups[key]
		if g == nil {
			g = &customerCMCCandidateGroup{LaboratoryID: item.Source.LaboratoryID, LabName: item.Source.LabName, Quantity: item.Candidate.Quantity, Label: customerCMCQuantityLabel(item.Candidate.Quantity), Counts: map[string]int{}}
			groups[key] = g
		}
		g.Total++
		g.Counts[item.Candidate.Status]++
	}
	rows := []*customerCMCCandidateGroup{}
	for _, g := range groups {
		rows = append(rows, g)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].LabName+rows[i].Label < rows[j].LabName+rows[j].Label })
	return customerCMCCandidateSummaryResult{Counts: counts, ByQuantity: rows, Basis: "Pencarian kandidat dihitung ulang dari versi permohonan dan snapshot KCDB yang sedang aktif; tidak membuat review teknis atau mengubah status cakupan.", Method: "literal-source-quantity-v1"}
}

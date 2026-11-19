package portal

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

const (
	backlogV2Metric    = "backlog-v2"
	backlogProcess     = "Dalam proses"
	backlogSigned      = "Disahkan"
	backlogHandover    = "Serah terima"
	backlogCancelled   = "Batal / ditolak"
	backlogUnconfirmed = "Menunggu konfirmasi"
	backlogUnknown     = "Status belum terpetakan"
	backlogStatusGroup = "Kelompok Status"
	backlogAgeGroup    = "Kelompok Umur"
	backlogAgeColumn   = "Umur sejak daftar (hari)"
	backlogUnknownAge  = "Tanggal tidak valid / belum diisi"
)

type serviceBacklogSource struct {
	PublicationID  string `json:"publicationId"`
	Revision       int    `json:"revision"`
	File           string `json:"file"`
	Checksum       string `json:"sha256"`
	DeclaredCutoff string `json:"declaredCutoff"`
	ObservedLatest string `json:"observedLatest"`
	LastMassa      string `json:"lastMassaRegistration"`
	AgeReference   string `json:"ageReference"`
	MassaAllYears  int    `json:"massaAllYears"`
	UndatedMassa   int    `json:"undatedMassa"`
}

type serviceBacklogOrder struct {
	id, number, registered, code, status, signed, handed string
	applicationID                                        string
	hasProcess                                           bool
}

type serviceBacklogAge struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

type serviceBacklogReview struct {
	Source               *serviceBacklogSource          `json:"source"`
	Orders               int                            `json:"orders"`
	Groups               map[string]int                 `json:"groups"`
	Age                  map[string][]serviceBacklogAge `json:"age"`
	WithoutOrderNumber   int                            `json:"withoutOrderNumber"`
	WithoutProcess       int                            `json:"withoutProcess"`
	Delivered            int                            `json:"delivered"`
	WithoutDeliveryDate  int                            `json:"withoutDeliveryDate"`
	WithoutSignatureDate int                            `json:"withoutSignatureDate"`
}

// Read the publication, registration boundary and rows in one PostgreSQL
// statement so a publication change cannot pair new metadata with old rows.
const serviceBacklogSQL = `
WITH snapshot AS MATERIALIZED (
 SELECT p.id,p.revision,p.v2_batch_id,p.declared_source_date,b.nama_berkas_asli,b.checksum_berkas
 FROM sparta_aktif a JOIN sparta_publikasi p ON p.id=a.publication_id
 JOIN batch_impor b ON b.id=p.v2_batch_id WHERE a.singleton
), boundary AS MATERIALIZED (
 SELECT max(r.data_mentah->>'tgl_pendaftaran') AS latest
 FROM snapshot p JOIN sparta_identitas_aktif v ON v.active_publication_id=p.id AND v.schema_version='V2'
 JOIN baris_impor r ON r.id=v.source_row_id AND r.batch_impor_id=p.v2_batch_id
 WHERE r.data_mentah->>'tgl_pendaftaran' ~ '^(19|20)[0-9]{2}-[0-9]{2}-[0-9]{2}$'
   AND pg_input_is_valid(r.data_mentah->>'tgl_pendaftaran','date')
)
SELECT p.id::text,p.revision,p.nama_berkas_asli,p.checksum_berkas,COALESCE(p.declared_source_date::text,''),
 COALESCE(boundary.latest,''),
 COALESCE(i.source_key,''),COALESCE(raw.data_mentah->>'no_order',''),
 COALESCE(raw.data_mentah->>'tgl_pendaftaran',''),COALESCE(raw.data_mentah->>'status_tracking_id',''),
 COALESCE(NULLIF(st.data_mentah->>'status_kalab',''),st.data_mentah->>'status_upk',''),
 COALESCE(t.data_mentah->>'tgl_pengesahan',''),COALESCE(t.data_mentah->>'tgl_serah_alat',''),t.id IS NOT NULL,
 COALESCE(binding.permohonan_id::text,i.permohonan_id::text,'')
FROM snapshot p CROSS JOIN boundary
LEFT JOIN sparta_identitas_aktif i ON i.active_publication_id=p.id AND i.schema_version='V2'
 AND i.laboratorium_id IN (SELECT id FROM laboratorium WHERE slug='lab-massa' AND kode_direktorat='SNSU_MRB')
LEFT JOIN baris_impor raw ON raw.id=i.source_row_id AND raw.batch_impor_id=p.v2_batch_id
LEFT JOIN sparta_proyeksi_order binding ON binding.publication_id=i.publication_id AND binding.source_table=i.source_table AND binding.source_key=i.source_key
LEFT JOIN baris_impor t ON t.batch_impor_id=p.v2_batch_id AND t.lembar_sumber='kalibrasi_pelaksanaan' AND t.id_sumber_teks=i.source_key
LEFT JOIN baris_impor st ON st.batch_impor_id=p.v2_batch_id AND st.lembar_sumber='status_tracking'
 AND st.id_sumber_teks=raw.data_mentah->>'status_tracking_id'
ORDER BY i.source_key`

func (api *spartaAPI) serviceBacklogTable(r *http.Request, year int, field string) (*tableData, int, error) {
	q := r.URL.Query()
	if directorateScope(r.Context()) == "SNSU_TK" {
		return nil, 403, errors.New("Backlog Massa berada di luar cakupan TK")
	}
	if field != "massa" || q.Get("value") == "amount" || q.Get("kind") != "" && q.Get("kind") != "kalibrasi" {
		return nil, 400, errors.New("Backlog V2 memerlukan cakupan kalibrasi Massa")
	}
	if q.Get("customerType") != "" || q.Get("measurement") != "" && q.Get("subscope") == "" {
		return nil, 400, errors.New("Pilih sublingkup untuk jenis pengukuran; backlog belum mendukung filter pelanggan")
	}
	scope := q.Get("backlogScope")
	switch scope {
	case "", "process", "signed", "process-signed":
	default:
		return nil, 400, errors.New("Cakupan umur Backlog Massa tidak valid")
	}
	resolver, err := api.serviceSubscopeResolver(r, field)
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, 400, err
		}
		return nil, 503, errors.New("Pemetaan backlog belum dapat dimuat")
	}
	rows, err := api.db.Query(r.Context(), serviceBacklogSQL)
	if err != nil {
		return nil, 503, errors.New("Snapshot Backlog Massa belum dapat dimuat")
	}
	defer rows.Close()
	var source *serviceBacklogSource
	orders := []serviceBacklogOrder{}
	for rows.Next() {
		var provenance serviceBacklogSource
		var order serviceBacklogOrder
		err := rows.Scan(&provenance.PublicationID, &provenance.Revision, &provenance.File, &provenance.Checksum, &provenance.DeclaredCutoff, &provenance.ObservedLatest,
			&order.id, &order.number, &order.registered, &order.code, &order.status, &order.signed, &order.handed, &order.hasProcess, &order.applicationID)
		if err != nil {
			return nil, 503, errors.New("Snapshot Backlog Massa belum dapat dibaca")
		}
		if source == nil {
			source = &provenance
		}
		if order.id != "" && (resolver == nil || resolver.Match("REQUEST", order.applicationID)) {
			orders = append(orders, order)
		}
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Snapshot Backlog Massa belum dapat dimuat")
	}
	if requested := q.Get("backlogPublication"); requested != "" && (source == nil || requested != source.PublicationID) {
		return nil, 409, errors.New("Publikasi Backlog Massa berubah. Buka kembali ringkasan untuk memuat publikasi aktif")
	}
	return buildServiceBacklogTable(orders, source, year, q.Get("years"), scope), 200, nil
}

func backlogStatus(code string) string {
	switch code {
	case "1":
		return backlogUnconfirmed
	case "3", "5", "6", "7", "8", "9", "10", "11", "12":
		return backlogProcess
	case "13":
		return backlogSigned
	case "15", "16":
		return backlogHandover
	case "2", "4", "14":
		return backlogCancelled
	default:
		return backlogUnknown
	}
}

func backlogScopeIncludes(scope, group string) bool {
	switch scope {
	case "process":
		return group == backlogProcess
	case "signed":
		return group == backlogSigned
	case "process-signed":
		return group == backlogProcess || group == backlogSigned
	default:
		return scope == ""
	}
}

func backlogDay(value string) string {
	value = strings.TrimSpace(value)
	if len(value) != 10 || value < "1900-01-01" || value > "2099-12-31" {
		return ""
	}
	return tableDay(value)
}

func buildServiceBacklogTable(orders []serviceBacklogOrder, source *serviceBacklogSource, year int, years, scope string) *tableData {
	data := newExplorationTable("Backlog Massa · SPARTA", "Tanggal daftar", []tableColumn{
		{"No. Order", "text"}, {"ID Pendaftaran", "text"}, {"Kode Status", "text"}, {"Status SPARTA", "text"},
		{backlogStatusGroup, "text"}, {"Tanggal Daftar", "date"}, {backlogAgeColumn, "number"},
		{"Tanggal Pengesahan", "date"}, {"Tanggal Serah Alat", "date"},
	}, []string{backlogStatusGroup, "Status SPARTA", "Kode Status", backlogAgeGroup})
	data.DateCol = 5
	data.ServiceBacklogReview = &serviceBacklogReview{}
	data.SourceLabel = "SPARTA · Lab Massa"
	data.GrainNote = "Satu pendaftaran pada backup terbaru per baris. Status dalam proses memakai kode 3 dan 5–12. Umur adalah selisih sejak tanggal daftar dalam hari kalender. Definisi persentase Backlog Rate menunggu konfirmasi Lab Massa."
	if source == nil {
		data.ServiceBacklogReview = summarizeServiceBacklog(data)
		return data
	}
	provenance := *source
	source = &provenance
	data.ServiceBacklogReview.Source = source
	source.MassaAllYears = len(orders)
	source.AgeReference = backlogDay(source.DeclaredCutoff)
	if source.AgeReference == "" {
		source.AgeReference = backlogDay(source.ObservedLatest)
	}
	data.GrainNote += fmt.Sprintf(" Publikasi %s revisi %d · SHA-256 %s.", source.PublicationID, source.Revision, source.Checksum)
	if source.AgeReference != "" {
		data.GrainNote += " Acuan umur " + source.AgeReference + "."
	}
	if source.DeclaredCutoff == "" {
		data.GrainNote += " Cutoff resmi belum tercatat. Acuan umur mengikuti tanggal daftar terakhir pada publikasi aktif."
	}
	data.SourceLabel += " · " + source.File
	selected := map[string]bool{}
	if year != 0 {
		selected[strconv.Itoa(year)] = true
	}
	if years != "" && years != "0" {
		for _, entry := range strings.Split(years, ",") {
			selected[entry] = true
		}
	}
	for _, order := range orders {
		day := backlogDay(order.registered)
		if day == "" {
			source.UndatedMassa++
		} else if day > source.LastMassa {
			source.LastMassa = day
		}
		if len(selected) > 0 && (day == "" || !selected[day[:4]]) {
			continue
		}
		group := backlogStatus(order.code)
		if !backlogScopeIncludes(scope, group) {
			continue
		}
		status := strings.TrimSpace(order.status)
		if status == "" {
			status = "Belum tercatat"
		}
		var age any
		ageLabel := ""
		if group == backlogProcess || group == backlogSigned {
			label, days := requestAge(explorationRequest{Registered: day}, source.AgeReference)
			ageLabel = label
			if days != nil {
				age = *days
			}
		}
		process := "Belum tersedia"
		if order.hasProcess {
			process = "Tersedia"
		}
		addExplorationRow(data, "backlog-v2:"+source.PublicationID+":"+order.id, "kalibrasi", order.id, day,
			[]any{order.number, order.id, order.code, status, group, order.registered, age, order.signed, order.handed},
			map[string]string{backlogAgeGroup: ageLabel, "Catatan proses": process, "ID Permohonan": order.applicationID,
				"Versi sumber": "SPARTA", "Publikasi sumber": source.PublicationID, "Revisi publikasi": strconv.Itoa(source.Revision),
				"Berkas sumber": source.File, "SHA-256 sumber": source.Checksum, "Acuan umur": source.AgeReference, "Cutoff resmi": source.DeclaredCutoff})
	}
	data.ServiceBacklogReview = summarizeServiceBacklog(data)
	return data
}

func summarizeServiceBacklog(data *tableData) *serviceBacklogReview {
	review := &serviceBacklogReview{Source: data.ServiceBacklogReview.Source, Orders: len(data.Records),
		Groups: map[string]int{}, Age: map[string][]serviceBacklogAge{}}
	for _, scope := range []string{"process", "signed", "process-signed"} {
		for _, label := range []string{"0–30 hari", "31–60 hari", "61–90 hari", "91–180 hari", ">180 hari", backlogUnknownAge} {
			review.Age[scope] = append(review.Age[scope], serviceBacklogAge{Label: label})
		}
	}
	for _, row := range data.Records {
		group := row.Groups[backlogStatusGroup]
		review.Groups[group]++
		if strings.TrimSpace(row.Groups["No. Order"]) == "" {
			review.WithoutOrderNumber++
		}
		if row.Groups["Catatan proses"] == "Belum tersedia" {
			review.WithoutProcess++
		}
		if row.Groups["Kode Status"] == "16" {
			review.Delivered++
			if backlogDay(row.Groups["Tanggal Serah Alat"]) == "" {
				review.WithoutDeliveryDate++
			}
			if backlogDay(row.Groups["Tanggal Pengesahan"]) == "" {
				review.WithoutSignatureDate++
			}
		}
		for scope, bins := range review.Age {
			if !backlogScopeIncludes(scope, group) {
				continue
			}
			for i := range bins {
				if bins[i].Label == row.Groups[backlogAgeGroup] {
					bins[i].Count++
					break
				}
			}
		}
	}
	return review
}

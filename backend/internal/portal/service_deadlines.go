package portal

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/nvn01/satusnsu/backend/internal/subscope"
)

type deadlineEvent struct {
	ID, SourceTable, SourceID, RequestID, Order, Field, Instrument                                                    string
	Day, OldTarget, NewTarget, Reason, CurrentTarget, Certificate, Authorized                                         string
	Executors, Supervisors                                                                                            string
	MeasurementStart, MeasurementEnd                                                                                  string
	Registration, InstrumentSourceID                                                                                  string
	OldRaw, NewRaw, DayRaw                                                                                            string
	History                                                                                                           *deadlineHistory
	Registered, ReceivedUPK, ReceivedLab, ReportEnd, Verified, Approval, SourceAuthorized, StatusDetail, Confirmation string
	ExecutorPeople, SupervisorPeople                                                                                  []deadlinePerson
}

// A change belongs to an instrument request, not necessarily to a certificate
// already published. Aggregate certificates before joining so revisions cannot
// multiply a target-change event.
func (api *spartaAPI) deadlineTable(r *http.Request) (*tableData, int, error) {
	year, field, err := explorationFilter(r.URL.Query(), 2017, true)
	if err != nil {
		return nil, 400, err
	}
	kind := r.URL.Query().Get("kind")
	if kind == "" {
		kind = "target_selesai"
	}
	if kind != "target_selesai" && kind != "target_terima_alat" {
		return nil, 400, errors.New("Jenis perubahan target tidak valid")
	}
	direction := r.URL.Query().Get("direction")
	if direction != "" && direction != "postponed" {
		return nil, 400, errors.New("Arah perubahan tidak valid")
	}
	resolver, err := api.serviceSubscopeResolver(r, field)
	if err != nil {
		if errors.Is(err, subscope.ErrInvalidSelection) {
			return nil, 400, err
		}
		return nil, 503, errors.New("Pemetaan sublingkup layanan belum dapat dimuat")
	}
	rows, err := api.db.Query(r.Context(), `SELECT a.id::text,a.tabel_sumber,a.id_sumber,p.id::text,
		COALESCE(p.nomor_pesanan,''),COALESCE(p.bidang_sumber,''),COALESCE(p.nama_alat,''),
		COALESCE(a.tanggal_kejadian::text,''),COALESCE(a.tanggal_target_lama::text,''),COALESCE(a.tanggal_target_baru::text,''),
		COALESCE(a.alasan,''),COALESCE(p.target_selesai::text,''),COALESCE(c.numbers,''),COALESCE(c.authorized::text,''),
		COALESCE(staff.executors,''),COALESCE(staff.supervisors,''),
		COALESCE(p.tanggal_mulai_pengukuran::text,''),COALESCE(p.tanggal_selesai_pengukuran::text,''),
		COALESCE(p.nomor_registrasi,''),COALESCE(p.id_sumber,''),
		COALESCE(raw.data_mentah->>'attr_target_old',''),COALESCE(raw.data_mentah->>'attr_target',''),COALESCE(raw.data_mentah->>'attr_perubahan',''),
		COALESCE(p.tanggal_daftar::text,''),COALESCE(p.tanggal_terima_upk::text,''),COALESCE(p.tanggal_terima_lab::text,''),
		COALESCE(p.tanggal_selesai_laporan::text,''),COALESCE(p.tanggal_verifikasi::text,''),COALESCE(request_raw.data_mentah->>'attr_persetujuan',''),
		COALESCE(p.tanggal_pengesahan_sumber::text,''),COALESCE(request_raw.data_mentah->>'attr_status_detail',''),COALESCE(request_raw.data_mentah->>'attr_konfirmasi',''),
		COALESCE(staff.executor_people,'[]'::jsonb),COALESCE(staff.supervisor_people,'[]'::jsonb)
		FROM sparta_aktivitas_aktif a
		JOIN sparta_permohonan_aktif p ON p.id=a.permohonan_id
		JOIN laboratorium l ON l.id=p.laboratorium_id
		LEFT JOIN baris_impor raw ON a.jenis='target_selesai' AND raw.batch_impor_id=a.batch_impor_id AND raw.lembar_sumber=a.tabel_sumber
		AND raw.nomor_baris_sumber=CASE WHEN a.id_sumber~'^[0-9]+$' THEN a.id_sumber::int END
		LEFT JOIN baris_impor request_raw ON request_raw.batch_impor_id=p.batch_impor_id AND request_raw.lembar_sumber=p.tabel_sumber
		AND request_raw.nomor_baris_sumber=CASE WHEN p.id_sumber~'^[0-9]+$' THEN p.id_sumber::int END
		LEFT JOIN LATERAL (SELECT string_agg(DISTINCT f.nomor_sertifikat,', ' ORDER BY f.nomor_sertifikat) numbers,
			max(f.tanggal_pengesahan) authorized FROM fakta_sertifikat f WHERE f.permohonan_id=p.id) c ON true
		LEFT JOIN LATERAL (
		 SELECT string_agg(DISTINCT btrim(s.nama_aktor),', ' ORDER BY btrim(s.nama_aktor)) FILTER(WHERE s.jenis='pelaksana') executors,
		        string_agg(DISTINCT btrim(s.nama_aktor),', ' ORDER BY btrim(s.nama_aktor)) FILTER(WHERE s.jenis='penyelia') supervisors,
		        jsonb_agg(DISTINCT jsonb_build_object('id',s.id_aktor_sumber,'name',btrim(s.nama_aktor))) FILTER(WHERE s.jenis='pelaksana') executor_people,
		        jsonb_agg(DISTINCT jsonb_build_object('id',s.id_aktor_sumber,'name',btrim(s.nama_aktor))) FILTER(WHERE s.jenis='penyelia') supervisor_people
		 FROM sparta_aktivitas_aktif s WHERE s.permohonan_id=p.id AND NOT s.dihapus_di_sumber AND NULLIF(btrim(s.nama_aktor),'') IS NOT NULL
		) staff ON true
		WHERE a.jenis=$1 AND NOT a.dihapus_di_sumber AND NOT p.dihapus_di_sumber
		AND ($2='' OR l.kode_direktorat::text=$2)
		ORDER BY a.tanggal_kejadian NULLS LAST,a.tabel_sumber,a.id_sumber`, kind, directorateScope(r.Context()))
	if err != nil {
		return nil, 503, errors.New("Riwayat perubahan target belum dapat dimuat")
	}
	defer rows.Close()
	items := []deadlineEvent{}
	for rows.Next() {
		var item deadlineEvent
		var executorJSON, supervisorJSON []byte
		if err := rows.Scan(&item.ID, &item.SourceTable, &item.SourceID, &item.RequestID, &item.Order, &item.Field, &item.Instrument, &item.Day, &item.OldTarget, &item.NewTarget, &item.Reason, &item.CurrentTarget, &item.Certificate, &item.Authorized, &item.Executors, &item.Supervisors, &item.MeasurementStart, &item.MeasurementEnd, &item.Registration, &item.InstrumentSourceID, &item.OldRaw, &item.NewRaw, &item.DayRaw, &item.Registered, &item.ReceivedUPK, &item.ReceivedLab, &item.ReportEnd, &item.Verified, &item.Approval, &item.SourceAuthorized, &item.StatusDetail, &item.Confirmation, &executorJSON, &supervisorJSON); err != nil {
			return nil, 503, errors.New("Riwayat perubahan target belum dapat dibaca")
		}
		if json.Unmarshal(executorJSON, &item.ExecutorPeople) != nil || json.Unmarshal(supervisorJSON, &item.SupervisorPeople) != nil {
			return nil, 503, errors.New("Penugasan sumber belum dapat dibaca")
		}
		item.Field = sourceField(item.Field)
		if (field == "" || item.Field == field) && resolver.Match("REQUEST", item.RequestID) {
			items = append(items, item)
		}
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Riwayat perubahan target belum dapat dibaca")
	}
	histories := map[string]deadlineHistory{}
	if kind == "target_selesai" {
		histories = deadlineHistories(items)
	}
	selected := []deadlineEvent{}
	for _, item := range items {
		_, change := targetDifference(item.OldTarget, item.NewTarget)
		if (year == 0 || strings.HasPrefix(item.Day, strconv.Itoa(year)+"-")) && (direction == "" || change == "Dimundurkan") {
			if history, ok := histories[item.RequestID]; ok {
				item.History = &history
			}
			selected = append(selected, item)
		}
	}
	data := buildDeadlineTable(selected, kind, direction == "postponed")
	if direction == "postponed" {
		data.Title = "Kejadian pengunduran tenggat selesai alat"
	}
	return data, 200, nil
}

func targetDifference(old, next string) (any, string) {
	if old == "" || next == "" {
		return nil, "Tanggal target belum lengkap"
	}
	a, validA := reviewTargetDay(old)
	b, validB := reviewTargetDay(next)
	if !validA || !validB {
		return nil, "Tanggal target perlu diperiksa"
	}
	days := b.Sub(a).Hours() / 24
	if days > 0 {
		return days, "Dimundurkan"
	}
	if days < 0 {
		return days, "Dimajukan"
	}
	return days, "Tanggal tetap"
}

func buildDeadlineTable(items []deadlineEvent, kind string, directorView ...bool) *tableData {
	director := kind == "target_selesai" && len(directorView) > 0 && directorView[0]
	title := "Kejadian perubahan tenggat selesai alat"
	if kind == "target_terima_alat" {
		title = "Tracking perubahan target terima alat"
	}
	data := newExplorationTable(title, "Tanggal perubahan target", []tableColumn{
		{"No. Order", "text"}, {"Bidang", "text"}, {"Alat", "text"}, {"Tanggal Perubahan", "date"},
		{"Target Lama", "date"}, {"Target Baru", "date"}, {"Selisih Target (hari)", "number"},
		{"Arah Perubahan", "text"}, {"Alasan", "text"}, {"Target Selesai Snapshot", "date"},
		{"No. Sertifikat", "text"}, {"Tanggal Pengesahan Terakhir", "date"}, {"Status Sertifikat", "text"},
		{"Pengesahan vs Target Lama (hari)", "number"}, {"Pengesahan vs Target Baru (hari)", "number"},
		{"Ketepatan Target", "text"},
		{"Pelaksana tercatat pada alat", "text"}, {"Penyelia tercatat pada alat", "text"},
		{"Mulai Pengukuran (snapshot)", "date"}, {"Selesai Pengukuran (snapshot)", "date"},
		{"Alasan sumber", "text"}, {"Kelengkapan Alasan", "text"},
		{"Pengukuran vs Target Lama", "text"}, {"Waktu Perubahan", "text"},
	}, []string{"Bidang", "Alasan", "Arah Perubahan", "Status Sertifikat", "Ketepatan Target", "Bulan", "Alasan sumber", "Kelengkapan Alasan", "Pengukuran vs Target Lama", "Waktu Perubahan", "Pelaksana tercatat pada alat", "Penyelia tercatat pada alat"})
	data.DateCol = 3
	data.SourceLabel = "SQL SPARTA · aktivitas_layanan terkait permohonan"
	data.GrainNote = "Satu baris menunjukkan satu kali perubahan target pada satu alat. Satu order bisa berisi beberapa alat, dan target tiap alat bisa berubah beberapa kali. Selisih hari positif berarti target menjadi lebih lambat. Pelaksana dan penyelia berasal dari kegiatan yang terhubung ke alat yang sama, bukan orang yang mengubah target atau bukti penyebab keterlambatan. Nama pengubah target tidak tersedia. Tanggal pengesahan memakai sertifikat terakhir yang terhubung di aplikasi. Alasan mengikuti isian sumber."
	data.GrainNote += " Alasan ditampilkan sesuai teks sumber tanpa klasifikasi sebab dari kata kunci. Alasan terisi belum berarti benar atau telah disetujui. Tanggal pengukuran berasal dari snapshot alat, bukan rekonstruksi kondisi saat target diubah."
	if kind == "target_selesai" {
		data.GrainNote += " Satu alat berarti satu entri alat pada satu permohonan, bukan alat fisik unik lintas pendaftaran. Selisih memakai hari kalender, bukan hari kerja atau SLA resmi. Frekuensi ringkasan mengikuti hasil filter; frekuensi riwayat pada Rincian memakai seluruh catatan tersimpan untuk ID permohonan yang sama. Cutoff resmi snapshot belum tersedia, bukan data live atau tahun penuh. Tanggal tidak wajar/tidak terpetakan tidak dihitung; literal sumber tetap tersedia."
	}
	canonicalNames := map[string]string{}
	if director {
		data.Groups = append(data.Groups, postponementPersonGroup, postponementStageGroup)
		data.Groups = append(data.Groups, "Kelompok tambahan target")
		data.GrainNote += " Relasi pelaksana memakai ID penugasan pada sumber; bukan penilaian keterlambatan per orang. Kejadian bersama dapat muncul pada beberapa orang sehingga total antarorang tidak aditif. Tidak ada penetapan tahap penanggung jawab dari alasan atau posisi tanggal perubahan; tanggal sumber dipertahankan sebagai bukti saja."
		for _, item := range items {
			for _, person := range uniqueDeadlinePeople(item.ExecutorPeople) {
				if name, ok := canonicalNames[person.ID]; !ok || person.Name < name {
					canonicalNames[person.ID] = person.Name
				}
			}
		}
	}
	for _, item := range items {
		if director {
			people := uniqueDeadlinePeople(item.ExecutorPeople)
			for i := range people {
				people[i].Name = canonicalNames[people[i].ID]
			}
			item.ExecutorPeople = people
		}
		difference, direction := targetDifference(item.OldTarget, item.NewTarget)
		reason := strings.TrimSpace(item.Reason)
		if reason == "" {
			reason = "Alasan belum diisi"
		}
		status := "Belum ada sertifikat terhubung"
		if item.Authorized != "" {
			status = "Ada sertifikat terhubung"
		}
		var vsOld, vsNew any
		if kind == "target_selesai" {
			vsOld, _ = targetDifference(item.OldTarget, item.Authorized)
			vsNew, _ = targetDifference(item.NewTarget, item.Authorized)
		}
		comparison := "Target pembanding belum lengkap"
		if item.Authorized == "" {
			comparison = "Belum ada sertifikat terhubung"
		} else if tableDay(item.Day) == "" {
			comparison = "Tanggal perubahan belum lengkap"
		} else if item.Day > item.Authorized {
			comparison = "Perubahan setelah pengesahan"
		} else if vsOld != nil && vsNew != nil {
			switch {
			case vsNew.(float64) > 0:
				comparison = "Terbit melewati target baru"
			case vsOld.(float64) > 0:
				comparison = "Melewati target lama, sesuai target baru"
			default:
				comparison = "Sesuai kedua target"
			}
		}
		extras := map[string]string{}
		if kind == "target_selesai" {
			extras = deadlineHistoryFields(item)
		}
		for label, value := range map[string]string{"ID Permohonan": item.RequestID, "ID Aktivitas": item.ID, "Jenis Perubahan": kind, "No. Registrasi": item.Registration, "ID Alat SPARTA": item.InstrumentSourceID} {
			extras[label] = value
		}
		addExplorationRow(data, "deadline:"+item.ID, item.SourceTable, item.SourceID, item.Day, []any{
			item.Order, explorationLabName(item.Field), item.Instrument, item.Day, item.OldTarget, item.NewTarget, difference, direction, reason, item.CurrentTarget, item.Certificate, item.Authorized, status, vsOld, vsNew, comparison, item.Executors, item.Supervisors,
			item.MeasurementStart, item.MeasurementEnd, deadlineSourceReason(item.Reason), deadlineReasonQuality(item.Reason), deadlineMeasurementContext(item), deadlineChangeTiming(item),
		}, extras)
		if director {
			enrichPostponementRow(data, item)
			label := "Belum tersedia"
			if days, valid := parseTableNumber(difference); valid && days > 0 {
				label = ">90"
				for i, ceiling := range []float64{7, 14, 30, 60, 90} {
					if days <= ceiling {
						label = []string{"1–7", "8–14", "15–30", "31–60", "61–90"}[i]
						break
					}
				}
			}
			data.Records[len(data.Records)-1].Groups["Kelompok tambahan target"] = label
		}
	}
	return data
}

package portal

import (
	"errors"
	"net/http"
	"strings"
	"time"
)

type deadlineEvent struct {
	ID, SourceTable, SourceID, RequestID, Order, Field, Instrument            string
	Day, OldTarget, NewTarget, Reason, CurrentTarget, Certificate, Authorized string
	Executors, Supervisors                                                    string
	MeasurementStart, MeasurementEnd                                          string
	Registration, InstrumentSourceID                                          string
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
	rows, err := api.db.Query(r.Context(), `SELECT a.id::text,a.tabel_sumber,a.id_sumber,p.id::text,
		COALESCE(p.nomor_pesanan,''),COALESCE(p.bidang_sumber,''),COALESCE(p.nama_alat,''),
		COALESCE(a.tanggal_kejadian::text,''),COALESCE(a.tanggal_target_lama::text,''),COALESCE(a.tanggal_target_baru::text,''),
		COALESCE(a.alasan,''),COALESCE(p.target_selesai::text,''),COALESCE(c.numbers,''),COALESCE(c.authorized::text,''),
		COALESCE(staff.executors,''),COALESCE(staff.supervisors,''),
		COALESCE(p.tanggal_mulai_pengukuran::text,''),COALESCE(p.tanggal_selesai_pengukuran::text,''),
		COALESCE(p.nomor_registrasi,''),COALESCE(p.id_sumber,'')
		FROM aktivitas_layanan a
		JOIN permohonan_layanan p ON p.id=a.permohonan_id
		JOIN laboratorium l ON l.id=p.laboratorium_id
		LEFT JOIN LATERAL (SELECT string_agg(DISTINCT f.nomor_sertifikat,', ' ORDER BY f.nomor_sertifikat) numbers,
			max(f.tanggal_pengesahan) authorized FROM fakta_sertifikat f WHERE f.permohonan_id=p.id) c ON true
		LEFT JOIN LATERAL (
		 SELECT string_agg(DISTINCT btrim(s.nama_aktor),', ' ORDER BY btrim(s.nama_aktor)) FILTER(WHERE s.jenis='pelaksana') executors,
		        string_agg(DISTINCT btrim(s.nama_aktor),', ' ORDER BY btrim(s.nama_aktor)) FILTER(WHERE s.jenis='penyelia') supervisors
		 FROM aktivitas_layanan s WHERE s.permohonan_id=p.id AND NOT s.dihapus_di_sumber AND NULLIF(btrim(s.nama_aktor),'') IS NOT NULL
		) staff ON true
		WHERE a.jenis=$1 AND NOT a.dihapus_di_sumber AND NOT p.dihapus_di_sumber
		AND ($2='' OR l.kode_direktorat::text=$2)
		AND ($3=0 OR EXTRACT(year FROM a.tanggal_kejadian)::int=$3)
		ORDER BY a.tanggal_kejadian NULLS LAST,a.tabel_sumber,a.id_sumber`, kind, directorateScope(r.Context()), year)
	if err != nil {
		return nil, 503, errors.New("Riwayat perubahan target belum dapat dimuat")
	}
	defer rows.Close()
	items := []deadlineEvent{}
	for rows.Next() {
		var item deadlineEvent
		if err := rows.Scan(&item.ID, &item.SourceTable, &item.SourceID, &item.RequestID, &item.Order, &item.Field, &item.Instrument, &item.Day, &item.OldTarget, &item.NewTarget, &item.Reason, &item.CurrentTarget, &item.Certificate, &item.Authorized, &item.Executors, &item.Supervisors, &item.MeasurementStart, &item.MeasurementEnd, &item.Registration, &item.InstrumentSourceID); err != nil {
			return nil, 503, errors.New("Riwayat perubahan target belum dapat dibaca")
		}
		item.Field = sourceField(item.Field)
		_, change := targetDifference(item.OldTarget, item.NewTarget)
		if (field == "" || item.Field == field) && (direction == "" || change == "Dimundurkan") {
			items = append(items, item)
		}
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Riwayat perubahan target belum dapat dibaca")
	}
	data := buildDeadlineTable(items, kind)
	if direction == "postponed" {
		data.Title = "Kejadian pengunduran tenggat selesai alat"
	}
	return data, 200, nil
}

func targetDifference(old, next string) (any, string) {
	a, e1 := time.Parse("2006-01-02", old)
	b, e2 := time.Parse("2006-01-02", next)
	if e1 != nil || e2 != nil {
		return nil, "Tanggal target belum lengkap"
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

func buildDeadlineTable(items []deadlineEvent, kind string) *tableData {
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
		{"Kelompok Alasan", "text"}, {"Kelengkapan Alasan", "text"},
		{"Pengukuran vs Target Lama", "text"}, {"Waktu Perubahan", "text"},
	}, []string{"Bidang", "Alasan", "Arah Perubahan", "Status Sertifikat", "Ketepatan Target", "Bulan", "Kelompok Alasan", "Kelengkapan Alasan", "Pengukuran vs Target Lama", "Waktu Perubahan", "Pelaksana tercatat pada alat", "Penyelia tercatat pada alat"})
	data.DateCol = 3
	data.SourceLabel = "SQL SPARTA · aktivitas_layanan terkait permohonan"
	data.GrainNote = "Satu baris menunjukkan satu kali perubahan target pada satu alat. Satu order bisa berisi beberapa alat, dan target tiap alat bisa berubah beberapa kali. Selisih hari positif berarti target menjadi lebih lambat. Pelaksana dan penyelia berasal dari kegiatan yang terhubung ke alat yang sama, bukan orang yang mengubah target atau bukti penyebab keterlambatan. Nama pengubah target tidak tersedia. Tanggal pengesahan memakai sertifikat terakhir yang terhubung di aplikasi. Alasan mengikuti isian sumber."
	data.GrainNote += " Kelompok alasan adalah olahan kata kunci, bukan kesimpulan penyebab. Kelengkapan alasan membantu memilih catatan untuk ditinjau; alasan terisi belum berarti alasannya benar atau telah disetujui. Tanggal pengukuran berasal dari snapshot alat, bukan rekonstruksi kondisi saat target diubah."
	for _, item := range items {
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
		addExplorationRow(data, "deadline:"+item.ID, item.SourceTable, item.SourceID, item.Day, []any{
			item.Order, explorationLabName(item.Field), item.Instrument, item.Day, item.OldTarget, item.NewTarget, difference, direction, reason, item.CurrentTarget, item.Certificate, item.Authorized, status, vsOld, vsNew, comparison, item.Executors, item.Supervisors,
			item.MeasurementStart, item.MeasurementEnd, deadlineReasonGroup(item.Reason), deadlineReasonQuality(item.Reason), deadlineMeasurementContext(item), deadlineChangeTiming(item),
		}, map[string]string{"ID Permohonan": item.RequestID, "ID Aktivitas": item.ID, "Jenis Perubahan": kind, "No. Registrasi": item.Registration, "ID Alat SPARTA": item.InstrumentSourceID})
	}
	return data
}

package portal

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type deadlineEvent struct {
	ID, SourceTable, SourceID, RequestID, Order, Field, Instrument            string
	Day, OldTarget, NewTarget, Reason, CurrentTarget, Certificate, Authorized string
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
	rows, err := api.db.Query(r.Context(), `SELECT a.id::text,a.tabel_sumber,a.id_sumber,p.id::text,
		COALESCE(p.nomor_pesanan,''),COALESCE(p.bidang_sumber,''),COALESCE(p.nama_alat,''),
		COALESCE(a.tanggal_kejadian::text,''),COALESCE(a.tanggal_target_lama::text,''),COALESCE(a.tanggal_target_baru::text,''),
		COALESCE(a.alasan,''),COALESCE(p.target_selesai::text,''),COALESCE(c.numbers,''),COALESCE(c.authorized::text,'')
		FROM aktivitas_layanan a
		JOIN permohonan_layanan p ON p.id=a.permohonan_id
		JOIN laboratorium l ON l.id=p.laboratorium_id
		LEFT JOIN LATERAL (SELECT string_agg(DISTINCT f.nomor_sertifikat,', ' ORDER BY f.nomor_sertifikat) numbers,
			max(f.tanggal_pengesahan) authorized FROM fakta_sertifikat f WHERE f.permohonan_id=p.id) c ON true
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
		if err := rows.Scan(&item.ID, &item.SourceTable, &item.SourceID, &item.RequestID, &item.Order, &item.Field, &item.Instrument, &item.Day, &item.OldTarget, &item.NewTarget, &item.Reason, &item.CurrentTarget, &item.Certificate, &item.Authorized); err != nil {
			return nil, 503, errors.New("Riwayat perubahan target belum dapat dibaca")
		}
		item.Field = sourceField(item.Field)
		if field == "" || item.Field == field {
			items = append(items, item)
		}
	}
	if rows.Err() != nil {
		return nil, 503, errors.New("Riwayat perubahan target belum dapat dibaca")
	}
	return buildDeadlineTable(items, kind), 200, nil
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
	title := "Tracking perubahan tenggat selesai order"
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
	}, []string{"Bidang", "Alasan", "Arah Perubahan", "Status Sertifikat", "Ketepatan Target", "Bulan"})
	data.DateCol = 3
	data.SourceLabel = "SQL SPARTA · aktivitas_layanan terkait permohonan"
	data.GrainNote = "Satu baris menunjukkan satu kali perubahan target pada satu alat. Satu order bisa berisi beberapa alat, dan target tiap alat bisa berubah beberapa kali. Selisih hari positif berarti target menjadi lebih lambat. Tanggal pengesahan memakai sertifikat terakhir yang terhubung di aplikasi; sertifikat yang belum terhubung belum dapat dibandingkan. Alasan mengikuti isian petugas. Perubahan tanggal saja belum menjelaskan penyebab keterlambatan."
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
			item.Order, explorationLabName(item.Field), item.Instrument, item.Day, item.OldTarget, item.NewTarget, difference, direction, reason, item.CurrentTarget, item.Certificate, item.Authorized, status, vsOld, vsNew, comparison,
		}, map[string]string{"ID Permohonan": item.RequestID, "ID Aktivitas": item.ID, "Jenis Perubahan": kind})
	}
	return data
}

func deadlineMetrics(data *tableData) []tableMetric {
	requests, orders := map[string]bool{}, map[string]bool{}
	postponed := 0
	for _, row := range data.Records {
		requests[row.Groups["ID Permohonan"]] = true
		if order := row.Groups["No. Order"]; order != "" {
			orders[fmt.Sprint(row.Groups["Bidang"], "|", order)] = true
		}
		if row.Groups["Arah Perubahan"] == "Dimundurkan" {
			postponed++
		}
	}
	return []tableMetric{{Label: "Permohonan alat terdampak", Value: float64(len(requests))}, {Label: "Order berbeda per lab", Value: float64(len(orders))}, {Label: "Kejadian target dimundurkan", Value: float64(postponed)}}
}

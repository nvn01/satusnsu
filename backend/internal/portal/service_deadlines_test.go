package portal

import (
	"fmt"
	"net/url"
	"testing"
)

func TestDeadlineTrackingPreservesEventsMissingTargetsAndUnpublishedRequests(t *testing.T) {
	data := buildDeadlineTable([]deadlineEvent{
		{ID: "1", RequestID: "a", Order: "O1", Field: "massa", Day: "2026-01-02", OldTarget: "2026-01-01", NewTarget: "2026-01-11", Reason: "Menunggu data pelanggan", Authorized: "2026-01-08", Executors: "Pelaksana Sumber", Supervisors: "Penyelia Sumber"},
		{ID: "2", RequestID: "a", Order: "O1", Field: "massa", OldTarget: "2026-01-11", NewTarget: "2026-01-21"},
		{ID: "3", RequestID: "b", Order: "O1", Field: "massa", OldTarget: "2026-01-11", NewTarget: "2026-01-10"},
		{ID: "4", RequestID: "c", Order: "O1", Field: "panjang", NewTarget: "2026-01-11"},
	}, "target_selesai")
	if len(data.Records) != 4 {
		t.Fatal("events were lost or multiplied")
	}
	first := data.Records[0]
	if first.Cells[16] != "Pelaksana Sumber" || first.Cells[17] != "Penyelia Sumber" {
		t.Fatal("linked handler names lost")
	}
	if first.Cells[6] != float64(10) || first.Cells[13] != float64(7) || first.Cells[14] != float64(-3) {
		t.Fatalf("wrong comparisons: %+v", first.Cells)
	}
	if first.Groups["Ketepatan Target"] != "Melewati target lama, sesuai target baru" {
		t.Fatalf("original deadline hidden by revision: %+v", first.Groups)
	}
	if data.Records[3].Cells[6] != nil || data.Records[3].Groups["Arah Perubahan"] != "Tanggal target belum lengkap" {
		t.Fatal("missing target became zero")
	}
	if data.Records[1].Groups["Status Sertifikat"] != "Belum ada sertifikat terhubung" || data.Records[1].Groups["Alasan"] != "Alasan belum diisi" {
		t.Fatal("unfinished requests or blank reasons were misrepresented")
	}
}

func TestDeadlineReasonChartsRetainAllEventsWithBoundedCategories(t *testing.T) {
	items := []deadlineEvent{}
	for i := 0; i < 30; i++ {
		items = append(items, deadlineEvent{ID: fmt.Sprint(i), Reason: fmt.Sprint("Alasan sumber ", i)})
	}
	data := buildDeadlineTable(items, "target_selesai")
	data.Chart = buildTableChart(data, "Alasan")
	configureExplorationChart(data, url.Values{"view": {"deadlines"}})
	if len(data.Chart.Points) != 13 || !data.Chart.Points[12].Remainder || data.Chart.Points[12].Value != 18 || len(data.Records) != 30 {
		t.Fatal("reason chart lost events or became unbounded")
	}
	missing := buildDeadlineTable([]deadlineEvent{{Authorized: "2026-01-08", OldTarget: "2026-01-01", NewTarget: "2026-01-11"}}, "target_selesai")
	if missing.Records[0].Groups["Ketepatan Target"] != "Tanggal perubahan belum lengkap" {
		t.Fatal("undated change implies timing of authorization")
	}
}

func TestProvinceMapKeepsAllMappedProvincesAndUnknownRows(t *testing.T) {
	items := []explorationRequest{{ID: "unknown", Kind: "kalibrasi", Field: "massa", Address: "alamat tidak dikenali"}}
	for i, address := range []string{"Aceh", "Sumatera Utara", "Sumatera Barat", "Riau", "Jambi", "Sumatera Selatan", "Bengkulu", "Lampung", "Banten", "Jawa Barat", "Jawa Tengah", "Jawa Timur", "Bali"} {
		items = append(items, explorationRequest{ID: address, Kind: "kalibrasi", Field: "panjang", Address: address, Year: 2026 + i%2})
	}
	data := buildServiceLocationTable(items, "Peta")
	data.Chart = buildTableChart(data, "Provinsi")
	data.Chart.Type = "map"
	configureExplorationChart(data, map[string][]string{"view": {"services"}, "metric": {"locations"}})
	if len(data.Chart.Points) != 13 || len(data.Records) != 14 {
		t.Fatalf("map truncated provinces or lost unknown address: %d / %d", len(data.Chart.Points), len(data.Records))
	}
	for _, point := range data.Chart.Points {
		if point.Label == "Belum terpetakan" {
			t.Fatal("unknown address plotted as a province")
		}
	}
}

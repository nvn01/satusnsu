package akip

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

func (api *API) export(w http.ResponseWriter, r *http.Request) {
	a, e := api.authorize(r.Context(), r, api.db, false)
	if e != nil {
		respondError(w, e)
		return
	}
	year, period, scopes, e := filter(r, a)
	if e != nil {
		respondError(w, e)
		return
	}
	kind := r.URL.Query().Get("kind")
	if kind != "" && !validKind(kind) {
		respondError(w, fail(400, "Jenis rekaman tidak valid"))
		return
	}
	where := ` WHERE r.tahun=$1 AND r.cakupan=ANY($2::text[])AND($3='' OR r.periode=$3 OR r.periode='')AND($4='' OR r.jenis=$4)`
	sql := currentSelect + where + ` ORDER BY r.cakupan,r.jenis,v.data->>'title' LIMIT 20000`
	if a.AggregateOnly {
		sql = publishedSelect + where + ` ORDER BY r.id,p.diterbitkan_pada DESC,p.id DESC LIMIT 20000`
	}
	records, e := queryRecords(r.Context(), api.db, sql, year, scopes, period, kind)
	if e != nil {
		respondError(w, e)
		return
	}
	f := excelize.NewFile()
	defer f.Close()
	sheet := "AKIP"
	if a.AggregateOnly {
		sheet = "Ringkasan"
	}
	f.SetSheetName("Sheet1", sheet)
	header := []any{"kind", "scope", "year", "period", "code", "title", "unit", "target", "reportedValue", "value", "definition", "basis", "sourceCutoff", "sourceReference", "notes", "targetText", "reportedTextValue", "textValue"}
	if a.AggregateOnly {
		header = []any{"Jenis", "Cakupan", "Tahun", "Periode", "Indikator", "Judul", "Satuan", "Target", "Nilai terbit", "Capaian (%)", "Target kategori", "Nilai kategori", "Cutoff sumber", "Referensi sumber"}
	}
	if e = f.SetSheetRow(sheet, "A1", &header); e != nil {
		respondError(w, e)
		return
	}
	row := 2
	for _, x := range records {
		d := x.Data
		values := []any{x.Kind, x.Scope, x.Year, x.Period, d.Code, d.Title, d.Unit, numericString(d.Target), numericString(d.ReportedValue), numericString(d.Value), d.Definition, d.Basis, d.SourceCutoff, d.SourceReference, d.Notes, d.TargetText, d.ReportedTextValue, d.TextValue}
		if a.AggregateOnly {
			if x.Kind != "INDICATOR" {
				continue
			}
			values = []any{x.Kind, x.Scope, x.Year, x.Period, d.Code, d.Title, d.Unit, numericString(d.Target), numericString(d.Value), numericString(achievement(d)), d.TargetText, d.TextValue, d.SourceCutoff, d.SourceReference}
		}
		if e = f.SetSheetRow(sheet, "A"+strconv.Itoa(row), &values); e != nil {
			respondError(w, e)
			return
		}
		row++
	}
	f.SetColWidth(sheet, "A", "E", 15)
	f.SetColWidth(sheet, "F", "F", 65)
	f.SetColWidth(sheet, "G", "R", 23)
	f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	f.AutoFilter(sheet, "A1:R"+strconv.Itoa(row-1), nil)
	f.NewSheet("Definisi")
	notes := [][]any{{"Satu SNSU — AKIP", "Keterangan"}, {"Cakupan", strings.Join(scopes, ", ")}, {"Periode", period}, {"Nilai kosong", "Data belum tersedia; berbeda dari nol eksplisit."}, {"Nilai terlapor", "Draf/cache sumber; bukan nilai terverifikasi atau publikasi resmi."}, {"Capaian", "Nilai terbit / target × 100 untuk indikator numerik dengan target bukan nol. Level kategori tidak dihitung sebagai persentase."}, {"Riwayat", "Publikasi mematok versi yang telah direview; perubahan draf tidak menghapus publikasi sebelumnya."}, {"Layanan", "Sertifikat, permohonan, kegiatan revisi, order, tagihan dan penerimaan mempunyai grain berbeda. Impor sumber bulanan tidak membuat fakta SPARTA baru."}, {"CMC", "Pengajuan, rekomendasi dan pengakuan published tidak dapat dipertukarkan."}}
	for i, v := range notes {
		f.SetSheetRow("Definisi", "A"+strconv.Itoa(i+1), &v)
	}
	f.SetColWidth("Definisi", "A", "A", 24)
	f.SetColWidth("Definisi", "B", "B", 110)
	buf, e := f.WriteToBuffer()
	if e != nil {
		respondError(w, e)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="akip-snsu-`+strconv.Itoa(year)+`.xlsx"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(buf.Bytes())
}

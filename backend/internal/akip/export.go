package akip

import (
	"net/http"
	"sort"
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
	kind, q, state := r.URL.Query().Get("kind"), strings.TrimSpace(r.URL.Query().Get("q")), r.URL.Query().Get("state")
	if kind != "" && !validKind(kind) || len(q) > 200 || !validRecordState(state) {
		respondError(w, fail(400, "Jenis rekaman tidak valid"))
		return
	}
	where := ` WHERE r.tahun=$1 AND r.cakupan=ANY($2::text[])AND($3='' OR r.periode=$3 OR r.periode='')AND($4='' OR r.jenis=$4)`
	args := []any{year, scopes, period, kind}
	if !a.AggregateOnly {
		where += ` AND($5='' OR strpos(lower(concat_ws(' ',v.data->>'title',v.data->>'code',v.data->>'sourceReference',v.data->>'laboratory',v.data->'work')),lower($5))>0)AND($6='' OR ` + recordState + `=$6)`
		args = append(args, q, state)
	}
	sql := currentSelect + where + ` ORDER BY r.cakupan,r.jenis,v.data->>'title' LIMIT 20000`
	if a.AggregateOnly {
		sql = publishedSelect + where + ` ORDER BY r.id,p.diterbitkan_pada DESC,p.id DESC LIMIT 20000`
	}
	records, e := queryRecords(r.Context(), api.db, sql, args...)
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
	if !a.AggregateOnly {
		header = append(header, "roCode", "componentCode", "planned", "realized", "laboratory", "workStatus", "startDate", "endDate", "reviewState")
	}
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
		if !a.AggregateOnly {
			values = append(values, d.ROCode, d.ComponentCode, numericString(d.Planned), numericString(d.Realized), d.Laboratory, d.Status, d.StartDate, d.EndDate, x.State)
		}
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
	last, _ := excelize.ColumnNumberToName(len(header))
	if row > 2 {
		f.AutoFilter(sheet, "A1:"+last+strconv.Itoa(row-1), nil)
	}
	if !a.AggregateOnly {
		f.NewSheet("Isian pekerjaan")
		workHeader := []any{"Rekaman ID", "Judul", "Isian", "Nilai"}
		f.SetSheetRow("Isian pekerjaan", "A1", &workHeader)
		f.NewSheet("Bukti")
		proofHeader := []any{"Rekaman ID", "Judul", "Nama bukti", "Referensi", "Berkas ID", "Tautan eksternal"}
		f.SetSheetRow("Bukti", "A1", &proofHeader)
		wi, pi := 2, 2
		for _, x := range records {
			keys := make([]string, 0, len(x.Data.Work))
			for key := range x.Data.Work {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				value := []any{x.ID, x.Title, key, x.Data.Work[key]}
				if e = f.SetSheetRow("Isian pekerjaan", "A"+strconv.Itoa(wi), &value); e != nil {
					respondError(w, e)
					return
				}
				wi++
			}
			for _, p := range x.Data.Evidence {
				value := []any{x.ID, x.Title, p.Label, p.Reference, p.AttachmentID, p.URL}
				if e = f.SetSheetRow("Bukti", "A"+strconv.Itoa(pi), &value); e != nil {
					respondError(w, e)
					return
				}
				pi++
			}
		}
		for _, name := range []string{"Isian pekerjaan", "Bukti"} {
			f.SetColWidth(name, "A", "A", 38)
			f.SetColWidth(name, "B", "B", 60)
			f.SetColWidth(name, "C", "F", 35)
			f.SetPanes(name, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
		}
	}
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

package portal

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"image"
	_ "image/png"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

func tableExportRows(data *tableData) ([]tableColumn, [][]any) {
	columns := append([]tableColumn{}, data.Columns...)
	known := map[string]bool{}
	for _, column := range columns {
		known[column.Label] = true
	}
	for _, row := range data.Records {
		for _, field := range row.Details {
			if !known[field.Label] {
				kind := tableColumnType(field.Label)
				if strings.HasSuffix(field.Label, "(literal sumber)") {
					kind = "text"
				}
				columns = append(columns, tableColumn{field.Label, kind})
				known[field.Label] = true
			}
		}
	}
	columns = append(columns, tableColumn{"Tabel Sumber", "text"}, tableColumn{"ID / Baris Sumber", "text"})
	rows := make([][]any, 0, len(data.Records))
	for _, row := range data.Records {
		values := append([]any{}, row.Cells...)
		details := map[string]string{}
		for _, field := range row.Details {
			details[field.Label] = field.Value
		}
		for _, column := range columns[len(data.Columns) : len(columns)-2] {
			values = append(values, details[column.Label])
		}
		values = append(values, row.SourceTable, row.SourceID)
		rows = append(rows, values)
	}
	return columns, rows
}

func tableCSV(data *tableData) ([]byte, error) {
	columns, rows := tableExportRows(data)
	var output bytes.Buffer
	output.WriteString("\xef\xbb\xbf")
	writer := csv.NewWriter(&output)
	header := make([]string, len(columns))
	for i, column := range columns {
		header[i] = column.Label
	}
	if err := writer.Write(header); err != nil {
		return nil, err
	}
	for _, row := range rows {
		values := make([]string, len(row))
		for i, value := range row {
			values[i] = textValue(value)
			if columns[i].Type == "currency" || columns[i].Type == "number" {
				values[i] = ""
				if number, available := parseTableNumber(value); available {
					values[i] = strconv.FormatFloat(number, 'f', -1, 64)
				}
			}
			if columns[i].Type == "text" {
				trimmed := strings.TrimLeft(values[i], " \t\r\n")
				if strings.HasPrefix(trimmed, "=") || strings.HasPrefix(trimmed, "+") || strings.HasPrefix(trimmed, "-") || strings.HasPrefix(trimmed, "@") {
					values[i] = "'" + values[i]
				}
			}
		}
		if err := writer.Write(values); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	return output.Bytes(), writer.Error()
}

func (api *spartaAPI) tableExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	format := r.URL.Query().Get("format")
	if format != "csv" && format != "xlsx" {
		writeJSON(w, 400, map[string]string{"error": "Format ekspor tidak valid"})
		return
	}
	r, chartImage, err := prepareTableRequest(w, r, true)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	data, status, err := api.loadPresentedTable(r)
	if err != nil {
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	if len(chartImage) > 0 {
		if format != "xlsx" || data.Chart.Type != "map" {
			writeJSON(w, 400, map[string]string{"error": "Gambar ekspor tidak valid"})
			return
		}
		config, kind, err := image.DecodeConfig(bytes.NewReader(chartImage))
		if err != nil || kind != "png" || config.Width <= 0 || config.Height <= 0 || config.Width > 8192 || config.Height > 8192 || int64(config.Width)*int64(config.Height) > 16000000 {
			writeJSON(w, 400, map[string]string{"error": "Gambar ekspor tidak valid"})
			return
		}
	}
	var output []byte
	if format == "csv" {
		output, err = tableCSV(data)
	} else {
		var workbook *excelize.File
		workbook, err = excelTableWorkbook(data, chartImage)
		if err == nil {
			defer workbook.Close()
			var buffer *bytes.Buffer
			buffer, err = workbook.WriteToBuffer()
			if err == nil {
				output = buffer.Bytes()
			}
		}
	}
	if err != nil {
		writeJSON(w, 503, map[string]string{"error": "Ekspor belum berhasil. Coba ulangi atau persempit filter."})
		return
	}
	contentType := "text/csv; charset=utf-8"
	if format == "xlsx" {
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}
	w.Header().Set("Content-Type", contentType)
	if scope := r.URL.Query().Get("exportScope"); scope != "" {
		w.Header().Set("X-Export-Scope", scope)
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, tableExportFilename(data, format, time.Now())))
	w.Header().Set("X-Export-Rows", strconv.Itoa(data.Total))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(output)
}

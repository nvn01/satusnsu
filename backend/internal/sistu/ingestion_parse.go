package sistu

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"os/exec"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type IngestionConfig struct {
	VersionID   string `json:"versionId"`
	Kind        string `json:"kind"`
	Sheet       string `json:"sheet"`
	HeaderRow   int    `json:"headerRow"`
	EndRow      int    `json:"endRow"`
	Room        string `json:"room"`
	Parameter   string `json:"parameter"`
	Unit        string `json:"unit"`
	Year        int    `json:"year"`
	Month       int    `json:"month"`
	ValueColumn string `json:"valueColumn"`
}
type InventoryCandidate struct {
	Row              int               `json:"row"`
	Cell             string            `json:"cell"`
	Status           string            `json:"status"`
	Issue            string            `json:"issue,omitempty"`
	Name             string            `json:"name"`
	Serial           string            `json:"serial"`
	Manufacturer     string            `json:"manufacturer"`
	Model            string            `json:"model"`
	AssetCode        string            `json:"assetCode"`
	Range            string            `json:"range"`
	Unit             string            `json:"unit"`
	Location         string            `json:"location"`
	DueAt            string            `json:"dueAt"`
	DueYear          int               `json:"dueYear"`
	DueText          string            `json:"dueText"`
	ExistingID       string            `json:"existingId,omitempty"`
	ExistingRevision int               `json:"existingRevision,omitempty"`
	Before           map[string]string `json:"before,omitempty"`
}
type IngestionPreview struct {
	ID           string               `json:"id"`
	Kind         string               `json:"kind"`
	VersionID    string               `json:"versionId"`
	LaboratoryID string               `json:"laboratoryId"`
	DocumentID   string               `json:"documentId"`
	Source       string               `json:"source"`
	Config       IngestionConfig      `json:"config"`
	Status       string               `json:"status"`
	Items        []InventoryCandidate `json:"items"`
	Environment  *EnvironmentInput    `json:"environment,omitempty"`
	Text         string               `json:"text,omitempty"`
	Warnings     []string             `json:"warnings"`
	CreatedAt    string               `json:"createdAt"`
	Result       any                  `json:"result,omitempty"`
}

func safeSourcePath(name string) (string, error) {
	if name == "" || len(name) > 1500 || strings.ContainsAny(name, "\\:\x00\r\n") || strings.HasPrefix(name, "/") {
		return "", fail(400, "Nama berkas arsip tidak aman")
	}
	clean := path.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || clean != name {
		return "", fail(400, "Jalur berkas arsip tidak aman")
	}
	return clean, nil
}

func manualSourceFiles(name string, data []byte) ([]driveFile, error) {
	return manualSourceFilesMode(name, data, "")
}

func manualSourceFilesMode(name string, data []byte, archiveMode string) ([]driveFile, error) {
	if len(data) == 0 || len(data) > sourceFileLimit {
		return nil, fail(413, "Impor berkas berukuran 1–16 MB")
	}
	if archiveMode != "" && archiveMode != "FILES" && archiveMode != "ORIGINAL" {
		return nil, fail(400, "Pilihan pembacaan arsip tidak valid")
	}
	if strings.ToLower(path.Ext(name)) != ".zip" || archiveMode == "ORIGINAL" {
		if _, err := safeSourcePath(name); err != nil {
			return nil, err
		}
		media, err := sourceFileType(path.Base(name), data)
		if err != nil {
			return nil, err
		}
		return []driveFile{{ID: "manual:" + checksum([]byte(name)), Name: path.Base(name), Path: name, MimeType: media, Version: checksum(data), Status: "AVAILABLE", Size: sourceSize(len(data)), Content: data}}, nil
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fail(400, "ZIP tidak dapat dibaca")
	}
	out := []driveFile{}
	seen := map[string]bool{}
	total := uint64(0)
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name, err := safeSourcePath(f.Name)
		if err != nil {
			return nil, err
		}
		if seen[name] {
			return nil, fail(400, "ZIP memuat jalur berkas berulang")
		}
		seen[name] = true
		if f.Flags&1 != 0 || f.UncompressedSize64 > sourceFileLimit || f.UncompressedSize64 > f.CompressedSize64*200+1024*1024 {
			return nil, fail(413, "ZIP terenkripsi atau isi berkas melebihi batas")
		}
		total += f.UncompressedSize64
		if total > 32*1024*1024 || len(out) >= sourceArchiveEntries {
			return nil, fail(413, "ZIP dibatasi 100 berkas dan total isi 32 MB")
		}
		reader, e := f.Open()
		if e != nil {
			return nil, fail(400, "Anggota ZIP tidak dapat dibaca")
		}
		content, e := io.ReadAll(io.LimitReader(reader, sourceFileLimit+1))
		_ = reader.Close()
		if e != nil || len(content) > sourceFileLimit {
			return nil, fail(400, "Anggota ZIP tidak lengkap")
		}
		media, e := sourceFileType(path.Base(name), content)
		if e != nil {
			return nil, fail(400, "Anggota ZIP belum didukung: "+truncateSourceText(name, 100))
		}
		out = append(out, driveFile{ID: "manual:" + checksum([]byte(name)), Name: path.Base(name), Path: name, MimeType: media, Version: checksum(content), Status: "AVAILABLE", Size: sourceSize(len(content)), Content: content})
	}
	if len(out) == 0 {
		return nil, fail(400, "ZIP belum berisi berkas yang didukung")
	}
	return out, nil
}

func normalizedSourceHeader(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

var inventoryHeaderAliases = map[string][]string{
	"name":         {"namaalat", "namaalatstandar", "alatstandarutama", "alatstandar", "standard", "standar", "peralatan", "namaalatalatstandar"},
	"serial":       {"nomorseri", "noseri", "serial", "serialnumber", "sn"},
	"manufacturer": {"merek", "merk", "pabrikan", "manufacturer"},
	"model":        {"model", "tipe", "type"}, "assetCode": {"kodealat", "kodeinventaris", "kode"}, "range": {"rentang", "spesifikasi", "calibrationspecification"}, "unit": {"satuan", "unit"}, "location": {"lokasi", "ruangan", "ruang"}, "due": {"jadwalrekalibrasi", "kalibrasiberikutnya", "jatuhtempo", "rencanakalibrasi", "nextcalibration", "jadwalulang"},
}

func inventoryColumns(row []string) map[string]int {
	columns := map[string]int{}
	for i, s := range row {
		n := normalizedSourceHeader(s)
		for key, aliases := range inventoryHeaderAliases {
			for _, alias := range aliases {
				if n == alias {
					if _, exists := columns[key]; !exists {
						columns[key] = i
					}
				}
			}
		}
	}
	return columns
}
func sourceDue(value string) (string, int) {
	value = strings.TrimSpace(value)
	if year, err := strconv.Atoi(value); err == nil && year >= 1900 && year <= 2200 {
		return "", year
	}
	for _, layout := range []string{"2006-01-02", "02/01/2006", "2/1/2006"} {
		if t, e := time.Parse(layout, value); e == nil && t.Year() >= 1900 && t.Year() <= 2200 {
			return t.Format("2006-01-02"), 0
		}
	}
	return "", 0
}
func inventoryCandidates(sheet string, rows [][]string, headerRow int) ([]InventoryCandidate, error) {
	if len(rows) > 20001 {
		return nil, fail(413, "Sheet inventaris dibatasi 20.000 baris")
	}
	if headerRow == 0 {
		for i := 0; i < len(rows) && i < 30; i++ {
			c := inventoryColumns(rows[i])
			_, name := c["name"]
			_, serial := c["serial"]
			if name && serial {
				headerRow = i + 1
				break
			}
		}
	}
	if headerRow < 1 || headerRow > len(rows) {
		return nil, fail(400, "Pilih baris header inventaris yang memiliki Nama Alat dan Nomor Seri")
	}
	columns := inventoryColumns(rows[headerRow-1])
	if _, ok := columns["name"]; !ok {
		return nil, fail(400, "Kolom Nama Alat belum dikenali")
	}
	if _, ok := columns["serial"]; !ok {
		return nil, fail(400, "Kolom Nomor Seri belum dikenali; identitas tidak diterka dari nama alat")
	}
	out := []InventoryCandidate{}
	for i := headerRow; i < len(rows); i++ {
		row := rows[i]
		get := func(key string) string {
			c, ok := columns[key]
			if !ok || c >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[c])
		}
		name, serial := get("name"), get("serial")
		if name == "" && serial == "" {
			continue
		}
		if name == rows[headerRow-1][columns["name"]] {
			continue
		}
		column, _ := excelize.ColumnNumberToName(columns["name"] + 1)
		v := InventoryCandidate{Row: i + 1, Cell: sheet + "!" + column + strconv.Itoa(i+1), Status: "NEW", Name: name, Serial: serial, Manufacturer: get("manufacturer"), Model: get("model"), AssetCode: get("assetCode"), Range: get("range"), Unit: get("unit"), Location: get("location"), DueText: get("due")}
		v.DueAt, v.DueYear = sourceDue(v.DueText)
		if !text(v.Name, 240, true) || !text(v.Serial, 240, true) || v.Serial == "-" || strings.EqualFold(v.Serial, "n/a") {
			v.Status = "INVALID"
			v.Issue = "Nama dan nomor seri yang dapat diidentifikasi diperlukan"
		}
		for _, value := range []string{v.Manufacturer, v.Model, v.Range, v.Unit, v.Location} {
			if !text(value, 240, false) {
				v.Status = "INVALID"
				v.Issue = "Identitas atau spesifikasi terlalu panjang"
			}
		}
		if !text(v.AssetCode, 64, false) || !text(v.DueText, 2000, false) {
			v.Status = "INVALID"
			v.Issue = "Kode atau jadwal sumber terlalu panjang"
		}
		out = append(out, v)
		if len(out) > 2000 {
			return nil, fail(413, "Preview inventaris dibatasi 2.000 alat per impor")
		}
	}
	if len(out) == 0 {
		return nil, fail(400, "Belum ada baris alat pada sheet yang dipilih")
	}
	return out, nil
}

func workbookRows(data []byte, requested string) (string, [][]string, error) {
	if encryptedOfficeSource("source.xlsx", data) {
		return "", nil, fail(400, "Workbook terenkripsi disimpan sebagai arsip asli untuk diunduh. Impor isi memerlukan salinan sumber yang dapat dibaca.")
	}
	f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{UnzipSizeLimit: 64 * 1024 * 1024, UnzipXMLSizeLimit: 8 * 1024 * 1024})
	if err != nil {
		return "", nil, fail(400, "Workbook tidak dapat dibaca atau terenkripsi")
	}
	defer f.Close()
	if requested == "" {
		sheets := f.GetSheetList()
		if len(sheets) != 1 {
			return "", nil, fail(400, "Workbook memiliki beberapa sheet. Cantumkan nama sheet sumber yang dipakai.")
		}
		requested = sheets[0]
	}
	idx, err := f.GetSheetIndex(requested)
	if err != nil || idx < 0 {
		return "", nil, fail(400, "Sheet sumber tidak ditemukan")
	}
	iterator, err := f.Rows(requested)
	if err != nil {
		return "", nil, fail(400, "Sheet sumber tidak dapat dibaca")
	}
	defer iterator.Close()
	rows := [][]string{}
	for iterator.Next() {
		if len(rows) >= 20001 {
			return "", nil, fail(413, "Sheet melebihi 20.000 baris")
		}
		row, e := iterator.Columns()
		if e != nil {
			return "", nil, fail(400, "Sel workbook tidak dapat dibaca")
		}
		if len(row) > 200 {
			return "", nil, fail(413, "Sheet melebihi 200 kolom; pilih tabel sumber yang lebih ringkas")
		}
		rows = append(rows, row)
	}
	if err = iterator.Error(); err != nil {
		return "", nil, fail(400, "Pembacaan sheet belum lengkap")
	}
	return requested, rows, nil
}

func parseSourceNumber(s string) (*float64, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return nil, nil
	}
	s = strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), "\u00a0", "")
	if strings.Contains(s, ",") && strings.Contains(s, ".") {
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			s = strings.ReplaceAll(s, ".", "")
			s = strings.ReplaceAll(s, ",", ".")
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	} else {
		s = strings.ReplaceAll(s, ",", ".")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e12 {
		return nil, fail(400, "Nilai pengamatan bukan angka yang valid")
	}
	return &v, nil
}
func environmentCandidate(c IngestionConfig, sheet string, rows [][]string, lab, doc, source string) (*EnvironmentInput, error) {
	if c.HeaderRow < 1 || c.HeaderRow > len(rows) {
		return nil, fail(400, "Pilih baris header pengamatan")
	}
	if c.Room == "" || c.Year == 0 {
		return nil, fail(400, "Cantumkan ruang dan tahun pengamatan dari sumber")
	}
	column, err := excelize.ColumnNameToNumber(strings.ToUpper(strings.TrimSpace(c.ValueColumn)))
	if err != nil || column < 1 || column > 200 {
		return nil, fail(400, "Pilih kolom nilai pengamatan, misalnya D")
	}
	var points []Observation
	for i := c.HeaderRow; i < len(rows); i++ {
		row := rows[i]
		if len(row) < column {
			continue
		}
		hasSource := false
		for _, cell := range row {
			if strings.TrimSpace(cell) != "" {
				hasSource = true
				break
			}
		}
		if !hasSource {
			continue
		}
		value, e := parseSourceNumber(row[column-1])
		if e != nil {
			return nil, fail(400, fmt.Sprintf("Nilai %s!%s%d tidak valid; periksa template sebelum mengimpor", sheet, c.ValueColumn, i+1))
		}
		label := "Pengamatan " + strconv.Itoa(i-c.HeaderRow+1)
		if len(row) > 0 && strings.TrimSpace(row[0]) != "" {
			label = truncateSourceText(row[0], 240)
		}
		points = append(points, Observation{Sequence: len(points) + 1, Label: label, Value: value, Cell: sheet + "!" + strings.ToUpper(c.ValueColumn) + strconv.Itoa(i+1)})
	}
	v := &EnvironmentInput{Common: Common{LaboratoryID: lab, RequestID: "00000000-0000-0000-0000-000000000001"}, Room: c.Room, Parameter: c.Parameter, Unit: c.Unit, Year: c.Year, Month: c.Month, TimePrecision: "ORDER", Source: source, DocumentID: doc, State: "DRAFT", Points: points, Notes: "Hasil impor yang direview; urutan pengamatan dipertahankan tanpa mengarang timestamp."}
	if err = v.validate(); err != nil {
		return nil, err
	}
	return v, nil
}

func extractDOCXText(data []byte) (string, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fail(400, "Dokumen Word tidak dapat dibaca")
	}
	for _, f := range z.File {
		if f.Name != "word/document.xml" {
			continue
		}
		if f.UncompressedSize64 > 2*1024*1024 {
			return "", fail(413, "Teks dokumen terlalu besar untuk preview")
		}
		r, err := f.Open()
		if err != nil {
			return "", err
		}
		defer r.Close()
		decoder := xml.NewDecoder(io.LimitReader(r, 2*1024*1024))
		var text strings.Builder
		inside := false
		for {
			token, e := decoder.Token()
			if e == io.EOF {
				break
			}
			if e != nil {
				return "", fail(400, "Teks Word belum dapat dibaca")
			}
			switch t := token.(type) {
			case xml.StartElement:
				if t.Name.Local == "t" {
					inside = true
				}
			case xml.EndElement:
				if t.Name.Local == "t" {
					inside = false
				}
				if t.Name.Local == "p" {
					text.WriteByte('\n')
				}
			case xml.CharData:
				if inside {
					text.Write(t)
				}
			}
			if text.Len() > 512*1024 {
				return "", fail(413, "Preview teks melebihi batas")
			}
		}
		return strings.TrimSpace(text.String()), nil
	}
	return "", fail(400, "Isi dokumen Word tidak ditemukan")
}

func extractSourceText(ctx context.Context, name string, data []byte) (string, []string, error) {
	if encryptedOfficeSource(name, data) {
		return "", []string{"Workbook terenkripsi disimpan sebagai arsip asli untuk diunduh; isi dan metadata otomatis belum dapat dibaca."}, nil
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".docx":
		v, err := extractDOCXText(data)
		return v, []string{"Teks hasil ekstraksi merupakan kandidat metadata; pengesahan tetap mengikuti bukti asli."}, err
	case ".pdf":
		binary, err := exec.LookPath("pdftotext")
		if err != nil {
			return "", []string{"Ekstraktor PDF lokal belum tersedia. Berkas tetap dapat diunduh; OCR dan metadata belum dihasilkan."}, nil
		}
		ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, binary, "-layout", "-f", "1", "-l", "50", "-", "-")
		command.Stdin = bytes.NewReader(data)
		var out cappedSourceBuffer
		command.Stdout = &out
		command.Stderr = io.Discard
		if command.Run() != nil {
			return "", []string{"PDF tidak menghasilkan teks yang dapat dibaca; mungkin scan atau terenkripsi. OCR belum dijalankan."}, nil
		}
		text := strings.TrimSpace(out.String())
		if text == "" {
			return "", []string{"PDF tidak memiliki teks yang dapat diekstrak pada 50 halaman pertama. Berkas tetap menjadi bukti; PDF scan memerlukan OCR terpisah dan review."}, nil
		}
		return text, []string{"Ekstraksi dibatasi 50 halaman. PDF scan memerlukan OCR terpisah dan review."}, nil
	default:
		return "", []string{"Format disimpan sebagai bukti; parser isi otomatis untuk format ini belum tersedia."}, nil
	}
}

type cappedSourceBuffer struct{ bytes.Buffer }

func (b *cappedSourceBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 512*1024 {
		return 0, fmt.Errorf("text preview limit exceeded")
	}
	return b.Buffer.Write(p)
}

var sourceColumnPattern = regexp.MustCompile(`^[A-Za-z]{1,3}$`)

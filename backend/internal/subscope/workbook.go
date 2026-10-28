package subscope

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

func Workbook(s Summary) ([]byte, error) {
	return WorkbookPresentation(s, "combined")
}

func WorkbookPresentation(s Summary, presentation string) ([]byte, error) {
	if presentation == "" {
		presentation = "combined"
	}
	if presentation != "combined" && presentation != "management" && presentation != "services" {
		return nil, fmt.Errorf("Penyajian sublingkup tidak valid")
	}
	w := excelize.NewFile()
	defer w.Close()
	if err := writeWorkbookPresentation(w, s, presentation); err != nil {
		return nil, err
	}
	if idx, err := w.GetSheetIndex("Sheet1"); err == nil && idx >= 0 && len(w.GetSheetList()) > 1 {
		if err = w.DeleteSheet("Sheet1"); err != nil {
			return nil, err
		}
	}
	buf, err := w.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// AppendWorkbook preserves all existing report sheets, values and formatting.
// New sheets use the exact same Summary as the API, not a second calculation.
func AppendWorkbook(data []byte, s Summary) ([]byte, error) {
	w, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer w.Close()
	if err = writeWorkbook(w, s); err != nil {
		return nil, err
	}
	buf, err := w.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func newSheet(w *excelize.File, requested string) (string, error) {
	name := requested
	for n := 2; ; n++ {
		idx, err := w.GetSheetIndex(name)
		if err != nil {
			return "", err
		}
		if idx < 0 {
			_, err = w.NewSheet(name)
			return name, err
		}
		name = fmt.Sprintf("%s %d", requested, n)
		if len(name) > 31 {
			name = fmt.Sprintf("Sublingkup %d", n)
		}
	}
}

func writeWorkbook(w *excelize.File, s Summary) error {
	return writeWorkbookPresentation(w, s, "combined")
}

func writeWorkbookPresentation(w *excelize.File, s Summary, presentation string) error {
	header, err := w.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF", Family: "Calibri", Size: 11}, Fill: excelize.Fill{Type: "pattern", Color: []string{"2E6B50"}, Pattern: 1}, Alignment: &excelize.Alignment{WrapText: true, Vertical: "center"}, Border: []excelize.Border{{Type: "bottom", Color: "BBBBBB", Style: 1}}})
	if err != nil {
		return err
	}
	body, err := w.NewStyle(&excelize.Style{Font: &excelize.Font{Family: "Calibri", Size: 11}, Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"}, Border: []excelize.Border{{Type: "bottom", Color: "DDDDDD", Style: 1}}})
	if err != nil {
		return err
	}
	write := func(name string, headers []any, data [][]any) error {
		sheet, err := newSheet(w, name)
		if err != nil {
			return err
		}
		if err = w.SetSheetRow(sheet, "A1", &[]any{name}); err != nil {
			return err
		}
		period := fmt.Sprintf("Tahun sumber: %v · Sublingkup: %s · Detail: %s · Pemetaan: %s", s.SelectedYears, s.Selected.Subscope, s.Selected.Measurement, s.MappingVersion)
		if err = w.SetSheetRow(sheet, "A2", &[]any{period}); err != nil {
			return err
		}
		if err = w.SetSheetRow(sheet, "A3", &headers); err != nil {
			return err
		}
		end, _ := excelize.ColumnNumberToName(len(headers))
		if err = w.SetCellStyle(sheet, "A3", end+"3", header); err != nil {
			return err
		}
		if err = w.SetRowHeight(sheet, 3, 44); err != nil {
			return err
		}
		for i, row := range data {
			if err = w.SetSheetRow(sheet, fmt.Sprintf("A%d", i+4), &row); err != nil {
				return err
			}
		}
		if len(data) > 0 {
			if err = w.SetCellStyle(sheet, "A4", fmt.Sprintf("%s%d", end, len(data)+3), body); err != nil {
				return err
			}
		}
		if err = w.SetColWidth(sheet, "A", end, 18); err != nil {
			return err
		}
		if err = w.SetColWidth(sheet, "A", "B", 28); err != nil {
			return err
		}
		return w.SetSheetDimension(sheet, fmt.Sprintf("A1:%s%d", end, len(data)+3))
	}
	headers := []any{"Laboratorium", "Sublingkup", "Kode", "Klaim lingkup", "Klaim draf", "Usulan", "Keputusan pada bukti", "Metode", "Instruksi induk", "Baru rujukan", "Penjaminan hasil", "Lulus dilaporkan", "Tidak lulus dilaporkan", "Klaim dengan acuan metode", "Alat terpetakan", "Kondisi alat kosong", "Personel terpetakan", "Dokumen terpetakan", "Seri lingkungan terpetakan", "CMC terpetakan", "Tindakan mutu", "Insitu", "Permohonan masuk", "Sertifikat terbit", "Tagihan bertanggal bayar (indikatif Rp)", "Pasangan tanggal sertifikat valid", "Median selang kalender (hari)", "P90 selang kalender (hari)"}
	project := func(values []any) []any {
		switch presentation {
		case "management":
			return values[:22]
		case "services":
			return append(append([]any{}, values[:3]...), values[22:]...)
		default:
			return values
		}
	}
	headers = project(headers)
	data := [][]any{}
	for _, r := range s.Rows {
		c, p, v := r.Capabilities, r.Support, r.Services
		var median, p90 any
		if v.MedianDays != nil {
			median = *v.MedianDays
		}
		if v.P90Days != nil {
			p90 = *v.P90Days
		}
		data = append(data, project([]any{r.LaboratoryName, r.Name, r.Code, c.Scopes, c.ScopeDrafts, c.ScopeProposals, c.ScopeDecisions, c.Methods, c.MethodPrimary, c.MethodReference, c.Assurance, c.AssurancePass, c.AssuranceFail, c.WithReferenceMethod, p.Assets, p.AssetsUnknownCondition, p.Personnel, p.Documents, p.EnvironmentSeries, p.CMC, p.Quality, p.Insitu, v.Requests, v.Certificates, v.PaidBillingIndicative, v.DatedCertificates, median, p90}))
	}
	if err = write("Ringkasan Sublingkup", headers, data); err != nil {
		return err
	}
	coverage := [][]any{}
	for _, c := range s.Coverage {
		serviceKind := c.Kind == "REQUEST" || c.Kind == "CERTIFICATE" || c.Kind == "CATALOG"
		if presentation == "management" && serviceKind || presentation == "services" && !serviceKind {
			continue
		}
		coverage = append(coverage, []any{c.Kind, c.Total, c.Mapped, c.Unmapped, c.Ambiguous, c.Excluded, c.MultiScope})
	}
	if err = write("Cakupan Data", []any{"Jenis rekaman", "Identitas unik", "Terpetakan", "Belum terpetakan", "Ambigu", "Di luar cakupan", "Mendukung lebih dari satu sublingkup"}, coverage); err != nil {
		return err
	}
	definitions := [][]any{{"Versi pemetaan", s.MappingVersion}, {"Tahun pilihan", fmt.Sprint(s.SelectedYears)}, {"Basis layanan", s.Periods.ServiceBasis}, {"Basis rekaman", s.Periods.RecordBasis}, {"Selang kalender sertifikat", s.Periods.TATBasis}, {"Tanggal daftar terakhir pada cakupan", s.Periods.RequestThrough}, {"Tanggal pengesahan terakhir pada cakupan", s.Periods.CertificateThrough}, {"Cutoff sumber", s.Periods.SourceCutoff}, {"Waktu pengambilan rekap", s.Periods.ObservedAt}, {"Kondisi kosong", "Kosong adalah tidak diketahui; tidak otomatis nol atau tidak memenuhi."}, {"Subtotal bersama", "Satu identitas dapat mendukung beberapa sublingkup; total cakupan unik tidak diperoleh dengan menjumlahkan subtotal."}, {"Tahun tanpa filter", "Daftar tahun kosong berarti seluruh tahun sumber."}}
	if s.Periods.SourceCutoff == "" {
		definitions[7][1] = "Belum diketahui; waktu pengambilan rekap bukan cutoff sumber."
	}
	if presentation != "combined" {
		selected := [][]any{}
		for _, definition := range definitions {
			label := fmt.Sprint(definition[0])
			serviceLabel := label == "Basis layanan" || label == "Selang kalender sertifikat" || label == "Tanggal daftar terakhir pada cakupan" || label == "Tanggal pengesahan terakhir pada cakupan"
			if presentation == "management" && serviceLabel || presentation == "services" && label == "Basis rekaman" {
				continue
			}
			selected = append(selected, definition)
		}
		definitions = append(selected, []any{"Penyajian", presentation})
	}
	for i, note := range s.Notes {
		if presentation == "management" {
			lower := strings.ToLower(note)
			if strings.Contains(lower, "permohonan") || strings.Contains(lower, "tagihan") || strings.Contains(lower, "tanggal pengesahan") || strings.Contains(lower, "selang kalender") {
				continue
			}
		}
		definitions = append(definitions, []any{fmt.Sprintf("Catatan %d", i+1), strings.TrimSpace(note)})
	}
	return write("Definisi", []any{"Istilah", "Definisi / cakupan"}, definitions)
}

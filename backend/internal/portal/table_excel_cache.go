package portal

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

type tableFormulaCache struct {
	Value   string
	Numeric bool
}

var tableCellTypeAttribute = regexp.MustCompile(`\s+t="[^"]*"`)

// Excelize writes formulas as string results and leaves native chart caches
// empty. Store typed formula results and chart points so Excel/WPS can display
// the export immediately, including in Protected View, without recalculation.
// Formula references remain intact and automatic calculation stays enabled.
func cacheTableWorkbook(workbook *excelize.File, formulas map[string]map[string]tableFormulaCache, chart tableChart) (*excelize.File, error) {
	defer workbook.Close()
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	archive, err := zip.NewReader(bytes.NewReader(buffer.Bytes()), int64(buffer.Len()))
	if err != nil {
		return nil, err
	}
	var output bytes.Buffer
	writer := zip.NewWriter(&output)
	for _, entry := range archive.File {
		reader, err := entry.Open()
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			return nil, err
		}
		if cells, ok := formulas[entry.Name]; ok {
			content, err = cacheTableFormulaXML(content, cells)
		}
		if entry.Name == "xl/charts/chart1.xml" {
			content, err = cacheTableChartXML(content, chart)
			if err == nil {
				content, err = formatTableAttentionColors(content, chart)
			}
			if err == nil && (chart.Type == "doughnut" || chart.Type == "pie") {
				content, err = formatTableDoughnutLabels(content, chart)
			}
		}
		if err != nil {
			return nil, err
		}
		header := entry.FileHeader
		part, err := writer.CreateHeader(&header)
		if err != nil {
			return nil, err
		}
		if _, err = part.Write(content); err != nil {
			return nil, err
		}
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	return excelize.OpenReader(bytes.NewReader(output.Bytes()))
}

// Replace only the requested XML elements; preserve other namespace prefixes,
// relationships and drawing markup byte-for-byte.
func rewriteTableXML(content []byte, replace func(xml.StartElement, *xml.Decoder, int64) ([]byte, error)) ([]byte, error) {
	decoder := xml.NewDecoder(bytes.NewReader(content))
	var output bytes.Buffer
	var cursor int64
	for {
		startOffset := decoder.InputOffset()
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		replacement, err := replace(start, decoder, startOffset)
		if err != nil {
			return nil, err
		}
		if replacement != nil {
			output.Write(content[cursor:startOffset])
			output.Write(replacement)
			cursor = decoder.InputOffset()
		}
	}
	output.Write(content[cursor:])
	return output.Bytes(), nil
}

func cacheTableFormulaXML(content []byte, cells map[string]tableFormulaCache) ([]byte, error) {
	found := 0
	output, err := rewriteTableXML(content, func(start xml.StartElement, decoder *xml.Decoder, offset int64) ([]byte, error) {
		if start.Name.Local != "c" {
			return nil, nil
		}
		var address string
		for _, attr := range start.Attr {
			if attr.Name.Local == "r" {
				address = attr.Value
			}
		}
		cached, ok := cells[address]
		if !ok {
			return nil, nil
		}
		var cell struct {
			Formula string `xml:"f"`
		}
		if err := decoder.DecodeElement(&cell, &start); err != nil {
			return nil, err
		}
		if cell.Formula == "" {
			return nil, fmt.Errorf("missing export formula at %s", address)
		}
		original := content[offset:decoder.InputOffset()]
		tag := tableCellTypeAttribute.ReplaceAll(original[:bytes.IndexByte(original, '>')], nil)
		kind := "str"
		if cached.Numeric {
			kind = "n"
			if _, err := strconv.ParseFloat(cached.Value, 64); err != nil {
				return nil, err
			}
		}
		var replacement bytes.Buffer
		replacement.Write(tag)
		fmt.Fprintf(&replacement, ` t="%s"><f>`, kind)
		_ = xml.EscapeText(&replacement, []byte(cell.Formula))
		replacement.WriteString("</f><v>")
		_ = xml.EscapeText(&replacement, []byte(cached.Value))
		replacement.WriteString("</v></c>")
		found++
		return replacement.Bytes(), nil
	})
	if err == nil && found != len(cells) {
		err = fmt.Errorf("export formula cache count: %d, expected %d", found, len(cells))
	}
	return output, err
}

func cacheTableChartXML(content []byte, chart tableChart) ([]byte, error) {
	categoryFormula := fmt.Sprintf("'Diagram'!$A$2:$A$%d", len(chart.Points)+1)
	numericValues := map[string][]float64{}
	numericMissing := map[string][]bool{}
	seriesNames := map[string]string{}
	if len(chart.Series) == 0 {
		values := make([]float64, len(chart.Points))
		for index, point := range chart.Points {
			values[index] = point.Value
		}
		numericValues[fmt.Sprintf("'Diagram'!$B$2:$B$%d", len(chart.Points)+1)] = values
		missing := make([]bool, len(chart.Points))
		for i, p := range chart.Points {
			missing[i] = p.Missing
		}
		numericMissing[fmt.Sprintf("'Diagram'!$B$2:$B$%d", len(chart.Points)+1)] = missing
	} else {
		for index, series := range chart.Series {
			letter, err := excelize.ColumnNumberToName(index + 2)
			if err != nil {
				return nil, err
			}
			numericValues[fmt.Sprintf("'Diagram'!$%s$2:$%s$%d", letter, letter, len(chart.Points)+1)] = series.Values
			numericMissing[fmt.Sprintf("'Diagram'!$%s$2:$%s$%d", letter, letter, len(chart.Points)+1)] = series.Missing
			seriesNames[fmt.Sprintf("'Diagram'!$%s$1", letter)] = series.Label
		}
	}
	valuesFound, categoriesFound, namesFound := 0, 0, 0
	output, err := rewriteTableXML(content, func(start xml.StartElement, decoder *xml.Decoder, offset int64) ([]byte, error) {
		if start.Name.Local != "numRef" && start.Name.Local != "strRef" {
			return nil, nil
		}
		var reference struct {
			Formula string `xml:"f"`
		}
		if err := decoder.DecodeElement(&reference, &start); err != nil {
			return nil, err
		}
		var replacement bytes.Buffer
		if start.Name.Local == "numRef" {
			values, known := numericValues[reference.Formula]
			if !known {
				return nil, fmt.Errorf("unexpected export chart value reference: %s", reference.Formula)
			}
			valuesFound++
			replacement.WriteString("<numRef><f>")
			_ = xml.EscapeText(&replacement, []byte(reference.Formula))
			fmt.Fprintf(&replacement, `</f><numCache><formatCode>General</formatCode><ptCount val="%d"/>`, len(values))
			for index, value := range values {
				if missing := numericMissing[reference.Formula]; len(missing) > index && missing[index] {
					continue
				}
				fmt.Fprintf(&replacement, `<pt idx="%d"><v>%s</v></pt>`, index, strconv.FormatFloat(value, 'f', -1, 64))
			}
			replacement.WriteString("</numCache></numRef>")
			return replacement.Bytes(), nil
		}
		name, isName := seriesNames[reference.Formula]
		if reference.Formula != categoryFormula && !isName {
			return nil, nil
		}
		labels := []string{}
		if isName {
			namesFound++
			labels = []string{name}
		} else {
			categoriesFound++
			for _, point := range chart.Points {
				labels = append(labels, point.Label)
			}
		}
		replacement.WriteString("<strRef><f>")
		_ = xml.EscapeText(&replacement, []byte(reference.Formula))
		fmt.Fprintf(&replacement, `</f><strCache><ptCount val="%d"/>`, len(labels))
		for index, label := range labels {
			fmt.Fprintf(&replacement, `<pt idx="%d"><v>`, index)
			_ = xml.EscapeText(&replacement, []byte(label))
			replacement.WriteString("</v></pt>")
		}
		replacement.WriteString("</strCache></strRef>")
		return replacement.Bytes(), nil
	})
	if err == nil && (valuesFound != len(numericValues) || categoriesFound != len(numericValues) || namesFound != len(seriesNames)) {
		err = fmt.Errorf("missing native export chart references")
	}
	return output, err
}

// Excelize exposes series labels, but no per-slice labels for doughnuts. Use
// standard DrawingML overrides: only roomy slices show a centered percentage.
// Every category and its full value remains in the adjacent formula table.
func formatTableDoughnutLabels(content []byte, chart tableChart) ([]byte, error) {
	var total float64
	for _, point := range chart.Points {
		total += point.Value
	}
	return rewriteTableXML(content, func(start xml.StartElement, decoder *xml.Decoder, offset int64) ([]byte, error) {
		if start.Name.Local != "dLbls" {
			return nil, nil
		}
		if err := decoder.Skip(); err != nil {
			return nil, err
		}
		original := content[offset:decoder.InputOffset()]
		opening := bytes.IndexByte(original, '>') + 1
		if opening == 0 {
			return nil, fmt.Errorf("invalid native chart label markup")
		}
		var replacement bytes.Buffer
		replacement.Write(original[:opening])
		for index, point := range chart.Points {
			fmt.Fprintf(&replacement, `<dLbl><idx val="%d"/>`, index)
			if total <= 0 || point.Value/total < .065 {
				replacement.WriteString(`<delete val="true"/>`)
			} else {
				color := point.Color
				if color == "" {
					color = tableDonutColors[index%len(tableDonutColors)]
				}
				textColor := "173D52"
				if strings.EqualFold(color, "056992") || strings.EqualFold(color, "4F86A6") || strings.EqualFold(color, chartDanger) || strings.EqualFold(color, chartCancelled) || strings.EqualFold(color, chartWarning) || strings.EqualFold(color, "547D70") || strings.EqualFold(color, "7273A5") {
					textColor = "FFFFFF"
				}
				fmt.Fprintf(&replacement, `<txPr xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:bodyPr/><a:lstStyle/><a:p><a:pPr><a:defRPr sz="1100" b="1"><a:solidFill><a:srgbClr val="%s"/></a:solidFill><a:latin typeface="Calibri"/></a:defRPr></a:pPr><a:endParaRPr/></a:p></txPr><dLblPos val="ctr"/>`, textColor)
			}
			replacement.WriteString("</dLbl>")
		}
		replacement.Write(original[opening:])
		return replacement.Bytes(), nil
	})
}

// Excelize's DataPoint option only formats pie/doughnut slices. Native bar
// attention cues use standard DrawingML per-point overrides instead.
func formatTableAttentionColors(content []byte, chart tableChart) ([]byte, error) {
	if len(chart.Series) != 0 || chart.Type != "bar" && chart.Type != "column" {
		return content, nil
	}
	attention := false
	for _, point := range chart.Points {
		attention = attention || point.Attention != ""
	}
	if !attention {
		return content, nil
	}
	return rewriteTableXML(content, func(start xml.StartElement, decoder *xml.Decoder, offset int64) ([]byte, error) {
		if start.Name.Local != "ser" {
			return nil, nil
		}
		if err := decoder.Skip(); err != nil {
			return nil, err
		}
		original := content[offset:decoder.InputOffset()]
		position := bytes.Index(original, []byte("<dLbls"))
		if position < 0 {
			position = bytes.Index(original, []byte("<cat"))
		}
		if position < 0 {
			return nil, fmt.Errorf("missing native bar point-format anchor")
		}
		var replacement bytes.Buffer
		replacement.Write(original[:position])
		for index, point := range chart.Points {
			if point.Color != "" {
				fmt.Fprintf(&replacement, `<dPt><idx val="%d"/><spPr><a:solidFill><a:srgbClr val="%s"/></a:solidFill></spPr></dPt>`, index, point.Color)
			}
		}
		replacement.Write(original[position:])
		return replacement.Bytes(), nil
	})
}

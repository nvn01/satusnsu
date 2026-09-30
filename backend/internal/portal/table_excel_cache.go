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
	valuesFound, categoriesFound := false, false
	output, err := rewriteTableXML(content, func(start xml.StartElement, decoder *xml.Decoder, offset int64) ([]byte, error) {
		if start.Name.Local != "numCache" && start.Name.Local != "strRef" {
			return nil, nil
		}
		var reference struct {
			Formula string `xml:"f"`
		}
		if err := decoder.DecodeElement(&reference, &start); err != nil {
			return nil, err
		}
		var replacement bytes.Buffer
		if start.Name.Local == "numCache" {
			valuesFound = true
			fmt.Fprintf(&replacement, `<numCache><formatCode>General</formatCode><ptCount val="%d"/>`, len(chart.Points))
			for index, point := range chart.Points {
				fmt.Fprintf(&replacement, `<pt idx="%d"><v>%s</v></pt>`, index, strconv.FormatFloat(point.Value, 'f', -1, 64))
			}
			replacement.WriteString("</numCache>")
			return replacement.Bytes(), nil
		}
		if reference.Formula != categoryFormula {
			return nil, nil
		}
		categoriesFound = true
		original := string(content[offset:decoder.InputOffset()])
		replacement.WriteString(strings.TrimSuffix(original, "</strRef>"))
		fmt.Fprintf(&replacement, `<strCache><ptCount val="%d"/>`, len(chart.Points))
		for index, point := range chart.Points {
			fmt.Fprintf(&replacement, `<pt idx="%d"><v>`, index)
			_ = xml.EscapeText(&replacement, []byte(point.Label))
			replacement.WriteString("</v></pt>")
		}
		replacement.WriteString("</strCache></strRef>")
		return replacement.Bytes(), nil
	})
	if err == nil && (!valuesFound || !categoriesFound) {
		err = fmt.Errorf("missing native export chart references")
	}
	return output, err
}

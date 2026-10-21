package portal

import (
	"fmt"
	"regexp"
	"strings"
)

// Apply the approved Rekap3 corrections to this report's private calculation
// copy. The embedded reference and the user's workbook remain unchanged.
func correctExecutiveSectorFormulas(book map[string]map[string]*reportCell, last int) {
	labs := fmt.Sprintf("Olahan!$H$2:$H$%d", last)
	uniqueGuard := regexp.MustCompile(`IF\([A-Z]+[0-9]+=0,0,ROWS\(`)
	for row := 13; row <= 19; row++ {
		for col := 6; col <= 50; col++ {
			c := book["Rekap3"][fmt.Sprintf("%s%d", mrbColName(col), row)]
			if c == nil || c.Formula == "" {
				continue
			}
			// COUNTIFS/SUMIFS use an array; UNIQUE/FILTER use an OR expression.
			// Extend both so customer, certificate, amount and LK cohorts agree.
			c.Formula = strings.ReplaceAll(c.Formula,
				`{"pr";"kelistrikan";"waktu&frekuensi";"suhu"}`,
				`{"pr";"kelistrikan";"waktu&frekuensi";"suhu";"metkim"}`)
			c.Formula = strings.ReplaceAll(c.Formula,
				fmt.Sprintf(`(%s="suhu"))`, labs),
				fmt.Sprintf(`(%s="suhu")+(%s="metkim"))`, labs, labs))
		}
		for year := 0; year < 5; year++ {
			for _, pair := range [][2]int{{6, 11}, {36, 41}} {
				c := book["Rekap3"][fmt.Sprintf("%s%d", mrbColName(pair[0]+year), row)]
				if c != nil {
					// Some copied IF guards point to a different year's amount.
					// Gate each unique-customer cohort by its own certificate count.
					c.Formula = uniqueGuard.ReplaceAllString(c.Formula,
						fmt.Sprintf("IF(%s%d=0,0,ROWS(", mrbColName(pair[1]+year), row))
				}
			}
		}
	}
	for _, first := range []int{54, 94} {
		for year := 0; year < 5; year++ {
			for row := first; row < first+7; row++ {
				for _, pair := range [][2]int{{11, 16}, {21, 26}} {
					numerator, ratio := mrbColName(pair[0]+year), mrbColName(pair[1]+year)
					setReportCell(book, "Rekap3", fmt.Sprintf("%s%d", ratio, row), nil,
						fmt.Sprintf(`IFERROR(%s%d/%s$%d,"")`, numerator, row, numerator, first+7))
				}
			}
		}
	}
}

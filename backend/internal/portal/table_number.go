package portal

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var tableDotThousands = regexp.MustCompile(`^[1-9][0-9]{0,2}(\.[0-9]{3})+$`)
var tableCommaThousands = regexp.MustCompile(`^[1-9][0-9]{0,2}(,[0-9]{3})+$`)
var tablePlainNumber = regexp.MustCompile(`^[+-]?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

// Imported currency strings use Indonesian grouping and decimal punctuation,
// including the explicit zero-decimal suffix ",-". Native numeric values and
// decimal JSON numbers do not pass through locale punctuation conversion.
// Availability is separate from the number: invalid or absent text is not zero.
func parseTableNumber(value any) (float64, bool) {
	var number float64
	switch v := value.(type) {
	case float64:
		number = v
	case float32:
		number = float64(v)
	case int:
		number = float64(v)
	case int64:
		number = float64(v)
	case int32:
		number = float64(v)
	case uint:
		number = float64(v)
	case uint64:
		number = float64(v)
	case json.Number:
		var err error
		number, err = v.Float64()
		if err != nil {
			return 0, false
		}
	case string:
		s := strings.TrimSpace(v)
		negative := strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")")
		if negative {
			s = strings.TrimSpace(s[1 : len(s)-1])
		}
		if strings.HasPrefix(strings.ToLower(s), "rp") {
			s = strings.TrimSpace(strings.TrimPrefix(s[2:], "."))
		}
		if s == "" || s == "-" || s == "–" {
			return 0, false
		}
		if strings.HasSuffix(s, ",-") {
			s = strings.TrimSuffix(s, ",-") + ",00"
		}
		sign := ""
		if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
			sign, s = s[:1], s[1:]
		}
		comma, dot := strings.LastIndex(s, ","), strings.LastIndex(s, ".")
		switch {
		case comma >= 0 && dot >= 0:
			// The rightmost separator is decimal; the other must form valid
			// three-digit groups. Never repair arbitrary malformed punctuation.
			if comma > dot {
				integer, decimal := s[:comma], s[comma+1:]
				if strings.Count(s, ",") != 1 || !tableDotThousands.MatchString(integer) {
					return 0, false
				}
				s = strings.ReplaceAll(integer, ".", "") + "." + decimal
			} else {
				integer, decimal := s[:dot], s[dot+1:]
				if strings.Count(s, ".") != 1 || !tableCommaThousands.MatchString(integer) {
					return 0, false
				}
				s = strings.ReplaceAll(integer, ",", "") + "." + decimal
			}
		case comma >= 0:
			if strings.Count(s, ",") != 1 {
				return 0, false
			}
			s = strings.Replace(s, ",", ".", 1)
		case tableDotThousands.MatchString(s):
			s = strings.ReplaceAll(s, ".", "")
		}
		s = sign + s
		if !tablePlainNumber.MatchString(s) {
			return 0, false
		}
		var err error
		number, err = strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, false
		}
		if negative {
			if sign != "" {
				return 0, false
			}
			number = -number
		}
	default:
		return 0, false
	}
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, false
	}
	return number, true
}

func tableNumericValue(value any) any {
	if number, available := parseTableNumber(value); available {
		return number
	}
	return nil
}

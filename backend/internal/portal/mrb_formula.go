package portal

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Imported expressions are data. This bounded parser understands only numeric
// arithmetic, internal cell references and SUM. It never executes Excel links,
// macros, functions, network requests or arbitrary code.
type mrbBook map[string]map[int]mrbSourceRow
type mrbSourceRow struct {
	ID    string
	Sheet string
	Row   int
	Cells map[string]any
}

var mrbCellRE = regexp.MustCompile(`^([A-Z]{1,3})([1-9][0-9]{0,5})$`)
var mrbTokenRE = regexp.MustCompile(`\s*(('[^']+'|[A-Za-z_][A-Za-z_0-9]*)!\$?[A-Z]{1,3}\$?[1-9][0-9]*|\$?[A-Z]{1,3}\$?[1-9][0-9]*|[0-9]+(?:\.[0-9]+)?|SUM|[()+*/,:-])`)

func mrbNumeric(v any) *float64 {
	if v == nil {
		return nil
	}
	if f, ok := v.(float64); ok {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil
		}
		return &f
	}
	s := strings.TrimSpace(textValue(v))
	if s == "-" || s == "Rp -" {
		f := 0.0
		return &f
	}
	if strings.HasPrefix(s, "Rp") {
		s = strings.ReplaceAll(strings.TrimSpace(strings.TrimPrefix(s, "Rp")), ",", "")
	}
	f, e := strconv.ParseFloat(s, 64)
	if e != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		return nil
	}
	return &f
}
func (b mrbBook) number(sheet, cell string) *float64 {
	f, ok := b.resolve(sheet, strings.ReplaceAll(cell, "$", ""), map[string]bool{})
	if !ok {
		return nil
	}
	return f
}
func (b mrbBook) resolve(sheet, cell string, visiting map[string]bool) (*float64, bool) {
	key := sheet + "!" + cell
	if visiting[key] || len(visiting) > 64 {
		return nil, false
	}
	m := mrbCellRE.FindStringSubmatch(cell)
	if m == nil {
		return nil, false
	}
	n, _ := strconv.Atoi(m[2])
	v := b[sheet][n].Cells[m[1]]
	s := strings.TrimSpace(textValue(v))
	if !strings.HasPrefix(s, "=") {
		return mrbNumeric(v), true
	}
	visiting[key] = true
	defer delete(visiting, key)
	s = strings.TrimPrefix(s, "=")
	tokens := []string{}
	for strings.TrimSpace(s) != "" {
		loc := mrbTokenRE.FindStringIndex(s)
		if loc == nil || loc[0] != 0 || len(tokens) > 512 {
			return nil, false
		}
		tokens = append(tokens, strings.TrimSpace(s[loc[0]:loc[1]]))
		s = s[loc[1]:]
	}
	p := mrbParser{book: b, sheet: sheet, tokens: tokens, visiting: visiting}
	f, ok := p.expression()
	if !ok || p.pos != len(tokens) || math.IsNaN(f) || math.IsInf(f, 0) {
		return nil, false
	}
	return &f, true
}

type mrbParser struct {
	book     mrbBook
	sheet    string
	tokens   []string
	pos      int
	visiting map[string]bool
}

func (p *mrbParser) take(s string) bool {
	if p.pos < len(p.tokens) && p.tokens[p.pos] == s {
		p.pos++
		return true
	}
	return false
}
func (p *mrbParser) expression() (float64, bool) {
	f, ok := p.term()
	if !ok {
		return 0, false
	}
	for p.pos < len(p.tokens) {
		sign := p.tokens[p.pos]
		if sign != "+" && sign != "-" {
			break
		}
		p.pos++
		v, valid := p.term()
		if !valid {
			return 0, false
		}
		if sign == "+" {
			f += v
		} else {
			f -= v
		}
	}
	return f, true
}
func (p *mrbParser) term() (float64, bool) {
	f, ok := p.atom()
	if !ok {
		return 0, false
	}
	for p.pos < len(p.tokens) {
		op := p.tokens[p.pos]
		if op != "*" && op != "/" {
			break
		}
		p.pos++
		v, valid := p.atom()
		if !valid || op == "/" && v == 0 {
			return 0, false
		}
		if op == "*" {
			f *= v
		} else {
			f /= v
		}
	}
	return f, true
}
func (p *mrbParser) ref(token string) (string, string) {
	token = strings.ReplaceAll(token, "$", "")
	if i := strings.LastIndex(token, "!"); i >= 0 {
		return strings.Trim(token[:i], "'"), token[i+1:]
	}
	return p.sheet, token
}
func mrbCol(s string) int {
	n := 0
	for _, c := range s {
		n = n*26 + int(c-'A'+1)
	}
	return n
}
func mrbColName(n int) string {
	s := ""
	for n > 0 {
		n--
		s = string(rune('A'+n%26)) + s
		n /= 26
	}
	return s
}
func (p *mrbParser) atom() (float64, bool) {
	if p.take("-") {
		v, ok := p.atom()
		return -v, ok
	}
	if p.take("+") {
		return p.atom()
	}
	if p.take("(") {
		v, ok := p.expression()
		return v, ok && p.take(")")
	}
	if p.take("SUM") {
		if !p.take("(") {
			return 0, false
		}
		total := 0.0
		for {
			if p.pos >= len(p.tokens) {
				return 0, false
			}
			token := p.tokens[p.pos]
			p.pos++
			sheet, cell := p.ref(token)
			start := mrbCellRE.FindStringSubmatch(cell)
			if start == nil {
				return 0, false
			}
			end := start
			if p.take(":") {
				if p.pos >= len(p.tokens) {
					return 0, false
				}
				end = mrbCellRE.FindStringSubmatch(strings.ReplaceAll(p.tokens[p.pos], "$", ""))
				p.pos++
				if end == nil {
					return 0, false
				}
			}
			r1, _ := strconv.Atoi(start[2])
			r2, _ := strconv.Atoi(end[2])
			c1, c2 := mrbCol(start[1]), mrbCol(end[1])
			if r2 < r1 || c2 < c1 || (r2-r1+1)*(c2-c1+1) > 2048 {
				return 0, false
			}
			for r := r1; r <= r2; r++ {
				for c := c1; c <= c2; c++ {
					v, ok := p.book.resolve(sheet, mrbColName(c)+strconv.Itoa(r), p.visiting)
					if !ok {
						return 0, false
					}
					if v != nil {
						total += *v
					}
				}
			}
			if p.take(")") {
				return total, true
			}
			if !p.take(",") {
				return 0, false
			}
		}
	}
	if p.pos >= len(p.tokens) {
		return 0, false
	}
	token := p.tokens[p.pos]
	p.pos++
	if v, e := strconv.ParseFloat(token, 64); e == nil {
		return v, true
	}
	sheet, cell := p.ref(token)
	v, ok := p.book.resolve(sheet, cell, p.visiting)
	if !ok || v == nil {
		return 0, false
	}
	return *v, true
}

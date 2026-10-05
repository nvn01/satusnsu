package portal

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// This evaluator is limited to the report templates' arithmetic and aggregate
// functions. It supplies fresh XLSX caches without running Excel, external
// links, macros, scripts or database-provided executable code.
type reportCell struct {
	Cell    string `json:"cell"`
	Style   int    `json:"style"`
	Value   any    `json:"value,omitempty"`
	Formula string `json:"formula,omitempty"`
}
type reportValue struct {
	text   string
	number float64
	kind   byte // n number, s string, b blank
	items  []reportValue
	id     string
}

func reportScalar(v any) reportValue {
	if v == nil {
		return reportValue{kind: 'b'}
	}
	switch x := v.(type) {
	case float64:
		return reportValue{kind: 'n', number: x}
	case int:
		return reportValue{kind: 'n', number: float64(x)}
	case bool:
		if x {
			return reportValue{kind: 'n', number: 1}
		}
		return reportValue{kind: 'n'}
	case string:
		return reportValue{kind: 's', text: x}
	default:
		return reportValue{kind: 's', text: fmt.Sprint(v)}
	}
}
func (v reportValue) str() string {
	if v.kind == 'n' {
		return strconv.FormatFloat(v.number, 'f', -1, 64)
	}
	return v.text
}
func (v reportValue) num() float64 {
	if v.kind == 'n' {
		return v.number
	}
	x, _ := strconv.ParseFloat(v.text, 64)
	return x
}
func (v reportValue) list() []reportValue {
	if v.items != nil {
		return v.items
	}
	return []reportValue{v}
}

type reportNode struct {
	kind, text string
	args       []*reportNode
}
type reportParser struct {
	tokens []string
	pos    int
}

var reportRefRE = regexp.MustCompile(`^\$?[A-Za-z]{1,3}\$?[1-9][0-9]*$`)

func parseReportFormula(expression string) (*reportNode, error) {
	s := strings.TrimPrefix(expression, "=")
	tokens := []string{}
	for i := 0; i < len(s); {
		if unicode.IsSpace(rune(s[i])) {
			i++
			continue
		}
		start := i
		if s[i] == '"' || s[i] == '\'' {
			quote := s[i]
			i++
			closed := false
			for i < len(s) {
				if s[i] == quote {
					i++
					if i < len(s) && s[i] == quote {
						i++
						continue
					}
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unclosed report string")
			}
		} else if s[i] >= '0' && s[i] <= '9' || s[i] == '.' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
			i++
			for i < len(s) && (s[i] >= '0' && s[i] <= '9' || s[i] == '.') {
				i++
			}
		} else if unicode.IsLetter(rune(s[i])) || s[i] == '_' || s[i] == '$' {
			i++
			for i < len(s) && (unicode.IsLetter(rune(s[i])) || unicode.IsDigit(rune(s[i])) || strings.ContainsRune("_.$", rune(s[i]))) {
				i++
			}
		} else if strings.ContainsRune("()+-*/^&=<>!,:;{}%", rune(s[i])) {
			i++
			if i < len(s) && (s[start] == '<' || s[start] == '>') && (s[i] == '=' || s[start] == '<' && s[i] == '>') {
				i++
			}
		} else {
			return nil, fmt.Errorf("unsupported report token at %d", i)
		}
		tokens = append(tokens, s[start:i])
		if len(tokens) > 2048 {
			return nil, fmt.Errorf("report expression too long")
		}
	}
	p := reportParser{tokens: tokens}
	node, err := p.expr(0)
	if err == nil && p.pos != len(tokens) {
		err = fmt.Errorf("unexpected report token %s", tokens[p.pos])
	}
	return node, err
}
func (p *reportParser) take(s string) bool {
	if p.pos < len(p.tokens) && p.tokens[p.pos] == s {
		p.pos++
		return true
	}
	return false
}
func reportPrecedence(op string) int {
	switch op {
	case "=", "<>", "<", ">", "<=", ">=":
		return 1
	case "&":
		return 2
	case "+", "-":
		return 3
	case "*", "/":
		return 4
	case "^":
		return 5
	}
	return -1
}
func (p *reportParser) expr(minimum int) (*reportNode, error) {
	n, err := p.atom()
	if err != nil {
		return nil, err
	}
	for p.pos < len(p.tokens) {
		op := p.tokens[p.pos]
		prec := reportPrecedence(op)
		if prec < minimum {
			break
		}
		p.pos++
		right, err := p.expr(prec + 1)
		if err != nil {
			return nil, err
		}
		n = &reportNode{kind: "binary", text: op, args: []*reportNode{n, right}}
	}
	return n, nil
}
func (p *reportParser) atom() (*reportNode, error) {
	if p.pos >= len(p.tokens) {
		return nil, fmt.Errorf("missing report operand")
	}
	t := p.tokens[p.pos]
	p.pos++
	if t == "+" || t == "-" {
		n, e := p.atom()
		return &reportNode{kind: "unary", text: t, args: []*reportNode{n}}, e
	}
	if t == "(" {
		n, e := p.expr(0)
		if e == nil && !p.take(")") {
			e = fmt.Errorf("missing report parenthesis")
		}
		return n, e
	}
	if t == "{" {
		n := &reportNode{kind: "array"}
		for {
			a, e := p.expr(0)
			if e != nil {
				return nil, e
			}
			n.args = append(n.args, a)
			if p.take("}") {
				return n, nil
			}
			if !p.take(",") && !p.take(";") {
				return nil, fmt.Errorf("invalid report array")
			}
		}
	}
	if strings.HasPrefix(t, "\"") {
		return &reportNode{kind: "literal", text: strings.ReplaceAll(t[1:len(t)-1], `""`, `"`)}, nil
	}
	if _, err := strconv.ParseFloat(t, 64); err == nil {
		return &reportNode{kind: "number", text: t}, nil
	}
	if p.take("(") {
		n := &reportNode{kind: "call", text: strings.ToUpper(t[strings.LastIndex(t, ".")+1:])}
		if !p.take(")") {
			for {
				a, e := p.expr(0)
				if e != nil {
					return nil, e
				}
				n.args = append(n.args, a)
				if p.take(")") {
					break
				}
				if !p.take(",") {
					return nil, fmt.Errorf("missing report argument separator")
				}
			}
		}
		return n, nil
	}
	if p.take("!") {
		if p.pos >= len(p.tokens) {
			return nil, fmt.Errorf("missing report cell")
		}
		t += "!" + p.tokens[p.pos]
		p.pos++
	}
	cell := t[strings.LastIndex(t, "!")+1:]
	if reportRefRE.MatchString(cell) {
		n := &reportNode{kind: "ref", text: t}
		if p.take(":") {
			if p.pos >= len(p.tokens) || !reportRefRE.MatchString(p.tokens[p.pos]) {
				return nil, fmt.Errorf("invalid report range")
			}
			n.kind = "range"
			n.text += ":" + p.tokens[p.pos]
			p.pos++
		}
		return n, nil
	}
	return &reportNode{kind: "variable", text: strings.ToLower(t)}, nil
}

type reportEvaluator struct {
	sheets          map[string]map[string]*reportCell
	cache           map[string]reportValue
	visiting        map[string]bool
	parsed          map[string]*reportNode
	ranges          map[string]reportValue
	indexes         map[string]map[string][]int
	matches         map[string][]int
	unique          map[string]reportValue
	tolerateInvalid bool
	invalid         map[string]string
	predicates      map[string]func(reportValue) bool
}

func newReportEvaluator(sheets map[string]map[string]*reportCell) *reportEvaluator {
	return &reportEvaluator{sheets: sheets, cache: map[string]reportValue{}, visiting: map[string]bool{}, parsed: map[string]*reportNode{}, ranges: map[string]reportValue{}, indexes: map[string]map[string][]int{}, matches: map[string][]int{}, unique: map[string]reportValue{}, invalid: map[string]string{}, predicates: map[string]func(reportValue) bool{}}
}
func reportReference(sheet, reference string) (string, string) {
	if i := strings.LastIndex(reference, "!"); i >= 0 {
		sheet = strings.ReplaceAll(strings.Trim(reference[:i], "'"), "''", "'")
		reference = reference[i+1:]
	}
	return sheet, strings.ToUpper(strings.ReplaceAll(reference, "$", ""))
}
func (e *reportEvaluator) cell(sheet, cell string) (reportValue, error) {
	key := sheet + "!" + cell
	if v, ok := e.cache[key]; ok {
		return v, nil
	}
	if e.visiting[key] || len(e.visiting) > 64 {
		return reportValue{}, fmt.Errorf("circular report reference %s", key)
	}
	c := e.sheets[sheet][cell]
	if c == nil {
		return reportScalar(nil), nil
	}
	if c.Formula == "" {
		return reportScalar(c.Value), nil
	}
	e.visiting[key] = true
	defer delete(e.visiting, key)
	n, ok := e.parsed[c.Formula]
	if !ok {
		var err error
		n, err = parseReportFormula(c.Formula)
		if err != nil {
			return reportValue{}, fmt.Errorf("%s: %w", key, err)
		}
		e.parsed[c.Formula] = n
	}
	v, err := e.eval(sheet, n, nil)
	if err != nil {
		return reportValue{}, fmt.Errorf("%s: %w", key, err)
	}
	if v.items != nil {
		if len(v.items) == 0 {
			v = reportScalar(0)
		} else {
			v = v.items[0]
		}
	}
	e.cache[key] = v
	return v, nil
}
func (e *reportEvaluator) rangeValue(sheet, reference string) (reportValue, error) {
	sheet, reference = reportReference(sheet, reference)
	key := sheet + "!" + reference
	if v, ok := e.ranges[key]; ok {
		return v, nil
	}
	parts := strings.Split(reference, ":")
	start := mrbCellRE.FindStringSubmatch(parts[0])
	end := mrbCellRE.FindStringSubmatch(parts[len(parts)-1])
	if start == nil || end == nil {
		return reportValue{}, fmt.Errorf("invalid report range %s!%s", sheet, reference)
	}
	r1, _ := strconv.Atoi(start[2])
	r2, _ := strconv.Atoi(end[2])
	c1, c2 := mrbCol(start[1]), mrbCol(end[1])
	if r2 < r1 || c2 < c1 || (r2-r1+1)*(c2-c1+1) > 200000 {
		return reportValue{}, fmt.Errorf("report range exceeds bounds")
	}
	v := reportValue{items: make([]reportValue, 0, (r2-r1+1)*(c2-c1+1)), id: key}
	for r := r1; r <= r2; r++ {
		for c := c1; c <= c2; c++ {
			x, err := e.cell(sheet, mrbColName(c)+strconv.Itoa(r))
			if err != nil {
				return reportValue{}, err
			}
			v.items = append(v.items, x)
		}
	}
	e.ranges[key] = v
	return v, nil
}
func reportMap(v reportValue, fn func(reportValue) (reportValue, error)) (reportValue, error) {
	if v.items == nil {
		return fn(v)
	}
	out := reportValue{items: make([]reportValue, len(v.items))}
	for i, x := range v.items {
		y, err := fn(x)
		if err != nil {
			return reportValue{}, err
		}
		out.items[i] = y
	}
	return out, nil
}
func reportBinary(left, right reportValue, op string) (reportValue, error) {
	l, r := left.list(), right.list()
	n := max(len(l), len(r))
	if len(l) != 1 && len(l) != n || len(r) != 1 && len(r) != n {
		return reportValue{}, fmt.Errorf("incompatible report arrays")
	}
	out := reportValue{items: make([]reportValue, n)}
	for i := 0; i < n; i++ {
		a, b := l[min(i, len(l)-1)], r[min(i, len(r)-1)]
		v := reportScalar(0)
		switch op {
		case "+":
			v.number = a.num() + b.num()
		case "-":
			v.number = a.num() - b.num()
		case "*":
			v.number = a.num() * b.num()
		case "/":
			if b.num() == 0 {
				return reportValue{}, fmt.Errorf("division by zero")
			}
			v.number = a.num() / b.num()
		case "^":
			v.number = math.Pow(a.num(), b.num())
		case "&":
			v = reportScalar(a.str() + b.str())
		default:
			cmp := 0
			if a.kind == 'n' || b.kind == 'n' {
				if a.num() < b.num() {
					cmp = -1
				}
				if a.num() > b.num() {
					cmp = 1
				}
			} else {
				cmp = strings.Compare(strings.ToLower(a.str()), strings.ToLower(b.str()))
			}
			match := op == "=" && cmp == 0 || op == "<>" && cmp != 0 || op == ">" && cmp > 0 || op == ">=" && cmp >= 0 || op == "<" && cmp < 0 || op == "<=" && cmp <= 0
			if match {
				v.number = 1
			}
		}
		if math.IsNaN(v.number) || math.IsInf(v.number, 0) {
			return reportValue{}, fmt.Errorf("non-finite report result")
		}
		out.items[i] = v
	}
	if left.items == nil && right.items == nil {
		return out.items[0], nil
	}
	return out, nil
}
func (e *reportEvaluator) eval(sheet string, n *reportNode, variables map[string]reportValue) (reportValue, error) {
	switch n.kind {
	case "number":
		f, _ := strconv.ParseFloat(n.text, 64)
		return reportScalar(f), nil
	case "literal":
		return reportScalar(n.text), nil
	case "variable":
		if v, ok := variables[n.text]; ok {
			return v, nil
		}
		if n.text == "true" {
			return reportScalar(1), nil
		}
		if n.text == "false" {
			return reportScalar(0), nil
		}
		return reportValue{}, fmt.Errorf("unknown report variable %s", n.text)
	case "ref":
		s, c := reportReference(sheet, n.text)
		return e.cell(s, c)
	case "range":
		return e.rangeValue(sheet, n.text)
	case "array":
		v := reportValue{items: []reportValue{}}
		for _, a := range n.args {
			x, err := e.eval(sheet, a, variables)
			if err != nil {
				return reportValue{}, err
			}
			v.items = append(v.items, x.list()...)
		}
		return v, nil
	case "unary":
		x, err := e.eval(sheet, n.args[0], variables)
		if err != nil {
			return x, err
		}
		sign := 1.0
		if n.text == "-" {
			sign = -1
		}
		return reportMap(x, func(v reportValue) (reportValue, error) { return reportScalar(sign * v.num()), nil })
	case "binary":
		a, err := e.eval(sheet, n.args[0], variables)
		if err != nil {
			return a, err
		}
		b, err := e.eval(sheet, n.args[1], variables)
		if err != nil {
			return b, err
		}
		return reportBinary(a, b, n.text)
	}
	if n.text == "IF" || n.text == "IFERROR" {
		if len(n.args) < 2 {
			return reportValue{}, fmt.Errorf("invalid report IF")
		}
		v, err := e.eval(sheet, n.args[0], variables)
		if n.text == "IFERROR" {
			if err == nil {
				return v, nil
			}
			return e.eval(sheet, n.args[1], variables)
		}
		if err != nil {
			return v, err
		}
		index := 1
		if v.num() == 0 {
			index = 2
		}
		if index >= len(n.args) {
			return reportScalar(0), nil
		}
		return e.eval(sheet, n.args[index], variables)
	}
	if n.text == "LET" {
		vars := map[string]reportValue{}
		for k, v := range variables {
			vars[k] = v
		}
		if len(n.args)%2 != 1 {
			return reportValue{}, fmt.Errorf("invalid report LET")
		}
		for i := 0; i < len(n.args)-1; i += 2 {
			v, err := e.eval(sheet, n.args[i+1], vars)
			if err != nil {
				return v, err
			}
			vars[strings.ToLower(n.args[i].text)] = v
		}
		return e.eval(sheet, n.args[len(n.args)-1], vars)
	}
	args := make([]reportValue, len(n.args))
	for i, a := range n.args {
		v, err := e.eval(sheet, a, variables)
		if err != nil {
			return v, err
		}
		args[i] = v
	}
	switch n.text {
	case "SUM", "SUMPRODUCT", "AVERAGE", "MIN", "MAX", "COUNT":
		values := []reportValue{}
		if n.text == "SUMPRODUCT" && len(args) > 1 {
			v := args[0]
			for _, a := range args[1:] {
				var err error
				v, err = reportBinary(v, a, "*")
				if err != nil {
					return v, err
				}
			}
			values = v.list()
		} else {
			for _, a := range args {
				values = append(values, a.list()...)
			}
		}
		total, count := 0.0, 0
		for _, v := range values {
			if v.kind != 'n' {
				continue
			}
			if count == 0 && (n.text == "MIN" || n.text == "MAX") {
				total = v.number
			} else if n.text == "MIN" {
				total = min(total, v.number)
			} else if n.text == "MAX" {
				total = max(total, v.number)
			} else {
				total += v.number
			}
			count++
		}
		if n.text == "COUNT" {
			total = float64(count)
		}
		if n.text == "AVERAGE" {
			if count == 0 {
				return reportScalar(nil), nil
			}
			total /= float64(count)
		}
		return reportScalar(total), nil
	case "COUNTIFS", "SUMIFS":
		return e.aggregate(args, n.text == "SUMIFS")
	case "UNIQUE":
		if len(args) == 0 {
			return reportValue{}, fmt.Errorf("invalid report UNIQUE")
		}
		a := args[0]
		if v, ok := e.unique[a.id]; a.id != "" && ok {
			return v, nil
		}
		seen := map[string]bool{}
		out := reportValue{items: []reportValue{}}
		for _, v := range a.list() {
			key := strings.ToLower(v.str())
			if !seen[key] {
				seen[key] = true
				out.items = append(out.items, v)
			}
		}
		if a.id != "" {
			e.unique[a.id] = out
		}
		return out, nil
	case "FILTER":
		if len(args) < 2 {
			return reportValue{}, fmt.Errorf("invalid report FILTER")
		}
		values, mask := args[0].list(), args[1].list()
		if len(values) != len(mask) {
			return reportValue{}, fmt.Errorf("report FILTER dimensions")
		}
		out := reportValue{items: []reportValue{}}
		for i, v := range values {
			if mask[i].num() != 0 && v.kind != 'b' && v.str() != "" {
				out.items = append(out.items, v)
			}
		}
		return out, nil
	case "ROWS":
		if len(args) == 0 {
			return reportValue{}, fmt.Errorf("invalid report ROWS")
		}
		return reportScalar(len(args[0].list())), nil
	case "LEFT", "RIGHT", "MID", "LEN", "NUMBERVALUE":
		if len(args) == 0 {
			return reportValue{}, fmt.Errorf("invalid report text function")
		}
		return reportMap(args[0], func(v reportValue) (reportValue, error) {
			s := []rune(v.str())
			size := 1
			if len(args) > 1 {
				size = max(0, int(args[1].num()))
			}
			switch n.text {
			case "LEFT":
				return reportScalar(string(s[:min(size, len(s))])), nil
			case "RIGHT":
				return reportScalar(string(s[max(0, len(s)-size):])), nil
			case "LEN":
				return reportScalar(len(s)), nil
			case "MID":
				if len(args) < 3 {
					return reportValue{}, fmt.Errorf("invalid report MID")
				}
				start := min(len(s), max(0, size-1))
				end := min(len(s), start+max(0, int(args[2].num())))
				return reportScalar(string(s[start:end])), nil
			}
			txt := strings.TrimSpace(v.str())
			decimal, group := ".", ","
			if len(args) > 1 {
				decimal = args[1].str()
			}
			if len(args) > 2 {
				group = args[2].str()
			}
			if group != "" {
				txt = strings.ReplaceAll(txt, group, "")
			}
			if decimal != "." {
				txt = strings.ReplaceAll(txt, decimal, ".")
			}
			f, err := strconv.ParseFloat(txt, 64)
			return reportScalar(f), err
		})
	}
	return reportValue{}, fmt.Errorf("unsupported report function %s", n.text)
}

func (e *reportEvaluator) predicate(criterion reportValue) func(reportValue) bool {
	key := criterion.str()
	if fn, ok := e.predicates[key]; ok {
		return fn
	}
	s := criterion.str()
	op := "="
	for _, prefix := range []string{"<=", ">=", "<>", "<", ">", "="} {
		if strings.HasPrefix(s, prefix) {
			op = prefix
			s = s[len(prefix):]
			break
		}
	}
	if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
		fn := func(v reportValue) bool {
			if v.kind == 'b' {
				return false
			}
			vf := v.num()
			switch op {
			case "=":
				return vf == f
			case "<>":
				return vf != f
			case "<":
				return vf < f
			case "<=":
				return vf <= f
			case ">":
				return vf > f
			case ">=":
				return vf >= f
			}
			return false
		}
		e.predicates[key] = fn
		return fn
	}
	right := strings.ToLower(s)
	matchText := func(left string) bool { return left == right }
	if strings.ContainsAny(right, "*?~") {
		var b strings.Builder
		b.WriteString("^")
		escape := false
		for _, r := range right {
			if escape {
				b.WriteString(regexp.QuoteMeta(string(r)))
				escape = false
			} else if r == '~' {
				escape = true
			} else if r == '*' {
				b.WriteString(".*")
			} else if r == '?' {
				b.WriteByte('.')
			} else {
				b.WriteString(regexp.QuoteMeta(string(r)))
			}
		}
		b.WriteString("$")
		pattern := regexp.MustCompile(b.String())
		matchText = pattern.MatchString
		if strings.Count(right, "*") == 1 && !strings.ContainsAny(right, "?~") && strings.HasSuffix(right, "*") {
			prefix := strings.TrimSuffix(right, "*")
			matchText = func(left string) bool { return strings.HasPrefix(left, prefix) }
		}
	}
	fn := func(v reportValue) bool {
		match := matchText(strings.ToLower(v.str()))
		if op == "<>" {
			return !match
		}
		return match
	}
	e.predicates[key] = fn
	return fn
}
func (e *reportEvaluator) matching(v, criterion reportValue) []int {
	key := v.id + "|" + criterion.str()
	if v.id != "" {
		if ids, ok := e.matches[key]; ok {
			return ids
		}
	}
	ids := []int{}
	// Exact labels (especially customers) use an inverted index, so regenerating
	// every customer/year cell does not scan the whole certificate table.
	if v.id != "" && !strings.ContainsAny(criterion.str(), "*?~<>=") {
		index, ok := e.indexes[v.id]
		if !ok {
			index = map[string][]int{}
			for i, x := range v.items {
				k := strings.ToLower(x.str())
				index[k] = append(index[k], i)
			}
			e.indexes[v.id] = index
		}
		ids = index[strings.ToLower(criterion.str())]
	} else {
		match := e.predicate(criterion)
		for i, x := range v.list() {
			if match(x) {
				ids = append(ids, i)
			}
		}
	}
	if v.id != "" {
		e.matches[key] = ids
	}
	return ids
}
func (e *reportEvaluator) aggregate(args []reportValue, sum bool) (reportValue, error) {
	start := 0
	if sum {
		start = 1
	}
	if len(args)-start < 2 || (len(args)-start)%2 != 0 {
		return reportValue{}, fmt.Errorf("invalid report aggregate")
	}
	n := 1
	vector := false
	for i := start + 1; i < len(args); i += 2 {
		if args[i].items != nil {
			vector = true
		}
		n = max(n, len(args[i].list()))
	}
	out := reportValue{items: make([]reportValue, n)}
	for i := 0; i < n; i++ {
		lists := [][]int{}
		predicates := []func(reportValue) bool{}
		ranges := []reportValue{}
		for j := start; j < len(args); j += 2 {
			a := args[j+1].list()
			if len(a) != 1 && len(a) != n {
				return reportValue{}, fmt.Errorf("report criteria dimensions")
			}
			c := a[min(i, len(a)-1)]
			predicates = append(predicates, e.predicate(c))
			ranges = append(ranges, args[j])
			lists = append(lists, e.matching(args[j], c))
		}
		smallest := 0
		for j := range lists {
			if len(lists[j]) < len(lists[smallest]) {
				smallest = j
			}
		}
		total := 0.0
		for _, index := range lists[smallest] {
			match := true
			for j, r := range ranges {
				if j == smallest {
					continue
				}
				if index >= len(r.items) || !predicates[j](r.items[index]) {
					match = false
					break
				}
			}
			if match {
				if sum {
					if index < len(args[0].items) {
						total += args[0].items[index].num()
					}
				} else {
					total++
				}
			}
		}
		out.items[i] = reportScalar(total)
	}
	if !vector {
		return out.items[0], nil
	}
	return out, nil
}

func reportSortedCells(cells map[string]*reportCell) []*reportCell {
	type positioned struct {
		cell     *reportCell
		row, col int
	}
	positions := make([]positioned, 0, len(cells))
	for _, c := range cells {
		p := mrbCellRE.FindStringSubmatch(c.Cell)
		row, _ := strconv.Atoi(p[2])
		positions = append(positions, positioned{c, row, mrbCol(p[1])})
	}
	sort.Slice(positions, func(i, j int) bool {
		if positions[i].row != positions[j].row {
			return positions[i].row < positions[j].row
		}
		return positions[i].col < positions[j].col
	})
	all := make([]*reportCell, len(positions))
	for i, p := range positions {
		all[i] = p.cell
	}
	return all
}

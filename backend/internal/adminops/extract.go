package adminops

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// This metadata contains no source values. Adding a table/column requires a
// reviewed adapter revision; uploads cannot widen this allowlist.
//
//go:embed sparta_catalog.json
var catalogBytes []byte

const extractionVersion = "sparta-heidisql-v1"
const maxSourceRows = 500000
const maxExtractedBytes = 512 << 20

type sourceColumn struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
	Key      string `json:"key"`
}
type sourceContract struct {
	Table           string         `json:"table"`
	Category        string         `json:"category"`
	Decision        string         `json:"decision"`
	IdentityColumn  *string        `json:"identityColumn"`
	IdentityKind    string         `json:"identityKind"`
	Columns         []sourceColumn `json:"columns"`
	ImportedColumns []string       `json:"importedColumns"`
	ExcludedColumns []string       `json:"excludedColumns"`
}
type extractedRow struct {
	Table   string
	Key     int32
	Ordinal int
	Data    []byte
}
type extractionTable struct {
	Name         string `json:"name"`
	Rows         int    `json:"rows"`
	Included     int    `json:"included"`
	IdentityKind string `json:"identityKind"`
	Decision     string `json:"decision"`
}
type extractionReport struct {
	Version       string            `json:"version"`
	Tables        []extractionTable `json:"tables"`
	Rows          int               `json:"rows"`
	IncludedRows  int               `json:"includedRows"`
	FullStructure bool              `json:"fullStructure"`
}

var errSourceContract = errors.New("SPARTA source is outside the supported extraction contract")
var dumpConditional = regexp.MustCompile("(?is)^![0-9]{5,6}\\s+(SET\\s+[^;]+|ALTER\\s+TABLE\\s+`[^`]+`\\s+(DISABLE|ENABLE)\\s+KEYS|DEFAULT\\s+CHARACTER\\s+SET\\s+[a-z0-9_]+(?:\\s+COLLATE\\s+[a-z0-9_]+)?)\\s*$")
var sourceNumber = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

func validateDumpComment(value string) error {
	if !dumpConditional.MatchString(strings.TrimSpace(value)) {
		return errSourceContract
	}
	upper := strings.ToUpper(value)
	if strings.Contains(upper, "NO_BACKSLASH_ESCAPES") || strings.Contains(upper, "ANSI_QUOTES") {
		return errSourceContract
	}
	return nil
}
func sourceCatalog() ([]sourceContract, error) {
	var data struct {
		Version string           `json:"version"`
		Tables  []sourceContract `json:"tables"`
	}
	err := json.Unmarshal(catalogBytes, &data)
	if err != nil || data.Version != extractionVersion || len(data.Tables) != 95 {
		return nil, errSourceContract
	}
	return data.Tables, nil
}

type dumpParser struct {
	lexer  sqlInspector
	pushed *sqlToken
}

func (p *dumpParser) next() (sqlToken, error) {
	if p.pushed != nil {
		t := *p.pushed
		p.pushed = nil
		return t, nil
	}
	t, end, err := p.lexer.nextToken()
	if end {
		t.value = ";"
	}
	return t, err
}
func (p *dumpParser) expect(value string) error {
	t, e := p.next()
	if e != nil || t.literal || !strings.EqualFold(t.value, value) {
		return errSourceContract
	}
	return nil
}
func (p *dumpParser) name() (string, error) {
	t, e := p.next()
	if e != nil || !validSQLTableToken(t) {
		return "", errSourceContract
	}
	n := t.value
	t, e = p.next()
	if e != nil {
		return "", e
	}
	if t.value == "." {
		t, e = p.next()
		if e != nil || !validSQLTableToken(t) {
			return "", errSourceContract
		}
		n = t.value
	} else {
		p.pushed = &t
	}
	return n, nil
}
func (p *dumpParser) tail() error {
	for count := 0; count < 32768; count++ {
		t, e := p.next()
		if e != nil {
			return errSourceContract
		}
		if !t.literal && t.value == ";" {
			return nil
		}
		if !t.literal && (strings.EqualFold(t.value, "NO_BACKSLASH_ESCAPES") || strings.EqualFold(t.value, "ANSI_QUOTES")) {
			return errSourceContract
		}
	}
	return ErrInspectionLimit
}

// extractSparta parses literal values; it never restores or executes SQL, DDL,
// functions, routines, expressions, client commands or conditional statements.
// At most one bounded row and one CopyFrom chunk are retained by the caller.
func extractSparta(ctx context.Context, input io.Reader, emit func(extractedRow) error, progress func(int64)) (extractionReport, error) {
	contracts, e := sourceCatalog()
	if e != nil {
		return extractionReport{}, e
	}
	return extractWithCatalog(ctx, input, extractionVersion, contracts, emit, progress)
}

func extractWithCatalog(ctx context.Context, input io.Reader, version string, contracts []sourceContract, emit func(extractedRow) error, progress func(int64)) (extractionReport, error) {
	report := extractionReport{Version: version, Tables: []extractionTable{}}
	byName := map[string]sourceContract{}
	seen := map[string]bool{}
	counts := map[string]int{}
	for _, c := range contracts {
		byName[c.Table] = c
	}
	normalizedBytes := 0
	boundedEmit := func(v extractedRow) error {
		normalizedBytes += len(v.Data)
		if normalizedBytes > maxExtractedBytes {
			return ErrInspectionLimit
		}
		return emit(v)
	}
	p := dumpParser{lexer: sqlInspector{ctx: ctx, input: bufio.NewReaderSize(input, inspectBufferSize), progress: progress, captureValues: true, strictComments: true}}
	for {
		t, e := p.next()
		if errors.Is(e, io.EOF) {
			break
		}
		if e != nil {
			return report, e
		}
		if t.literal || t.identifier {
			return report, errSourceContract
		}
		switch strings.ToUpper(t.value) {
		case ";":
			continue
		case "CREATE":
			typ, e := p.next()
			if e != nil || typ.literal {
				return report, errSourceContract
			}
			if strings.EqualFold(typ.value, "DATABASE") {
				if e = p.tail(); e != nil {
					return report, e
				}
				continue
			}
			if !strings.EqualFold(typ.value, "TABLE") {
				return report, errSourceContract
			}
			first, e := p.next()
			if e != nil {
				return report, e
			}
			if strings.EqualFold(first.value, "IF") {
				if p.expect("NOT") != nil || p.expect("EXISTS") != nil {
					return report, errSourceContract
				}
			} else {
				p.pushed = &first
			}
			name, e := p.name()
			c, ok := byName[name]
			if e != nil || !ok || seen[name] {
				return report, errSourceContract
			}
			if e = p.parseStructure(c); e != nil {
				return report, e
			}
			seen[name] = true
		case "INSERT":
			if p.expect("INTO") != nil {
				return report, errSourceContract
			}
			name, e := p.name()
			c, ok := byName[name]
			if e != nil || !ok || !seen[name] {
				return report, errSourceContract
			}
			n, e := p.parseInsert(c, counts[name], boundedEmit)
			if e != nil {
				return report, e
			}
			counts[name] += n
			report.Rows += n
			if report.Rows > maxSourceRows {
				return report, ErrInspectionLimit
			}
			if c.Decision == "included" {
				report.IncludedRows += n
			}
		case "SET", "USE", "START", "COMMIT", "LOCK", "UNLOCK":
			if e = p.tail(); e != nil {
				return report, e
			}
		default:
			return report, errSourceContract
		}
	}
	if !p.lexer.dumpMarker {
		return report, ErrUnknownSQLFormat
	}
	for _, c := range contracts {
		if !seen[c.Table] {
			return report, errSourceContract
		}
		n := counts[c.Table]
		inc := 0
		if c.Decision == "included" {
			inc = n
		}
		report.Tables = append(report.Tables, extractionTable{c.Table, n, inc, c.IdentityKind, c.Decision})
	}
	report.FullStructure = true
	if report.IncludedRows == 0 {
		return report, errSourceContract
	}
	return report, nil
}
func (p *dumpParser) parseStructure(c sourceContract) error {
	if p.expect("(") != nil {
		return errSourceContract
	}
	index := 0
	for {
		first, e := p.next()
		if e != nil {
			return errSourceContract
		}
		if first.value == ")" && !first.literal {
			break
		}
		isColumn := index < len(c.Columns) && validSQLTableToken(first) && first.value == c.Columns[index].Name
		if !isColumn && (first.identifier || first.literal || !containsWord(first.value, []string{"PRIMARY", "KEY", "UNIQUE", "CONSTRAINT", "INDEX", "FULLTEXT", "CHECK"})) {
			return errSourceContract
		}
		part := []sqlToken{}
		depth := 0
		for {
			t, e := p.next()
			if e != nil {
				return errSourceContract
			}
			if !t.literal && !t.identifier {
				if t.value == "(" {
					depth++
				}
				if t.value == ")" {
					if depth == 0 {
						p.pushed = &t
						break
					}
					depth--
				}
				if t.value == "," && depth == 0 {
					break
				}
			}
			part = append(part, t)
			if len(part) > 4096 {
				return ErrInspectionLimit
			}
		}
		if isColumn {
			if len(part) == 0 {
				return errSourceContract
			}
			// Column names, order and type must match. Constraints/defaults are source
			// metadata only; none of this DDL is executed in PostgreSQL.
			if !matchesSourceType(part, c.Columns[index].Type) {
				return errSourceContract
			}
			index++
		}
	}
	if index != len(c.Columns) {
		return errSourceContract
	}
	return p.tail()
}
func containsWord(value string, values []string) bool {
	for _, v := range values {
		if strings.EqualFold(value, v) {
			return true
		}
	}
	return false
}
func matchesSourceType(tokens []sqlToken, expected string) bool {
	lexer := sqlInspector{ctx: context.Background(), input: bufio.NewReader(strings.NewReader(expected)), captureValues: true}
	for i := 0; ; i++ {
		want, _, e := lexer.nextToken()
		if errors.Is(e, io.EOF) {
			return true
		}
		if e != nil || i >= len(tokens) {
			return false
		}
		got := tokens[i]
		if want.literal != got.literal {
			return false
		}
		if want.literal {
			if want.value != got.value {
				return false
			}
		} else if !strings.EqualFold(want.value, got.value) {
			return false
		}
	}
}
func (p *dumpParser) parseInsert(c sourceContract, offset int, emit func(extractedRow) error) (int, error) {
	if p.expect("(") != nil {
		return 0, errSourceContract
	}
	cols := []string{}
	seen := map[string]bool{}
	for {
		t, e := p.next()
		if e != nil || !validSQLTableToken(t) || seen[t.value] {
			return 0, errSourceContract
		}
		seen[t.value] = true
		cols = append(cols, t.value)
		sep, e := p.next()
		if e != nil || sep.literal {
			return 0, errSourceContract
		}
		if sep.value == ")" {
			break
		}
		if sep.value != "," {
			return 0, errSourceContract
		}
	}
	if len(cols) != len(c.Columns) {
		return 0, errSourceContract
	}
	types := map[string]string{}
	allowed := map[string]bool{}
	for _, v := range c.Columns {
		types[v.Name] = v.Type
		if !seen[v.Name] {
			return 0, errSourceContract
		}
	}
	for _, v := range c.ImportedColumns {
		allowed[v] = true
	}
	if p.expect("VALUES") != nil {
		return 0, errSourceContract
	}
	count := 0
	for {
		if p.expect("(") != nil {
			return count, errSourceContract
		}
		data := map[string]any{}
		var key int64
		for i, col := range cols {
			v, e := p.value(types[col])
			if e != nil {
				return count, e
			}
			if allowed[col] {
				data[col] = v
			}
			if c.IdentityColumn != nil && col == *c.IdentityColumn {
				switch id := v.(type) {
				case json.Number:
					key, e = strconv.ParseInt(string(id), 10, 32)
				case string:
					key, e = strconv.ParseInt(id, 10, 32)
				default:
					e = errSourceContract
				}
				if e != nil || key < 0 {
					return count, errSourceContract
				}
			}
			if i < len(cols)-1 {
				if p.expect(",") != nil {
					return count, errSourceContract
				}
			}
		}
		if p.expect(")") != nil {
			return count, errSourceContract
		}
		count++
		if offset+count > maxSourceRows {
			return count, ErrInspectionLimit
		}
		if c.Decision == "included" {
			if c.IdentityKind == "snapshot_ordinal" {
				key = int64(offset + count)
			}
			raw, e := json.Marshal(data)
			if e != nil || len(raw) > 2<<20 {
				return count, ErrInspectionLimit
			}
			if e = emit(extractedRow{c.Table, int32(key), offset + count, raw}); e != nil {
				return count, e
			}
		}
		sep, e := p.next()
		if e != nil || sep.literal {
			return count, errSourceContract
		}
		if sep.value == ";" {
			break
		}
		if sep.value != "," {
			return count, errSourceContract
		}
	}
	return count, nil
}
func (p *dumpParser) value(kind string) (any, error) {
	t, e := p.next()
	if e != nil {
		return nil, errSourceContract
	}
	if t.literal {
		if strings.IndexByte(t.value, 0) >= 0 {
			return nil, errSourceContract
		}
		return t.value, nil
	}
	if t.identifier {
		return nil, errSourceContract
	}
	if strings.EqualFold(t.value, "NULL") {
		return nil, nil
	}
	value := t.value
	if value == "+" || value == "-" {
		t, e = p.next()
		if e != nil || t.literal || t.identifier {
			return nil, errSourceContract
		}
		value += t.value
	}
	t, e = p.next()
	if e != nil {
		return nil, errSourceContract
	}
	if t.value == "." && !t.literal {
		value += "."
		t, e = p.next()
		if e != nil || t.literal || t.identifier {
			return nil, errSourceContract
		}
		value += t.value
		t, e = p.next()
		if e != nil {
			return nil, errSourceContract
		}
	}
	p.pushed = &t
	if !sourceNumber.MatchString(value) {
		return nil, errSourceContract
	}
	if strings.HasPrefix(kind, "int") || strings.HasPrefix(kind, "tinyint") || strings.HasPrefix(kind, "smallint") || strings.HasPrefix(kind, "mediumint") || strings.HasPrefix(kind, "bigint") || strings.HasPrefix(kind, "decimal") || strings.HasPrefix(kind, "float") || strings.HasPrefix(kind, "double") {
		// MySQL accepts + and leading zeroes; JSON numbers do not. Normalize without
		// converting source integer identities or currency through float64.
		value = strings.TrimPrefix(value, "+")
		var check json.Number
		if json.Unmarshal([]byte(value), &check) != nil {
			n, e := strconv.ParseInt(value, 10, 64)
			if e != nil {
				return nil, errSourceContract
			}
			value = strconv.FormatInt(n, 10)
		}
		return json.Number(value), nil
	}
	return value, nil
}

func extractionError(err error) string {
	if errors.Is(err, ErrInspectionLimit) {
		return "Backup melampaui batas ekstraksi yang didukung."
	}
	return fmt.Sprintf("Backup tidak memenuhi kontrak %s. Periksa struktur lengkap, kolom, dan nilai literal; data aktif tidak berubah.", extractionVersion)
}

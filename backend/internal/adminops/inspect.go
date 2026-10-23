// Package adminops contains bounded, read-only inspection of source backups.
package adminops

import (
	"bufio"
	"context"
	"errors"
	"io"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	inspectBufferSize    = 64 * 1024
	inspectMaxTables     = 512
	inspectMaxIdentifier = 128
	inspectPrefixTokens  = 24
)

var (
	ErrUnknownSQLFormat = errors.New("backup SQL MariaDB/HeidiSQL tidak dikenali")
	ErrMalformedSQL     = errors.New("backup SQL terpotong atau struktur teksnya tidak valid")
	ErrInspectionLimit  = errors.New("metadata backup SQL melebihi batas pemeriksaan")
)

// Inspection describes statements, not data rows or database consistency.
// In particular, recognized coverage never proves that a backup is complete.
type Inspection struct {
	Format           string           `json:"format"`
	TableCount       int              `json:"tableCount"`
	InsertStatements int              `json:"insertStatements"`
	DataTableCount   int              `json:"dataTableCount"`
	SchemaOnly       bool             `json:"schemaOnly"`
	Coverage         string           `json:"coverage"`
	Tables           []InspectedTable `json:"tables"`
	Warnings         []string         `json:"warnings"`
	Unsupported      []string         `json:"unsupported"`
}

type InspectedTable struct {
	Name             string `json:"name"`
	HasData          bool   `json:"hasData"`
	InsertStatements int    `json:"insertStatements"`
}

type inspectedTableState struct {
	InspectedTable
	created bool
}

type sqlToken struct {
	value      string
	identifier bool
	literal    bool
}

// InspectSQL reads a SQL dump without executing it or retaining values/SQL.
// Memory is bounded independently of statement/row size. Only a small statement
// prefix, table identifiers and fixed diagnostic codes survive inspection.
// Progress is processed bytes and is called at most once per 64 KiB, plus EOF.
func InspectSQL(ctx context.Context, input io.Reader, progress func(int64)) (Inspection, error) {
	result := Inspection{Format: "unknown", Coverage: "unknown", Tables: []InspectedTable{}, Warnings: []string{}, Unsupported: []string{}}
	lexer := sqlInspector{ctx: ctx, input: bufio.NewReaderSize(input, inspectBufferSize), progress: progress}
	tables := make(map[string]*inspectedTableState)
	unsupported := make(map[string]bool)
	statement := make([]sqlToken, 0, inspectPrefixTokens)
	flush := func() error {
		if len(statement) == 0 {
			return nil
		}
		defer func() { statement = statement[:0] }()
		word := func(i int, value string) bool {
			return i < len(statement) && !statement[i].identifier && strings.EqualFold(statement[i].value, value)
		}
		nameAt := func(i int) (string, bool) {
			if i >= len(statement) {
				return "", false
			}
			name := statement[i].value
			if !validSQLTableToken(statement[i]) {
				return "", false
			}
			if i+1 < len(statement) && statement[i+1].value == "." {
				if i+2 >= len(statement) || !validSQLTableToken(statement[i+2]) {
					return "", false
				}
				name = statement[i+2].value
			}
			return name, true
		}
		addTable := func(name string, created bool) error {
			table := tables[name]
			if table == nil {
				if len(tables) >= inspectMaxTables {
					return ErrInspectionLimit
				}
				table = &inspectedTableState{InspectedTable: InspectedTable{Name: name}}
				tables[name] = table
			}
			if created {
				table.created = true
			} else {
				table.HasData = true
				table.InsertStatements++
				result.InsertStatements++
			}
			return nil
		}
		switch {
		case word(0, "CREATE") && word(1, "TABLE"):
			i := 2
			if word(i, "IF") && word(i+1, "NOT") && word(i+2, "EXISTS") {
				i += 3
			}
			name, ok := nameAt(i)
			if !ok {
				return ErrMalformedSQL
			}
			return addTable(name, true)
		case word(0, "INSERT"):
			i := 1
			if word(i, "IGNORE") {
				i++
			}
			if !word(i, "INTO") {
				unsupported["insert_variant"] = true
				return nil
			}
			name, ok := nameAt(i + 1)
			if !ok {
				return ErrMalformedSQL
			}
			return addTable(name, false)
		case word(0, "CREATE"):
			if !word(1, "DATABASE") {
				unsupported["create_other"] = true
			}
		case word(0, "SET"), word(0, "USE"), word(0, "START"), word(0, "COMMIT"), word(0, "LOCK"), word(0, "UNLOCK"):
			// Ordinary dump metadata, never executed by this inspector.
		default:
			// Never put the user-controlled statement or literal into diagnostics.
			unsupported["other_statement"] = true
		}
		return nil
	}
	for {
		token, end, err := lexer.nextToken()
		if err != nil {
			if errors.Is(err, io.EOF) {
				if err = flush(); err != nil {
					return result, err
				}
				break
			}
			return result, err
		}
		if end {
			if err := flush(); err != nil {
				return result, err
			}
		} else if len(statement) < inspectPrefixTokens {
			statement = append(statement, token)
		}
	}
	if progress != nil {
		progress(lexer.bytes)
	}
	for _, table := range tables {
		if table.created {
			result.TableCount++
		}
		if table.HasData {
			result.DataTableCount++
		}
		result.Tables = append(result.Tables, table.InspectedTable)
	}
	sort.Slice(result.Tables, func(i, j int) bool { return result.Tables[i].Name < result.Tables[j].Name })
	for code := range unsupported {
		result.Unsupported = append(result.Unsupported, code)
	}
	sort.Strings(result.Unsupported)
	result.SchemaOnly = result.TableCount > 0 && result.InsertStatements == 0
	if !lexer.dumpMarker || result.TableCount == 0 {
		return result, ErrUnknownSQLFormat
	}
	result.Format = "recognized_mariadb_sql"
	// A recognizable dump is not evidence of full source coverage. A later
	// schema/data contract must compare table/column fingerprints and row totals.
	result.Warnings = append(result.Warnings, "Cakupan lengkap dan konsistensi baris belum dibuktikan; pemeriksaan ini tidak menjalankan SQL.")
	result.Warnings = append(result.Warnings, "Jumlah INSERT adalah jumlah pernyataan, bukan jumlah baris data.")
	if result.SchemaOnly {
		result.Coverage = "partial"
		result.Warnings = append(result.Warnings, "Hanya struktur ditemukan; backup ini tidak dapat memperbarui data layanan.")
	}
	if len(result.Unsupported) > 0 {
		result.Warnings = append(result.Warnings, "Ada jenis pernyataan di luar pemeriksaan struktur/data; diperlukan adapter dan validasi terpisah.")
	}
	return result, nil
}

type sqlInspector struct {
	ctx            context.Context
	input          *bufio.Reader
	progress       func(int64)
	bytes          int64
	nextProgress   int64
	dumpMarker     bool
	commentTail    string
	captureValues  bool
	strictComments bool
}

func (s *sqlInspector) read() (byte, error) {
	if s.bytes%4096 == 0 {
		if err := s.ctx.Err(); err != nil {
			return 0, err
		}
	}
	b, err := s.input.ReadByte()
	if err != nil {
		return 0, err
	}
	s.bytes++
	if b == 0 {
		return 0, ErrMalformedSQL
	}
	if s.progress != nil && s.bytes >= s.nextProgress+inspectBufferSize {
		s.progress(s.bytes)
		s.nextProgress = s.bytes
	}
	return b, nil
}

func (s *sqlInspector) peek() (byte, bool) {
	b, err := s.input.Peek(1)
	if err != nil {
		return 0, false
	}
	return b[0], true
}

func (s *sqlInspector) commentByte(b byte) {
	if s.dumpMarker {
		return
	}
	if b >= 'A' && b <= 'Z' {
		b += 'a' - 'A'
	}
	s.commentTail += string(b)
	if len(s.commentTail) > 16 {
		s.commentTail = s.commentTail[len(s.commentTail)-16:]
	}
	if strings.Contains(s.commentTail, "mariadb") || strings.Contains(s.commentTail, "heidisql") {
		s.dumpMarker = true
	}
}

func (s *sqlInspector) skipLineComment() error {
	s.commentTail = ""
	for {
		b, err := s.read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		s.commentByte(b)
		if b == '\n' {
			return nil
		}
	}
}

func (s *sqlInspector) skipBlockComment() error {
	s.commentTail = ""
	var conditional strings.Builder
	first := true
	versioned := false
	for {
		b, err := s.read()
		if errors.Is(err, io.EOF) {
			return ErrMalformedSQL
		}
		if err != nil {
			return err
		}
		s.commentByte(b)
		if b == '*' {
			if next, ok := s.peek(); ok && next == '/' {
				_, err = s.read()
				if err == nil && versioned && s.strictComments {
					err = validateDumpComment(conditional.String())
				}
				return err
			}
		}
		if first {
			versioned = b == '!'
			first = false
		}
		if versioned && s.strictComments {
			if conditional.Len() > 65536 {
				return ErrInspectionLimit
			}
			conditional.WriteByte(b)
		}
	}
}

func (s *sqlInspector) quoted(quote byte) (sqlToken, error) {
	identifier := quote == '`'
	var value strings.Builder
	for {
		b, err := s.read()
		if errors.Is(err, io.EOF) {
			return sqlToken{}, ErrMalformedSQL
		}
		if err != nil {
			return sqlToken{}, err
		}
		if b == '\\' {
			b, err = s.read()
			if errors.Is(err, io.EOF) {
				return sqlToken{}, ErrMalformedSQL
			}
			if err != nil {
				return sqlToken{}, err
			}
			if s.captureValues && !identifier {
				switch b {
				case '0':
					b = 0
				case 'b':
					b = '\b'
				case 'n':
					b = '\n'
				case 'r':
					b = '\r'
				case 't':
					b = '\t'
				case 'Z':
					b = 26
				}
			}
		} else if b == quote {
			if next, ok := s.peek(); ok && next == quote {
				_, err = s.read()
				if err != nil {
					return sqlToken{}, err
				}
			} else {
				if identifier {
					return sqlToken{value: value.String(), identifier: true}, nil
				}
				if s.captureValues {
					if !utf8.ValidString(value.String()) {
						return sqlToken{}, ErrMalformedSQL
					}
					return sqlToken{value: value.String(), literal: true}, nil
				}
				return sqlToken{value: "#value", identifier: true, literal: true}, nil
			}
		}
		if identifier || s.captureValues {
			limit := inspectMaxIdentifier
			if !identifier {
				limit = 2 << 20
			}
			if value.Len() >= limit {
				return sqlToken{}, ErrInspectionLimit
			}
			value.WriteByte(b)
		}
	}
}

func (s *sqlInspector) nextToken() (sqlToken, bool, error) {
	for {
		b, err := s.read()
		if err != nil {
			return sqlToken{}, false, err
		}
		if b <= ' ' {
			continue
		}
		// Optional UTF-8 BOM is accepted only at the beginning of the file.
		if b == 0xef && s.bytes == 1 {
			b2, err := s.read()
			if err != nil {
				return sqlToken{}, false, ErrMalformedSQL
			}
			b3, err := s.read()
			if err != nil {
				return sqlToken{}, false, ErrMalformedSQL
			}
			if b2 != 0xbb || b3 != 0xbf {
				return sqlToken{}, false, ErrMalformedSQL
			}
			continue
		}
		if b == '#' {
			if err := s.skipLineComment(); err != nil {
				return sqlToken{}, false, err
			}
			continue
		}
		if b == '-' {
			look, _ := s.input.Peek(2)
			if len(look) == 2 && look[0] == '-' && look[1] <= ' ' {
				if _, err := s.read(); err != nil {
					return sqlToken{}, false, err
				}
				if err := s.skipLineComment(); err != nil {
					return sqlToken{}, false, err
				}
				continue
			}
		}
		if b == '/' {
			if next, ok := s.peek(); ok && next == '*' {
				if _, err := s.read(); err != nil {
					return sqlToken{}, false, err
				}
				if err := s.skipBlockComment(); err != nil {
					return sqlToken{}, false, err
				}
				continue
			}
		}
		if b == ';' {
			return sqlToken{}, true, nil
		}
		if b == '\'' || b == '"' || b == '`' {
			token, err := s.quoted(b)
			return token, false, err
		}
		if isSQLWordByte(b) {
			var value strings.Builder
			value.WriteByte(b)
			for {
				next, ok := s.peek()
				if !ok || !isSQLWordByte(next) {
					break
				}
				if _, err := s.read(); err != nil {
					return sqlToken{}, false, err
				}
				if value.Len() < inspectMaxIdentifier+1 {
					value.WriteByte(next)
				}
			}
			return sqlToken{value: value.String()}, false, nil
		}
		return sqlToken{value: string(b)}, false, nil
	}
}

func isSQLWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || b == '$'
}

func validSQLIdentifier(value string) bool {
	if value == "" || len(value) > inspectMaxIdentifier {
		return false
	}
	for i := range len(value) {
		if !isSQLWordByte(value[i]) {
			return false
		}
	}
	return true
}

func validSQLTableToken(token sqlToken) bool {
	if token.literal {
		return false
	}
	if !token.identifier {
		return validSQLIdentifier(token.value)
	}
	// MariaDB quoted identifiers include names such as `waktu&frekuensi`.
	// They are metadata, never executable input. Keep their bounded printable
	// spelling while refusing literals and control/invalid UTF-8 characters.
	if token.value == "" || len(token.value) > inspectMaxIdentifier || !utf8.ValidString(token.value) {
		return false
	}
	for _, character := range token.value {
		if unicode.IsControl(character) {
			return false
		}
	}
	return true
}

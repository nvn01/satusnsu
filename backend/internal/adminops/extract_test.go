package adminops

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
)

func extractionFixture(t *testing.T, inserts string) string {
	t.Helper()
	catalog, e := sourceCatalog()
	if e != nil {
		t.Fatal(e)
	}
	var s strings.Builder
	s.WriteString("-- MariaDB HeidiSQL\n")
	for _, c := range catalog {
		s.WriteString("CREATE TABLE `" + c.Table + "` (")
		for i, col := range c.Columns {
			if i > 0 {
				s.WriteString(",")
			}
			s.WriteString("`" + col.Name + "` " + col.Type)
		}
		s.WriteString(");\n")
	}
	s.WriteString(inserts)
	return s.String()
}
func TestExtractSpartaContract(t *testing.T) {
	valid := "INSERT INTO acoustic (id_akustik,attr_name,attr_introduction,attr_link,attr_metode,attr_alat) VALUES (1,'a; b','new\\nline','https://example.test','it''s fine','0'),(2,NULL,'','','','');"
	t.Run("literal rows and null", func(t *testing.T) {
		var rows []extractedRow
		r, e := extractSparta(context.Background(), strings.NewReader(extractionFixture(t, valid)), func(v extractedRow) error { rows = append(rows, v); return nil }, nil)
		if e != nil {
			t.Fatal(e)
		}
		if r.Rows != 2 || r.IncludedRows != 2 || len(rows) != 2 || len(r.Tables) != 95 {
			t.Fatalf("unexpected extraction %#v", r)
		}
		var d map[string]any
		if e = json.Unmarshal(rows[0].Data, &d); e != nil {
			t.Fatal(e)
		}
		if d["attr_name"] != "a; b" || d["attr_introduction"] != "new\nline" || d["attr_metode"] != "it's fine" {
			t.Fatalf("escaped data mismatch")
		}
		if string(rows[1].Data) == "" {
			t.Fatal("missing row")
		}
	})
	for name, body := range map[string]string{
		"expression":       "INSERT INTO acoustic (id_akustik,attr_name,attr_introduction,attr_link,attr_metode,attr_alat) VALUES (1,LOAD_FILE('/private'),'','','','');",
		"routine":          "CREATE PROCEDURE x() SELECT 1;",
		"conditional data": "/*!50000 INSERT INTO acoustic VALUES(1) */;",
		"sql mode":         "/*!50000 SET SQL_MODE='NO_BACKSLASH_ESCAPES' */;",
		"client command":   "SOURCE /private/file;",
		"truncated":        strings.TrimSuffix(valid, ";"),
		"schema only":      "",
	} {
		t.Run(name, func(t *testing.T) {
			_, e := extractSparta(context.Background(), strings.NewReader(extractionFixture(t, body)), func(extractedRow) error { return nil }, nil)
			if e == nil {
				t.Fatal("unsafe/incomplete input accepted")
			}
		})
	}
	t.Run("changed columns", func(t *testing.T) {
		source := strings.Replace(extractionFixture(t, valid), "`attr_name`", "`unknown`", 1)
		_, e := extractSparta(context.Background(), strings.NewReader(source), func(extractedRow) error { return nil }, nil)
		if e == nil {
			t.Fatal("column change accepted")
		}
	})
	t.Run("changed type width", func(t *testing.T) {
		source := strings.Replace(extractionFixture(t, valid), "varchar(100)", "varchar(101)", 1)
		_, e := extractSparta(context.Background(), strings.NewReader(source), func(extractedRow) error { return nil }, nil)
		if e == nil {
			t.Fatal("type change accepted")
		}
	})
	t.Run("partial coverage", func(t *testing.T) {
		_, e := extractSparta(context.Background(), strings.NewReader("-- MariaDB\nCREATE TABLE x(id int);"), func(extractedRow) error { return nil }, nil)
		if e == nil {
			t.Fatal("partial structure accepted")
		}
	})
	t.Run("context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, e := extractSparta(ctx, strings.NewReader(extractionFixture(t, valid)), func(extractedRow) error { return nil }, nil)
		if e == nil {
			t.Fatal("cancel ignored")
		}
	})
}
func TestExtractRealSpartaFixture(t *testing.T) {
	path := os.Getenv("SPARTA_SQL_INSPECTION_FIXTURE")
	if path == "" {
		t.Skip("private fixture not configured")
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	seen := map[string]map[int32]bool{}
	count := 0
	golden := map[string][32]byte{}
	ordinalTables := map[string]bool{}
	ordinalHashes := map[[32]byte]int{}
	catalog, _ := sourceCatalog()
	for _, table := range catalog {
		if table.IdentityKind == "snapshot_ordinal" {
			ordinalTables[table.Table] = true
		}
	}
	if baseline := os.Getenv("SPARTA_CSV_BASELINE"); baseline != "" {
		csvFile, e := os.Open(baseline)
		if e != nil {
			t.Fatal(e)
		}
		defer csvFile.Close()
		reader := csv.NewReader(csvFile)
		for {
			row, e := reader.Read()
			if e == io.EOF {
				break
			}
			if e != nil || len(row) != 3 {
				t.Fatal("invalid private golden fixture")
			}
			hash := goldenSemanticHash(t, []byte(row[2]))
			if ordinalTables[row[0]] {
				ordinalHashes[hash]++
			} else {
				golden[row[0]+":"+row[1]] = hash
			}
		}
	}
	report, e := extractSparta(context.Background(), f, func(v extractedRow) error {
		if seen[v.Table] == nil {
			seen[v.Table] = map[int32]bool{}
		}
		if seen[v.Table][v.Key] {
			t.Fatalf("duplicate source identity %s/%d", v.Table, v.Key)
		}
		seen[v.Table][v.Key] = true
		var d map[string]any
		if e := json.Unmarshal(v.Data, &d); e != nil {
			t.Fatal(e)
		}
		for _, k := range []string{"attr_password", "attr_password_bcrypt", "attr_bank", "attr_bankaccount", "last_login", "login_count", "last_password_change"} {
			if _, ok := d[k]; ok {
				t.Fatalf("excluded field %s", k)
			}
		}
		// Golden values are never printed; compare complete normalized JSON hashes.
		if len(golden) > 0 {
			key := v.Table + ":" + strconv.Itoa(int(v.Key))
			want, exists := golden[key]
			hash := goldenSemanticHash(t, v.Data)
			if ordinalTables[v.Table] {
				if ordinalHashes[hash] < 1 {
					t.Fatalf("private ordinal content mismatch %s; values withheld", v.Table)
				}
				ordinalHashes[hash]--
			} else if !exists || hash != want {
				t.Fatalf("private golden row mismatch %s; changed fields %s; values withheld", key, goldenMismatchFields(os.Getenv("SPARTA_CSV_BASELINE"), key, v.Data))
			}
		}
		count++
		return nil
	}, nil)
	if e != nil {
		t.Fatalf("extraction failed after %d allowed rows: %v", count, e)
	}
	if count != 143159 || report.IncludedRows != 143159 || report.Rows != 145725 || len(report.Tables) != 95 {
		t.Fatalf("fixture mismatch: total %d included %d tables %d", report.Rows, count, len(report.Tables))
	}
}
func goldenSemanticHash(t *testing.T, raw []byte) [32]byte {
	t.Helper()
	data := map[string]any{}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	if decoder.Decode(&data) != nil {
		t.Fatal("invalid private comparison JSON")
	}
	for field, value := range data {
		if number, ok := value.(json.Number); ok {
			r, valid := new(big.Rat).SetString(string(number))
			if !valid {
				t.Fatal("invalid source number")
			}
			data[field] = struct {
				Number string `json:"number"`
			}{r.RatString()}
		}
	}
	canonical, e := json.Marshal(data)
	if e != nil {
		t.Fatal(e)
	}
	return sha256.Sum256(canonical)
}
func goldenMismatchFields(path, key string, actual []byte) string {
	f, e := os.Open(path)
	if e != nil {
		return "unavailable"
	}
	defer f.Close()
	reader := csv.NewReader(f)
	for {
		row, e := reader.Read()
		if e != nil {
			return "missing key"
		}
		if len(row) != 3 || row[0]+":"+row[1] != key {
			continue
		}
		before, after := map[string]any{}, map[string]any{}
		decode := func(raw []byte, target *map[string]any) {
			d := json.NewDecoder(strings.NewReader(string(raw)))
			d.UseNumber()
			_ = d.Decode(target)
		}
		decode([]byte(row[2]), &before)
		decode(actual, &after)
		fields := []string{}
		for name, a := range after {
			b := before[name]
			aj, _ := json.Marshal(a)
			bj, _ := json.Marshal(b)
			if string(aj) != string(bj) {
				fields = append(fields, name+" ("+strconv.Itoa(len(bj))+"/"+strconv.Itoa(len(aj))+" bytes)")
			}
		}
		return strings.Join(fields, ",")
	}
}

package adminops

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestInspectSQLCountsStatementsWithoutRetainingValues(t *testing.T) {
	source := "-- Server version: 10.5.8-MariaDB\n" +
		"CREATE TABLE IF NOT EXISTS `tb_order` (`id` int, `value` text);\n" +
		"CREATE TABLE `tb_empty` (`id` int);\n" +
		"INSERT INTO `tb_order` VALUES (1, 'private person; CREATE TABLE `fake1`(id int);'),\n" +
		"(2, 'INSERT INTO `fake2` VALUES (42);');\n" +
		"INSERT INTO `tb_order` VALUES (3, 'another private value');\n"
	got, err := InspectSQL(context.Background(), strings.NewReader(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Format != "recognized_mariadb_sql" || got.TableCount != 2 || got.DataTableCount != 1 || got.InsertStatements != 2 || got.SchemaOnly {
		t.Fatalf("unexpected inspection: %+v", got)
	}
	if got.Coverage != "unknown" {
		t.Fatalf("inspection must not claim complete coverage: %s", got.Coverage)
	}
	want := []InspectedTable{{Name: "tb_empty"}, {Name: "tb_order", HasData: true, InsertStatements: 2}}
	if !reflect.DeepEqual(got.Tables, want) {
		t.Fatalf("tables: got %+v, want %+v", got.Tables, want)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{"private person", "another private value", "fake1", "fake2"} {
		if strings.Contains(string(encoded), private) {
			t.Fatalf("inspection leaked SQL content: %s", private)
		}
	}
}

func TestInspectSQLLexicalBoundaries(t *testing.T) {
	source := "\xef\xbb\xbf# HeidiSQL backup\n" +
		"/* CREATE TABLE `commented` (id int); */\n" +
		"/*!40000 ALTER TABLE `tb_a` DISABLE KEYS */;\n" +
		"create /* comment between words */ table if not exists `db_sparta`.`tb_a` (id int, value text);\n" +
		"insert into `db_sparta`.`tb_a` values (1, 'quoted\\' quote; CREATE TABLE fake1(x int);'),\n" +
		"(2, 'doubled '' quote; INSERT INTO fake2 VALUES (1);'),\n" +
		"(3, \"double\\\" quote; CREATE TABLE fake3(x int);\"),\n" +
		"(4, 'actual\nnewlines with -- comment text and /* comment */');\n" +
		"-- INSERT INTO `fake4` VALUES (1);\n" +
		"CREATE TABLE db_sparta.tb_b (id int);\n" +
		"INSERT IGNORE INTO db_sparta.tb_b VALUES (1);"
	got, err := InspectSQL(context.Background(), strings.NewReader(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.TableCount != 2 || got.DataTableCount != 2 || got.InsertStatements != 2 || len(got.Unsupported) != 0 {
		t.Fatalf("unexpected inspection: %+v", got)
	}
	if got.Tables[0].Name != "tb_a" || got.Tables[1].Name != "tb_b" {
		t.Fatalf("unexpected names: %+v", got.Tables)
	}
}

func TestInspectSQLSchemaOnlyAndUnknown(t *testing.T) {
	got, err := InspectSQL(context.Background(), strings.NewReader("-- MariaDB\nCREATE TABLE x (id int);"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !got.SchemaOnly || got.Coverage != "partial" || got.InsertStatements != 0 {
		t.Fatalf("schema-only: %+v", got)
	}
	for _, source := range []string{
		"CREATE TABLE x (id int);",
		"-- MariaDB\nSELECT 'CREATE TABLE x (id int);';",
		"-- header\nSELECT 'MariaDB'; CREATE TABLE x (id int);",
		"-- MariaDB\n-- CREATE TABLE x (id int);\n",
	} {
		if _, err := InspectSQL(context.Background(), strings.NewReader(source), nil); !errors.Is(err, ErrUnknownSQLFormat) {
			t.Fatalf("expected unknown format, got %v", err)
		}
	}
}

func TestInspectSQLQuotedTableNamesAndLiteralDistinction(t *testing.T) {
	// The verified SPARTA backup ends with this legitimate quoted table name.
	source := "-- MariaDB\nCREATE TABLE IF NOT EXISTS `waktu&frekuensi` (`id` int);" +
		"INSERT INTO `db_sparta`.`waktu&frekuensi` VALUES (1);"
	got, err := InspectSQL(context.Background(), strings.NewReader(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []InspectedTable{{Name: "waktu&frekuensi", HasData: true, InsertStatements: 1}}
	if got.TableCount != 1 || got.InsertStatements != 1 || !reflect.DeepEqual(got.Tables, want) {
		t.Fatalf("quoted table inspection: %+v", got)
	}
	for _, malformed := range []string{
		"-- MariaDB\nCREATE TABLE 'private value' (id int);",
		"-- MariaDB\nCREATE TABLE x (id int); INSERT INTO 'private value' VALUES (1);",
		"-- MariaDB\nCREATE TABLE `x\ncontrol` (id int);",
	} {
		_, err := InspectSQL(context.Background(), strings.NewReader(malformed), nil)
		if !errors.Is(err, ErrMalformedSQL) {
			t.Fatalf("expected malformed table identifier, got %v", err)
		}
	}
}

func TestInspectSQLRejectsTruncatedAndOversizedMetadata(t *testing.T) {
	for _, source := range []string{
		"-- MariaDB\nCREATE TABLE x (id int); INSERT INTO x VALUES ('secret",
		"-- MariaDB\nCREATE TABLE x (id int); /* unfinished secret",
		"-- MariaDB\nCREATE TABLE `unfinished secret",
		"-- MariaDB\nCREATE TABLE x (id int); INSERT INTO x VALUES ('trailing\\",
		"-- MariaDB\nCREATE TABLE x (id int);\x00",
	} {
		_, err := InspectSQL(context.Background(), strings.NewReader(source), nil)
		if !errors.Is(err, ErrMalformedSQL) {
			t.Fatalf("expected malformed SQL, got %v", err)
		}
		if strings.Contains(err.Error(), "secret") {
			t.Fatal("error leaked SQL values")
		}
	}
	_, err := InspectSQL(context.Background(), strings.NewReader("-- MariaDB\nCREATE TABLE `"+strings.Repeat("a", inspectMaxIdentifier+1)+"` (id int);"), nil)
	if !errors.Is(err, ErrInspectionLimit) {
		t.Fatalf("expected metadata limit, got %v", err)
	}
}

func TestInspectSQLUnsupportedStatementMetadataIsSanitized(t *testing.T) {
	source := "-- MariaDB\nCREATE TABLE x (id int); DROP TABLE private_table; CALL private_procedure('private value');"
	got, err := InspectSQL(context.Background(), strings.NewReader(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Unsupported, []string{"other_statement"}) {
		t.Fatalf("unexpected unsupported: %+v", got.Unsupported)
	}
	encoded, _ := json.Marshal(got)
	if strings.Contains(string(encoded), "private") {
		t.Fatal("diagnostics leaked statements")
	}
}

func TestInspectSQLContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := InspectSQL(ctx, strings.NewReader("-- MariaDB\nCREATE TABLE x (id int);"), nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	source := io.MultiReader(strings.NewReader("-- MariaDB\nCREATE TABLE x (value text); INSERT INTO x VALUES ('"), io.LimitReader(repeatedSQLByte('x'), 8*1024*1024), strings.NewReader("');"))
	_, err := InspectSQL(ctx, source, func(bytes int64) {
		if bytes >= inspectBufferSize {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected mid-stream cancellation, got %v", err)
	}
}

func TestInspectSQLStreamsLargeStatementsAndReportsBytes(t *testing.T) {
	const payloadSize = 8 * 1024 * 1024
	prefix := "-- MariaDB\nCREATE TABLE x (value text); INSERT INTO x VALUES ('"
	suffix := "'); INSERT INTO x VALUES ('last');"
	source := io.MultiReader(strings.NewReader(prefix), io.LimitReader(repeatedSQLByte('x'), payloadSize), strings.NewReader(suffix))
	var last int64
	var callbacks int
	got, err := InspectSQL(context.Background(), source, func(bytes int64) {
		if bytes < last {
			t.Fatalf("progress went backwards: %d < %d", bytes, last)
		}
		last = bytes
		callbacks++
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.InsertStatements != 2 || got.TableCount != 1 {
		t.Fatalf("unexpected inspection: %+v", got)
	}
	if last != int64(len(prefix)+payloadSize+len(suffix)) {
		t.Fatalf("unexpected processed bytes: %d", last)
	}
	if callbacks > payloadSize/inspectBufferSize+3 {
		t.Fatalf("excessive progress callbacks: %d", callbacks)
	}
	encoded, _ := json.Marshal(got)
	if len(encoded) > 4096 {
		t.Fatalf("output grew with SQL statement: %d", len(encoded))
	}
}

func TestInspectSQLRealFixture(t *testing.T) {
	// Set only in a private fixture environment; the dump never enters Git.
	path := os.Getenv("SPARTA_SQL_INSPECTION_FIXTURE")
	if path == "" {
		t.Skip("private SPARTA fixture not supplied")
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	got, err := InspectSQL(context.Background(), file, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.TableCount != 95 || got.DataTableCount != 89 || got.InsertStatements != 135 || got.SchemaOnly {
		t.Fatalf("fixture contract changed: %+v", got)
	}
}

type repeatedSQLByte byte

func (b repeatedSQLByte) Read(target []byte) (int, error) {
	for i := range target {
		target[i] = byte(b)
	}
	return len(target), nil
}

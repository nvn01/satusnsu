package adminops

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

const reconciliationVersion = "sparta-v1-v2-reconciliation-v1"
const v1RequestTable = "tb_pendaftarankalibrasi"
const v1ExtraCertificateTable = "tb_pendaftarankalibrasi_sertifikat"

// The catalog describes the 128-table export. Only the fields used in
// reconciliation are retained, and their source keys never pass through float64.
//
//go:embed sparta_v2_catalog.json
var v2CatalogBytes []byte

type previewTable struct {
	key     string
	columns []string
}

var v1PreviewTables = map[string]previewTable{
	v1RequestTable: {"id_pendaftarankalibrasi", []string{"id_pendaftarankalibrasi", "attr_noorder", "attr_urut", "attr_nosertifikat", "attr_tanggal_daftar", "attr_pengesahan", "attr_status_detail", "attr_tipe_lab"}},
}

var v2PreviewTables = map[string]previewTable{
	"kalibrasi":             {"id", []string{"id", "no_order", "tgl_pendaftaran", "alat_id", "status_tracking_id"}},
	"kalibrasi_sertifikat":  {"kalibrasi_id", []string{"kalibrasi_id", "no_sertifikat"}},
	"kalibrasi_pelaksanaan": {"kalibrasi_id", []string{"kalibrasi_id", "tgl_terima_lab", "tgl_ukur_mulai", "tgl_ukur_selesai", "tgl_laporan_selesai", "tgl_penyeliaan", "tgl_draft_sertifikat", "tgl_verifikasi", "tgl_persetujuan", "tgl_pengesahan"}},
	"kalibrasi_monitoring":  {"id", []string{"id", "kalibrasi_id", "standar_layanan_id", "target", "realisasi", "status"}},
	"standar_layanan":       {"id", []string{"id", "standar_layanan", "hari"}},
	"status_tracking":       {"id", []string{"id", "status_upk", "status_kalab"}},
	"alat":                  {"id", []string{"id", "jenis_layanan_id"}},
	"jenis_layanan":         {"id", []string{"id", "slug", "direktorat_id"}},
	"direktorat":            {"id", []string{"id", "alias"}},
}

func previewContracts(contracts []sourceContract, selected map[string]previewTable) ([]sourceContract, error) {
	matched := 0
	for i := range contracts {
		c := &contracts[i]
		c.Decision, c.IdentityKind, c.IdentityColumn = "excluded", "excluded", nil
		c.ImportedColumns, c.ExcludedColumns = nil, nil
		if spec, ok := selected[c.Table]; ok {
			for _, field := range spec.columns {
				found := false
				for _, col := range c.Columns {
					found = found || col.Name == field
				}
				if !found {
					return nil, errSourceContract
				}
			}
			c.Decision, c.IdentityKind, c.ImportedColumns = "included", "snapshot_ordinal", spec.columns
			matched++
		}
	}
	if matched != len(selected) {
		return nil, errSourceContract
	}
	return contracts, nil
}

func reconciliationV1Catalog(tableCount int) ([]sourceContract, error) {
	contracts, err := sourceCatalog()
	if err != nil {
		return nil, err
	}
	if tableCount == 96 {
		contracts = append(contracts, sourceContract{Table: v1ExtraCertificateTable, Columns: []sourceColumn{
			{Name: "id", Type: "int(11)"}, {Name: "id_pendaftarankalibrasi", Type: "int(11)"},
			{Name: "attr_nosertifikat", Type: "varchar(100)"}, {Name: "source", Type: "varchar(10)"}, {Name: "last_update", Type: "datetime"},
		}})
	} else if tableCount != 95 {
		return nil, errSourceContract
	}
	return previewContracts(contracts, v1PreviewTables)
}

func reconciliationV2Catalog() ([]sourceContract, error) {
	var shapes []struct {
		Table   string      `json:"table"`
		Columns [][2]string `json:"columns"`
	}
	if err := json.Unmarshal(v2CatalogBytes, &shapes); err != nil || len(shapes) != 128 {
		return nil, errSourceContract
	}
	contracts := make([]sourceContract, 0, len(shapes))
	for _, shape := range shapes {
		columns := make([]sourceColumn, 0, len(shape.Columns))
		for _, pair := range shape.Columns {
			columns = append(columns, sourceColumn{Name: pair[0], Type: pair[1]})
		}
		contracts = append(contracts, sourceContract{Table: shape.Table, Columns: columns})
	}
	return previewContracts(contracts, v2PreviewTables)
}

type sourceValues map[string]json.RawMessage
type previewSourceRows map[string]map[string]sourceValues

func (row sourceValues) text(field string) string {
	raw := row[field]
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	if raw[0] != '"' {
		return string(raw)
	}
	var value string
	_ = json.Unmarshal(raw, &value)
	return strings.TrimSpace(value)
}

func (row sourceValues) key(field string) string {
	value, err := strconv.ParseUint(row.text(field), 10, 64)
	if err != nil || value == 0 {
		return ""
	}
	return strconv.FormatUint(value, 10)
}

func (row sourceValues) day(field string) string {
	value := row.text(field)
	if len(value) < 10 {
		return ""
	}
	day, err := time.Parse(time.DateOnly, value[:10])
	if err != nil || day.Year() < 1900 || day.Year() >= 2100 {
		return ""
	}
	return value[:10]
}

func previewText(value string, limit int) string {
	switch strings.ToLower(value) {
	case "", "-", "0", "null", "none":
		return ""
	}
	if len(value) > limit {
		return ""
	}
	return value
}

type previewBackup struct {
	ID         string `json:"uploadId"`
	Name       string `json:"name"`
	Checksum   string `json:"checksum"`
	Tables     int    `json:"tables"`
	storageKey string
}

func (h *Handler) readReconciliationBackup(ctx context.Context, backup previewBackup, contracts []sourceContract, selected map[string]previewTable) (previewSourceRows, extractionReport, error) {
	path, err := h.privatePath(backup.storageKey)
	if err != nil {
		return nil, extractionReport{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, extractionReport{}, err
	}
	defer file.Close()
	digest := sha256.New()
	rows := make(previewSourceRows, len(selected))
	for table := range selected {
		rows[table] = make(map[string]sourceValues)
	}
	report, err := extractWithCatalog(ctx, io.TeeReader(file, digest), reconciliationVersion, contracts, func(row extractedRow) error {
		var fields sourceValues
		if err := json.Unmarshal(row.Data, &fields); err != nil {
			return err
		}
		key := fields.key(selected[row.Table].key)
		if key == "" || rows[row.Table][key] != nil {
			return fmt.Errorf("%w: identity in %s", errSourceContract, row.Table)
		}
		rows[row.Table][key] = fields
		return nil
	}, nil)
	if err == nil && hex.EncodeToString(digest.Sum(nil)) != backup.Checksum {
		err = errSourceContract
	}
	if err != nil {
		return nil, report, err
	}
	return rows, report, nil
}

package adminops

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

const reconciliationVersion = "sparta-v1-v2-reconciliation-v1"
const combinedSourceVersion = "sparta-v1-v2-publication-v2"
const v2UpdateVersion = "sparta-v2-update-v2"
const v1RequestTable = "tb_pendaftarankalibrasi"
const v1ExtraCertificateTable = "tb_pendaftarankalibrasi_sertifikat"
const v2StagePrefix = "v2/"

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

func v2PublicationTables() map[string]previewTable {
	tables := maps.Clone(v2PreviewTables)
	for name, columns := range map[string][]string{
		"kalibrasi":             {"is_internal", "tempat_kalibrasi", "catatan_tambahan"},
		"kalibrasi_pelaksanaan": {"tgl_konfirmasi_pendaftaran", "tgl_terima_upk", "tgl_target_selesai", "tgl_keluar_lab", "tgl_serah_alat"},
		"kalibrasi_monitoring":  {"user_id", "created_at", "updated_at"},
		"standar_layanan":       {"created_at", "updated_at"},
		"status_tracking":       {"status_pelaksana", "status_penyelia", "status_direktur"},
	} {
		table := tables[name]
		table.columns = append(slices.Clone(table.columns), columns...)
		tables[name] = table
	}
	tables["kalibrasi_riwayat_ubah_target"] = previewTable{"id", []string{
		"id", "kalibrasi_id", "tgl_perubahan", "tgl_lama", "tgl_baru", "ket_ubah", "status_persetujuan", "diproses_pada",
	}}
	for name, spec := range map[string]previewTable{
		"kalibrasi_parameter": {"id", []string{"id", "kalibrasi_id", "tarif_v4_id", "satuan", "harga", "qty", "total"}},
		"tarif_v4":            {"id", []string{"id", "nama", "satuan", "tarif_v3_id"}},
		"tarif_v3":            {"id", []string{"id", "nama", "tarif_v2_id"}},
		"tarif_v2":            {"id", []string{"id", "nama", "tarif_v1_id"}},
		"tarif_v1":            {"id", []string{"id", "nama"}},
		"alat_tarif_v4":       {"id", []string{"id", "alat_id", "tarif_v4_id"}},
		"kalibrasi_alat":      {"kalibrasi_id", []string{"kalibrasi_id", "master_pemilik_alat_id", "master_data_alat_id", "nama_pemilik_alat", "alamat_pemilik_alat", "jenis_instansi_pemilik", "propinsi_id", "kota_id"}},
		"master_pemilik_alat": {"id", []string{"id", "nama_pemilik_alat", "alamat_pemilik_alat", "jenis_instansi_pemilik", "propinsi_id", "kota_id"}},
		"master_data_alat":    {"id", []string{"id", "alat_id", "merk_alat", "tipe_alat", "nomor_seri"}},
		"propinsi":            {"id", []string{"id", "propinsi", "map_id"}},
		"kota":                {"id", []string{"id", "kota", "propinsi_id"}},
	} {
		tables[name] = spec
	}
	instrument := tables["alat"]
	instrument.columns = append(slices.Clone(instrument.columns), "nama")
	tables["alat"] = instrument
	return tables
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

func expandedV1Catalog(tableCount int) ([]sourceContract, error) {
	contracts, err := sourceCatalog()
	if err != nil {
		return nil, err
	}
	if tableCount == 96 {
		key := "id"
		contracts = append(contracts, sourceContract{
			Table: v1ExtraCertificateTable, Category: "sertifikat", Decision: "included",
			IdentityKind: "source_key", IdentityColumn: &key,
			Columns: []sourceColumn{
				{Name: "id", Type: "int(11)"}, {Name: "id_pendaftarankalibrasi", Type: "int(11)"},
				{Name: "attr_nosertifikat", Type: "varchar(100)"}, {Name: "source", Type: "varchar(10)"}, {Name: "last_update", Type: "datetime"},
			},
			ImportedColumns: []string{"id", "id_pendaftarankalibrasi", "attr_nosertifikat", "source", "last_update"},
		})
	} else if tableCount != 95 {
		return nil, errSourceContract
	}
	return contracts, nil
}

func reconciliationV1Catalog(tableCount int) ([]sourceContract, error) {
	contracts, err := expandedV1Catalog(tableCount)
	if err != nil {
		return nil, err
	}
	return previewContracts(contracts, v1PreviewTables)
}

func reconciliationV2Catalog() ([]sourceContract, error) {
	return selectedV2Catalog(v2PreviewTables)
}

func selectedV2Catalog(selected map[string]previewTable) ([]sourceContract, error) {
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
	contracts, err := previewContracts(contracts, selected)
	if err != nil {
		return nil, err
	}
	for i := range contracts {
		contract := &contracts[i]
		contract.Category = "di_luar_kontrak"
		if contract.Decision == "included" {
			contract.Category = "referensi"
			if strings.HasPrefix(contract.Table, "kalibrasi") {
				contract.Category = "kalibrasi"
			}
		}
		for _, column := range contract.Columns {
			if !slices.Contains(contract.ImportedColumns, column.Name) {
				contract.ExcludedColumns = append(contract.ExcludedColumns, column.Name)
			}
		}
	}
	return contracts, nil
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
	ID               string `json:"uploadId,omitempty"`
	PublishedBatchID string `json:"publishedBatchId,omitempty"`
	Name             string `json:"name"`
	Checksum         string `json:"checksum"`
	Tables           int    `json:"tables"`
	storageKey       string
}

func (h *Handler) extractBackup(ctx context.Context, backup previewBackup, version string, contracts []sourceContract, emit func(extractedRow) error) (extractionReport, error) {
	path, err := h.privatePath(backup.storageKey)
	if err != nil {
		return extractionReport{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return extractionReport{}, err
	}
	defer file.Close()
	digest := sha256.New()
	report, err := extractWithCatalog(ctx, io.TeeReader(file, digest), version, contracts, emit, nil)
	if err == nil && hex.EncodeToString(digest.Sum(nil)) != backup.Checksum {
		err = errSourceContract
	}
	return report, err
}

func collectSourceRow(rows map[string]sourceValues, row extractedRow, keyColumn string) error {
	var fields sourceValues
	if err := json.Unmarshal(row.Data, &fields); err != nil {
		return err
	}
	key := fields.key(keyColumn)
	if key == "" || rows[key] != nil {
		return fmt.Errorf("%w: identity in %s", errSourceContract, row.Table)
	}
	rows[key] = fields
	return nil
}

func (h *Handler) readReconciliationBackup(ctx context.Context, backup previewBackup, contracts []sourceContract, selected map[string]previewTable) (previewSourceRows, extractionReport, error) {
	rows := make(previewSourceRows, len(selected))
	for table := range selected {
		rows[table] = make(map[string]sourceValues)
	}
	report, err := h.extractBackup(ctx, backup, reconciliationVersion, contracts, func(row extractedRow) error {
		return collectSourceRow(rows[row.Table], row, selected[row.Table].key)
	})
	if err != nil {
		return nil, report, err
	}
	return rows, report, nil
}

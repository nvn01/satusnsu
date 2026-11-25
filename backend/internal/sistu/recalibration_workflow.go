package sistu

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

var externalCalibrationStages = []string{"UNKNOWN", "PLANNING", "QUOTATION", "OUTBOUND_SHIPPING", "CALIBRATION", "CALIBRATION_COMPLETE", "CERTIFICATE_ISSUED", "RETURN_SHIPPING", "RECEIVED_LAB"}

// Process observations are explicit PIC entries. They never reclassify an
// imported state, amount, provider, source date or historical calibration.
type externalCalibration struct {
	Stage             string                     `json:"stage"`
	Dates             externalCalibrationDates   `json:"dates"`
	Costs             externalCalibrationCosts   `json:"costs"`
	OutboundForwarder string                     `json:"outboundForwarder"`
	ReturnForwarder   string                     `json:"returnForwarder"`
	Proofs            []externalCalibrationProof `json:"proofs,omitempty"`
}

type externalCalibrationDates struct {
	Planning            string `json:"planning"`
	Quotation           string `json:"quotation"`
	OutboundShipping    string `json:"outboundShipping"`
	Calibration         string `json:"calibration"`
	CalibrationComplete string `json:"calibrationComplete"`
	CertificateIssued   string `json:"certificateIssued"`
	ReturnShipping      string `json:"returnShipping"`
	ReceivedLab         string `json:"receivedLab"`
}

func (v externalCalibrationDates) ordered() []string {
	return []string{v.Planning, v.Quotation, v.OutboundShipping, v.Calibration, v.CalibrationComplete, v.CertificateIssued, v.ReturnShipping, v.ReceivedLab}
}

type externalCalibrationCosts struct {
	Estimate         *int64 `json:"estimate"`
	Quotation        *int64 `json:"quotation"`
	Calibration      *int64 `json:"calibration"`
	OutboundShipping *int64 `json:"outboundShipping"`
	ReturnShipping   *int64 `json:"returnShipping"`
}

type externalCalibrationProof struct {
	Purpose           string `json:"purpose"`
	DocumentVersionID string `json:"documentVersionId"`
	Section           string `json:"section,omitempty"`
}

type externalCalibrationEvidence struct {
	externalCalibrationProof
	Target EvidenceOption `json:"target"`
}

type externalCalibrationTotals struct {
	Shipping *int64 `json:"shipping"`
	Actual   *int64 `json:"actual"`
}

func (v *externalCalibration) validate() error {
	// An explicit empty object is an audited reset. Omission/null instead
	// preserves the previous optional process in maintenanceStore.
	if v.Stage == "" {
		v.Stage = "UNKNOWN"
	}
	if !slices.Contains(externalCalibrationStages, v.Stage) || !text(v.OutboundForwarder, 240, false) || !text(v.ReturnForwarder, 240, false) || len(v.Proofs) > 20 {
		return fail(400, "Tahap, ekspedisi, atau jumlah bukti kalibrasi eksternal tidak valid")
	}
	previous := ""
	for _, day := range v.Dates.ordered() {
		if !dateValid(day, 0) || day != "" && (day < "1900-01-01" || day > "2200-12-31" || previous > day) {
			return fail(400, "Tanggal proses yang diketahui harus valid dan berurutan; tanggal yang belum diketahui boleh kosong")
		}
		if day != "" {
			previous = day
		}
	}
	for _, amount := range []*int64{v.Costs.Estimate, v.Costs.Quotation, v.Costs.Calibration, v.Costs.OutboundShipping, v.Costs.ReturnShipping} {
		if amount != nil && (*amount < 0 || *amount > 1000000000000000) {
			return fail(400, "Setiap biaya proses harus rupiah bulat antara 0 dan 1.000.000.000.000.000, atau belum diketahui")
		}
	}
	seen := map[string]bool{}
	for _, proof := range v.Proofs {
		key := proof.Purpose + ":" + strings.ToLower(proof.DocumentVersionID)
		if !slices.Contains([]string{"QUOTATION", "CERTIFICATE"}, proof.Purpose) || !uuidPattern.MatchString(proof.DocumentVersionID) || !text(proof.Section, 2000, false) || seen[key] {
			return fail(400, "Bukti proses harus versi dokumen penawaran atau sertifikat yang unik")
		}
		seen[key] = true
	}
	return nil
}

func (v externalCalibrationCosts) totals() externalCalibrationTotals {
	sumKnown := func(amounts ...*int64) *int64 {
		var sum int64
		for _, amount := range amounts {
			if amount == nil {
				return nil
			}
			sum += *amount
		}
		return &sum
	}
	return externalCalibrationTotals{Shipping: sumKnown(v.OutboundShipping, v.ReturnShipping), Actual: sumKnown(v.Calibration, v.OutboundShipping, v.ReturnShipping)}
}

func (v maintenanceRecord) MarshalJSON() ([]byte, error) {
	type record maintenanceRecord
	var totals *externalCalibrationTotals
	if v.Data.ExternalCalibration != nil {
		value := v.Data.ExternalCalibration.Costs.totals()
		totals = &value
	}
	return json.Marshal(struct {
		record
		ExternalTotals *externalCalibrationTotals `json:"externalTotals,omitempty"`
	}{record: record(v), ExternalTotals: totals})
}

// Resolve IDs under the same laboratory and row lock as the revision. Titles,
// source URLs and checksums are authoritative server snapshots, never input.
func resolveExternalCalibrationEvidence(r *http.Request, tx pgx.Tx, lab, recordID string, revision int, workflow *externalCalibration) ([]externalCalibrationEvidence, error) {
	result := []externalCalibrationEvidence{}
	if workflow == nil {
		return result, nil
	}
	for _, proof := range workflow.Proofs {
		var previous EvidenceOption
		err := tx.QueryRow(r.Context(), `SELECT b.cuplikan_sumber FROM bukti_rekalibrasi_eksternal b JOIN versi_rencana_pemeliharaan_lab v ON v.id=b.versi_id WHERE v.rekaman_id=$1::uuid AND v.urutan=$2 AND b.kegunaan=$3 AND b.versi_dokumen_id=$4::uuid`, recordID, revision, proof.Purpose, proof.DocumentVersionID).Scan(&previous)
		retained := err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		var documentID string
		err = tx.QueryRow(r.Context(), `SELECT d.id::text FROM versi_dokumen_laboratorium v JOIN dokumen_laboratorium d ON d.id=v.dokumen_id WHERE v.id=$1::uuid AND d.laboratorium_id=$2::uuid AND ($3::boolean OR d.status_rekaman<>'ARCHIVED') AND EXISTS(SELECT 1 FROM isi_berkas_sistu c WHERE c.lampiran_id=v.lampiran_id) FOR SHARE OF d`, proof.DocumentVersionID, lab, retained).Scan(&documentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fail(400, "Versi bukti tidak tersedia atau diarsipkan pada lab yang sama")
		}
		if err != nil {
			return nil, err
		}
		if err = sourceVersionAccessibleFrom(r.Context(), tx, proof.DocumentVersionID); err != nil {
			return nil, err
		}
		if retained {
			result = append(result, externalCalibrationEvidence{externalCalibrationProof: proof, Target: previous})
			continue
		}
		target, err := readWorkOrigin(r.Context(), tx, lab, "DOCUMENT", proof.DocumentVersionID)
		if err != nil {
			return nil, err
		}
		result = append(result, externalCalibrationEvidence{externalCalibrationProof: proof, Target: *target})
	}
	return result, nil
}

func storeExternalCalibrationEvidence(r *http.Request, tx pgx.Tx, versionID string, evidence []externalCalibrationEvidence) error {
	for _, proof := range evidence {
		raw, _ := json.Marshal(proof.Target)
		if _, err := tx.Exec(r.Context(), `INSERT INTO bukti_rekalibrasi_eksternal(versi_id,kegunaan,versi_dokumen_id,referensi_bagian,cuplikan_sumber) VALUES($1::uuid,$2,$3::uuid,$4,$5::jsonb)`, versionID, proof.Purpose, proof.DocumentVersionID, proof.Section, raw); err != nil {
			return err
		}
	}
	return nil
}

// v is always the immutable owning maintenance-version alias in these queries.
const externalCalibrationEvidenceJSON = `COALESCE((SELECT jsonb_agg(jsonb_build_object('purpose',b.kegunaan,'documentVersionId',b.versi_dokumen_id,'section',b.referensi_bagian,'target',b.cuplikan_sumber) ORDER BY b.kegunaan,b.versi_dokumen_id) FROM bukti_rekalibrasi_eksternal b WHERE b.versi_id=v.id),'[]'::jsonb)`

func externalCalibrationExport(data maintenanceData) []string {
	workflow := data.ExternalCalibration
	if workflow == nil {
		workflow = &externalCalibration{Stage: "UNKNOWN"}
	}
	amount := func(v *int64) string {
		if v == nil {
			return ""
		}
		return strconv.FormatInt(*v, 10)
	}
	totals := workflow.Costs.totals()
	line := []string{workflow.Stage}
	line = append(line, workflow.Dates.ordered()...)
	line = append(line, amount(workflow.Costs.Estimate), amount(workflow.Costs.Quotation), amount(workflow.Costs.Calibration), amount(workflow.Costs.OutboundShipping), amount(workflow.Costs.ReturnShipping), amount(totals.Shipping), amount(totals.Actual), workflow.OutboundForwarder, workflow.ReturnForwarder)
	return line
}

var externalCalibrationExportHeaders = []string{"Tahap proses eksternal", "Tanggal perencanaan", "Tanggal penawaran", "Tanggal pengiriman keluar", "Tanggal mulai kalibrasi", "Tanggal selesai kalibrasi", "Tanggal sertifikat terbit", "Tanggal pengiriman kembali", "Tanggal diterima lab", "Estimasi proses Rp", "Penawaran Rp", "Aktual kalibrasi Rp", "Pengiriman keluar Rp", "Pengiriman kembali Rp", "Total pengiriman Rp (lengkap)", "Total aktual Rp (lengkap)", "Ekspedisi keluar", "Ekspedisi kembali"}

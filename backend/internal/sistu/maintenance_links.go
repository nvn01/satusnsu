package sistu

import (
	"errors"
	"net/http"
	"sort"

	"github.com/jackc/pgx/v5"
)

// Member ordinal locates literal text inside one immutable plan version. It is
// never an equipment identity: several functional rows may link the same UUID.
func recalibrationMemberLiteral(v recalibrationMember) recalibrationMember {
	v.AssetID, v.assetIDSpecified = "", false
	return v
}

func hasMaintenanceAssetLinks(v maintenanceData) bool {
	if v.AssetID != "" {
		return true
	}
	if v.Recalibration != nil {
		for _, member := range v.Recalibration.Members {
			if member.AssetID != "" {
				return true
			}
		}
	}
	return false
}

// A workbook append changes its file checksum, but an existing literal slot
// can still be identical. Compare the original imported version, rather than
// later PIC corrections, and retain its provenance instead of rewriting it.
func unchangedCalendarSource(incoming, original maintenanceData) bool {
	if incoming.Recalibration == nil || original.Recalibration == nil || incoming.Recalibration.Source == nil || original.Recalibration.Source == nil ||
		incoming.SourceSheet != original.SourceSheet || incoming.SourceRow != original.SourceRow || *incoming.Recalibration.Source != *original.Recalibration.Source {
		return false
	}
	withoutLinks := func(value maintenanceData) maintenanceData {
		value.AssetID = ""
		details := *value.Recalibration
		details.Members = append([]recalibrationMember(nil), details.Members...)
		for i := range details.Members {
			details.Members[i] = recalibrationMemberLiteral(details.Members[i])
		}
		value.Recalibration = &details
		return value
	}
	return maintenanceBusinessHash(withoutLinks(incoming)) == maintenanceBusinessHash(withoutLinks(original))
}

// Old clients/imports may omit the new optional member IDs. Preserve a mapping
// only when the same literal member still occupies that version row. Explicit
// empty IDs are reviewed unlink operations and remain part of the request hash.
func preserveOmittedMemberLinks(before, incoming maintenanceData) (maintenanceData, error) {
	if before.Recalibration == nil || incoming.Recalibration == nil {
		return incoming, nil
	}
	details := *incoming.Recalibration
	details.Members = append([]recalibrationMember(nil), details.Members...)
	incoming.Recalibration = &details
	previous := before.Recalibration.Members
	for i, old := range previous {
		if old.AssetID == "" {
			continue
		}
		if i >= len(details.Members) {
			return incoming, fail(409, "Anggota tertaut berubah. Lepaskan tautan secara eksplisit sebelum mengubah susunan kelompok.")
		}
		next := &details.Members[i]
		if next.assetIDSpecified || next.AssetID != "" {
			continue
		}
		if len(previous) != len(details.Members) || recalibrationMemberLiteral(old) != recalibrationMemberLiteral(*next) {
			return incoming, fail(409, "Baris alat tertaut berubah atau berpindah. Tinjau dan tetapkan tautan secara eksplisit.")
		}
		next.AssetID = old.AssetID
	}
	return incoming, nil
}

func validateMaintenanceAssetLinks(r *http.Request, tx pgx.Tx, lab string, data maintenanceData) error {
	unique := map[string]bool{}
	if data.AssetID != "" {
		unique[data.AssetID] = true
	}
	if data.Recalibration != nil {
		for _, member := range data.Recalibration.Members {
			if member.AssetID != "" {
				unique[member.AssetID] = true
			}
		}
	}
	ids := make([]string, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		var found string
		err := tx.QueryRow(r.Context(), `SELECT id::text FROM alat_laboratorium WHERE id=$1::uuid AND laboratorium_id=$2::uuid AND status_rekaman<>'ARCHIVED' FOR SHARE`, id, lab).Scan(&found)
		if errors.Is(err, pgx.ErrNoRows) {
			return fail(400, "Alat tidak tersedia atau telah diarsipkan pada lab yang sama")
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func storeMaintenanceMemberLinks(r *http.Request, tx pgx.Tx, versionID string, data maintenanceData) error {
	if data.Recalibration == nil {
		return nil
	}
	for i, member := range data.Recalibration.Members {
		if member.AssetID != "" {
			if _, err := tx.Exec(r.Context(), `INSERT INTO tautan_anggota_rekalibrasi(versi_id,urutan_anggota,alat_id) VALUES($1::uuid,$2,$3::uuid)`, versionID, i+1, member.AssetID); err != nil {
				return err
			}
		}
	}
	return nil
}

const assetRelatedPlansSQL = `SELECT jsonb_build_object('id',r.id,'versionId',v.id,'laboratoryId',r.laboratorium_id,'labName',l.nama,'kind',r.jenis,'sourceKey',r.kunci_sumber,'revision',r.revisi,'data',v.data,'hash',v.hash_isi,'recordedAt',v.dibuat_pada,'workflowEvidence',` + externalCalibrationEvidenceJSON + `,'completion',` + recalibrationCompletionJSON + `)
 FROM rencana_pemeliharaan_lab r JOIN laboratorium l ON l.id=r.laboratorium_id
 JOIN versi_rencana_pemeliharaan_lab v ON v.rekaman_id=r.id AND v.urutan=r.revisi
 WHERE r.laboratorium_id=$1::uuid AND r.jenis='RECALIBRATION_PLAN' AND v.data->>'state'<>'ARCHIVED'
 AND (v.alat_id=$2::uuid OR EXISTS(SELECT 1 FROM tautan_anggota_rekalibrasi m WHERE m.versi_id=v.id AND m.alat_id=$2::uuid))
 ORDER BY v.dibuat_pada DESC,r.id`

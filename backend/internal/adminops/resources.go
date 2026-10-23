package adminops

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"time"
)

type HostReceipt struct {
	Schema               string          `json:"schema"`
	ObservedAt           time.Time       `json:"observedAt"`
	FreeDiskBytes        int64           `json:"freeDiskBytes"`
	AvailableMemoryBytes int64           `json:"availableMemoryBytes"`
	Release              json.RawMessage `json:"release"`
	Backup               json.RawMessage `json:"backup"`
}

func (h *Handler) hostReceipt() (*HostReceipt, error) {
	path := h.cfg.HostReceiptPath
	if path == "" {
		path = os.Getenv("ADMIN_DATA_HOST_RECEIPT")
	}
	if path == "" {
		path = "/run/satusnsu-ops/host.json"
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, pipelineFail("HOST_OBSERVATION_UNAVAILABLE", "Pengamatan kapasitas host belum terhubung. Periksa kolektor pada Sistem.")
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 32769))
	if e != nil || len(b) > 32768 {
		return nil, pipelineFail("HOST_OBSERVATION_INVALID", "Receipt kapasitas host belum dapat dibaca.")
	}
	var r HostReceipt
	e = json.Unmarshal(b, &r)
	if e != nil || r.Schema != "satusnsu-host-v1" || r.FreeDiskBytes < 0 || r.AvailableMemoryBytes < 0 || r.ObservedAt.After(time.Now().Add(time.Minute)) || time.Since(r.ObservedAt) > 5*time.Minute {
		return nil, pipelineFail("HOST_OBSERVATION_STALE", "Pengamatan host belum mutakhir. Perbarui kolektor sebelum memproses data.")
	}
	return &r, nil
}
func (h *Handler) admitHeavy(ctx context.Context, sourceBytes int64) (func(), error) {
	if h.cfg.AdmitHeavy != nil {
		return h.cfg.AdmitHeavy(ctx, sourceBytes)
	}
	release, e := acquireBuildLease(h.cfg.BuildLockPath)
	if e != nil {
		return nil, e
	}
	ok := false
	defer func() {
		if !ok {
			release()
		}
	}()
	r, e := h.hostReceipt()
	if e != nil {
		return nil, e
	}
	// Conservative working allowance covers raw/staging/index/projection/WAL plus
	// an operational reserve. Profiling receipts document the observed sample.
	needed := int64(2<<30) + sourceBytes*16
	if r.FreeDiskBytes < needed || r.AvailableMemoryBytes < 1<<30 {
		return nil, pipelineFail("HOST_CAPACITY_LOW", "Kapasitas host belum cukup untuk pekerjaan ini. Sumber aktif tidak diubah.")
	}
	var staged, versions int64
	if e = h.db.QueryRow(ctx, `SELECT pg_total_relation_size('sparta_baris_calon'),pg_total_relation_size('sparta_versi_proyeksi')`).Scan(&staged, &versions); e != nil {
		return nil, e
	}
	if staged > 1<<30 || versions > 2<<30 {
		return nil, pipelineFail("PIPELINE_STORAGE_LIMIT", "Penyimpanan versi/pratinjau mencapai batas. Periksa kapasitas pada Sistem; riwayat sumber tidak dihapus otomatis.")
	}
	ok = true
	return release, nil
}

func (h *Handler) requireBackupProof() error {
	receipt, e := h.hostReceipt()
	if e != nil {
		return e
	}
	var backup struct {
		Status     string    `json:"status"`
		VerifiedAt time.Time `json:"verifiedAt"`
	}
	if json.Unmarshal(receipt.Backup, &backup) != nil || backup.Status != "verified" || time.Since(backup.VerifiedAt) > 24*time.Hour || backup.VerifiedAt.After(time.Now().Add(time.Minute)) {
		return pipelineFail("BACKUP_PROOF_REQUIRED", "Backup aplikasi yang terverifikasi dalam 24 jam terakhir diperlukan sebelum mengubah versi sumber. Periksa receipt pada Sistem.")
	}
	return nil
}

//go:build linux

package adminops

import (
	"os"
	"syscall"
)

func acquireBuildLease(path string) (func(), error) {
	if path == "" {
		path = os.Getenv("ADMIN_DATA_BUILD_LOCK")
	}
	if path == "" {
		path = "/run/satusnsu-release.lock"
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, pipelineFail("BUILD_COORDINATION_UNAVAILABLE", "Koordinasi build belum terhubung. Periksa konfigurasi Sistem.")
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, pipelineFail("BUILD_IN_PROGRESS", "Build rilis sedang memakai kapasitas host. Jalankan ulang setelah build selesai.")
	}
	return func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN); _ = f.Close() }, nil
}

func availableStorageBytes(path string) (int64, error) {
	var stats syscall.Statfs_t
	if e := syscall.Statfs(path, &stats); e != nil {
		return 0, e
	}
	return int64(stats.Bavail) * stats.Bsize, nil
}

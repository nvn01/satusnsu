//go:build !linux

package adminops

func acquireBuildLease(string) (func(), error) {
	return nil, pipelineFail("BUILD_COORDINATION_UNAVAILABLE", "Pemrosesan berat memerlukan runtime Oracle Linux yang terkoordinasi.")
}

func availableStorageBytes(string) (int64, error) {
	return 0, pipelineFail("STORAGE_UNAVAILABLE", "Runtime penyimpanan belum didukung")
}

//go:build linux

package adminops

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestBuildLeaseExcludesReleaseUntilHeavyJobFinishes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "release.lock")
	builder, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer builder.Close()
	if e = syscall.Flock(int(builder.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		t.Fatal(e)
	}
	if release, e := acquireBuildLease(path); e == nil {
		release()
		t.Fatal("import entered while build held exclusive lock")
	}
	_ = syscall.Flock(int(builder.Fd()), syscall.LOCK_UN)
	release, e := acquireBuildLease(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = syscall.Flock(int(builder.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e == nil {
		t.Fatal("build entered while import held shared lock")
	}
	release()
	if e = syscall.Flock(int(builder.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		t.Fatal("build lock not released", e)
	}
	_ = syscall.Flock(int(builder.Fd()), syscall.LOCK_UN)
}

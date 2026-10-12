package portal

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestReportSourcesAreRequestAndDirectorateScoped(t *testing.T) {
	var calls atomic.Int32
	load := func() (int, error) { return int(calls.Add(1)), nil }
	base := context.WithValue(context.Background(), directorateScopeKey{}, "SNSU_MRB")
	ctx := withReportSourceCache(base)
	var workers sync.WaitGroup
	for range 8 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			got, err := cachedReportSource(ctx, "snapshot/july", load)
			if err != nil || got != 1 {
				t.Errorf("same source loaded differently: %d %v", got, err)
			}
		}()
	}
	workers.Wait()
	if calls.Load() != 1 {
		t.Fatalf("concurrent source queries=%d", calls.Load())
	}
	for _, test := range []struct {
		ctx  context.Context
		name string
		want int
	}{
		{ctx, "snapshot/latest", 2},
		{context.WithValue(ctx, directorateScopeKey{}, "SNSU_TK"), "snapshot/july", 3},
		{withReportSourceCache(base), "snapshot/july", 4},
		{base, "snapshot/july", 5},
		{base, "snapshot/july", 6},
	} {
		got, err := cachedReportSource(test.ctx, test.name, load)
		if got != test.want || err != nil {
			t.Fatalf("snapshot, scope, request or ordinary freshness crossed: %d want=%d err=%v", got, test.want, err)
		}
	}
}

func TestReportSourceFailureCannotBecomePartialSuccess(t *testing.T) {
	ctx := withReportSourceCache(context.Background())
	failure := errors.New("snapshot unavailable")
	for range 2 {
		got, err := cachedReportSource(ctx, "snapshot", func() (int, error) { return 0, failure })
		if got != 0 || !errors.Is(err, failure) {
			t.Fatalf("source error concealed: %d %v", got, err)
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err := cachedReportSource(canceled, "new-source", func() (int, error) {
		t.Error("canceled export queried a new source")
		return 1, nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled export error=%v", err)
	}
}

package portal

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestMRBAnalyticsCohortsPreserveOrderReuseAndWorkerLimit(t *testing.T) {
	type scopeKey struct{}
	ctx, cancel := context.WithTimeout(context.WithValue(context.Background(), scopeKey{}, "source-scope"), 5*time.Second)
	defer cancel()
	specs := []mrbAnalyticsSpec{
		{Title: "requests", Query: "view=services&metric=requests&year=0&group=Bidang"},
		{Title: "status", Query: "view=services&metric=requests&year=0&group=Status&chartType=bar"},
		{Title: "selected year", Query: "view=services&metric=requests&year=2026&group=Bidang"},
		{Title: "native chart", Query: "view=sparta&chartId=sparta-months"},
		{Title: "other native chart", Query: "view=sparta&chartId=sparta-months&group=Bidang"},
	}
	started := make(chan string, len(specs))
	release := make(chan struct{})
	var active, peak, calls atomic.Int32
	type outcome struct {
		data []*tableData
		err  error
	}
	finished := make(chan outcome, 1)
	go func() {
		data, err := loadMRBAnalyticsCohorts(ctx, specs, func(ctx context.Context, spec mrbAnalyticsSpec) (*tableData, error) {
			if ctx.Value(scopeKey{}) != "source-scope" {
				return nil, errors.New("request scope lost")
			}
			calls.Add(1)
			current := active.Add(1)
			defer active.Add(-1)
			for old := peak.Load(); current > old && !peak.CompareAndSwap(old, current); old = peak.Load() {
			}
			started <- spec.Title
			select {
			case <-release:
				return &tableData{Title: spec.Title}, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		})
		finished <- outcome{data, err}
	}()
	for range 2 {
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("independent sources were not loaded concurrently")
		}
	}
	if active.Load() != 2 {
		t.Fatalf("active workers=%d", active.Load())
	}
	close(release)
	got := <-finished
	if got.err != nil {
		t.Fatal(got.err)
	}
	if peak.Load() != 2 || calls.Load() != 4 {
		t.Fatalf("peak=%d calls=%d", peak.Load(), calls.Load())
	}
	for i, title := range []string{"requests", "requests", "selected year", "native chart", "other native chart"} {
		if got.data[i].Title != title {
			t.Fatalf("source order changed at %d: %s", i, got.data[i].Title)
		}
	}
	if got.data[0] != got.data[1] || got.data[0] == got.data[2] || got.data[3] == got.data[4] {
		t.Fatal("cohort reuse changed the year or native-chart source boundaries")
	}
}

func TestMRBAnalyticsCohortsCancelOnSourceFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	failure := errors.New("source failed")
	specs := []mrbAnalyticsSpec{{Title: "failed source", Query: "view=sparta"}, {Title: "waiting source", Query: "view=history"}}
	data, err := loadMRBAnalyticsCohorts(ctx, specs, func(ctx context.Context, spec mrbAnalyticsSpec) (*tableData, error) {
		if spec.Title == "failed source" {
			return nil, failure
		}
		<-ctx.Done()
		return nil, ctx.Err()
	})
	if data != nil || !errors.Is(err, failure) {
		t.Fatalf("partial report returned after a source failure: data=%v err=%v", data, err)
	}
	canceled, cancelNow := context.WithCancel(context.Background())
	cancelNow()
	data, err = loadMRBAnalyticsCohorts(canceled, specs, func(context.Context, mrbAnalyticsSpec) (*tableData, error) {
		t.Error("canceled export loaded a source")
		return &tableData{}, nil
	})
	if data != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled export returned data: %v %v", data, err)
	}
}

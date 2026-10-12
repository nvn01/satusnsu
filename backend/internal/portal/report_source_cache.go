package portal

import (
	"context"
	"sync"
)

type reportSourceCacheKey struct{}
type reportSourceCache struct{ entries sync.Map }
type reportSourceResult[T any] struct {
	once  sync.Once
	value T
	err   error
}

// Reuse immutable source snapshots only inside one authenticated export. The
// directorate and named source are part of the key; nothing survives the request
// or changes how ordinary dashboard requests fetch fresh data.
func withReportSourceCache(ctx context.Context) context.Context {
	return context.WithValue(ctx, reportSourceCacheKey{}, &reportSourceCache{})
}

func cachedReportSource[T any](ctx context.Context, name string, load func() (T, error)) (T, error) {
	cache, _ := ctx.Value(reportSourceCacheKey{}).(*reportSourceCache)
	if cache == nil {
		return load()
	}
	key := name + "\x00" + directorateScope(ctx)
	stored, _ := cache.entries.LoadOrStore(key, &reportSourceResult[T]{})
	result := stored.(*reportSourceResult[T])
	result.once.Do(func() {
		if err := ctx.Err(); err != nil {
			result.err = err
			return
		}
		result.value, result.err = load()
	})
	return result.value, result.err
}

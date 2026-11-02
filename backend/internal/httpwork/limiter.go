// Package httpwork bounds authenticated file operations that exceed ordinary
// JSON response deadlines. Callers must authorize the request before Begin.
package httpwork

import (
	"context"
	"errors"
	"net/http"
	"time"
)

type Limiter struct{ slots chan struct{} }

func New(limit int) *Limiter { return &Limiter{slots: make(chan struct{}, limit)} }

// BeginContext shares the same non-queuing capacity with HTTP file operations.
// A background job has no socket to extend, but retains the90-second work cap.
func (l *Limiter) BeginContext(parent context.Context) (context.Context, func(), error) {
	select {
	case l.slots <- struct{}{}:
	default:
		return parent, nil, ErrBusy
	}
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	return ctx, func() { cancel(); <-l.slots }, nil
}

// Begin never queues a large upload or holds a database transaction while
// waiting. The returned release function cancels work and returns its slot.
func (l *Limiter) Begin(w http.ResponseWriter, r *http.Request) (*http.Request, func(), error) {
	select {
	case l.slots <- struct{}{}:
	default:
		return r, nil, ErrBusy
	}
	releaseSlot := func() { <-l.slots }
	deadline := time.Now().Add(90 * time.Second)
	controller := http.NewResponseController(w)
	for _, set := range []func(time.Time) error{controller.SetReadDeadline, controller.SetWriteDeadline} {
		if err := set(deadline); err != nil && !errors.Is(err, http.ErrNotSupported) {
			releaseSlot()
			return r, nil, err
		}
	}
	ctx, cancel := context.WithDeadline(r.Context(), deadline)
	return r.WithContext(ctx), func() { cancel(); releaseSlot() }, nil
}

var ErrBusy = errors.New("file operation already running")

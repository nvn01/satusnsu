package httpwork

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"
)

type deadlineWriter struct {
	*httptest.ResponseRecorder
	read, write time.Time
}

func (w *deadlineWriter) SetReadDeadline(t time.Time) error  { w.read = t; return nil }
func (w *deadlineWriter) SetWriteDeadline(t time.Time) error { w.write = t; return nil }
func TestFileOperationDeadlineAndCapacity(t *testing.T) {
	l := New(1)
	w := &deadlineWriter{ResponseRecorder: httptest.NewRecorder()}
	r := httptest.NewRequest("POST", "/", nil)
	bounded, done, err := l.Begin(w, r)
	if err != nil {
		t.Fatal(err)
	}
	deadline, ok := bounded.Context().Deadline()
	if !ok || time.Until(deadline) < 85*time.Second || !deadline.Equal(w.read) || !deadline.Equal(w.write) {
		t.Fatal("long operation did not extend both socket and context deadlines")
	}
	if _, _, err = l.Begin(w, r); !errors.Is(err, ErrBusy) {
		t.Fatal("second operation was queued or admitted")
	}
	done()
	if bounded.Context().Err() == nil {
		t.Fatal("released operation context remains live")
	}
	_, done, err = l.Begin(httptest.NewRecorder(), r)
	if err != nil {
		t.Fatal("recorder without socket deadlines should be supported", err)
	}
	done()
}

func TestBackgroundAndHTTPShareCapacity(t *testing.T) {
	l := New(1)
	ctx, release, err := l.BeginContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) < 85*time.Second {
		t.Fatal("background work is not bounded")
	}
	if _, _, err = l.Begin(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil)); !errors.Is(err, ErrBusy) {
		t.Fatal("HTTP work overlapped the background reservation")
	}
	release()
	if ctx.Err() == nil {
		t.Fatal("background release did not cancel work")
	}
	_, done, err := l.Begin(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = l.BeginContext(context.Background()); !errors.Is(err, ErrBusy) {
		t.Fatal("background job overlapped HTTP work")
	}
	done()
}

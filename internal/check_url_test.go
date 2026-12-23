/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package internal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
)

const (
	tick     = 10 * time.Millisecond // interval between checks in tests
	deadline = 5 * time.Second       // a test still running by then is stuck
)

// fakePlayer counts how many times the music was played.
type fakePlayer struct{ played int }

func (p *fakePlayer) Play() { p.played++ }

// newServer answers each request with the next status code, then repeats the last one.
func newServer(t *testing.T, codes ...int) (url string, hits *atomic.Int32) {
	t.Helper()
	hits = &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := int(hits.Add(1))
		if n > len(codes) {
			n = len(codes)
		}
		w.WriteHeader(codes[n-1])
	}))
	t.Cleanup(srv.Close)
	return srv.URL, hits
}

func testContext(t *testing.T, timeout time.Duration) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	t.Cleanup(cancel)
	return ctx
}

func TestMatchPlaysTheMusic(t *testing.T) {
	url, _ := newServer(t, http.StatusOK)
	music := &fakePlayer{}
	cfg := Config{URL: url, HTTPCode: http.StatusOK, Interval: tick}

	if err := watch(testContext(t, deadline), cfg, music, zap.NewNop()); err != nil {
		t.Fatal(err)
	}
	if music.played != 1 {
		t.Errorf("music played %d times, expected 1", music.played)
	}
}

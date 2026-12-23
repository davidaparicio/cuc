/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package internal

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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

func (p *fakePlayer) Play(context.Context) { p.played++ }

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

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), deadline)
	t.Cleanup(cancel)
	return ctx
}

func TestMatchIsReported(t *testing.T) {
	url, _ := newServer(t, http.StatusOK)
	music := &fakePlayer{}
	cfg := Config{URL: url, HTTPCode: http.StatusOK, Interval: tick}
	out := &strings.Builder{}

	if err := watch(testContext(t), cfg, music, zap.NewNop(), out); err != nil {
		t.Fatal(err)
	}
	if music.played != 1 {
		t.Errorf("music played %d times, expected 1", music.played)
	}
	if !strings.Contains(out.String(), "returned 200, as expected") {
		t.Errorf("the match was not reported: %q", out)
	}
}

func TestValidate(t *testing.T) {
	valid := Config{URL: "https://www.example.com/", HTTPCode: http.StatusOK, Timeout: time.Second, Interval: time.Second, Loop: true}
	if err := valid.validate(); err != nil {
		t.Errorf("valid config rejected: %v", err)
	}

	tests := map[string]func(*Config){
		"URL without scheme": func(c *Config) { c.URL = "www.example.com" },
		"URL without host":   func(c *Config) { c.URL = "https://" },
		"unsupported scheme": func(c *Config) { c.URL = "ftp://www.example.com/" },
		"status too low":     func(c *Config) { c.HTTPCode = 99 },
		"status too high":    func(c *Config) { c.HTTPCode = 600 },
		"zero timeout":       func(c *Config) { c.Timeout = 0 },
		"zero interval":      func(c *Config) { c.Interval = 0 },
		"negative interval":  func(c *Config) { c.Interval = -time.Second },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := valid
			change(&cfg)
			if cfg.validate() == nil {
				t.Errorf("config accepted: %+v", cfg)
			}
		})
	}
}

func TestFirstCheckIsImmediate(t *testing.T) {
	url, hits := newServer(t, http.StatusOK)
	music := &fakePlayer{}
	cfg := Config{URL: url, HTTPCode: http.StatusOK, Interval: time.Hour}

	if err := watch(testContext(t), cfg, music, zap.NewNop(), io.Discard); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 || music.played != 1 {
		t.Error("the first check waited for the interval")
	}
}

func TestLoopStopsAtTheFirstMatch(t *testing.T) {
	url, hits := newServer(t, http.StatusNotFound, http.StatusNotFound, http.StatusOK)
	music := &fakePlayer{}
	cfg := Config{URL: url, HTTPCode: http.StatusOK, Interval: tick, Loop: true}
	ctx := testContext(t)

	if err := watch(ctx, cfg, music, zap.NewNop(), io.Discard); err != nil {
		t.Fatal(err)
	}
	if ctx.Err() != nil {
		t.Fatal("the loop did not stop at the match")
	}
	if hits.Load() != 3 || music.played != 1 {
		t.Errorf("got %d checks and %d plays, expected 3 and 1", hits.Load(), music.played)
	}
}

func TestWithoutLoopChecksOnce(t *testing.T) {
	url, hits := newServer(t, http.StatusNotFound)
	music := &fakePlayer{}
	cfg := Config{URL: url, HTTPCode: http.StatusOK, Interval: tick}

	if err := watch(testContext(t), cfg, music, zap.NewNop(), io.Discard); err == nil {
		t.Error("an unexpected status must be an error")
	}
	if hits.Load() != 1 || music.played != 0 {
		t.Errorf("got %d checks and %d plays, expected 1 and 0", hits.Load(), music.played)
	}
}

func TestTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	cfg := Config{URL: srv.URL, HTTPCode: http.StatusOK, Timeout: tick}
	ctx := testContext(t)

	if err := watch(ctx, cfg, &fakePlayer{}, zap.NewNop(), io.Discard); err == nil {
		t.Error("a request without an answer must be an error")
	}
	if ctx.Err() != nil {
		t.Error("the timeout was ignored")
	}
}

func TestLoopSurvivesNetworkErrors(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		if hits.Add(1) < 3 {
			panic(http.ErrAbortHandler) // closes the connection without an answer
		}
	}))
	defer srv.Close()
	music := &fakePlayer{}
	cfg := Config{URL: srv.URL, HTTPCode: http.StatusOK, Interval: tick, Loop: true}

	if err := watch(testContext(t), cfg, music, zap.NewNop(), io.Discard); err != nil {
		t.Fatal(err)
	}
	if music.played != 1 {
		t.Error("the loop did not reach the match")
	}

	srv.Close()
	cfg.Loop = false
	if err := watch(testContext(t), cfg, music, zap.NewNop(), io.Discard); err == nil {
		t.Error("without loop, a network error must be returned")
	}
}

func TestRedirects(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/old", http.RedirectHandler("/new", http.StatusMovedPermanently))
	mux.HandleFunc("/new", func(http.ResponseWriter, *http.Request) {})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// the redirect itself matches, and so does the page it leads to
	for _, code := range []int{http.StatusMovedPermanently, http.StatusOK} {
		cfg := Config{URL: srv.URL + "/old", HTTPCode: code}
		if err := watch(testContext(t), cfg, &fakePlayer{}, zap.NewNop(), io.Discard); err != nil {
			t.Errorf("expecting %d: %v", code, err)
		}
	}
}

func TestInterruptDuringRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(testContext(t))
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		cancel()
		<-r.Context().Done()
	}))
	defer srv.Close()
	music := &fakePlayer{}
	cfg := Config{URL: srv.URL, HTTPCode: http.StatusOK, Interval: tick}

	if err := watch(ctx, cfg, music, zap.NewNop(), io.Discard); err != nil {
		t.Errorf("an interruption is not an error: %v", err)
	}
	if music.played != 0 {
		t.Error("the music was played after an interruption")
	}
}

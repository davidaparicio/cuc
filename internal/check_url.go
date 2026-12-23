/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package internal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// Range of the HTTP status codes.
const (
	MinHTTPCode = 100
	MaxHTTPCode = 599
)

// Config describes what to check, and how.
type Config struct {
	URL       string
	MusicFile string
	Timeout   time.Duration // time allowed for one request
	Interval  time.Duration // time between two checks, in a loop
	HTTPCode  int           // expected HTTP status code
	Loop      bool          // check until the status matches, instead of once
}

func (cfg Config) validate() error {
	u, err := url.Parse(cfg.URL)
	if err != nil {
		return err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("invalid URL %q: expected an http:// or https:// address", cfg.URL)
	}
	if cfg.HTTPCode < MinHTTPCode || cfg.HTTPCode > MaxHTTPCode {
		return fmt.Errorf("invalid HTTP status code %d: expected %d to %d", cfg.HTTPCode, MinHTTPCode, MaxHTTPCode)
	}
	if cfg.Timeout <= 0 {
		return errors.New("the timeout must be at least 1 second")
	}
	if cfg.Loop && cfg.Interval <= 0 {
		return errors.New("the time between two checks must be at least 1 second")
	}
	return nil
}

// CheckURL checks cfg.URL. When the status is the expected one, it says so on out
// and plays the music.
func CheckURL(ctx context.Context, cfg Config, logger *zap.Logger, out io.Writer) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	// POSIX: Ctrl-c (usually) sends the SIGINT signal
	// syscall.SIGTERM usual signal for termination
	// and default one for docker containers, which is also used by kubernetes
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	music, err := prepareMusic(cfg.MusicFile, logger)
	if err != nil {
		return err
	}
	return watch(ctx, cfg, music, logger, out)
}

func watch(ctx context.Context, cfg Config, music player, logger *zap.Logger, out io.Writer) error {
	client := &http.Client{Timeout: cfg.Timeout}
	if cfg.HTTPCode >= http.StatusMultipleChoices && cfg.HTTPCode < http.StatusBadRequest {
		// a redirect is expected: check it instead of following it
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	for attempt := 1; ; attempt++ {
		code, err := check(ctx, client, cfg.URL, logger)
		fields := []zap.Field{
			zap.Int("attempt", attempt),
			zap.Int("statuscode", code),
			zap.Duration("backoff", cfg.Interval),
			zap.String("url", cfg.URL),
		}
		switch {
		case ctx.Err() != nil: // interrupted during the request
			gracefulShutdown(ctx, logger)
			return nil
		case err != nil && !cfg.Loop:
			return err
		case err != nil:
			logger.Warn("The check failed, it will be retried", append(fields, zap.Error(err))...)
		case code == cfg.HTTPCode:
			logger.Info("It's a match!", fields...)
			fmt.Fprintf(out, "%s returned %d, as expected (attempt %d)\n", cfg.URL, code, attempt)
			music.Play(ctx)
			gracefulShutdown(ctx, logger)
			return nil
		case !cfg.Loop:
			return fmt.Errorf("%s returned %d, expected %d", cfg.URL, code, cfg.HTTPCode)
		default:
			logger.Info("Unmatch status code", fields...)
		}

		select {
		case <-time.After(cfg.Interval):
		case <-ctx.Done():
			gracefulShutdown(ctx, logger)
			return nil
		}
	}
}

func check(ctx context.Context, client *http.Client, target string, logger *zap.Logger) (statuscode int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			logger.Info("Error closing the http.NewRequest.body:", zap.Error(err))
		}
	}()
	return resp.StatusCode, nil
}

func gracefulShutdown(ctx context.Context, logger *zap.Logger) {
	if ctx.Err() == nil {
		logger.Info("Graceful shutdown..")
	} else {
		logger.Info("Graceful shutdown..",
			zap.String("ctx.err", ctx.Err().Error()),
		)
	}
}

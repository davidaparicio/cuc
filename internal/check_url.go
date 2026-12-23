/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package internal

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// Config describes what to check, and how.
type Config struct {
	URL       string
	MusicFile string
	Interval  time.Duration // time between two checks
	HTTPCode  int           // expected HTTP status code
	Loop      bool
}

func (cfg Config) validate() error {
	if cfg.Interval <= 0 {
		return errors.New("the time between two checks must be at least 1 second")
	}
	return nil
}

// CheckURL checks cfg.URL and plays the music when the status is the expected one.
func CheckURL(ctx context.Context, cfg Config, logger *zap.Logger) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Graceful shutdown goroutine
	go func() {
		sigquit := make(chan os.Signal, 1)
		// POSIX: Ctrl-c (usually) sends the SIGINT signal
		// syscall.SIGTERM usual signal for termination
		// and default one for docker containers, which is also used by kubernetes
		signal.Notify(sigquit, os.Interrupt, syscall.SIGTERM)
		sig := <-sigquit

		logger.Info("Caught the following signal", zap.String("signal", sig.String()))
		cancel()
	}()

	music, err := prepareMusic(cfg.MusicFile, logger)
	if err != nil {
		return err
	}
	return watch(ctx, cfg, music, logger)
}

func watch(ctx context.Context, cfg Config, music player, logger *zap.Logger) error {
	attempt := 1
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()
	breaking := false
	for !breaking {
		select {
		case <-ticker.C:
			code, err := check(ctx, cfg.URL, logger)
			if err != nil {
				return err
			}
			if code == cfg.HTTPCode {
				logger.Info("It's a match!",
					zap.Int("attempt", attempt),
					zap.Int("statuscode", code),
					zap.Duration("backoff", cfg.Interval),
					zap.String("url", cfg.URL),
				)
				music.Play()
				if !cfg.Loop {
					breaking = true
				}
			} else {
				logger.Info("Unmatch status code",
					zap.Int("attempt", attempt),
					zap.Int("statuscode", code),
					zap.Duration("backoff", cfg.Interval),
					zap.String("url", cfg.URL),
				)
			}
			attempt++
		case <-ctx.Done():
			breaking = true
		}
	}
	gracefulShutdown(ctx, logger)
	return nil
}

func check(ctx context.Context, url string, logger *zap.Logger) (statuscode int, err error) {
	client := &http.Client{}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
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

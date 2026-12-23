/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package internal

import (
	"bytes"
	"context"
	"io"
	"os"

	"github.com/davidaparicio/cuc/assets"
	"go.uber.org/zap"
)

// player plays the cheering jingle when a check matches the expected
// HTTP status code. The real implementation needs an audio backend
// (CGO on Linux/macOS, pure Go on Windows); builds without one get a
// silent no-op player so cross-compiled binaries still work, and so do
// machines without a sound card.
type player interface {
	// Play plays the jingle and blocks until it finishes or ctx is done.
	Play(ctx context.Context)
}

// silentPlayer replaces the real player when there is no way to play a sound.
type silentPlayer struct {
	logger *zap.Logger
}

func (p *silentPlayer) Play(context.Context) {
	p.logger.Info("No audio, skipping the jingle")
}

// openMusic opens musicFile, or the embedded sound if it is empty.
func openMusic(musicFile string) (io.ReadCloser, error) {
	if musicFile == "" {
		return io.NopCloser(bytes.NewReader(assets.DefaultMusic)), nil
	}
	// #nosec [G304] [-- Acceptable risk, for the CWE-22]
	return os.Open(musicFile)
}

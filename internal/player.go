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
)

// player plays the cheering jingle when a check matches the expected
// HTTP status code. The real implementation needs an audio backend
// (CGO on Linux/macOS, pure Go on Windows); builds without one get a
// silent no-op player so cross-compiled binaries still work.
type player interface {
	// Play plays the jingle and blocks until it finishes or ctx is done.
	Play(ctx context.Context)
}

// openMusic opens musicFile, or the embedded sound if it is empty.
func openMusic(musicFile string) (io.ReadCloser, error) {
	if musicFile == "" {
		return io.NopCloser(bytes.NewReader(assets.DefaultMusic)), nil
	}
	// #nosec [G304] [-- Acceptable risk, for the CWE-22]
	return os.Open(musicFile)
}

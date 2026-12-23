//go:build cgo && linux

/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package internal

import (
	"os"
	"path/filepath"
	"testing"

	"go.uber.org/zap"
)

func TestNoSoundCard(t *testing.T) {
	// an empty ALSA configuration has no sound card
	conf := filepath.Join(t.TempDir(), "asound.conf")
	if err := os.WriteFile(conf, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ALSA_CONFIG_PATH", conf)

	music, err := prepareMusic("", zap.NewNop())
	if err != nil {
		t.Fatal(err)
	}
	ctx := testContext(t)
	music.Play(ctx)
	if ctx.Err() != nil {
		t.Error("the playback hung")
	}
}

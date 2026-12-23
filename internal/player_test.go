/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package internal

import (
	"path/filepath"
	"testing"

	"github.com/gopxl/beep/v2/mp3"
)

func TestDefaultMusic(t *testing.T) {
	// tests run in internal/, so this fails if the sound is read from the working directory
	f, err := openMusic("")
	if err != nil {
		t.Fatal(err)
	}
	streamer, _, err := mp3.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	defer streamer.Close()
	if n, ok := streamer.Stream(make([][2]float64, 1)); n != 1 || !ok {
		t.Error("the default sound is empty")
	}
}

func TestMissingMusicFile(t *testing.T) {
	if _, err := openMusic(filepath.Join(t.TempDir(), "missing.mp3")); err == nil {
		t.Error("a missing file must be an error")
	}
}

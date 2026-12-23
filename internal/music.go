//go:build cgo || windows

/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package internal

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
	"go.uber.org/zap"
)

const (
	SpeakerRate = 10
)

type beepPlayer struct {
	buffer *beep.Buffer
}

func prepareMusic(musicFile string, _ *zap.Logger) (player, error) {
	// #nosec [G304] [-- Acceptable risk, for the CWE-22]
	f, err := os.Open(musicFile)
	if err != nil {
		return nil, fmt.Errorf("cannot open the music: %w", err)
	}

	streamer, format, err := mp3.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("cannot decode the music: %w", err)
	}

	err = speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/SpeakerRate))
	if err != nil {
		return nil, fmt.Errorf("cannot use the speaker: %w", err)
	}

	//https://github.com/faiface/beep/wiki/To-buffer,-or-not-to-buffer,-that-is-the-question
	buffer := beep.NewBuffer(format)
	buffer.Append(streamer)
	err = streamer.Close()
	if err != nil {
		return nil, err
	}
	return &beepPlayer{buffer: buffer}, nil
}

func (p *beepPlayer) Play(ctx context.Context) {
	done := make(chan struct{})
	music := p.buffer.Streamer(0, p.buffer.Len())
	speaker.Play(beep.Seq(music, beep.Callback(func() {
		close(done)
	})))
	select {
	case <-done:
	case <-ctx.Done():
		speaker.Clear()
	}
}

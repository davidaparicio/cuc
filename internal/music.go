//go:build cgo || windows

/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/
package internal

import (
	"context"
	"fmt"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
	"go.uber.org/zap"
)

const (
	SpeakerRate = 10
	// time allowed to start the playback, in addition to the length of the sound
	playGrace = 2 * time.Second
)

type beepPlayer struct {
	buffer *beep.Buffer
}

func prepareMusic(musicFile string, logger *zap.Logger) (player, error) {
	f, err := openMusic(musicFile)
	if err != nil {
		return nil, fmt.Errorf("cannot open the music: %w", err)
	}

	streamer, format, err := mp3.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("cannot decode the music: %w", err)
	}

	err = speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/SpeakerRate))
	if err == nil {
		// Init does not report a missing sound card, but the next call does
		err = speaker.Resume()
	}
	if err != nil {
		logger.Warn("Not possible to use the speaker: the cheer will be silent", zap.Error(err))
		return &silentPlayer{logger: logger}, nil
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
		time.Sleep(time.Second / SpeakerRate) // the last samples are still in the buffer
	case <-ctx.Done():
		speaker.Clear()
	case <-time.After(p.buffer.Format().SampleRate.D(p.buffer.Len()) + playGrace):
		// the sound card stopped answering
	}
}

package pepper

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
	"github.com/gopxl/beep/wav"
)

func (obj *Control) TextToSpeech(ctx context.Context, text string) error {
	fmt.Println("Start text to speech")

	wavContent, err := obj.tts.Synthesize(text)
	if err != nil {
		panic(err)
	}
	_ = wavContent

	wavBuffer := bytes.NewBuffer(wavContent)

	streamer, format, err := wav.Decode(wavBuffer)
	if err != nil {
		log.Fatal(err)
	}

	defer streamer.Close()

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	done := make(chan bool)

	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		done <- true
	})))

	<-done

	return nil
}

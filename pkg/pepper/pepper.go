package pepper

import (
	"neyaAI/internal/infrastructure"

	"github.com/amitybell/piper"
	alan "github.com/amitybell/piper-voice-alan"
)

type Control struct {
	tts *piper.TTS
}

func NewPepper() infrastructure.VoiceModel {
	tts, err := piper.NewEmbedded("", alan.Asset)
	if err != nil {
		panic(err)
	}

	return &Control{
		tts: tts,
	}
}

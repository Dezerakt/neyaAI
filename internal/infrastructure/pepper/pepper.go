package pepper

import (
	"github.com/amitybell/piper"
	alan "github.com/amitybell/piper-voice-alan"
	"neyaAI/internal/infrastructure"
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

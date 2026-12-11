package infrastructure

import "context"

type (
	VoiceModel interface {
		TextToSpeech(ctx context.Context, text string) error
	}

	BaseModel interface {
		Message(ctx context.Context, message string) (string, error)
		GetModelName() string
		GetDescription() string
		GetModelAPI() string
	}
)

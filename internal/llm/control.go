package llm

import (
	"neyaAI/config"
	"neyaAI/internal/infrastructure"
	"neyaAI/internal/infrastructure/ollama"
	"neyaAI/internal/infrastructure/pepper"
)

type Control struct {
	Config *config.Config
	vm     infrastructure.VoiceModel
	bm     infrastructure.BaseModel
}

func NewControl(cfg *config.Config) Control {
	return Control{
		vm:     pepper.NewPepper(),
		bm:     ollama.NewOllama(cfg),
		Config: cfg,
	}
}

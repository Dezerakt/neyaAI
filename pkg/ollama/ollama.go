package ollama

import (
	"neyaAI/config"
)

type Control struct {
	cfg *config.Config
}

func NewOllama(cfg *config.Config) *Control {
	return &Control{
		cfg: cfg,
	}
}

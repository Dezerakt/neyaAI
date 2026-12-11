package llm

import (
	"context"
	"neyaAI/internal/infrastructure"
)

type Ollama struct {
}

func NewOllama() infrastructure.BaseModel {
	return Ollama{}
}

func (o Ollama) Message(ctx context.Context, message string) (string, error) {
	//TODO implement me
	panic("implement me")
}

func (o Ollama) GetModelName() string {
	return "Ollama"
}

func (o Ollama) GetDescription() string {
	return "Ollama"
}

func (o Ollama) GetModelAPI() string {
	return "http://localhost:11434/api/chat"
}

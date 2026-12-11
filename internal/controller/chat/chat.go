package chat

import (
	"context"
	"fmt"
	"neyaAI/internal/usecase"
)

type Handler struct {
	MessageUC usecase.Message
}

func NewChatHandler(uc usecase.Container) *Handler {
	return &Handler{
		MessageUC: uc.Message,
	}
}

func (h *Handler) Message(ctx context.Context, message string) (string, error) {
	s, err := h.MessageUC.Message(ctx, message)
	if err != nil {
		return "", fmt.Errorf("message: %w", err)
	}

	return s, nil
}

func (h *Handler) TextToSpeech(ctx context.Context, message string) error {
	return nil
}

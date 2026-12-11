package usecase

import "context"

type (
	Message interface {
		Message(ctx context.Context, message string) (string, error)
	}
)

package app

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"neyaAI/config"
	"neyaAI/internal/controller/chat"
	"neyaAI/internal/infrastructure/llm"
	"neyaAI/internal/usecase"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
)

func Run(cfg *config.Config) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	uc := initUseCase(cfg)
	chatHandler := chat.NewChatHandler(uc)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		handleTextInput(ctx, chatHandler)
	}()

	wg.Wait()
}

func initUseCase(cfg *config.Config) usecase.Container {
	baseModel := llm.NewOllama()

	return usecase.Container{
		Message: usecase.NewMessageUsecase(baseModel),
	}
}

func handleTextInput(ctx context.Context, chatHandler *chat.Handler) {
	log.Println("Text Input started")

	lines := make(chan string)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(os.Stdin)

		for scanner.Scan() {
			select {
			case lines <- scanner.Text():
			case <-ctx.Done():
				return
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case line, ok := <-lines:
			if !ok {
				return
			}

			message := strings.TrimSpace(line)
			if message == "" {
				continue
			}

			llmResponse, err := chatHandler.Message(ctx, message)
			if err != nil {
				fmt.Println("llm error:", err)
				continue
			}

			if err := chatHandler.TextToSpeech(ctx, llmResponse); err != nil {
				fmt.Println("tts error:", err)
			}
		}
	}
}

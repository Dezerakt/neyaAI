package main

import (
	"context"
	"fmt"
	"neyaAI/config"
	"neyaAI/internal/llm"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx := context.Background()
	cfg := config.NewConfig()

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	controlPanel := llm.NewControl(cfg)
	go controlPanel.Run(ctx)

	select {
	case sig := <-interrupt:
		fmt.Println("Exit, sig: ", sig)
	}
}

type Control interface {
	Run(ctx context.Context)
}

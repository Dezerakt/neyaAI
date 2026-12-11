package main

import (
	"neyaAI/config"
	"neyaAI/internal/app"
)

func main() {
	cfg := config.NewConfig()

	app.Run(cfg)
}

package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"tg_rss_feed/internal/app"
	"tg_rss_feed/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	a := app.New(cfg)
	if err := a.Run(ctx); err != nil {
		log.Fatalf("run app: %v", err)
	}
}

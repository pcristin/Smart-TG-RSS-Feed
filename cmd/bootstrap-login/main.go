package main

import (
	"context"
	"encoding/base64"
	"flag"
	"fmt"
	"os"

	"tg_rss_feed/internal/telegram"
)

func main() {
	sessionPath := flag.String("session-path", "/data/session.json", "Path to store the Telegram MTProto session")
	sessionB64 := flag.String("session-b64", "", "Base64 encoded Telegram session payload")
	flag.Parse()

	store := telegram.NewSessionStore(*sessionPath)
	if *sessionB64 != "" {
		payload, err := base64.StdEncoding.DecodeString(*sessionB64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "decode session-b64: %v\n", err)
			os.Exit(1)
		}
		if err := store.Save(payload); err != nil {
			fmt.Fprintf(os.Stderr, "save session: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("session saved to %s\n", *sessionPath)
		return
	}

	runner := telegram.InteractiveAuthRunner{
		Input:   os.Stdin,
		Output:  os.Stdout,
		Backend: telegram.NewBootstrapAuthBackend(),
		Save:    store.Save,
	}
	if err := runner.Run(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "bootstrap login failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("session saved to %s\n", *sessionPath)
}

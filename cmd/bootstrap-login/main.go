package main

import (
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

	if *sessionB64 == "" {
		fmt.Fprintln(os.Stderr, "session-b64 is required")
		os.Exit(1)
	}

	payload, err := base64.StdEncoding.DecodeString(*sessionB64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "decode session-b64: %v\n", err)
		os.Exit(1)
	}

	store := telegram.NewSessionStore(*sessionPath)
	if err := store.Save(payload); err != nil {
		fmt.Fprintf(os.Stderr, "save session: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("session saved to %s\n", *sessionPath)
}

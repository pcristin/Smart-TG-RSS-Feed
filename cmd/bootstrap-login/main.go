package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"tg_rss_feed/internal/telegram"
)

const (
	loginMethodCode = "code"
	loginMethodQR   = "qr"
)

func main() {
	sessionPath := flag.String("session-path", "/data/session.json", "Path to store the Telegram MTProto session")
	sessionB64 := flag.String("session-b64", "", "Base64 encoded Telegram session payload")
	loginMethod := flag.String("login-method", "", "Login method: code or qr. If empty, interactive chooser is shown")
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

	apiIDRaw := os.Getenv("TG_API_ID")
	if apiIDRaw == "" {
		fmt.Fprintln(os.Stderr, "TG_API_ID is required for interactive login")
		os.Exit(1)
	}
	apiID, err := strconv.Atoi(apiIDRaw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid TG_API_ID: %v\n", err)
		os.Exit(1)
	}
	apiHash := os.Getenv("TG_API_HASH")
	if apiHash == "" {
		fmt.Fprintln(os.Stderr, "TG_API_HASH is required for interactive login")
		os.Exit(1)
	}

	method, err := resolveLoginMethod(*loginMethod, os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve login method: %v\n", err)
		os.Exit(1)
	}

	switch method {
	case loginMethodCode:
		runner := telegram.InteractiveAuthRunner{
			Input:   os.Stdin,
			Output:  os.Stdout,
			Backend: telegram.NewBootstrapAuthBackend(apiID, apiHash),
			Save:    store.Save,
		}
		if err := runner.Run(context.Background()); err != nil {
			fmt.Fprintf(os.Stderr, "bootstrap login failed: %v\n", err)
			os.Exit(1)
		}
	case loginMethodQR:
		qrReader := bufio.NewReader(os.Stdin)
		sessionBytes, err := telegram.BootstrapQRLogin(
			context.Background(),
			apiID,
			apiHash,
			func() (string, error) {
				fmt.Fprint(os.Stdout, "2FA password: ")
				password, err := readLine(qrReader)
				if err != nil {
					return "", fmt.Errorf("read 2FA password: %w", err)
				}
				return password, nil
			},
			func(message string) {
				fmt.Fprintln(os.Stdout, message)
			},
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "bootstrap qr login failed: %v\n", err)
			os.Exit(1)
		}
		if err := store.Save(sessionBytes); err != nil {
			fmt.Fprintf(os.Stderr, "save session: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unsupported login method: %s\n", method)
		os.Exit(1)
	}

	fmt.Printf("session saved to %s\n", *sessionPath)
}

func resolveLoginMethod(flagValue string, input io.Reader, output io.Writer) (string, error) {
	if method, err := normalizeLoginMethod(flagValue); err == nil {
		return method, nil
	} else if strings.TrimSpace(flagValue) != "" {
		return "", err
	}

	if input == nil {
		return "", fmt.Errorf("interactive input is required")
	}
	if output == nil {
		return "", fmt.Errorf("interactive output is required")
	}

	fmt.Fprintln(output, "Choose login method:")
	fmt.Fprintln(output, "1) Code (phone + code)")
	fmt.Fprintln(output, "2) QR")
	fmt.Fprint(output, "> ")

	choice, err := readLine(bufio.NewReader(input))
	if err != nil {
		return "", fmt.Errorf("read login method: %w", err)
	}
	switch strings.TrimSpace(strings.ToLower(choice)) {
	case "1", loginMethodCode:
		return loginMethodCode, nil
	case "2", loginMethodQR:
		return loginMethodQR, nil
	default:
		return "", fmt.Errorf("invalid login method choice: %q", choice)
	}
}

func normalizeLoginMethod(raw string) (string, error) {
	value := strings.TrimSpace(strings.ToLower(raw))
	switch value {
	case loginMethodCode, loginMethodQR:
		return value, nil
	default:
		return "", fmt.Errorf("invalid login method: %q", raw)
	}
}

func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

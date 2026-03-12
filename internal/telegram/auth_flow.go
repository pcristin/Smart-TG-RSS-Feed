package telegram

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
)

type AuthCredentials struct {
	Phone       string
	Password    string
	RequestCode func() (string, error)
	Notify      func(message string)
}

type AuthBackend interface {
	Login(ctx context.Context, creds AuthCredentials) ([]byte, error)
}

type InteractiveAuthRunner struct {
	Input   io.Reader
	Output  io.Writer
	Backend AuthBackend
	Save    func(data []byte) error
}

func (r InteractiveAuthRunner) Run(ctx context.Context) error {
	if r.Input == nil {
		return fmt.Errorf("interactive auth input is required")
	}
	if r.Output == nil {
		return fmt.Errorf("interactive auth output is required")
	}
	if r.Backend == nil {
		return fmt.Errorf("interactive auth backend is required")
	}
	if r.Save == nil {
		return fmt.Errorf("interactive auth save callback is required")
	}

	reader := bufio.NewReader(r.Input)
	creds := AuthCredentials{}

	fmt.Fprint(r.Output, "Phone number: ")
	phone, err := readLine(reader)
	if err != nil {
		return fmt.Errorf("read phone: %w", err)
	}
	creds.Phone = phone

	fmt.Fprint(r.Output, "Password (press enter if none): ")
	password, err := readLine(reader)
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	creds.Password = password
	creds.RequestCode = func() (string, error) {
		fmt.Fprint(r.Output, "Code: ")
		code, err := readLine(reader)
		if err != nil {
			return "", fmt.Errorf("read code: %w", err)
		}
		return code, nil
	}
	creds.Notify = func(message string) {
		if message == "" {
			return
		}
		fmt.Fprintln(r.Output, message)
	}

	sessionBytes, err := r.Backend.Login(ctx, creds)
	if err != nil {
		return fmt.Errorf("interactive auth login: %w", err)
	}

	if err := r.Save(sessionBytes); err != nil {
		return fmt.Errorf("save session: %w", err)
	}

	return nil
}

func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	line = strings.TrimSpace(line)
	if err == io.EOF {
		return line, nil
	}
	return line, nil
}

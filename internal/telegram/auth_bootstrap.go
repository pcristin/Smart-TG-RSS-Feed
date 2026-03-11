package telegram

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gotd/td/session"
	tdtelegram "github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/auth/qrlogin"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"rsc.io/qr"
)

const (
	// Use two columns per QR module so the terminal output appears square-ish.
	qrANSIWhiteCell = "\x1b[107m  \x1b[0m"
	qrANSIBlackCell = "\x1b[40m  \x1b[0m"
)

type SessionStore struct {
	path string
}

func NewSessionStore(path string) *SessionStore {
	return &SessionStore{path: path}
}

func (s *SessionStore) Save(data []byte) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create session dir: %w", err)
	}
	if err := os.WriteFile(s.path, data, 0o600); err != nil {
		return fmt.Errorf("write session file: %w", err)
	}
	return nil
}

func (s *SessionStore) Load() ([]byte, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("read session file: %w", err)
	}
	return data, nil
}

type bootstrapBackend struct {
	apiID   int
	apiHash string
}

func NewBootstrapAuthBackend(apiID int, apiHash string) AuthBackend {
	return bootstrapBackend{
		apiID:   apiID,
		apiHash: apiHash,
	}
}

func (b bootstrapBackend) Login(ctx context.Context, creds AuthCredentials) ([]byte, error) {
	if b.apiID <= 0 {
		return nil, fmt.Errorf("TG_API_ID is required")
	}
	if b.apiHash == "" {
		return nil, fmt.Errorf("TG_API_HASH is required")
	}
	if creds.Phone == "" {
		return nil, fmt.Errorf("phone is required")
	}
	if creds.RequestCode == nil {
		return nil, fmt.Errorf("request code callback is required")
	}

	storage := &session.StorageMemory{}
	client := tdtelegram.NewClient(b.apiID, b.apiHash, tdtelegram.Options{
		SessionStorage: storage,
	})

	if err := client.Run(ctx, func(ctx context.Context) error {
		codePrompt := auth.CodeAuthenticatorFunc(func(_ context.Context, sentCode *tg.AuthSentCode) (string, error) {
			if creds.Notify != nil {
				creds.Notify(sentCodeDeliveryHint(sentCode))
			}
			code, err := creds.RequestCode()
			if err != nil {
				return "", err
			}
			if code == "" {
				return "", fmt.Errorf("code is required")
			}
			return code, nil
		})
		flow := auth.NewFlow(auth.Constant(creds.Phone, creds.Password, codePrompt), auth.SendCodeOptions{})
		if err := flow.Run(ctx, client.Auth()); err != nil {
			return fmt.Errorf("run auth flow: %w", err)
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("telegram auth run: %w", err)
	}

	sessionBytes, err := storage.Bytes(nil)
	if err != nil {
		return nil, fmt.Errorf("read session from memory: %w", err)
	}
	return sessionBytes, nil
}

func sentCodeDeliveryHint(sentCode *tg.AuthSentCode) string {
	if sentCode == nil || sentCode.Type == nil {
		return "Telegram requested login code."
	}

	var delivery string
	switch t := sentCode.Type.(type) {
	case *tg.AuthSentCodeTypeApp:
		delivery = fmt.Sprintf("Telegram app (%d digits)", t.Length)
	case *tg.AuthSentCodeTypeSMS:
		delivery = fmt.Sprintf("SMS (%d digits)", t.Length)
	case *tg.AuthSentCodeTypeCall:
		delivery = fmt.Sprintf("Phone call (%d digits)", t.Length)
	case *tg.AuthSentCodeTypeFlashCall:
		delivery = fmt.Sprintf("Flash call (%s)", t.Pattern)
	case *tg.AuthSentCodeTypeMissedCall:
		delivery = fmt.Sprintf("Missed call from prefix %s (%d digits)", t.Prefix, t.Length)
	case *tg.AuthSentCodeTypeEmailCode:
		delivery = fmt.Sprintf("Email code (%s, %d digits)", t.EmailPattern, t.Length)
	default:
		delivery = sentCode.Type.TypeName()
	}

	parts := []string{fmt.Sprintf("Telegram sent login code via %s.", delivery)}
	if timeout, ok := sentCode.GetTimeout(); ok && timeout > 0 {
		parts = append(parts, fmt.Sprintf("Wait about %ds before requesting resend.", timeout))
	}
	if next, ok := sentCode.GetNextType(); ok && next != nil {
		parts = append(parts, fmt.Sprintf("Fallback delivery: %s.", authCodeTypeHint(next)))
	}
	return strings.Join(parts, " ")
}

func authCodeTypeHint(next tg.AuthCodeTypeClass) string {
	switch next.(type) {
	case *tg.AuthCodeTypeSMS:
		return "SMS"
	case *tg.AuthCodeTypeCall:
		return "phone call"
	case *tg.AuthCodeTypeFlashCall:
		return "flash call"
	case *tg.AuthCodeTypeMissedCall:
		return "missed call"
	case *tg.AuthCodeTypeFragmentSMS:
		return "fragment SMS"
	default:
		return next.TypeName()
	}
}

func BootstrapQRLogin(
	ctx context.Context,
	apiID int,
	apiHash string,
	requestPassword func() (string, error),
	notify func(message string),
) ([]byte, error) {
	if apiID <= 0 {
		return nil, fmt.Errorf("TG_API_ID is required")
	}
	if apiHash == "" {
		return nil, fmt.Errorf("TG_API_HASH is required")
	}

	storage := &session.StorageMemory{}
	dispatcher := tg.NewUpdateDispatcher()
	loggedIn := qrlogin.OnLoginToken(dispatcher)
	client := tdtelegram.NewClient(apiID, apiHash, tdtelegram.Options{
		SessionStorage: storage,
		UpdateHandler:  dispatcher,
	})

	if err := client.Run(ctx, func(ctx context.Context) error {
		if notify != nil {
			notify("Waiting for QR scan and approval in Telegram app...")
		}
		_, err := client.QR().Auth(ctx, loggedIn, func(ctx context.Context, token qrlogin.Token) error {
			if notify != nil {
				message, err := qrLoginDisplayMessage(token)
				if err != nil {
					notify(fmt.Sprintf("Open this URL in Telegram on your phone: %s", token.URL()))
					return nil
				}
				notify(message)
			}
			return nil
		})
		if err != nil {
			if err := handleQRAuthError(
				ctx,
				err,
				requestPassword,
				func(ctx context.Context, password string) error {
					_, err := client.Auth().Password(ctx, password)
					return err
				},
				notify,
			); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("telegram qr auth run: %w", err)
	}

	sessionBytes, err := storage.Bytes(nil)
	if err != nil {
		return nil, fmt.Errorf("read session from memory: %w", err)
	}
	return sessionBytes, nil
}

func handleQRAuthError(
	ctx context.Context,
	qrErr error,
	requestPassword func() (string, error),
	loginWithPassword func(context.Context, string) error,
	notify func(string),
) error {
	if qrErr == nil {
		return nil
	}
	if !isSessionPasswordNeededError(qrErr) {
		return fmt.Errorf("run qr auth flow: %w", qrErr)
	}
	if requestPassword == nil {
		return fmt.Errorf("run qr auth flow: 2FA password required but password callback is not configured")
	}
	if loginWithPassword == nil {
		return fmt.Errorf("run qr auth flow: password login callback is required")
	}
	if notify != nil {
		notify("Telegram account has 2FA enabled. Enter password to finish login.")
	}

	password, err := requestPassword()
	if err != nil {
		return fmt.Errorf("run qr auth flow: request 2FA password: %w", err)
	}
	if strings.TrimSpace(password) == "" {
		return fmt.Errorf("run qr auth flow: 2FA password is required")
	}
	if err := loginWithPassword(ctx, password); err != nil {
		return fmt.Errorf("run qr auth flow: sign in with password: %w", err)
	}
	return nil
}

func isSessionPasswordNeededError(err error) bool {
	if err == nil {
		return false
	}
	return tgerr.Is(err, "SESSION_PASSWORD_NEEDED") || strings.Contains(err.Error(), "SESSION_PASSWORD_NEEDED")
}

func qrLoginDisplayMessage(token qrlogin.Token) (string, error) {
	ascii, err := renderQRASCII(token.URL())
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Scan this QR in Telegram app:\n%s\nOpen this URL in Telegram on your phone: %s", ascii, token.URL()), nil
}

func renderQRASCII(content string) (string, error) {
	code, err := qr.Encode(content, qr.L)
	if err != nil {
		return "", fmt.Errorf("encode qr: %w", err)
	}

	const quietZone = 4
	var b strings.Builder
	for y := -quietZone; y < code.Size+quietZone; y++ {
		for x := -quietZone; x < code.Size+quietZone; x++ {
			black := x >= 0 && x < code.Size && y >= 0 && y < code.Size && code.Black(x, y)
			if black {
				b.WriteString(qrANSIBlackCell)
			} else {
				b.WriteString(qrANSIWhiteCell)
			}
		}
		if y < code.Size+quietZone-1 {
			b.WriteByte('\n')
		}
	}
	return b.String(), nil
}

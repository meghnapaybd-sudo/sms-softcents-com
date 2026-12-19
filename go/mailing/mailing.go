// Package mailing is the SMTP boundary. Laravel for Go ships log/resend/ses
// mailers but no SMTP transport, and the live PHP app (and SP/SSP resellers)
// send through SMTP, so this package provides:
//
//   - SMTPTransport, a mail.Transport speaking SMTP with tls/ssl/none,
//     configured from MAIL_* env (platform mail) or a reseller's
//     users.mail_settings (test mail / reseller-branded sending).
//   - A fail-closed live gate: real SMTP sending only happens when
//     MAIL_LIVE=true. Otherwise mail goes through the framework mailer,
//     whose default is the log mailer (MAIL_MAILER=log) — tests use the
//     mailtest fake. No real mail is sent by default.
//
// Register the platform transport in bootstrap/app.go (parent integration):
//
//	Register: func(app *laravel.Registrar) error {
//		app.Mailer("smtp", mailing.SMTPTransportFromEnv(func(k string) string {
//			return app.Env().String(k)
//		}))
//		return nil
//	},
//
// then set MAIL_MAILER=smtp + MAIL_HOST/MAIL_PORT/MAIL_USERNAME/
// MAIL_PASSWORD/MAIL_ENCRYPTION/MAIL_FROM_ADDRESS/MAIL_FROM_NAME in the
// server .env only. Credential values never enter the repo, docs, or logs.
package mailing

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/mail"

	"app/models"
)

// Settings is one SMTP account (platform env or reseller mail_settings).
type Settings struct {
	Host        string
	Port        int
	Username    string
	Password    string
	Encryption  string // tls (STARTTLS) | ssl (implicit TLS) | none
	FromAddress string
	FromName    string
}

func (s Settings) Configured() bool {
	return strings.TrimSpace(s.Host) != "" && s.Port > 0
}

// FromEnv reads the PHP/Laravel MAIL_* names so the live server .env values
// carry over unchanged.
func FromEnv(get func(string) string) Settings {
	port, _ := strconv.Atoi(strings.TrimSpace(get("MAIL_PORT")))
	if port == 0 {
		port = 587
	}
	enc := strings.ToLower(strings.TrimSpace(get("MAIL_ENCRYPTION")))
	if enc == "" {
		enc = "tls"
	}
	return Settings{
		Host:        strings.TrimSpace(get("MAIL_HOST")),
		Port:        port,
		Username:    get("MAIL_USERNAME"),
		Password:    get("MAIL_PASSWORD"),
		Encryption:  enc,
		FromAddress: get("MAIL_FROM_ADDRESS"),
		FromName:    get("MAIL_FROM_NAME"),
	}
}

// FromReseller converts a user's decoded mail_settings.
func FromReseller(s models.MailSettings) Settings {
	return Settings{
		Host: s.Host, Port: s.Port, Username: s.Username, Password: s.Password,
		Encryption: s.Encryption, FromAddress: s.FromAddress, FromName: s.FromName,
	}
}

// LiveEnabled is the fail-closed gate for real SMTP delivery, mirroring
// SMS_GATEWAY_LIVE. Anything but MAIL_LIVE=true keeps mail on log/fake.
func LiveEnabled(get func(string) string) bool {
	return strings.EqualFold(strings.TrimSpace(get("MAIL_LIVE")), "true")
}

// SMTPTransport delivers rendered framework emails over SMTP.
type SMTPTransport struct {
	Settings Settings
	// Dial is injectable for tests; nil dials the real server.
	Dial func(ctx context.Context, settings Settings) (*smtp.Client, error)
}

func SMTPTransportFromEnv(get func(string) string) SMTPTransport {
	return SMTPTransport{Settings: FromEnv(get)}
}

func (t SMTPTransport) Send(ctx context.Context, email *mail.Email) error {
	if !t.Settings.Configured() {
		return errors.New("smtp mailer is not configured (MAIL_HOST/MAIL_PORT)")
	}
	body, err := email.MIME(ctx)
	if err != nil {
		return err
	}
	from := email.From.Email
	if from == "" {
		from = t.Settings.FromAddress
	}
	var rcpts []string
	for _, list := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, a := range list {
			rcpts = append(rcpts, a.Email)
		}
	}
	if from == "" || len(rcpts) == 0 {
		return errors.New("smtp mailer: missing sender or recipients")
	}
	return t.deliver(ctx, from, rcpts, body)
}

func (t SMTPTransport) deliver(ctx context.Context, from string, rcpts []string, body []byte) error {
	dial := t.Dial
	if dial == nil {
		dial = dialSMTP
	}
	client, err := dial(ctx, t.Settings)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Mail(from); err != nil {
		return err
	}
	for _, rcpt := range rcpts {
		if err := client.Rcpt(rcpt); err != nil {
			return err
		}
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func dialSMTP(ctx context.Context, s Settings) (*smtp.Client, error) {
	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	var conn net.Conn
	var err error
	if strings.EqualFold(s.Encryption, "ssl") {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr,
			&tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return nil, fmt.Errorf("smtp dial %s: %w", addr, err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	client, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if strings.EqualFold(s.Encryption, "tls") {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: s.Host, MinVersion: tls.VersionTLS12}); err != nil {
				client.Close()
				return nil, err
			}
		}
	}
	if s.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			client.Close()
			return nil, err
		}
	}
	return client, nil
}

// SendTestMail is the SP/SSP "send test mail" action. With the live gate off
// (default, and always in tests) it sends through the framework mailer —
// log mailer or mailtest fake — and reports that no real mail left the
// server. With MAIL_LIVE=true it delivers via the reseller's own SMTP.
func SendTestMail(ctx context.Context, get func(string) string, reseller models.MailSettings, to string) (string, error) {
	settings := FromReseller(reseller)
	if !settings.Configured() || settings.Username == "" {
		return "", errors.New("Save the SMTP settings first.")
	}
	if !LiveEnabled(get) {
		err := mail.To(mail.Addr(to)).Send(ctx, mail.Message{
			Subject: "SoftCents SMS — test mail",
			Text: "This is a test mail. The SMTP settings have been saved correctly. " +
				"(MAIL_LIVE is off, so no real mail was sent — it went to the log/fake.)",
		})
		if err != nil {
			return "", err
		}
		return "Test mail sent to log/fake (MAIL_LIVE is off, no real mail was sent).", nil
	}
	from := settings.FromAddress
	if from == "" {
		from = settings.Username
	}
	name := settings.FromName
	if name == "" {
		name = "SoftCents SMS"
	}
	body := "From: " + mail.Addr(from, name).String() + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: SoftCents SMS — test mail\r\n" +
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" +
		"This is a test mail. Your SMTP settings are working.\r\n"
	transport := SMTPTransport{Settings: settings}
	if err := transport.deliver(ctx, from, []string{to}, []byte(body)); err != nil {
		return "", err
	}
	return "Test mail sent: " + to, nil
}

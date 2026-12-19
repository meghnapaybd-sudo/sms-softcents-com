// Package mails holds the transactional email templates: password reset,
// email verification, and low-balance alert. Bodies live in
// resources/views/mails/*.html and render through the framework mailer
// (log by default, smtp once MAIL_MAILER=smtp is registered — see
// app/mailing). Links are built by callers from APP_URL, never from a
// request Host header.
package mails

import "go.laravel.com/mail"

type ResetPassword struct {
	Name    string
	URL     string
	Minutes int
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{
		Subject: "Reset your password — SoftCents SMS",
		View:    "mails.reset-password",
		Data:    m,
	}
}

type VerifyEmail struct {
	Name string
	URL  string
}

func (m VerifyEmail) Build() mail.Message {
	return mail.Message{
		Subject: "Verify your email address — SoftCents SMS",
		View:    "mails.verify-email",
		Data:    m,
	}
}

type LowBalance struct {
	Name        string
	BalanceTaka string
	RechargeURL string
}

func (m LowBalance) Build() mail.Message {
	return mail.Message{
		Subject: "Low SMS balance — SoftCents SMS",
		View:    "mails.low-balance",
		Data:    m,
	}
}

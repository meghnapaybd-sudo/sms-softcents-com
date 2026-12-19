// Package passwords implements the PHP auth.php flows the Go app was
// missing: forgot/reset password (password_reset_tokens table, bcrypt-hashed
// token, 60-minute expiry, 60-second resend throttle — Laravel PHP defaults)
// and email verification + resend (signed link, PHP hash = sha1(email)).
//
// Mail goes through the framework mailer: log by default, smtp once
// MAIL_MAILER=smtp is registered (see app/mailing). Links are built from
// APP_URL, never the request Host header.
package passwords

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

const (
	resetTokenLifetime = 60 * time.Minute
	resetResendGap     = 60 * time.Second
	verifyLifetime     = 60 * time.Minute
)

var ErrInvalidToken = errors.New("This password reset link is invalid or has expired. Please request a new link.")

type ForgotForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

type ResetForm struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *ResetForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func ShowForgot(r *web.Request) *web.Response {
	return inertia.Render("ForgotPassword", inertia.Props{})
}

// SendResetLink always answers identically, account or not (no enumeration).
func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := RequestReset(r, form.Email); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "If an account exists for that email, a password reset link has been sent.")
	return web.Back()
}

func ShowReset(r *web.Request) *web.Response {
	token := r.PathValue("token")
	email := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("email")))
	valid := ValidateResetToken(r, email, token) == nil
	return inertia.Render("ResetPassword", inertia.Props{
		"token": token, "email": email, "valid": valid,
	})
}

func Reset(r *web.Request) *web.Response {
	form, err := r.Validate[ResetForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ConsumeResetToken(r, form.Email, form.Token, form.Password); err != nil {
		if errors.Is(err, ErrInvalidToken) {
			return web.Back().WithError("email", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Password has been reset. Please log in with your new password.")
	return web.RedirectRoute("login")
}

// RequestReset creates (or throttles) a reset token and emails the link.
// Unknown emails are a silent no-op.
func RequestReset(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		return nil // no account: reveal nothing
	}
	plain, err := CreateResetToken(ctx, email)
	if err != nil || plain == "" {
		return err // "" = throttled within 60s, previous link still valid
	}
	link := appURL(ctx) + "/reset-password/" + plain + "?email=" + url.QueryEscape(email)
	return mail.To(user).Send(ctx, mails.ResetPassword{
		Name: user.Name, URL: link, Minutes: int(resetTokenLifetime.Minutes()),
	})
}

// CreateResetToken stores a bcrypt hash of a fresh random token, replacing
// any previous one. Returns "" when throttled (a token was created <60s ago).
func CreateResetToken(ctx context.Context, email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if existing, err := model.Query[models.PasswordResetToken]().WhereEq("email", email).First(ctx); err == nil {
		if existing.CreatedAt != nil && time.Since(*existing.CreatedAt) < resetResendGap {
			return "", nil
		}
		if err := model.Delete(ctx, &existing); err != nil {
			return "", err
		}
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	plain := hex.EncodeToString(raw)
	hashed, err := hash.Make(ctx, plain)
	if err != nil {
		return "", err
	}
	now := time.Now()
	row := models.PasswordResetToken{ID: email, Token: hashed, CreatedAt: &now}
	if err := model.Create(ctx, &row); err != nil {
		return "", err
	}
	return plain, nil
}

// ValidateResetToken checks a token without consuming it (reset page).
func ValidateResetToken(ctx context.Context, email, plain string) error {
	_, err := lookupResetToken(ctx, email, plain)
	return err
}

func lookupResetToken(ctx context.Context, email, plain string) (*models.PasswordResetToken, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	row, err := model.Query[models.PasswordResetToken]().WhereEq("email", email).First(ctx)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if row.CreatedAt == nil || time.Since(*row.CreatedAt) > resetTokenLifetime {
		return nil, ErrInvalidToken
	}
	if !hash.Check(plain, row.Token) {
		return nil, ErrInvalidToken
	}
	return &row, nil
}

// ConsumeResetToken verifies the token, sets the new password, deletes the
// token (single-use), and clears the remember token.
func ConsumeResetToken(ctx context.Context, email, plain, newPassword string) error {
	row, err := lookupResetToken(ctx, email, plain)
	if err != nil {
		return err
	}
	user, err := model.Query[models.User]().WhereEq("email", row.ID).First(ctx)
	if err != nil {
		return ErrInvalidToken
	}
	hashed, err := hash.Make(ctx, newPassword)
	if err != nil {
		return err
	}
	user.Password = hashed
	user.RememberToken = nil
	if err := model.Save(ctx, &user); err != nil {
		return err
	}
	return model.Delete(ctx, row)
}

// --- Email verification (PHP verify-email/{id}/{hash}, signed, throttle) ---

func ShowVerifyNotice(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	return inertia.Render("VerifyEmail", inertia.Props{
		"email":    user.Email,
		"verified": user.EmailVerifiedAt != nil,
	})
}

// Verify handles GET /verify-email/{id}/{hash}?expires=..&signature=..
func Verify(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Back().WithError("email", "The verification link is invalid.")
	}
	expires, _ := strconv.ParseInt(r.URL.Query().Get("expires"), 10, 64)
	if err := VerifyEmailAddress(r, id, r.PathValue("hash"), expires, r.URL.Query().Get("signature")); err != nil {
		return web.Back().WithError("email", err.Error())
	}
	inertia.Flash(r, "toast", "Email verified. Thank you!")
	return web.RedirectRoute("dashboard")
}

// Resend handles POST /email/verification-notification.
func Resend(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		inertia.Flash(r, "toast", "Your email is already verified.")
		return web.Back()
	}
	if err := SendVerification(r, user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Verification link has been resent.")
	return web.Back()
}

// SendVerification emails a fresh signed verification link.
func SendVerification(ctx context.Context, user *models.User) error {
	return mail.To(user).Send(ctx, mails.VerifyEmail{
		Name: user.Name, URL: VerificationURL(ctx, user),
	})
}

// VerificationURL builds the PHP-shaped signed link:
// /verify-email/{id}/{sha1(email)}?expires={unix}&signature={hmac}
func VerificationURL(ctx context.Context, user *models.User) string {
	expires := time.Now().Add(verifyLifetime).Unix()
	hashHex := emailHash(user.Email)
	sig := sign(ctx, user.ID, hashHex, expires)
	return fmt.Sprintf("%s/verify-email/%d/%s?expires=%d&signature=%s",
		appURL(ctx), user.ID, hashHex, expires, sig)
}

// VerifyEmailAddress validates signature+expiry+hash and stamps
// email_verified_at. Idempotent for an already-verified user.
func VerifyEmailAddress(ctx context.Context, id int64, hashHex string, expires int64, signature string) error {
	if expires <= 0 || time.Now().Unix() > expires {
		return errors.New("The verification link has expired. Please request a new link.")
	}
	expected := sign(ctx, id, hashHex, expires)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(signature)) != 1 {
		return errors.New("The verification link is invalid.")
	}
	user, err := model.Query[models.User]().WhereEq("id", id).First(ctx)
	if err != nil {
		return errors.New("The verification link is invalid.")
	}
	if subtle.ConstantTimeCompare([]byte(emailHash(user.Email)), []byte(hashHex)) != 1 {
		return errors.New("The verification link is invalid.")
	}
	if user.EmailVerifiedAt == nil {
		now := time.Now()
		user.EmailVerifiedAt = &now
		return model.Save(ctx, &user)
	}
	return nil
}

func emailHash(email string) string {
	sum := sha1.Sum([]byte(strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(sum[:])
}

func sign(ctx context.Context, id int64, hashHex string, expires int64) string {
	key := ""
	if cfg := config.From(ctx); cfg != nil {
		key = cfg.App.Key
	}
	mac := hmac.New(sha256.New, []byte(key))
	fmt.Fprintf(mac, "%d.%s.%d", id, hashHex, expires)
	return hex.EncodeToString(mac.Sum(nil))
}

func appURL(ctx context.Context) string {
	if cfg := config.From(ctx); cfg != nil && cfg.App.URL != "" {
		return strings.TrimSuffix(cfg.App.URL, "/")
	}
	return "https://sms.softcents.com"
}

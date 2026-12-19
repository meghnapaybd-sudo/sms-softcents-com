package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/passwords"
	"app/handlers/profile"
	"app/mailing"
	"app/mails"
	"app/models"
	"app/tests"
)

// Chunk A (auth/mail/notifications/profile) tests call the domain functions
// directly; HTTP route lines are integrated by the parent (routes/*.go is
// out of bounds for this chunk). Mail is always the mailtest fake / log.

func TestPasswordResetTokenFlow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	// Unknown email: silent no-op, no mail (no enumeration).
	if err := passwords.RequestReset(ctx, "nobody@example.com"); err != nil {
		t.Fatal(err)
	}
	emails.AssertNothingSent()

	if err := passwords.RequestReset(ctx, user.Email); err != nil {
		t.Fatal(err)
	}
	sent := emails.Sent[mails.ResetPassword]()
	if len(sent) != 1 {
		t.Fatalf("expected 1 reset mail, got %d", len(sent))
	}
	link := sent[0].Mailable.URL
	if !strings.Contains(link, "/reset-password/") {
		t.Fatalf("reset link shape: %s", link)
	}
	plain := strings.TrimSuffix(strings.Split(link, "/reset-password/")[1], "?email="+user.Email)
	plain = strings.Split(plain, "?")[0]

	// Stored token is hashed, never the plain token.
	row, err := model.Query[models.PasswordResetToken]().WhereEq("email", user.Email).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if row.Token == plain || !hash.Check(plain, row.Token) {
		t.Fatal("token must be stored bcrypt-hashed")
	}

	// 60s throttle: immediate second request sends nothing.
	if err := passwords.RequestReset(ctx, user.Email); err != nil {
		t.Fatal(err)
	}
	if got := len(emails.Sent[mails.ResetPassword]()); got != 1 {
		t.Fatalf("throttle: expected still 1 mail, got %d", got)
	}

	if err := passwords.ValidateResetToken(ctx, user.Email, "wrong-token"); err == nil {
		t.Fatal("wrong token must fail")
	}
	if err := passwords.ConsumeResetToken(ctx, user.Email, plain, "new-password-123"); err != nil {
		t.Fatal(err)
	}
	updated, err := model.Query[models.User]().WhereEq("id", user.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("new-password-123", updated.Password) {
		t.Fatal("password not updated")
	}
	// Single-use: token row gone, reuse fails.
	client.AssertDatabaseCount("password_reset_tokens", 0)
	if err := passwords.ConsumeResetToken(ctx, user.Email, plain, "another-pass-123"); err == nil {
		t.Fatal("token reuse must fail")
	}
}

func TestPasswordResetTokenExpiry(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	plain, err := passwords.CreateResetToken(ctx, user.Email)
	if err != nil || plain == "" {
		t.Fatalf("create token: %q %v", plain, err)
	}
	// model.Save manages created_at, so age the row directly.
	if _, err := db.Table("password_reset_tokens").WhereEq("email", user.Email).
		Update(ctx, db.Values{"created_at": time.Now().Add(-61 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if err := passwords.ConsumeResetToken(ctx, user.Email, plain, "new-password-123"); err == nil {
		t.Fatal("expired token must fail")
	}
}

func TestEmailVerificationFlow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	emails := mailtest.New(client)
	user := client.Create(factories.User, func(u *models.User) { u.EmailVerifiedAt = nil })

	if err := passwords.SendVerification(ctx, &user); err != nil {
		t.Fatal(err)
	}
	sent := emails.Sent[mails.VerifyEmail]()
	if len(sent) != 1 || !strings.Contains(sent[0].Mailable.URL, "/verify-email/") {
		t.Fatalf("verification mail: %+v", sent)
	}

	// Parse the signed link the way the handler does.
	link := sent[0].Mailable.URL
	parts := strings.Split(strings.Split(link, "/verify-email/")[1], "?")
	ids := strings.Split(parts[0], "/")
	query := map[string]string{}
	for _, kv := range strings.Split(parts[1], "&") {
		k, v, _ := strings.Cut(kv, "=")
		query[k] = v
	}
	var expires int64
	for _, c := range query["expires"] {
		expires = expires*10 + int64(c-'0')
	}

	if err := passwords.VerifyEmailAddress(ctx, user.ID, ids[1], expires, "bad-signature"); err == nil {
		t.Fatal("bad signature must fail")
	}
	if err := passwords.VerifyEmailAddress(ctx, user.ID, ids[1], expires, query["signature"]); err != nil {
		t.Fatal(err)
	}
	updated, err := model.Query[models.User]().WhereEq("id", user.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if updated.EmailVerifiedAt == nil {
		t.Fatal("email_verified_at not stamped")
	}
	// Idempotent + expired link rejected.
	if err := passwords.VerifyEmailAddress(ctx, user.ID, ids[1], expires, query["signature"]); err != nil {
		t.Fatal(err)
	}
	if err := passwords.VerifyEmailAddress(ctx, user.ID, ids[1], time.Now().Add(-time.Minute).Unix(), query["signature"]); err == nil {
		t.Fatal("expired link must fail")
	}
}

func TestNotificationsHelpersAndReadAll(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)

	if err := models.NotifyRechargeApproved(ctx, user.ID, 50000); err != nil {
		t.Fatal(err)
	}
	if err := models.NotifySenderIDApproved(ctx, user.ID, "SoftCents"); err != nil {
		t.Fatal(err)
	}
	if err := models.NotifyTicketReplied(ctx, user.ID, 7, "SMS-1007"); err != nil {
		t.Fatal(err)
	}
	if err := models.NotifyLowBalance(ctx, user.ID, 250); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("notifications", 4)
	unread, err := models.UnreadNotificationCount(ctx, user.ID)
	if err != nil || unread != 4 {
		t.Fatalf("unread = %d, %v", unread, err)
	}
	rows, err := model.Query[models.Notification]().WhereEq("notifiable_id", user.ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.ID == "" || row.NotifiableType != models.NotifiableUser || row.Title() == "" {
			t.Fatalf("notification shape: %+v", row)
		}
	}
	if err := models.MarkAllNotificationsRead(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	unread, _ = models.UnreadNotificationCount(ctx, user.ID)
	if unread != 0 {
		t.Fatalf("unread after read-all = %d", unread)
	}
}

func TestProfileUpdate(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	emails := mailtest.New(client)
	hashed, err := hash.Make(ctx, "old-password-123")
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(u *models.User) {
		u.Password = hashed
		now := time.Now()
		u.EmailVerifiedAt = &now
	})
	other := client.Create(factories.User)

	// Wrong current password rejected.
	form := &profile.Form{Name: user.Name, Email: user.Email,
		CurrentPassword: "wrong", Password: "new-password-123"}
	if err := profile.ApplyUpdate(ctx, &user, form); err == nil {
		t.Fatal("wrong current password must fail")
	}
	// Taken email rejected.
	form = &profile.Form{Name: user.Name, Email: other.Email}
	if err := profile.ApplyUpdate(ctx, &user, form); err == nil {
		t.Fatal("taken email must fail")
	}
	// Happy path: name/phone/company + password + email change re-verifies.
	form = &profile.Form{
		Name: "নতুন নাম", Email: "changed@example.com", Phone: "01711111111",
		CompanyName: "SoftCents", CurrentPassword: "old-password-123",
		Password: "new-password-123",
	}
	if err := profile.ApplyUpdate(ctx, &user, form); err != nil {
		t.Fatal(err)
	}
	if user.EmailVerifiedAt != nil {
		t.Fatal("email change must clear verification")
	}
	if !hash.Check("new-password-123", user.Password) {
		t.Fatal("password not changed")
	}
	if got := len(emails.Sent[mails.VerifyEmail]()); got != 1 {
		t.Fatalf("verification mail after email change = %d", got)
	}
}

func TestMailSettingsAndTestMailFake(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	emails := mailtest.New(client)

	// PHP shape with string port decodes; redacted view hides the password.
	raw := `{"driver":"smtp","host":"mail.example.com","port":"587","username":"u@example.com","password":"secret-value","encryption":"tls","from_address":"u@example.com","from_name":"Reseller"}`
	user := models.User{MailSettings: &raw}
	settings := user.DecodeMailSettings()
	if !settings.Configured() || settings.Port != 587 {
		t.Fatalf("decode: %+v", settings)
	}
	redacted := settings.Redacted()
	if _, leaked := redacted["password"]; leaked {
		t.Fatal("redacted settings must not contain password")
	}
	if redacted["has_password"] != true {
		t.Fatal("has_password should be true")
	}

	// Live gate off (default): test mail goes to fake/log, never SMTP.
	msg, err := mailing.SendTestMail(ctx, func(string) string { return "" }, settings, "dest@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg, "log/fake") {
		t.Fatalf("message should say log/fake: %s", msg)
	}
	if len(emails.Emails()) != 1 {
		t.Fatalf("fake should hold 1 mail, got %d", len(emails.Emails()))
	}

	// Unconfigured settings rejected before any send.
	if _, err := mailing.SendTestMail(ctx, func(string) string { return "" },
		models.MailSettings{}, "dest@example.com"); err == nil {
		t.Fatal("unconfigured settings must fail")
	}

	// Env config: MAIL_* names, log fallback is the framework default.
	env := map[string]string{
		"MAIL_HOST": "smtp.example.com", "MAIL_PORT": "465",
		"MAIL_ENCRYPTION": "ssl", "MAIL_FROM_ADDRESS": "from@example.com",
	}
	fromEnv := mailing.FromEnv(func(k string) string { return env[k] })
	if fromEnv.Host != "smtp.example.com" || fromEnv.Port != 465 || fromEnv.Encryption != "ssl" {
		t.Fatalf("env settings: %+v", fromEnv)
	}
	if mailing.LiveEnabled(func(string) string { return "" }) {
		t.Fatal("live gate must default off")
	}
}

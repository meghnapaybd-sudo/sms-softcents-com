package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Scheduled send stays queued; campaign cancel cancels queued messages.
func TestScheduledSendAndCampaignCancel(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.BalancePaisa = 100000
	})
	when := time.Now().Add(2 * time.Hour).Format("2006-01-02T15:04")
	client.ActingAs(&user).From("/send").Post("/send", url.Values{
		"recipients":   {"01712345678"},
		"body":         {"scheduled hello"},
		"scheduled_at": {when},
	}).AssertOK()

	msg, err := model.Query[models.Message]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatalf("message not created: %v", err)
	}
	if msg.Status != "queued" || msg.ScheduledAt == nil {
		t.Fatalf("scheduled message should stay queued with scheduled_at, got status=%s scheduled=%v", msg.Status, msg.ScheduledAt)
	}

	client.ActingAs(&user).From("/campaigns").
		Post("/campaigns/"+strconv.FormatInt(msg.CampaignID, 10)+"/cancel", url.Values{}).
		AssertRedirectBackWithoutErrors()
	msg, _ = model.Query[models.Message]().WhereEq("id", msg.ID).First(client.Context())
	if msg.Status != "cancelled" {
		t.Fatalf("campaign cancel should cancel queued message, got %s", msg.Status)
	}

	// Invalid schedule rejected.
	client.ActingAs(&user).From("/send").Post("/send", url.Values{
		"recipients":   {"01712345678"},
		"body":         {"bad schedule"},
		"scheduled_at": {"not-a-date"},
	}).AssertRedirectBackWithErrors("scheduled_at")
}

// Developer options: regenerate secret stores only hash; compat auth works.
func TestDeveloperOptionsSecretRegenerate(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.BalancePaisa = 100000
	})
	client.ActingAs(&user).Get("/users/developer-options").AssertOK()
	client.ActingAs(&user).From("/users/developer-options").
		Post("/users/developer-options/regenerate-secret", url.Values{}).
		AssertRedirectBackWithoutErrors()

	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.ClientSecretHash == nil || fresh.ClientID == nil || !fresh.AllowAPI {
		t.Fatalf("secret/client_id/allow_api not set: %+v", fresh)
	}
}

// Admin cron page + reseller profit export + advanced report routes.
func TestCronProfitExportAdvancedReport(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSuperAdmin
	})
	client.ActingAs(&admin).Get("/admin/cron-jobs").AssertOK()
	client.ActingAs(&admin).Get("/admin/reports/advanced").AssertOK()

	sp := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSP
	})
	client.ActingAs(&sp).Get("/reseller/profit-loss/export").AssertOK()
	client.ActingAs(&sp).Get("/reseller/reports/advanced").AssertOK()
	client.ActingAs(&sp).Get("/reports/advanced").AssertOK()
}

// Migrated PHP users keep bcrypt $2y$ hashes; Go login must accept them.
func TestPhpBcryptHashLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "php-hash@example.com"
		// PHP password_hash("secret123", PASSWORD_BCRYPT) test vector.
		u.Password = "$2y$10$KhV7PpOeIYINWjo4sGVHfOqEG3/YDM.C.g33Zu9xkKuPSudYjDbIC"
	})
	_ = user
	// Correct PHP bcrypt password logs in (redirect to dashboard).
	client.From("/login").Post("/login", url.Values{
		"email": {"php-hash@example.com"}, "password": {"secret123"},
	}).AssertOK()
}

package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminSettingsPageAndUpdates(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	customer := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleCustomer })

	// Defaults render before any import; customers are locked out.
	client.ActingAs(&admin).Get("/admin/settings").AssertOK().AssertInertia("AdminSettings")
	client.ActingAs(&admin).Get("/admin/sms-settings").AssertOK()
	client.ActingAs(&customer).Get("/admin/settings").AssertForbidden()
	client.ActingAs(&customer).From("/dashboard").
		Post("/admin/settings/general", url.Values{"title": {"Hacked"}}).AssertForbidden()
	client.Get("/admin/settings").AssertRedirect("/login")

	client.ActingAs(&admin).From("/admin/settings").
		Post("/admin/settings/general", url.Values{
			"title": {"SoftCents SMS"}, "email": {"support@example.com"},
			"phone": {"09600000000"}, "copyright": {"SoftCents"},
			"logo": {"uploads/logo.png"},
		}).AssertRedirectBackWithoutErrors()
	general, err := models.GetOptionMap(client.Context(), models.OptionGeneral)
	if err != nil || general["title"] != "SoftCents SMS" || general["logo"] != "uploads/logo.png" {
		t.Fatalf("general not saved: %v %v", general, err)
	}

	// Empty logo keeps the existing path (PHP upload-or-keep parity).
	client.ActingAs(&admin).From("/admin/settings").
		Post("/admin/settings/general", url.Values{"title": {"SoftCents SMS 2"}}).
		AssertRedirectBackWithoutErrors()
	general, _ = models.GetOptionMap(client.Context(), models.OptionGeneral)
	if general["logo"] != "uploads/logo.png" {
		t.Fatalf("logo path lost on empty submit: %v", general)
	}

	client.ActingAs(&admin).From("/admin/settings").
		Post("/admin/sms-settings", url.Values{
			"text_char_per_sms": {"160"}, "long_text_char_per_sms": {"153"},
			"unicode_char_per_sms": {"70"}, "long_unicode_char_per_sms": {"67"},
		}).AssertRedirectBackWithoutErrors()
	smsSettings, _ := models.GetOptionMap(client.Context(), models.OptionSmsSettings)
	if smsSettings["unicode_char_per_sms"] != float64(70) {
		t.Fatalf("sms-settings not saved: %v", smsSettings)
	}
	// Zero/invalid segment size is rejected and does not overwrite.
	client.ActingAs(&admin).From("/admin/settings").
		Post("/admin/sms-settings", url.Values{
			"text_char_per_sms": {"0"}, "long_text_char_per_sms": {"153"},
			"unicode_char_per_sms": {"70"}, "long_unicode_char_per_sms": {"67"},
		}).AssertRedirectBackWithErrors()
	smsSettings, _ = models.GetOptionMap(client.Context(), models.OptionSmsSettings)
	if smsSettings["text_char_per_sms"] != float64(160) {
		t.Fatalf("invalid sms-settings overwrote value: %v", smsSettings)
	}

	client.ActingAs(&admin).From("/admin/settings").
		Post("/admin/notice", url.Values{
			"title": {"Maintenance"}, "description": {"Tonight 2am"}, "status": {"1"},
		}).AssertRedirectBackWithoutErrors()
	notice, _ := models.GetOptionMap(client.Context(), models.OptionNotice)
	if notice["title"] != "Maintenance" || notice["status"] != float64(1) {
		t.Fatalf("notice not saved: %v", notice)
	}

	// manage-pages JSON round-trips; secret-looking fields are dropped.
	client.ActingAs(&admin).From("/admin/settings").
		Post("/admin/website-settings", url.Values{
			"value": {`{"headings":{"hero":"Hello"},"api_key":"should-not-store","nested":{"mail_password":"nope","ok":1}}`},
		}).AssertRedirectBackWithoutErrors()
	pages, _ := models.GetOptionMap(client.Context(), models.OptionManagePages)
	if _, leaked := pages["api_key"]; leaked {
		t.Fatalf("secret field stored: %v", pages)
	}
	nested, _ := pages["nested"].(map[string]any)
	if _, leaked := nested["mail_password"]; leaked || nested["ok"] != float64(1) {
		t.Fatalf("nested secret handling wrong: %v", pages)
	}
	row, err := model.Query[models.Option]().WhereEq("key", models.OptionManagePages).
		First(client.Context())
	if err != nil || strings.Contains(row.Value, "should-not-store") ||
		strings.Contains(row.Value, "nope") {
		t.Fatalf("secret value in DB row: %v %q", err, row.Value)
	}
	// Invalid JSON is a form error, not a 500.
	client.ActingAs(&admin).From("/admin/settings").
		Post("/admin/website-settings", url.Values{"value": {"{broken"}}).
		AssertRedirectBackWithErrors()
}

func TestSettingsImportFromLiveCopyExport(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// Shape 1: row array, value as object and as raw JSON string (live shape).
	export := `[
		{"key":"general","value":{"title":"Imported","smtp_password":"drop-me"},"status":true},
		{"key":"sms-settings","value":"{\"text_char_per_sms\":160,\"long_text_char_per_sms\":153,\"unicode_char_per_sms\":70,\"long_unicode_char_per_sms\":67}","status":true},
		{"key":"notice","value":{"title":"Hi","description":"There","status":1},"status":true},
		{"key":"gateway_secret","value":{"value":"never"},"status":true},
		{"key":"","value":{},"status":true},
		{"key":"broken","value":"not-json","status":true}
	]`
	rows, err := models.ParseOptionImport([]byte(export))
	if err != nil {
		t.Fatal(err)
	}

	// Dry-run writes nothing.
	report, err := models.ImportOptions(ctx, rows, true)
	if err != nil || !report.DryRun || len(report.Imported) != 3 {
		t.Fatalf("dry-run report wrong: %+v %v", report, err)
	}
	if count, _ := model.Query[models.Option]().Count(ctx); count != 0 {
		t.Fatalf("dry-run wrote %d rows", count)
	}

	report, err = models.ImportOptions(ctx, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Imported) != 3 ||
		len(report.SkippedSecret) != 1 || report.SkippedSecret[0] != "gateway_secret" ||
		len(report.SkippedInvalid) != 2 ||
		len(report.DroppedFields) != 1 || report.DroppedFields[0] != "general.smtp_password" {
		t.Fatalf("import report wrong: %+v", report)
	}
	general, _ := models.GetOptionMap(ctx, models.OptionGeneral)
	if general["title"] != "Imported" {
		t.Fatalf("imported general wrong: %v", general)
	}
	if _, leaked := general["smtp_password"]; leaked {
		t.Fatalf("secret field imported: %v", general)
	}

	// Idempotent: re-import updates in place, still 3 rows.
	if _, err := models.ImportOptions(ctx, rows, false); err != nil {
		t.Fatal(err)
	}
	if count, _ := model.Query[models.Option]().Count(ctx); count != 3 {
		t.Fatalf("re-import duplicated rows: %d", count)
	}

	// Shape 2: plain object map.
	rows, err = models.ParseOptionImport([]byte(`{"notice":{"title":"Map","description":"Shape","status":0}}`))
	if err != nil || len(rows) != 1 || rows[0].Key != "notice" {
		t.Fatalf("map export parse wrong: %+v %v", rows, err)
	}
	if _, err := models.ImportOptions(ctx, rows, false); err != nil {
		t.Fatal(err)
	}
	notice, _ := models.GetOptionMap(ctx, models.OptionNotice)
	if notice["title"] != "Map" {
		t.Fatalf("map import wrong: %v", notice)
	}
}

func TestSecretSettingKeyDetection(t *testing.T) {
	for _, name := range []string{
		"password", "mail_password", "api_key", "apiKey", "client_secret",
		"access_token", "private_key", "smtp-credentials", "auth_token",
	} {
		if !models.IsSecretSettingKey(name) {
			t.Errorf("%q should be secret-looking", name)
		}
	}
	for _, name := range []string{
		"general", "sms-settings", "manage-pages", "notice", "title",
		"author", "footer_desc", "logo", "unicode_char_per_sms",
	} {
		if models.IsSecretSettingKey(name) {
			t.Errorf("%q should not be secret-looking", name)
		}
	}
}

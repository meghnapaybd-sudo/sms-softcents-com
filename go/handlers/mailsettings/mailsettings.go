// Package mailsettings is the SP/SSP mail-settings page (PHP
// SP/SSP\MailSettingController): per-reseller SMTP config stored in
// users.mail_settings, plus send-test-mail. The SMTP password is write-only:
// it is never sent back to the frontend, and leaving it blank on update
// keeps the saved one. Test mail only leaves the server when MAIL_LIVE=true
// (see app/mailing); otherwise it goes to the log/fake mailer.
package mailsettings

import (
	"os"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mailing"
	"app/models"
)

type Form struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Encryption  string `json:"encryption"`
	FromAddress string `json:"from_address"`
	FromName    string `json:"from_name"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Host, rule.Required, rule.Max(191)),
		rule.Field(&f.Port, rule.Required),
		rule.Field(&f.Username, rule.Required, rule.Max(191)),
		rule.Field(&f.Password, rule.Max(191)),
		rule.Field(&f.Encryption, rule.Max(10)),
		rule.Field(&f.FromAddress, rule.Required, rule.Email, rule.Max(191)),
		rule.Field(&f.FromName, rule.Required, rule.Max(191)),
	)
}

type TestForm struct {
	TestEmail string `json:"test_email" transform:"lowercase"`
}

func (f *TestForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.TestEmail, rule.Required, rule.Email))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	return inertia.Render("MailSettings", inertia.Props{
		"settings":  user.DecodeMailSettings().Redacted(),
		"live":      mailing.LiveEnabled(os.Getenv),
		"own_email": user.Email,
	})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	encryption := strings.ToLower(strings.TrimSpace(form.Encryption))
	if encryption != "tls" && encryption != "ssl" && encryption != "none" {
		return web.Back().WithError("encryption", "Encryption must be tls, ssl or none.")
	}
	user := models.CurrentUser(r)
	password := form.Password
	if password == "" {
		password = user.DecodeMailSettings().Password
	}
	if password == "" {
		return web.Back().WithError("password", "Enter the SMTP password.")
	}
	encoded := models.EncodeMailSettings(models.MailSettings{
		Driver: "smtp", Host: strings.TrimSpace(form.Host), Port: form.Port,
		Username: strings.TrimSpace(form.Username), Password: password,
		Encryption: encryption, FromAddress: strings.TrimSpace(form.FromAddress),
		FromName: strings.TrimSpace(form.FromName),
	})
	user.MailSettings = &encoded
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Mail settings updated.")
	return web.Back()
}

func SendTest(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TestForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	message, err := mailing.SendTestMail(r, os.Getenv, user.DecodeMailSettings(), form.TestEmail)
	if err != nil {
		return web.Back().WithError("test_email", err.Error())
	}
	inertia.Flash(r, "toast", message)
	return web.Back()
}

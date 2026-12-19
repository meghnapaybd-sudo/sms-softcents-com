// Package settings is the admin options/settings UI (PHP admin/settings,
// admin/sms-settings, admin/notice, admin/website-settings), backed by the
// `options` table. PHP system-settings rewrote .env from a form; that is
// deliberately NOT replicated — env/secret config stays server-side only.
package settings

import (
	"encoding/json"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/uploads"
)

// Index renders all four option groups on one page. Values come from
// GetOptionMap, so defaults show before the live-copy import runs and
// secret-looking fields can never reach the page.
func Index(r *web.Request) *web.Response {
	props := inertia.Props{}
	for _, key := range []string{
		models.OptionGeneral, models.OptionSmsSettings,
		models.OptionManagePages, models.OptionNotice,
	} {
		value, err := models.GetOptionMap(r, key)
		if err != nil {
			return web.Fail(err)
		}
		props[strings.ReplaceAll(key, "-", "_")] = value
	}
	return inertia.Render("AdminSettings", props)
}

func saved(r *web.Request, dropped []string, message string) *web.Response {
	if len(dropped) > 0 {
		message += " (secret-looking fields dropped: " +
			strings.Join(dropped, ", ") + ")"
	}
	inertia.Flash(r, "toast", message)
	return web.Back()
}

// ---- general (PHP SettingController: title required, rest optional) ----
// Logo/favicon/front-logo accept an image upload (logo_file /
// favicon_file / front_logo_file), stored under uploads/settings/ on
// the public disk with the path saved in the general option. The text
// path fields remain for imported/existing paths; an uploaded file wins
// over the text field, and an empty text field keeps the existing path.

type GeneralForm struct {
	Title      string `json:"title"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Copyright  string `json:"copyright"`
	DevelopBy  string `json:"develop_by"`
	FooterDesc string `json:"footer_desc"`
	Logo       string `json:"logo"`
	Favicon    string `json:"favicon"`
	FrontLogo  string `json:"front_logo"`

	LogoFile      *web.Upload `json:"logo_file"`
	FaviconFile   *web.Upload `json:"favicon_file"`
	FrontLogoFile *web.Upload `json:"front_logo_file"`
}

func (f *GeneralForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Email, rule.Max(50)),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.Copyright, rule.Max(50)),
		rule.Field(&f.DevelopBy, rule.Max(50)),
		rule.Field(&f.FooterDesc, rule.Max(250)),
		rule.Field(&f.Logo, rule.Max(500)),
		rule.Field(&f.Favicon, rule.Max(500)),
		rule.Field(&f.FrontLogo, rule.Max(500)),
		// Content-sniffed image checks; favicon also allows .ico.
		rule.Field(&f.LogoFile, rule.Image, rule.Max(uploads.MaxImageKB)),
		rule.Field(&f.FaviconFile,
			rule.Mimes("png", "jpg", "gif", "webp", "ico"),
			rule.Max(uploads.MaxFaviconKB)),
		rule.Field(&f.FrontLogoFile, rule.Image, rule.Max(uploads.MaxImageKB)),
	)
}

func UpdateGeneral(r *web.Request) *web.Response {
	form, err := r.Validate[GeneralForm]()
	if err != nil {
		return web.Fail(err)
	}
	current, err := models.GetOptionMap(r, models.OptionGeneral)
	if err != nil {
		return web.Fail(err)
	}
	keep := func(newValue, field string) string {
		if strings.TrimSpace(newValue) != "" {
			return newValue
		}
		if old, ok := current[field].(string); ok {
			return old
		}
		return ""
	}
	// Store uploads first; if anything later fails the new files are
	// removed again, and replaced old files are deleted only after the
	// option row has been saved.
	type storedImage struct{ field, oldPath, newPath string }
	var stored []storedImage
	store := func(field string, upload *web.Upload) (string, error) {
		if upload == nil {
			return "", nil
		}
		path, err := uploads.StoreImage(r, upload, "settings")
		if err != nil {
			return "", err
		}
		old, _ := current[field].(string)
		stored = append(stored, storedImage{field, old, path})
		return path, nil
	}
	cleanupNew := func() {
		for _, s := range stored {
			uploads.DeleteImage(r, s.newPath)
		}
	}
	logoPath, err := store("logo", form.LogoFile)
	if err != nil {
		cleanupNew()
		return web.Fail(err)
	}
	faviconPath, err := store("favicon", form.FaviconFile)
	if err != nil {
		cleanupNew()
		return web.Fail(err)
	}
	frontLogoPath, err := store("front_logo", form.FrontLogoFile)
	if err != nil {
		cleanupNew()
		return web.Fail(err)
	}
	uploadedOrKeep := func(uploaded, text, field string) string {
		if uploaded != "" {
			return uploaded
		}
		return keep(text, field)
	}
	value := map[string]any{
		"title": form.Title, "email": form.Email, "phone": form.Phone,
		"copyright": form.Copyright, "develop_by": form.DevelopBy,
		"footer_desc": form.FooterDesc,
		"logo":        uploadedOrKeep(logoPath, form.Logo, "logo"),
		"favicon":     uploadedOrKeep(faviconPath, form.Favicon, "favicon"),
		"front_logo":  uploadedOrKeep(frontLogoPath, form.FrontLogo, "front_logo"),
	}
	dropped, err := models.SetOptionMap(r, models.OptionGeneral, value, true)
	if err != nil {
		cleanupNew()
		return web.Fail(err)
	}
	for _, s := range stored {
		if s.oldPath != "" && s.oldPath != s.newPath {
			uploads.DeleteImage(r, s.oldPath)
		}
	}
	return saved(r, dropped, "General setting saved.")
}

// ---- sms-settings (PHP SoftcentsSmsSettingsController: 4 numerics) ----

type SmsForm struct {
	TextCharPerSms        int64 `json:"text_char_per_sms"`
	LongTextCharPerSms    int64 `json:"long_text_char_per_sms"`
	UnicodeCharPerSms     int64 `json:"unicode_char_per_sms"`
	LongUnicodeCharPerSms int64 `json:"long_unicode_char_per_sms"`
}

func (f *SmsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TextCharPerSms, rule.Required, rule.Min(1), rule.Max(1000)),
		rule.Field(&f.LongTextCharPerSms, rule.Required, rule.Min(1), rule.Max(1000)),
		rule.Field(&f.UnicodeCharPerSms, rule.Required, rule.Min(1), rule.Max(1000)),
		rule.Field(&f.LongUnicodeCharPerSms, rule.Required, rule.Min(1), rule.Max(1000)),
	)
}

func UpdateSms(r *web.Request) *web.Response {
	form, err := r.Validate[SmsForm]()
	if err != nil {
		return web.Fail(err)
	}
	value := map[string]any{
		"text_char_per_sms":         form.TextCharPerSms,
		"long_text_char_per_sms":    form.LongTextCharPerSms,
		"unicode_char_per_sms":      form.UnicodeCharPerSms,
		"long_unicode_char_per_sms": form.LongUnicodeCharPerSms,
	}
	dropped, err := models.SetOptionMap(r, models.OptionSmsSettings, value, true)
	if err != nil {
		return web.Fail(err)
	}
	return saved(r, dropped, "SMS setting saved.")
}

// ---- notice (PHP NoticeController: title, status, description) ----

type NoticeForm struct {
	Title       string `json:"title"`
	Status      int64  `json:"status"`
	Description string `json:"description"`
}

func (f *NoticeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Required, rule.Max(2000)),
	)
}

func UpdateNotice(r *web.Request) *web.Response {
	form, err := r.Validate[NoticeForm]()
	if err != nil {
		return web.Fail(err)
	}
	status := int64(0)
	if form.Status != 0 {
		status = 1
	}
	value := map[string]any{
		"title": form.Title, "status": status, "description": form.Description,
	}
	dropped, err := models.SetOptionMap(r, models.OptionNotice, value, status == 1)
	if err != nil {
		return web.Fail(err)
	}
	return saved(r, dropped, "Notice saved.")
}

// ---- manage-pages (PHP SoftcentsWebSettingController) ----
// PHP has ~30 heading/image fields; the value is edited as JSON here so the
// imported structure round-trips losslessly. Image upload is not replicated
// yet — existing image paths inside the JSON are preserved as-is.

type ManagePagesForm struct {
	Value string `json:"value"`
}

func (f *ManagePagesForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Value, rule.Required, rule.Max(200000)))
}

func UpdateManagePages(r *web.Request) *web.Response {
	form, err := r.Validate[ManagePagesForm]()
	if err != nil {
		return web.Fail(err)
	}
	var value map[string]any
	if err := json.Unmarshal([]byte(form.Value), &value); err != nil || value == nil {
		return web.Back().WithError("value", "Enter a valid JSON object.")
	}
	dropped, err := models.SetOptionMap(r, models.OptionManagePages, value, true)
	if err != nil {
		return web.Fail(err)
	}
	return saved(r, dropped, "Manage-pages setting saved.")
}

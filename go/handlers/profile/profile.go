// Package profile is the consolidated profile index/update for every role
// (PHP had separate user/admin profile controllers; SP/SSP share the same
// fields). Only the signed-in user's own profile is editable — the PHP
// update-by-id shape is deliberately not replicated.
package profile

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/currency"
	"app/handlers/passwords"
	"app/models"
	"app/sms"
	"app/uploads"
)

type Form struct {
	Name            string `json:"name"`
	Email           string `json:"email" transform:"lowercase"`
	Phone           string `json:"phone"`
	CompanyName     string `json:"company_name"`
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
	// PasswordConfirmation is the PHP Confirm password field; when a
	// new password is set it must match exactly.
	PasswordConfirmation string `json:"password_confirmation"`
	// Image is the optional avatar upload (PHP users.image). Nil when no
	// file is chosen, in which case the existing avatar is kept.
	Image *web.Upload `json:"image"`
	// CurrencyCode is the display-currency preference; a pointer so
	// forms that omit it leave the preference untouched. The value
	// "default" clears it back to the default currency (an empty
	// form value binds as absent, so it cannot mean "clear").
	CurrencyCode *string `json:"currency_code"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.CompanyName, rule.Max(255)),
		// Content-sniffed image check (JPEG/PNG/GIF/BMP/WebP; SVG and
		// renamed non-images are rejected), at most 2MB.
		rule.Field(&f.Image, rule.Image, rule.Max(uploads.MaxImageKB)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	plan, _ := model.Query[models.PlanSubscribe]().
		WhereEq("user_id", user.ID).With("plan").Latest().Latest("id").First(r)
	unread, _ := models.UnreadNotificationCount(r, user.ID)
	currencies, err := currency.Active(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Profile", inertia.Props{
		"profile": user, "plan": plan, "unreadNotifications": unread,
		"currencies": currencies,
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := ApplyUpdate(r, user, &form); err != nil {
		return web.Back().WithError("profile", err.Error())
	}
	inertia.Flash(r, "toast", "Profile updated.")
	return web.Back()
}

// ApplyUpdate validates uniqueness/current-password and saves. Changing the
// email clears email_verified_at and sends a fresh verification link.
func ApplyUpdate(ctx context.Context, user *models.User, form *Form) error {
	// Reload first: the session/ActingAs user can be a stale snapshot,
	// and saving it wholesale would wipe fields changed since (avatar,
	// balance) back to their old values.
	if user.ID > 0 {
		fresh, err := model.Find[models.User](ctx, user.ID)
		if err != nil {
			return err
		}
		*user = fresh
	}
	email := strings.ToLower(strings.TrimSpace(form.Email))
	if email != user.Email {
		taken, err := model.Query[models.User]().WhereEq("email", email).Count(ctx)
		if err != nil {
			return err
		}
		if taken > 0 {
			return errors.New("An account with this email already exists.")
		}
	}
	if form.Password != "" || form.CurrentPassword != "" {
		// Enforced when the confirm field is supplied (the profile
		// form always sends it and requires it client-side); API
		// callers that omit it keep the old behavior.
		if form.PasswordConfirmation != "" && form.Password != form.PasswordConfirmation {
			return errors.New("New password and confirm password do not match.")
		}
		if len(form.Password) < 8 {
			return errors.New("New password must be at least 8 characters.")
		}
		if !hash.Check(form.CurrentPassword, user.Password) {
			return errors.New("Current password does not match.")
		}
		hashed, err := hash.Make(ctx, form.Password)
		if err != nil {
			return err
		}
		user.Password = hashed
	}
	var phone *string
	if strings.TrimSpace(form.Phone) != "" {
		normalized, err := sms.NormalizeNumber(form.Phone)
		if err != nil {
			return errors.New("Enter a valid Bangladeshi mobile number (01XXXXXXXXX).")
		}
		phone = &normalized
	}
	if form.CurrencyCode != nil {
		code := strings.ToUpper(strings.TrimSpace(*form.CurrencyCode))
		if code == "" || code == "DEFAULT" {
			user.CurrencyCode = nil
		} else {
			active, err := model.Query[models.Currency]().
				WhereEq("code", code).WhereEq("status", true).Exists(ctx)
			if err != nil {
				return err
			}
			if !active {
				return errors.New("Selected currency not found.")
			}
			user.CurrencyCode = &code
		}
	}
	emailChanged := email != user.Email
	user.Name = strings.TrimSpace(form.Name)
	user.Email = email
	user.Phone = phone
	if strings.TrimSpace(form.CompanyName) != "" {
		company := strings.TrimSpace(form.CompanyName)
		user.CompanyName = &company
	}
	if emailChanged {
		user.EmailVerifiedAt = nil
	}
	// Avatar upload last, after every other check has passed, so a
	// rejected profile update never leaves a stored file behind.
	oldImage := ""
	if user.Image != nil {
		oldImage = *user.Image
	}
	newImage := ""
	if form.Image != nil {
		stored, err := uploads.StoreImage(ctx, form.Image, "avatars")
		if err != nil {
			return err
		}
		newImage = stored
		user.Image = &stored
	}
	if err := model.Save(ctx, user); err != nil {
		if newImage != "" {
			uploads.DeleteImage(ctx, newImage)
		}
		return err
	}
	if newImage != "" && oldImage != "" && oldImage != newImage {
		uploads.DeleteImage(ctx, oldImage)
	}
	if emailChanged {
		_ = passwords.SendVerification(ctx, user)
	}
	return nil
}

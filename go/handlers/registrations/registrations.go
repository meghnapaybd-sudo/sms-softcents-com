package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/sms"
)

type SignUp struct {
	Name                 string `json:"name"`
	Email                string `json:"email" transform:"lowercase"`
	Phone                string `json:"phone"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	// Terms mirrors the PHP 2-step register: step 1 shows the Terms &
	// Conditions, step 2 is the form, and `terms` is required server-side.
	Terms bool `json:"terms"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
		rule.Field(&f.Terms, rule.Accepted),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Register", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	var phone *string
	if form.Phone != "" {
		normalized, err := sms.NormalizeNumber(form.Phone)
		if err != nil {
			return web.Invalid("phone", "Enter a valid Bangladeshi mobile number (01XXXXXXXXX).")
		}
		phone = &normalized
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Phone:    phone,
		Role:     models.RoleCustomer,
		Password: hashed,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, auth.Registered[models.User]{User: user}); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

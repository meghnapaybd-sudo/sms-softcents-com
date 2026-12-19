// Package reseller serves SP/SSP downline management: children list/create,
// rate setting, and balance transfer (PHP sp/ssp customers + sub-resellers).
package reseller

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	children, err := model.Query[models.User]().
		WhereEq("parent_id", user.ID).
		Latest().Latest("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Reseller", inertia.Props{
		"children": children, "role": string(user.Role),
		"balance_paisa": user.BalancePaisa,
	})
}

type ChildForm struct {
	Name                 string  `json:"name"`
	Username             string  `json:"username"`
	Email                string  `json:"email"`
	Phone                string  `json:"phone"`
	Password             string  `json:"password"`
	PasswordConfirmation *string `json:"password_confirmation"`
	CompanyName          string  `json:"company_name"`
	Role                 string  `json:"role"`
	MaskingRatePaisa     int64   `json:"masking_rate_paisa"`
	NonMaskingRatePaisa  int64   `json:"non_masking_rate_paisa"`
}

func (f *ChildForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Username, rule.Max(50)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(30)),
		// Confirm Password is required only when the form sends the
		// field (the reseller create/edit pages do); older callers that
		// post password alone keep working.
		rule.Field(&f.Password, rule.Required, rule.Min(6)),
		rule.Field(&f.CompanyName, rule.Max(255)),
		rule.Field(&f.Role, rule.Max(20)),
	)
}

var usernameClean = regexp.MustCompile(`[^a-z0-9_]+`)

// normalizeUsername mirrors PHP: blank username is auto-derived from the
// email local part; the stored form is lowercase [a-z0-9_].
func normalizeUsername(raw, email string) string {
	u := strings.ToLower(strings.TrimSpace(raw))
	if u == "" {
		u = strings.ToLower(strings.SplitN(email, "@", 2)[0])
	}
	u = strings.Trim(usernameClean.ReplaceAllString(u, "_"), "_")
	if len(u) > 50 {
		u = u[:50]
	}
	return u
}

// uniqueUsername appends a numeric suffix until the username is free
// (users.username is unique). excludeID skips the row being edited.
func uniqueUsername(r *web.Request, base string, excludeID int64) (string, error) {
	if base == "" {
		base = "user"
	}
	candidate := base
	for i := 2; ; i++ {
		q := model.Query[models.User]().WhereEq("username", candidate)
		if excludeID > 0 {
			q = q.Where("id", "!=", excludeID)
		}
		exists, err := q.Exists(r)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s_%d", base, i)
	}
}

// Store creates a direct child: SP may create ssp or customer, SSP customer
// only, admin sp/ssp/customer. Rates default to the actor's own rates.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r)
	form, err := r.Validate[ChildForm]()
	if err != nil {
		return web.Fail(err)
	}
	role := models.Role(form.Role)
	if role == "" {
		role = models.RoleCustomer
	}
	allowed := map[models.Role]map[models.Role]bool{
		models.RoleSuperAdmin: {models.RoleSP: true, models.RoleSSP: true, models.RoleCustomer: true},
		models.RoleAdmin:      {models.RoleSP: true, models.RoleSSP: true, models.RoleCustomer: true},
		models.RoleSP:         {models.RoleSSP: true, models.RoleCustomer: true},
		models.RoleSSP:        {models.RoleCustomer: true},
	}
	if !allowed[actor.Role][role] {
		return web.Back().WithError("role", "You cannot create a user with this role.")
	}
	if form.PasswordConfirmation != nil && *form.PasswordConfirmation != form.Password {
		return web.Back().WithError("password_confirmation", "Confirm Password does not match.")
	}
	exists, err := model.Query[models.User]().WhereEq("email", form.Email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Back().WithError("email", "An account with this email already exists.")
	}
	// Explicit username must be free; auto-derived one gets a suffix.
	username := normalizeUsername(form.Username, form.Email)
	if strings.TrimSpace(form.Username) != "" {
		taken, err := model.Query[models.User]().WhereEq("username", username).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Back().WithError("username", "This username is already in use.")
		}
	} else {
		username, err = uniqueUsername(r, username, 0)
		if err != nil {
			return web.Fail(err)
		}
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	masking, nonMasking := form.MaskingRatePaisa, form.NonMaskingRatePaisa
	if masking == 0 {
		masking = actor.MaskingRatePaisa
	}
	if nonMasking == 0 {
		nonMasking = actor.NonMaskingRatePaisa
	}
	var phone *string
	if form.Phone != "" {
		phone = &form.Phone
	}
	var company *string
	if role == models.RoleSSP && strings.TrimSpace(form.CompanyName) != "" {
		company = &form.CompanyName
	}
	child := models.User{
		Name: form.Name, Username: &username, Email: form.Email, Phone: phone, Role: role,
		CompanyName: company,
		Password:    hashed, ParentID: &actor.ID, Status: "active", AllowAPI: true,
		MaskingRatePaisa: masking, NonMaskingRatePaisa: nonMasking,
	}
	if err := model.Create(r, &child); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "User created: "+child.Email)
	return web.Back()
}

type RateForm struct {
	MaskingRatePaisa    int64 `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64 `json:"non_masking_rate_paisa"`
}

func (f *RateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MaskingRatePaisa, rule.Min(0)),
		rule.Field(&f.NonMaskingRatePaisa, rule.Min(0)),
	)
}

func UpdateRate(r *web.Request) *web.Response {
	child, err := ownChild(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RateForm]()
	if err != nil {
		return web.Fail(err)
	}
	child.MaskingRatePaisa = form.MaskingRatePaisa
	child.NonMaskingRatePaisa = form.NonMaskingRatePaisa
	if err := model.Save(r, &child); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Rate has been updated.")
	return web.Back()
}

type RechargeForm struct {
	AmountPaisa int64  `json:"amount_paisa"`
	Type        string `json:"type"` // add, deduct
}

func (f *RechargeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AmountPaisa, rule.Required, rule.Min(100)),
		rule.Field(&f.Type, rule.Max(10)),
	)
}

var ErrInsufficient = errors.New("reseller: insufficient balance")

// Recharge transfers balance actor<->child atomically with ledger rows.
func Recharge(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	child, err := ownChild(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RechargeForm]()
	if err != nil {
		return web.Fail(err)
	}
	deduct := form.Type == "deduct"
	err = db.Transaction(r, func(ctx context.Context) error {
		actorBal, err := db.Table("users").WhereEq("id", actor.ID).LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		childBal, err := db.Table("users").WhereEq("id", child.ID).LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		if deduct {
			if childBal < form.AmountPaisa {
				return ErrInsufficient
			}
		} else if actorBal < form.AmountPaisa {
			return ErrInsufficient
		}
		sign := int64(1)
		if deduct {
			sign = -1
		}
		if _, err := db.Table("users").WhereEq("id", actor.ID).
			Increment(ctx, "balance_paisa", -sign*form.AmountPaisa); err != nil {
			return err
		}
		if _, err := db.Table("users").WhereEq("id", child.ID).
			Increment(ctx, "balance_paisa", sign*form.AmountPaisa); err != nil {
			return err
		}
		ref := fmt.Sprintf("TRX-%d-%d", actor.ID, child.ID)
		rows := []models.Transaction{
			{UserID: actor.ID, Type: "reseller_transfer", AmountPaisa: -sign * form.AmountPaisa,
				BalanceAfterPaisa: actorBal - sign*form.AmountPaisa, Reference: &ref},
			{UserID: child.ID, Type: "reseller_transfer", AmountPaisa: sign * form.AmountPaisa,
				BalanceAfterPaisa: childBal + sign*form.AmountPaisa, Reference: &ref},
		}
		return model.CreateMany(ctx, rows)
	})
	if errors.Is(err, ErrInsufficient) {
		return web.Back().WithError("amount_paisa", "Insufficient balance.")
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Balance transferred.")
	return web.Back()
}

func ownChild(r *web.Request) (models.User, error) {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return models.User{}, err
	}
	actor := models.CurrentUser(r)
	return model.Query[models.User]().
		WhereEq("id", r.PathValue("child")).
		WhereEq("parent_id", actor.ID).
		First(r)
}

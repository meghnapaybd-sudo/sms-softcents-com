// Package reseller serves SP/SSP downline management: children list/create,
// rate setting, and balance transfer (PHP sp/ssp customers + sub-resellers).
package reseller

import (
	"context"
	"errors"
	"fmt"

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
	Name                string `json:"name"`
	Email               string `json:"email"`
	Phone               string `json:"phone"`
	Password            string `json:"password"`
	Role                string `json:"role"`
	MaskingRatePaisa    int64  `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64  `json:"non_masking_rate_paisa"`
}

func (f *ChildForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Password, rule.Required, rule.Min(6)),
		rule.Field(&f.Role, rule.Max(20)),
	)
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
		models.RoleAdmin: {models.RoleSP: true, models.RoleSSP: true, models.RoleCustomer: true},
		models.RoleSP:    {models.RoleSSP: true, models.RoleCustomer: true},
		models.RoleSSP:   {models.RoleCustomer: true},
	}
	if !allowed[actor.Role][role] {
		return web.Back().WithError("role", "এই role-এর user আপনি তৈরি করতে পারবেন না।")
	}
	exists, err := model.Query[models.User]().WhereEq("email", form.Email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Back().WithError("email", "এই email দিয়ে আগেই account আছে।")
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
	child := models.User{
		Name: form.Name, Email: form.Email, Phone: phone, Role: role,
		Password: hashed, ParentID: &actor.ID, Status: "active", AllowAPI: true,
		MaskingRatePaisa: masking, NonMaskingRatePaisa: nonMasking,
	}
	if err := model.Create(r, &child); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "User তৈরি হয়েছে: "+child.Email)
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
	inertia.Flash(r, "toast", "Rate আপডেট হয়েছে।")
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
		return web.Back().WithError("amount_paisa", "Balance যথেষ্ট নয়।")
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Balance transfer হয়েছে।")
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

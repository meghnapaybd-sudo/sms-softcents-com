package reseller

// Child edit page + tariff bulk update + traffic CSV export (PHP
// sp/ssp ssps|customers edit, tariffs bulk modal, reports export).
// Downline isolation is unchanged: only a direct child
// (parent_id = actor) can be edited or bulk-tariffed; anyone else is
// a 404 and no row is touched.

import (
	"strconv"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func manageHref(role models.Role) string {
	if role == models.RoleSSP {
		return "/reseller/sub-resellers"
	}
	return "/reseller/customers"
}

// ChildEdit renders the edit page for one direct child (SSP or
// customer). Another reseller's child is a 404 via ownChild.
func ChildEdit(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	child, err := ownChild(r)
	if err != nil {
		return web.Fail(err)
	}
	props := childPageProps(actor)
	props["child"] = child
	props["manage_href"] = manageHref(child.Role)
	return inertia.Render("ResellerChildEdit", props)
}

type ChildEditForm struct {
	Name                 string  `json:"name"`
	Username             string  `json:"username"`
	Email                string  `json:"email"`
	Phone                string  `json:"phone"`
	Password             string  `json:"password"`
	PasswordConfirmation *string `json:"password_confirmation"`
	CompanyName          string  `json:"company_name"`
	Status               string  `json:"status"`
	MaskingRatePaisa     int64   `json:"masking_rate_paisa"`
	NonMaskingRatePaisa  int64   `json:"non_masking_rate_paisa"`
}

func (f *ChildEditForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Username, rule.Max(50)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(30)),
		// Blank password keeps the current one (PHP edit form).
		rule.Field(&f.Password, rule.Max(255)),
		rule.Field(&f.CompanyName, rule.Max(255)),
		rule.Field(&f.Status, rule.Max(20)),
		rule.Field(&f.MaskingRatePaisa, rule.Min(0)),
		rule.Field(&f.NonMaskingRatePaisa, rule.Min(0)),
	)
}

// ChildUpdate saves the edit form for one direct child.
func ChildUpdate(r *web.Request) *web.Response {
	child, err := ownChild(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ChildEditForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Password != "" {
		if len(form.Password) < 6 {
			return web.Back().WithError("password", "Password must be at least 6 characters.")
		}
		if form.PasswordConfirmation != nil && *form.PasswordConfirmation != form.Password {
			return web.Back().WithError("password_confirmation", "Confirm Password does not match.")
		}
	}
	status := strings.ToLower(strings.TrimSpace(form.Status))
	if status != "" && status != "active" && status != "pending" && status != "suspend" {
		return web.Back().WithError("status", "Unknown status.")
	}
	// Email/username uniqueness against everyone except this child.
	if taken, err := model.Query[models.User]().
		WhereEq("email", form.Email).Where("id", "!=", child.ID).Exists(r); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Back().WithError("email", "An account with this email already exists.")
	}
	username := normalizeUsername(form.Username, form.Email)
	if taken, err := model.Query[models.User]().
		WhereEq("username", username).Where("id", "!=", child.ID).Exists(r); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Back().WithError("username", "This username is already in use.")
	}

	child.Name = form.Name
	child.Username = &username
	child.Email = form.Email
	if strings.TrimSpace(form.Phone) != "" {
		child.Phone = &form.Phone
	} else {
		child.Phone = nil
	}
	if child.Role == models.RoleSSP {
		if strings.TrimSpace(form.CompanyName) != "" {
			child.CompanyName = &form.CompanyName
		} else {
			child.CompanyName = nil
		}
	}
	if status != "" {
		child.Status = status
	}
	child.MaskingRatePaisa = form.MaskingRatePaisa
	child.NonMaskingRatePaisa = form.NonMaskingRatePaisa
	if form.Password != "" {
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		child.Password = hashed
	}
	if err := model.Save(r, &child); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", child.Name+" has been updated.")
	return web.Redirect(manageHref(child.Role))
}

// --- Tariff bulk update ---

type TariffBulkForm struct {
	ChildIDs            []int64 `json:"child_ids"`
	MaskingRatePaisa    int64   `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64   `json:"non_masking_rate_paisa"`
}

func (f *TariffBulkForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MaskingRatePaisa, rule.Min(0)),
		rule.Field(&f.NonMaskingRatePaisa, rule.Min(0)),
	)
}

// TariffsBulkUpdate sets one masking/non-masking rate on the selected
// direct downlines only (PHP "Set Tariff for Selected"). IDs that are
// not the actor's direct children are silently skipped, never updated.
func TariffsBulkUpdate(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	// Inertia sends child_ids[] checkboxes; also accept a comma list.
	form, err := r.Validate[TariffBulkForm]()
	if err != nil {
		return web.Fail(err)
	}
	ids := form.ChildIDs
	if len(ids) == 0 {
		for _, raw := range strings.Split(r.FormValue("child_ids"), ",") {
			if id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); err == nil && id > 0 {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return web.Back().WithError("child_ids", "Select at least one downline.")
	}
	if len(ids) > 500 {
		ids = ids[:500]
	}
	anyIDs := make([]any, 0, len(ids))
	for _, id := range ids {
		anyIDs = append(anyIDs, id)
	}
	children, err := model.Query[models.User]().
		WhereEq("parent_id", actor.ID).WhereIn("id", anyIDs).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range children {
		children[i].MaskingRatePaisa = form.MaskingRatePaisa
		children[i].NonMaskingRatePaisa = form.NonMaskingRatePaisa
		if err := model.Save(r, &children[i]); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", strconv.Itoa(len(children))+" users' tariffs have been updated.")
	return web.Back()
}

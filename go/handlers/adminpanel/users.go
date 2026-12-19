package adminpanel

// Admin user management: create/edit accounts (role, status, tariff
// rates), the per-user permission assign/revoke UI, and the tariff
// list. Routes are guarded by permissions.Admin(...) in routes/web.go.
//
// Safety rules enforced here on top of the middleware:
//   - Only a superadmin can create an admin/superadmin account, promote
//     anyone to admin/superadmin, or edit an existing admin account.
//     A plain admin manages sp/ssp/customer accounts.
//   - Nobody can change their own role or status (lockout guard).
//   - Passwords are only ever stored as hashes (hash.Make) and are
//     never rendered back (models.User.Password is json:"-"); leaving
//     the password field empty on edit keeps the current password.
//   - Balance is deliberately not editable here — billing owns it.
//   - Per-user permission overrides never apply to admin/superadmin
//     targets (they hold every permission; change the role instead).

import (
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/permissions"
	"app/models"
	"app/sms"
)

// maxRatePaisa caps a per-SMS tariff at ৳100 — far above any real
// masking/non-masking rate, low enough to catch a paisa/taka mix-up.
const maxRatePaisa = 10000

var validRoles = map[models.Role]bool{
	models.RoleSuperAdmin: true, models.RoleAdmin: true,
	models.RoleSP: true, models.RoleSSP: true, models.RoleCustomer: true,
}

var validStatuses = map[string]bool{
	"active": true, "suspend": true, "pending": true,
}

// canManage reports whether actor may edit target's account. Plain
// admins cannot touch other admin/superadmin accounts; editing your
// own account is allowed (role/status changes are blocked separately
// by the lockout guard in applyUserForm).
func canManage(actor, target *models.User) bool {
	if actor.ID == target.ID || actor.IsSuperAdmin() {
		return true
	}
	return actor.IsAdmin() && !target.IsAdmin()
}

type userForm struct {
	Name                string `json:"name"`
	Email               string `json:"email"`
	Phone               string `json:"phone"`
	Username            string `json:"username"`
	CompanyName         string `json:"company_name"`
	WhiteLabelTitle     string `json:"white_label_title"`
	Notes               string `json:"notes"`
	Image               string `json:"image"`         // stored path/URL (PHP file field)
	BalancePaisa        int64  `json:"balance_paisa"` // initial balance, create only
	Address             string `json:"address"`
	LowBlncAlrtPaisa    int64  `json:"low_blnc_alrt_paisa"`
	Role                string `json:"role"`
	Status              string `json:"status"`
	ParentID            int64  `json:"parent_id"`
	AllowAPI            string `json:"allow_api"` // "true" / "false" select
	MaskingRatePaisa    int64  `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64  `json:"non_masking_rate_paisa"`
	Password            string `json:"password"`
	PasswordConfirm     string `json:"password_confirmation"`
}

func (f *userForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.Username, rule.Max(100)),
		rule.Field(&f.CompanyName, rule.Max(255)),
		rule.Field(&f.WhiteLabelTitle, rule.Max(255)),
		rule.Field(&f.Notes, rule.Max(2000)),
		rule.Field(&f.Image, rule.Max(500)),
		rule.Field(&f.BalancePaisa, rule.Min(0)),
		rule.Field(&f.Address, rule.Max(500)),
		rule.Field(&f.LowBlncAlrtPaisa, rule.Min(0)),
		rule.Field(&f.Role, rule.Max(20)),
		rule.Field(&f.Status, rule.Max(20)),
		rule.Field(&f.MaskingRatePaisa, rule.Min(0)),
		rule.Field(&f.NonMaskingRatePaisa, rule.Min(0)),
	)
}

// applyUserForm validates the cross-field rules and writes the form
// onto target (ID 0 = new account). It returns a ready-to-return
// error response, or nil when target is ready to save. The password
// is hashed here and never stored or echoed in plain text.
func applyUserForm(r *web.Request, actor, target *models.User, form *userForm) *web.Response {
	role := models.Role(strings.TrimSpace(form.Role))
	if role == "" {
		role = models.RoleCustomer
	}
	if !validRoles[role] {
		// Custom roles from the admin Roles page are assignable too.
		exists, err := permissions.RoleExists(r, role)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			return web.Back().WithError("role", "Select a valid role.")
		}
	}
	status := strings.TrimSpace(form.Status)
	if status == "" {
		status = "active"
	}
	if !validStatuses[status] {
		return web.Back().WithError("status", "Select a valid status.")
	}
	// Only a superadmin creates/promotes admins.
	if (role == models.RoleAdmin || role == models.RoleSuperAdmin) && !actor.IsSuperAdmin() {
		return web.Back().WithError("role",
			"Only a superadmin can create or promote an Admin/Superadmin account.")
	}
	// Lockout guard: own role/status cannot change here.
	if target.ID != 0 && target.ID == actor.ID {
		if role != target.Role {
			return web.Back().WithError("role", "You cannot change your own role.")
		}
		if status != target.Status {
			return web.Back().WithError("status", "You cannot change your own status.")
		}
	}
	if form.MaskingRatePaisa > maxRatePaisa || form.NonMaskingRatePaisa > maxRatePaisa {
		return web.Back().WithError("masking_rate_paisa",
			"Rate is unusually high (maximum 10000 paisa = ৳100/SMS). Did you enter it in paisa?")
	}

	email := strings.ToLower(strings.TrimSpace(form.Email))
	existing, err := model.Query[models.User]().WhereEq("email", email).First(r)
	if err == nil && existing.ID != target.ID {
		return web.Back().WithError("email", "An account with this email already exists.")
	}
	username := strings.TrimSpace(form.Username)
	if username != "" {
		existing, err := model.Query[models.User]().WhereEq("username", username).First(r)
		if err == nil && existing.ID != target.ID {
			return web.Back().WithError("username", "This username is already in use.")
		}
	}
	var phone *string
	if strings.TrimSpace(form.Phone) != "" {
		normalized, err := sms.NormalizeNumber(form.Phone)
		if err != nil {
			return web.Back().WithError("phone",
				"Enter a valid Bangladeshi mobile number (01XXXXXXXXX).")
		}
		phone = &normalized
	}
	var parentID *int64
	if form.ParentID > 0 {
		if form.ParentID == target.ID {
			return web.Back().WithError("parent_id", "A user cannot be their own parent.")
		}
		parent, err := model.Find[models.User](r, form.ParentID)
		if err != nil {
			return web.Back().WithError("parent_id", "Parent user not found.")
		}
		if !parent.IsReseller() {
			return web.Back().WithError("parent_id",
				"A parent must have an SP/SSP/Admin role.")
		}
		parentID = &form.ParentID
	}

	// Password: required on create, optional on edit (empty = keep).
	if target.ID == 0 && form.Password == "" {
		return web.Back().WithError("password", "Enter a password.")
	}
	if form.Password != "" {
		if len(form.Password) < 8 {
			return web.Back().WithError("password", "Password must be at least 8 characters.")
		}
		if form.Password != form.PasswordConfirm {
			return web.Back().WithError("password_confirmation",
				"Passwords do not match.")
		}
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		target.Password = hashed
	}

	target.Name = strings.TrimSpace(form.Name)
	target.Email = email
	target.Phone = phone
	target.Role = role
	target.Status = status
	target.ParentID = parentID
	target.MaskingRatePaisa = form.MaskingRatePaisa
	target.NonMaskingRatePaisa = form.NonMaskingRatePaisa
	if form.AllowAPI != "" {
		target.AllowAPI = form.AllowAPI == "true"
	} else if target.ID == 0 {
		target.AllowAPI = true
	}
	if username != "" {
		target.Username = &username
	} else {
		target.Username = nil
	}
	if company := strings.TrimSpace(form.CompanyName); company != "" {
		target.CompanyName = &company
	} else {
		target.CompanyName = nil
	}
	if title := strings.TrimSpace(form.WhiteLabelTitle); title != "" {
		target.WhiteLabelTitle = &title
	} else {
		target.WhiteLabelTitle = nil
	}
	if notes := strings.TrimSpace(form.Notes); notes != "" {
		target.Notes = &notes
	} else {
		target.Notes = nil
	}
	if image := strings.TrimSpace(form.Image); image != "" {
		target.Image = &image
	} else if target.ID == 0 {
		target.Image = nil
	}
	// Initial balance (PHP create form) applies only to new accounts;
	// later balance changes go through the recharge ledger.
	if target.ID == 0 && form.BalancePaisa > 0 {
		target.BalancePaisa = form.BalancePaisa
	}
	if address := strings.TrimSpace(form.Address); address != "" {
		target.Address = &address
	} else {
		target.Address = nil
	}
	target.LowBlncAlrtPaisa = form.LowBlncAlrtPaisa
	return nil
}

// UserStore creates an account from the admin panel.
func UserStore(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[userForm]()
	if err != nil {
		return web.Fail(err)
	}
	target := &models.User{}
	if resp := applyUserForm(r, actor, target, &form); resp != nil {
		return resp
	}
	if err := model.Create(r, target); err != nil {
		return web.Fail(err)
	}
	if target.BalancePaisa > 0 {
		desc := "Initial balance by admin " + actor.Email
		_ = model.Create(r, &models.Transaction{
			UserID: target.ID, Type: "recharge",
			AmountPaisa:       target.BalancePaisa,
			BalanceAfterPaisa: target.BalancePaisa,
			Description:       &desc,
		})
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "user": target}).
			WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "toast", "User created: "+target.Email)
	return web.Redirect("/admin/users")
}

// UserEdit renders the edit page: account fields, tariff, and the
// per-user permission assign/revoke grid.
func UserEdit(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if !canManage(actor, &target) {
		return web.Abort(http.StatusForbidden)
	}
	effective, err := permissions.Effective(r, &target)
	if err != nil {
		return web.Fail(err)
	}
	overrides, err := permissions.Overrides(r, target.ID)
	if err != nil {
		return web.Fail(err)
	}
	overrideGranted := map[string]bool{}
	for perm, override := range overrides {
		overrideGranted[string(perm)] = override.Granted
	}
	parents, err := model.Query[models.User]().
		WhereIn("role", []string{"superadmin", "admin", "sp", "ssp"}).
		OrderBy("name").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rolePermissions, _, err := permissions.RolePermissions(r, target.Role)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := roleOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminUserEdit", inertia.Props{
		"user":                  target,
		"parents":               parents,
		"roles":                 roles,
		"all_permissions":       models.AllPermissions,
		"role_permissions":      rolePermissions,
		"effective_permissions": effective,
		"overrides":             overrideGranted,
		"notes":                 target.Notes,
		"is_admin_target":       target.IsAdmin(),
		"actor_is_superadmin":   actor.IsSuperAdmin(),
		"is_self":               target.ID == actor.ID,
	})
}

// UserUpdate saves account edits (including role/status/rates and an
// optional password reset).
func UserUpdate(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if !canManage(actor, &target) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[userForm]()
	if err != nil {
		return web.Fail(err)
	}
	if resp := applyUserForm(r, actor, &target, &form); resp != nil {
		return resp
	}
	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "user": target})
	}
	inertia.Flash(r, "toast", "User updated: "+target.Email)
	return web.Back()
}

// ---------- Admin tariff (masking / non-masking rates) ----------

type tariffForm struct {
	MaskingRatePaisa    int64 `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64 `json:"non_masking_rate_paisa"`
}

func (f *tariffForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MaskingRatePaisa, rule.Min(0)),
		rule.Field(&f.NonMaskingRatePaisa, rule.Min(0)),
	)
}

// Tariffs lists user/reseller accounts with their masking and
// non-masking rates, searchable and role-filterable, paginated 20.
func Tariffs(r *web.Request) *web.Response {
	filters, err := r.Query[userFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.User]()
	if filters.Role != "" {
		query = query.WhereEq("role", filters.Role)
	}
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("phone", pattern, false).
				OrWhereLike("username", pattern, false)
		})
	}
	users, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	parents, err := model.Query[models.User]().
		WhereIn("role", []string{"superadmin", "admin", "sp", "ssp"}).
		OrderBy("name").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminTariffs", inertia.Props{
		"users": users, "search": filters.Search,
		"role": filters.Role, "status": filters.Status,
		"parents": parents,
	})
}

// UserTariffUpdate updates one account's masking/non-masking rates
// (paisa per SMS). Used by the tariff list and the edit page.
func UserTariffUpdate(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if !canManage(actor, &target) {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[tariffForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.MaskingRatePaisa > maxRatePaisa || form.NonMaskingRatePaisa > maxRatePaisa {
		return web.Back().WithError("masking_rate_paisa",
			"Rate is unusually high (maximum 10000 paisa = ৳100/SMS). Did you enter it in paisa?")
	}
	target.MaskingRatePaisa = form.MaskingRatePaisa
	target.NonMaskingRatePaisa = form.NonMaskingRatePaisa
	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "user_id": target.ID,
			"masking_rate_paisa":     target.MaskingRatePaisa,
			"non_masking_rate_paisa": target.NonMaskingRatePaisa,
		})
	}
	inertia.Flash(r, "toast", "Tariff updated: "+target.Email)
	return web.Back()
}

// ---------- Per-user permission assign / revoke ----------

type permissionForm struct {
	Permission string `json:"permission"`
	// Granted is "true" (assign), "false" (revoke), or "default"
	// (clear the override, role default applies).
	Granted string `json:"granted"`
}

func (f *permissionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Permission, rule.Required, rule.Max(100)),
		rule.Field(&f.Granted, rule.Required, rule.Max(10)),
	)
}

// UserPermissionUpdate assigns, revokes, or resets one permission for
// one user. The change is audit-stamped (granted_by + timestamps in
// user_permissions) and takes effect immediately in the permission
// middleware.
func UserPermissionUpdate(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if !canManage(actor, &target) {
		return web.Abort(http.StatusForbidden)
	}
	if target.IsAdmin() {
		return web.Back().WithError("permission",
			"Admin/Superadmin have all permissions — per-user overrides do not apply here. Change the role.")
	}
	form, err := r.Validate[permissionForm]()
	if err != nil {
		return web.Fail(err)
	}
	perm := models.Permission(strings.TrimSpace(form.Permission))
	if !permissions.Known(perm) {
		return web.Back().WithError("permission", "Unknown permission: "+form.Permission)
	}
	var granted bool
	switch form.Granted {
	case "true":
		granted = true
	case "false":
		granted = false
	case "default":
		rolePermissions, _, err := permissions.RolePermissions(r, target.Role)
		if err != nil {
			return web.Fail(err)
		}
		granted = slices.Contains(rolePermissions, perm)
	default:
		return web.Back().WithError("granted", "granted must be true, false or default.")
	}
	if err := permissions.SetOverride(r, actor.ID, &target, perm, granted); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		effective, err := permissions.Effective(r, &target)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{
			"success": true, "user_id": target.ID,
			"permission": string(perm), "granted": granted,
			"effective_permissions": effective,
		})
	}
	inertia.Flash(r, "toast", "Permission updated: "+string(perm))
	return web.Back()
}

// UserPermissionsReset clears every per-user override for the user.
func UserPermissionsReset(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if !canManage(actor, &target) {
		return web.Abort(http.StatusForbidden)
	}
	if err := permissions.ClearOverrides(r, target.ID); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "user_id": target.ID})
	}
	inertia.Flash(r, "toast", "All per-user permission overrides removed; role defaults are now in effect.")
	return web.Back()
}

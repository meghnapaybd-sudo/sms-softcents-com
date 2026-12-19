package adminpanel

// Admin user granularity (PHP admin.users destroy/delete-all/filter,
// POST /admin/users[/{user}]/recharge|assign-plan, tariffs bulk-update).
// Routes carry permissions.Admin(...) middleware; handlers additionally
// enforce canManage (plain admins never touch admin/superadmin
// accounts) and lockout guards (never delete/recharge yourself,
// superadmin accounts are never deletable from the panel). Balance
// changes are transactional and always write a ledger row; no real
// payment is taken — admin recharge is a manual balance adjustment.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// ---------- Users filter (search / role / status / date) ----------

type usersFilterForm struct {
	Search   string `json:"search"`
	Role     string `json:"role"`
	Status   string `json:"status"`
	From     string `json:"from"` // YYYY-MM-DD, created_at
	To       string `json:"to"`
	ParentID int64  `json:"parent_id"`
}

func (f *usersFilterForm) Rules() validation.Rules { return validation.For(f) }

// UsersFilter is the POST twin of Users (PHP softcentsFilter) with a
// created-date range on top of search/role/status. JSON for AJAX
// callers, the AdminUsers page otherwise.
func UsersFilter(r *web.Request) *web.Response {
	f, _ := r.Query[usersFilterForm]()
	if r.Method == http.MethodPost {
		if body, err := r.Validate[usersFilterForm](); err == nil {
			if body.Search != "" {
				f.Search = body.Search
			}
			if body.Role != "" {
				f.Role = body.Role
			}
			if body.Status != "" {
				f.Status = body.Status
			}
			if body.From != "" {
				f.From = body.From
			}
			if body.To != "" {
				f.To = body.To
			}
			if body.ParentID != 0 {
				f.ParentID = body.ParentID
			}
		}
	}
	var from, to *time.Time
	if f.From != "" {
		t, err := time.Parse("2006-01-02", f.From)
		if err != nil {
			return filterDateError(r)
		}
		from = &t
	}
	if f.To != "" {
		t, err := time.Parse("2006-01-02", f.To)
		if err != nil {
			return filterDateError(r)
		}
		end := t.Add(24*time.Hour - time.Second)
		to = &end
	}
	query := model.Query[models.User]()
	if f.Role != "" {
		query = query.WhereEq("role", f.Role)
	}
	if f.Status != "" {
		query = query.WhereEq("status", f.Status)
	}
	if f.ParentID > 0 {
		query = query.WhereEq("parent_id", f.ParentID)
	}
	if from != nil {
		query = query.Where("created_at", ">=", *from)
	}
	if to != nil {
		query = query.Where("created_at", "<=", *to)
	}
	if search := strings.TrimSpace(f.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("phone", pattern, false).
				OrWhereLike("username", pattern, false).
				OrWhereLike("company_name", pattern, false)
		})
	}
	users, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "users": users})
	}
	return inertia.Render("AdminUsers", inertia.Props{
		"users": users, "search": f.Search, "role": f.Role,
		"status": f.Status, "from": f.From, "to": f.To,
	})
}

func filterDateError(r *web.Request) *web.Response {
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": false, "message": "Date must be in YYYY-MM-DD format.",
		}).WithStatus(http.StatusBadRequest)
	}
	return web.Back().WithError("from", "Date must be in YYYY-MM-DD format.")
}

// ---------- Delete / delete-all ----------

// deletable reports whether actor may delete target: never yourself,
// never a superadmin, and a plain admin never an admin account.
func deletable(actor, target *models.User) bool {
	if actor.ID == target.ID || target.IsSuperAdmin() {
		return false
	}
	if target.IsAdmin() {
		return actor.IsSuperAdmin()
	}
	return actor.IsAdmin()
}

// UserDestroy deletes one account (owned rows cascade, children are
// orphaned to parent_id NULL by the schema).
func UserDestroy(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if !deletable(actor, &target) {
		return web.Abort(http.StatusForbidden)
	}
	if err := model.Delete(r, &target); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "deleted_id": target.ID,
			"message": "User deleted successfully.",
		})
	}
	inertia.Flash(r, "toast", "User deleted: "+target.Email)
	return web.Redirect("/admin/users")
}

// UserDeleteAll deletes the selected accounts, skipping protected
// ones (self / superadmin / admin-for-plain-admin) and reporting both
// counts instead of failing the whole batch.
func UserDeleteAll(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[idsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.IDs) == 0 {
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{
				"success": false, "message": "No items selected.",
			}).WithStatus(http.StatusBadRequest)
		}
		return web.Back().WithError("ids", "No user selected.")
	}
	targets, err := model.Query[models.User]().WhereIn("id", form.IDs).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var deleteIDs []int64
	skipped := 0
	for i := range targets {
		if deletable(actor, &targets[i]) {
			deleteIDs = append(deleteIDs, targets[i].ID)
		} else {
			skipped++
		}
	}
	deleted := int64(0)
	if len(deleteIDs) > 0 {
		deleted, err = model.Query[models.User]().WhereIn("id", deleteIDs).Delete(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "deleted": deleted, "skipped": skipped,
			"message": "Selected users removed successfully.",
		})
	}
	inertia.Flash(r, "toast", fmt.Sprintf(
		"%d user(s) deleted, %d skipped because protected.", deleted, skipped))
	return web.Back()
}

// ---------- Admin recharge (manual add / deduct with ledger) ----------

type adminRechargeForm struct {
	UserID        int64  `json:"user_id"`
	AmountPaisa   int64  `json:"amount_paisa"`
	Type          string `json:"type"` // add | deduct
	Notes         string `json:"notes"`
	PaymentMethod string `json:"payment_method"` // PHP recharge-modal source
	TransactionID string `json:"transaction_id"` // PHP recharge-modal TrxID
}

func (f *adminRechargeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AmountPaisa, rule.Required, rule.Min(100)),
		rule.Field(&f.Type, rule.Max(10)),
		rule.Field(&f.Notes, rule.Max(1000)),
		rule.Field(&f.PaymentMethod, rule.Max(50)),
		rule.Field(&f.TransactionID, rule.Max(100)),
	)
}

var errInsufficientBalance = errors.New("adminpanel: insufficient balance")

// resolveTargetUser reads {user} from the path, or user_id from the
// already-validated form (PHP has both route shapes).
func resolveTargetUser(r *web.Request, formUserID int64) (models.User, error) {
	if raw := r.PathValue("user"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return models.User{}, err
		}
		return model.Find[models.User](r, id)
	}
	return model.Find[models.User](r, formUserID)
}

// UserRecharge manually adds/deducts balance (no gateway, no real
// payment): an approved recharges row for adds, a signed ledger row
// either way, atomically. Deduct can never overdraw.
func UserRecharge(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[adminRechargeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Type != "" && form.Type != "add" && form.Type != "deduct" {
		return web.Back().WithError("type", "type must be add or deduct.")
	}
	target, err := resolveTargetUser(r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if target.ID == actor.ID || !canManage(actor, &target) {
		return web.Abort(http.StatusForbidden)
	}
	deduct := form.Type == "deduct"
	invoice := fmt.Sprintf("ADM-%d-%d", time.Now().Unix(), target.ID)
	var balanceAfter, rechargeID int64
	err = db.Transaction(r, func(ctx context.Context) error {
		balance, err := db.Table("users").WhereEq("id", target.ID).
			LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		signed := form.AmountPaisa
		if deduct {
			if balance < form.AmountPaisa {
				return errInsufficientBalance
			}
			signed = -form.AmountPaisa
		}
		if _, err := db.Table("users").WhereEq("id", target.ID).
			Increment(ctx, "balance_paisa", signed); err != nil {
			return err
		}
		balanceAfter = balance + signed
		if !deduct {
			var notes *string
			if form.Notes != "" {
				notes = &form.Notes
			}
			row := models.Recharge{
				UserID: target.ID, AmountPaisa: form.AmountPaisa,
				InvoiceNo: invoice, Status: "approved", Notes: notes,
			}
			if form.PaymentMethod != "" || form.TransactionID != "" {
				manual := fmt.Sprintf(`{"payment_method":%q,"transaction_id":%q}`,
					form.PaymentMethod, form.TransactionID)
				row.ManualData = &manual
			}
			if err := model.Create(ctx, &row); err != nil {
				return err
			}
			rechargeID = row.ID
		}
		ledgerType := "recharge"
		if deduct {
			ledgerType = "adjustment"
		}
		desc := fmt.Sprintf("Admin %s by %s", map[bool]string{true: "deduct", false: "recharge"}[deduct], actor.Email)
		if form.Notes != "" {
			desc += ": " + form.Notes
		}
		if form.PaymentMethod != "" {
			desc += " via " + form.PaymentMethod
		}
		if form.TransactionID != "" {
			desc += " (TrxID " + form.TransactionID + ")"
		}
		return model.Create(ctx, &models.Transaction{
			UserID: target.ID, Type: ledgerType, AmountPaisa: signed,
			BalanceAfterPaisa: balanceAfter, Reference: &invoice,
			Description: &desc,
		})
	})
	if errors.Is(err, errInsufficientBalance) {
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{
				"success": false, "message": "Insufficient balance — cannot deduct.",
			}).WithStatus(http.StatusBadRequest)
		}
		return web.Back().WithError("amount_paisa", "Insufficient balance — cannot deduct.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "user_id": target.ID,
			"balance_paisa": balanceAfter, "recharge_id": rechargeID,
			"invoice_no": invoice,
		})
	}
	inertia.Flash(r, "toast", "Balance updated: "+target.Email)
	return web.Back()
}

// ---------- Assign plan ----------

type assignPlanForm struct {
	UserID       int64  `json:"user_id"`
	PlanID       int64  `json:"plan_id"`
	DurationDays int64  `json:"duration_days"` // 0 = plan default (PHP modal)
	UpdateRates  string `json:"update_rates"`  // "" / "true" = yes, "false" = keep rates
	AddBalance   string `json:"add_balance"`   // "" / "true" = credit price, "false" = no credit
	Notes        string `json:"notes"`
}

func (f *assignPlanForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PlanID, rule.Required),
		rule.Field(&f.Notes, rule.Max(1000)),
	)
}

func planDurationDays(d string) int {
	switch strings.TrimSpace(strings.ToLower(d)) {
	case "yearly":
		return 365
	case "6_monthly":
		return 180
	case "3_monthly":
		return 90
	case "monthly":
		return 30
	case "15_days":
		return 15
	case "weekly":
		return 7
	}
	var n int
	if _, err := fmt.Sscanf(d, "%d", &n); err == nil && n > 0 {
		return n
	}
	return 30
}

// UserAssignPlan assigns a plan without payment (PHP assign-plan):
// approved subscribe snapshot, plan rates/expiry/allow_api onto the
// user, plan price credited as balance, ledger row — atomically.
func UserAssignPlan(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[assignPlanForm]()
	if err != nil {
		return web.Fail(err)
	}
	target, err := resolveTargetUser(r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if target.ID == actor.ID || !canManage(actor, &target) {
		return web.Abort(http.StatusForbidden)
	}
	plan, err := model.Find[models.Plan](r, form.PlanID)
	if err != nil {
		return web.Back().WithError("plan_id", "Plan not found.")
	}
	days := planDurationDays(plan.Duration)
	if form.DurationDays > 0 && form.DurationDays <= 3650 {
		days = int(form.DurationDays)
	}
	expire := time.Now().AddDate(0, 0, days)
	updateRates := form.UpdateRates != "false"
	addBalance := form.AddBalance != "false"
	invoice := fmt.Sprintf("PLN-ADM-%d-%d", time.Now().Unix(), target.ID)
	var subscribeID, balanceAfter int64
	err = db.Transaction(r, func(ctx context.Context) error {
		balance, err := db.Table("users").WhereEq("id", target.ID).
			LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		row := models.PlanSubscribe{
			PlanID: plan.ID, UserID: target.ID, InvoiceNo: &invoice,
			PricePaisa: plan.PricePaisa, MaskingRatePaisa: plan.MaskingRatePaisa,
			NonMaskingRatePaisa: plan.NonMaskingRatePaisa, TotalSMS: plan.TotalSMS,
			Status: "approved", WillExpire: &expire,
		}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
		subscribeID = row.ID
		balanceAfter = balance
		if addBalance {
			balanceAfter = balance + plan.PricePaisa
			if _, err := db.Table("users").WhereEq("id", target.ID).
				Increment(ctx, "balance_paisa", plan.PricePaisa); err != nil {
				return err
			}
		}
		fresh, err := model.Find[models.User](ctx, target.ID)
		if err != nil {
			return err
		}
		fresh.PlanID = &plan.ID
		fresh.WillExpire = &expire
		if updateRates {
			fresh.MaskingRatePaisa = plan.MaskingRatePaisa
			fresh.NonMaskingRatePaisa = plan.NonMaskingRatePaisa
			fresh.AllowAPI = plan.AllowAPI
		}
		fresh.BalancePaisa = balanceAfter
		if err := model.Save(ctx, &fresh); err != nil {
			return err
		}
		desc := "Plan assigned by admin " + actor.Email + ": " + plan.Title
		if form.Notes != "" {
			desc += ": " + form.Notes
		}
		credited := int64(0)
		if addBalance {
			credited = plan.PricePaisa
		}
		return model.Create(ctx, &models.Transaction{
			UserID: target.ID, Type: "plan_purchase", AmountPaisa: credited,
			BalanceAfterPaisa: balanceAfter, Reference: &invoice,
			Description: &desc,
		})
	})
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "user_id": target.ID, "plan_id": plan.ID,
			"subscribe_id": subscribeID, "balance_paisa": balanceAfter,
			"invoice_no": invoice, "will_expire": expire,
		})
	}
	inertia.Flash(r, "toast", "Plan assigned: "+plan.Title+" → "+target.Email)
	return web.Back()
}

// ---------- Tariffs bulk-update ----------

type tariffsBulkForm struct {
	IDs                 []int64 `json:"ids"`
	Role                string  `json:"role"`   // scope when ids empty
	Status              string  `json:"status"` // optional scope filter
	MaskingRatePaisa    int64   `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64   `json:"non_masking_rate_paisa"`
}

func (f *tariffsBulkForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MaskingRatePaisa, rule.Min(0)),
		rule.Field(&f.NonMaskingRatePaisa, rule.Min(0)),
		rule.Field(&f.Role, rule.Max(20)),
		rule.Field(&f.Status, rule.Max(20)),
	)
}

// TariffsBulkUpdate sets masking/non-masking rates for many accounts
// at once: explicit ids[], or a role (+optional status) scope when no
// ids are given. Self and superadmin accounts are always skipped;
// admin accounts only by a superadmin. Counts are reported.
func TariffsBulkUpdate(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[tariffsBulkForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.MaskingRatePaisa > maxRatePaisa || form.NonMaskingRatePaisa > maxRatePaisa {
		return web.Back().WithError("masking_rate_paisa",
			"Rate is unusually high (maximum 10000 paisa = ৳100/SMS). Did you enter it in paisa?")
	}
	query := model.Query[models.User]()
	switch {
	case len(form.IDs) > 0:
		query = query.WhereIn("id", form.IDs)
	case form.Role != "":
		if !validRoles[models.Role(form.Role)] {
			return web.Back().WithError("role", "Select a valid role.")
		}
		query = query.WhereEq("role", form.Role)
		if form.Status != "" {
			query = query.WhereEq("status", form.Status)
		}
	default:
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{
				"success": false, "message": "Provide ids or a role scope.",
			}).WithStatus(http.StatusBadRequest)
		}
		return web.Back().WithError("ids", "No user selected (provide ids or a role).")
	}
	targets, err := query.Limit(5000).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var updateIDs []int64
	skipped := 0
	for i := range targets {
		t := &targets[i]
		if t.ID == actor.ID || t.IsSuperAdmin() ||
			(t.IsAdmin() && !actor.IsSuperAdmin()) {
			skipped++
			continue
		}
		updateIDs = append(updateIDs, t.ID)
	}
	updated := int64(0)
	if len(updateIDs) > 0 {
		updated, err = model.Query[models.User]().WhereIn("id", updateIDs).
			Update(r, db.Values{
				"masking_rate_paisa":     form.MaskingRatePaisa,
				"non_masking_rate_paisa": form.NonMaskingRatePaisa,
				"updated_at":             time.Now(),
			})
		if err != nil {
			return web.Fail(err)
		}
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "updated": updated, "skipped": skipped,
			"masking_rate_paisa":     form.MaskingRatePaisa,
			"non_masking_rate_paisa": form.NonMaskingRatePaisa,
		})
	}
	inertia.Flash(r, "toast", fmt.Sprintf(
		"Tariff updated for %d user(s), %d skipped.", updated, skipped))
	return web.Back()
}

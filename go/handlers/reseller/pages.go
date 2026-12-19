package reseller

// Separate SP/SSP panel pages mirroring the PHP sidebars (sp/ssp
// side-bar.blade.php): every menu item is its own page instead of the
// consolidated /reseller screen. Create/manage sub-resellers (SP only),
// create/manage customers, tariff management, recharge requests,
// recharge-my-account, payment gateways (add/manage/edit) and SMS
// traffic reports. Downline isolation is strict: a child/recharge/
// gateway that is not the actor's own is 403/404, never listed.
// No real payment happens here: recharge-my-account only files a
// pending (mock/manual) request for the parent/admin to approve.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/uploads"
)

// actorOrFail authorizes SP/SSP/admin and returns the actor.
func actorOrFail(r *web.Request) (*models.User, *web.Response) {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return nil, web.Fail(err)
	}
	return models.CurrentUser(r), nil
}

func childPageProps(actor *models.User) inertia.Props {
	return inertia.Props{
		"actor_id": actor.ID,
		"role":     string(actor.Role), "balance_paisa": actor.BalancePaisa,
		"masking_rate_paisa":     actor.MaskingRatePaisa,
		"non_masking_rate_paisa": actor.NonMaskingRatePaisa,
	}
}

// --- Sub-resellers (SP only; admin may also view) ---

func SubResellersCreate(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	if actor.Role == models.RoleSSP {
		return web.Abort(http.StatusForbidden)
	}
	return inertia.Render("ResellerSubCreate", childPageProps(actor))
}

func SubResellersIndex(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	if actor.Role == models.RoleSSP {
		return web.Abort(http.StatusForbidden)
	}
	return childrenIndex(r, actor, models.RoleSSP, "ResellerSubManage")
}

// --- Customers (SP + SSP) ---

func CustomersCreate(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	return inertia.Render("ResellerCustomerCreate", childPageProps(actor))
}

func CustomersIndex(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	return childrenIndex(r, actor, models.RoleCustomer, "ResellerCustomerManage")
}

// childrenIndex lists direct children of one role. For an SP's
// customers page it also includes customers under the SP's SSPs
// (PHP Downline Customers) unless ?scope=direct; ?scope=ssp shows
// only the SSP-under ones. Grandchildren are read-only in the UI
// (Login As only) — edit/rate/recharge stay direct-child only.
func childrenIndex(r *web.Request, actor *models.User, role models.Role, page string) *web.Response {
	scope := r.URL.Query().Get("scope")
	hierarchy := role == models.RoleCustomer && actor.Role == models.RoleSP
	var sspIDs []any
	parentNames := map[int64]string{}
	if hierarchy {
		ssps, err := model.Query[models.User]().
			WhereEq("parent_id", actor.ID).WhereEq("role", string(models.RoleSSP)).
			OrderBy("id").Limit(500).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, s := range ssps {
			sspIDs = append(sspIDs, s.ID)
			parentNames[s.ID] = s.Name
		}
	}
	q := model.Query[models.User]().WhereEq("role", string(role))
	switch {
	case hierarchy && scope == "ssp" && len(sspIDs) > 0:
		q = q.WhereIn("parent_id", sspIDs)
	case hierarchy && scope != "direct" && len(sspIDs) > 0:
		q = q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereEq("parent_id", actor.ID).
				OrWhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
					return q.WhereIn("parent_id", sspIDs)
				})
		})
	default:
		q = q.WhereEq("parent_id", actor.ID)
	}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("username", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("phone", pattern, false)
		})
	}
	children, err := q.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	props := childPageProps(actor)
	props["children"] = children
	props["search"] = r.URL.Query().Get("search")
	props["scope"] = scope
	props["hierarchy"] = hierarchy
	props["parent_names"] = parentNames
	return inertia.Render(page, props)
}

// ChildStatusToggle suspends/activates a direct child (PHP status
// values: active/suspend). Another reseller's child is a 404.
func ChildStatusToggle(r *web.Request) *web.Response {
	child, err := ownChild(r)
	if err != nil {
		return web.Fail(err)
	}
	if child.Status == "active" {
		child.Status = "suspend"
	} else {
		child.Status = "active"
	}
	if err := model.Save(r, &child); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", child.Name+" status: "+child.Status)
	return web.Back()
}

// --- Tariff management ---

// Tariffs shows the actor's own rates plus every direct downline's
// rates with inline edit (PUT /reseller/children/{child}/rate).
func Tariffs(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	q := model.Query[models.User]().WhereEq("parent_id", actor.ID)
	if role := r.URL.Query().Get("role"); role == "ssp" || role == "customer" {
		q = q.WhereEq("role", role)
	}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("username", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("phone", pattern, false)
		})
	}
	children, err := q.Latest().Latest("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}
	// Summary cards + role tab counts (PHP tariffs index).
	sspCount, err := model.Query[models.User]().
		WhereEq("parent_id", actor.ID).WhereEq("role", string(models.RoleSSP)).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	customerCount, err := model.Query[models.User]().
		WhereEq("parent_id", actor.ID).WhereEq("role", string(models.RoleCustomer)).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	props := childPageProps(actor)
	props["children"] = children
	props["search"] = r.URL.Query().Get("search")
	props["role_filter"] = r.URL.Query().Get("role")
	props["ssp_count"] = sspCount
	props["customer_count"] = customerCount
	return inertia.Render("ResellerTariffs", props)
}

// --- Recharge requests from downline ---

func RechargeRequests(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	q := model.Query[models.Recharge]().
		WhereEq("reseller_id", actor.ID).With("user")
	if status := r.URL.Query().Get("status"); status == "pending" ||
		status == "approved" || status == "rejected" {
		q = q.WhereEq("status", status)
	}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		pattern := "%" + search + "%"
		// PHP searches invoice / username / name / phone: resolve the
		// matching requesters first, then OR them into the query. The
		// reseller_id scope above still applies to every row.
		owners, err := model.Query[models.User]().
			WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
				return q.WhereLike("name", pattern, false).
					OrWhereLike("username", pattern, false).
					OrWhereLike("email", pattern, false).
					OrWhereLike("phone", pattern, false)
			}).Limit(200).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		ownerIDs := make([]any, 0, len(owners))
		for _, o := range owners {
			ownerIDs = append(ownerIDs, o.ID)
		}
		q = q.WhereGroup(func(q *model.Builder[models.Recharge]) *model.Builder[models.Recharge] {
			q = q.WhereLike("invoice_no", pattern, false).
				OrWhereLike("manual_data", pattern, false)
			if len(ownerIDs) > 0 {
				q = q.OrWhereGroup(func(q *model.Builder[models.Recharge]) *model.Builder[models.Recharge] {
					return q.WhereIn("user_id", ownerIDs)
				})
			}
			return q
		})
	}
	recharges, err := q.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	gatewayNames, err := gatewayNameMap(r)
	if err != nil {
		return web.Fail(err)
	}
	props := childPageProps(actor)
	props["recharges"] = recharges
	props["gateway_names"] = gatewayNames
	props["search"] = r.URL.Query().Get("search")
	props["status_filter"] = r.URL.Query().Get("status")
	return inertia.Render("ResellerRechargeRequests", props)
}

func gatewayNameMap(r *web.Request) (map[int64]string, error) {
	rows, err := model.Query[models.PaymentGateway]().Get(r)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(rows))
	for _, g := range rows {
		names[g.ID] = g.Name
	}
	return names, nil
}

var errRechargeNotPending = errors.New("reseller: recharge not pending")

// ownRecharge loads a recharge addressed to this actor; someone else's
// request is indistinguishable from a missing one (404), and a request
// that exists but belongs to another reseller is never acted on.
func ownRecharge(ctx context.Context, actor *models.User, id string) (models.Recharge, error) {
	return model.Query[models.Recharge]().
		WhereEq("id", id).WhereEq("reseller_id", actor.ID).First(ctx)
}

// RechargeApprove moves balance actor -> requester exactly once: the
// pending->approved transition is a conditional update inside the
// transaction, so a second approve (double click / retry) credits
// nothing. Mirrors PHP SP/SSP RechargeController::approve.
func RechargeApprove(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	id := r.PathValue("recharge")
	err := db.Transaction(r, func(ctx context.Context) error {
		row, err := ownRecharge(ctx, actor, id)
		if err != nil {
			return err
		}
		// Claim the request first: only the caller that flips
		// pending->approved may move money.
		claimed, err := model.Query[models.Recharge]().
			WhereEq("id", row.ID).WhereEq("status", "pending").
			Update(ctx, db.Values{"status": "approved"})
		if err != nil {
			return err
		}
		if claimed == 0 {
			return errRechargeNotPending
		}
		actorBal, err := db.Table("users").WhereEq("id", actor.ID).
			LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		if actorBal < row.AmountPaisa {
			return ErrInsufficient
		}
		childBal, err := db.Table("users").WhereEq("id", row.UserID).
			LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		if _, err := db.Table("users").WhereEq("id", actor.ID).
			Increment(ctx, "balance_paisa", -row.AmountPaisa); err != nil {
			return err
		}
		if _, err := db.Table("users").WhereEq("id", row.UserID).
			Increment(ctx, "balance_paisa", row.AmountPaisa); err != nil {
			return err
		}
		rows := []models.Transaction{
			{UserID: actor.ID, Type: "reseller_recharge_approve",
				AmountPaisa:       -row.AmountPaisa,
				BalanceAfterPaisa: actorBal - row.AmountPaisa,
				Reference:         &row.InvoiceNo},
			{UserID: row.UserID, Type: "recharge",
				AmountPaisa:       row.AmountPaisa,
				BalanceAfterPaisa: childBal + row.AmountPaisa,
				Reference:         &row.InvoiceNo},
		}
		return model.CreateMany(ctx, rows)
	})
	if errors.Is(err, errRechargeNotPending) {
		return web.Back().WithError("status", "This recharge request has already been processed.")
	}
	if errors.Is(err, ErrInsufficient) {
		return web.Back().WithError("status", "Your balance is insufficient — recharge your own account first.")
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Recharge approved and added to the downline balance.")
	return web.Back()
}

func RechargeReject(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	row, err := ownRecharge(r, actor, r.PathValue("recharge"))
	if err != nil {
		return web.Fail(err)
	}
	claimed, err := model.Query[models.Recharge]().
		WhereEq("id", row.ID).WhereEq("status", "pending").
		Update(r, db.Values{"status": "rejected"})
	if err != nil {
		return web.Fail(err)
	}
	if claimed == 0 {
		return web.Back().WithError("status", "This recharge request has already been processed.")
	}
	inertia.Flash(r, "toast", "Recharge request has been rejected.")
	return web.Back()
}

// --- Recharge my account (mock/manual request, no real payment) ---

// visibleGateways mirrors PHP: SSP pays through the parent SP's
// gateways, SP/admin through system gateways; fall back to system
// gateways when the parent has none configured.
func visibleGateways(r *web.Request, actor *models.User) ([]models.PaymentGateway, error) {
	if actor.Role == models.RoleSSP && actor.ParentID != nil {
		rows, err := model.Query[models.PaymentGateway]().
			WhereEq("user_id", *actor.ParentID).WhereEq("status", true).
			OrderBy("id").Get(r)
		if err != nil {
			return nil, err
		}
		if len(rows) > 0 {
			return rows, nil
		}
	}
	rows, err := model.Query[models.PaymentGateway]().
		WhereEq("status", true).OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	system := make([]models.PaymentGateway, 0, len(rows))
	for _, g := range rows {
		if g.UserID == nil {
			system = append(system, g)
		}
	}
	return system, nil
}

func MyRecharge(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	gateways, err := visibleGateways(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	mine, err := model.Query[models.Recharge]().
		WhereEq("user_id", actor.ID).Latest().Latest("id").
		Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}
	gatewayNames, err := gatewayNameMap(r)
	if err != nil {
		return web.Fail(err)
	}
	props := childPageProps(actor)
	props["gateways"] = gateways
	props["recharges"] = mine
	props["gateway_names"] = gatewayNames
	return inertia.Render("ResellerMyRecharge", props)
}

type MyRechargeForm struct {
	AmountPaisa int64       `json:"amount_paisa"`
	GatewayID   int64       `json:"gateway_id"`
	ManualData  string      `json:"manual_data"`
	SenderPhone string      `json:"sender_phone"`
	Attachment  *web.Upload `json:"attachment"`
}

func (f *MyRechargeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AmountPaisa, rule.Required, rule.Min(100)),
		rule.Field(&f.ManualData, rule.Max(1000)),
		rule.Field(&f.SenderPhone, rule.Max(30)),
		// Payment receipt/screenshot (PHP accept="image/*,.pdf").
		rule.Field(&f.Attachment,
			rule.Mimes("png", "jpg", "gif", "webp", "pdf"),
			rule.Max(uploads.MaxImageKB)),
	)
}

// MyRechargeStore files a pending recharge request (mock/manual — no
// real gateway charge). SSP requests go to the parent SP; SP/admin
// requests go to the admin queue (reseller_id null, as in PHP).
func MyRechargeStore(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[MyRechargeForm]()
	if err != nil {
		return web.Fail(err)
	}
	var gatewayID *int64
	var chosen *models.PaymentGateway
	if form.GatewayID > 0 {
		gateways, err := visibleGateways(r, actor)
		if err != nil {
			return web.Fail(err)
		}
		for i := range gateways {
			if gateways[i].ID == form.GatewayID {
				gatewayID = &gateways[i].ID
				chosen = &gateways[i]
				break
			}
		}
		if gatewayID == nil {
			return web.Back().WithError("gateway_id", "This gateway is not available to you.")
		}
	}
	// Gateway customer requirements (PHP phone_required / accept_img).
	if chosen != nil && chosen.PhoneRequired && strings.TrimSpace(form.SenderPhone) == "" {
		return web.Back().WithError("sender_phone", "Sender phone number is required for this gateway.")
	}
	if chosen != nil && !chosen.AcceptImg && form.Attachment != nil {
		return web.Back().WithError("attachment", "Receipt upload is not enabled for this gateway.")
	}
	manualText := strings.TrimSpace(form.ManualData)
	if phone := strings.TrimSpace(form.SenderPhone); phone != "" {
		if manualText != "" {
			manualText += " · "
		}
		manualText += "Sender: " + phone
	}
	var manual *string
	if manualText != "" {
		manual = &manualText
	}
	row := models.Recharge{
		UserID: actor.ID, GatewayID: gatewayID,
		AmountPaisa: form.AmountPaisa, ManualData: manual,
		InvoiceNo: fmt.Sprintf("RCH-%d-%d", time.Now().Unix(), actor.ID),
		Status:    "pending",
	}
	if actor.Role == models.RoleSSP && actor.ParentID != nil {
		row.ResellerID = actor.ParentID
	}
	if form.Attachment != nil {
		path, err := uploads.StoreImage(r, form.Attachment, "receipts")
		if err != nil {
			return web.Fail(err)
		}
		row.Attachment = &path
	}
	if err := model.Create(r, &row); err != nil {
		if row.Attachment != nil {
			uploads.DeleteImage(r, *row.Attachment)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Recharge request submitted — awaiting approval.")
	return web.Redirect("/reseller/my-recharge")
}

// --- Payment gateways (add / manage / edit) ---

var gatewayDrivers = map[string]bool{
	"piprapay": true, "sslcommerz": true, "bkash": true,
	"manual": true, "mock": true,
}

type GatewayPageForm struct {
	Name        string `json:"name"`
	Driver      string `json:"driver"`
	Mode        string `json:"mode"`
	ChargePaisa int64  `json:"charge_paisa"`
	// ChargePercent is the PHP percentage fee as typed (e.g. "1.5");
	// stored integer-exact as charge_percent_x100.
	ChargePercent string      `json:"charge_percent"`
	Currency      string      `json:"currency"`
	ConfigRef     string      `json:"config_ref"`
	Instructions  string      `json:"instructions"`
	IsManual      bool        `json:"is_manual"`
	Status        bool        `json:"status"`
	PhoneRequired bool        `json:"phone_required"`
	AcceptImg     bool        `json:"accept_img"`
	LogoFile      *web.Upload `json:"logo_file"`
}

func (f *GatewayPageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Driver, rule.Required, rule.Max(50)),
		rule.Field(&f.Mode, rule.Max(20)),
		rule.Field(&f.ChargePercent, rule.Max(10)),
		rule.Field(&f.Currency, rule.Max(10)),
		rule.Field(&f.ConfigRef, rule.Max(255)),
		rule.Field(&f.Instructions, rule.Max(2000)),
		rule.Field(&f.ChargePaisa, rule.Min(0)),
		rule.Field(&f.LogoFile, rule.Image, rule.Max(uploads.MaxImageKB)),
	)
}

// chargePercentX100 parses "1.5" -> 150 without float money math.
func (f *GatewayPageForm) chargePercentX100() (int64, bool) {
	raw := strings.TrimSpace(f.ChargePercent)
	if raw == "" {
		return 0, true
	}
	whole, frac, _ := strings.Cut(raw, ".")
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || w < 0 || w > 100 {
		return 0, false
	}
	frac = (frac + "00")[:2]
	fr, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, false
	}
	return w*100 + fr, true
}

func (f *GatewayPageForm) apply(row *models.PaymentGateway) {
	mode := f.Mode
	if mode == "" {
		mode = "sandbox"
	}
	currency := f.Currency
	if currency == "" {
		currency = "BDT"
	}
	row.Name, row.Driver, row.Mode = f.Name, f.Driver, mode
	row.Status = f.Status
	row.IsManual = f.IsManual || f.Driver == "manual"
	row.PhoneRequired = f.PhoneRequired
	row.AcceptImg = f.AcceptImg
	row.ChargePaisa, row.Currency = f.ChargePaisa, currency
	if pct, ok := f.chargePercentX100(); ok {
		row.ChargePercentX100 = pct
	}
	if f.ConfigRef != "" {
		row.ConfigRef = &f.ConfigRef
	}
	if f.Instructions != "" {
		row.Instructions = &f.Instructions
	} else {
		row.Instructions = nil
	}
}

func GatewaysCreate(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	props := childPageProps(actor)
	props["drivers"] = []string{"manual", "mock", "bkash", "piprapay", "sslcommerz"}
	return inertia.Render("ResellerGatewayCreate", props)
}

// GatewayStorePage creates the actor's own gateway (admin: system).
// Only a config reference is stored, never a secret value.
func GatewayStorePage(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[GatewayPageForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !gatewayDrivers[form.Driver] {
		return web.Back().WithError("driver", "Unknown gateway driver.")
	}
	if _, ok := form.chargePercentX100(); !ok {
		return web.Back().WithError("charge_percent", "Enter the charge % correctly (0–100, e.g. 1.5).")
	}
	row := models.PaymentGateway{}
	if !actor.IsAdmin() {
		row.UserID = &actor.ID
	}
	form.apply(&row)
	if form.LogoFile != nil {
		path, err := uploads.StoreImage(r, form.LogoFile, "gateways")
		if err != nil {
			return web.Fail(err)
		}
		row.Image = &path
	}
	if err := model.Create(r, &row); err != nil {
		if row.Image != nil {
			uploads.DeleteImage(r, *row.Image)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Gateway has been created.")
	return web.Redirect("/reseller/gateways")
}

// GatewaysManage lists own gateways (editable) plus system gateways
// (read-only for resellers).
func GatewaysManage(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	rows, err := model.Query[models.PaymentGateway]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	own := make([]models.PaymentGateway, 0)
	system := make([]models.PaymentGateway, 0)
	for _, g := range rows {
		switch {
		case actor.IsAdmin() && g.UserID == nil:
			own = append(own, g)
		case g.UserID != nil && *g.UserID == actor.ID:
			own = append(own, g)
		case g.UserID == nil:
			system = append(system, g)
		}
	}
	props := childPageProps(actor)
	props["gateways"] = own
	props["system_gateways"] = system
	props["drivers"] = []string{"manual", "mock", "bkash", "piprapay", "sslcommerz"}
	return inertia.Render("ResellerGateways", props)
}

// ownGateway enforces gateway ownership: another reseller's (or a
// system) gateway is forbidden for edit/delete.
func ownGateway(r *web.Request, actor *models.User) (models.PaymentGateway, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("gateway"), 10, 64)
	if err != nil {
		return models.PaymentGateway{}, web.Abort(http.StatusNotFound)
	}
	row, err := model.Find[models.PaymentGateway](r, id)
	if err != nil {
		return models.PaymentGateway{}, web.Abort(http.StatusNotFound)
	}
	if actor.IsAdmin() {
		return row, nil
	}
	if row.UserID == nil || *row.UserID != actor.ID {
		return models.PaymentGateway{}, web.Abort(http.StatusForbidden)
	}
	return row, nil
}

func GatewayUpdatePage(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	row, fail := ownGateway(r, actor)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[GatewayPageForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !gatewayDrivers[form.Driver] {
		return web.Back().WithError("driver", "Unknown gateway driver.")
	}
	if _, ok := form.chargePercentX100(); !ok {
		return web.Back().WithError("charge_percent", "Enter the charge % correctly (0–100, e.g. 1.5).")
	}
	// Keep the stored config reference when the form leaves it blank,
	// so editing never wipes the env/vault pointer.
	keepRef := row.ConfigRef
	oldImage := row.Image
	form.apply(&row)
	if form.ConfigRef == "" {
		row.ConfigRef = keepRef
	}
	var newImage *string
	if form.LogoFile != nil {
		path, err := uploads.StoreImage(r, form.LogoFile, "gateways")
		if err != nil {
			return web.Fail(err)
		}
		newImage = &path
		row.Image = newImage
	}
	if err := model.Save(r, &row); err != nil {
		if newImage != nil {
			uploads.DeleteImage(r, *newImage)
		}
		return web.Fail(err)
	}
	if newImage != nil && oldImage != nil && *oldImage != *newImage {
		uploads.DeleteImage(r, *oldImage)
	}
	inertia.Flash(r, "toast", "Gateway has been updated.")
	return web.Back()
}

func GatewayDestroyPage(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	row, fail := ownGateway(r, actor)
	if fail != nil {
		return fail
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	if row.Image != nil {
		uploads.DeleteImage(r, *row.Image)
	}
	inertia.Flash(r, "toast", "Gateway has been deleted.")
	return web.Back()
}

// --- SMS traffic reports (self + downline) ---

type trafficRow struct {
	UserID    int64  `json:"user_id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	Total     int64  `json:"total"`
	Delivered int64  `json:"delivered"`
	Failed    int64  `json:"failed"`
	Pending   int64  `json:"pending"`
	Segments  int64  `json:"segments"`
	CostPaisa int64  `json:"cost_paisa"`
}

type operatorRow struct {
	Operator  string `json:"operator"`
	Total     int64  `json:"total"`
	Delivered int64  `json:"delivered"`
	Failed    int64  `json:"failed"`
	CostPaisa int64  `json:"cost_paisa"`
}

// downlineUsers returns actor + direct children (+ SSPs' customers
// for an SP), the traffic/profit report scope.
func downlineUsers(r *web.Request, actor *models.User) ([]models.User, error) {
	users := []models.User{*actor}
	children, err := model.Query[models.User]().
		WhereEq("parent_id", actor.ID).OrderBy("id").Limit(200).Get(r)
	if err != nil {
		return nil, err
	}
	users = append(users, children...)
	if actor.Role == models.RoleSP && len(children) > 0 {
		childIDs := make([]any, 0, len(children))
		for _, c := range children {
			childIDs = append(childIDs, c.ID)
		}
		grand, err := model.Query[models.User]().
			WhereIn("parent_id", childIDs).OrderBy("id").Limit(500).Get(r)
		if err != nil {
			return nil, err
		}
		users = append(users, grand...)
	}
	return users, nil
}

type trafficFilters struct {
	Keyword  string
	UserID   int64
	Operator string
	Status   string
	Sender   string
}

func parseTrafficFilters(r *web.Request) trafficFilters {
	q := r.URL.Query()
	uid, _ := strconv.ParseInt(q.Get("user_id"), 10, 64)
	return trafficFilters{
		Keyword:  strings.TrimSpace(q.Get("keyword")),
		UserID:   uid,
		Operator: strings.TrimSpace(q.Get("operator")),
		Status:   strings.TrimSpace(q.Get("status")),
		Sender:   strings.TrimSpace(q.Get("sender_id")),
	}
}

// apply adds the PHP traffic-log filters (keyword/number, operator,
// delivery status, sender id) to a message query. Sender lives on the
// campaign, so it resolves to campaign IDs first.
func (f trafficFilters) apply(r *web.Request, q *model.Builder[models.Message]) (*model.Builder[models.Message], error) {
	if f.Keyword != "" {
		pattern := "%" + f.Keyword + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
			return q.WhereLike("recipient", pattern, false).
				OrWhereLike("body", pattern, false)
		})
	}
	if f.Operator != "" {
		q = q.WhereEq("gateway_name", f.Operator)
	}
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	}
	if f.Sender != "" {
		campaigns, err := model.Query[models.Campaign]().
			WhereLike("sender_label", "%"+f.Sender+"%", false).
			Limit(500).Get(r)
		if err != nil {
			return nil, err
		}
		ids := make([]any, 0, len(campaigns))
		for _, c := range campaigns {
			ids = append(ids, c.ID)
		}
		if len(ids) == 0 {
			ids = append(ids, int64(-1))
		}
		q = q.WhereIn("campaign_id", ids)
	}
	return q, nil
}

func trafficData(r *web.Request, actor *models.User) (map[string]any, *web.Response) {
	q := r.URL.Query()
	from, to := periodRange(q.Get("preset"), q.Get("from_date"), q.Get("to_date"))
	filters := parseTrafficFilters(r)

	users, err := downlineUsers(r, actor)
	if err != nil {
		return nil, web.Fail(err)
	}
	// Downline-user filter: only an in-scope user can be selected.
	if filters.UserID > 0 {
		scoped := make([]models.User, 0, 1)
		for _, u := range users {
			if u.ID == filters.UserID {
				scoped = append(scoped, u)
			}
		}
		users = scoped
	}

	rows := make([]trafficRow, 0, len(users))
	var summary trafficRow
	for _, u := range users {
		base := model.Query[models.Message]().
			WhereEq("user_id", u.ID).WhereBetween("created_at", from, to)
		base, err = filters.apply(r, base)
		if err != nil {
			return nil, web.Fail(err)
		}
		username := ""
		if u.Username != nil {
			username = *u.Username
		}
		row := trafficRow{UserID: u.ID, Name: u.Name, Email: u.Email,
			Username: username, Role: string(u.Role)}
		total, _ := base.Count(r)
		delivered, _ := base.WhereEq("status", "delivered").Count(r)
		failed, _ := base.WhereEq("status", "failed").Count(r)
		undelivered, _ := base.WhereEq("status", "undelivered").Count(r)
		pending, _ := base.WhereEq("status", "queued").Count(r)
		row.Total, row.Delivered = int64(total), int64(delivered)
		row.Failed = int64(failed + undelivered)
		row.Pending = int64(pending)
		row.Segments, _ = base.Sum[int64](r, "segments")
		row.CostPaisa, _ = base.Sum[int64](r, "cost_paisa")
		rows = append(rows, row)
		summary.Total += row.Total
		summary.Delivered += row.Delivered
		summary.Failed += row.Failed
		summary.Pending += row.Pending
		summary.Segments += row.Segments
		summary.CostPaisa += row.CostPaisa
	}

	ids := make([]any, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}
	if len(ids) == 0 {
		ids = append(ids, int64(-1))
	}
	recentQ := model.Query[models.Message]().
		WhereIn("user_id", ids).WhereBetween("created_at", from, to).With("user")
	recentQ, err = filters.apply(r, recentQ)
	if err != nil {
		return nil, web.Fail(err)
	}
	recent, err := recentQ.Latest().Latest("id").Limit(50).Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}

	// Operator (gateway) breakdown + unique recipients, aggregated
	// from the same filtered scope (capped fetch; counts above stay
	// exact via Count/Sum).
	opQ := model.Query[models.Message]().
		WhereIn("user_id", ids).WhereBetween("created_at", from, to)
	opQ, err = filters.apply(r, opQ)
	if err != nil {
		return nil, web.Fail(err)
	}
	opMessages, err := opQ.OrderBy("id").Limit(20000).Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	operators := map[string]*operatorRow{}
	recipients := map[string]bool{}
	dailyCounts := map[string]int64{}
	for _, m := range opMessages {
		name := "Unknown"
		if m.GatewayName != nil && *m.GatewayName != "" {
			name = *m.GatewayName
		}
		op := operators[name]
		if op == nil {
			op = &operatorRow{Operator: name}
			operators[name] = op
		}
		op.Total++
		op.CostPaisa += m.CostPaisa
		switch m.Status {
		case "delivered":
			op.Delivered++
		case "failed", "undelivered":
			op.Failed++
		}
		recipients[m.Recipient] = true
		dailyCounts[m.CreatedAt.Format("2006-01-02")]++
	}
	type dailyCount struct {
		Date  string `json:"date"`
		Total int64  `json:"total"`
	}
	daily := make([]dailyCount, 0, len(dailyCounts))
	for day, total := range dailyCounts {
		daily = append(daily, dailyCount{day, total})
	}
	sort.Slice(daily, func(i, j int) bool { return daily[i].Date < daily[j].Date })
	operatorRows := make([]operatorRow, 0, len(operators))
	for _, op := range operators {
		operatorRows = append(operatorRows, *op)
	}

	allUsers, err := downlineUsers(r, actor)
	if err != nil {
		return nil, web.Fail(err)
	}
	return map[string]any{
		"from": from, "to": to, "preset": q.Get("preset"),
		"from_date": q.Get("from_date"), "to_date": q.Get("to_date"),
		"summary": summary, "rows": rows, "recent": recent,
		"operators": operatorRows, "unique_recipients": len(recipients),
		"daily":        daily,
		"filter_users": allUsers,
		"filters": map[string]any{
			"keyword": filters.Keyword, "user_id": filters.UserID,
			"operator": filters.Operator, "status": filters.Status,
			"sender_id": filters.Sender,
		},
	}, nil
}

// TrafficReports summarizes message traffic for the actor and the whole
// downline (SP: SSPs + their customers; SSP: own customers).
func TrafficReports(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	data, fail := trafficData(r, actor)
	if fail != nil {
		return fail
	}
	props := childPageProps(actor)
	for k, v := range data {
		props[k] = v
	}
	return inertia.Render("ResellerTraffic", props)
}

// TrafficExport downloads the filtered traffic-by-user rows as CSV
// (PHP reports export endpoint).
func TrafficExport(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	data, fail := trafficData(r, actor)
	if fail != nil {
		return fail
	}
	var b strings.Builder
	b.WriteString("user_id,name,username,email,role,total,delivered,failed,pending,segments,cost_paisa\n")
	for _, row := range data["rows"].([]trafficRow) {
		fmt.Fprintf(&b, "%d,%s,%s,%s,%s,%d,%d,%d,%d,%d,%d\n",
			row.UserID, csvCell(row.Name), csvCell(row.Username),
			csvCell(row.Email), row.Role, row.Total, row.Delivered,
			row.Failed, row.Pending, row.Segments, row.CostPaisa)
	}
	return web.Attachment("sms-traffic.csv", strings.NewReader(b.String()))
}

func csvCell(s string) string {
	if strings.ContainsAny(s, ",\"\n") {
		return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
	}
	return s
}

// Package billing serves plans, manual recharge requests and plan subscribes.
// Online gateway checkout (PipraPay/SSLCommerz/bKash) is NOT wired: no real
// payment is taken here. Approval credits balance exactly once (status guard
// inside the transaction), unlike the PHP double-approve quirk.
package billing

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/currency"
	"app/models"
	"app/uploads"
)

// gatewayNames maps payment-gateway ids to display names for the PHP
// Payment Gateway column on recharge/subscriber lists.
func gatewayNames(r *web.Request) (map[int64]string, error) {
	gateways, err := model.Query[models.PaymentGateway]().Limit(200).Get(r)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, g := range gateways {
		names[g.ID] = g.Name
	}
	return names, nil
}

// validPaymentMethods are the PHP subscribe/recharge modal methods.
var validPaymentMethods = map[string]bool{
	"bank": true, "bkash": true, "rocket": true, "nagad": true,
	"upay": true, "manual": true, "cash": true,
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	plans, err := model.Query[models.Plan]().WhereEq("status", true).
		Oldest("price_paisa").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	recharges, err := model.Query[models.Recharge]().
		WhereEq("user_id", user.ID).Latest().Latest("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}
	subscribes, err := model.Query[models.PlanSubscribe]().
		WhereEq("user_id", user.ID).With("plan").Latest().Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	// Display-only conversion (user preference or default currency);
	// balance_paisa and every price_paisa stay BDT paisa.
	conv, err := currency.Resolve(r, user)
	if err != nil {
		return web.Fail(err)
	}
	planDisplays := make(map[int64]string, len(plans))
	for _, plan := range plans {
		planDisplays[plan.ID] = conv.FormatPaisa(plan.PricePaisa)
	}
	names, err := gatewayNames(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Billing", inertia.Props{
		"plans": plans, "recharges": recharges, "subscribes": subscribes,
		"gateway_names":       names,
		"balance_paisa":       user.BalancePaisa,
		"currency":            conv.Target,
		"balance_display":     conv.FormatPaisa(user.BalancePaisa),
		"plan_price_displays": planDisplays,
	})
}

type RechargeForm struct {
	AmountPaisa int64 `json:"amount_paisa"`
	// AmountTaka is the customer-facing amount in taka (PHP recharge
	// modal); when present it wins over the legacy paisa field.
	AmountTaka    float64 `json:"amount_taka"`
	ManualData    string  `json:"manual_data"`
	PaymentMethod string  `json:"payment_method"`
	TransactionID string  `json:"transaction_id"`
	GatewayID     int64   `json:"gateway_id"`
	// Proof is the manual-gateway payment proof image (PHP checkout).
	Proof *web.Upload `json:"proof"`
}

func (f *RechargeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AmountPaisa, rule.Min(0)),
		rule.Field(&f.ManualData, rule.Max(1000)),
		rule.Field(&f.PaymentMethod, rule.Max(50)),
		rule.Field(&f.TransactionID, rule.Max(100)),
		rule.Field(&f.Proof, rule.Image, rule.Max(uploads.MaxImageKB)),
	)
}

func RechargeStore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[RechargeForm]()
	if err != nil {
		return web.Fail(err)
	}
	amount := form.AmountPaisa
	if form.AmountTaka > 0 {
		amount = int64(form.AmountTaka*100 + 0.5)
	}
	if amount < 100 {
		return web.Invalid("amount_taka", "Recharge at least 1 taka.")
	}
	var manual *string
	if form.ManualData != "" {
		manual = &form.ManualData
	}
	row := models.Recharge{
		UserID: user.ID, AmountPaisa: amount, ManualData: manual,
		InvoiceNo: fmt.Sprintf("RCH-%d-%d", time.Now().Unix(), user.ID),
		Status:    "pending",
	}
	if method := strings.ToLower(strings.TrimSpace(form.PaymentMethod)); method != "" {
		if !validPaymentMethods[method] {
			// Gateway display names from the checkout page are kept as-is.
			row.PaymentMethod = &form.PaymentMethod
		} else {
			row.PaymentMethod = &method
		}
	}
	if form.TransactionID != "" {
		row.TransactionID = &form.TransactionID
	}
	if form.GatewayID > 0 {
		if _, err := model.Query[models.PaymentGateway]().
			WhereEq("id", form.GatewayID).WhereEq("status", true).First(r); err == nil {
			row.GatewayID = &form.GatewayID
		}
	}
	if form.Proof != nil {
		stored, err := uploads.StoreImage(r, form.Proof, "payment-proofs")
		if err != nil {
			return web.Fail(err)
		}
		row.ProofImage = &stored
	}
	if user.ParentID != nil {
		row.ResellerID = user.ParentID
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Recharge request sent — awaiting approval.")
	return web.Back()
}

type SubscribeForm struct {
	PaymentMethod string `json:"payment_method"`
	TransactionID string `json:"transaction_id"`
}

func (f *SubscribeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaymentMethod, rule.Max(50)),
		rule.Field(&f.TransactionID, rule.Max(100)),
	)
}

func Subscribe(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	plan, err := model.Query[models.Plan]().
		WhereEq("id", r.PathValue("plan")).WhereEq("status", true).First(r)
	if err != nil {
		return web.Fail(err)
	}
	// PHP subscribe modal: payment method + transaction id (optional —
	// the one-click subscribe keeps working without them).
	form, _ := r.Validate[SubscribeForm]()
	expire := time.Now().AddDate(0, 0, durationDays(plan.Duration))
	invoice := fmt.Sprintf("PLN-%d-%d", time.Now().Unix(), user.ID)
	row := models.PlanSubscribe{
		PlanID: plan.ID, UserID: user.ID, InvoiceNo: &invoice,
		PricePaisa: plan.PricePaisa, MaskingRatePaisa: plan.MaskingRatePaisa,
		NonMaskingRatePaisa: plan.NonMaskingRatePaisa, TotalSMS: plan.TotalSMS,
		Status: "pending", WillExpire: &expire,
	}
	if method := strings.ToLower(strings.TrimSpace(form.PaymentMethod)); method != "" {
		row.PaymentMethod = &method
	}
	if form.TransactionID != "" {
		row.TransactionID = &form.TransactionID
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Plan request sent — awaiting approval.")
	return web.Back()
}

func durationDays(d string) int {
	var n int
	if _, err := fmt.Sscanf(d, "%d", &n); err == nil && n > 0 {
		return n
	}
	return 30
}

func AdminIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[struct {
		Search string `json:"search"`
		Status string `json:"status"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	rechargeQuery := model.Query[models.Recharge]().With("user")
	subscribeQuery := model.Query[models.PlanSubscribe]().With("user").With("plan")
	if filters.Status != "" {
		rechargeQuery = rechargeQuery.WhereEq("status", filters.Status)
		subscribeQuery = subscribeQuery.WhereEq("status", filters.Status)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		rechargeQuery = rechargeQuery.WhereLike("invoice_no", pattern, false)
		subscribeQuery = subscribeQuery.WhereLike("invoice_no", pattern, false)
	}
	recharges, err := rechargeQuery.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	subscribes, err := subscribeQuery.Latest().Latest("id").Paginate(r, r.PageNamed("subs", 20))
	if err != nil {
		return web.Fail(err)
	}
	// Payment Gateway column (PHP recharges/subscribers index).
	gateways, err := model.Query[models.PaymentGateway]().Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	gatewayNames := map[int64]string{}
	for _, g := range gateways {
		gatewayNames[g.ID] = g.Name
	}
	return inertia.Render("AdminBilling", inertia.Props{
		"recharges": recharges, "subscribes": subscribes,
		"search": filters.Search, "status": filters.Status,
		"gateway_names": gatewayNames,
	})
}

var ErrNotPending = errors.New("billing: not pending")

// ApproveRecharge credits the customer once; a second approve is a no-op error.
func ApproveRecharge(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	id := r.PathValue("recharge")
	var notifyUserID, notifyAmount int64
	err := db.Transaction(r, func(ctx context.Context) error {
		row, err := model.Query[models.Recharge]().WhereEq("id", id).First(ctx)
		if err != nil {
			return err
		}
		if row.Status != "pending" {
			return ErrNotPending
		}
		balance, err := db.Table("users").WhereEq("id", row.UserID).LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		if _, err := db.Table("users").WhereEq("id", row.UserID).
			Increment(ctx, "balance_paisa", row.AmountPaisa); err != nil {
			return err
		}
		ledger := models.Transaction{
			UserID: row.UserID, Type: "recharge", AmountPaisa: row.AmountPaisa,
			BalanceAfterPaisa: balance + row.AmountPaisa, Reference: &row.InvoiceNo,
		}
		if err := model.Create(ctx, &ledger); err != nil {
			return err
		}
		row.Status = "approved"
		if err := model.Save(ctx, &row); err != nil {
			return err
		}
		notifyUserID, notifyAmount = row.UserID, row.AmountPaisa
		return nil
	})
	if errors.Is(err, ErrNotPending) {
		return web.Back().WithError("status", "This recharge has already been processed.")
	}
	if err != nil {
		return web.Fail(err)
	}
	_ = models.NotifyRechargeApproved(r, notifyUserID, notifyAmount)
	inertia.Flash(r, "toast", "Recharge approved, balance added.")
	return web.Back()
}

func RejectRecharge(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	row, err := model.FromRoute[models.Recharge](r, "recharge")
	if err != nil {
		return web.Fail(err)
	}
	if row.Status != "pending" {
		return web.Back().WithError("status", "This recharge has already been processed.")
	}
	row.Status = "rejected"
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Recharge rejected.")
	return web.Back()
}

// ApproveSubscribe credits plan price as balance and snapshots plan rates
// onto the user (PHP manual plan purchase behavior), exactly once.
func ApproveSubscribe(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	id := r.PathValue("subscribe")
	var notifyUserID, notifyAmount int64
	err := db.Transaction(r, func(ctx context.Context) error {
		row, err := model.Query[models.PlanSubscribe]().WhereEq("id", id).First(ctx)
		if err != nil {
			return err
		}
		if row.Status != "pending" {
			return ErrNotPending
		}
		user, err := model.Query[models.User]().WhereEq("id", row.UserID).First(ctx)
		if err != nil {
			return err
		}
		balance, err := db.Table("users").WhereEq("id", row.UserID).LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		if _, err := db.Table("users").WhereEq("id", row.UserID).
			Increment(ctx, "balance_paisa", row.PricePaisa); err != nil {
			return err
		}
		user.MaskingRatePaisa = row.MaskingRatePaisa
		user.NonMaskingRatePaisa = row.NonMaskingRatePaisa
		user.BalancePaisa = balance + row.PricePaisa
		if err := model.Save(ctx, &user); err != nil {
			return err
		}
		ledger := models.Transaction{
			UserID: row.UserID, Type: "plan_purchase", AmountPaisa: row.PricePaisa,
			BalanceAfterPaisa: balance + row.PricePaisa, Reference: row.InvoiceNo,
		}
		if err := model.Create(ctx, &ledger); err != nil {
			return err
		}
		row.Status = "approved"
		if err := model.Save(ctx, &row); err != nil {
			return err
		}
		notifyUserID, notifyAmount = row.UserID, row.PricePaisa
		return nil
	})
	if errors.Is(err, ErrNotPending) {
		return web.Back().WithError("status", "This plan has already been processed.")
	}
	if err != nil {
		return web.Fail(err)
	}
	_ = models.NotifyRechargeApproved(r, notifyUserID, notifyAmount)
	inertia.Flash(r, "toast", "Plan approved, balance and rate updated.")
	return web.Back()
}

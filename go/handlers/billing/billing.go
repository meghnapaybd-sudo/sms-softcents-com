// Package billing serves plans, manual recharge requests and plan subscribes.
// Online gateway checkout (PipraPay/SSLCommerz/bKash) is NOT wired: no real
// payment is taken here. Approval credits balance exactly once (status guard
// inside the transaction), unlike the PHP double-approve quirk.
package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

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
	return inertia.Render("Billing", inertia.Props{
		"plans": plans, "recharges": recharges, "subscribes": subscribes,
		"balance_paisa": user.BalancePaisa,
	})
}

type RechargeForm struct {
	AmountPaisa int64  `json:"amount_paisa"`
	ManualData  string `json:"manual_data"`
}

func (f *RechargeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AmountPaisa, rule.Required, rule.Min(100)),
		rule.Field(&f.ManualData, rule.Max(1000)),
	)
}

func RechargeStore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[RechargeForm]()
	if err != nil {
		return web.Fail(err)
	}
	var manual *string
	if form.ManualData != "" {
		manual = &form.ManualData
	}
	row := models.Recharge{
		UserID: user.ID, AmountPaisa: form.AmountPaisa, ManualData: manual,
		InvoiceNo: fmt.Sprintf("RCH-%d-%d", time.Now().Unix(), user.ID),
		Status:    "pending",
	}
	if user.ParentID != nil {
		row.ResellerID = user.ParentID
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Recharge অনুরোধ পাঠানো হয়েছে — অনুমোদনের অপেক্ষায়।")
	return web.Back()
}

func Subscribe(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	plan, err := model.Query[models.Plan]().
		WhereEq("id", r.PathValue("plan")).WhereEq("status", true).First(r)
	if err != nil {
		return web.Fail(err)
	}
	expire := time.Now().AddDate(0, 0, durationDays(plan.Duration))
	invoice := fmt.Sprintf("PLN-%d-%d", time.Now().Unix(), user.ID)
	row := models.PlanSubscribe{
		PlanID: plan.ID, UserID: user.ID, InvoiceNo: &invoice,
		PricePaisa: plan.PricePaisa, MaskingRatePaisa: plan.MaskingRatePaisa,
		NonMaskingRatePaisa: plan.NonMaskingRatePaisa, TotalSMS: plan.TotalSMS,
		Status: "pending", WillExpire: &expire,
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Plan অনুরোধ পাঠানো হয়েছে — অনুমোদনের অপেক্ষায়।")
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
	recharges, err := model.Query[models.Recharge]().With("user").
		Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	subscribes, err := model.Query[models.PlanSubscribe]().With("user").With("plan").
		Latest().Latest("id").Paginate(r, r.PageNamed("subs", 20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminBilling", inertia.Props{
		"recharges": recharges, "subscribes": subscribes,
	})
}

var ErrNotPending = errors.New("billing: not pending")

// ApproveRecharge credits the customer once; a second approve is a no-op error.
func ApproveRecharge(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	id := r.PathValue("recharge")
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
		return model.Save(ctx, &row)
	})
	if errors.Is(err, ErrNotPending) {
		return web.Back().WithError("status", "এই recharge আগেই প্রসেস হয়েছে।")
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Recharge অনুমোদিত, balance যোগ হয়েছে।")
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
		return web.Back().WithError("status", "এই recharge আগেই প্রসেস হয়েছে।")
	}
	row.Status = "rejected"
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Recharge বাতিল করা হয়েছে।")
	return web.Back()
}

// ApproveSubscribe credits plan price as balance and snapshots plan rates
// onto the user (PHP manual plan purchase behavior), exactly once.
func ApproveSubscribe(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	id := r.PathValue("subscribe")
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
		return model.Save(ctx, &row)
	})
	if errors.Is(err, ErrNotPending) {
		return web.Back().WithError("status", "এই plan আগেই প্রসেস হয়েছে।")
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Plan অনুমোদিত, balance ও rate আপডেট হয়েছে।")
	return web.Back()
}

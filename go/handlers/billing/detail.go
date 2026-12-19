package billing

// Recharge / plan-subscriber granularity (PHP users.recharges.show,
// admin.recharges.show|print|filter, admin.subscribers.show|print|filter
// and the user-side twins): invoice-style show + printable page, and
// status/date/search filters. Ownership is strict on the user side —
// another user's row is a 404, never a leak. Admin variants re-check
// AdminOnly in-handler on top of the route permission middleware.

import (
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// ---------- shared filter parsing ----------

type billingFilters struct {
	Search string `json:"search"`
	Status string `json:"status"` // pending|approved|rejected|canceled
	From   string `json:"from"`   // YYYY-MM-DD
	To     string `json:"to"`     // YYYY-MM-DD
	UserID int64  `json:"user_id"`
}

func (f *billingFilters) Rules() validation.Rules { return validation.For(f) }

// parseBillingFilters accepts query params (GET) and form/JSON body
// (POST filter endpoints, PHP softcentsFilter shape).
func parseBillingFilters(r *web.Request) billingFilters {
	f, _ := r.Query[billingFilters]()
	if r.Method == http.MethodPost {
		if body, err := r.Validate[billingFilters](); err == nil {
			if body.Search != "" {
				f.Search = body.Search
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
			if body.UserID != 0 {
				f.UserID = body.UserID
			}
		}
	}
	if f.Search == "" {
		f.Search = r.FormValue("search")
	}
	if f.Status == "" {
		f.Status = r.FormValue("status")
	}
	if f.From == "" {
		f.From = r.FormValue("from")
	}
	if f.To == "" {
		f.To = r.FormValue("to")
	}
	return f
}

var validBillingStatuses = map[string]bool{
	"pending": true, "approved": true, "rejected": true, "canceled": true,
}

// dateBounds parses from/to in server-local time (same clock as
// dashboard "today"); ok=false on a malformed date.
func (f billingFilters) dateBounds() (from, to *time.Time, ok bool) {
	if f.From != "" {
		t, err := time.ParseInLocation("2006-01-02", f.From, time.Local)
		if err != nil {
			return nil, nil, false
		}
		from = &t
	}
	if f.To != "" {
		t, err := time.ParseInLocation("2006-01-02", f.To, time.Local)
		if err != nil {
			return nil, nil, false
		}
		end := t.Add(24*time.Hour - time.Second)
		to = &end
	}
	return from, to, true
}

func badFilterDate(r *web.Request) *web.Response {
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": false, "message": "Date must be in YYYY-MM-DD format.",
		}).WithStatus(http.StatusBadRequest)
	}
	return web.Back().WithError("from", "Date must be in YYYY-MM-DD format.")
}

// matchingOwnerIDs finds users by name/email/phone/username for the
// admin search (same shape as adminpanel.matchingUserIDs).
func matchingOwnerIDs(r *web.Request, search string) ([]int64, error) {
	pattern := "%" + search + "%"
	users, err := model.Query[models.User]().
		WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("phone", pattern, false).
				OrWhereLike("username", pattern, false)
		}).
		Limit(500).Get(r)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}
	return ids, nil
}

// ---------- invoice payload / print ----------

func taka(paisa int64) string {
	sign := ""
	if paisa < 0 {
		sign, paisa = "-", -paisa
	}
	return fmt.Sprintf("%s৳%d.%02d", sign, paisa/100, paisa%100)
}

func rechargeInvoice(row models.Recharge) map[string]any {
	inv := map[string]any{
		"kind": "recharge", "id": row.ID, "invoice_no": row.InvoiceNo,
		"status": row.Status, "amount_paisa": row.AmountPaisa,
		"amount": taka(row.AmountPaisa), "user_id": row.UserID,
		"gateway_id": row.GatewayID, "reseller_id": row.ResellerID,
		"notes": row.Notes, "manual_data": row.ManualData,
		"created_at": row.CreatedAt, "updated_at": row.UpdatedAt,
		"recharge": row,
	}
	if row.User != nil {
		inv["customer_name"] = row.User.Name
		inv["customer_email"] = row.User.Email
		inv["customer_phone"] = row.User.Phone
	}
	return inv
}

func subscriberInvoice(row models.PlanSubscribe) map[string]any {
	invoiceNo := ""
	if row.InvoiceNo != nil {
		invoiceNo = *row.InvoiceNo
	}
	inv := map[string]any{
		"kind": "subscriber", "id": row.ID, "invoice_no": invoiceNo,
		"status": row.Status, "amount_paisa": row.PricePaisa,
		"amount": taka(row.PricePaisa), "user_id": row.UserID,
		"plan_id": row.PlanID, "gateway_id": row.GatewayID,
		"masking_rate_paisa":     row.MaskingRatePaisa,
		"non_masking_rate_paisa": row.NonMaskingRatePaisa,
		"total_sms":              row.TotalSMS,
		"will_expire":            row.WillExpire,
		"manual_data":            row.ManualData,
		"created_at":             row.CreatedAt, "updated_at": row.UpdatedAt,
		"subscriber": row,
	}
	if row.Plan != nil {
		inv["plan_title"] = row.Plan.Title
	}
	if row.User != nil {
		inv["customer_name"] = row.User.Name
		inv["customer_email"] = row.User.Email
		inv["customer_phone"] = row.User.Phone
	}
	return inv
}

// invoiceShow renders the Inertia invoice page, or JSON for API callers.
func invoiceShow(r *web.Request, inv map[string]any) *web.Response {
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "invoice": inv})
	}
	return inertia.Render("BillingInvoice", inertia.Props{"invoice": inv})
}

// invoicePrint is a standalone printable invoice page (PHP print view);
// JSON callers get the same payload as show.
func invoicePrint(r *web.Request, inv map[string]any) *web.Response {
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "invoice": inv})
	}
	str := func(key string) string {
		switch v := inv[key].(type) {
		case string:
			return html.EscapeString(v)
		case *string:
			if v != nil {
				return html.EscapeString(*v)
			}
		case time.Time:
			return v.Format("2006-01-02 15:04")
		case *time.Time:
			if v != nil {
				return v.Format("2006-01-02")
			}
		case int64:
			return strconv.FormatInt(v, 10)
		}
		return ""
	}
	title := "Recharge Invoice"
	if inv["kind"] == "subscriber" {
		title = "Plan Subscription Invoice"
	}
	var rows strings.Builder
	add := func(label, value string) {
		if value != "" {
			rows.WriteString("<tr><td>" + label + "</td><td>" + value + "</td></tr>")
		}
	}
	add("Invoice No", str("invoice_no"))
	add("Customer", str("customer_name"))
	add("Email", str("customer_email"))
	add("Phone", str("customer_phone"))
	add("Plan", str("plan_title"))
	add("Status", str("status"))
	add("Amount", str("amount"))
	add("Total SMS", str("total_sms"))
	add("Will Expire", str("will_expire"))
	add("Date", str("created_at"))
	add("Notes", str("notes"))
	return web.HTML("<!doctype html><html lang=\"bn\"><head><meta charset=\"utf-8\">" +
		"<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>" + title + " " + str("invoice_no") + "</title>" +
		"<style>body{font-family:system-ui,sans-serif;margin:40px;color:#0f172a;overflow-wrap:anywhere}" +
		"table{border-collapse:collapse;width:100%;max-width:560px}td{border:1px solid #cbd5e1;padding:8px 12px}" +
		"td:first-child{background:#f8fafc;font-weight:600}@media(max-width:640px){body{margin:16px}h1{font-size:1.3rem}}@media print{button{display:none}}</style></head><body>" +
		"<h1>SOFTCENTS SYSTEMS</h1><h2>" + title + "</h2><table>" + rows.String() + "</table>" +
		"<p><button onclick=\"window.print()\">Print</button></p></body></html>")
}

// ---------- user-side show / print / filter (own rows only) ----------

func ownRecharge(r *web.Request) (models.Recharge, error) {
	user := models.CurrentUser(r)
	return model.Query[models.Recharge]().With("user").
		WhereEq("id", r.PathValue("recharge")).
		WhereEq("user_id", user.ID).
		First(r)
}

func ownSubscriber(r *web.Request) (models.PlanSubscribe, error) {
	user := models.CurrentUser(r)
	return model.Query[models.PlanSubscribe]().With("user").With("plan").
		WhereEq("id", r.PathValue("subscribe")).
		WhereEq("user_id", user.ID).
		First(r)
}

// RechargeShow shows one of the caller's own recharges (404 otherwise).
func RechargeShow(r *web.Request) *web.Response {
	row, err := ownRecharge(r)
	if err != nil {
		return web.Fail(err)
	}
	return invoiceShow(r, rechargeInvoice(row))
}

// RechargePrint is the printable twin of RechargeShow.
func RechargePrint(r *web.Request) *web.Response {
	row, err := ownRecharge(r)
	if err != nil {
		return web.Fail(err)
	}
	return invoicePrint(r, rechargeInvoice(row))
}

// SubscriberShow shows one of the caller's own plan subscribes.
func SubscriberShow(r *web.Request) *web.Response {
	row, err := ownSubscriber(r)
	if err != nil {
		return web.Fail(err)
	}
	return invoiceShow(r, subscriberInvoice(row))
}

// SubscriberPrint is the printable twin of SubscriberShow.
func SubscriberPrint(r *web.Request) *web.Response {
	row, err := ownSubscriber(r)
	if err != nil {
		return web.Fail(err)
	}
	return invoicePrint(r, subscriberInvoice(row))
}

// RechargesFilter lists the caller's own recharges by status/date/search.
func RechargesFilter(r *web.Request) *web.Response {
	return rechargesFilter(r, false)
}

// SubscribersFilter lists the caller's own subscribes by status/date/search.
func SubscribersFilter(r *web.Request) *web.Response {
	return subscribersFilter(r, false)
}

// ---------- admin show / print / filter ----------

func adminGuard(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	return nil
}

// AdminRechargeShow shows any recharge (admin only).
func AdminRechargeShow(r *web.Request) *web.Response {
	if resp := adminGuard(r); resp != nil {
		return resp
	}
	row, err := model.Query[models.Recharge]().With("user").
		WhereEq("id", r.PathValue("recharge")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	inv := rechargeInvoice(row)
	inv["admin"] = true
	return invoiceShow(r, inv)
}

// AdminRechargePrint is the printable twin of AdminRechargeShow.
func AdminRechargePrint(r *web.Request) *web.Response {
	if resp := adminGuard(r); resp != nil {
		return resp
	}
	row, err := model.Query[models.Recharge]().With("user").
		WhereEq("id", r.PathValue("recharge")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	return invoicePrint(r, rechargeInvoice(row))
}

// AdminSubscriberShow shows any plan subscribe (admin only).
func AdminSubscriberShow(r *web.Request) *web.Response {
	if resp := adminGuard(r); resp != nil {
		return resp
	}
	row, err := model.Query[models.PlanSubscribe]().With("user").With("plan").
		WhereEq("id", r.PathValue("subscribe")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	inv := subscriberInvoice(row)
	inv["admin"] = true
	return invoiceShow(r, inv)
}

// AdminSubscriberPrint is the printable twin of AdminSubscriberShow.
func AdminSubscriberPrint(r *web.Request) *web.Response {
	if resp := adminGuard(r); resp != nil {
		return resp
	}
	row, err := model.Query[models.PlanSubscribe]().With("user").With("plan").
		WhereEq("id", r.PathValue("subscribe")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	return invoicePrint(r, subscriberInvoice(row))
}

// AdminRechargesFilter lists all recharges by status/date/search/user.
func AdminRechargesFilter(r *web.Request) *web.Response {
	if resp := adminGuard(r); resp != nil {
		return resp
	}
	return rechargesFilter(r, true)
}

// AdminSubscribersFilter lists all subscribes by status/date/search/user.
func AdminSubscribersFilter(r *web.Request) *web.Response {
	if resp := adminGuard(r); resp != nil {
		return resp
	}
	return subscribersFilter(r, true)
}

// ---------- filter implementations ----------

func rechargesFilter(r *web.Request, admin bool) *web.Response {
	f := parseBillingFilters(r)
	from, to, ok := f.dateBounds()
	if !ok {
		return badFilterDate(r)
	}
	q := model.Query[models.Recharge]().With("user")
	if admin {
		if f.UserID > 0 {
			q = q.WhereEq("user_id", f.UserID)
		}
	} else {
		q = q.WhereEq("user_id", models.CurrentUser(r).ID)
	}
	if validBillingStatuses[f.Status] {
		q = q.WhereEq("status", f.Status)
	}
	if from != nil {
		q = q.Where("created_at", ">=", *from)
	}
	if to != nil {
		q = q.Where("created_at", "<=", *to)
	}
	if search := strings.TrimSpace(f.Search); search != "" {
		pattern := "%" + search + "%"
		var ownerIDs []int64
		if admin {
			var err error
			if ownerIDs, err = matchingOwnerIDs(r, search); err != nil {
				return web.Fail(err)
			}
		}
		q = q.WhereGroup(func(q *model.Builder[models.Recharge]) *model.Builder[models.Recharge] {
			q = q.WhereLike("invoice_no", pattern, false).
				OrWhereLike("notes", pattern, false).
				OrWhereLike("manual_data", pattern, false)
			if len(ownerIDs) > 0 {
				q = q.OrWhereGroup(func(q *model.Builder[models.Recharge]) *model.Builder[models.Recharge] {
					return q.WhereIn("user_id", ownerIDs)
				})
			}
			return q
		})
	}
	rows, err := q.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "recharges": rows})
	}
	names, err := gatewayNames(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("BillingList", inertia.Props{
		"admin": admin, "recharges": rows, "search": f.Search, "status": f.Status,
		"from": f.From, "to": f.To, "gateway_names": names,
	})
}

func subscribersFilter(r *web.Request, admin bool) *web.Response {
	f := parseBillingFilters(r)
	from, to, ok := f.dateBounds()
	if !ok {
		return badFilterDate(r)
	}
	q := model.Query[models.PlanSubscribe]().With("user").With("plan")
	if admin {
		if f.UserID > 0 {
			q = q.WhereEq("user_id", f.UserID)
		}
	} else {
		q = q.WhereEq("user_id", models.CurrentUser(r).ID)
	}
	if validBillingStatuses[f.Status] {
		q = q.WhereEq("status", f.Status)
	}
	if from != nil {
		q = q.Where("created_at", ">=", *from)
	}
	if to != nil {
		q = q.Where("created_at", "<=", *to)
	}
	if search := strings.TrimSpace(f.Search); search != "" {
		pattern := "%" + search + "%"
		var ownerIDs []int64
		if admin {
			var err error
			if ownerIDs, err = matchingOwnerIDs(r, search); err != nil {
				return web.Fail(err)
			}
		}
		// Plan title search via matching plan ids.
		plans, err := model.Query[models.Plan]().
			WhereLike("title", pattern, false).Limit(500).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		planIDs := make([]int64, 0, len(plans))
		for _, p := range plans {
			planIDs = append(planIDs, p.ID)
		}
		q = q.WhereGroup(func(q *model.Builder[models.PlanSubscribe]) *model.Builder[models.PlanSubscribe] {
			q = q.WhereLike("invoice_no", pattern, false)
			if len(ownerIDs) > 0 {
				q = q.OrWhereGroup(func(q *model.Builder[models.PlanSubscribe]) *model.Builder[models.PlanSubscribe] {
					return q.WhereIn("user_id", ownerIDs)
				})
			}
			if len(planIDs) > 0 {
				q = q.OrWhereGroup(func(q *model.Builder[models.PlanSubscribe]) *model.Builder[models.PlanSubscribe] {
					return q.WhereIn("plan_id", planIDs)
				})
			}
			return q
		})
	}
	rows, err := q.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "subscribers": rows})
	}
	names, err := gatewayNames(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("BillingList", inertia.Props{
		"admin": admin, "subscribers": rows, "search": f.Search, "status": f.Status,
		"from": f.From, "to": f.To, "gateway_names": names,
	})
}

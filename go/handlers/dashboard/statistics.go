package dashboard

// Dashboard JSON endpoints, PHP parity:
//   - Data       = getDashboardData (filter bar: counters + line chart
//     labels/data/title + doughnut sms_overview + recent table rows)
//   - Statistics = yearlyStatistics (per-month SMS counts for ?year=)
//   - Overview   = smsOverview (success/canceled counts for ?year=)
//
// Scope: "user" = self, "admin" = global (admin only), "reseller" =
// SP/SSP downline. All counts are exact DB counts (no bounded message
// loading, no dialect date functions, so SQLite/PostgreSQL agree).

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type statsFilters struct {
	Filter    string `json:"filter"` // today|yesterday|last_7_days|this_month|last_month|this_year|all_time|custom
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Year      int    `json:"year"`
	UserID    int64  `json:"user_id"`
}

// statsScope resolves which users' SMS an endpoint may see. An explicit
// user_id is honoured only inside the actor's scope (admin: anyone,
// reseller: downline), matching the previous behaviour.
func statsScope(r *web.Request, scope string, f statsFilters) (ids []int64, all bool, resp *web.Response) {
	actor := models.CurrentUser(r)
	switch scope {
	case "admin":
		if !actor.IsAdmin() {
			return nil, false, web.Abort(http.StatusForbidden)
		}
		if f.UserID > 0 {
			return []int64{f.UserID}, false, nil
		}
		return nil, true, nil
	case "reseller":
		if !actor.IsReseller() {
			return nil, false, web.Abort(http.StatusForbidden)
		}
		if actor.IsAdmin() {
			if f.UserID > 0 {
				return []int64{f.UserID}, false, nil
			}
			return nil, true, nil
		}
		ids, all, err := models.ScopedUserIDs(r, actor)
		if err != nil {
			return nil, false, web.Fail(err)
		}
		if f.UserID > 0 {
			ok, err := models.InScope(r, actor, f.UserID)
			if err != nil {
				return nil, false, web.Fail(err)
			}
			if !ok {
				return nil, false, web.Abort(http.StatusForbidden)
			}
			return []int64{f.UserID}, false, nil
		}
		return ids, all, nil
	default:
		return []int64{actor.ID}, false, nil
	}
}

// Data is PHP getDashboardData. The response carries the full dashboard
// payload (same shape as the Show prop) plus the flat PHP field names
// (total_sms, pending_sms, success_sms, canceled_sms, recharge_amount,
// chart_labels/data/title, sms_overview, ...) and the earlier Go fields
// (cost_paisa, by_status, series) for compatibility.
func Data(scope string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		f, err := r.Query[statsFilters]()
		if err != nil {
			return web.Fail(err)
		}
		actor := models.CurrentUser(r)
		// Enforce scope/role for this endpoint family.
		if _, _, resp := statsScope(r, scope, f); resp != nil {
			return resp
		}
		// A user_id filter narrows the SMS scope (admin/reseller inspect);
		// the counters otherwise describe the actor's own panel.
		data, err := dashboardData(r, actor, f)
		if err != nil {
			return web.Fail(err)
		}
		if f.UserID > 0 && f.UserID != actor.ID {
			target, err := model.Query[models.User]().WhereEq("id", f.UserID).First(r)
			if err != nil {
				return web.Fail(err)
			}
			data, err = dashboardData(r, &target, f)
			if err != nil {
				return web.Fail(err)
			}
		}

		stats, _ := data["stats"].(map[string]int64)
		now := time.Now()
		w := parseFilter(f.Filter, f.StartDate, f.EndDate, now)
		ids, all, resp := statsScope(r, scope, f)
		if resp != nil {
			return resp
		}
		base := msgQuery(ids, all)
		if roleKind(actor) == "admin" || roleKind(actor) == "customer" || f.UserID > 0 {
			base = w.applyMsg(base)
		}
		cost, err := base.Sum[int64](r, "cost_paisa")
		if err != nil {
			return web.Fail(err)
		}
		byStatus := map[string]int64{}
		for _, s := range []string{"queued", "sent", "delivered", "failed", "undelivered", "cancelled", "success", "pending", "canceled"} {
			n, err := countMsg(r, base.WhereEq("status", s))
			if err != nil {
				return web.Fail(err)
			}
			byStatus[s] = n
		}
		labels, _ := data["chart_labels"].([]string)
		chartData, _ := data["chart_data"].([]int64)
		series := make([]map[string]any, len(labels))
		for i, label := range labels {
			series[i] = map[string]any{"label": label, "total": chartData[i]}
		}

		out := map[string]any{"success": true}
		for k, v := range data {
			out[k] = v
		}
		// Flat PHP field names.
		out["recharge_amount"] = formatTaka(stats["recharge_amount_paisa"])
		out["recharge_amount_paisa"] = stats["recharge_amount_paisa"]
		out["total_sms"] = stats["total_sms"]
		out["pending_sms"] = stats["pending_sms"]
		out["success_sms"] = stats["success_sms"]
		out["canceled_sms"] = stats["canceled_sms"]
		out["today_sms"] = stats["today_sms"]
		for _, k := range []string{"customers", "plans", "subcribers", "api_gateways", "andriod_gateways", "groups", "contacts", "templates", "ssps", "total_downline"} {
			if v, ok := stats[k]; ok {
				out[k] = v
			}
		}
		if tariff, ok := data["tariff"].(map[string]int64); ok {
			out["subscription_subscribe"] = fmt.Sprintf("৳%.2f / ৳%.2f",
				float64(tariff["non_masking_paisa"])/100, float64(tariff["masking_paisa"])/100)
		}
		// Earlier Go fields.
		out["cost_paisa"] = cost
		out["recharged_paisa"] = stats["recharge_amount_paisa"]
		out["by_status"] = byStatus
		out["series"] = series
		return web.JSON(out)
	}
}

// formatTaka is PHP currency_format: ৳ with thousands separators, 2dp.
func formatTaka(paisa int64) string {
	neg := paisa < 0
	if neg {
		paisa = -paisa
	}
	whole := strconv.FormatInt(paisa/100, 10)
	grouped := ""
	for len(whole) > 3 {
		grouped = "," + whole[len(whole)-3:] + grouped
		whole = whole[:len(whole)-3]
	}
	s := fmt.Sprintf("৳%s%s.%02d", whole, grouped, paisa%100)
	if neg {
		s = "-" + s
	}
	return s
}

// Statistics is PHP yearlyStatistics: per-month SMS counts for ?year=
// (exact range counts; months with no SMS are present with 0 so the
// chart always has Jan-Dec, like the PHP JS expects).
func Statistics(scope string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		f, err := r.Query[statsFilters]()
		if err != nil {
			return web.Fail(err)
		}
		ids, all, resp := statsScope(r, scope, f)
		if resp != nil {
			return resp
		}
		year := f.Year
		if year == 0 {
			year = time.Now().Year()
		}
		months := make([]map[string]any, 12)
		var total int64
		for m := 1; m <= 12; m++ {
			from := time.Date(year, time.Month(m), 1, 0, 0, 0, 0, time.Local)
			to := from.AddDate(0, 1, 0)
			q := msgQuery(ids, all).Where("created_at", ">=", from).Where("created_at", "<", to)
			n, err := countMsg(r, q)
			if err != nil {
				return web.Fail(err)
			}
			cost, err := q.Sum[int64](r, "cost_paisa")
			if err != nil {
				return web.Fail(err)
			}
			total += n
			months[m-1] = map[string]any{
				"month":       time.Month(m).String(),
				"month_no":    m,
				"total_items": n,
				"cost_paisa":  cost,
			}
		}
		return web.JSON(map[string]any{
			"success": true, "year": year, "sms": months, "total_sms": total,
		})
	}
}

// Overview is PHP smsOverview: success/canceled counts for ?year=
// (Go status groups), plus pending/total for the doughnut.
func Overview(scope string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		f, err := r.Query[statsFilters]()
		if err != nil {
			return web.Fail(err)
		}
		ids, all, resp := statsScope(r, scope, f)
		if resp != nil {
			return resp
		}
		year := f.Year
		if year == 0 {
			year = time.Now().Year()
		}
		from := time.Date(year, 1, 1, 0, 0, 0, 0, time.Local)
		to := from.AddDate(1, 0, 0)
		base := msgQuery(ids, all).Where("created_at", ">=", from).Where("created_at", "<", to)
		total, pending, success, failed, err := statusCounts(r, base)
		if err != nil {
			return web.Fail(err)
		}
		byStatus := map[string]int64{}
		for _, s := range []string{"queued", "sent", "delivered", "failed", "undelivered", "cancelled", "success", "pending", "canceled"} {
			n, err := countMsg(r, base.WhereEq("status", s))
			if err != nil {
				return web.Fail(err)
			}
			byStatus[s] = n
		}
		return web.JSON(map[string]any{
			"success":       true,
			"year":          strconv.Itoa(year),
			"total_sms":     total,
			"success_sms":   success,
			"canceled_sms":  failed,
			"cancelled_sms": failed,
			"pending_sms":   pending,
			"by_status":     byStatus,
		})
	}
}

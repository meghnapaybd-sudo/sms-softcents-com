package dashboard

// Shared dashboard computation mirroring the legacy PHP panels exactly:
//
//   - User  (users/dashboard/index.blade.php + User\DashboardController):
//     filter bar (Today/Yesterday/7 Days/This Month/All Time + custom),
//     10 counter cards, line "Sms history statistics", doughnut
//     "SMS Report", Recent Messages table, notice modal.
//   - Admin (admin/dashboard/index.blade.php + Admin\DashboardController):
//     same filter bar, 10 counter cards, SMS Gateways Live Balances,
//     same two charts, New Registered Customers table.
//   - SP    (sp/dashboard.blade.php + SP\DashboardController): no filter
//     bar; 10 all-time counter cards (incl. Today Sms), Quick Management
//     Actions, same two charts, Recent Downline SMS Activity table.
//   - SSP   (ssp/dashboard.blade.php + SSP\DashboardController): same as
//     SP minus Sub Resellers / Total Downline (8 cards, grid-4).
//
// Every number is a real DB count/sum. SMS status groups map the Go
// statuses onto the PHP success/pending/canceled buckets:
// success = delivered+sent+success (legacy), pending = queued+pending
// (legacy), failed = failed+undelivered+cancelled+canceled (legacy).

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

var (
	successStatuses = []string{"delivered", "sent", "success"}
	pendingStatuses = []string{"queued", "pending"}
	failedStatuses  = []string{"failed", "undelivered", "cancelled", "canceled"}
)

// roleKind is the PHP panel a user belongs to.
func roleKind(u *models.User) string {
	switch {
	case u == nil:
		return "customer"
	case u.IsAdmin():
		return "admin"
	case u.Role == models.RoleSP:
		return "sp"
	case u.Role == models.RoleSSP:
		return "ssp"
	default:
		return "customer"
	}
}

// scopeIDs returns the user ids whose SMS counts for this actor, exactly
// like the PHP controllers: admin = everyone (all), SP = self + direct
// children (SSPs + customers) + SSPs' customers, SSP = self + direct
// customers, customer = self only.
func scopeIDs(r *web.Request, actor *models.User) (ids []int64, all bool, err error) {
	return models.ScopedUserIDs(r, actor)
}

func msgQuery(ids []int64, all bool) *model.Builder[models.Message] {
	q := model.Query[models.Message]()
	if !all {
		q = q.WhereIn("user_id", ids)
	}
	return q
}

// window is a half-open [from, to) filter window; from zero = all time.
type filterWindow struct {
	Filter string
	Label  string
	From   time.Time
	To     time.Time // exclusive
	Mode   string    // hourly | daily | monthly
}

// parseFilter mirrors PHP getDashboardData's filter handling (labels and
// chart modes included). Unknown filters fall back to today, like PHP.
func parseFilter(filter, startDate, endDate string, now time.Time) filterWindow {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch filter {
	case "yesterday":
		y := day.AddDate(0, 0, -1)
		return filterWindow{filter, "Yesterday (" + y.Format("02 Jan 2006") + ")", y, day, "hourly"}
	case "last_7_days":
		return filterWindow{filter, "Last 7 Days", day.AddDate(0, 0, -6), day.AddDate(0, 0, 1), "daily"}
	case "this_month":
		from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		return filterWindow{filter, "This Month (" + now.Format("January 2006") + ")", from, from.AddDate(0, 1, 0), "daily"}
	case "last_month":
		from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, -1, 0)
		return filterWindow{filter, "Last Month (" + from.Format("January 2006") + ")", from, from.AddDate(0, 1, 0), "daily"}
	case "this_year":
		from := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
		return filterWindow{filter, "This Year (" + now.Format("2006") + ")", from, from.AddDate(1, 0, 0), "monthly"}
	case "all_time":
		return filterWindow{filter, "All Time", time.Time{}, day.AddDate(0, 0, 1), "monthly"}
	case "custom":
		if start, err := time.ParseInLocation("2006-01-02", startDate, now.Location()); err == nil {
			end := start
			if e, err := time.ParseInLocation("2006-01-02", endDate, now.Location()); err == nil && !e.Before(start) {
				end = e
			}
			label := start.Format("02 Jan 2006")
			if !end.Equal(start) {
				label += " - " + end.Format("02 Jan 2006")
			}
			days := int(end.Sub(start).Hours() / 24)
			mode := "monthly"
			switch {
			case days <= 1:
				mode = "hourly"
			case days <= 31:
				mode = "daily"
			}
			return filterWindow{filter, label, start, end.AddDate(0, 0, 1), mode}
		}
	}
	return filterWindow{"today", "Today (" + now.Format("02 Jan 2006") + ")", day, day.AddDate(0, 0, 1), "hourly"}
}

func (w filterWindow) applyMsg(q *model.Builder[models.Message]) *model.Builder[models.Message] {
	if !w.From.IsZero() {
		q = q.Where("created_at", ">=", w.From)
	}
	return q.Where("created_at", "<", w.To)
}

type chartBucket struct {
	Label  string
	Ranges [][2]time.Time // half-open ranges summed into this bucket
}

// chartBuckets builds the PHP line-chart buckets: hourly 00:00-23:00 for
// a single day, one bucket per day for 7-days/month/custom<=31d, and
// Jan-Dec for yearly/all-time. Like PHP's GROUP BY month-name, the
// monthly buckets sum the same month across every year in the window.
func chartBuckets(w filterWindow, now time.Time) []chartBucket {
	switch w.Mode {
	case "hourly":
		// PHP hourly is one day; a 2-day custom range still groups by hour
		// of day, so each hour bucket sums both days.
		days := 1
		if !w.From.IsZero() {
			days = int(w.To.Sub(w.From).Hours() / 24)
			if days < 1 {
				days = 1
			}
			if days > 2 {
				days = 2
			}
		}
		out := make([]chartBucket, 24)
		for h := 0; h < 24; h++ {
			b := chartBucket{Label: fmt.Sprintf("%02d:00", h)}
			for d := 0; d < days; d++ {
				from := w.From.AddDate(0, 0, d).Add(time.Duration(h) * time.Hour)
				b.Ranges = append(b.Ranges, [2]time.Time{from, from.Add(time.Hour)})
			}
			out[h] = b
		}
		return out
	case "daily":
		var out []chartBucket
		for d := w.From; d.Before(w.To); d = d.AddDate(0, 0, 1) {
			out = append(out, chartBucket{
				Label:  d.Format("02 Jan"),
				Ranges: [][2]time.Time{{d, d.AddDate(0, 0, 1)}},
			})
		}
		return out
	default: // monthly, Jan-Dec
		fromYear := w.From.Year()
		if w.From.IsZero() {
			fromYear = 2022 // PHP year dropdowns start at 2022
		}
		toYear := w.To.Add(-time.Second).Year()
		if toYear-fromYear > 30 {
			fromYear = toYear - 30
		}
		short := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
		out := make([]chartBucket, 12)
		for m := 1; m <= 12; m++ {
			b := chartBucket{Label: short[m-1]}
			for y := fromYear; y <= toYear; y++ {
				from := time.Date(y, time.Month(m), 1, 0, 0, 0, 0, now.Location())
				to := from.AddDate(0, 1, 0)
				if !w.From.IsZero() && to.Before(w.From) {
					continue
				}
				if from.After(w.To) || from.Equal(w.To) {
					continue
				}
				if !w.From.IsZero() && from.Before(w.From) {
					from = w.From
				}
				if to.After(w.To) {
					to = w.To
				}
				b.Ranges = append(b.Ranges, [2]time.Time{from, to})
			}
			out[m-1] = b
		}
		return out
	}
}

// chartTitle mirrors the PHP chart_title strings.
func chartTitle(w filterWindow, total int64) string {
	switch {
	case w.Mode == "hourly":
		return fmt.Sprintf("Hourly SMS Statistics: %d", total)
	case w.Filter == "last_7_days":
		return fmt.Sprintf("7 Days SMS Statistics: %d", total)
	case w.Filter == "this_month":
		return fmt.Sprintf("This Month SMS Statistics: %d", total)
	case w.Filter == "last_month":
		return fmt.Sprintf("Last Month SMS Statistics: %d", total)
	case w.Filter == "all_time":
		return fmt.Sprintf("All Time SMS Statistics: %d", total)
	case w.Mode == "daily":
		return fmt.Sprintf("Period SMS Statistics: %d", total)
	default:
		return fmt.Sprintf("Yearly SMS Statistics: %d", total)
	}
}

// countWhere is a small exact-count helper.
func countMsg(r *web.Request, q *model.Builder[models.Message]) (int64, error) {
	n, err := q.Count(r)
	return int64(n), err
}

// statusCounts returns total/pending/success/failed for a message query
// (PHP total_sms/pending_sms/success_sms/canceled_sms).
func statusCounts(r *web.Request, base *model.Builder[models.Message]) (total, pending, success, failed int64, err error) {
	if total, err = countMsg(r, base); err != nil {
		return
	}
	if pending, err = countMsg(r, base.WhereIn("status", pendingStatuses)); err != nil {
		return
	}
	if success, err = countMsg(r, base.WhereIn("status", successStatuses)); err != nil {
		return
	}
	failed, err = countMsg(r, base.WhereIn("status", failedStatuses))
	return
}

// chartSeries counts every bucket exactly (one COUNT per range; at most
// 31 daily / 24 hourly / 12x-years monthly) instead of loading messages.
func chartSeries(r *web.Request, ids []int64, all bool, w filterWindow, now time.Time) (labels []string, data []int64, err error) {
	buckets := chartBuckets(w, now)
	labels = make([]string, len(buckets))
	data = make([]int64, len(buckets))
	for i, b := range buckets {
		labels[i] = b.Label
		for _, rg := range b.Ranges {
			n, err := countMsg(r, msgQuery(ids, all).
				Where("created_at", ">=", rg[0]).Where("created_at", "<", rg[1]))
			if err != nil {
				return nil, nil, err
			}
			data[i] += n
		}
	}
	return labels, data, nil
}

// statusLabel maps a stored status onto the PHP badge wording.
func statusLabel(status string) string {
	switch strings.ToLower(status) {
	case "delivered", "sent", "success":
		return "Success"
	case "queued", "pending":
		return "Pending"
	default:
		return "Failed"
	}
}

// recentMessages builds the PHP recent-activity rows (user: own, latest
// 15 in window with fallback to latest 10 overall; SP/SSP: downline
// latest 10 all-time). Sender/source come from the campaign, the owner
// name/username from users.
func recentMessages(r *web.Request, ids []int64, all bool, w *filterWindow, limit int) ([]map[string]any, error) {
	q := msgQuery(ids, all)
	if w != nil {
		q = w.applyMsg(q)
	}
	rows, err := q.Latest().Latest("id").Limit(limit).Get(r)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 && w != nil {
		// PHP fallback: never show an empty table when older SMS exist.
		rows, err = msgQuery(ids, all).Latest().Latest("id").Limit(10).Get(r)
		if err != nil {
			return nil, err
		}
	}
	campaignIDs := make([]int64, 0, len(rows))
	userIDs := make([]int64, 0, len(rows))
	seenC, seenU := map[int64]bool{}, map[int64]bool{}
	for _, m := range rows {
		if !seenC[m.CampaignID] {
			seenC[m.CampaignID] = true
			campaignIDs = append(campaignIDs, m.CampaignID)
		}
		if !seenU[m.UserID] {
			seenU[m.UserID] = true
			userIDs = append(userIDs, m.UserID)
		}
	}
	campaigns := map[int64]models.Campaign{}
	if len(campaignIDs) > 0 {
		list, err := model.Query[models.Campaign]().WhereIn("id", campaignIDs).Get(r)
		if err != nil {
			return nil, err
		}
		for _, c := range list {
			campaigns[c.ID] = c
		}
	}
	users := map[int64]models.User{}
	if len(userIDs) > 0 {
		list, err := model.Query[models.User]().WhereIn("id", userIDs).Get(r)
		if err != nil {
			return nil, err
		}
		for _, u := range list {
			users[u.ID] = u
		}
	}
	out := make([]map[string]any, 0, len(rows))
	for _, m := range rows {
		sender, source := "System", "web"
		if c, ok := campaigns[m.CampaignID]; ok {
			if c.SenderLabel != "" {
				sender = c.SenderLabel
			}
			if c.Source != "" {
				source = c.Source
			}
		}
		username := ""
		if u, ok := users[m.UserID]; ok && u.Username != nil {
			username = *u.Username
		}
		out = append(out, map[string]any{
			"id":           m.ID,
			"sender":       sender,
			"number":       m.Recipient,
			"source":       source,
			"contents":     m.Body,
			"charge_paisa": m.CostPaisa,
			"status":       m.Status,
			"status_label": statusLabel(m.Status),
			"user_name":    users[m.UserID].Name,
			"username":     username,
			"created_at":   m.CreatedAt.Format(time.RFC3339),
		})
	}
	return out, nil
}

// recentCustomers is the admin "New Registered Customers" table: latest
// 10 customers registered in the window, fallback latest 10 overall.
func recentCustomers(r *web.Request, w filterWindow) ([]map[string]any, error) {
	q := model.Query[models.User]().WhereEq("role", models.RoleCustomer)
	if !w.From.IsZero() {
		q = q.Where("created_at", ">=", w.From)
	}
	q = q.Where("created_at", "<", w.To)
	rows, err := q.Latest().Latest("id").Limit(10).Get(r)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		rows, err = model.Query[models.User]().WhereEq("role", models.RoleCustomer).
			Latest().Latest("id").Limit(10).Get(r)
		if err != nil {
			return nil, err
		}
	}
	planIDs := []int64{}
	seen := map[int64]bool{}
	for _, u := range rows {
		if u.PlanID != nil && !seen[*u.PlanID] {
			seen[*u.PlanID] = true
			planIDs = append(planIDs, *u.PlanID)
		}
	}
	plans := map[int64]models.Plan{}
	if len(planIDs) > 0 {
		list, err := model.Query[models.Plan]().WhereIn("id", planIDs).Get(r)
		if err != nil {
			return nil, err
		}
		for _, p := range list {
			plans[p.ID] = p
		}
	}
	out := make([]map[string]any, 0, len(rows))
	for _, u := range rows {
		planTitle, planDuration := "N/A", "N/A"
		if u.PlanID != nil {
			if p, ok := plans[*u.PlanID]; ok {
				planTitle, planDuration = p.Title, p.Duration
			}
		}
		username, image := "", ""
		if u.Username != nil {
			username = *u.Username
		}
		if u.Image != nil {
			image = *u.Image
		}
		var willExpire any
		if u.WillExpire != nil {
			willExpire = u.WillExpire.Format(time.RFC3339)
		}
		out = append(out, map[string]any{
			"id": u.ID, "name": u.Name, "username": username, "email": u.Email,
			"image": image, "plan_title": planTitle, "plan_duration": planDuration,
			"will_expire": willExpire, "created_at": u.CreatedAt.Format(time.RFC3339),
		})
	}
	return out, nil
}

// dashboardData computes the full PHP dashboard payload for the actor.
// For admin/customer the filter window applies to SMS/recharge/table
// (master totals stay unfiltered, like PHP); SP/SSP have no filter bar
// in PHP, so their counters are all-time plus a separate Today Sms.
func dashboardData(r *web.Request, actor *models.User, f statsFilters) (map[string]any, error) {
	now := time.Now()
	kind := roleKind(actor)
	ids, all, err := scopeIDs(r, actor)
	if err != nil {
		return nil, err
	}
	w := parseFilter(f.Filter, f.StartDate, f.EndDate, now)
	filtered := kind == "admin" || kind == "customer"

	stats := map[string]int64{}
	var total, pending, success, failed int64
	if filtered {
		total, pending, success, failed, err = statusCounts(r, w.applyMsg(msgQuery(ids, all)))
	} else {
		total, pending, success, failed, err = statusCounts(r, msgQuery(ids, all))
	}
	if err != nil {
		return nil, err
	}
	stats["total_sms"], stats["pending_sms"] = total, pending
	stats["success_sms"], stats["canceled_sms"] = success, failed

	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todaySms, err := countMsg(r, msgQuery(ids, all).
		Where("created_at", ">=", day).Where("created_at", "<", day.AddDate(0, 0, 1)))
	if err != nil {
		return nil, err
	}
	stats["today_sms"] = todaySms

	// Recharge Amount: admin/customer = approved recharges in the window
	// (own for customer, platform for admin); SP/SSP = all-time approved
	// recharges they issued (PHP reseller_id).
	rq := model.Query[models.Recharge]().WhereEq("status", "approved")
	switch kind {
	case "admin":
		if !w.From.IsZero() {
			rq = rq.Where("created_at", ">=", w.From)
		}
		rq = rq.Where("created_at", "<", w.To)
	case "customer":
		rq = rq.WhereEq("user_id", actor.ID)
		if !w.From.IsZero() {
			rq = rq.Where("created_at", ">=", w.From)
		}
		rq = rq.Where("created_at", "<", w.To)
	default: // sp, ssp
		rq = rq.WhereEq("reseller_id", actor.ID)
	}
	rechargePaisa, err := rq.Sum[int64](r, "amount_paisa")
	if err != nil {
		return nil, err
	}
	stats["recharge_amount_paisa"] = rechargePaisa

	switch kind {
	case "customer":
		for key, q := range map[string]func() (int, error){
			"groups": func() (int, error) {
				return model.Query[models.ContactGroup]().WhereEq("user_id", actor.ID).Count(r)
			},
			"contacts": func() (int, error) {
				return model.Query[models.Contact]().WhereEq("user_id", actor.ID).Count(r)
			},
			"templates": func() (int, error) {
				return model.Query[models.Template]().WhereEq("user_id", actor.ID).Count(r)
			},
		} {
			n, err := q()
			if err != nil {
				return nil, err
			}
			stats[key] = int64(n)
		}
	case "admin":
		counts := map[string]func() (int, error){
			"customers": func() (int, error) {
				return model.Query[models.User]().WhereEq("role", models.RoleCustomer).Count(r)
			},
			"plans": func() (int, error) { return model.Query[models.Plan]().Count(r) },
			"subcribers": func() (int, error) {
				return model.Query[models.PlanSubscribe]().WhereEq("status", "approved").Count(r)
			},
			// PHP shows Smsgateway::count() on both gateway cards.
			"api_gateways":     func() (int, error) { return model.Query[models.SmsGateway]().Count(r) },
			"andriod_gateways": func() (int, error) { return model.Query[models.SmsGateway]().Count(r) },
		}
		for key, q := range counts {
			n, err := q()
			if err != nil {
				return nil, err
			}
			stats[key] = int64(n)
		}
	case "sp", "ssp":
		customers, err := model.Query[models.User]().
			WhereEq("parent_id", actor.ID).WhereEq("role", models.RoleCustomer).Count(r)
		if err != nil {
			return nil, err
		}
		stats["customers"] = int64(customers)
		if kind == "sp" {
			ssps, err := model.Query[models.User]().
				WhereEq("parent_id", actor.ID).WhereEq("role", models.RoleSSP).Count(r)
			if err != nil {
				return nil, err
			}
			stats["ssps"] = int64(ssps)
			stats["total_downline"] = int64(len(ids) - 1) // scope minus self
		}
	}

	// Charts: filtered roles follow the filter window; SP/SSP default to
	// the current year (their PHP page loads yearly-statistics/overview).
	chartWindow := w
	if !filtered {
		chartWindow = parseFilter("this_year", "", "", now)
	}
	labels, data, err := chartSeries(r, ids, all, chartWindow, now)
	if err != nil {
		return nil, err
	}
	var chartTotal int64
	for _, n := range data {
		chartTotal += n
	}

	out := map[string]any{
		"role":          kind,
		"filter":        w.Filter,
		"filter_label":  w.Label,
		"balance_paisa": actor.BalancePaisa,
		"tariff": map[string]int64{
			"non_masking_paisa": tariffOr(actor.NonMaskingRatePaisa, 39),
			"masking_paisa":     tariffOr(actor.MaskingRatePaisa, 75),
		},
		"stats":        stats,
		"chart_labels": labels,
		"chart_data":   data,
		"chart_title":  chartTitle(chartWindow, chartTotal),
		"chart_mode":   chartWindow.Mode,
		"sms_overview": map[string]int64{
			"delivered": success, "failed": failed, "pending": pending, "total": total,
		},
		"today":       now.Format("2006-01-02"),
		"today_label": now.Format("02 Jan 2006"),
		"year":        now.Year(),
	}

	switch kind {
	case "admin":
		customers, err := recentCustomers(r, w)
		if err != nil {
			return nil, err
		}
		out["recent_customers"] = customers
		gateways, err := activeGateways(r)
		if err != nil {
			return nil, err
		}
		out["gateways"] = gateways
	case "customer":
		messages, err := recentMessages(r, ids, all, &w, 15)
		if err != nil {
			return nil, err
		}
		out["recent_messages"] = messages
		notice, err := models.GetOptionMap(r, models.OptionNotice)
		if err != nil {
			return nil, err
		}
		out["notice"] = notice
	default: // sp, ssp
		messages, err := recentMessages(r, ids, all, nil, 10)
		if err != nil {
			return nil, err
		}
		out["recent_messages"] = messages
	}
	return out, nil
}

// tariffOr mirrors the PHP defaults (non-masking ৳0.39 / masking ৳0.75)
// when the account has no rate set yet.
func tariffOr(paisa, def int64) int64 {
	if paisa <= 0 {
		return def
	}
	return paisa
}

// activeGateways is the admin "SMS Gateways Live Balances" strip: active
// gateways with their last polled balance from the DB (the Refresh
// button re-polls via the existing all-balances endpoint; no provider
// call is made on page load).
func activeGateways(r *web.Request) ([]map[string]any, error) {
	rows, err := model.Query[models.SmsGateway]().WhereEq("status", true).
		OrderBy("priority").OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, g := range rows {
		var balance any
		if g.LastBalancePaisa != nil {
			balance = *g.LastBalancePaisa
		}
		status := ""
		if g.LastBalanceStatus != nil {
			status = *g.LastBalanceStatus
		}
		out = append(out, map[string]any{
			"id": g.ID, "name": g.Name,
			"last_balance_paisa": balance, "last_balance_status": status,
		})
	}
	return out, nil
}

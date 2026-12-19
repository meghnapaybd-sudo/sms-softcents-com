package reports

// Named reports (PHP User/Admin ReportController + Expense/Analytics
// parity, consolidated): expenses, analytics, quick, group, campaign,
// subscription, recharge, transactions. One handler factory serves the
// customer panel (scope "user": self only), the admin panel (scope
// "admin": global, optional ?user_id= filter) and reseller panels
// (scope "reseller": downline). Every report supports ?search=,
// ?from=/?to= (YYYY-MM-DD) and a CSV export twin (Export).
//
// Go mapping notes: PHP sms.group_id/campaign_id distinctions collapse
// onto campaigns.source (web/api = quick, group = group,
// file/dynamic = campaign). Money is paisa throughout.

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Kinds lists the supported named reports.
var Kinds = []string{
	"expenses", "analytics", "quick", "group",
	"campaign", "subscription", "recharge", "transactions",
}

type reportFilters struct {
	Search string `json:"search"`
	From   string `json:"from"`
	To     string `json:"to"`
	UserID int64  `json:"user_id"`
	Status string `json:"status"`
	Source string `json:"source"`
	// Operator is the PHP expense-report operator filter
	// (gp|bl|robi|teletalk, matched on the recipient prefix).
	Operator string `json:"operator"`
	// Sender filters on the campaign sender label (PHP Sender ID).
	Sender string `json:"sender"`
}

// operatorPrefixes maps BD operators to normalized 8801x prefixes.
var operatorPrefixes = map[string][]string{
	"gp":       {"88017", "88013"},
	"bl":       {"88019", "88014"},
	"robi":     {"88018", "88016"},
	"teletalk": {"88015"},
}

func operatorOf(recipient string) string {
	for op, prefixes := range operatorPrefixes {
		for _, p := range prefixes {
			if strings.HasPrefix(recipient, p) {
				return op
			}
		}
	}
	return "other"
}

type reportData struct {
	Kind    string
	Rows    []map[string]any
	Summary map[string]any
	Headers []string
	Records [][]string
}

// Named renders one named report (Inertia "ReportNamed", or JSON).
func Named(kind, scope string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		data, resp := build(r, kind, scope, 20)
		if resp != nil {
			return resp
		}
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{
				"success": true, "report": data.Kind,
				"rows": data.Rows, "summary": data.Summary,
			})
		}
		f, _ := r.Query[reportFilters]()
		return inertia.Render("ReportNamed", inertia.Props{
			"report": data.Kind, "rows": data.Rows, "summary": data.Summary,
			"filters": map[string]any{
				"search": f.Search, "from": f.From, "to": f.To,
				"status": f.Status, "source": f.Source,
				"operator": f.Operator, "sender": f.Sender,
			},
			"balance_paisa": models.CurrentUser(r).BalancePaisa,
		})
	}
}

// Export downloads one named report as CSV (PHP */export twins; the
// named reports without a PHP export get one too, same filters).
func Export(kind, scope string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		data, resp := build(r, kind, scope, 5000)
		if resp != nil {
			return resp
		}
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write(data.Headers)
		_ = w.WriteAll(data.Records)
		w.Flush()
		return web.Attachment("report-"+kind+".csv", bytes.NewReader(buf.Bytes()))
	}
}

// scopeIDs resolves the report's user set for the panel scope.
func scopeIDs(r *web.Request, scope string, f reportFilters) (ids []int64, all bool, resp *web.Response) {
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
	default: // "user": strictly self, filter_user_id ignored
		return []int64{actor.ID}, false, nil
	}
}

func dateRange(f reportFilters) (from, to *time.Time) {
	if t, err := time.Parse("2006-01-02", f.From); err == nil {
		from = &t
	}
	if t, err := time.Parse("2006-01-02", f.To); err == nil {
		end := t.Add(24*time.Hour - time.Second)
		to = &end
	}
	return from, to
}

func build(r *web.Request, kind, scope string, limit int) (*reportData, *web.Response) {
	f, err := r.Query[reportFilters]()
	if err != nil {
		return nil, web.Fail(err)
	}
	ids, all, resp := scopeIDs(r, scope, f)
	if resp != nil {
		return nil, resp
	}
	from, to := dateRange(f)
	search := strings.TrimSpace(f.Search)

	switch kind {
	case "quick", "group", "campaign", "expenses", "analytics", "advanced":
		return messageReport(r, kind, ids, all, f, from, to, search, limit)
	case "subscription":
		return subscriptionReport(r, ids, all, f, from, to, search, limit)
	case "recharge":
		return rechargeReport(r, ids, all, f, from, to, search, limit)
	case "transactions":
		return transactionReport(r, ids, all, f, from, to, search, limit, false)
	default:
		return nil, web.Abort(http.StatusNotFound)
	}
}

// campaignIDsForSource resolves campaign ids whose source matches the
// report kind (quick/group/campaign), within scope.
func campaignIDsForSource(r *web.Request, kind string, ids []int64, all bool, source string) ([]int64, error) {
	var sources []string
	switch kind {
	case "quick":
		// Legacy-imported PHP sms history (group_id/campaign_id null in
		// PHP = quick report) sits under legacy_import campaigns.
		sources = []string{"web", "api", "legacy_import"}
	case "group":
		sources = []string{"group", "legacy_import"}
	case "campaign":
		sources = []string{"file", "dynamic", "campaign"}
	default:
		return nil, nil
	}
	if source != "" {
		sources = []string{strings.ToLower(source)}
		if kind == "quick" || kind == "group" {
			// Legacy rows carry the channel on messages.source; keep
			// their campaigns in scope and filter per-message below.
			sources = append(sources, "legacy_import")
		}
	}
	q := model.Query[models.Campaign]().WhereIn("source", sources)
	if !all {
		q = q.WhereIn("user_id", ids)
	}
	campaigns, err := q.Limit(10000).Get(r)
	if err != nil {
		return nil, err
	}
	out := make([]int64, 0, len(campaigns))
	for _, c := range campaigns {
		out = append(out, c.ID)
	}
	return out, nil
}

func messageReport(r *web.Request, kind string, ids []int64, all bool, f reportFilters, from, to *time.Time, search string, limit int) (*reportData, *web.Response) {
	q := model.Query[models.Message]().With("campaign")
	if !all {
		q = q.WhereIn("user_id", ids)
	}
	if kind == "quick" || kind == "group" || kind == "campaign" {
		campaignIDs, err := campaignIDsForSource(r, kind, ids, all, f.Source)
		if err != nil {
			return nil, web.Fail(err)
		}
		if len(campaignIDs) == 0 {
			return &reportData{Kind: kind, Rows: []map[string]any{},
				Summary: map[string]any{"total": 0, "cost_paisa": 0},
				Headers: messageHeaders}, nil
		}
		q = q.WhereIn("campaign_id", campaignIDs)
		if f.Source != "" {
			q = q.WhereEq("source", strings.ToLower(f.Source))
		}
	}
	if kind == "group" {
		// PHP group report = sms.group_id not null; legacy rows keep it
		// in legacy_group_id under legacy_import campaigns.
		q = q.WhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
			return q.WhereNotNull("legacy_group_id").
				OrWhereEq("source", "group")
		})
	}
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	}
	if prefixes := operatorPrefixes[strings.ToLower(f.Operator)]; len(prefixes) > 0 {
		q = q.WhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
			for i, p := range prefixes {
				if i == 0 {
					q = q.WhereLike("recipient", p+"%", false)
				} else {
					q = q.OrWhereLike("recipient", p+"%", false)
				}
			}
			return q
		})
	}
	if from != nil {
		q = q.Where("created_at", ">=", *from)
	}
	if to != nil {
		q = q.Where("created_at", "<=", *to)
	}
	if search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Message]) *model.Builder[models.Message] {
			return q.WhereLike("recipient", pattern, false).
				OrWhereLike("body", pattern, false).
				OrWhereLike("status", pattern, false)
		})
	}

	total, err := q.Count(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	cost, err := q.Sum[int64](r, "cost_paisa")
	if err != nil {
		return nil, web.Fail(err)
	}
	segments, err := q.Sum[int64](r, "segments")
	if err != nil {
		return nil, web.Fail(err)
	}
	byStatus := map[string]int64{}
	for _, s := range []string{"queued", "sent", "delivered", "failed", "undelivered", "cancelled"} {
		n, err := q.WhereEq("status", s).Count(r)
		if err != nil {
			return nil, web.Fail(err)
		}
		byStatus[s] = int64(n)
	}

	messages, err := q.Latest().Latest("id").Limit(limit).Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	// Sender-label filter applies on the loaded campaign relation
	// (PHP Sender ID filter); counts above stay unfiltered by it.
	if sender := strings.TrimSpace(f.Sender); sender != "" {
		legacyIDs := map[int64]bool{}
		if rows, err := model.Query[models.SenderID]().
			WhereLike("name", "%"+sender+"%", false).Limit(1000).Get(r); err == nil {
			for _, s := range rows {
				legacyIDs[s.ID] = true
			}
		}
		filtered := messages[:0]
		for _, m := range messages {
			labelMatch := m.Campaign != nil && strings.EqualFold(m.Campaign.SenderLabel, sender)
			legacyMatch := m.LegacySenderID != nil && legacyIDs[*m.LegacySenderID]
			if labelMatch || legacyMatch {
				filtered = append(filtered, m)
			}
		}
		messages = filtered
	}
	data := &reportData{
		Kind:    kind,
		Headers: messageHeaders,
		Summary: map[string]any{
			"total": total, "cost_paisa": cost, "segments": segments,
			"by_status": byStatus,
		},
	}
	if kind == "analytics" || kind == "expenses" || kind == "advanced" {
		data.Summary["delivery_rate"] = deliveryRate(byStatus)
		data.Summary["daily"] = dailyTrend(messages)
		// Operator breakdown for the expense/analytics tables.
		byOperator := map[string]map[string]int64{}
		for _, m := range messages {
			op := operatorOf(m.Recipient)
			if byOperator[op] == nil {
				byOperator[op] = map[string]int64{}
			}
			byOperator[op]["total"]++
			byOperator[op]["cost_paisa"] += m.CostPaisa
			if m.Status == "delivered" {
				byOperator[op]["delivered"]++
			}
			if m.Status == "failed" || m.Status == "undelivered" {
				byOperator[op]["failed"]++
			}
		}
		data.Summary["by_operator"] = byOperator
	}
	// Resolve display names: legacy rows show their real sender ID
	// (not the import campaign label) and the account name, like PHP.
	senderNames := map[int64]string{}
	userNames := map[int64]string{}
	{
		var sids, uids []int64
		for _, m := range messages {
			if m.LegacySenderID != nil {
				sids = append(sids, *m.LegacySenderID)
			}
			uids = append(uids, m.UserID)
		}
		if len(sids) > 0 {
			if rows, err := model.Query[models.SenderID]().WhereIn("id", sids).Get(r); err == nil {
				for _, s := range rows {
					senderNames[s.ID] = s.Name
				}
			}
		}
		if len(uids) > 0 {
			if rows, err := model.Query[models.User]().WhereIn("id", uids).Get(r); err == nil {
				for _, u := range rows {
					name := u.Name
					if u.Username != nil && *u.Username != "" {
						name += " (@" + *u.Username + ")"
					}
					userNames[u.ID] = name
				}
			}
		}
	}
	for _, m := range messages {
		sender := ""
		if m.Campaign != nil {
			sender = m.Campaign.SenderLabel
		}
		if m.LegacySenderID != nil {
			if name, ok := senderNames[*m.LegacySenderID]; ok && name != "" {
				sender = name
			}
		}
		source := ""
		if m.Campaign != nil {
			source = m.Campaign.Source
		}
		if m.Source != nil && *m.Source != "" {
			source = *m.Source
		}
		operator := operatorOf(m.Recipient)
		if m.Operator != nil && *m.Operator != "" {
			operator = *m.Operator
		}
		ip := ""
		if m.IPAddress != nil {
			ip = *m.IPAddress
		}
		data.Rows = append(data.Rows, map[string]any{
			"id": m.ID, "user_id": m.UserID, "user": userNames[m.UserID],
			"campaign_id": m.CampaignID,
			"sender": sender, "recipient": m.Recipient, "body": m.Body,
			"source": source, "operator": operator, "ip_address": ip,
			"encoding": m.Encoding, "segments": m.Segments,
			"cost_paisa": m.CostPaisa, "status": m.Status,
			"created_at": m.CreatedAt.Format("2006-01-02 15:04:05"),
		})
		data.Records = append(data.Records, []string{
			strconv.FormatInt(m.ID, 10), strconv.FormatInt(m.UserID, 10),
			sender, m.Recipient, m.Body, m.Encoding,
			strconv.FormatInt(m.Segments, 10), strconv.FormatInt(m.CostPaisa, 10),
			m.Status, m.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	if data.Rows == nil {
		data.Rows = []map[string]any{}
	}
	return data, nil
}

var messageHeaders = []string{
	"ID", "User ID", "Sender", "Recipient", "Body", "Encoding",
	"Segments", "Cost (paisa)", "Status", "Created",
}

func deliveryRate(byStatus map[string]int64) float64 {
	finished := byStatus["delivered"] + byStatus["failed"] + byStatus["undelivered"]
	if finished == 0 {
		return 0
	}
	return float64(byStatus["delivered"]) / float64(finished)
}

// dailyTrend buckets the (already limited) rows by day for charts.
func dailyTrend(messages []models.Message) []map[string]any {
	buckets := map[string]*map[string]any{}
	var days []string
	for _, m := range messages {
		day := m.CreatedAt.Format("2006-01-02")
		b, ok := buckets[day]
		if !ok {
			row := map[string]any{"date": day, "total": int64(0), "cost_paisa": int64(0)}
			buckets[day] = &row
			b = &row
			days = append(days, day)
		}
		(*b)["total"] = (*b)["total"].(int64) + 1
		(*b)["cost_paisa"] = (*b)["cost_paisa"].(int64) + m.CostPaisa
	}
	out := make([]map[string]any, 0, len(days))
	for i := len(days) - 1; i >= 0; i-- {
		out = append(out, *buckets[days[i]])
	}
	return out
}

func subscriptionReport(r *web.Request, ids []int64, all bool, f reportFilters, from, to *time.Time, search string, limit int) (*reportData, *web.Response) {
	q := model.Query[models.PlanSubscribe]().With("plan").With("user")
	if !all {
		q = q.WhereIn("user_id", ids)
	}
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	}
	if from != nil {
		q = q.Where("created_at", ">=", *from)
	}
	if to != nil {
		q = q.Where("created_at", "<=", *to)
	}
	if search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.PlanSubscribe]) *model.Builder[models.PlanSubscribe] {
			return q.WhereLike("invoice_no", pattern, false).
				OrWhereLike("status", pattern, false)
		})
	}
	total, err := q.Count(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	amount, err := q.Sum[int64](r, "price_paisa")
	if err != nil {
		return nil, web.Fail(err)
	}
	rows, err := q.Latest().Latest("id").Limit(limit).Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	data := &reportData{Kind: "subscription",
		Headers: []string{"ID", "User ID", "Plan", "Invoice", "Price (paisa)", "Total SMS", "Status", "Expires", "Created"},
		Summary: map[string]any{"total": total, "amount_paisa": amount},
		Rows:    []map[string]any{}}
	for _, s := range rows {
		plan, invoice, expires := "", "", ""
		if s.Plan != nil {
			plan = s.Plan.Title
		}
		if s.InvoiceNo != nil {
			invoice = *s.InvoiceNo
		}
		if s.WillExpire != nil {
			expires = s.WillExpire.Format("2006-01-02")
		}
		data.Rows = append(data.Rows, map[string]any{
			"id": s.ID, "user_id": s.UserID, "plan": plan, "invoice_no": invoice,
			"price_paisa": s.PricePaisa, "total_sms": s.TotalSMS,
			"status": s.Status, "will_expire": expires,
			"created_at": s.CreatedAt.Format("2006-01-02 15:04:05"),
		})
		data.Records = append(data.Records, []string{
			strconv.FormatInt(s.ID, 10), strconv.FormatInt(s.UserID, 10), plan,
			invoice, strconv.FormatInt(s.PricePaisa, 10),
			strconv.FormatInt(s.TotalSMS, 10), s.Status, expires,
			s.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return data, nil
}

func rechargeReport(r *web.Request, ids []int64, all bool, f reportFilters, from, to *time.Time, search string, limit int) (*reportData, *web.Response) {
	q := model.Query[models.Recharge]().With("user")
	if !all {
		q = q.WhereIn("user_id", ids)
	}
	if f.Status != "" {
		q = q.WhereEq("status", f.Status)
	}
	if from != nil {
		q = q.Where("created_at", ">=", *from)
	}
	if to != nil {
		q = q.Where("created_at", "<=", *to)
	}
	if search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Recharge]) *model.Builder[models.Recharge] {
			return q.WhereLike("invoice_no", pattern, false).
				OrWhereLike("status", pattern, false)
		})
	}
	total, err := q.Count(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	amount, err := q.Sum[int64](r, "amount_paisa")
	if err != nil {
		return nil, web.Fail(err)
	}
	approved, err := q.WhereEq("status", "approved").Sum[int64](r, "amount_paisa")
	if err != nil {
		return nil, web.Fail(err)
	}
	rows, err := q.Latest().Latest("id").Limit(limit).Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	data := &reportData{Kind: "recharge",
		Headers: []string{"ID", "User ID", "Invoice", "Amount (paisa)", "Status", "Created"},
		Summary: map[string]any{"total": total, "amount_paisa": amount, "approved_paisa": approved},
		Rows:    []map[string]any{}}
	for _, s := range rows {
		data.Rows = append(data.Rows, map[string]any{
			"id": s.ID, "user_id": s.UserID, "invoice_no": s.InvoiceNo,
			"amount_paisa": s.AmountPaisa, "status": s.Status,
			"created_at": s.CreatedAt.Format("2006-01-02 15:04:05"),
		})
		data.Records = append(data.Records, []string{
			strconv.FormatInt(s.ID, 10), strconv.FormatInt(s.UserID, 10),
			s.InvoiceNo, strconv.FormatInt(s.AmountPaisa, 10), s.Status,
			s.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return data, nil
}

func transactionReport(r *web.Request, ids []int64, all bool, f reportFilters, from, to *time.Time, search string, limit int, _ bool) (*reportData, *web.Response) {
	q := model.Query[models.Transaction]().With("user")
	if !all {
		q = q.WhereIn("user_id", ids)
	}
	if f.Status != "" { // transaction type filter reuses ?status=
		q = q.WhereEq("type", f.Status)
	}
	if from != nil {
		q = q.Where("created_at", ">=", *from)
	}
	if to != nil {
		q = q.Where("created_at", "<=", *to)
	}
	if search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Transaction]) *model.Builder[models.Transaction] {
			return q.WhereLike("type", pattern, false).
				OrWhereLike("reference", pattern, false).
				OrWhereLike("description", pattern, false)
		})
	}
	total, err := q.Count(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	credits, err := q.Where("amount_paisa", ">", 0).Sum[int64](r, "amount_paisa")
	if err != nil {
		return nil, web.Fail(err)
	}
	debits, err := q.Where("amount_paisa", "<", 0).Sum[int64](r, "amount_paisa")
	if err != nil {
		return nil, web.Fail(err)
	}
	rows, err := q.Latest().Latest("id").Limit(limit).Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	data := &reportData{Kind: "transactions",
		Headers: []string{"ID", "User ID", "Type", "Amount (paisa)", "Balance After (paisa)", "Reference", "Description", "Created"},
		Summary: map[string]any{"total": total, "credits_paisa": credits, "debits_paisa": debits},
		Rows:    []map[string]any{}}
	for _, s := range rows {
		ref, desc := "", ""
		if s.Reference != nil {
			ref = *s.Reference
		}
		if s.Description != nil {
			desc = *s.Description
		}
		data.Rows = append(data.Rows, map[string]any{
			"id": s.ID, "user_id": s.UserID, "type": s.Type,
			"amount_paisa": s.AmountPaisa, "balance_after_paisa": s.BalanceAfterPaisa,
			"reference": ref, "description": desc,
			"created_at": s.CreatedAt.Format("2006-01-02 15:04:05"),
		})
		data.Records = append(data.Records, []string{
			strconv.FormatInt(s.ID, 10), strconv.FormatInt(s.UserID, 10), s.Type,
			strconv.FormatInt(s.AmountPaisa, 10), strconv.FormatInt(s.BalanceAfterPaisa, 10),
			ref, desc, s.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return data, nil
}

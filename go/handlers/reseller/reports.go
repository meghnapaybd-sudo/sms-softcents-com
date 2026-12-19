package reseller

// Profit & Loss report (PHP sp/ssp reports/profit-loss): KPI cards,
// route (masking/non-masking) financials, daily flow, operator
// breakdown and top downline accounts, with preset + From/To +
// account/operator/route filters.
//
// Money honesty: Downline Sales is the exact sum of campaign
// total_cost_paisa; Cost to Admin is parts (segments x recipients)
// at the actor's own buying rate per route — the same formula
// actions.creditResellerProfit uses; Net Profit KPI is the exact
// reseller_profit ledger sum for the unfiltered view, and the
// computed sales-minus-cost estimate when a filter is applied
// (flagged profit_estimated in props).

import (
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type profitRow struct {
	UserID      int64  `json:"user_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	Role        string `json:"role"`
	Messages    int64  `json:"messages"`
	Segments    int64  `json:"segments"`
	SalesPaisa  int64  `json:"sales_paisa"`
	CostPaisa   int64  `json:"cost_paisa"`
	ProfitPaisa int64  `json:"profit_paisa"`
}

type routeRow struct {
	Route       string `json:"route"`
	SalesPaisa  int64  `json:"sales_paisa"`
	CostPaisa   int64  `json:"cost_paisa"`
	ProfitPaisa int64  `json:"profit_paisa"`
}

type dailyRow struct {
	Date        string `json:"date"`
	SalesPaisa  int64  `json:"sales_paisa"`
	ProfitPaisa int64  `json:"profit_paisa"`
}

func ProfitLoss(r *web.Request) *web.Response {
	actor, fail := actorOrFail(r)
	if fail != nil {
		return fail
	}
	q := r.URL.Query()
	from, to := periodRange(q.Get("preset"), q.Get("from_date"), q.Get("to_date"))
	accountID, _ := strconv.ParseInt(q.Get("account_id"), 10, 64)
	operator := strings.TrimSpace(q.Get("operator"))
	route := strings.TrimSpace(q.Get("route")) // masking | non_masking

	users, err := downlineUsers(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	downline := make([]models.User, 0, len(users))
	for _, u := range users {
		if u.ID != actor.ID {
			downline = append(downline, u)
		}
	}
	// Account filter must stay inside the downline scope.
	if accountID > 0 {
		scoped := make([]models.User, 0, 1)
		for _, u := range downline {
			if u.ID == accountID {
				scoped = append(scoped, u)
			}
		}
		downline = scoped
	}
	ids := make([]any, 0, len(downline))
	byID := map[int64]*profitRow{}
	var liability int64
	for _, u := range downline {
		ids = append(ids, u.ID)
		username := ""
		if u.Username != nil {
			username = *u.Username
		}
		byID[u.ID] = &profitRow{UserID: u.ID, Name: u.Name, Email: u.Email,
			Username: username, Role: string(u.Role)}
		liability += u.BalancePaisa
	}
	if len(ids) == 0 {
		ids = append(ids, int64(-1))
	}

	// Operator filter resolves through messages.gateway_name to the
	// campaigns that actually ran on that operator/gateway.
	var campaignIDs []any
	if operator != "" {
		msgs, err := model.Query[models.Message]().
			WhereIn("user_id", ids).WhereBetween("created_at", from, to).
			WhereEq("gateway_name", operator).Limit(20000).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		seen := map[int64]bool{}
		for _, m := range msgs {
			if !seen[m.CampaignID] {
				seen[m.CampaignID] = true
				campaignIDs = append(campaignIDs, m.CampaignID)
			}
		}
		if len(campaignIDs) == 0 {
			campaignIDs = append(campaignIDs, int64(-1))
		}
	}

	cq := model.Query[models.Campaign]().
		WhereIn("user_id", ids).WhereBetween("created_at", from, to)
	if route == "masking" {
		cq = cq.WhereEq("masking", true)
	} else if route == "non_masking" {
		cq = cq.WhereEq("masking", false)
	}
	if campaignIDs != nil {
		cq = cq.WhereIn("id", campaignIDs)
	}
	campaigns, err := cq.OrderBy("id").Limit(10000).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	routes := map[string]*routeRow{
		"masking":     {Route: "masking"},
		"non_masking": {Route: "non_masking"},
	}
	daily := map[string]*dailyRow{}
	var sales, cost int64
	for _, c := range campaigns {
		parts := c.Segments * c.RecipientCount
		buyRate := actor.NonMaskingRatePaisa
		routeName := "non_masking"
		if c.Masking {
			buyRate = actor.MaskingRatePaisa
			routeName = "masking"
		}
		campaignCost := parts * buyRate
		profit := c.TotalCostPaisa - campaignCost
		sales += c.TotalCostPaisa
		cost += campaignCost
		if row := byID[c.UserID]; row != nil {
			row.Messages += c.RecipientCount
			row.Segments += parts
			row.SalesPaisa += c.TotalCostPaisa
			row.CostPaisa += campaignCost
			row.ProfitPaisa += profit
		}
		rr := routes[routeName]
		rr.SalesPaisa += c.TotalCostPaisa
		rr.CostPaisa += campaignCost
		rr.ProfitPaisa += profit
		day := c.CreatedAt.Format("2006-01-02")
		dr := daily[day]
		if dr == nil {
			dr = &dailyRow{Date: day}
			daily[day] = dr
		}
		dr.SalesPaisa += c.TotalCostPaisa
		dr.ProfitPaisa += profit
	}

	// Exact ledger profit for the unfiltered view.
	credits, err := model.Query[models.Transaction]().
		WhereEq("user_id", actor.ID).WhereEq("type", "reseller_profit").
		WhereBetween("created_at", from, to).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var ledgerProfit int64
	for _, c := range credits {
		ledgerProfit += c.AmountPaisa
	}
	filtered := accountID > 0 || operator != "" || route != ""
	profit := ledgerProfit
	if filtered {
		profit = sales - cost
	}
	marginPercent := 0.0
	if sales > 0 {
		marginPercent = float64(profit) / float64(sales) * 100
	}

	// Approved downline recharges in the period + current liability.
	rq := model.Query[models.Recharge]().
		WhereEq("reseller_id", actor.ID).WhereEq("status", "approved").
		WhereBetween("created_at", from, to)
	if accountID > 0 {
		rq = rq.WhereEq("user_id", accountID)
	}
	rechargesPaisa, _ := rq.Sum[int64](r, "amount_paisa")

	// Operator breakdown from messages (sales = message cost).
	mq := model.Query[models.Message]().
		WhereIn("user_id", ids).WhereBetween("created_at", from, to)
	if operator != "" {
		mq = mq.WhereEq("gateway_name", operator)
	}
	msgs, err := mq.OrderBy("id").Limit(20000).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	opMap := map[string]*operatorRow{}
	for _, m := range msgs {
		name := "Unknown"
		if m.GatewayName != nil && *m.GatewayName != "" {
			name = *m.GatewayName
		}
		op := opMap[name]
		if op == nil {
			op = &operatorRow{Operator: name}
			opMap[name] = op
		}
		op.Total++
		op.CostPaisa += m.CostPaisa
		switch m.Status {
		case "delivered":
			op.Delivered++
		case "failed", "undelivered":
			op.Failed++
		}
	}
	operators := make([]operatorRow, 0, len(opMap))
	for _, op := range opMap {
		operators = append(operators, *op)
	}
	sort.Slice(operators, func(i, j int) bool { return operators[i].Total > operators[j].Total })

	rows := make([]profitRow, 0, len(byID))
	for _, row := range byID {
		rows = append(rows, *row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ProfitPaisa > rows[j].ProfitPaisa })

	dailyRows := make([]dailyRow, 0, len(daily))
	for _, dr := range daily {
		dailyRows = append(dailyRows, *dr)
	}
	sort.Slice(dailyRows, func(i, j int) bool { return dailyRows[i].Date < dailyRows[j].Date })

	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		return web.JSON(map[string]any{
			"from": from, "to": to, "profit_paisa": profit,
			"sales_paisa": sales, "cost_paisa": cost,
			"recharges_paisa": rechargesPaisa, "liability_paisa": liability,
			"rows": rows,
		})
	}
	props := childPageProps(actor)
	props["from"] = from.Format("2006-01-02")
	props["to"] = to.Format("2006-01-02")
	props["preset"] = q.Get("preset")
	props["from_date"] = q.Get("from_date")
	props["to_date"] = q.Get("to_date")
	props["rows"] = rows
	props["total_profit_paisa"] = profit
	props["total_cost_paisa"] = cost
	props["sales_paisa"] = sales
	props["margin_percent"] = marginPercent
	props["recharges_paisa"] = rechargesPaisa
	props["liability_paisa"] = liability
	props["profit_estimated"] = filtered
	props["routes"] = []routeRow{*routes["non_masking"], *routes["masking"]}
	props["daily"] = dailyRows
	props["operators"] = operators
	props["filter_users"] = downline
	props["filters"] = map[string]any{
		"account_id": accountID, "operator": operator, "route": route,
	}
	return inertia.Render("ProfitLoss", props)
}

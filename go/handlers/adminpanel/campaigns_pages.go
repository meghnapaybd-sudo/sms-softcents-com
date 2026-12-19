package adminpanel

// Admin Campaigns pages (PHP sidebar: Create Campaign, Campaign
// Groups, Campaign Requests) as separate pages.
//
// PHP admin `campaigns` is a named numbers list (name/numbers/
// description/status) — here campaign_groups. Creating one never sends
// SMS and never touches balance. PHP `campaigns_sms` (Campaign
// Requests) is the send history awaiting admin action — here the
// bulk-send campaigns table; approve/hold/cancel only change the
// campaign status string via the existing CampaignStatus endpoint
// (queued = approved to send, paused = held, failed = canceled). No
// real SMS is sent and no balance is deducted from these pages.

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/sms"
)

// CampaignCreatePage is Create Campaign (PHP admin/campaigns/create).
func CampaignCreatePage(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().
		WhereEq("status", "active").OrderBy("name").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminCampaignCreate", inertia.Props{"users": users})
}

type campaignGroupFilters struct {
	Search string `json:"search"`
	Status string `json:"status"` // "", "0", "1"
	UserID int64  `json:"user_id"`
}

// CampaignGroupsIndex is Campaign Groups (PHP admin/campaigns list).
func CampaignGroupsIndex(r *web.Request) *web.Response {
	filters, err := r.Query[campaignGroupFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.CampaignGroup]().With("user")
	if filters.Status == "0" || filters.Status == "1" {
		query = query.WhereEq("status", filters.Status == "1")
	}
	if filters.UserID > 0 {
		query = query.WhereEq("user_id", filters.UserID)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.CampaignGroup]) *model.Builder[models.CampaignGroup] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("description", pattern, false).
				OrWhereLike("numbers", pattern, false)
		})
	}
	groups, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "groups": groups})
	}
	return inertia.Render("AdminCampaignGroups", inertia.Props{
		"groups": groups, "search": filters.Search,
		"status": filters.Status, "user_id": filters.UserID,
	})
}

// CampaignGroupEditPage edits one campaign group.
func CampaignGroupEditPage(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.CampaignGroup](r, "group")
	if err != nil {
		return web.Fail(err)
	}
	users, err := model.Query[models.User]().
		WhereEq("status", "active").OrderBy("name").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminCampaignGroupEdit", inertia.Props{
		"group": group, "users": users,
	})
}

type campaignGroupForm struct {
	UserID      int64  `json:"user_id"` // 0 = platform group
	Name        string `json:"name"`
	Numbers     string `json:"numbers"`
	Description string `json:"description"`
	Status      string `json:"status"` // "1" active / "0" deactive (PHP)
}

func (f *campaignGroupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Numbers, rule.Required, rule.Max(1000000)),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.Status, rule.Max(10)),
	)
}

// countGroupNumbers counts distinct valid BD numbers in the list;
// invalid entries are reported back instead of silently saved.
func countGroupNumbers(raw string) (int64, []string) {
	seen := map[string]bool{}
	var invalid []string
	for _, part := range strings.FieldsFunc(raw, func(c rune) bool {
		return c == ',' || c == ';' || c == '\n' || c == '\r' || c == '\t' || c == ' '
	}) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		normalized, err := sms.NormalizeNumber(part)
		if err != nil {
			invalid = append(invalid, part)
			continue
		}
		seen[normalized] = true
	}
	return int64(len(seen)), invalid
}

func applyCampaignGroupForm(r *web.Request, row *models.CampaignGroup, form *campaignGroupForm) *web.Response {
	total, invalid := countGroupNumbers(form.Numbers)
	if len(invalid) > 0 {
		shown := invalid
		if len(shown) > 5 {
			shown = shown[:5]
		}
		return web.Back().WithError("numbers",
			"Not a valid Bangladeshi mobile number: "+strings.Join(shown, ", "))
	}
	if total == 0 {
		return web.Back().WithError("numbers", "Enter at least one number.")
	}
	var userID *int64
	if form.UserID > 0 {
		owner, err := model.Find[models.User](r, form.UserID)
		if err != nil {
			return web.Back().WithError("user_id", "Customer not found.")
		}
		userID = &owner.ID
	}
	row.UserID = userID
	row.Name = strings.TrimSpace(form.Name)
	row.Numbers = strings.TrimSpace(form.Numbers)
	row.TotalNumbers = total
	if description := strings.TrimSpace(form.Description); description != "" {
		row.Description = &description
	} else {
		row.Description = nil
	}
	row.Status = form.Status != "0" && !strings.EqualFold(form.Status, "false")
	return nil
}

// CampaignGroupStore saves a new campaign group (no SMS is sent).
func CampaignGroupStore(r *web.Request) *web.Response {
	form, err := r.Validate[campaignGroupForm]()
	if err != nil {
		return web.Fail(err)
	}
	row := models.CampaignGroup{}
	if resp := applyCampaignGroupForm(r, &row, &form); resp != nil {
		return resp
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "group": row}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "toast", "Campaign created: "+row.Name)
	return web.Redirect("/admin/campaign-groups")
}

// CampaignGroupUpdate saves the edit form.
func CampaignGroupUpdate(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.CampaignGroup](r, "group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[campaignGroupForm]()
	if err != nil {
		return web.Fail(err)
	}
	if resp := applyCampaignGroupForm(r, &row, &form); resp != nil {
		return resp
	}
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "group": row})
	}
	inertia.Flash(r, "toast", "Campaign updated: "+row.Name)
	return web.Redirect("/admin/campaign-groups")
}

// CampaignGroupStatus toggles active/deactive (PHP campaigns/status).
func CampaignGroupStatus(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.CampaignGroup](r, "group")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[statusForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Status != nil {
		row.Status = *form.Status
	} else {
		row.Status = !row.Status
	}
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "status": row.Status})
	}
	inertia.Flash(r, "toast", "Campaign status changed.")
	return web.Back()
}

func CampaignGroupDestroy(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.CampaignGroup](r, "group")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Campaign group deleted.")
	return web.Back()
}

func CampaignGroupDeleteAll(r *web.Request) *web.Response {
	return deleteAll[models.CampaignGroup](r, "campaign group")
}

// CampaignRequestsIndex is Campaign Requests (PHP admin/campaigns_sms):
// bulk-send requests with owner/sender/contents, newest first, with
// approve (queued) / hold (paused) / cancel (failed) actions posting
// to the existing /admin/campaigns/{campaign}/status endpoint.
func CampaignRequestsIndex(r *web.Request) *web.Response {
	filters, err := r.Query[campaignFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.Campaign]().With("user")
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Source != "" {
		query = query.WhereEq("source", filters.Source)
	}
	if filters.UserID > 0 {
		query = query.WhereEq("user_id", filters.UserID)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		ownerIDs, err := matchingUserIDs(r, search)
		if err != nil {
			return web.Fail(err)
		}
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Campaign]) *model.Builder[models.Campaign] {
			q = q.WhereLike("body", pattern, false).
				OrWhereLike("sender_label", pattern, false)
			if len(ownerIDs) > 0 {
				q = q.OrWhereGroup(func(q *model.Builder[models.Campaign]) *model.Builder[models.Campaign] {
					return q.WhereIn("user_id", ownerIDs)
				})
			}
			return q
		})
	}
	requests, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	stats := map[string]int64{}
	for _, status := range []string{"queued", "sending", "paused", "completed", "failed"} {
		n, err := model.Query[models.Campaign]().WhereEq("status", status).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		stats[status] = int64(n)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "requests": requests, "stats": stats})
	}
	return inertia.Render("AdminCampaignRequests", inertia.Props{
		"requests": requests, "stats": stats,
		"search": filters.Search, "status": filters.Status,
		"user_id": filters.UserID, "source": filters.Source,
	})
}

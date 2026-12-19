package adminpanel

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// ---------- Admin plans (PHP Admin\SoftcentsPlanController) ----------

// Plans lists subscription plans with subscriber counts.
func Plans(r *web.Request) *web.Response {
	plans, err := model.Query[models.Plan]().
		Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	subscribers, err := model.Query[models.PlanSubscribe]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminPlans", inertia.Props{
		"plans": plans, "subscribers": subscribers,
	})
}

type planForm struct {
	Title               string `json:"title"`
	PricePaisa          int64  `json:"price_paisa"`
	AllowAPI            bool   `json:"allow_api"`
	MaskingRatePaisa    int64  `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64  `json:"non_masking_rate_paisa"`
	TotalSMS            int64  `json:"total_sms"`
	Duration            string `json:"duration"`
	Features            string `json:"features"`
	Status              bool   `json:"status"`
}

func (f *planForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Duration, rule.Max(50)),
		rule.Field(&f.Features, rule.Max(20000)),
	)
}

var planDurations = map[string]bool{
	"weekly": true, "15_days": true, "monthly": true, "3_monthly": true,
	"6_monthly": true, "yearly": true,
}

func (f *planForm) validate() *web.Response {
	if f.PricePaisa < 0 || f.MaskingRatePaisa < 0 || f.NonMaskingRatePaisa < 0 || f.TotalSMS < 0 {
		return web.Back().WithError("price_paisa", "Price/rate/total SMS cannot be negative.")
	}
	if duration := strings.ToLower(strings.TrimSpace(f.Duration)); duration != "" && !planDurations[duration] {
		return web.Back().WithError("duration", "Duration must be weekly/15_days/monthly/3_monthly/6_monthly/yearly.")
	}
	return nil
}

func (f *planForm) apply(row *models.Plan) {
	row.Title = strings.TrimSpace(f.Title)
	row.PricePaisa = f.PricePaisa
	row.AllowAPI = f.AllowAPI
	row.MaskingRatePaisa = f.MaskingRatePaisa
	row.NonMaskingRatePaisa = f.NonMaskingRatePaisa
	row.TotalSMS = f.TotalSMS
	row.Status = f.Status
	if duration := strings.ToLower(strings.TrimSpace(f.Duration)); duration != "" {
		row.Duration = duration
	}
	if features := strings.TrimSpace(f.Features); features != "" {
		row.Features = &features
	} else {
		row.Features = nil
	}
}

func PlanStore(r *web.Request) *web.Response {
	form, err := r.Validate[planForm]()
	if err != nil {
		return web.Fail(err)
	}
	if fail := form.validate(); fail != nil {
		return fail
	}
	row := models.Plan{}
	form.apply(&row)
	if row.Duration == "" {
		row.Duration = "monthly"
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Plan created.")
	return web.Back()
}

func PlanUpdate(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.Plan](r, "plan")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[planForm]()
	if err != nil {
		return web.Fail(err)
	}
	if fail := form.validate(); fail != nil {
		return fail
	}
	form.apply(&row)
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Plan updated.")
	return web.Back()
}

func PlanDestroy(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.Plan](r, "plan")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Plan deleted.")
	return web.Back()
}

type statusForm struct {
	Status *bool `json:"status"`
}

func (f *statusForm) Rules() validation.Rules { return validation.For(f) }

// PlanStatus is PHP plans/status/{id}: set status when provided,
// otherwise toggle.
func PlanStatus(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.Plan](r, "plan")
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
		return web.JSON(map[string]any{"success": true, "status": row.Status, "message": "Subscription Plan"})
	}
	inertia.Flash(r, "toast", "Plan status changed.")
	return web.Back()
}

func PlanDeleteAll(r *web.Request) *web.Response {
	return deleteAll[models.Plan](r, "plan")
}

// ---------- Admin campaigns (PHP Admin\SoftcentsCampaignController) ----------

type campaignFilters struct {
	Search string `json:"search"`
	Status string `json:"status"`
	UserID int64  `json:"user_id"`
	Source string `json:"source"`
}

// Campaigns lists every customer's campaigns (bulk sends) with owner,
// filterable by status/source/user and searchable by body/sender.
func Campaigns(r *web.Request) *web.Response {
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
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Campaign]) *model.Builder[models.Campaign] {
			return q.WhereLike("body", pattern, false).
				OrWhereLike("sender_label", pattern, false)
		})
	}
	campaigns, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminCampaigns", inertia.Props{
		"campaigns": campaigns,
		"search":    filters.Search, "status": filters.Status,
		"user_id": filters.UserID, "source": filters.Source,
	})
}

type campaignStatusForm struct {
	Status string `json:"status"`
}

func (f *campaignStatusForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.Max(30)))
}

// CampaignStatus is PHP campaigns/status/{id}. Go campaign status is a
// lifecycle string (queued/sending/completed/failed, plus paused for
// admin holds); PHP's boolean maps 1=completed, 0=paused.
func CampaignStatus(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[campaignStatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	status := strings.ToLower(strings.TrimSpace(form.Status))
	switch status {
	case "1", "true":
		status = "completed"
	case "0", "false":
		status = "paused"
	case "queued", "sending", "completed", "failed", "paused":
	default:
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"success": false, "error": "Unknown campaign status"}).
				WithStatus(http.StatusUnprocessableEntity)
		}
		return web.Back().WithError("status", "Unknown campaign status.")
	}
	row.Status = status
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "status": row.Status, "message": "Campaign "})
	}
	inertia.Flash(r, "toast", "Campaign status changed: "+row.Status)
	return web.Back()
}

func CampaignDestroy(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Campaign deleted.")
	return web.Back()
}

func CampaignDeleteAll(r *web.Request) *web.Response {
	return deleteAll[models.Campaign](r, "campaign")
}

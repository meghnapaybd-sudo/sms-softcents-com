package reseller

// Impersonation (login-as), white-label settings and profit/loss reporting
// (PHP ImpersonationService / white-label / ProfitLossService parity).

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const impersonatorStackKey = "impersonator_stack"

type impersonator struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// CanImpersonate mirrors PHP: admin -> anyone except self; SP -> own SSPs,
// own customers and SSPs' customers; SSP -> own direct customers.
func CanImpersonate(actor, target *models.User) bool {
	if actor == nil || target == nil || actor.ID == target.ID {
		return false
	}
	switch actor.Role {
	case models.RoleAdmin:
		return true
	case models.RoleSSP:
		return target.ParentID != nil && *target.ParentID == actor.ID
	case models.RoleSP:
		return target.ParentID != nil && *target.ParentID == actor.ID
	}
	return false
}

func stackOf(r *web.Request) []impersonator {
	raw, _ := r.Session().Get(impersonatorStackKey).(string)
	var stack []impersonator
	_ = json.Unmarshal([]byte(raw), &stack)
	return stack
}

func putStack(r *web.Request, stack []impersonator) {
	if len(stack) == 0 {
		r.Session().Forget(impersonatorStackKey)
		return
	}
	raw, _ := json.Marshal(stack)
	r.Session().Put(impersonatorStackKey, string(raw))
}

// LoginAs switches the session to a downline account (POST, CSRF-protected;
// PHP used GET, we deliberately do not).
func LoginAs(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r)
	id, err := strconv.ParseInt(r.PathValue("child"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	target, err := model.Find[models.User](r, id)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	allowed := CanImpersonate(actor, &target)
	if !allowed && actor.Role == models.RoleSP && target.ParentID != nil {
		// SP -> customers of own SSPs.
		if parent, perr := model.Find[models.User](r, *target.ParentID); perr == nil {
			allowed = parent.ParentID != nil && *parent.ParentID == actor.ID
		}
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}
	stack := append(stackOf(r), impersonator{ID: actor.ID, Name: actor.Name, Role: string(actor.Role)})
	if err := auth.Login(r, &target, false); err != nil {
		return web.Fail(err)
	}
	putStack(r, stack)
	inertia.Flash(r, "toast", target.Name+" হিসেবে login করা হয়েছে।")
	return web.Redirect("/dashboard")
}

// ReturnToAdmin pops the impersonation stack and logs back in as the
// previous actor (PHP /return-to-admin).
func ReturnToAdmin(r *web.Request) *web.Response {
	stack := stackOf(r)
	if len(stack) == 0 {
		return web.Redirect("/dashboard")
	}
	prev := stack[len(stack)-1]
	actor, err := model.Find[models.User](r, prev.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &actor, false); err != nil {
		return web.Fail(err)
	}
	putStack(r, stack[:len(stack)-1])
	inertia.Flash(r, "toast", "নিজের account-এ ফিরে এসেছেন।")
	if actor.Role == models.RoleAdmin {
		return web.Redirect("/admin")
	}
	return web.Redirect("/reseller")
}

// ImpersonatorBanner is shared with the frontend via inertia props.
func ImpersonatorBanner(r *web.Request) any {
	stack := stackOf(r)
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

type WhiteLabelForm struct {
	Title        string `json:"white_label_title"`
	Logo         string `json:"white_label_logo"`
	Phone        string `json:"white_label_phone"`
	Email        string `json:"white_label_email"`
	Footer       string `json:"white_label_footer"`
	CustomDomain string `json:"custom_domain"`
}

func (f *WhiteLabelForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.Logo, rule.Max(500)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Email, rule.Max(255)),
		rule.Field(&f.Footer, rule.Max(500)),
		rule.Field(&f.CustomDomain, rule.Max(255)),
	)
}

func WhiteLabel(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	return inertia.Render("WhiteLabel", inertia.Props{"user": user})
}

func WhiteLabelUpdate(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[WhiteLabelForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	set := func(dst **string, v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			*dst = nil
		} else {
			*dst = &v
		}
	}
	set(&user.WhiteLabelTitle, form.Title)
	set(&user.WhiteLabelLogo, form.Logo)
	set(&user.WhiteLabelPhone, form.Phone)
	set(&user.WhiteLabelEmail, form.Email)
	set(&user.WhiteLabelFooter, form.Footer)
	set(&user.CustomDomain, form.CustomDomain)
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "White-label settings সেভ হয়েছে।")
	return web.Back()
}

// ProfitLoss reports reseller profit credits + downline send volume for a
// period (PHP ProfitLossService, simplified to ledger-accurate figures).
func ProfitLoss(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	q := r.URL.Query()
	from, to := periodRange(q.Get("preset"), q.Get("from_date"), q.Get("to_date"))

	credits, err := model.Query[models.Transaction]().
		WhereEq("user_id", user.ID).WhereEq("type", "reseller_profit").
		WhereBetween("created_at", from, to).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var profitPaisa int64
	for _, c := range credits {
		profitPaisa += c.AmountPaisa
	}
	children, err := model.Query[models.User]().WhereEq("parent_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	childIDs := make([]any, 0, len(children))
	for _, c := range children {
		childIDs = append(childIDs, c.ID)
	}
	var downlineCost, downlineMessages int64
	if len(childIDs) > 0 {
		downlineCost, _ = model.Query[models.Campaign]().
			WhereIn("user_id", childIDs).WhereBetween("created_at", from, to).
			Sum[int64](r, "total_cost_paisa")
		downlineMessages, _ = model.Query[models.Message]().
			WhereIn("user_id", childIDs).WhereBetween("created_at", from, to).
			Sum[int64](r, "segments")
	}
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		return web.JSON(map[string]any{
			"from": from, "to": to, "profit_paisa": profitPaisa,
			"profit_credits": len(credits), "downline_cost_paisa": downlineCost,
			"downline_segments": downlineMessages, "children": len(children),
		})
	}
	return inertia.Render("ProfitLoss", inertia.Props{
		"from": from, "to": to, "profit_paisa": profitPaisa,
		"profit_credits": len(credits), "downline_cost_paisa": downlineCost,
		"downline_segments": downlineMessages, "children": children,
	})
}

func periodRange(preset, fromDate, toDate string) (time.Time, time.Time) {
	now := time.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch preset {
	case "today":
		return day, day.AddDate(0, 0, 1)
	case "yesterday":
		return day.AddDate(0, 0, -1), day
	case "last_7_days":
		return day.AddDate(0, 0, -6), day.AddDate(0, 0, 1)
	case "last_month":
		first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		return first.AddDate(0, -1, 0), first
	case "all_time":
		return time.Unix(0, 0), day.AddDate(0, 0, 1)
	}
	if fromDate != "" && toDate != "" {
		from, err1 := time.Parse("2006-01-02", fromDate)
		to, err2 := time.Parse("2006-01-02", toDate)
		if err1 == nil && err2 == nil {
			return from, to.AddDate(0, 0, 1)
		}
	}
	// Default: this month (PHP default).
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()),
		day.AddDate(0, 0, 1)
}

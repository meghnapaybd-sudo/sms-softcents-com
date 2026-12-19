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
	"app/uploads"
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
	case models.RoleAdmin, models.RoleSuperAdmin:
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
	actor := models.CurrentUser(r)
	if actor == nil || (!actor.IsAdmin() && !actor.IsReseller()) {
		return web.Abort(http.StatusForbidden)
	}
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
	inertia.Flash(r, "toast", "You are now logged in as "+target.Name+".")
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
	inertia.Flash(r, "toast", "You have returned to your own account.")
	if actor.IsAdmin() {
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
	CompanyName  *string `json:"company_name"`
	Title        string  `json:"white_label_title"`
	Logo         string  `json:"white_label_logo"`
	Favicon      string  `json:"white_label_favicon"`
	Phone        string  `json:"white_label_phone"`
	Email        string  `json:"white_label_email"`
	Footer       string  `json:"white_label_footer"`
	CustomDomain string  `json:"custom_domain"`

	// Optional image uploads, stored under uploads/white-label/ on the
	// public disk; an uploaded file wins over the text path field.
	LogoFile    *web.Upload `json:"white_label_logo_file"`
	FaviconFile *web.Upload `json:"white_label_favicon_file"`
}

func (f *WhiteLabelForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CompanyName, rule.Max(255)),
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.Logo, rule.Max(500)),
		rule.Field(&f.Favicon, rule.Max(500)),
		rule.Field(&f.Phone, rule.Max(30)),
		rule.Field(&f.Email, rule.Max(255)),
		rule.Field(&f.Footer, rule.Max(500)),
		rule.Field(&f.CustomDomain, rule.Max(255)),
		// Content-sniffed image checks; favicon also allows .ico.
		rule.Field(&f.LogoFile, rule.Image, rule.Max(uploads.MaxImageKB)),
		rule.Field(&f.FaviconFile,
			rule.Mimes("png", "jpg", "gif", "webp", "ico"),
			rule.Max(uploads.MaxFaviconKB)),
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
	// Reload: the session user can be a stale snapshot, and saving it
	// wholesale would wipe logo/favicon/balance changed since.
	fresh, err := model.Find[models.User](r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	user := &fresh
	set := func(dst **string, v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			*dst = nil
		} else {
			*dst = &v
		}
	}
	if form.CompanyName != nil {
		set(&user.CompanyName, *form.CompanyName)
	}
	set(&user.WhiteLabelTitle, form.Title)
	set(&user.WhiteLabelPhone, form.Phone)
	set(&user.WhiteLabelEmail, form.Email)
	set(&user.WhiteLabelFooter, form.Footer)
	set(&user.CustomDomain, form.CustomDomain)

	// Logo/favicon: uploaded file wins, then a non-empty text path, then
	// the existing value is kept (same keep-existing rule as admin
	// general settings, so saving the form never wipes an upload).
	type storedImage struct{ oldPath, newPath string }
	var stored []storedImage
	applyImage := func(dst **string, text string, upload *web.Upload) error {
		old := ""
		if *dst != nil {
			old = **dst
		}
		if upload != nil {
			path, err := uploads.StoreImage(r, upload, "white-label")
			if err != nil {
				return err
			}
			stored = append(stored, storedImage{old, path})
			*dst = &path
			return nil
		}
		if strings.TrimSpace(text) != "" {
			set(dst, text)
		}
		return nil
	}
	cleanupNew := func() {
		for _, s := range stored {
			uploads.DeleteImage(r, s.newPath)
		}
	}
	if err := applyImage(&user.WhiteLabelLogo, form.Logo, form.LogoFile); err != nil {
		cleanupNew()
		return web.Fail(err)
	}
	if err := applyImage(&user.WhiteLabelFavicon, form.Favicon, form.FaviconFile); err != nil {
		cleanupNew()
		return web.Fail(err)
	}
	if err := model.Save(r, user); err != nil {
		cleanupNew()
		return web.Fail(err)
	}
	for _, s := range stored {
		if s.oldPath != "" && s.oldPath != s.newPath {
			uploads.DeleteImage(r, s.oldPath)
		}
	}
	inertia.Flash(r, "toast", "White-label settings saved.")
	return web.Back()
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
	case "this_month":
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()),
			day.AddDate(0, 0, 1)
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

// ProfitLossExport downloads profit credits as CSV (PHP profit-loss export).
func ProfitLossExport(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ResellerOnly()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	q := r.URL.Query()
	from, to := periodRange(q.Get("preset"), q.Get("from_date"), q.Get("to_date"))
	credits, err := model.Query[models.Transaction]().
		WhereEq("user_id", user.ID).WhereEq("type", "reseller_profit").
		WhereBetween("created_at", from, to).Latest().Latest("id").Limit(5000).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	var b strings.Builder
	b.WriteString("id,created_at,amount_paisa,balance_after_paisa,reference\n")
	for _, c := range credits {
		ref := ""
		if c.Reference != nil {
			ref = *c.Reference
		}
		b.WriteString(strconv.FormatInt(c.ID, 10) + "," + c.CreatedAt.Format(time.RFC3339) + "," +
			strconv.FormatInt(c.AmountPaisa, 10) + "," + strconv.FormatInt(c.BalanceAfterPaisa, 10) + "," + ref + "\n")
	}
	return web.Attachment("profit-loss.csv", strings.NewReader(b.String()))
}

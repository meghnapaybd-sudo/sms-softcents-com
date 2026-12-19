package senderips

import (
	"net"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type IPForm struct {
	IPAddress string `json:"ip_address"`
	Note      string `json:"note"`
}

func (f *IPForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IPAddress, rule.Required, rule.Max(45)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

// currentIP is the detected client IP shown in the PHP whitelist
// banner (first X-Forwarded-For hop behind the panel proxy, else the
// socket peer) — same resolution the API whitelist check uses.
func currentIP(r *web.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters, err := r.Query[struct {
		Search string `json:"search"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.SenderIP]().WhereEq("user_id", user.ID)
	if s := strings.TrimSpace(filters.Search); s != "" {
		pattern := "%" + s + "%"
		q = q.WhereGroup(func(q *model.Builder[models.SenderIP]) *model.Builder[models.SenderIP] {
			return q.WhereLike("ip_address", pattern, false).OrWhereLike("note", pattern, false)
		})
	}
	ips, err := q.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	// Mode mirrors the API check: no active whitelist row = unrestricted.
	active, err := model.Query[models.SenderIP]().
		WhereEq("user_id", user.ID).WhereEq("status", true).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	mode := "unrestricted"
	if active > 0 {
		mode = "enforced"
	}
	return inertia.Render("SenderIps", inertia.Props{
		"ips": ips, "search": filters.Search,
		"current_ip": currentIP(r), "mode": mode,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[IPForm]()
	if err != nil {
		return web.Fail(err)
	}
	ip := strings.TrimSpace(form.IPAddress)
	if ip != "*" && net.ParseIP(ip) == nil {
		if _, _, err := net.ParseCIDR(ip); err != nil {
			return web.Back().WithError("ip_address", "Enter a valid IP address.")
		}
	}
	// One whitelist row per user+IP; re-adding reactivates it.
	existing, err := model.Query[models.SenderIP]().
		WhereEq("user_id", user.ID).WhereEq("ip_address", ip).First(r)
	if err == nil {
		existing.Status = true
		existing.Note = &form.Note
		if err := model.Save(r, &existing); err != nil {
			return web.Fail(err)
		}
	} else {
		row := models.SenderIP{UserID: user.ID, IPAddress: ip, Note: &form.Note, Status: true}
		if err := model.Create(r, &row); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "IP has been added to the whitelist.")
	return web.Back()
}

func ToggleStatus(r *web.Request) *web.Response {
	row, err := ownIP(r)
	if err != nil {
		return web.Fail(err)
	}
	row.Status = !row.Status
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "IP status has been changed.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	row, err := ownIP(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "IP has been deleted.")
	return web.Back()
}

func ownIP(r *web.Request) (models.SenderIP, error) {
	user := models.CurrentUser(r)
	return model.Query[models.SenderIP]().
		WhereEq("id", r.PathValue("ip")).
		WhereEq("user_id", user.ID).
		First(r)
}

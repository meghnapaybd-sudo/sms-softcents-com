package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	return render(r, "Home")
}

func Pricing(r *web.Request) *web.Response {
	return render(r, "Pricing")
}

func render(r *web.Request, page string) *web.Response {
	packages, err := model.Query[models.Package]().
		WhereEq("active", true).
		OrderBy("price_paisa").
		OrderBy("id").
		Paginate(r, r.Page(12))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render(page, inertia.Props{
		"packages": packages,
		"rates":    services.From(r).Rates,
	})
}

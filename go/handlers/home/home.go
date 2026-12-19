package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/currency"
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
	// Display-only conversion: the signed-in user's currency
	// preference, else the default currency (guests get default).
	// Package price_paisa / rates stay BDT paisa.
	conv, err := currency.Resolve(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	packageDisplays := make(map[int64]string, len(packages.Items()))
	for _, pkg := range packages.Items() {
		packageDisplays[pkg.ID] = conv.FormatPaisa(pkg.PricePaisa)
	}
	rates := services.From(r).Rates
	// Old PHP homepage content: manage-pages headings/images + CMS
	// services/FAQs/testimonials (web/index.blade.php sections).
	pageData, _ := models.GetOptionMap(r, models.OptionManagePages)
	cms := func(kind string) []models.CMSItem {
		items, err := model.Query[models.CMSItem]().
			WhereEq("type", kind).WhereEq("status", true).
			OrderBy("sort_order").OrderBy("id").Get(r)
		if err != nil {
			return nil
		}
		return items
	}
	return inertia.Render(page, inertia.Props{
		"page_data":    pageData,
		"services":     cms("service"),
		"faqs":         cms("faq"),
		"testimonials": cms("testimonial"),
		"packages":               packages,
		"rates":                  rates,
		"currency":               conv.Target,
		"package_price_displays": packageDisplays,
		"rates_display": map[string]string{
			"masking":     conv.FormatPaisa(rates.MaskingPaisa),
			"non_masking": conv.FormatPaisa(rates.NonMaskingPaisa),
		},
	})
}

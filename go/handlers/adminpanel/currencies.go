package adminpanel

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// ---------- Admin currencies (PHP Admin\SoftcentsCurrencyController) ----------

type currencyFilters struct {
	Search string `json:"search"`
}

// Currencies lists currencies default-first (PHP index order),
// searchable by name/code/symbol.
func Currencies(r *web.Request) *web.Response {
	filters, err := r.Query[currencyFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.Currency]()
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Currency]) *model.Builder[models.Currency] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("code", pattern, false).
				OrWhereLike("symbol", pattern, false)
		})
	}
	currencies, err := query.OrderByDesc("is_default").OrderByDesc("status").
		Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminCurrencies", inertia.Props{
		"currencies": currencies, "search": filters.Search,
	})
}

type currencyForm struct {
	Name      string  `json:"name"`
	Code      string  `json:"code"`
	Rate      float64 `json:"rate"`
	Symbol    string  `json:"symbol"`
	Position  string  `json:"position"`
	Status    bool    `json:"status"`
	IsDefault bool    `json:"is_default"`
}

func (f *currencyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Code, rule.Required, rule.Max(10)),
		rule.Field(&f.Symbol, rule.Max(10)),
		rule.Field(&f.Position, rule.Max(10)),
	)
}

func (f *currencyForm) validate(r *web.Request, excludeID int64) *web.Response {
	if f.Rate < 0 {
		return web.Back().WithError("rate", "Rate cannot be negative.")
	}
	if pos := strings.ToLower(strings.TrimSpace(f.Position)); pos != "" && pos != "left" && pos != "right" {
		return web.Back().WithError("position", "Position must be left or right.")
	}
	for _, field := range []struct{ column, value string }{
		{"name", strings.TrimSpace(f.Name)},
		{"code", strings.ToUpper(strings.TrimSpace(f.Code))},
	} {
		query := model.Query[models.Currency]().WhereEq(field.column, field.value)
		if excludeID > 0 {
			query = query.Where("id", "!=", excludeID)
		}
		exists, err := query.Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if exists {
			return web.Back().WithError(field.column, "This "+field.column+" already exists.")
		}
	}
	return nil
}

func (f *currencyForm) apply(row *models.Currency) {
	row.Name = strings.TrimSpace(f.Name)
	row.Code = strings.ToUpper(strings.TrimSpace(f.Code))
	row.Rate = f.Rate
	row.Status = f.Status
	if symbol := strings.TrimSpace(f.Symbol); symbol != "" {
		row.Symbol = &symbol
	} else {
		row.Symbol = nil
	}
	if pos := strings.ToLower(strings.TrimSpace(f.Position)); pos != "" {
		row.Position = &pos
	} else {
		row.Position = nil
	}
}

func CurrencyStore(r *web.Request) *web.Response {
	form, err := r.Validate[currencyForm]()
	if err != nil {
		return web.Fail(err)
	}
	if fail := form.validate(r, 0); fail != nil {
		return fail
	}
	row := models.Currency{}
	form.apply(&row)
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	if form.IsDefault {
		if err := setDefaultCurrency(r, row.ID); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "Currency created.")
	return web.Back()
}

func CurrencyUpdate(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.Currency](r, "currency")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[currencyForm]()
	if err != nil {
		return web.Fail(err)
	}
	if fail := form.validate(r, row.ID); fail != nil {
		return fail
	}
	form.apply(&row)
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	if form.IsDefault {
		if err := setDefaultCurrency(r, row.ID); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "Currency updated.")
	return web.Back()
}

func CurrencyDestroy(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.Currency](r, "currency")
	if err != nil {
		return web.Fail(err)
	}
	if row.IsDefault {
		return web.Back().WithError("currency", "The default currency cannot be deleted; set another currency as default first.")
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Currency deleted.")
	return web.Back()
}

// CurrencyDefault is PHP currencies/default/{id}: exactly one default.
func CurrencyDefault(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.Currency](r, "currency")
	if err != nil {
		return web.Fail(err)
	}
	if err := setDefaultCurrency(r, row.ID); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "message": "Default currency activated successfully"})
	}
	inertia.Flash(r, "toast", "Default currency set: "+row.Code)
	return web.Back()
}

func setDefaultCurrency(r *web.Request, id int64) error {
	if _, err := model.Query[models.Currency]().Where("id", "!=", id).
		Update(r, db.Values{"is_default": false}); err != nil {
		return err
	}
	_, err := model.Query[models.Currency]().WhereEq("id", id).
		Update(r, db.Values{"is_default": true})
	return err
}

// ---------- Admin gateway types (PHP Admin\GatewayTypeController) ----------

// GatewayTypes lists gateway families with their input definitions.
func GatewayTypes(r *web.Request) *web.Response {
	filters, err := r.Query[struct {
		Search string `json:"search"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.GatewayType]()
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.GatewayType]) *model.Builder[models.GatewayType] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("driver", pattern, false)
		})
	}
	types, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminGatewayTypes", inertia.Props{
		"types": types, "search": filters.Search,
	})
}

type gatewayTypeForm struct {
	Name      string `json:"name"`
	Inputs    string `json:"inputs"`
	Namespace string `json:"namespace"`
	Driver    string `json:"driver"`
	Status    bool   `json:"status"`
}

func (f *gatewayTypeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Inputs, rule.Max(50000)),
		rule.Field(&f.Namespace, rule.Max(255)),
		rule.Field(&f.Driver, rule.Max(100)),
	)
}

func (f *gatewayTypeForm) apply(row *models.GatewayType) {
	row.Name = strings.TrimSpace(f.Name)
	row.Inputs = strings.TrimSpace(f.Inputs)
	row.Status = f.Status
	if ns := strings.TrimSpace(f.Namespace); ns != "" {
		row.Namespace = &ns
	} else {
		row.Namespace = nil
	}
	if driver := strings.ToLower(strings.TrimSpace(f.Driver)); driver != "" {
		row.Driver = &driver
	} else {
		row.Driver = nil
	}
}

func GatewayTypeStore(r *web.Request) *web.Response {
	form, err := r.Validate[gatewayTypeForm]()
	if err != nil {
		return web.Fail(err)
	}
	row := models.GatewayType{}
	form.apply(&row)
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Gateway type created.")
	return web.Back()
}

func GatewayTypeUpdate(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.GatewayType](r, "type")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[gatewayTypeForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.apply(&row)
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Gateway type updated.")
	return web.Back()
}

func GatewayTypeDestroy(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.GatewayType](r, "type")
	if err != nil {
		return web.Fail(err)
	}
	// sms_gateways.type_id is null-on-delete.
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Gateway type deleted.")
	return web.Back()
}

func GatewayTypeDeleteAll(r *web.Request) *web.Response {
	form, err := r.Validate[idsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.IDs) == 0 {
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"success": false, "message": "No items selected."}).
				WithStatus(http.StatusBadRequest)
		}
		return web.Back().WithError("ids", "No gateway type selected.")
	}
	if _, err := model.Query[models.GatewayType]().WhereIn("id", form.IDs).Delete(r); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "message": "Selected gateway types removed successfully."})
	}
	inertia.Flash(r, "toast", "Selected gateway types deleted.")
	return web.Back()
}

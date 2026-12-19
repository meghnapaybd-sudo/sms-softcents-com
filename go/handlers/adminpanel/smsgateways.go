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
	"app/services"
)

// ---------- Admin SMS gateways (PHP Admin\SmsGatewayController) ----------
//
// sms_gateways rows drive per-sender gateway selection
// (services.ResolveGatewayForSender). Params hold non-secret config
// plus "env:VAR_NAME" references for credentials; literal secret
// values are rejected on save and blanked on display, so credential
// values never reach the DB or the frontend.

var smsGatewayDrivers = []string{"anbernet", "whiteinfobd", "sys", "panel", "twilio"}

type smsGatewayRow struct {
	models.SmsGateway
	ParamsSanitized string `json:"params_sanitized"`
	SenderCount     int64  `json:"sender_count"`
}

// SmsGateways lists gateway rows in selection order (priority, id),
// with gateway types and sender IDs for the assign-gateway form.
func SmsGateways(r *web.Request) *web.Response {
	rows, err := model.Query[models.SmsGateway]().
		OrderBy("priority").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	gateways := make([]smsGatewayRow, 0, len(rows))
	for _, row := range rows {
		count, err := model.Query[models.SenderID]().WhereEq("gateway_id", row.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		gateways = append(gateways, smsGatewayRow{
			SmsGateway:      row,
			ParamsSanitized: services.SanitizeGatewayParams(derefStr(row.Params)),
			SenderCount:     int64(count),
		})
	}
	types, err := model.Query[models.GatewayType]().
		WhereEq("status", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	senders, err := model.Query[models.SenderID]().With("user").
		OrderBy("name").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminSmsGateways", inertia.Props{
		"gateways":     gateways,
		"types":        types,
		"senders":      senders,
		"drivers":      smsGatewayDrivers,
		"gateway_name": services.From(r).GatewayName,
	})
}

type smsGatewayForm struct {
	Name                string `json:"name"`
	TypeID              *int64 `json:"type_id"`
	Driver              string `json:"driver"`
	Namespace           string `json:"namespace"`
	Priority            int64  `json:"priority"`
	Status              bool   `json:"status"`
	Params              string `json:"params"`
	MaskingRatePaisa    int64  `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64  `json:"non_masking_rate_paisa"`
}

func (f *smsGatewayForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Driver, rule.Required, rule.Max(50)),
		rule.Field(&f.Namespace, rule.Max(255)),
		rule.Field(&f.Params, rule.Max(20000)),
	)
}

func (f *smsGatewayForm) validate(r *web.Request, excludeID int64) (string, *web.Response) {
	driver := strings.ToLower(strings.TrimSpace(f.Driver))
	known := false
	for _, d := range smsGatewayDrivers {
		if d == driver {
			known = true
		}
	}
	if !known {
		return "", web.Back().WithError("driver", "Unknown driver. Select one: "+strings.Join(smsGatewayDrivers, ", "))
	}
	if f.MaskingRatePaisa < 0 || f.NonMaskingRatePaisa < 0 {
		return "", web.Back().WithError("masking_rate_paisa", "Rate cannot be negative.")
	}
	if err := services.ValidateGatewayParams(f.Params); err != nil {
		return "", web.Back().WithError("params", err.Error())
	}
	if f.TypeID != nil && *f.TypeID > 0 {
		if _, err := model.Find[models.GatewayType](r, *f.TypeID); err != nil {
			return "", web.Back().WithError("type_id", "Gateway type not found.")
		}
	}
	// PHP smsgateways.name is unique.
	query := model.Query[models.SmsGateway]().WhereEq("name", strings.TrimSpace(f.Name))
	if excludeID > 0 {
		query = query.Where("id", "!=", excludeID)
	}
	exists, err := query.Exists(r)
	if err != nil {
		return "", web.Fail(err)
	}
	if exists {
		return "", web.Back().WithError("name", "A gateway with this name already exists.")
	}
	return driver, nil
}

func (f *smsGatewayForm) apply(row *models.SmsGateway, driver string) {
	row.Name = strings.TrimSpace(f.Name)
	row.Driver = driver
	row.Priority = f.Priority
	row.Status = f.Status
	row.MaskingRatePaisa = f.MaskingRatePaisa
	row.NonMaskingRatePaisa = f.NonMaskingRatePaisa
	if f.TypeID != nil && *f.TypeID > 0 {
		row.TypeID = f.TypeID
	} else {
		row.TypeID = nil
	}
	if ns := strings.TrimSpace(f.Namespace); ns != "" {
		row.Namespace = &ns
	} else {
		row.Namespace = nil
	}
	// Empty params on update keeps the stored config; a submitted
	// value replaces it (already validated env:-only for secrets).
	if strings.TrimSpace(f.Params) != "" {
		params := strings.TrimSpace(f.Params)
		row.Params = &params
	}
}

func SmsGatewayStore(r *web.Request) *web.Response {
	form, err := r.Validate[smsGatewayForm]()
	if err != nil {
		return web.Fail(err)
	}
	driver, fail := form.validate(r, 0)
	if fail != nil {
		return fail
	}
	row := models.SmsGateway{}
	form.apply(&row, driver)
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "SMS gateway created.")
	return web.Back()
}

func SmsGatewayUpdate(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.SmsGateway](r, "gateway")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[smsGatewayForm]()
	if err != nil {
		return web.Fail(err)
	}
	driver, fail := form.validate(r, row.ID)
	if fail != nil {
		return fail
	}
	form.apply(&row, driver)
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "SMS gateway updated.")
	return web.Back()
}

func SmsGatewayDestroy(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.SmsGateway](r, "gateway")
	if err != nil {
		return web.Fail(err)
	}
	// sender_ids.gateway_id / messages.gateway_id are null-on-delete.
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "SMS gateway deleted.")
	return web.Back()
}

func SmsGatewayDeleteAll(r *web.Request) *web.Response {
	form, err := r.Validate[idsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.IDs) == 0 {
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"success": false, "message": "No items selected."}).
				WithStatus(http.StatusBadRequest)
		}
		return web.Back().WithError("ids", "No gateway selected.")
	}
	if _, err := model.Query[models.SmsGateway]().WhereIn("id", form.IDs).Delete(r); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "message": "Selected gateways removed successfully."})
	}
	inertia.Flash(r, "toast", "Selected gateways deleted.")
	return web.Back()
}

// SmsGatewayToggleStatus flips a gateway active/inactive (selection
// only considers active rows).
func SmsGatewayToggleStatus(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.SmsGateway](r, "gateway")
	if err != nil {
		return web.Fail(err)
	}
	row.Status = !row.Status
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "status": row.Status})
	}
	inertia.Flash(r, "toast", "Gateway status changed.")
	return web.Back()
}

// SmsGatewayBalance is the PHP sms-gateways/{id}/balance check:
// read-only provider balance for one row. Under the mock gateway it
// reports the mock result locally (no network); a real driver that is
// not live-enabled/configured fails closed with 503. The result is
// recorded on the row (last_balance_*), like the hourly poller.
func SmsGatewayBalance(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.SmsGateway](r, "gateway")
	if err != nil {
		return web.Fail(err)
	}
	return gatewayBalanceJSON(r, row)
}

// SmsGatewayAllBalances is PHP sms-gateways/balances/all.
func SmsGatewayAllBalances(r *web.Request) *web.Response {
	rows, err := model.Query[models.SmsGateway]().
		OrderBy("priority").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	results := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		results = append(results, gatewayBalanceResult(r, row))
	}
	return web.JSON(map[string]any{"success": true, "data": results})
}

func gatewayBalanceJSON(r *web.Request, row models.SmsGateway) *web.Response {
	result := gatewayBalanceResult(r, row)
	status := http.StatusOK
	if result["success"] != true {
		status = http.StatusServiceUnavailable
	}
	return web.JSON(result).WithStatus(status)
}

func gatewayBalanceResult(r *web.Request, row models.SmsGateway) map[string]any {
	sel := services.From(r).ResolveGatewayRow(row)
	if sel.GatewayID == nil {
		// Mock selection: still record the (local, no-network) result
		// against this row so the admin list shows it was checked.
		sel.GatewayID = &row.ID
	}
	result, err := services.PollGatewayBalance(r, sel)
	out := map[string]any{
		"gateway_id": row.ID,
		"name":       row.Name,
		"driver":     sel.Driver,
		"source":     sel.Source,
	}
	if err != nil {
		out["success"] = false
		out["message"] = err.Error()
		return out
	}
	out["success"] = result.Success
	out["formatted"] = result.Formatted
	out["currency"] = result.Currency
	out["message"] = result.Message
	if result.BalanceTaka != nil {
		out["balance_taka"] = *result.BalanceTaka
	}
	return out
}

type assignGatewayForm struct {
	IDs       []int64 `json:"ids"`
	SenderID  *int64  `json:"sender_id"`
	GatewayID *int64  `json:"gateway_id"` // nil or 0 = unassign (PHP)
}

func (f *assignGatewayForm) Rules() validation.Rules { return validation.For(f) }

// SenderAssignGateway is PHP senderids/assign-gateway: point the
// selected sender IDs at one sms_gateways row (0/null clears it, so
// sends fall back to the default gateway selection).
func SenderAssignGateway(r *web.Request) *web.Response {
	form, err := r.Validate[assignGatewayForm]()
	if err != nil {
		return web.Fail(err)
	}
	ids := form.IDs
	if form.SenderID != nil && *form.SenderID > 0 {
		ids = append(ids, *form.SenderID)
	}
	if len(ids) == 0 {
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"success": false, "error": "No sender IDs selected."}).
				WithStatus(http.StatusUnprocessableEntity)
		}
		return web.Back().WithError("ids", "No Sender ID selected.")
	}
	var gatewayID any
	gatewayName := "Unassigned"
	if form.GatewayID != nil && *form.GatewayID > 0 {
		row, err := model.Find[models.SmsGateway](r, *form.GatewayID)
		if err != nil {
			if r.ExpectsJSON() {
				return web.JSON(map[string]any{"success": false, "error": "Invalid gateway selected"}).
					WithStatus(http.StatusUnprocessableEntity)
			}
			return web.Back().WithError("gateway_id", "Gateway not found.")
		}
		gatewayID = row.ID
		gatewayName = row.Name
	}
	updated, err := model.Query[models.SenderID]().WhereIn("id", ids).
		Update(r, db.Values{"gateway_id": gatewayID})
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true,
			"message": "Sender IDs assigned to " + gatewayName + " successfully.",
			"count":   updated,
			"gateway": gatewayName,
		})
	}
	inertia.Flash(r, "toast", "Sender ID gateway assigned: "+gatewayName)
	return web.Back()
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

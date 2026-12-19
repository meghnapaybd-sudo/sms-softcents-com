package api

// WHMCS provisioning API (PHP WhmcsProvisioningController parity).
// Operator auth: Bearer token = an admin/SP user's API key (hashed lookup,
// same store as the SMS API). SP operators only manage their downline;
// admin/superadmin targets are never modifiable. Credit is idempotent by
// reference. No real money moves: credits are balance ledger entries.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func whmcsErr(status int, msg string) *web.Response {
	return web.JSON(map[string]any{"status": "error", "message": msg}).WithStatus(status)
}

func whmcsOK(extra map[string]any) *web.Response {
	body := map[string]any{"status": "success"}
	for k, v := range extra {
		body[k] = v
	}
	return web.JSON(body)
}

// whmcsOperator resolves the Bearer API key to an admin/SP operator.
func whmcsOperator(r *web.Request) (*models.User, *web.Response) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, whmcsErr(http.StatusUnauthorized, "Unauthenticated.")
	}
	key, err := apiKeyLookup(r, plain)
	if err != nil {
		return nil, whmcsErr(http.StatusUnauthorized, "Unauthenticated.")
	}
	user, err := model.Find[models.User](r, key.UserID)
	if err != nil {
		return nil, whmcsErr(http.StatusUnauthorized, "Unauthenticated.")
	}
	// PHP authorizeOperator: superadmin or SP; suspended always refused,
	// SP must additionally be active (superadmin pending is allowed).
	if user.Role != models.RoleSuperAdmin && user.Role != models.RoleAdmin && user.Role != models.RoleSP {
		return nil, whmcsErr(http.StatusForbidden, "Operator role not allowed.")
	}
	if user.Status == "suspend" || user.Status == "suspended" ||
		(user.Role == models.RoleSP && user.Status != "" && user.Status != "active") {
		return nil, whmcsErr(http.StatusForbidden, "Operator account suspended.")
	}
	if !ipAllowed(r, user.ID) {
		return nil, web.JSON(map[string]any{
			"status": "error", "code": 2003,
			"message": "Your IP address is not whitelisted for API access.",
		}).WithStatus(http.StatusForbidden)
	}
	return &user, nil
}

func whmcsBody(r *web.Request) map[string]any {
	body := map[string]any{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	if len(body) == 0 {
		_ = r.ParseForm()
		for k, v := range r.Form {
			if len(v) > 0 {
				body[k] = v[0]
			}
		}
	}
	return body
}

func strField(b map[string]any, name string) string {
	switch v := b[name].(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}

func intField(b map[string]any, name string) int64 {
	switch v := b[name].(type) {
	case float64:
		return int64(v)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n
	}
	return 0
}

// paisaField reads a taka amount (WHMCS speaks taka) into paisa.
func paisaField(b map[string]any, name string) int64 {
	switch v := b[name].(type) {
	case float64:
		return int64(v*100 + 0.5)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return int64(f*100 + 0.5)
	}
	return 0
}

func boolField(b map[string]any, name string) bool {
	switch v := b[name].(type) {
	case bool:
		return v
	case string:
		return v == "true" || v == "1"
	case float64:
		return v != 0
	}
	return false
}

func userPayload(ctx context.Context, u models.User) map[string]any {
	senders, _ := model.Query[models.SenderID]().
		WhereEq("user_id", u.ID).WhereEq("status", "approved").Get(ctx)
	senderList := make([]map[string]any, 0, len(senders))
	for _, s := range senders {
		senderList = append(senderList, map[string]any{
			"id": s.ID, "sender": s.Name, "type": map[bool]string{true: "masking", false: "non-masking"}[s.Masking],
			"is_default": false,
		})
	}
	var plan any
	if u.PlanID != nil {
		if p, err := model.Find[models.Plan](ctx, *u.PlanID); err == nil {
			plan = map[string]any{"id": p.ID, "title": p.Title, "duration": p.Duration,
				"masking_rate":     float64(p.MaskingRatePaisa) / 100,
				"non_masking_rate": float64(p.NonMaskingRatePaisa) / 100}
		}
	}
	username, company, clientID := "", "", ""
	if u.Username != nil {
		username = *u.Username
	}
	if u.CompanyName != nil {
		company = *u.CompanyName
	}
	if u.ClientID != nil {
		clientID = *u.ClientID
	}
	phone := ""
	if u.Phone != nil {
		phone = *u.Phone
	}
	return map[string]any{
		"id": u.ID, "name": u.Name, "username": username, "email": u.Email,
		"phone": phone, "company_name": company, "role": string(u.Role),
		"status": u.Status, "balance": float64(u.BalancePaisa) / 100,
		"masking_rate":     float64(u.MaskingRatePaisa) / 100,
		"non_masking_rate": float64(u.NonMaskingRatePaisa) / 100,
		"allow_api":        u.AllowAPI, "client_id": clientID,
		"plan_id": u.PlanID, "plan": plan, "senderids": senderList,
		"parent_id": u.ParentID, "portal_host": "sms.softcents.com",
		"created_at": u.CreatedAt,
	}
}

// whmcsTarget loads a target account and enforces operator scope.
func whmcsTarget(r *web.Request, operator *models.User) (models.User, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("userId"), 10, 64)
	if err != nil {
		return models.User{}, whmcsErr(http.StatusNotFound, "Account not found.")
	}
	target, err := model.Find[models.User](r, id)
	if err != nil {
		return models.User{}, whmcsErr(http.StatusNotFound, "Account not found.")
	}
	if target.IsAdmin() {
		return models.User{}, whmcsErr(http.StatusForbidden, "Admin accounts cannot be modified.")
	}
	if operator.Role == models.RoleSP {
		// SP manages direct children and SSPs' customers.
		allowed := target.ParentID != nil && *target.ParentID == operator.ID
		if !allowed && target.ParentID != nil {
			if parent, perr := model.Find[models.User](r, *target.ParentID); perr == nil {
				allowed = parent.ParentID != nil && *parent.ParentID == operator.ID
			}
		}
		if !allowed {
			return models.User{}, whmcsErr(http.StatusForbidden, "Account is outside your downline.")
		}
	}
	return target, nil
}

func WhmcsPing(r *web.Request) *web.Response {
	operator, resp := whmcsOperator(r)
	if resp != nil {
		return resp
	}
	plans, _ := model.Query[models.Plan]().WhereEq("status", true).Count(r)
	senders, _ := model.Query[models.SenderID]().WhereEq("status", "approved").Count(r)
	gateways, _ := model.Query[models.PaymentGateway]().WhereEq("status", true).Count(r)
	return whmcsOK(map[string]any{
		"platform": "sms.softcents.com",
		"operator": map[string]any{"id": operator.ID, "name": operator.Name,
			"email": operator.Email, "role": string(operator.Role),
			"balance": float64(operator.BalancePaisa) / 100},
		"plans_count": plans, "senderids_count": senders, "gateways_count": gateways,
	})
}

func WhmcsResources(r *web.Request) *web.Response {
	operator, resp := whmcsOperator(r)
	if resp != nil {
		return resp
	}
	plans, _ := model.Query[models.Plan]().WhereEq("status", true).Get(r)
	planList := make([]map[string]any, 0, len(plans))
	for _, p := range plans {
		planList = append(planList, map[string]any{
			"id": p.ID, "title": p.Title, "price": float64(p.PricePaisa) / 100,
			"duration": p.Duration, "masking_rate": float64(p.MaskingRatePaisa) / 100,
			"non_masking_rate": float64(p.NonMaskingRatePaisa) / 100,
			"total_sms":        p.TotalSMS, "allow_api": p.AllowAPI,
		})
	}
	senders, _ := model.Query[models.SenderID]().WhereEq("status", "approved").Get(r)
	senderList := make([]map[string]any, 0, len(senders))
	for _, s := range senders {
		senderList = append(senderList, map[string]any{
			"id": s.ID, "sender": s.Name,
			"type":    map[bool]string{true: "masking", false: "non-masking"}[s.Masking],
			"is_pool": operator.Role == models.RoleAdmin && s.UserID == operator.ID,
		})
	}
	gateways, _ := model.Query[models.PaymentGateway]().WhereEq("status", true).Get(r)
	gwList := make([]map[string]any, 0, len(gateways))
	for _, g := range gateways {
		gwList = append(gwList, map[string]any{"id": g.ID, "name": g.Name, "driver": g.Driver})
	}
	types := []string{"user", "ssp"}
	if operator.Role == models.RoleAdmin {
		types = []string{"user", "sp", "ssp"}
	}
	return whmcsOK(map[string]any{
		"plans": planList, "senderids": senderList, "gateways": gwList,
		"account_types": types,
	})
}

func WhmcsLookup(r *web.Request) *web.Response {
	operator, resp := whmcsOperator(r)
	if resp != nil {
		return resp
	}
	q := r.URL.Query()
	email, username := q.Get("email"), q.Get("username")
	if email == "" && username == "" {
		return whmcsErr(http.StatusUnprocessableEntity, "email or username is required.")
	}
	query := model.Query[models.User]()
	if email != "" {
		query = query.WhereEq("email", email)
	} else {
		query = query.WhereEq("username", username)
	}
	target, err := query.First(r)
	if err != nil {
		return whmcsErr(http.StatusNotFound, "Account not found.")
	}
	// Reuse scope guard by checking role/downline.
	if target.IsAdmin() {
		return whmcsErr(http.StatusForbidden, "Admin accounts cannot be modified.")
	}
	if operator.Role == models.RoleSP {
		allowed := target.ParentID != nil && *target.ParentID == operator.ID
		if !allowed && target.ParentID != nil {
			if parent, perr := model.Find[models.User](r, *target.ParentID); perr == nil {
				allowed = parent.ParentID != nil && *parent.ParentID == operator.ID
			}
		}
		if !allowed {
			return whmcsErr(http.StatusForbidden, "Account is outside your downline.")
		}
	}
	return whmcsOK(map[string]any{"user": userPayload(r, target)})
}

func randomSecret() string {
	raw := make([]byte, 16)
	_, _ = rand.Read(raw)
	return hex.EncodeToString(raw)
}

// assignSenders clones pool sender templates to the user (shared) or moves
// them (exclusive), per PHP sender_mode.
func assignSenders(ctx context.Context, operator *models.User, target *models.User, ids []int64, exclusive bool) {
	for _, id := range ids {
		row, err := model.Find[models.SenderID](ctx, id)
		if err != nil || row.Status != "approved" {
			continue
		}
		if exclusive {
			row.UserID = target.ID
			_ = model.Save(ctx, &row)
			continue
		}
		exists, _ := model.Query[models.SenderID]().
			WhereEq("user_id", target.ID).WhereEq("name", row.Name).Exists(ctx)
		if !exists {
			clone := models.SenderID{UserID: target.ID, Name: row.Name, Masking: row.Masking, Status: "approved"}
			_ = model.Create(ctx, &clone)
		}
	}
}

func senderIDsFromBody(b map[string]any) []int64 {
	raw, ok := b["sender_ids"].([]any)
	if !ok {
		return nil
	}
	ids := make([]int64, 0, len(raw))
	for _, v := range raw {
		switch n := v.(type) {
		case float64:
			ids = append(ids, int64(n))
		case string:
			if id, err := strconv.ParseInt(n, 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// applyCredit credits target (debiting an SP operator) idempotently.
func applyCredit(ctx context.Context, operator, target *models.User, amountPaisa int64, reference, description string) (map[string]any, error) {
	ref := fmt.Sprintf("whmcs_%d_%s", operator.ID, reference)
	if reference != "" {
		if existing, err := model.Query[models.Recharge]().WhereEq("whmcs_reference", ref).First(ctx); err == nil {
			fresh, _ := model.Find[models.User](ctx, target.ID)
			return map[string]any{"credited": false, "idempotent": true,
				"recharge_id": existing.ID, "invoice_no": existing.InvoiceNo,
				"amount":  float64(existing.AmountPaisa) / 100,
				"balance": float64(fresh.BalancePaisa) / 100}, nil
		}
	}
	var credit map[string]any
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if operator.Role == models.RoleSP {
			opBal, err := db.Table("users").WhereEq("id", operator.ID).LockForUpdate().Value[int64](ctx, "balance_paisa")
			if err != nil {
				return err
			}
			if opBal < amountPaisa {
				return fmt.Errorf("insufficient operator balance")
			}
			if _, err := db.Table("users").WhereEq("id", operator.ID).Decrement(ctx, "balance_paisa", amountPaisa); err != nil {
				return err
			}
			ledger := models.Transaction{UserID: operator.ID, Type: "whmcs_credit_debit",
				AmountPaisa: -amountPaisa, BalanceAfterPaisa: opBal - amountPaisa, Reference: &ref}
			if err := model.Create(ctx, &ledger); err != nil {
				return err
			}
		}
		balance, err := db.Table("users").WhereEq("id", target.ID).LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		if _, err := db.Table("users").WhereEq("id", target.ID).Increment(ctx, "balance_paisa", amountPaisa); err != nil {
			return err
		}
		invoice := fmt.Sprintf("RECH-%d-%d", time.Now().Unix(), target.ID)
		notes := description
		recharge := models.Recharge{UserID: target.ID, AmountPaisa: amountPaisa,
			InvoiceNo: invoice, Status: "approved", Notes: &notes}
		if reference != "" {
			recharge.WhmcsReference = &ref
		}
		if operator.Role == models.RoleSP {
			recharge.ResellerID = &operator.ID
		}
		if err := model.Create(ctx, &recharge); err != nil {
			return err
		}
		ledger := models.Transaction{UserID: target.ID, Type: "whmcs_credit",
			AmountPaisa: amountPaisa, BalanceAfterPaisa: balance + amountPaisa, Reference: &ref}
		if err := model.Create(ctx, &ledger); err != nil {
			return err
		}
		credit = map[string]any{"credited": true, "idempotent": false,
			"recharge_id": recharge.ID, "invoice_no": invoice,
			"amount":  float64(amountPaisa) / 100,
			"balance": float64(balance+amountPaisa) / 100}
		return nil
	})
	return credit, err
}

func WhmcsProvision(r *web.Request) *web.Response {
	operator, resp := whmcsOperator(r)
	if resp != nil {
		return resp
	}
	b := whmcsBody(r)
	name, email := strField(b, "name"), strings.ToLower(strField(b, "email"))
	if name == "" || email == "" || !strings.Contains(email, "@") {
		return whmcsErr(http.StatusUnprocessableEntity, "name and a valid email are required.")
	}
	roleName := strField(b, "role")
	if roleName == "" {
		roleName = strField(b, "account_type")
	}
	if roleName == "" || roleName == "user" {
		roleName = "customer"
	}
	role := models.Role(roleName)
	allowed := map[models.Role]bool{models.RoleCustomer: true, models.RoleSSP: true}
	if operator.Role == models.RoleAdmin {
		allowed[models.RoleSP] = true
	}
	if !allowed[role] {
		return whmcsErr(http.StatusUnprocessableEntity, "role not allowed for this operator.")
	}
	var plan *models.Plan
	if planID := intField(b, "plan_id"); planID > 0 {
		p, err := model.Find[models.Plan](r, planID)
		if err != nil {
			return whmcsErr(http.StatusUnprocessableEntity, "Unknown plan.")
		}
		plan = &p
	}
	password := strField(b, "password")
	if password != "" && (len(password) < 6 || len(password) > 128) {
		return whmcsErr(http.StatusUnprocessableEntity, "password must be 6-128 characters.")
	}
	if password == "" {
		password = randomSecret()[:16]
	}
	existing, err := model.Query[models.User]().WhereEq("email", email).First(r)
	created := err != nil
	var target models.User
	plainSecret := ""
	if !created {
		if strField(b, "existing_user_mode") != "reuse_and_credit" {
			return whmcsErr(http.StatusUnprocessableEntity, "An account with email "+email+" already exists.")
		}
		target = existing
		if target.IsAdmin() {
			return whmcsErr(http.StatusForbidden, "Admin accounts cannot be modified.")
		}
		if boolField(b, "update_password_if_exists") {
			hashed, herr := hash.Make(r, password)
			if herr != nil {
				return web.Fail(herr)
			}
			target.Password = hashed
			_ = model.Save(r, &target)
		}
	} else {
		hashed, herr := hash.Make(r, password)
		if herr != nil {
			return web.Fail(herr)
		}
		plainSecret = randomSecret()
		secretHash := models.HashAPIKey(plainSecret)
		clientID := fmt.Sprintf("%06d", time.Now().Unix()%1000000)
		target = models.User{
			Name: name, Email: email, Role: role, Password: hashed,
			Status: "active", AllowAPI: true,
			ClientID: &clientID, ClientSecretHash: &secretHash,
		}
		if operator.Role == models.RoleSP {
			target.ParentID = &operator.ID
		}
		if v := strField(b, "phone"); v != "" {
			target.Phone = &v
		}
		if v := strField(b, "company_name"); v != "" {
			target.CompanyName = &v
		}
		if v := strField(b, "username"); v != "" {
			target.Username = &v
		}
		if plan != nil {
			target.PlanID = &plan.ID
			target.MaskingRatePaisa = plan.MaskingRatePaisa
			target.NonMaskingRatePaisa = plan.NonMaskingRatePaisa
			target.AllowAPI = plan.AllowAPI
			expire := time.Now().AddDate(10, 0, 0)
			target.WillExpire = &expire
		}
		if v := paisaField(b, "masking_rate"); v > 0 {
			target.MaskingRatePaisa = v
		}
		if v := paisaField(b, "non_masking_rate"); v > 0 {
			target.NonMaskingRatePaisa = v
		}
		if _, present := b["allow_api"]; present {
			target.AllowAPI = boolField(b, "allow_api")
		}
		if err := model.Create(r, &target); err != nil {
			return web.Fail(err)
		}
		if plan != nil {
			expire := time.Now().AddDate(0, 0, 30)
			invoice := fmt.Sprintf("PLAN-%d-%d", time.Now().Unix(), target.ID)
			sub := models.PlanSubscribe{PlanID: plan.ID, UserID: target.ID,
				InvoiceNo: &invoice, PricePaisa: plan.PricePaisa,
				MaskingRatePaisa:    plan.MaskingRatePaisa,
				NonMaskingRatePaisa: plan.NonMaskingRatePaisa,
				TotalSMS:            plan.TotalSMS, Status: "approved", WillExpire: &expire}
			_ = model.Create(r, &sub)
		}
	}
	assignSenders(r, operator, &target, senderIDsFromBody(b), strField(b, "sender_mode") == "exclusive")
	var credit any
	if amount := paisaField(b, "initial_balance"); amount > 0 {
		reference := strField(b, "reference")
		if reference == "" {
			reference = fmt.Sprintf("provision-%d", target.ID)
		}
		c, cerr := applyCredit(r, operator, &target, amount, reference, "WHMCS initial balance")
		if cerr != nil {
			return whmcsErr(http.StatusUnprocessableEntity, cerr.Error())
		}
		credit = c
	}
	fresh, _ := model.Find[models.User](r, target.ID)
	payload := userPayload(r, fresh)
	if plainSecret != "" {
		payload["client_secret"] = plainSecret // shown once; only hash stored
	}
	return whmcsOK(map[string]any{
		"created": created, "message": "Account provisioned.",
		"credit": credit, "user": payload, "portal_url": "/login",
	})
}

func WhmcsShow(r *web.Request) *web.Response {
	operator, resp := whmcsOperator(r)
	if resp != nil {
		return resp
	}
	target, resp := whmcsTarget(r, operator)
	if resp != nil {
		return resp
	}
	return whmcsOK(map[string]any{"user": userPayload(r, target)})
}

func WhmcsCredit(r *web.Request) *web.Response {
	operator, resp := whmcsOperator(r)
	if resp != nil {
		return resp
	}
	target, resp := whmcsTarget(r, operator)
	if resp != nil {
		return resp
	}
	b := whmcsBody(r)
	amount := paisaField(b, "amount")
	if amount < 1 {
		return whmcsErr(http.StatusUnprocessableEntity, "amount must be at least 0.01.")
	}
	credit, err := applyCredit(r, operator, &target, amount,
		strField(b, "reference"), strField(b, "description"))
	if err != nil {
		return whmcsErr(http.StatusUnprocessableEntity, err.Error())
	}
	fresh, _ := model.Find[models.User](r, target.ID)
	return whmcsOK(map[string]any{"message": "Credit applied.", "credit": credit,
		"user": userPayload(r, fresh)})
}

func whmcsSetStatus(status string, allowAPI *bool, note string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		operator, resp := whmcsOperator(r)
		if resp != nil {
			return resp
		}
		target, resp := whmcsTarget(r, operator)
		if resp != nil {
			return resp
		}
		target.Status = status
		if allowAPI != nil {
			target.AllowAPI = *allowAPI
		}
		if note != "" {
			n := note + " " + time.Now().Format("2006-01-02")
			target.Notes = &n
		}
		if err := model.Save(r, &target); err != nil {
			return web.Fail(err)
		}
		return whmcsOK(map[string]any{"message": "Account " + status + ".",
			"user": userPayload(r, target)})
	}
}

func WhmcsSuspend(r *web.Request) *web.Response {
	return whmcsSetStatus("suspend", nil, "Suspended via WHMCS on")(r)
}

func WhmcsUnsuspend(r *web.Request) *web.Response {
	return whmcsSetStatus("active", nil, "")(r)
}

func WhmcsTerminate(r *web.Request) *web.Response {
	no := false
	return whmcsSetStatus("suspend", &no, "Terminated via WHMCS on")(r)
}

func WhmcsPackage(r *web.Request) *web.Response {
	operator, resp := whmcsOperator(r)
	if resp != nil {
		return resp
	}
	target, resp := whmcsTarget(r, operator)
	if resp != nil {
		return resp
	}
	b := whmcsBody(r)
	if planID := intField(b, "plan_id"); planID > 0 {
		plan, err := model.Find[models.Plan](r, planID)
		if err != nil {
			return whmcsErr(http.StatusUnprocessableEntity, "Unknown plan.")
		}
		target.PlanID = &plan.ID
		target.MaskingRatePaisa = plan.MaskingRatePaisa
		target.NonMaskingRatePaisa = plan.NonMaskingRatePaisa
		target.AllowAPI = plan.AllowAPI
	}
	if v := paisaField(b, "masking_rate"); v > 0 {
		target.MaskingRatePaisa = v
	}
	if v := paisaField(b, "non_masking_rate"); v > 0 {
		target.NonMaskingRatePaisa = v
	}
	if _, present := b["allow_api"]; present {
		target.AllowAPI = boolField(b, "allow_api")
	}
	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}
	assignSenders(r, operator, &target, senderIDsFromBody(b), strField(b, "sender_mode") == "exclusive")
	return whmcsOK(map[string]any{"message": "Package updated.", "user": userPayload(r, target)})
}

func WhmcsPassword(r *web.Request) *web.Response {
	operator, resp := whmcsOperator(r)
	if resp != nil {
		return resp
	}
	target, resp := whmcsTarget(r, operator)
	if resp != nil {
		return resp
	}
	password := strField(whmcsBody(r), "password")
	if len(password) < 6 || len(password) > 128 {
		return whmcsErr(http.StatusUnprocessableEntity, "password must be 6-128 characters.")
	}
	hashed, err := hash.Make(r, password)
	if err != nil {
		return web.Fail(err)
	}
	target.Password = hashed
	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}
	return whmcsOK(map[string]any{"message": "Password updated."})
}

// WhmcsSSOToken issues a short-lived signed SSO token for an account the
// operator manages (structure only; portal login consumes it later).
func WhmcsSSOToken(r *web.Request) *web.Response {
	operator, resp := whmcsOperator(r)
	if resp != nil {
		return resp
	}
	b := whmcsBody(r)
	email := strings.ToLower(strField(b, "email"))
	target, err := model.Query[models.User]().WhereEq("email", email).First(r)
	if err != nil {
		return whmcsErr(http.StatusNotFound, "Account not found.")
	}
	if operator.Role == models.RoleSP &&
		(target.ParentID == nil || *target.ParentID != operator.ID) {
		return whmcsErr(http.StatusForbidden, "Account is outside your downline.")
	}
	token := randomSecret()
	expiry := time.Now().Add(5 * time.Minute)
	return whmcsOK(map[string]any{"token": token, "expires_at": expiry,
		"portal_url": "/login"})
}

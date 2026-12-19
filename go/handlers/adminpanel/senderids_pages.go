package adminpanel

// Admin Sender IDs pages (PHP admin/senderids: Manage Senderids,
// Create Senderid, Edit Senderid) as their own pages instead of the
// pending list embedded in the admin dashboard. Approve/reject/delete
// and assign-gateway already exist (handlers/admin, smsgateways.go);
// this file adds the list/create/edit pages, a status endpoint, and
// bulk assign-user. Note: sender_ids.user_id is NOT NULL here, so
// unlike PHP there is no "unused" sender — create/assign always picks
// a customer.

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

type adminSenderFilters struct {
	Search    string `json:"search"`
	Status    string `json:"status"`  // "", pending, approved, rejected
	Masking   string `json:"masking"` // "", "0", "1"
	GatewayID int64  `json:"gateway_id"`
	UserID    int64  `json:"user_id"`
	PerPage   int64  `json:"per_page"` // PHP 20/50/100 select
}

// SenderIDsIndex is Manage Senderids: every sender ID with owner and
// gateway, filterable/searchable, with status counts.
func SenderIDsIndex(r *web.Request) *web.Response {
	filters, err := r.Query[adminSenderFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.SenderID]().With("user")
	switch filters.Status {
	case "pending", "approved", "rejected":
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Masking == "0" || filters.Masking == "1" {
		query = query.WhereEq("masking", filters.Masking == "1")
	}
	if filters.GatewayID > 0 {
		query = query.WhereEq("gateway_id", filters.GatewayID)
	} else if filters.GatewayID < 0 {
		query = query.WhereNull("gateway_id")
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
		query = query.WhereGroup(func(q *model.Builder[models.SenderID]) *model.Builder[models.SenderID] {
			q = q.WhereLike("name", pattern, false)
			if len(ownerIDs) > 0 {
				q = q.OrWhereGroup(func(q *model.Builder[models.SenderID]) *model.Builder[models.SenderID] {
					return q.WhereIn("user_id", ownerIDs)
				})
			}
			return q
		})
	}
	perPage := int(filters.PerPage)
	if perPage != 50 && perPage != 100 {
		perPage = 20
	}
	senders, err := query.Latest().Latest("id").Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	stats := map[string]int64{}
	for _, status := range []string{"pending", "approved", "rejected"} {
		n, err := model.Query[models.SenderID]().WhereEq("status", status).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		stats[status] = int64(n)
	}
	total, err := model.Query[models.SenderID]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	stats["total"] = int64(total)
	gateways, users, err := senderFormOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "senders": senders, "stats": stats})
	}
	return inertia.Render("AdminSenderIds", inertia.Props{
		"senders": senders, "stats": stats, "gateways": gateways, "users": users,
		"search": filters.Search, "status": filters.Status, "masking": filters.Masking,
		"gateway_id": filters.GatewayID, "user_id": filters.UserID,
		"per_page": perPage,
	})
}

// senderFormOptions is the customer + gateway pickers shared by the
// sender list (assign) and create/edit forms. Gateway params/secrets
// are never serialized (models.SmsGateway.Params is json:"-").
func senderFormOptions(r *web.Request) ([]models.SmsGateway, []models.User, error) {
	gateways, err := model.Query[models.SmsGateway]().OrderBy("priority").OrderBy("name").Get(r)
	if err != nil {
		return nil, nil, err
	}
	users, err := model.Query[models.User]().
		WhereEq("status", "active").OrderBy("name").Limit(500).Get(r)
	return gateways, users, err
}

// SenderIDCreatePage is Create Senderid: admin creates a sender ID
// for any customer.
func SenderIDCreatePage(r *web.Request) *web.Response {
	gateways, users, err := senderFormOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminSenderIdCreate", inertia.Props{
		"gateways": gateways, "users": users,
	})
}

// SenderIDEditPage is Edit Senderid (reassign customer/gateway too).
func SenderIDEditPage(r *web.Request) *web.Response {
	sender, err := model.FromRoute[models.SenderID](r, "sender")
	if err != nil {
		return web.Fail(err)
	}
	owner, _ := model.Find[models.User](r, sender.UserID)
	gateways, users, err := senderFormOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminSenderIdEdit", inertia.Props{
		"sender": sender, "owner": owner, "gateways": gateways, "users": users,
	})
}

type adminSenderForm struct {
	UserID    int64  `json:"user_id"`
	Name      string `json:"name"`
	Sender    string `json:"sender"` // PHP field name alias
	Type      string `json:"type"`   // masking | non-masking (PHP), optional
	Masking   *bool  `json:"masking"`
	GatewayID int64  `json:"gateway_id"` // 0 = unassigned
	Status    string `json:"status"`     // pending|approved|rejected (PHP active|deactive too)
	IsDefault bool   `json:"is_default"`
}

func (f *adminSenderForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required),
		rule.Field(&f.Name, rule.Max(20)),
		rule.Field(&f.Sender, rule.Max(20)),
		rule.Field(&f.Type, rule.Max(20)),
		rule.Field(&f.Status, rule.Max(20)),
	)
}

// normalizeSenderStatus maps PHP active/deactive onto the Go lifecycle.
func normalizeSenderStatus(status string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "", "pending":
		return "pending", true
	case "approved", "active", "1", "true":
		return "approved", true
	case "rejected", "deactive", "inactive", "0", "false":
		return "rejected", true
	}
	return "", false
}

// applySenderForm validates and writes the form onto row (ID 0 = new).
func applySenderForm(r *web.Request, row *models.SenderID, form *adminSenderForm) *web.Response {
	name := strings.TrimSpace(form.Name)
	if name == "" {
		name = strings.TrimSpace(form.Sender)
	}
	if name == "" {
		return web.Back().WithError("name", "Enter a Sender ID.")
	}
	masking := true
	if form.Masking != nil {
		masking = *form.Masking
	}
	switch strings.ToLower(strings.TrimSpace(form.Type)) {
	case "masking", "1", "true":
		masking = true
	case "non-masking", "nonmasking", "0", "false":
		masking = false
	case "":
	default:
		return web.Back().WithError("type", "Type must be masking or non-masking.")
	}
	if masking && len([]rune(name)) > 11 {
		return web.Back().WithError("name", "Masking Sender ID can be at most 11 characters.")
	}
	status, ok := normalizeSenderStatus(form.Status)
	if !ok {
		return web.Back().WithError("status", "Status must be pending, approved or rejected.")
	}
	if _, err := model.Find[models.User](r, form.UserID); err != nil {
		return web.Back().WithError("user_id", "Customer not found.")
	}
	var gatewayID *int64
	if form.GatewayID > 0 {
		gateway, err := model.Find[models.SmsGateway](r, form.GatewayID)
		if err != nil {
			return web.Back().WithError("gateway_id", "SMS Gateway not found.")
		}
		gatewayID = &gateway.ID
	}
	dup := model.Query[models.SenderID]().
		WhereEq("user_id", form.UserID).WhereEq("name", name)
	if row.ID != 0 {
		dup = dup.Where("id", "!=", row.ID)
	}
	exists, err := dup.Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Back().WithError("name", "This customer already has this Sender ID.")
	}
	row.UserID = form.UserID
	row.Name = name
	row.Masking = masking
	row.GatewayID = gatewayID
	row.Status = status
	row.IsDefault = form.IsDefault && status == "approved"
	return nil
}

// clearOtherDefaultSenders keeps at most one default per user.
func clearOtherDefaultSenders(r *web.Request, row *models.SenderID) error {
	if !row.IsDefault {
		return nil
	}
	_, err := model.Query[models.SenderID]().
		WhereEq("user_id", row.UserID).WhereEq("is_default", true).
		Where("id", "!=", row.ID).
		Update(r, db.Values{"is_default": false})
	return err
}

// SenderIDStore creates a sender ID for the chosen customer.
func SenderIDStore(r *web.Request) *web.Response {
	form, err := r.Validate[adminSenderForm]()
	if err != nil {
		return web.Fail(err)
	}
	row := models.SenderID{}
	if resp := applySenderForm(r, &row, &form); resp != nil {
		return resp
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	if err := clearOtherDefaultSenders(r, &row); err != nil {
		return web.Fail(err)
	}
	if row.Status == "approved" {
		_ = models.NotifySenderIDApproved(r, row.UserID, row.Name)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "sender": row}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "toast", "Sender ID created: "+row.Name)
	return web.Redirect("/admin/sender-ids")
}

// SenderIDUpdate saves the edit form (incl. customer/gateway reassign).
func SenderIDUpdate(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.SenderID](r, "sender")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[adminSenderForm]()
	if err != nil {
		return web.Fail(err)
	}
	wasApproved := row.Status == "approved"
	if resp := applySenderForm(r, &row, &form); resp != nil {
		return resp
	}
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	if err := clearOtherDefaultSenders(r, &row); err != nil {
		return web.Fail(err)
	}
	if row.Status == "approved" && !wasApproved {
		_ = models.NotifySenderIDApproved(r, row.UserID, row.Name)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "sender": row})
	}
	inertia.Flash(r, "toast", "Sender ID updated: "+row.Name)
	return web.Redirect("/admin/sender-ids")
}

type senderStatusForm struct {
	Status string `json:"status"`
}

func (f *senderStatusForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.Max(20)))
}

// SenderIDStatus is PHP senderids/status/{id}: approve/reject/pending
// from the Manage Senderids table (the dashboard approve/reject
// endpoints keep working too).
func SenderIDStatus(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.SenderID](r, "sender")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[senderStatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	status, ok := normalizeSenderStatus(form.Status)
	if !ok || strings.TrimSpace(form.Status) == "" {
		return web.Back().WithError("status", "Status must be pending, approved or rejected.")
	}
	wasApproved := row.Status == "approved"
	row.Status = status
	if status != "approved" {
		row.IsDefault = false
	}
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	if status == "approved" && !wasApproved {
		_ = models.NotifySenderIDApproved(r, row.UserID, row.Name)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "status": row.Status})
	}
	inertia.Flash(r, "toast", "Sender ID "+row.Name+" is now "+row.Status+".")
	return web.Back()
}

type assignUserForm struct {
	IDs      []int64 `json:"ids"`
	SenderID *int64  `json:"sender_id"`
	UserID   int64   `json:"user_id"`
}

func (f *assignUserForm) Rules() validation.Rules { return validation.For(f) }

// SenderAssignUser is PHP senderids/assign-user: reassign the
// selected sender IDs to one customer. Rows whose name already exists
// for that customer are skipped and reported, never duplicated.
func SenderAssignUser(r *web.Request) *web.Response {
	form, err := r.Validate[assignUserForm]()
	if err != nil {
		return web.Fail(err)
	}
	ids := form.IDs
	if form.SenderID != nil && *form.SenderID > 0 {
		ids = append(ids, *form.SenderID)
	}
	if len(ids) == 0 {
		return web.Back().WithError("ids", "No Sender ID selected.")
	}
	target, err := model.Find[models.User](r, form.UserID)
	if err != nil {
		return web.Back().WithError("user_id", "Customer not found.")
	}
	rows, err := model.Query[models.SenderID]().WhereIn("id", ids).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	updated, skipped := 0, 0
	for i := range rows {
		if rows[i].UserID == target.ID {
			skipped++
			continue
		}
		exists, err := model.Query[models.SenderID]().
			WhereEq("user_id", target.ID).WhereEq("name", rows[i].Name).
			Where("id", "!=", rows[i].ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if exists {
			skipped++
			continue
		}
		rows[i].UserID = target.ID
		rows[i].IsDefault = false
		if err := model.Save(r, &rows[i]); err != nil {
			return web.Fail(err)
		}
		updated++
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "updated": updated, "skipped": skipped,
			"user_id": target.ID,
		})
	}
	inertia.Flash(r, "toast", "Sender ID assigned: "+target.Email)
	return web.Back()
}

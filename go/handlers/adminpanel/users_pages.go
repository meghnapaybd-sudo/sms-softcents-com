package adminpanel

// Admin user create/show pages (PHP admin/users/create?users=sp|ssp|
// user|admin and admin/users/{user} show) as separate pages: Create
// Reseller (SP), Create Sub Reseller (SSP), Create Customer and
// Create Staff each open the create form with that role preset, and
// the show page is the customer overview (balance, downline, sender
// IDs, recent transactions/messages). Creating still posts to the
// existing UserStore, with its superadmin-only-admin guard.

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/permissions"
	"app/models"
)

type userCreateQuery struct {
	Users string `json:"users"` // PHP preset: sp | ssp | user | admin
	Role  string `json:"role"`  // Go preset alias
}

// presetRole maps the PHP ?users= value onto a Go role + page label.
func presetRole(value string) (models.Role, string) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "sp":
		return models.RoleSP, "Create Reseller (SP)"
	case "ssp":
		return models.RoleSSP, "Create Sub Reseller (SSP)"
	case "admin", "staff":
		return models.RoleAdmin, "Create Staff"
	case "superadmin":
		return models.RoleSuperAdmin, "Create Super Admin"
	default:
		return models.RoleCustomer, "Create Customer"
	}
}

// roleOptions is every assignable role for admin forms: built-ins
// plus custom roles from the Roles page.
func roleOptions(r *web.Request) ([]map[string]any, error) {
	options := make([]map[string]any, 0, len(models.SystemRoles))
	for _, role := range models.SystemRoles {
		options = append(options, map[string]any{
			"name": string(role), "label": models.RoleLabel(role), "custom": false,
		})
	}
	custom, err := permissions.CustomRoles(r)
	if err != nil {
		return nil, err
	}
	for _, role := range custom {
		options = append(options, map[string]any{
			"name": role.Name, "label": role.Label, "custom": true,
		})
	}
	return options, nil
}

// UserCreatePage renders the create form with the role preset from
// ?users=sp|ssp|user|admin (PHP) or ?role=.
func UserCreatePage(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	query, err := r.Query[userCreateQuery]()
	if err != nil {
		return web.Fail(err)
	}
	preset := query.Users
	if preset == "" {
		preset = query.Role
	}
	role, label := presetRole(preset)
	parents, err := model.Query[models.User]().
		WhereIn("role", []string{"superadmin", "admin", "sp", "ssp"}).
		OrderBy("name").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := roleOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminUserCreate", inertia.Props{
		"preset_role": string(role), "preset_label": label,
		"parents": parents, "roles": roles,
		"actor_is_superadmin": actor.IsSuperAdmin(),
	})
}

// UserShowPage is the customer overview: account + balance, parent,
// downline, sender IDs, and recent transactions/messages/campaigns.
func UserShowPage(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if !canManage(actor, &target) {
		return web.Abort(http.StatusForbidden)
	}
	var parent *models.User
	if target.ParentID != nil {
		if row, err := model.Find[models.User](r, *target.ParentID); err == nil {
			parent = &row
		}
	}
	downline, err := model.Query[models.User]().
		WhereEq("parent_id", target.ID).Latest().Latest("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	downlineCount, err := model.Query[models.User]().WhereEq("parent_id", target.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	senderIDs, err := model.Query[models.SenderID]().
		WhereEq("user_id", target.ID).Latest().Latest("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	transactions, err := model.Query[models.Transaction]().
		WhereEq("user_id", target.ID).Latest().Latest("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	messages, err := model.Query[models.Message]().
		WhereEq("user_id", target.ID).Latest().Latest("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	campaigns, err := model.Query[models.Campaign]().
		WhereEq("user_id", target.ID).Latest().Latest("id").Limit(10).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	// PHP show tabs: Subscriptions, Recharges, Whitelisted IPs.
	subscribes, err := model.Query[models.PlanSubscribe]().With("plan").
		WhereEq("user_id", target.ID).Latest().Latest("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	recharges, err := model.Query[models.Recharge]().
		WhereEq("user_id", target.ID).Latest().Latest("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	senderIPs, err := model.Query[models.SenderIP]().
		WhereEq("user_id", target.ID).Latest().Latest("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	gateways, err := model.Query[models.SmsGateway]().Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	gatewayNames := map[int64]string{}
	for _, g := range gateways {
		gatewayNames[g.ID] = g.Name
	}
	stats := map[string]int64{"downline": int64(downlineCount)}
	for key, count := range map[string]func() (int, error){
		"sender_ids": func() (int, error) {
			return model.Query[models.SenderID]().WhereEq("user_id", target.ID).Count(r)
		},
		"transactions": func() (int, error) {
			return model.Query[models.Transaction]().WhereEq("user_id", target.ID).Count(r)
		},
		"messages": func() (int, error) {
			return model.Query[models.Message]().WhereEq("user_id", target.ID).Count(r)
		},
		"campaigns": func() (int, error) {
			return model.Query[models.Campaign]().WhereEq("user_id", target.ID).Count(r)
		},
	} {
		n, err := count()
		if err != nil {
			return web.Fail(err)
		}
		stats[key] = int64(n)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "user": target, "parent": parent,
			"downline": downline, "sender_ids": senderIDs,
			"transactions": transactions, "messages": messages,
			"campaigns": campaigns, "stats": stats,
			"subscribes": subscribes, "recharges": recharges,
			"sender_ips": senderIPs, "gateway_names": gatewayNames,
		})
	}
	return inertia.Render("AdminUserShow", inertia.Props{
		"user": target, "parent": parent, "downline": downline,
		"sender_ids": senderIDs, "transactions": transactions,
		"messages": messages, "campaigns": campaigns, "stats": stats,
		"subscribes": subscribes, "recharges": recharges,
		"sender_ips": senderIPs, "gateway_names": gatewayNames,
		"role_label": models.RoleLabel(target.Role),
	})
}

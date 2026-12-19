// Package legacy keeps PHP-era URLs working after cutover: permanent
// redirects from the old customer/SP/SSP/admin panel URLs to their Go
// equivalents, plus the public developer-docs/download pages (docs.go).
//
// Redirect targets are Go routes that exist today (routes/web.go). Where
// the PHP feature has no Go page yet (profile, user queue monitor, mail
// settings, SMS-gateway admin, …) the target is the closest existing
// section so old bookmarks land somewhere sensible instead of a 404;
// those entries are marked "approx" and must be repointed when the real
// page lands. URLs that already match in Go (e.g. /admin/users,
// /admin/settings, /blogs) need no redirect and are not listed.
package legacy

import (
	"net/http"
	"sort"

	"go.laravel.com/web"
)

// GETRedirects maps a legacy PHP GET path to its Go replacement (301).
var GETRedirects = map[string]string{
	// Public / auth.

	// Customer panel (PHP routes/user.php, prefix /users).
	"/customer":                        "/dashboard",
	"/customer/dashboard":              "/dashboard",
	"/users":                           "/dashboard",
	"/users/dashboard":                 "/dashboard",
	"/users/profiles":                  "/profile",
	"/users/quick-sms":                 "/quick-sms",
	"/users/group-sms":                 "/group-sms",
	"/users/bulk-sms":                  "/bulk-sms",
	"/users/senderids":                 "/sender-ids",
	"/users/campaigns":                 "/campaigns",
	"/users/recharges":                 "/billing",
	"/users/plans":                     "/my-tariff",
	"/users/subscribers":               "/billing",
	"/recharge-gateways":               "/billing",
	"/payments-gateways":               "/billing",
	"/users/groups":                    "/contact-groups",
	"/users/contacts":                  "/contacts/manage",
	"/users/bulk-contacts":             "/bulk-contacts",
	"/users/templates":                 "/templates",
	"/users/client-secret":             "/api-keys",
	"/users/senderips":                 "/sender-ips",
	"/users/reports/expenses":          "/reports",
	"/users/reports/analytics":         "/reports",
	"/users/reports/quick-sms":         "/reports",
	"/users/reports/group-sms":         "/reports",
	"/users/reports/campaigns-sms":     "/reports",
	"/users/reports/subscriptions-sms": "/reports",
	"/users/reports/recharges-sms":     "/reports",
	"/users/reports/transactions":      "/reports",
	"/users/queue-monitor":             "/queue-monitor",
	"/users/tickets":                   "/tickets",
	"/users/inbox":                     "/inbox",

	// SP reseller panel (PHP routes/sp.php).
	"/sp":                      "/reseller",
	"/sp/dashboard":            "/reseller",
	"/sp/sub-resellers":        "/reseller/sub-resellers",
	"/sp/sub-resellers/create": "/reseller/sub-resellers/create",
	"/sp/customers":            "/reseller/customers",
	"/sp/customers/create":     "/reseller/customers/create",
	"/sp/tariffs":              "/reseller/tariffs",
	"/sp/white-label":          "/reseller/white-label",
	"/sp/mail-settings":        "/reseller/mail-settings",
	"/sp/gateways":             "/reseller/gateways",
	"/sp/gateways/create":      "/reseller/gateways/create",
	"/sp/recharges":            "/reseller/recharge-requests",
	"/sp/my-recharge":          "/reseller/my-recharge",
	"/sp/reports":              "/reseller/traffic-reports",
	"/sp/reports/profit-loss":  "/reseller/profit-loss",
	"/sp/queue-monitor":        "/reseller/queue-monitor",

	// SSP reseller panel (PHP routes/ssp.php).
	"/ssp":                     "/reseller",
	"/ssp/dashboard":           "/reseller",
	"/ssp/customers":           "/reseller/customers",
	"/ssp/customers/create":    "/reseller/customers/create",
	"/ssp/tariffs":             "/reseller/tariffs",
	"/ssp/white-label":         "/reseller/white-label",
	"/ssp/mail-settings":       "/reseller/mail-settings",
	"/ssp/gateways":            "/reseller/gateways",
	"/ssp/gateways/create":     "/reseller/gateways/create",
	"/ssp/recharges":           "/reseller/recharge-requests",
	"/ssp/my-recharge":         "/reseller/my-recharge",
	"/ssp/reports":             "/reseller/traffic-reports",
	"/ssp/reports/profit-loss": "/reseller/profit-loss",
	"/ssp/queue-monitor":       "/reseller/queue-monitor",

	// Admin panel (PHP routes/admin.php). Same-URL Go pages are omitted.
	"/superadmin":                "/admin",
	"/admin/dashboard":           "/admin",
	"/admin/profiles":            "/profile",
	"/admin/recharges":           "/admin/billing",
	"/admin/subscribers":         "/admin/billing",
	"/admin/gateways":            "/gateways",
	"/admin/gateways-types":      "/gateways",
	"/admin/sms-gateways-legacy": "/admin/sms-gateways",
	"/admin/senderips":           "/admin/sender-ips",
	"/admin/senderids":           "/admin/sender-ids",
	"/admin/campaigns_sms":       "/admin/campaign-requests",
	"/admin/currencies-legacy":   "/admin/currencies",
	// /admin/roles is a real page now (Roles & Permissions matrix).
	// /admin/permissions is a real page now (Permissions list).
	"/admin/system-settings":      "/admin/settings", // .env form deliberately not replicated
	"/admin/notifications-legacy": "/admin/notifications",
	"/admin/reports/profit-loss":  "/reseller/profit-loss",
}

// POSTRedirects maps legacy PHP POST form endpoints to Go endpoints whose
// handlers accept the same (or no) fields, so a 308 (method+body
// preserved) is safe. Legacy forms whose field names differ from the Go
// handler (quick-sms/group-sms/bulk-sms send forms, recharge store,
// contact/group/template CRUD bodies, filter/delete-all posts) are NOT
// listed: a blind 308 would submit fields the Go handler ignores. Those
// need field-translating alias handlers, tracked as a parity gap.
var POSTRedirects = map[string]string{
	// No-field actions with identical Go equivalents.
	"/users/templates/delete-all": "/templates/delete-all",
	"/users/inbox/mark-all-read":  "/inbox/read-all",
	"/admin/inbox/mark-all-read":  "/admin/inbox/read-all",
	"/admin/senderips/delete-all": "/admin/sender-ips/delete-all",
	// Ticket reply posts the same "message" field in PHP and Go.
	// (Parameterized: register as /users/tickets/{id}/reply → see
	// TicketReplyRedirect, which rewrites the id segment.)
}

// Redirect returns a 301 handler to target, preserving the query string.
func Redirect(target string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		return redirect(r, target, http.StatusMovedPermanently)
	}
}

// PostRedirect returns a 308 handler to target, preserving method, body
// and query string. Only use for POSTRedirects entries.
func PostRedirect(target string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		return redirect(r, target, http.StatusPermanentRedirect)
	}
}

func redirect(r *web.Request, target string, status int) *web.Response {
	location := target
	if q := r.URL.RawQuery; q != "" {
		location += "?" + q
	}
	res := web.Redirect(location)
	res.Status = status
	return res
}

// TicketReplyRedirect 308s POST /users/tickets/{id}/reply to the Go
// /tickets/{id}/reply (same "message" field).
func TicketReplyRedirect(r *web.Request) *web.Response {
	return redirect(r, "/tickets/"+r.PathValue("id")+"/reply",
		http.StatusPermanentRedirect)
}

// InboxItemRedirect 308s POST /users/inbox/{id}/read and
// /admin/inbox/{id}/read to the Go read endpoints (no body fields).
func InboxItemRedirect(prefix string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		return redirect(r, prefix+"/inbox/"+r.PathValue("id")+"/read",
			http.StatusPermanentRedirect)
	}
}

// SendSmsDisabled mirrors the PHP public GET /send-sms stub, which
// answered a disabled-feature JSON instead of a page.
func SendSmsDisabled(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"success": false,
		"message": "The feature is disabled.",
	})
}

// SortedGETPaths / SortedPOSTPaths give deterministic route registration
// order for whoever wires these maps into routes/*.go.
func SortedGETPaths() []string  { return sortedKeys(GETRedirects) }
func SortedPOSTPaths() []string { return sortedKeys(POSTRedirects) }

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

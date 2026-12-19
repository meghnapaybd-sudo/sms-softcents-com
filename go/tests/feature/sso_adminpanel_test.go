package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/sso"
	"app/models"
	"app/tests"
)

// SSO tests use a throwaway test token via env; no real secret anywhere.
const testSSOToken = "test-sso-token"

func ssoURL(email, target string, ts int64, sig string) string {
	values := url.Values{
		"email": {email}, "target": {target},
		"ts": {strconv.FormatInt(ts, 10)}, "sig": {sig},
	}
	return "/cb-admin-sso?" + values.Encode()
}

func TestAdminSSOValidSignatureLogsAdminIn(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"CB_SSO_TOKEN": testSSOToken}))
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
		u.Email = "boss@example.com"
	})
	_ = admin

	ts := time.Now().Unix()
	target := "/admin/users"
	sig := sso.Sign(testSSOToken, "boss@example.com", target, ts)
	client.Get(ssoURL("boss@example.com", target, ts, sig)).AssertRedirect(target)

	// The session now belongs to the admin: admin pages open.
	client.Get("/admin/users").AssertOK().AssertInertia("AdminUsers")
	client.Get("/admin").AssertOK()
}

func TestAdminSSORejectsBadExpiredAndNonAdmin(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"CB_SSO_TOKEN": testSSOToken}))
	client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
		u.Email = "boss@example.com"
	})
	client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleCustomer
		u.Email = "customer@example.com"
	})
	now := time.Now().Unix()

	// Bad signature.
	client.Get(ssoURL("boss@example.com", "/admin/users", now, "deadbeef")).AssertForbidden()
	// Expired (outside the 90s window), correctly signed.
	old := now - 3600
	client.Get(ssoURL("boss@example.com", "/admin/users", old,
		sso.Sign(testSSOToken, "boss@example.com", "/admin/users", old))).AssertForbidden()
	// Bad target (open-redirect attempt), correctly signed.
	client.Get(ssoURL("boss@example.com", "https://evil.example/admin/", now,
		sso.Sign(testSSOToken, "boss@example.com", "https://evil.example/admin/", now))).AssertStatus(400)
	client.Get(ssoURL("boss@example.com", "//evil.example/admin/users", now,
		sso.Sign(testSSOToken, "boss@example.com", "//evil.example/admin/users", now))).AssertStatus(400)
	// Non-admin account, correctly signed.
	client.Get(ssoURL("customer@example.com", "/admin/users", now,
		sso.Sign(testSSOToken, "customer@example.com", "/admin/users", now))).AssertForbidden()
	// Unknown non-softcents email.
	client.Get(ssoURL("nobody@example.com", "/admin/users", now,
		sso.Sign(testSSOToken, "nobody@example.com", "/admin/users", now))).AssertForbidden()

	// None of the above logged anyone in.
	client.Get("/admin/users").AssertRedirect("/login")
}

func TestAdminSSOSoftcentsFallbackAndFailClosedWithoutToken(t *testing.T) {
	// @softcents.com staff email without a local account falls back to
	// the first superadmin (PHP parity).
	client := tests.New(t, laraveltest.Env(map[string]string{"CB_SSO_TOKEN": testSSOToken}))
	client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
		u.Email = "admin@example.com"
	})
	client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSuperAdmin
		u.Email = "root@example.com"
	})
	now := time.Now().Unix()
	sig := sso.Sign(testSSOToken, "staff@softcents.com", "/admin/users", now)
	client.Get(ssoURL("staff@softcents.com", "/admin/users", now, sig)).
		AssertRedirect("/admin/users")
	client.Get("/admin/users").AssertOK()

	// No token configured: fail closed even for a well-formed link.
	closed := tests.New(t, laraveltest.Env(map[string]string{
		"CB_SSO_TOKEN": "", "CB_TICKETS_API_TOKEN": "",
	}))
	closed.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleAdmin
		u.Email = "boss@example.com"
	})
	sig = sso.Sign(testSSOToken, "boss@example.com", "/admin/users", now)
	closed.Get(ssoURL("boss@example.com", "/admin/users", now, sig)).AssertForbidden()
	closed.Get("/admin/users").AssertRedirect("/login")
}

func TestPermissionMapByRole(t *testing.T) {
	admin := &models.User{Role: models.RoleAdmin}
	super := &models.User{Role: models.RoleSuperAdmin}
	sp := &models.User{Role: models.RoleSP}
	customer := &models.User{Role: models.RoleCustomer}

	for _, perm := range models.AllPermissions {
		if !admin.Can(perm) || !super.Can(perm) {
			t.Fatalf("admin/superadmin must hold %q", perm)
		}
	}
	if !sp.Can(models.PermUsersRead) || sp.Can(models.PermSettingsUpdate) ||
		sp.Can(models.PermSmsGatewaysUpdate) {
		t.Fatal("SP permission set is wrong")
	}
	if customer.Can(models.PermUsersRead) || customer.Can(models.PermQueueMonitorRead) ||
		!customer.Can(models.PermSenderIPsRead) {
		t.Fatal("customer permission set is wrong")
	}
	var nobody *models.User
	if nobody.Can(models.PermDashboardRead) {
		t.Fatal("nil user must hold no permissions")
	}
	if !sp.CanAny(models.PermSettingsUpdate, models.PermReportsRead) {
		t.Fatal("CanAny should match one held permission")
	}
}

func TestAdminPanelRequiresAdminRoleNotJustPermission(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	super := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSuperAdmin })

	for _, path := range []string{"/admin/sender-ips", "/admin/inbox", "/admin/users", "/admin/queue-monitor"} {
		client.ActingAs(&customer).Get(path).AssertForbidden()
		// SP holds users-read/senderips-read/inbox-read for its downline,
		// but the admin panel also requires the admin role.
		client.ActingAs(&sp).Get(path).AssertForbidden()
		client.ActingAs(&admin).Get(path).AssertOK()
		client.ActingAs(&super).Get(path).AssertOK()
	}
	client.Get("/admin/users").AssertRedirect("/login")
}

func TestAdminSenderIPPanelCRUDAndDeleteAll(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	owner := client.Create(factories.User, func(u *models.User) { u.Email = "owner@example.com" })

	// Admin adds an IP for another user (user_id required).
	client.ActingAs(&admin).From("/admin/sender-ips").
		Post("/admin/sender-ips", url.Values{
			"user_id":    {strconv.FormatInt(owner.ID, 10)},
			"ip_address": {"103.10.20.30"},
			"note":       {"office"},
		}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("sender_ips", db.Values{
		"user_id": owner.ID, "ip_address": "103.10.20.30", "status": true,
	})

	// Duplicate and invalid IPs are rejected.
	client.ActingAs(&admin).From("/admin/sender-ips").
		Post("/admin/sender-ips", url.Values{
			"user_id": {strconv.FormatInt(owner.ID, 10)}, "ip_address": {"103.10.20.30"},
		}).AssertRedirectBackWithErrors("ip_address")
	client.ActingAs(&admin).From("/admin/sender-ips").
		Post("/admin/sender-ips", url.Values{
			"user_id": {strconv.FormatInt(owner.ID, 10)}, "ip_address": {"not-an-ip"},
		}).AssertRedirectBackWithErrors("ip_address")
	client.AssertDatabaseCount("sender_ips", 1)

	row, err := model.Query[models.SenderIP]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	base := "/admin/sender-ips/" + strconv.FormatInt(row.ID, 10)

	// Search by owner email finds it; toggle flips status.
	client.ActingAs(&admin).Get("/admin/sender-ips?search=owner@example.com").
		AssertOK().AssertInertia("AdminSenderIps")
	client.ActingAs(&admin).From("/admin/sender-ips").
		Post(base+"/toggle-status", nil).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("sender_ips", db.Values{"id": row.ID, "status": false})

	// Delete-all with an empty selection is a 400 for JSON callers.
	client.ActingAs(&admin).PostJSON("/admin/sender-ips/delete-all",
		map[string]any{"ids": []int64{}}).AssertStatus(400)

	// Delete-all removes the selected row.
	client.ActingAs(&admin).From("/admin/sender-ips").
		PostJSON("/admin/sender-ips/delete-all", map[string]any{"ids": []int64{row.ID}}).
		AssertOK()
	client.AssertDatabaseCount("sender_ips", 0)
}

func TestAdminInboxAndUsersAndQueue(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	customer := client.Create(factories.User, func(u *models.User) {
		u.Email = "inbox-owner@example.com"
		u.Status = "active"
	})

	// Seed an inbox row directly (incoming webhook path is covered elsewhere).
	msg := models.InboxMessage{
		UserID: &customer.ID, Sender: "8801711111111", Receiver: "SoftCents",
		Message: "hello admin", IsRead: false,
	}
	if err := model.Create(client.Context(), &msg); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/admin/inbox?search=hello").
		AssertOK().AssertInertia("AdminInbox")
	client.ActingAs(&admin).From("/admin/inbox").
		Post("/admin/inbox/"+strconv.FormatInt(msg.ID, 10)+"/read", nil).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("inbox_messages", db.Values{"id": msg.ID, "is_read": true})

	// Sync under the mock gateway is a local no-op: success, zero
	// inserted, no network call. (A non-live real driver fails closed
	// with 503; covered in gateway_poll_test.go.)
	client.ActingAs(&admin).PostJSON("/admin/inbox/sync", map[string]any{}).
		AssertOK().AssertJSONPath("success", true).AssertJSONPath("count", float64(0))

	client.ActingAs(&admin).From("/admin/inbox").
		Delete("/admin/inbox/" + strconv.FormatInt(msg.ID, 10)).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("inbox_messages", 0)

	// Users list/search + status toggle; admins cannot toggle admins.
	client.ActingAs(&admin).Get("/admin/users?search=inbox-owner").
		AssertOK().AssertInertia("AdminUsers")
	client.ActingAs(&admin).From("/admin/users").
		Post("/admin/users/"+strconv.FormatInt(customer.ID, 10)+"/toggle-status", nil).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "status": "suspend"})
	client.ActingAs(&admin).
		Post("/admin/users/"+strconv.FormatInt(admin.ID, 10)+"/toggle-status", nil).
		AssertForbidden()

	// Queue monitor page + JSON counts.
	client.ActingAs(&admin).Get("/admin/queue-monitor").
		AssertOK().AssertInertia("AdminQueue")
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Get("/admin/queue-monitor").AssertOK().
		AssertJSON(map[string]any{"pending": 0, "failed": 0, "gateway_name": "mock"})
}

func TestRegisterRequiresTermsAcceptance(t *testing.T) {
	client := tests.New(t)
	// Step 2 form without terms acceptance is rejected server-side.
	client.From("/register").Post("/register", url.Values{
		"name": {"No Terms"}, "email": {"noterms@example.com"},
		"phone": {"01712345678"}, "password": {"secret-password"},
		"password_confirmation": {"secret-password"},
	}).AssertRedirectBackWithErrors("terms")
	client.AssertDatabaseCount("users", 0)

	client.From("/register").Post("/register", url.Values{
		"name": {"With Terms"}, "email": {"withterms@example.com"},
		"phone": {"01712345678"}, "password": {"secret-password"},
		"password_confirmation": {"secret-password"}, "terms": {"true"},
	}).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("users", db.Values{"email": "withterms@example.com"})
}

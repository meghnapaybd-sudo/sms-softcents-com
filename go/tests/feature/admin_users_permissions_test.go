package feature_test

import (
	"net/url"
	"slices"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/permissions"
	"app/models"
	"app/tests"
)

func userPath(id int64) string {
	return "/admin/users/" + strconv.FormatInt(id, 10)
}

func TestAdminUserCreateEditAndTariff(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	super := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSuperAdmin })
	customer := client.Create(factories.User)

	// Non-admins cannot use any of the new admin endpoints.
	client.ActingAs(&customer).Get("/admin/tariffs").AssertForbidden()
	client.ActingAs(&customer).Get(userPath(customer.ID) + "/edit").AssertForbidden()
	client.ActingAs(&customer).From("/admin/users").Post("/admin/users", url.Values{
		"name": {"Nope"}, "email": {"nope@example.com"},
		"password": {"secret-password"}, "password_confirmation": {"secret-password"},
	}).AssertForbidden()

	// Admin creates an SP with role/status/tariff; phone is normalized
	// and the password is stored only as a hash.
	client.ActingAs(&admin).From("/admin/users").Post("/admin/users", url.Values{
		"name": {"New Reseller"}, "email": {"Reseller@Example.com"},
		"phone": {"01712345678"}, "username": {"newreseller"},
		"role": {"sp"}, "status": {"active"},
		"masking_rate_paisa": {"45"}, "non_masking_rate_paisa": {"30"},
		"password": {"secret-password"}, "password_confirmation": {"secret-password"},
	}).AssertRedirect("/admin/users")
	created, err := model.Query[models.User]().
		WhereEq("email", "reseller@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if created.Role != models.RoleSP || created.Status != "active" ||
		created.MaskingRatePaisa != 45 || created.NonMaskingRatePaisa != 30 ||
		created.Phone == nil || *created.Phone != "8801712345678" {
		t.Fatalf("created user fields wrong: %+v", created)
	}
	if created.Password == "secret-password" || !hash.Check("secret-password", created.Password) {
		t.Fatal("password must be stored as a verifiable hash, never plain")
	}

	// Validation: duplicate email, short/mismatched password, bad
	// role/status, absurd rate.
	for name, values := range map[string]url.Values{
		"duplicate email": {
			"name": {"Dup"}, "email": {"reseller@example.com"},
			"password": {"secret-password"}, "password_confirmation": {"secret-password"},
		},
		"short password": {
			"name": {"Short"}, "email": {"short@example.com"},
			"password": {"short"}, "password_confirmation": {"short"},
		},
		"mismatched password": {
			"name": {"Mismatch"}, "email": {"mismatch@example.com"},
			"password": {"secret-password"}, "password_confirmation": {"other-password"},
		},
		"bad role": {
			"name": {"Bad"}, "email": {"badrole@example.com"}, "role": {"root"},
			"password": {"secret-password"}, "password_confirmation": {"secret-password"},
		},
		"bad status": {
			"name": {"Bad"}, "email": {"badstatus@example.com"}, "status": {"banned"},
			"password": {"secret-password"}, "password_confirmation": {"secret-password"},
		},
		"rate cap": {
			"name": {"Pricey"}, "email": {"pricey@example.com"},
			"masking_rate_paisa": {"999999"},
			"password":           {"secret-password"}, "password_confirmation": {"secret-password"},
		},
	} {
		client.ActingAs(&admin).From("/admin/users").Post("/admin/users", values).
			AssertRedirectBackWithErrors()
		_ = name
	}
	client.AssertDatabaseCount("users", 4) // admin, super, customer, created

	// A plain admin cannot create/promote admins or edit an admin
	// account; a superadmin can create an admin.
	client.ActingAs(&admin).From("/admin/users").Post("/admin/users", url.Values{
		"name": {"Sneaky Admin"}, "email": {"sneaky@example.com"}, "role": {"admin"},
		"password": {"secret-password"}, "password_confirmation": {"secret-password"},
	}).AssertRedirectBackWithErrors("role")
	client.ActingAs(&admin).Get(userPath(super.ID) + "/edit").AssertForbidden()
	client.ActingAs(&super).From("/admin/users").Post("/admin/users", url.Values{
		"name": {"Second Admin"}, "email": {"admin2@example.com"}, "role": {"admin"},
		"password": {"secret-password"}, "password_confirmation": {"secret-password"},
	}).AssertRedirect("/admin/users")

	// Edit page + update: role/status/rates change, empty password
	// keeps the old hash, a new password replaces it.
	client.ActingAs(&admin).Get(userPath(created.ID) + "/edit").
		AssertOK().AssertInertia("AdminUserEdit")
	oldHash := created.Password
	client.ActingAs(&admin).From(userPath(created.ID)+"/edit").
		Put(userPath(created.ID), url.Values{
			"name": {"Renamed Reseller"}, "email": {"reseller@example.com"},
			"phone": {"01812345678"}, "role": {"ssp"}, "status": {"suspend"},
			"masking_rate_paisa": {"50"}, "non_masking_rate_paisa": {"35"},
			"allow_api": {"false"},
		}).AssertRedirectBackWithoutErrors()
	updated, err := model.Find[models.User](client.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Renamed Reseller" || updated.Role != models.RoleSSP ||
		updated.Status != "suspend" || updated.MaskingRatePaisa != 50 ||
		updated.NonMaskingRatePaisa != 35 || updated.AllowAPI ||
		updated.Password != oldHash {
		t.Fatalf("edited user fields wrong: %+v", updated)
	}
	client.ActingAs(&admin).From(userPath(created.ID)+"/edit").
		Put(userPath(created.ID), url.Values{
			"name": {"Renamed Reseller"}, "email": {"reseller@example.com"},
			"role": {"ssp"}, "status": {"active"},
			"masking_rate_paisa": {"50"}, "non_masking_rate_paisa": {"35"},
			"password": {"new-secret-password"}, "password_confirmation": {"new-secret-password"},
		}).AssertRedirectBackWithoutErrors()
	updated, _ = model.Find[models.User](client.Context(), created.ID)
	if !hash.Check("new-secret-password", updated.Password) {
		t.Fatal("password reset on edit did not take effect")
	}

	// Lockout guard: an admin cannot change their own role/status.
	client.ActingAs(&admin).From(userPath(admin.ID)+"/edit").
		Put(userPath(admin.ID), url.Values{
			"name": {admin.Name}, "email": {admin.Email},
			"role": {"customer"}, "status": {"active"},
		}).AssertRedirectBackWithErrors("role")

	// Tariff list + dedicated rate update (form and JSON), with cap.
	client.ActingAs(&admin).Get("/admin/tariffs?role=ssp").
		AssertOK().AssertInertia("AdminTariffs")
	client.ActingAs(&admin).From("/admin/tariffs").
		Put(userPath(created.ID)+"/tariff", url.Values{
			"masking_rate_paisa": {"60"}, "non_masking_rate_paisa": {"40"},
		}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{
		"id": created.ID, "masking_rate_paisa": 60, "non_masking_rate_paisa": 40,
	})
	client.ActingAs(&admin).From("/admin/tariffs").
		Put(userPath(created.ID)+"/tariff", url.Values{
			"masking_rate_paisa": {"999999"}, "non_masking_rate_paisa": {"40"},
		}).AssertRedirectBackWithErrors("masking_rate_paisa")
	client.ActingAs(&customer).
		Put(userPath(created.ID)+"/tariff", url.Values{
			"masking_rate_paisa": {"1"}, "non_masking_rate_paisa": {"1"},
		}).AssertForbidden()
}

func TestPerUserPermissionAssignRevokeGuard(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	customer := client.Create(factories.User)
	ctx := client.Context()

	gatewayForm := url.Values{"name": {"Mock GW"}, "driver": {"mock"}}
	// SP holds gateways-create by role: the guarded route admits them.
	client.ActingAs(&sp).From("/gateways").Post("/gateways", gatewayForm).
		AssertRedirectBackWithoutErrors()

	// Admin revokes it for this user only; the middleware now denies,
	// and the override row carries the audit stamp.
	client.ActingAs(&admin).From(userPath(sp.ID)+"/edit").
		Post(userPath(sp.ID)+"/permissions", url.Values{
			"permission": {"gateways-create"}, "granted": {"false"},
		}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&sp).From("/gateways").Post("/gateways", gatewayForm).
		AssertForbidden()
	overrides, err := permissions.Overrides(ctx, sp.ID)
	if err != nil {
		t.Fatal(err)
	}
	row, ok := overrides[models.PermGatewaysCreate]
	if !ok || row.Granted || row.GrantedBy == nil || *row.GrantedBy != admin.ID {
		t.Fatalf("revoke override/audit wrong: %+v", overrides)
	}
	effective, err := permissions.Effective(ctx, &sp)
	if err != nil || slices.Contains(effective, models.PermGatewaysCreate) {
		t.Fatalf("effective permissions must exclude revoked perm: %v %v", effective, err)
	}

	// Back to role default: override row gone, route admits again.
	client.ActingAs(&admin).From(userPath(sp.ID)+"/edit").
		Post(userPath(sp.ID)+"/permissions", url.Values{
			"permission": {"gateways-create"}, "granted": {"default"},
		}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&sp).From("/gateways").Post("/gateways", gatewayForm).
		AssertRedirectBackWithoutErrors()
	if overrides, _ = permissions.Overrides(ctx, sp.ID); len(overrides) != 0 {
		t.Fatalf("default must clear the override row: %+v", overrides)
	}

	// Grant a permission the role lacks (customer has no
	// queue-monitor-read); effective set gains it, but the admin
	// panel still requires the admin role.
	if customer.Can(models.PermQueueMonitorRead) {
		t.Fatal("customer role must not hold queue-monitor-read by default")
	}
	client.ActingAs(&admin).PostJSON(userPath(customer.ID)+"/permissions",
		map[string]any{"permission": "queue-monitor-read", "granted": "true"}).
		AssertOK().AssertJSON(map[string]any{"success": true, "granted": true})
	effective, err = permissions.Effective(ctx, &customer)
	if err != nil || !slices.Contains(effective, models.PermQueueMonitorRead) {
		t.Fatalf("grant must appear in effective permissions: %v %v", effective, err)
	}
	client.ActingAs(&customer).Get("/admin/queue-monitor").AssertForbidden()

	// Reset clears all overrides for the user.
	client.ActingAs(&admin).From(userPath(customer.ID)+"/edit").
		Post(userPath(customer.ID)+"/permissions/reset", nil).
		AssertRedirectBackWithoutErrors()
	effective, _ = permissions.Effective(ctx, &customer)
	if slices.Contains(effective, models.PermQueueMonitorRead) {
		t.Fatal("reset must restore role defaults")
	}

	// Unknown permission, bad granted value, admin target, and
	// non-admin actor are all rejected.
	client.ActingAs(&admin).From(userPath(customer.ID)+"/edit").
		Post(userPath(customer.ID)+"/permissions", url.Values{
			"permission": {"fly-to-moon"}, "granted": {"true"},
		}).AssertRedirectBackWithErrors("permission")
	client.ActingAs(&admin).From(userPath(customer.ID)+"/edit").
		Post(userPath(customer.ID)+"/permissions", url.Values{
			"permission": {"reports-read"}, "granted": {"maybe"},
		}).AssertRedirectBackWithErrors("granted")
	client.ActingAs(&admin).From(userPath(admin.ID)+"/edit").
		Post(userPath(admin.ID)+"/permissions", url.Values{
			"permission": {"reports-read"}, "granted": {"false"},
		}).AssertRedirectBackWithErrors("permission")
	client.ActingAs(&sp).From("/gateways").
		Post(userPath(customer.ID)+"/permissions", url.Values{
			"permission": {"reports-read"}, "granted": {"false"},
		}).AssertForbidden()
}

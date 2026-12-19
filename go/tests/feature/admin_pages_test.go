package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/permissions"
	"app/models"
	"app/tests"
)

// Admin separate pages (PHP sidebar parity): Manage/Create/Edit
// Senderids, Create Campaign / Campaign Groups / Campaign Requests,
// Create Reseller/SSP/Customer/Staff + user Show, Website Settings
// Blogs/FAQs/Services/Testimonials, and editable Roles & Permissions.
// No real SMS/payment: campaign actions only change status strings.

func TestAdminSenderIdPages(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSuperAdmin })
	customer := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&customer).Get("/admin/sender-ids").AssertForbidden()
	client.ActingAs(&admin).Get("/admin/sender-ids").AssertOK().AssertInertia("AdminSenderIds")
	client.ActingAs(&admin).Get("/admin/sender-ids/create").AssertOK().AssertInertia("AdminSenderIdCreate")

	// Create for any customer, approved + default.
	client.ActingAs(&admin).From("/admin/sender-ids/create").Post("/admin/sender-ids", url.Values{
		"user_id": {strconv.FormatInt(customer.ID, 10)},
		"name":    {"SoftCents"}, "type": {"masking"}, "status": {"approved"},
		"is_default": {"true"},
	}).AssertRedirect("/admin/sender-ids")
	sender, err := model.Query[models.SenderID]().WhereEq("name", "SoftCents").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sender.UserID != customer.ID || sender.Status != "approved" || !sender.IsDefault {
		t.Fatalf("created sender wrong: %+v", sender)
	}
	// Duplicate for same customer is refused.
	client.ActingAs(&admin).From("/admin/sender-ids/create").Post("/admin/sender-ids", url.Values{
		"user_id": {strconv.FormatInt(customer.ID, 10)},
		"name":    {"SoftCents"}, "type": {"masking"}, "status": {"approved"},
	}).AssertRedirectBackWithErrors("name")

	// Edit page + reassign to another customer, reject via status.
	path := "/admin/sender-ids/" + strconv.FormatInt(sender.ID, 10)
	client.ActingAs(&admin).Get(path + "/edit").AssertOK().AssertInertia("AdminSenderIdEdit")
	client.ActingAs(&admin).From(path+"/edit").Put(path, url.Values{
		"user_id": {strconv.FormatInt(other.ID, 10)},
		"name":    {"SoftCents"}, "type": {"masking"}, "status": {"pending"},
	}).AssertRedirect("/admin/sender-ids")
	client.ActingAs(&admin).From("/admin/sender-ids").Post(path+"/status", url.Values{
		"status": {"approved"},
	}).AssertRedirectBackWithoutErrors()
	sender, _ = model.Find[models.SenderID](client.Context(), sender.ID)
	if sender.UserID != other.ID || sender.Status != "approved" {
		t.Fatalf("edited sender wrong: %+v", sender)
	}

	// Bulk assign user back, then delete selected only.
	client.ActingAs(&admin).PostJSON("/admin/sender-ids/assign-user", map[string]any{
		"ids": []int64{sender.ID}, "user_id": customer.ID,
	}).AssertOK()
	keep := models.SenderID{UserID: customer.ID, Name: "KeepMe", Masking: true, Status: "approved"}
	if err := model.Create(client.Context(), &keep); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).PostJSON("/admin/sender-ids/delete-all", map[string]any{
		"ids": []int64{sender.ID},
	}).AssertOK()
	client.AssertDatabaseCount("sender_ids", 1)
}

func TestAdminCampaignPages(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSuperAdmin })
	customer := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 50000 })

	client.ActingAs(&admin).Get("/admin/campaigns/create").AssertOK().AssertInertia("AdminCampaignCreate")
	client.ActingAs(&admin).From("/admin/campaigns/create").Post("/admin/campaign-groups", url.Values{
		"name": {"Eid Offer"}, "numbers": {"01712345678, 8801812345678, 01712345678"},
		"description": {"Festival list"}, "status": {"1"},
		"user_id": {strconv.FormatInt(customer.ID, 10)},
	}).AssertRedirect("/admin/campaign-groups")
	group, err := model.Query[models.CampaignGroup]().WhereEq("name", "Eid Offer").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if group.TotalNumbers != 2 || !group.Status {
		t.Fatalf("campaign group wrong: %+v", group)
	}
	// Invalid numbers are refused, nothing is sent, balance untouched.
	client.ActingAs(&admin).From("/admin/campaigns/create").Post("/admin/campaign-groups", url.Values{
		"name": {"Bad"}, "numbers": {"12345"}, "status": {"1"},
	}).AssertRedirectBackWithErrors("numbers")
	client.ActingAs(&admin).Get("/admin/campaign-groups").AssertOK().AssertInertia("AdminCampaignGroups")
	groupPath := "/admin/campaign-groups/" + strconv.FormatInt(group.ID, 10)
	client.ActingAs(&admin).Get(groupPath + "/edit").AssertOK().AssertInertia("AdminCampaignGroupEdit")
	client.ActingAs(&admin).From("/admin/campaign-groups").Post(groupPath+"/status", url.Values{}).
		AssertRedirectBackWithoutErrors()

	// Campaign Requests: approve/hold/cancel only change status.
	campaign := models.Campaign{
		UserID: customer.ID, SenderLabel: "SoftCents", Body: "Hello",
		Encoding: "gsm7", Segments: 1, RecipientCount: 2,
		TotalCostPaisa: 100, Status: "paused", Source: "campaign",
	}
	if err := model.Create(client.Context(), &campaign); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/admin/campaign-requests").AssertOK().AssertInertia("AdminCampaignRequests")
	campaignPath := "/admin/campaigns/" + strconv.FormatInt(campaign.ID, 10)
	client.ActingAs(&admin).From("/admin/campaign-requests").Post(campaignPath+"/status", url.Values{
		"status": {"queued"},
	}).AssertRedirectBackWithoutErrors()
	campaign, _ = model.Find[models.Campaign](client.Context(), campaign.ID)
	if campaign.Status != "queued" {
		t.Fatalf("approve did not queue campaign: %+v", campaign)
	}
	after, _ := model.Find[models.User](client.Context(), customer.ID)
	if after.BalancePaisa != 50000 {
		t.Fatalf("campaign pages must not deduct balance: %d", after.BalancePaisa)
	}
}

func TestAdminUserCreatePresetsAndShow(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSuperAdmin })
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	customer := client.Create(factories.User, func(u *models.User) {
		u.BalancePaisa = 12345
		u.ParentID = &sp.ID
	})
	sender := models.SenderID{UserID: customer.ID, Name: "SoftCents", Masking: true, Status: "approved"}
	if err := model.Create(client.Context(), &sender); err != nil {
		t.Fatal(err)
	}

	for _, preset := range []string{"sp", "ssp", "user", "admin"} {
		client.ActingAs(&admin).Get("/admin/users/create?users=" + preset).
			AssertOK().AssertInertia("AdminUserCreate")
	}
	client.ActingAs(&customer).Get("/admin/users/create?users=sp").AssertForbidden()

	path := "/admin/users/" + strconv.FormatInt(customer.ID, 10)
	client.ActingAs(&admin).Get(path).AssertOK().AssertInertia("AdminUserShow")
	client.ActingAs(&customer).Get(path).AssertForbidden()
}

func TestAdminWebsitePages(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSuperAdmin })

	modules := []struct{ base, list, create, edit string }{
		{"/admin/blogs", "AdminBlogs", "AdminBlogCreate", "AdminBlogEdit"},
		{"/admin/faqs", "AdminFaqs", "AdminFaqCreate", "AdminFaqEdit"},
		{"/admin/services", "AdminServices", "AdminServiceCreate", "AdminServiceEdit"},
		{"/admin/testimonials", "AdminTestimonials", "AdminTestimonialCreate", "AdminTestimonialEdit"},
	}
	for _, m := range modules {
		client.ActingAs(&admin).Get(m.base).AssertOK().AssertInertia(m.list)
		client.ActingAs(&admin).Get(m.base + "/create").AssertOK().AssertInertia(m.create)
		client.ActingAs(&admin).From(m.base+"/create").Post(m.base, url.Values{
			"title": {"Hello " + m.base}, "body": {"Body text"}, "status": {"1"},
		}).AssertRedirect(m.base)
		item, err := model.Query[models.CMSItem]().WhereEq("title", "Hello "+m.base).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		itemPath := m.base + "/" + strconv.FormatInt(item.ID, 10)
		client.ActingAs(&admin).Get(itemPath + "/edit").AssertOK().AssertInertia(m.edit)
		client.ActingAs(&admin).From(itemPath+"/edit").Put(itemPath, url.Values{
			"title": {"Updated " + m.base}, "body": {"New body"}, "status": {"0"},
		}).AssertRedirect(m.base)
		client.ActingAs(&admin).From(m.base).Post(itemPath+"/status", url.Values{}).
			AssertRedirectBackWithoutErrors()
		item, _ = model.Find[models.CMSItem](client.Context(), item.ID)
		if item.Title != "Updated "+m.base || !item.Status {
			t.Fatalf("website item wrong for %s: %+v", m.base, item)
		}
		client.ActingAs(&admin).From(m.base).Delete(itemPath).AssertRedirectBackWithoutErrors()
	}
	client.AssertDatabaseCount("cms_items", 0)
}

func TestAdminRolesPermissionsEditing(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSuperAdmin })
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	ctx := client.Context()

	client.ActingAs(&admin).Get("/admin/roles").AssertOK().AssertInertia("AdminRoles")
	client.ActingAs(&admin).Get("/admin/roles/create").AssertOK().AssertInertia("AdminRoleCreate")
	client.ActingAs(&admin).Get("/admin/roles/sp/edit").AssertOK().AssertInertia("AdminRoleEdit")
	client.ActingAs(&admin).Get("/admin/permissions").AssertOK().AssertInertia("AdminPermissions")

	// Code default: SP holds users-read.
	allowed, err := permissions.CanEffective(ctx, &sp, models.PermUsersRead)
	if err != nil || !allowed {
		t.Fatalf("SP default users-read: allowed=%v err=%v", allowed, err)
	}
	// Edit the role set without users-read: takes effect immediately.
	without := []string{}
	for _, perm := range models.DefaultRolePermissions(models.RoleSP) {
		if perm != models.PermUsersRead {
			without = append(without, string(perm))
		}
	}
	client.ActingAs(&admin).PutJSON("/admin/roles/sp", map[string]any{
		"permissions": without,
	}).AssertOK()
	allowed, _ = permissions.CanEffective(ctx, &sp, models.PermUsersRead)
	if allowed {
		t.Fatal("role edit did not take effect")
	}
	// Per-user override still works on top of the edited role set.
	if err := permissions.SetOverride(ctx, admin.ID, &sp, models.PermUsersRead, true); err != nil {
		t.Fatal(err)
	}
	allowed, _ = permissions.CanEffective(ctx, &sp, models.PermUsersRead)
	if !allowed {
		t.Fatal("per-user override broken by role edit")
	}
	if err := permissions.ClearOverrides(ctx, sp.ID); err != nil {
		t.Fatal(err)
	}
	// Reset restores the code default.
	client.ActingAs(&admin).From("/admin/roles/sp/edit").Post("/admin/roles/sp/reset", url.Values{}).
		AssertRedirect("/admin/roles")
	allowed, _ = permissions.CanEffective(ctx, &sp, models.PermUsersRead)
	if !allowed {
		t.Fatal("role reset did not restore default")
	}

	// Admin/superadmin are locked.
	client.ActingAs(&admin).From("/admin/roles/admin/edit").Put("/admin/roles/admin", url.Values{
		"permissions": {"dashboard-read"},
	}).AssertRedirectBackWithErrors("permissions")
	client.ActingAs(&admin).From("/admin/roles").Delete("/admin/roles/sp").AssertRedirectBackWithErrors("role")

	// Custom role: create, assign, effective, delete guard.
	client.ActingAs(&admin).PostJSON("/admin/roles", map[string]any{
		"name": "support-staff", "label": "Support Staff",
		"permissions": []string{"dashboard-read", "inbox-read"},
	}).AssertCreated()
	client.ActingAs(&admin).From("/admin/permissions").Post("/admin/permissions/assign-role", url.Values{
		"user_id": {strconv.FormatInt(sp.ID, 10)}, "role": {"support-staff"},
	}).AssertRedirectBackWithoutErrors()
	sp, _ = model.Find[models.User](ctx, sp.ID)
	if sp.Role != "support-staff" {
		t.Fatalf("assign role failed: %+v", sp)
	}
	allowed, _ = permissions.CanEffective(ctx, &sp, models.PermInboxRead)
	if !allowed {
		t.Fatal("custom role permission not effective")
	}
	allowed, _ = permissions.CanEffective(ctx, &sp, models.PermUsersRead)
	if allowed {
		t.Fatal("custom role must not hold ungranted permission")
	}
	client.ActingAs(&admin).From("/admin/roles").Delete("/admin/roles/support-staff").AssertRedirectBackWithErrors("role")
	client.ActingAs(&admin).From("/admin/permissions").Post("/admin/permissions/assign-role", url.Values{
		"user_id": {strconv.FormatInt(sp.ID, 10)}, "role": {"sp"},
	}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).From("/admin/roles").Delete("/admin/roles/support-staff").
		AssertRedirectBackWithoutErrors()
}

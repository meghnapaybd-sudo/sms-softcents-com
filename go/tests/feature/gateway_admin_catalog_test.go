package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/sms"
	"app/tests"
)

// Chunk C parity: send-path per-sender gateway selection, sms gateways
// admin CRUD/balance/assign, currencies + gateway types, blog
// comments, newsletter/contact admin, plans/campaigns admin.
// Everything runs on the mock gateway: no real SMS, no payment, no
// credential values anywhere (env: references only).

func TestSendPathRecordsGatewaySelection(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })
	gateway := models.SmsGateway{Name: "Primary", Driver: "whiteinfobd", Priority: 1, Status: true}
	if err := model.Create(ctx, &gateway); err != nil {
		t.Fatal(err)
	}

	// Action level: a resolved selection is stored on the message row
	// (gateway id/name/driver + provider txn), exactly like PHP sms.*.
	result, err := actions.SendSMS(ctx, &sms.MockGateway{}, sms.Rates{MaskingPaisa: 45, NonMaskingPaisa: 35},
		actions.SendInput{
			UserID: user.ID, SenderLabel: "SoftCents", Masking: true,
			Recipients: []string{"01712345678"}, Body: "hello", Source: "api",
			Gateway: &sms.MockGateway{}, GatewayID: &gateway.ID,
			GatewayName: "Primary", GatewayDriver: "whiteinfobd",
		})
	if err != nil {
		t.Fatal(err)
	}
	if result.GatewayName != "Primary" || result.GatewayDriver != "whiteinfobd" {
		t.Fatalf("result gateway = %q/%q", result.GatewayName, result.GatewayDriver)
	}
	msg, err := model.Query[models.Message]().WhereEq("id", result.MessageIDs[0]).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if msg.GatewayID == nil || *msg.GatewayID != gateway.ID ||
		msg.GatewayName == nil || *msg.GatewayName != "Primary" ||
		msg.GatewayDriver == nil || *msg.GatewayDriver != "whiteinfobd" ||
		msg.ProviderID == nil || msg.GatewayTxnID == nil || *msg.GatewayTxnID != *msg.ProviderID {
		t.Fatalf("message gateway fields = %+v", msg)
	}

	// Queued path: the job re-resolves the recorded gateway row and
	// stamps the txn on completion (mock: no network).
	campaign := models.Campaign{
		UserID: user.ID, SenderLabel: "SoftCents", Body: "queued", Encoding: "gsm7",
		Segments: 1, RecipientCount: 1, Status: "queued", Source: "web",
	}
	if err := model.Create(ctx, &campaign); err != nil {
		t.Fatal(err)
	}
	gwName, gwDriver := "Primary", "whiteinfobd"
	queued := models.Message{
		CampaignID: campaign.ID, UserID: user.ID, Recipient: "8801712345678",
		Body: "queued", Encoding: "gsm7", Segments: 1, Status: "queued",
		GatewayID: &gateway.ID, GatewayName: &gwName, GatewayDriver: &gwDriver,
	}
	if err := model.Create(ctx, &queued); err != nil {
		t.Fatal(err)
	}
	if err := (jobs.SendSmsJob{MessageID: queued.ID}).Handle(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("messages", db.Values{
		"id": queued.ID, "status": "sent", "gateway_id": gateway.ID,
		"gateway_name": "Primary", "gateway_driver": "whiteinfobd",
	})
	done, err := model.Find[models.Message](ctx, queued.ID)
	if err != nil {
		t.Fatal(err)
	}
	if done.GatewayTxnID == nil || done.ProviderID == nil || *done.GatewayTxnID != *done.ProviderID {
		t.Fatalf("queued txn = %+v", done)
	}
}

func TestSendPathSenderGatewayFailClosedWhenNotLive(t *testing.T) {
	// Env selects a real driver but live sending is off: the sender's
	// gateway_id row must be picked and fail closed — no mock send,
	// no balance deduction, no message row.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SMS_GATEWAY":      "anbernet",
		"SMS_GATEWAY_LIVE": "false",
	}))
	ctx := client.Context()
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })
	gateway := models.SmsGateway{Name: "Backup", Driver: "whiteinfobd", Priority: 1, Status: true}
	if err := model.Create(ctx, &gateway); err != nil {
		t.Fatal(err)
	}
	sender := models.SenderID{
		UserID: user.ID, GatewayID: &gateway.ID, Name: "SoftCents",
		Masking: true, Status: "approved",
	}
	if err := model.Create(ctx, &sender); err != nil {
		t.Fatal(err)
	}
	plain, key, err := models.NewAPIKey(user.ID, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &key); err != nil {
		t.Fatal(err)
	}

	client.WithHeader("X-API-Key", plain).
		PostJSON("/api/sms/send", map[string]any{
			"to": "01712345678", "message": "hi", "sender_id": "SoftCents",
		}).AssertStatus(500)
	client.AssertDatabaseCount("messages", 0)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 10000})

	// Compat send path resolves the same way (error envelope, no send).
	client.Get("/api/smsapi?api_key=" + plain + "&number=01712345678&message=hi&senderid=SoftCents").
		AssertOK()
	client.AssertDatabaseCount("messages", 0)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 10000})
}

func TestAdminSmsGatewaysCRUDBalanceAssign(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	customer := client.Create(factories.User)
	sender := models.SenderID{UserID: customer.ID, Name: "SoftCents", Masking: true, Status: "approved"}
	if err := model.Create(ctx, &sender); err != nil {
		t.Fatal(err)
	}

	// Customers cannot reach the admin gateway panel.
	client.ActingAs(&customer).Get("/admin/sms-gateways").AssertForbidden()

	// Literal credential in params is rejected, never stored.
	client.ActingAs(&admin).From("/admin/sms-gateways").Post("/admin/sms-gateways", url.Values{
		"name": {"Bad"}, "driver": {"panel"}, "status": {"true"},
		"params": {`{"api_key":"literal-secret"}`},
	}).AssertRedirectBackWithErrors("params")
	client.AssertDatabaseCount("sms_gateways", 0)

	// env: reference params are accepted.
	client.ActingAs(&admin).From("/admin/sms-gateways").Post("/admin/sms-gateways", url.Values{
		"name": {"Primary"}, "driver": {"whiteinfobd"}, "priority": {"1"}, "status": {"true"},
		"params": {`{"api_key":"env:WHITEINFOBD_API_KEY"}`},
	}).AssertRedirectBackWithoutErrors()
	gateway, err := model.Query[models.SmsGateway]().WhereEq("name", "Primary").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Duplicate name + unknown driver rejected.
	client.ActingAs(&admin).From("/admin/sms-gateways").Post("/admin/sms-gateways", url.Values{
		"name": {"Primary"}, "driver": {"sys"}, "status": {"true"},
	}).AssertRedirectBackWithErrors("name")
	client.ActingAs(&admin).From("/admin/sms-gateways").Post("/admin/sms-gateways", url.Values{
		"name": {"Other"}, "driver": {"nope"}, "status": {"true"},
	}).AssertRedirectBackWithErrors("driver")

	client.ActingAs(&admin).Get("/admin/sms-gateways").AssertOK().AssertInertia("AdminSmsGateways")

	// Balance check under mock: local result, recorded on the row.
	base := "/admin/sms-gateways/" + strconv.FormatInt(gateway.ID, 10)
	client.ActingAs(&admin).Get(base + "/balance").AssertOK().
		AssertJSON(map[string]any{"success": true, "driver": "mock", "formatted": "Mock"})
	client.AssertDatabaseHas("sms_gateways", db.Values{
		"id": gateway.ID, "last_balance_status": "Mock",
	})
	client.ActingAs(&admin).Get("/admin/sms-gateways/balances/all").AssertOK()

	// Assign + unassign sender gateway (PHP assign-gateway shape).
	client.ActingAs(&admin).PostJSON("/admin/sender-ids/assign-gateway", map[string]any{
		"ids": []int64{sender.ID}, "gateway_id": gateway.ID,
	}).AssertOK()
	client.AssertDatabaseHas("sender_ids", db.Values{"id": sender.ID, "gateway_id": gateway.ID})
	client.ActingAs(&admin).PostJSON("/admin/sender-ids/assign-gateway", map[string]any{
		"ids": []int64{sender.ID}, "gateway_id": 99999,
	}).AssertStatus(422)
	client.ActingAs(&admin).PostJSON("/admin/sender-ids/assign-gateway", map[string]any{
		"ids": []int64{sender.ID}, "gateway_id": 0,
	}).AssertOK()
	client.AssertDatabaseHas("sender_ids", db.Values{"id": sender.ID, "gateway_id": nil})

	// Update + toggle + delete-all.
	client.ActingAs(&admin).From("/admin/sms-gateways").Put(base, url.Values{
		"name": {"Primary Renamed"}, "driver": {"whiteinfobd"}, "priority": {"2"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("sms_gateways", db.Values{
		"id": gateway.ID, "name": "Primary Renamed", "priority": 2, "status": false,
	})
	client.ActingAs(&admin).From("/admin/sms-gateways").Post(base+"/toggle-status", nil).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("sms_gateways", db.Values{"id": gateway.ID, "status": true})
	client.ActingAs(&admin).PostJSON("/admin/sms-gateways/delete-all",
		map[string]any{"ids": []int64{}}).AssertStatus(400)
	client.ActingAs(&admin).PostJSON("/admin/sms-gateways/delete-all",
		map[string]any{"ids": []int64{gateway.ID}}).AssertOK()
	client.AssertDatabaseCount("sms_gateways", 0)
}

func TestAdminCurrenciesAndGatewayTypes(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })

	client.ActingAs(&admin).From("/admin/currencies").Post("/admin/currencies", url.Values{
		"name": {"Bangladeshi Taka"}, "code": {"bdt"}, "rate": {"1"},
		"symbol": {"৳"}, "position": {"left"}, "status": {"true"}, "is_default": {"true"},
	}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).From("/admin/currencies").Post("/admin/currencies", url.Values{
		"name": {"US Dollar"}, "code": {"USD"}, "rate": {"0.0085"},
		"symbol": {"$"}, "position": {"left"}, "status": {"true"},
	}).AssertRedirectBackWithoutErrors()
	// Duplicate code rejected.
	client.ActingAs(&admin).From("/admin/currencies").Post("/admin/currencies", url.Values{
		"name": {"Taka Again"}, "code": {"BDT"}, "status": {"true"},
	}).AssertRedirectBackWithErrors("code")

	bdt, err := model.Query[models.Currency]().WhereEq("code", "BDT").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	usd, err := model.Query[models.Currency]().WhereEq("code", "USD").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("currencies", db.Values{"id": bdt.ID, "is_default": true})

	// Default switch is exclusive; default cannot be deleted.
	client.ActingAs(&admin).From("/admin/currencies").
		Post("/admin/currencies/"+strconv.FormatInt(usd.ID, 10)+"/default", nil).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("currencies", db.Values{"id": usd.ID, "is_default": true})
	client.AssertDatabaseHas("currencies", db.Values{"id": bdt.ID, "is_default": false})
	client.ActingAs(&admin).From("/admin/currencies").
		Delete("/admin/currencies/" + strconv.FormatInt(usd.ID, 10)).
		AssertRedirectBackWithErrors("currency")
	client.ActingAs(&admin).Get("/admin/currencies?search=dollar").AssertOK().AssertInertia("AdminCurrencies")
	client.ActingAs(&admin).From("/admin/currencies").
		Delete("/admin/currencies/" + strconv.FormatInt(bdt.ID, 10)).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("currencies", 1)

	// Gateway types CRUD + delete-all.
	client.ActingAs(&admin).From("/admin/gateway-types").Post("/admin/gateway-types", url.Values{
		"name": {"Anbernet"}, "driver": {"anbernet"}, "status": {"true"},
		"inputs": {`[{"name":"account","label":"Account"}]`},
	}).AssertRedirectBackWithoutErrors()
	gtype, err := model.Query[models.GatewayType]().WhereEq("name", "Anbernet").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/admin/gateway-types").AssertOK().AssertInertia("AdminGatewayTypes")
	client.ActingAs(&admin).From("/admin/gateway-types").
		Put("/admin/gateway-types/"+strconv.FormatInt(gtype.ID, 10), url.Values{
			"name": {"Anbernet SMS"}, "driver": {"anbernet"}, "inputs": {`[]`},
		}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("gateway_types", db.Values{"id": gtype.ID, "name": "Anbernet SMS", "status": false})
	client.ActingAs(&admin).PostJSON("/admin/gateway-types/delete-all",
		map[string]any{"ids": []int64{gtype.ID}}).AssertOK()
	client.AssertDatabaseCount("gateway_types", 0)
}

func TestBlogCommentsNewsletterContactAdmin(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	body := "Blog body"
	blog := models.CMSItem{Type: "blog", Slug: "hello-blog", Title: "Hello", Body: &body, Status: true}
	if err := model.Create(ctx, &blog); err != nil {
		t.Fatal(err)
	}

	// Public comment starts pending moderation.
	client.From("/blogs/hello-blog").Post("/blogs/hello-blog/comments", url.Values{
		"name": {"Reader"}, "email": {"reader@example.com"}, "comment": {"Nice post"},
	}).AssertRedirectBackWithoutErrors()
	comment, err := model.Query[models.BlogComment]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if comment.Status || comment.BlogID != blog.ID {
		t.Fatalf("comment = %+v, want pending on blog", comment)
	}
	// Reply to a pending comment is rejected.
	client.From("/blogs/hello-blog").Post("/blogs/hello-blog/comments", url.Values{
		"name": {"Other"}, "email": {"other@example.com"}, "comment": {"Reply"},
		"comment_id": {strconv.FormatInt(comment.ID, 10)},
	}).AssertRedirectBackWithErrors("comment_id")
	// Unknown blog 404s.
	client.Post("/blogs/nope/comments", url.Values{
		"name": {"X"}, "email": {"x@example.com"}, "comment": {"hi"},
	}).AssertNotFound()

	// Admin moderation: list, approve, then a reply is accepted.
	client.ActingAs(&admin).Get("/admin/comments?status=pending").AssertOK().AssertInertia("AdminComments")
	client.ActingAs(&admin).From("/admin/comments").
		Post("/admin/comments/"+strconv.FormatInt(comment.ID, 10)+"/toggle-status", nil).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("blog_comments", db.Values{"id": comment.ID, "status": true})
	client.From("/blogs/hello-blog").Post("/blogs/hello-blog/comments", url.Values{
		"name": {"Other"}, "email": {"other@example.com"}, "comment": {"Reply"},
		"comment_id": {strconv.FormatInt(comment.ID, 10)},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseCount("blog_comments", 2)
	client.Get("/blogs/hello-blog").AssertOK().AssertInertia("BlogShow")

	// Newsletter admin list/delete/delete-all.
	for _, email := range []string{"a@example.com", "b@example.com"} {
		row := models.NewsletterSubscriber{Email: email, Status: "subscribed"}
		if err := model.Create(ctx, &row); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&admin).Get("/admin/newsletters").AssertOK().AssertInertia("AdminNewsletters")
	sub, err := model.Query[models.NewsletterSubscriber]().WhereEq("email", "a@example.com").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).From("/admin/newsletters").
		Delete("/admin/newsletters/" + strconv.FormatInt(sub.ID, 10)).
		AssertRedirectBackWithoutErrors()
	rest, err := model.Query[models.NewsletterSubscriber]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).PostJSON("/admin/newsletters/delete-all",
		map[string]any{"ids": []int64{rest[0].ID}}).AssertOK()
	client.AssertDatabaseCount("newsletter_subscribers", 0)

	// Contact messages: public store -> admin inbox -> read -> delete-all
	// (scoped: other CMS content is never touched).
	client.From("/contact-us").Post("/contact/store", url.Values{
		"name": {"Visitor"}, "email": {"visitor@example.com"},
		"subject": {"Pricing"}, "message": {"Rate koto?"},
	}).AssertRedirectBackWithoutErrors()
	client.ActingAs(&admin).Get("/admin/contact-messages?status=unread").
		AssertOK().AssertInertia("AdminContactMessages")
	msg, err := model.Query[models.CMSItem]().WhereEq("type", "message").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).From("/admin/contact-messages").
		Post("/admin/contact-messages/"+strconv.FormatInt(msg.ID, 10)+"/read", nil).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("cms_items", db.Values{"id": msg.ID, "status": true})
	// A blog id is not a contact message.
	client.ActingAs(&admin).
		Post("/admin/contact-messages/"+strconv.FormatInt(blog.ID, 10)+"/read", nil).
		AssertNotFound()
	client.ActingAs(&admin).PostJSON("/admin/contact-messages/delete-all",
		map[string]any{"ids": []int64{msg.ID, blog.ID}}).AssertOK()
	client.AssertDatabaseMissing("cms_items", db.Values{"id": msg.ID})
	client.AssertDatabaseHas("cms_items", db.Values{"id": blog.ID, "type": "blog"})

	// Comment delete-all.
	comments, err := model.Query[models.BlogComment]().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, len(comments))
	for i, c := range comments {
		ids[i] = c.ID
	}
	client.ActingAs(&admin).PostJSON("/admin/comments/delete-all",
		map[string]any{"ids": ids}).AssertOK()
	client.AssertDatabaseCount("blog_comments", 0)
}

func TestAdminPlansAndCampaigns(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	customer := client.Create(factories.User)

	client.ActingAs(&admin).From("/admin/plans").Post("/admin/plans", url.Values{
		"title": {"Starter"}, "price_paisa": {"50000"}, "total_sms": {"1000"},
		"masking_rate_paisa": {"45"}, "non_masking_rate_paisa": {"30"},
		"duration": {"monthly"}, "allow_api": {"true"}, "status": {"true"},
	}).AssertRedirectBackWithoutErrors()
	plan, err := model.Query[models.Plan]().WhereEq("title", "Starter").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/admin/plans").AssertOK().AssertInertia("AdminPlans")
	base := "/admin/plans/" + strconv.FormatInt(plan.ID, 10)
	client.ActingAs(&admin).From("/admin/plans").Put(base, url.Values{
		"title": {"Starter Plus"}, "price_paisa": {"60000"}, "duration": {"yearly"}, "status": {"true"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("plans", db.Values{"id": plan.ID, "title": "Starter Plus", "duration": "yearly"})
	client.ActingAs(&admin).PostJSON(base+"/status", map[string]any{"status": false}).AssertOK()
	client.AssertDatabaseHas("plans", db.Values{"id": plan.ID, "status": false})
	client.ActingAs(&admin).From("/admin/plans").Post(base+"/status", nil).
		AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("plans", db.Values{"id": plan.ID, "status": true})

	campaign := models.Campaign{
		UserID: customer.ID, SenderLabel: "SoftCents", Body: "promo", Encoding: "gsm7",
		Segments: 1, RecipientCount: 10, TotalCostPaisa: 350, Status: "completed", Source: "web",
	}
	if err := model.Create(ctx, &campaign); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get("/admin/campaigns?status=completed").AssertOK().AssertInertia("AdminCampaigns")
	cbase := "/admin/campaigns/" + strconv.FormatInt(campaign.ID, 10)
	client.ActingAs(&admin).PostJSON(cbase+"/status", map[string]any{"status": "paused"}).AssertOK()
	client.AssertDatabaseHas("campaigns", db.Values{"id": campaign.ID, "status": "paused"})
	client.ActingAs(&admin).PostJSON(cbase+"/status", map[string]any{"status": "bogus"}).AssertStatus(422)
	client.ActingAs(&admin).PostJSON("/admin/campaigns/delete-all",
		map[string]any{"ids": []int64{campaign.ID}}).AssertOK()
	client.AssertDatabaseCount("campaigns", 0)

	client.ActingAs(&admin).PostJSON("/admin/plans/delete-all",
		map[string]any{"ids": []int64{plan.ID}}).AssertOK()
	client.AssertDatabaseCount("plans", 0)
}

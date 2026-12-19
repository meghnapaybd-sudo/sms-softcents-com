package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/currency"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// Currency conversion chunk: display-only conversion from the
// default currency (PHP convert_money/currency_format), user
// preference via users.currency_code, balance/ledger stay BDT paisa.

func TestCurrencyDisplayOnBillingAndPricing(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	symbolBDT, symbolUSD, left := "৳", "$", "left"
	bdt := models.Currency{Name: "Bangladeshi Taka", Code: "BDT", Rate: 1,
		Symbol: &symbolBDT, Position: &left, Status: true, IsDefault: true}
	usd := models.Currency{Name: "US Dollar", Code: "USD", Rate: 0.01,
		Symbol: &symbolUSD, Position: &left, Status: true}
	for _, row := range []*models.Currency{&bdt, &usd} {
		if err := model.Create(ctx, row); err != nil {
			t.Fatal(err)
		}
	}
	plan := models.Plan{Title: "Starter", PricePaisa: 50000, Status: true, Duration: "30 days"}
	if err := model.Create(ctx, &plan); err != nil {
		t.Fatal(err)
	}
	pkg := models.Package{Name: "Pack", PricePaisa: 100000, Active: true}
	if err := model.Create(ctx, &pkg); err != nil {
		t.Fatal(err)
	}

	// No preference: default currency display, paisa untouched.
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 123450 })
	client.ActingAs(&user).Get("/billing").AssertOK().AssertInertia("Billing").
		AssertProp("currency.code", "BDT").
		AssertProp("balance_paisa", 123450).
		AssertProp("balance_display", "৳1,234.50").
		AssertProp("plan_price_displays."+strconv.FormatInt(plan.ID, 10), "৳500.00")

	// Preference set through the existing profile update (no new route).
	client.ActingAs(&user).From("/profile").Put("/profile", url.Values{
		"name": {user.Name}, "email": {user.Email}, "currency_code": {"usd"},
	}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "currency_code": "USD"})

	// Converted display everywhere; stored paisa unchanged.
	user.CurrencyCode = func() *string { s := "USD"; return &s }()
	client.ActingAs(&user).Get("/billing").AssertOK().AssertInertia("Billing").
		AssertProp("currency.code", "USD").
		AssertProp("balance_paisa", 123450).
		AssertProp("balance_display", "$12.35"). // 1234.50 * 0.01, rounded
		AssertProp("plan_price_displays."+strconv.FormatInt(plan.ID, 10), "$5.00")
	client.ActingAs(&user).Get("/pricing").AssertOK().AssertInertia("Pricing").
		AssertProp("currency.code", "USD").
		AssertProp("package_price_displays."+strconv.FormatInt(pkg.ID, 10), "$10.00")

	// Guest pricing falls back to the default currency.
	client.Get("/pricing").AssertOK().AssertInertia("Pricing").
		AssertProp("currency.code", "BDT").
		AssertProp("package_price_displays."+strconv.FormatInt(pkg.ID, 10), "৳1,000.00")

	// Unknown/inactive preference is rejected at profile update and
	// ignored by the resolver (falls back to default).
	client.ActingAs(&user).From("/profile").Put("/profile", url.Values{
		"name": {user.Name}, "email": {user.Email}, "currency_code": {"XXX"},
	}).AssertRedirectBackWithErrors("profile")
	ghost := "XXX"
	conv, err := currency.Resolve(ctx, &models.User{CurrencyCode: &ghost})
	if err != nil {
		t.Fatal(err)
	}
	if conv.Target.Code != "BDT" || conv.FormatPaisa(50000) != "৳500.00" {
		t.Fatalf("ghost preference resolved to %+v", conv)
	}

	// Clearing the preference returns to the default currency.
	client.ActingAs(&user).From("/profile").Put("/profile", url.Values{
		"name": {user.Name}, "email": {user.Email}, "currency_code": {"default"},
	}).AssertRedirectBackWithoutErrors()
	stored, err := model.Query[models.User]().WhereEq("id", user.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stored.CurrencyCode != nil || stored.BalancePaisa != 123450 {
		t.Fatalf("stored user = currency %v balance %d", stored.CurrencyCode, stored.BalancePaisa)
	}
}

func TestCurrencyFallbackWithoutConfiguredCurrencies(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conv, err := currency.Resolve(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if conv.Target.Code != "BDT" || conv.FormatPaisa(50000) != "৳500.00" {
		t.Fatalf("empty catalogue resolved to %+v", conv)
	}
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 50000 })
	client.ActingAs(&user).Get("/billing").AssertOK().AssertInertia("Billing").
		AssertProp("balance_display", "৳500.00")
}

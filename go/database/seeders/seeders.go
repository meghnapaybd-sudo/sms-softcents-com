package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// database seeds local demo data only: placeholder packages (rates are
// scaffold values, to be matched against the live PHP app at parity time)
// and one demo customer. Never run it against production data.
func database(ctx context.Context) error {
	packages := []models.Package{
		{Name: "Starter", PricePaisa: 50000, BalanceCreditPaisa: 50000, MaskingRatePaisa: 45, NonMaskingRatePaisa: 35, ValidityDays: 90, Active: true},
		{Name: "Business", PricePaisa: 200000, BalanceCreditPaisa: 210000, MaskingRatePaisa: 42, NonMaskingRatePaisa: 32, ValidityDays: 180, Active: true},
		{Name: "Enterprise", PricePaisa: 1000000, BalanceCreditPaisa: 1080000, MaskingRatePaisa: 38, NonMaskingRatePaisa: 28, ValidityDays: 365, Active: true},
	}
	for i := range packages {
		if err := model.Create(ctx, &packages[i]); err != nil {
			return err
		}
	}

	// Plans match the public pricing page (2026-12-18): non-masking/masking
	// paisa per SMS Starter 40/80, Basic 39/75, Standard 37/70, Business 35/65.
	plans := []models.Plan{
		{Title: "Starter", PricePaisa: 50000, AllowAPI: true, MaskingRatePaisa: 80, NonMaskingRatePaisa: 40, Duration: "30 days", Status: true},
		{Title: "Basic", PricePaisa: 125000, AllowAPI: true, MaskingRatePaisa: 75, NonMaskingRatePaisa: 39, Duration: "30 days", Status: true},
		{Title: "Standard", PricePaisa: 250000, AllowAPI: true, MaskingRatePaisa: 70, NonMaskingRatePaisa: 37, Duration: "30 days", Status: true},
		{Title: "Business", PricePaisa: 500000, AllowAPI: true, MaskingRatePaisa: 65, NonMaskingRatePaisa: 35, Duration: "30 days", Status: true},
	}
	for i := range plans {
		if err := model.Create(ctx, &plans[i]); err != nil {
			return err
		}
	}

	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
		user.BalancePaisa = 100000
	})
	if err != nil {
		return err
	}

	sender := models.SenderID{UserID: user.ID, Name: "SoftCents", Masking: true, Status: "approved"}
	if err := model.Create(ctx, &sender); err != nil {
		return err
	}

	// CMS demo content (admin edits real content in /admin/cms).
	cms := []models.CMSItem{
		{Type: "page", Slug: "about-us", Title: "About Us", Body: strPtr("SoftCents SMS — masking and non-masking bulk SMS service."), Status: true},
		{Type: "page", Slug: "privacy", Title: "Privacy Policy", Body: strPtr("Your information is kept secure."), Status: true},
		{Type: "page", Slug: "refund", Title: "Refund Policy", Body: strPtr("Write the refund policy here."), Status: true},
		{Type: "page", Slug: "terms", Title: "Terms of Service", Body: strPtr("Write the terms of service here."), Status: true},
		{Type: "page", Slug: "contact-us", Title: "Contact Us", Body: strPtr("Contact us."), Status: true},
		{Type: "faq", Slug: "how-to-send", Title: "How do I send an SMS?", Body: strPtr("Go to the Send SMS page from the dashboard."), Status: true},
		{Type: "service", Slug: "masking-sms", Title: "Masking SMS", Excerpt: strPtr("SMS with your own brand name"), Body: strPtr("Send masking SMS with your Sender ID."), Status: true},
		{Type: "blog", Slug: "welcome", Title: "Welcome to SoftCents SMS", Excerpt: strPtr("Get started"), Body: strPtr("Welcome to SoftCents SMS."), Status: true},
	}
	for i := range cms {
		if err := model.Create(ctx, &cms[i]); err != nil {
			return err
		}
	}
	return nil
}

func strPtr(v string) *string { return &v }

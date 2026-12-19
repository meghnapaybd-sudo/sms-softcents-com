package models

import (
	"time"

	"go.laravel.com/model"
)

// PaymentGateway mirrors live `gateways` structure. Credential values are
// never stored: ConfigRef names the env var / vault entry that holds them.
// Online checkout is mock-only until Sophia approves live wiring.
type PaymentGateway struct {
	model.Model

	ID          int64  `json:"id"`
	UserID      *int64 `json:"user_id"` // null = system, set = reseller-owned
	Name        string `json:"name"`
	Driver      string `json:"driver"`             // piprapay, sslcommerz, bkash, manual, mock
	Mode        string `json:"mode" db:",default"` // sandbox, live
	Status      bool   `json:"status" db:",default"`
	IsManual    bool   `json:"is_manual" db:",default"`
	ChargePaisa int64  `json:"charge_paisa" db:",default"`
	// ChargePercentX100 is the PHP gateways.charge percentage fee x100
	// (150 = 1.50%), kept integer-exact like paisa money.
	ChargePercentX100 int64   `json:"charge_percent_x100" db:",default"`
	Currency          string  `json:"currency" db:",default"`
	ConfigRef         *string `json:"-"`
	Instructions      *string `json:"instructions"`
	// Image is the gateway logo (PHP gateways.image), uploads/gateways/…
	Image         *string   `json:"image"`
	PhoneRequired bool      `json:"phone_required" db:",default"`
	AcceptImg     bool      `json:"accept_img" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (PaymentGateway) TableName() string { return "payment_gateways" }

// OnlinePayment is one checkout attempt (live piprapay_transactions shape).
// Completion credits balance/plan exactly once via the status guard.
type OnlinePayment struct {
	model.Model

	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	GatewayID     *int64    `json:"gateway_id"`
	Driver        string    `json:"driver"`
	PaymentType   string    `json:"payment_type"` // recharge_payment, plan_payment
	PlanID        *int64    `json:"plan_id"`
	AmountPaisa   int64     `json:"amount_paisa"`
	ChargePaisa   int64     `json:"charge_paisa" db:",default"`
	Status        string    `json:"status" db:",default"` // pending, completed, failed
	ProviderRef   *string   `json:"provider_ref"`
	TransactionID *string   `json:"transaction_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (OnlinePayment) TableName() string { return "online_payments" }

// CMSItem is public site content: page, blog, faq, service, testimonial.
type CMSItem struct {
	model.Model

	ID        int64   `json:"id"`
	Type      string  `json:"type"`
	Slug      string  `json:"slug"`
	Title     string  `json:"title"`
	Body      *string `json:"body"`
	Excerpt   *string `json:"excerpt"`
	Image     *string `json:"image"`
	SortOrder int64   `json:"sort_order" db:",default"`
	Status    bool    `json:"status" db:",default"`
	// PHP website-setting fields: blog SEO meta + tags, testimonial
	// satisfy-about + stars.
	MetaTitle       *string   `json:"meta_title"`
	MetaDescription *string   `json:"meta_description"`
	Tags            *string   `json:"tags"`
	SatisfyAbout    *string   `json:"satisfy_about"`
	Star            int64     `json:"star" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (CMSItem) TableName() string { return "cms_items" }

// NewsletterSubscriber is a public newsletter signup.
type NewsletterSubscriber struct {
	model.Model

	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Status    string    `json:"status" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (NewsletterSubscriber) TableName() string { return "newsletter_subscribers" }

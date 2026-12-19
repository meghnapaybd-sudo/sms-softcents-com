package models

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/model"
)

// Package is a purchasable SMS bundle. Prices are paisa; the rates a package
// grants are kept here so a purchase can snapshot them onto the account later.
type Package struct {
	model.Model

	ID                  int64     `json:"id"`
	Name                string    `json:"name"`
	PricePaisa          int64     `json:"price_paisa"`
	BalanceCreditPaisa  int64     `json:"balance_credit_paisa"`
	MaskingRatePaisa    int64     `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64     `json:"non_masking_rate_paisa"`
	ValidityDays        int64     `json:"validity_days" db:",default"`
	Active              bool      `json:"active" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// Transaction is one balance-ledger row. AmountPaisa is signed (negative for
// SMS debits); BalanceAfterPaisa is the running balance after the row.
type Transaction struct {
	model.Model

	ID                int64     `json:"id"`
	UserID            int64     `json:"user_id"`
	CampaignID        *int64    `json:"campaign_id"`
	Type              string    `json:"type"` // sms_debit, topup, package_purchase, refund, adjustment
	AmountPaisa       int64     `json:"amount_paisa"`
	BalanceAfterPaisa int64     `json:"balance_after_paisa"`
	Reference         *string   `json:"reference"` // e.g. a bKash transaction id, once payments land
	Description       *string   `json:"description"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// APIKey authenticates HTTP API sends. Only the SHA-256 hash is stored; the
// plain key is shown to the customer once, at creation.
type APIKey struct {
	model.Model

	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	KeyHash    string     `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (APIKey) TableName() string { return "api_keys" }

// HashAPIKey is the stored form of a plain API key.
func HashAPIKey(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

// NewAPIKey generates a plain key plus the row fields to store for it.
func NewAPIKey(userID int64, name string) (plain string, key APIKey, err error) {
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", APIKey{}, err
	}
	plain = "sc_" + hex.EncodeToString(raw)
	return plain, APIKey{
		UserID:  userID,
		Name:    name,
		Prefix:  plain[:11],
		KeyHash: HashAPIKey(plain),
	}, nil
}

// Plan mirrors live `plans`, money/rates in paisa.
type Plan struct {
	model.Model

	ID                  int64     `json:"id"`
	Title               string    `json:"title"`
	PricePaisa          int64     `json:"price_paisa"`
	AllowAPI            bool      `json:"allow_api" db:",default"`
	MaskingRatePaisa    int64     `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64     `json:"non_masking_rate_paisa"`
	TotalSMS            int64     `json:"total_sms" db:",default"`
	Duration            string    `json:"duration" db:",default"`
	Features            *string   `json:"features"`
	Status              bool      `json:"status" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// PlanSubscribe mirrors live `plan_subscribes` (rate snapshot at purchase).
type PlanSubscribe struct {
	model.Model

	ID                  int64   `json:"id"`
	PlanID              int64   `json:"plan_id"`
	GatewayID           *int64  `json:"gateway_id"`
	UserID              int64   `json:"user_id"`
	InvoiceNo           *string `json:"invoice_no"`
	PricePaisa          int64   `json:"price_paisa"`
	MaskingRatePaisa    int64   `json:"masking_rate_paisa"`
	NonMaskingRatePaisa int64   `json:"non_masking_rate_paisa"`
	TotalSMS            int64   `json:"total_sms" db:",default"`
	Status              string  `json:"status" db:",default"` // pending, approved, rejected
	// PaymentMethod + TransactionID are the PHP subscribe modal fields
	// (Bank/bKash/Rocket/Nagad/Upay + TrxID).
	PaymentMethod *string    `json:"payment_method"`
	TransactionID *string    `json:"transaction_id"`
	ManualData    *string    `json:"manual_data"`
	WillExpire    *time.Time `json:"will_expire"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Plan *Plan `json:"plan,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (PlanSubscribe) TableName() string { return "plan_subscribes" }

// Recharge mirrors live `recharges`: a balance top-up request. Online gateway
// checkout (PipraPay/SSLCommerz/bKash) is not wired yet; manual/admin/reseller
// approval credits the balance exactly once (status guard).
type Recharge struct {
	model.Model

	ID          int64  `json:"id"`
	UserID      int64  `json:"user_id"`
	GatewayID   *int64 `json:"gateway_id"`
	AmountPaisa int64  `json:"amount_paisa"`
	InvoiceNo   string `json:"invoice_no"`
	// PaymentMethod/TransactionID/ProofImage capture the manual
	// checkout proof (PHP manual gateway TrxID + proof image upload).
	PaymentMethod *string `json:"payment_method"`
	TransactionID *string `json:"transaction_id"`
	ProofImage    *string `json:"proof_image"`
	ManualData    *string `json:"manual_data"`
	// Attachment is the payment receipt/screenshot (PHP
	// recharges.attachment), uploads/receipts/… on the public disk.
	Attachment     *string   `json:"attachment"`
	Status         string    `json:"status" db:",default"` // pending, approved, rejected
	Notes          *string   `json:"notes"`
	ResellerID     *int64    `json:"reseller_id"`
	WhmcsReference *string   `json:"whmcs_reference"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

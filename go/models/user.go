package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Role separates platform administrators from SMS customers.
type Role string

// Role values mirror the live PHP `users.role` strings, except the PHP
// customer role `user` is stored as `customer` here. `superadmin` is kept
// distinct from `admin` because the PHP SSO fallback and permission seeding
// treat it as the top role; both count as admins (see IsAdmin).
const (
	RoleSuperAdmin Role = "superadmin"
	RoleAdmin      Role = "admin"
	RoleSP         Role = "sp"
	RoleSSP        Role = "ssp"
	RoleCustomer   Role = "customer"
)

type User struct {
	model.Model

	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Email string  `json:"email"`
	Phone *string `json:"phone"`
	Role  Role    `json:"role" db:",default"`
	// BalancePaisa is the prepaid SMS balance in paisa (100 paisa = 1 taka).
	// Integer money keeps every debit exact; transactions is the ledger.
	BalancePaisa int64 `json:"balance_paisa" db:",default"`
	// CurrencyCode is the preferred display currency (currencies.code);
	// nil = default currency. Display only, never affects the ledger.
	CurrencyCode        *string    `json:"currency_code"`
	ParentID            *int64     `json:"parent_id"`
	MaskingRatePaisa    int64      `json:"masking_rate_paisa" db:",default"`
	NonMaskingRatePaisa int64      `json:"non_masking_rate_paisa" db:",default"`
	AllowAPI            bool       `json:"allow_api" db:",default"`
	Status              string     `json:"status" db:",default"`
	Username            *string    `json:"username"`
	CompanyName         *string    `json:"company_name"`
	ClientID            *string    `json:"client_id"`
	ClientSecretHash    *string    `json:"-"`
	PlanID              *int64     `json:"plan_id"`
	WillExpire          *time.Time `json:"will_expire"`
	Notes               *string    `json:"-"`
	WhiteLabelTitle     *string    `json:"white_label_title"`
	WhiteLabelLogo      *string    `json:"white_label_logo"`
	WhiteLabelFavicon   *string    `json:"white_label_favicon"`
	WhiteLabelPhone     *string    `json:"white_label_phone"`
	WhiteLabelEmail     *string    `json:"white_label_email"`
	WhiteLabelFooter    *string    `json:"white_label_footer"`
	CustomDomain        *string    `json:"custom_domain"`
	Image               *string    `json:"image"`
	Address             *string    `json:"address"`
	Country             *string    `json:"country"`
	LowBlncAlrtPaisa    int64      `json:"low_blnc_alrt_paisa" db:",default"`
	// MailSettings is the PHP users.mail_settings JSON (SP/SSP SMTP config).
	// It contains an SMTP password: never serialize it to the frontend.
	MailSettings    *string    `json:"-"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	SenderIDs    []SenderID    `json:"sender_ids,omitzero" model:"has_many"`
	Contacts     []Contact     `json:"contacts,omitzero" model:"has_many"`
	Campaigns    []Campaign    `json:"campaigns,omitzero" model:"has_many"`
	Transactions []Transaction `json:"transactions,omitzero" model:"has_many"`
	APIKeys      []APIKey      `json:"api_keys,omitzero" model:"has_many"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// IsAdmin reports whether the user is a platform administrator. The live
// PHP app admits both `admin` and `superadmin` to the admin panel.
func (u *User) IsAdmin() bool {
	return u != nil && (u.Role == RoleAdmin || u.Role == RoleSuperAdmin)
}

func (u *User) IsSuperAdmin() bool {
	return u != nil && u.Role == RoleSuperAdmin
}

func (u *User) IsReseller() bool {
	return u != nil && (u.Role == RoleSP || u.Role == RoleSSP || u.IsAdmin())
}

// ResellerOnly guards SP/SSP/admin panels.
func ResellerOnly() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsReseller())
	}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// AdminOnly is the ability guarding the admin area.
func AdminOnly() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}

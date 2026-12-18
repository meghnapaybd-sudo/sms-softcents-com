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

const (
	RoleAdmin    Role = "admin"
	RoleSP       Role = "sp"
	RoleSSP      Role = "ssp"
	RoleCustomer Role = "customer"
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
	BalancePaisa        int64      `json:"balance_paisa" db:",default"`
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
	WhiteLabelPhone     *string    `json:"white_label_phone"`
	WhiteLabelEmail     *string    `json:"white_label_email"`
	WhiteLabelFooter    *string    `json:"white_label_footer"`
	CustomDomain        *string    `json:"custom_domain"`
	EmailVerifiedAt     *time.Time `json:"email_verified_at"`
	Password            string     `json:"-"`
	RememberToken       *string    `json:"-"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`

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

func (u *User) IsAdmin() bool {
	return u != nil && u.Role == RoleAdmin
}

func (u *User) IsReseller() bool {
	return u != nil && (u.Role == RoleSP || u.Role == RoleSSP || u.Role == RoleAdmin)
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

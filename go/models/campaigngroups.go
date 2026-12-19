package models

import (
	"time"

	"go.laravel.com/model"
)

// CampaignGroup mirrors the PHP admin `campaigns` table behind the
// "Create Campaign" / "Campaign Groups" menu: a named numbers list an
// admin maintains (name, numbers, description, status). It is not a
// send — actual bulk sends are Campaign rows, listed under Campaign
// Requests. UserID is the owner the group belongs to (nil = platform).
type CampaignGroup struct {
	model.Model

	ID           int64     `json:"id"`
	UserID       *int64    `json:"user_id"`
	Name         string    `json:"name"`
	Numbers      string    `json:"numbers"` // comma/newline separated, as entered
	TotalNumbers int64     `json:"total_numbers" db:",default"`
	Description  *string   `json:"description"`
	Status       bool      `json:"status" db:",default"` // true = active
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (CampaignGroup) TableName() string { return "campaign_groups" }

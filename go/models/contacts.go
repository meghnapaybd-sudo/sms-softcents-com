package models

import (
	"time"

	"go.laravel.com/model"
)

// Contact is one address-book entry; Phone is stored normalized (8801…).
type Contact struct {
	model.Model

	ID     int64  `json:"id"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	// Email + Status mirror the PHP contacts book columns (user_email,
	// status active/deactive); status defaults active.
	Email     *string   `json:"email"`
	Status    bool      `json:"status" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User   *User          `json:"user,omitzero" model:"belongs_to"`
	Groups []ContactGroup `json:"groups,omitzero" model:"belongs_to_many,table=contact_group_members,parent_column=contact_id,related_column=contact_group_id"`
}

// ContactGroup is a named list of contacts for group SMS.
type ContactGroup struct {
	model.Model

	ID     int64  `json:"id"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	// Status mirrors the PHP groups status (active/deactive).
	Status    bool      `json:"status" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User          *User     `json:"user,omitzero" model:"belongs_to"`
	Contacts      []Contact `json:"contacts,omitzero" model:"belongs_to_many,table=contact_group_members,parent_column=contact_group_id,related_column=contact_id"`
	ContactsCount *int      `json:"contacts_count,omitzero" model:"count"`
}

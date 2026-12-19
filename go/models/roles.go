package models

import (
	"time"

	"go.laravel.com/model"
)

// RoleRecord is a custom role created from the admin Roles page (PHP
// spatie `roles`). Built-in roles (superadmin/admin/sp/ssp/customer)
// live in code (SystemRoles) and are not stored here; a custom role's
// name is what users.role holds for its members.
type RoleRecord struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"` // slug stored in users.role
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (RoleRecord) TableName() string { return "roles" }

// RolePermission is one row of the admin-edited role → permission set.
// Saving a role from the edit page writes one row per known permission
// (granted true/false), so "rows exist" means the DB set is
// authoritative over the code default in permissions.go; deleting the
// rows (Reset) restores the code default. UpdatedBy is the audit trail.
type RolePermission struct {
	model.Model

	ID         int64     `json:"id"`
	Role       string    `json:"role"`
	Permission string    `json:"permission"`
	Granted    bool      `json:"granted" db:",default"`
	UpdatedBy  *int64    `json:"updated_by"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (RolePermission) TableName() string { return "role_permissions" }

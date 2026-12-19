package models

import (
	"time"

	"go.laravel.com/model"
)

// Currency mirrors live PHP `currencies`: name/code unique, exchange
// rate, symbol + position, status and exactly one is_default row
// (admin default action clears the others). Go amounts stay BDT paisa;
// currencies are catalogue/config parity for gateways and display.
type Currency struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Rate      float64   `json:"rate" db:",default"`
	Symbol    *string   `json:"symbol"`
	Position  *string   `json:"position"` // left, right
	Status    bool      `json:"status" db:",default"`
	IsDefault bool      `json:"is_default" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Currency) TableName() string { return "currencies" }

// GatewayType mirrors live PHP `gateway_types`: a gateway family with
// its dynamic input definitions (JSON text, PHP longText `inputs`),
// driver and namespace. SMS gateways reference it via type_id
// (PHP smsgateways.type_id). Inputs describe field names/labels only;
// credential values are never stored here (env: references only).
type GatewayType struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Inputs    string    `json:"inputs"`
	Namespace *string   `json:"namespace"`
	Driver    *string   `json:"driver"`
	Status    bool      `json:"status" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (GatewayType) TableName() string { return "gateway_types" }

// BlogComment mirrors live PHP `comments`: a public comment on a blog
// post (here a cms_items row of type=blog), optionally a reply to
// another comment (PHP comment_id). Status true = approved/visible;
// new public comments start unapproved for admin moderation.
type BlogComment struct {
	model.Model

	ID        int64     `json:"id"`
	BlogID    int64     `json:"blog_id"`
	CommentID *int64    `json:"comment_id"` // parent comment, nil = top level
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Comment   string    `json:"comment"`
	Status    bool      `json:"status" db:",default"` // true = approved
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Blog *CMSItem `json:"blog,omitzero" model:"belongs_to"`
}

func (BlogComment) TableName() string { return "blog_comments" }

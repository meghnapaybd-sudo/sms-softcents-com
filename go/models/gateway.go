package models

import (
	"time"

	"go.laravel.com/model"
)

// SmsGateway mirrors the live PHP `smsgateways` table: one configured
// SMS provider route. Selection is status=true ordered by priority
// (PHP QueueMonitorService / sender-id gateway_id), resolved in
// services.ResolveGateway with env fallback.
//
// Params is the PHP params JSON. Secret values are never stored here:
// secret keys (password, token, api_key, …) must be "env:VAR_NAME"
// references resolved server-side from the environment, and literal
// secret values found in params are ignored (env fallback applies).
// Params is excluded from JSON so it can never leak to the frontend.
type SmsGateway struct {
	model.Model

	ID   int64  `json:"id"`
	Name string `json:"name"`
	// TypeID references gateway_types (PHP smsgateways.type_id).
	TypeID    *int64  `json:"type_id"`
	Driver    string  `json:"driver"` // anbernet, whiteinfobd, sys, panel, twilio
	Namespace *string `json:"namespace"`
	Priority  int64   `json:"priority" db:",default"`
	Status    bool    `json:"status" db:",default"` // true = active/selectable
	Params    *string `json:"-"`
	// StatusAPI/StatusParams mirror the PHP CronSmsStatusController
	// generic DLR endpoint config; kept for parity, driver pollers are
	// preferred (sms/poll.go).
	StatusAPI    *string `json:"-"`
	StatusParams *string `json:"-"`
	// Per-gateway rates in paisa (PHP masking_rate/non_masking_rate).
	MaskingRatePaisa    int64 `json:"masking_rate_paisa" db:",default"`
	NonMaskingRatePaisa int64 `json:"non_masking_rate_paisa" db:",default"`
	// Last provider balance poll result (services.PollGatewayBalance).
	// Nil paisa = provider reported connectivity only, no numeric balance.
	LastBalancePaisa  *int64     `json:"last_balance_paisa"`
	LastBalanceStatus *string    `json:"last_balance_status"`
	LastBalanceAt     *time.Time `json:"last_balance_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (SmsGateway) TableName() string { return "sms_gateways" }

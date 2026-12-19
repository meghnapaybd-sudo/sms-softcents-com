package models

import (
	"time"

	"go.laravel.com/model"
)

// SenderID is a masking sender name (or a non-masking number) a customer may
// send from, once an admin approves it.
type SenderID struct {
	model.Model

	ID     int64 `json:"id"`
	UserID int64 `json:"user_id"`
	// GatewayID routes this sender through a specific sms_gateways row
	// (PHP senderids.gateway_id); nil = default gateway selection.
	GatewayID *int64 `json:"gateway_id"`
	Name      string `json:"name"`
	Masking   bool   `json:"masking" db:",default"`
	// IsDefault marks the sender a user sends from when none is chosen
	// (PHP senderids.is_default); at most one per user (handler-enforced).
	IsDefault bool      `json:"is_default" db:",default"`
	Status    string    `json:"status" db:",default"` // pending, approved, rejected
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (SenderID) TableName() string { return "sender_ids" }

// Campaign is one bulk send: a body, its recipients, and the total charged.
type Campaign struct {
	model.Model

	ID     int64 `json:"id"`
	UserID int64 `json:"user_id"`
	// Name is the campaign name typed on Create Campaign (PHP
	// campaigns name); nil for quick/group/bulk sends.
	Name           *string    `json:"name"`
	SenderID       *int64     `json:"sender_id"`
	SenderLabel    string     `json:"sender_label"`
	Masking        bool       `json:"masking" db:",default"`
	Body           string     `json:"body"`
	Encoding       string     `json:"encoding"`
	Segments       int64      `json:"segments"`
	RecipientCount int64      `json:"recipient_count"`
	TotalCostPaisa int64      `json:"total_cost_paisa"`
	Status         string     `json:"status" db:",default"` // queued, sending, completed, failed
	Source         string     `json:"source" db:",default"` // web, api, file, group, dynamic
	ScheduledAt    *time.Time `json:"scheduled_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Messages []Message `json:"messages,omitzero" model:"has_many"`
}

// Message is one recipient's copy of a campaign, with its delivery (DLR) state.
type Message struct {
	model.Model

	ID         int64   `json:"id"`
	CampaignID int64   `json:"campaign_id"`
	UserID     int64   `json:"user_id"`
	Recipient  string  `json:"recipient"` // normalized 8801…
	Body       string  `json:"body"`
	Encoding   string  `json:"encoding"`
	Segments   int64   `json:"segments"`
	CostPaisa  int64   `json:"cost_paisa"`
	Status     string  `json:"status" db:",default"` // queued, sent, delivered, failed, undelivered
	ProviderID *string `json:"provider_id"`
	// Gateway routing actually used for this message (PHP sms.gateway_*
	// fields): the sms_gateways row, its display name and driver, and
	// the provider transaction id (gateway_txnid mirrors provider_id;
	// mno_txnid is filled by DLR when the operator reports one).
	GatewayID     *int64     `json:"gateway_id"`
	GatewayName   *string    `json:"gateway_name"`
	GatewayDriver *string    `json:"gateway_driver"`
	GatewayTxnID  *string    `json:"gateway_txnid" db:"gateway_txnid"`
	MnoTxnID      *string    `json:"mno_txnid" db:"mno_txnid"`
	DLRStatus     *string    `json:"dlr_status"`
	ScheduledAt   *time.Time `json:"scheduled_at"`
	DLRAt         *time.Time `json:"dlr_at"`
	Error         *string    `json:"error"`
	// Legacy import columns (PHP sms.source/operator/senderid_id/
	// group_id/ip_address), also filled for new sends where known.
	Source         *string `json:"source"`
	Operator       *string `json:"operator"`
	LegacySenderID *int64  `json:"legacy_sender_id"`
	LegacyGroupID  *int64  `json:"legacy_group_id"`
	IPAddress      *string `json:"ip_address"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Campaign *Campaign `json:"campaign,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
}

// Template is a reusable SMS body a customer saved for quick sending,
// mirroring the live PHP `templates` table (name, text, status).
type Template struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Text      string    `json:"text"`
	Status    bool      `json:"status" db:",default"` // true = active
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// SenderIP is a whitelisted sending IP for a customer (live `sender_ips`).
type SenderIP struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	IPAddress string    `json:"ip_address"`
	Browser   *string   `json:"browser"`
	Status    bool      `json:"status" db:",default"` // true = whitelisted
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (SenderIP) TableName() string { return "sender_ips" }

// InboxMessage is an incoming SMS delivered to a customer (live `inbox_messages`).
type InboxMessage struct {
	model.Model

	ID          int64      `json:"id"`
	UserID      *int64     `json:"user_id"`
	GatewayID   *int64     `json:"gateway_id"`
	GatewayType *string    `json:"gateway_type"`
	Sender      string     `json:"sender"`
	Receiver    string     `json:"receiver"`
	Message     string     `json:"message"`
	MessageID   *string    `json:"message_id"`
	SmsStatus   *string    `json:"sms_status"`
	IsRead      bool       `json:"is_read" db:",default"`
	RawData     *string    `json:"raw_data"`
	ReceivedAt  *time.Time `json:"received_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (InboxMessage) TableName() string { return "inbox_messages" }

// SupportTicket mirrors live `support_tickets`.
type SupportTicket struct {
	model.Model

	ID          int64      `json:"id"`
	TicketNo    string     `json:"ticket_no"`
	CbTicketNo  *string    `json:"cb_ticket_no"`
	UserID      int64      `json:"user_id"`
	Department  string     `json:"department"`
	Subject     string     `json:"subject"`
	Message     string     `json:"message"`
	Priority    string     `json:"priority" db:",default"`
	Status      string     `json:"status" db:",default"` // open, answered, customer_reply, closed
	LastReplyAt *time.Time `json:"last_reply_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User    *User                `json:"user,omitzero" model:"belongs_to"`
	Replies []SupportTicketReply `json:"replies,omitzero" model:"has_many"`
}

func (SupportTicket) TableName() string { return "support_tickets" }

// SupportTicketReply mirrors live `support_ticket_replies`.
type SupportTicketReply struct {
	model.Model

	ID         int64     `json:"id"`
	TicketID   int64     `json:"ticket_id"`
	UserID     *int64    `json:"user_id"`
	SenderType string    `json:"sender_type"` // customer, admin
	SenderName *string   `json:"sender_name"`
	Message    string    `json:"message"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Ticket *SupportTicket `json:"ticket,omitzero" model:"belongs_to"`
	User   *User          `json:"user,omitzero" model:"belongs_to"`
}

func (SupportTicketReply) TableName() string { return "support_ticket_replies" }

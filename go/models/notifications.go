package models

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/model"
)

// Notification mirrors the PHP `notifications` table (App\Models\Notification,
// data cast to JSON, soft deletes). NotifiableType keeps the PHP class name
// so live rows import unchanged.
type Notification struct {
	model.Model

	ID             string     `json:"id" db:",uuid"`
	Type           string     `json:"type"`
	NotifiableType string     `json:"notifiable_type"`
	NotifiableID   int64      `json:"notifiable_id"`
	Data           string     `json:"data"` // JSON text, same shape as live `data`
	ReadAt         *time.Time `json:"read_at"`
	DeletedAt      *time.Time `json:"-"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (Notification) TableName() string { return "notifications" }

// NotifiableUser is the PHP morph type for user notifications.
const NotifiableUser = `App\Models\User`

// Notification types for the events this app raises. PHP stored fully
// qualified notification class names; new Go rows use short stable names,
// imported PHP rows keep theirs.
const (
	NotifyTypeRechargeApproved = "recharge_approved"
	NotifyTypeRechargeRejected = "recharge_rejected"
	NotifyTypeSenderApproved   = "sender_id_approved"
	NotifyTypeSenderRejected   = "sender_id_rejected"
	NotifyTypeTicketReply      = "ticket_reply"
	NotifyTypeLowBalance       = "low_balance"
	NotifyTypePlanApproved     = "plan_approved"
)

// Payload decodes the JSON data column (empty map when unset/invalid).
func (n Notification) Payload() map[string]any {
	out := map[string]any{}
	if strings.TrimSpace(n.Data) != "" {
		_ = json.Unmarshal([]byte(n.Data), &out)
	}
	return out
}

// Title/Message/URL read the conventional payload keys the PHP admin
// notification centre uses (data.title / data.message / data.url).
func (n Notification) Title() string   { return payloadString(n.Payload(), "title") }
func (n Notification) Message() string { return payloadString(n.Payload(), "message") }
func (n Notification) URL() string     { return payloadString(n.Payload(), "url") }

func payloadString(payload map[string]any, key string) string {
	if v, ok := payload[key].(string); ok {
		return v
	}
	return ""
}

// NotifyUser creates one database notification for a user. Callers in other
// modules (billing approve, sender approve, ticket reply, low-balance cron)
// use the typed helpers below; a notification failure must never roll back
// the business action, so callers may log-and-ignore the error.
func NotifyUser(ctx context.Context, userID int64, typ, title, message, url string) error {
	data, err := json.Marshal(map[string]any{
		"title": title, "message": message, "url": url,
	})
	if err != nil {
		return err
	}
	row := Notification{
		Type:           typ,
		NotifiableType: NotifiableUser,
		NotifiableID:   userID,
		Data:           string(data),
	}
	return model.Create(ctx, &row)
}

func NotifyRechargeApproved(ctx context.Context, userID, amountPaisa int64) error {
	return NotifyUser(ctx, userID, NotifyTypeRechargeApproved, "Recharge approved",
		fmt.Sprintf("Your recharge has been approved: ৳%.2f has been added to your balance.", float64(amountPaisa)/100),
		"/billing")
}

func NotifySenderIDApproved(ctx context.Context, userID int64, senderID string) error {
	return NotifyUser(ctx, userID, NotifyTypeSenderApproved, "Sender ID approved",
		fmt.Sprintf("Your Sender ID %q has been approved.", senderID), "/sender-ids")
}

func NotifyTicketReplied(ctx context.Context, userID, ticketID int64, ticketNo string) error {
	return NotifyUser(ctx, userID, NotifyTypeTicketReply, "Support ticket reply",
		fmt.Sprintf("You have a new reply on ticket %s.", ticketNo),
		fmt.Sprintf("/tickets/%d", ticketID))
}

func NotifyLowBalance(ctx context.Context, userID, balancePaisa int64) error {
	return NotifyUser(ctx, userID, NotifyTypeLowBalance, "Low balance",
		fmt.Sprintf("Your SMS balance is low: ৳%.2f. Please recharge.", float64(balancePaisa)/100),
		"/billing")
}

// UnreadNotificationCount is the badge count for the current user.
func UnreadNotificationCount(ctx context.Context, userID int64) (int64, error) {
	count, err := model.Query[Notification]().
		WhereEq("notifiable_type", NotifiableUser).
		WhereEq("notifiable_id", userID).
		WhereNull("read_at").
		WhereNull("deleted_at").
		Count(ctx)
	return int64(count), err
}

// MarkAllNotificationsRead mirrors PHP mtReadAll (unreadNotifications update).
func MarkAllNotificationsRead(ctx context.Context, userID int64) error {
	rows, err := model.Query[Notification]().
		WhereEq("notifiable_type", NotifiableUser).
		WhereEq("notifiable_id", userID).
		WhereNull("read_at").
		WhereNull("deleted_at").
		Get(ctx)
	if err != nil {
		return err
	}
	now := time.Now()
	for i := range rows {
		rows[i].ReadAt = &now
		if err := model.Save(ctx, &rows[i]); err != nil {
			return err
		}
	}
	return nil
}

// PasswordResetToken mirrors PHP password_reset_tokens: email primary key,
// bcrypt-hashed token, created_at for expiry. The plain token only ever
// exists in the reset email link.
type PasswordResetToken struct {
	model.Model

	// ID is the email column (PHP primary key); the model layer keys on ID.
	ID        string     `json:"email" db:"email"`
	Token     string     `json:"-"`
	CreatedAt *time.Time `json:"created_at"`
}

func (PasswordResetToken) TableName() string { return "password_reset_tokens" }

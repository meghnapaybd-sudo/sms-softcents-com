// Package actions holds domain operations shared by the web and API handlers.
package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/jobs"
	"app/models"
	"app/sms"
)

// SendInput is one requested send, from the web form or the HTTP API.
type SendInput struct {
	UserID      int64
	SenderID    *int64
	SenderLabel string
	Masking     bool
	Recipients  []string // raw numbers; normalized here
	Body        string
	Source      string // web, api, file, group, dynamic
	// Name is the Create Campaign name snapshot (campaigns.name).
	Name *string
	// Queued records messages as queued and dispatches SendSmsJob per
	// message after commit (PHP SendSmsJob on the sms queue). Balance is
	// still debited up front, exactly like the synchronous path.
	Queued bool
	// ScheduledAt in the future records queued messages with
	// scheduled_at set and does not dispatch until due (scheduler
	// redispatch sweep). Balance debited up front like PHP.
	ScheduledAt *time.Time
	// Gateway is the per-sender resolved gateway (services.
	// ResolveGatewayForSender / ResolveGateway): the sender's
	// gateway_id row decides the driver, with the mock/live-flag
	// fail-closed rules already applied by the resolver. Nil falls
	// back to the gateway argument of SendSMS. GatewayID/Name/Driver
	// describe that selection and are stored on every message row
	// (PHP sms.gateway_* fields); Name/Driver never hold credentials.
	Gateway       sms.Gateway
	GatewayID     *int64
	GatewayName   string
	GatewayDriver string
}

// SendResult reports what a send created and charged.
type SendResult struct {
	Campaign       models.Campaign
	Quote          sms.Quote
	BalanceAfter   int64
	MessageIDs     []int64
	InvalidNumbers []string
	// Gateway selection actually used (see SendInput.Gateway).
	GatewayID     *int64
	GatewayName   string
	GatewayDriver string
}

var ErrNoRecipients = errors.New("actions: no valid recipients")

// SendSMS prices a send, deducts the customer's balance, records the campaign,
// its messages and the ledger row, and hands each message to the gateway —
// all in one transaction, with the user row locked so concurrent sends cannot
// overdraw the balance.
//
// The gateway is the per-sender selection when SendInput.Gateway is set
// (mock by default; a real driver only when SMS_GATEWAY_LIVE and complete
// credentials, otherwise fail-closed). Synchronous sends call it inside
// the transaction as before; queued sends hand off to SendSmsJob, which
// re-resolves the same gateway row after commit.
func SendSMS(ctx context.Context, gateway sms.Gateway, rates sms.Rates, in SendInput) (SendResult, error) {
	valid, invalid := sms.ParseRecipients(strings.Join(in.Recipients, ","))
	if len(invalid) > 0 {
		return SendResult{InvalidNumbers: invalid}, fmt.Errorf("%w: %s", sms.ErrInvalidNumber, strings.Join(invalid, ", "))
	}
	if len(valid) == 0 {
		return SendResult{}, ErrNoRecipients
	}
	if strings.TrimSpace(in.Body) == "" {
		return SendResult{}, errors.New("actions: message body is empty")
	}
	if in.Source == "" {
		in.Source = "web"
	}
	scheduledFuture := in.ScheduledAt != nil && in.ScheduledAt.After(time.Now())
	if scheduledFuture {
		in.Queued = true
	}

	// Per-sender gateway selection wins over the boot-time gateway;
	// the resolver has already applied mock/live fail-closed rules.
	if in.Gateway != nil {
		gateway = in.Gateway
	}

	quote := rates.Price(in.Body, len(valid), in.Masking)

	var result SendResult
	err := db.Transaction(ctx, func(ctx context.Context) error {
		balance, err := db.Table("users").WhereEq("id", in.UserID).LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		entry, err := sms.Debit(balance, quote.CostPaisa)
		if err != nil {
			return err
		}

		campaign := models.Campaign{
			UserID:         in.UserID,
			Name:           in.Name,
			SenderID:       in.SenderID,
			SenderLabel:    in.SenderLabel,
			Masking:        in.Masking,
			Body:           in.Body,
			Encoding:       string(quote.Analysis.Encoding),
			Segments:       int64(quote.Analysis.Segments),
			RecipientCount: int64(len(valid)),
			TotalCostPaisa: quote.CostPaisa,
			Status:         map[bool]string{true: "queued", false: "sending"}[in.Queued],
			Source:         in.Source,
			ScheduledAt:    in.ScheduledAt,
		}
		if err := model.Create(ctx, &campaign); err != nil {
			return err
		}

		messages := make([]models.Message, 0, len(valid))
		for _, recipient := range valid {
			status := "queued"
			var providerID *string
			if !in.Queued {
				sent, err := gateway.Send(ctx, sms.Outbound{
					To: recipient, From: in.SenderLabel, Body: in.Body, Masking: in.Masking,
				})
				if err != nil {
					return err
				}
				status = sent.Status
				providerID = &sent.ProviderID
			}
			var gatewayName, gatewayDriver *string
			if in.GatewayName != "" {
				gatewayName = &in.GatewayName
			}
			if in.GatewayDriver != "" {
				gatewayDriver = &in.GatewayDriver
			}
			messages = append(messages, models.Message{
				CampaignID:    campaign.ID,
				UserID:        in.UserID,
				Recipient:     recipient,
				Body:          in.Body,
				Encoding:      string(quote.Analysis.Encoding),
				Segments:      int64(quote.Analysis.Segments),
				CostPaisa:     quote.CostPaisa / int64(len(valid)),
				Status:        status,
				ProviderID:    providerID,
				GatewayID:     in.GatewayID,
				GatewayName:   gatewayName,
				GatewayDriver: gatewayDriver,
				// PHP gateway_txnid: the provider transaction id,
				// same value as provider_id (DLR lookup key).
				GatewayTxnID:   providerID,
				ScheduledAt:    in.ScheduledAt,
				Source:         &in.Source,
				LegacySenderID: in.SenderID,
			})
		}
		if err := model.CreateMany(ctx, messages); err != nil {
			return err
		}

		if _, err := db.Table("users").WhereEq("id", in.UserID).Decrement(ctx, "balance_paisa", quote.CostPaisa); err != nil {
			return err
		}
		ledger := models.Transaction{
			UserID:            in.UserID,
			CampaignID:        &campaign.ID,
			Type:              "sms_debit",
			AmountPaisa:       entry.AmountPaisa,
			BalanceAfterPaisa: entry.BalanceAfterPaisa,
		}
		if err := model.Create(ctx, &ledger); err != nil {
			return err
		}

		if !in.Queued {
			campaign.Status = "completed"
			if err := model.Save(ctx, &campaign); err != nil {
				return err
			}
		}
		if err := creditResellerProfit(ctx, in, quote, len(valid)); err != nil {
			return err
		}
		result = SendResult{Campaign: campaign, Quote: quote, BalanceAfter: entry.BalanceAfterPaisa, MessageIDs: messageIDs(messages),
			GatewayID: in.GatewayID, GatewayName: in.GatewayName, GatewayDriver: in.GatewayDriver}
		return nil
	})
	if err != nil {
		return result, err
	}
	if in.Queued && !scheduledFuture {
		for _, id := range result.MessageIDs {
			// Best effort: a failed dispatch leaves the message queued for
			// the scheduler's re-dispatch sweep, never lost or double-sent
			// (the job is idempotent on message status).
			_, _ = queue.Dispatch(ctx, jobs.SendSmsJob{MessageID: id})
		}
		// With the sync queue driver the jobs already ran; refresh status.
		if fresh, ferr := model.Query[models.Campaign]().WhereEq("id", result.Campaign.ID).First(ctx); ferr == nil {
			result.Campaign = fresh
		}
	}
	return result, nil
}

func messageIDs(messages []models.Message) []int64 {
	ids := make([]int64, len(messages))
	for i, m := range messages {
		ids[i] = m.ID
	}
	return ids
}

// buyRatePaisa is a reseller's own per-segment buy rate, with the PHP
// defaults when unset (SP 55/28, SSP 62/32, admin gateway cost 45/24).
func buyRatePaisa(u models.User, masking bool) int64 {
	rate := u.NonMaskingRatePaisa
	def := int64(28)
	switch u.Role {
	case models.RoleSSP:
		def = 32
	case models.RoleAdmin, models.RoleSuperAdmin:
		def = 24
	}
	if masking {
		rate = u.MaskingRatePaisa
		def = 55
		switch u.Role {
		case models.RoleSSP:
			def = 62
		case models.RoleAdmin, models.RoleSuperAdmin:
			def = 45
		}
	}
	if rate <= 0 {
		return def
	}
	return rate
}

// creditResellerProfit mirrors PHP ResellerProfitService::creditForSend:
// each ancestor earns (child rate - own buy rate) x parts, positive only,
// credited with a ledger row inside the send transaction.
func creditResellerProfit(ctx context.Context, in SendInput, quote sms.Quote, recipients int) error {
	parts := int64(quote.Analysis.Segments) * int64(recipients)
	if parts <= 0 {
		return nil
	}
	childRate := quote.CostPaisa / parts
	sender, err := model.Query[models.User]().WhereEq("id", in.UserID).First(ctx)
	if err != nil {
		return err
	}
	parentID := sender.ParentID
	for depth := 0; parentID != nil && depth < 4; depth++ {
		parent, err := model.Query[models.User]().WhereEq("id", *parentID).First(ctx)
		if err != nil {
			return err
		}
		buy := buyRatePaisa(parent, in.Masking)
		if margin := (childRate - buy) * parts; margin > 0 {
			balance, err := db.Table("users").WhereEq("id", parent.ID).LockForUpdate().Value[int64](ctx, "balance_paisa")
			if err != nil {
				return err
			}
			if _, err := db.Table("users").WhereEq("id", parent.ID).Increment(ctx, "balance_paisa", margin); err != nil {
				return err
			}
			desc := fmt.Sprintf("Reseller profit: %d SMS of %s", parts, sender.Email)
			ledger := models.Transaction{
				UserID: parent.ID, Type: "reseller_profit", AmountPaisa: margin,
				BalanceAfterPaisa: balance + margin, Description: &desc,
			}
			if err := model.Create(ctx, &ledger); err != nil {
				return err
			}
		}
		childRate = buy
		parentID = parent.ParentID
	}
	return nil
}

// CreditBalance tops a balance up and writes the ledger row atomically. It is
// the seam package purchases and bKash payments will call once they land;
// nothing calls it with real money yet.
func CreditBalance(ctx context.Context, userID, amountPaisa int64, txType, reference string) (int64, error) {
	var after int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		balance, err := db.Table("users").WhereEq("id", userID).LockForUpdate().Value[int64](ctx, "balance_paisa")
		if err != nil {
			return err
		}
		entry, err := sms.Credit(balance, amountPaisa)
		if err != nil {
			return err
		}
		if _, err := db.Table("users").WhereEq("id", userID).Increment(ctx, "balance_paisa", amountPaisa); err != nil {
			return err
		}
		var ref *string
		if reference != "" {
			ref = &reference
		}
		ledger := models.Transaction{
			UserID:            userID,
			Type:              txType,
			AmountPaisa:       entry.AmountPaisa,
			BalanceAfterPaisa: entry.BalanceAfterPaisa,
			Reference:         ref,
		}
		if err := model.Create(ctx, &ledger); err != nil {
			return err
		}
		after = entry.BalanceAfterPaisa
		return nil
	})
	return after, err
}

// ApplyDLR records a delivery report against the message the provider names.
// It only updates status fields; it never charges or refunds by itself.
func ApplyDLR(ctx context.Context, providerID, dlrStatus string) (models.Message, error) {
	message, err := model.Query[models.Message]().WhereEq("provider_id", providerID).First(ctx)
	if err != nil {
		return models.Message{}, err
	}

	status := message.Status
	switch strings.ToLower(strings.TrimSpace(dlrStatus)) {
	case "delivered", "delivrd", "success":
		status = "delivered"
	case "failed", "undelivered", "undeliv", "expired", "rejected":
		status = "undelivered"
	case "sent", "submitted", "accepted":
		status = "sent"
	}

	now := date.Now(ctx)
	message.Status = status
	message.DLRStatus = &dlrStatus
	message.DLRAt = &now
	if err := model.Save(ctx, &message); err != nil {
		return models.Message{}, err
	}
	return message, nil
}

package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/sms"
)

// Poll orchestration: inbox sync, provider balance recording and DLR
// status polling. All three take the resolved GatewaySelection so the
// mock/disabled fail-closed behaviour is inherited: mock polls locally
// with no network, disabled/unsupported drivers return an error and
// write nothing.

// SyncResult reports one inbox sync (PHP syncAnbernet count/total).
type SyncResult struct {
	Fetched    int
	Inserted   int
	Duplicates int
	Skipped    int
}

// SyncInbox polls the gateway's incoming messages and inserts new ones
// into inbox_messages with dedupe (PHP InboxService::storeMessage):
// provider message_id when present, else exact
// sender+receiver+body+received_at. The owner is resolved by matching
// the receiver against sender_ids (clean, raw, and 88-stripped forms);
// unmatched messages stay unassigned for admin triage.
func SyncInbox(ctx context.Context, sel GatewaySelection) (SyncResult, error) {
	poller, ok := sel.Gateway.(sms.InboxPoller)
	if !ok {
		return SyncResult{}, fmt.Errorf("%w: %s incoming poll", sms.ErrPollUnsupported, sel.Driver)
	}
	incoming, err := poller.PollIncoming(ctx)
	if err != nil {
		return SyncResult{}, err
	}
	result := SyncResult{Fetched: len(incoming)}
	seen := map[string]bool{}
	for _, msg := range incoming {
		sender := cleanNumber(msg.Sender)
		receiver := cleanNumber(msg.Receiver)
		if sender == "" || strings.TrimSpace(msg.Body) == "" {
			result.Skipped++
			continue
		}
		receivedAt := msg.ReceivedAt
		if receivedAt.IsZero() {
			receivedAt = date.Now(ctx)
		}
		key := dedupeKey(msg.ProviderID, sender, receiver, msg.Body, receivedAt)
		if seen[key] {
			result.Duplicates++
			continue
		}
		seen[key] = true
		exists, err := inboxExists(ctx, msg.ProviderID, sender, receiver, msg.Body, receivedAt)
		if err != nil {
			return result, err
		}
		if exists {
			result.Duplicates++
			continue
		}
		row := models.InboxMessage{
			GatewayID:   sel.GatewayID,
			GatewayType: &sel.Driver,
			Sender:      sender,
			Receiver:    receiver,
			Message:     msg.Body,
			IsRead:      false,
			ReceivedAt:  &receivedAt,
		}
		if msg.ProviderID != "" {
			id := msg.ProviderID
			row.MessageID = &id
		}
		status := "RECEIVED"
		row.SmsStatus = &status
		if len(msg.Raw) > 0 {
			raw := string(msg.Raw)
			row.RawData = &raw
		}
		if ownerID, err := inboxOwnerID(ctx, receiver, msg.Receiver); err != nil {
			return result, err
		} else {
			row.UserID = ownerID
		}
		if err := model.Create(ctx, &row); err != nil {
			return result, err
		}
		result.Inserted++
	}
	return result, nil
}

func dedupeKey(providerID, sender, receiver, body string, receivedAt time.Time) string {
	if providerID != "" {
		return "id:" + providerID
	}
	return fmt.Sprintf("exact:%s|%s|%s|%d", sender, receiver, body, receivedAt.Unix())
}

func inboxExists(ctx context.Context, providerID, sender, receiver, body string, receivedAt time.Time) (bool, error) {
	query := model.Query[models.InboxMessage]()
	if providerID != "" {
		query = query.WhereEq("message_id", providerID)
	} else {
		query = query.WhereEq("sender", sender).WhereEq("receiver", receiver).
			WhereEq("message", body).WhereEq("received_at", receivedAt)
	}
	count, err := query.Count(ctx)
	return count > 0, err
}

// inboxOwnerID matches the receiver to a sender ID row (PHP
// storeMessage senderid lookup) and returns its owner, if any.
func inboxOwnerID(ctx context.Context, cleanReceiver, rawReceiver string) (*int64, error) {
	candidates := []string{cleanReceiver, rawReceiver, strings.TrimPrefix(cleanReceiver, "88")}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		row, err := model.Query[models.SenderID]().WhereEq("name", candidate).First(ctx)
		if err == nil {
			return &row.UserID, nil
		}
	}
	return nil, nil
}

// cleanNumber keeps digits and normalizes a local 01… sender to 8801…
// (PHP storeMessage); non-numeric sender IDs pass through trimmed.
func cleanNumber(raw string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, raw)
	if digits == "" {
		return strings.TrimSpace(raw)
	}
	if len(digits) == 11 && strings.HasPrefix(digits, "01") {
		return "88" + digits
	}
	return digits
}

// PollGatewayBalance checks the provider balance and, when the
// selection came from a DB row, records it on sms_gateways
// (last_balance_*). A provider-reported failure is recorded too and
// returned as a result, not an error; transport/config errors return
// an error and record the failure status when a row exists.
func PollGatewayBalance(ctx context.Context, sel GatewaySelection) (sms.BalanceResult, error) {
	checker, ok := sel.Gateway.(sms.BalanceChecker)
	if !ok {
		return sms.BalanceResult{}, fmt.Errorf("%w: %s balance", sms.ErrPollUnsupported, sel.Driver)
	}
	result, err := checker.CheckBalance(ctx)
	if sel.GatewayID != nil {
		if recordErr := recordBalance(ctx, *sel.GatewayID, result, err); recordErr != nil && err == nil {
			return result, recordErr
		}
	}
	return result, err
}

func recordBalance(ctx context.Context, gatewayID int64, result sms.BalanceResult, pollErr error) error {
	row, err := model.Find[models.SmsGateway](ctx, gatewayID)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	row.LastBalanceAt = &now
	status := result.Formatted
	if pollErr != nil {
		status = "Error"
		row.LastBalancePaisa = nil
	} else if result.BalanceTaka != nil {
		paisa := int64(math.Round(*result.BalanceTaka * 100))
		row.LastBalancePaisa = &paisa
	} else {
		row.LastBalancePaisa = nil
	}
	if status != "" {
		row.LastBalanceStatus = &status
	}
	return model.Save(ctx, &row)
}

// DLRPollResult reports one DLR poll batch.
type DLRPollResult struct {
	Checked int
	Updated int
}

// PollDLRs fetches delivery reports for the oldest sent messages that
// have a provider ID and applies terminal/sent statuses (PHP
// CronSmsStatusController batch, driver-based instead of the generic
// status_api). Like the DLR webhook (actions.ApplyDLR) it only updates
// status fields — no charge/refund is made here. "queued" reports are
// ignored so a poll never regresses a sent message.
func PollDLRs(ctx context.Context, sel GatewaySelection, limit int) (DLRPollResult, error) {
	poller, ok := sel.Gateway.(sms.DLRPoller)
	if !ok {
		return DLRPollResult{}, fmt.Errorf("%w: %s dlr poll", sms.ErrPollUnsupported, sel.Driver)
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	messages, err := model.Query[models.Message]().
		WhereEq("status", "sent").
		WhereNotNull("provider_id").
		Oldest("id").Limit(limit).Get(ctx)
	if err != nil {
		return DLRPollResult{}, err
	}
	if len(messages) == 0 {
		return DLRPollResult{}, nil
	}
	ids := make([]string, 0, len(messages))
	byProviderID := make(map[string]*models.Message, len(messages))
	for i := range messages {
		id := *messages[i].ProviderID
		ids = append(ids, id)
		byProviderID[id] = &messages[i]
	}
	dlrs, err := poller.PollDLR(ctx, ids)
	result := DLRPollResult{Checked: len(ids)}
	// Apply whatever reports arrived even if a later provider call in
	// the batch failed; the error is still returned to the caller.
	for _, dlr := range dlrs {
		message, ok := byProviderID[dlr.ProviderID]
		if !ok {
			continue
		}
		updated, applyErr := applyPolledDLR(ctx, message, dlr)
		if applyErr != nil {
			return result, errors.Join(err, applyErr)
		}
		if updated {
			result.Updated++
		}
	}
	return result, err
}

// applyPolledDLR mirrors actions.ApplyDLR status semantics (services
// cannot import actions: actions -> jobs -> services would cycle).
func applyPolledDLR(ctx context.Context, message *models.Message, dlr sms.DLR) (bool, error) {
	status := message.Status
	switch dlr.Status {
	case "delivered":
		status = "delivered"
	case "failed", "undelivered":
		status = "undelivered"
	case "sent":
		status = "sent"
	default: // queued/unknown: never regress, nothing to record
		return false, nil
	}
	now := date.Now(ctx)
	raw := dlr.RawStatus
	if raw == "" {
		raw = dlr.Status
	}
	changed := message.Status != status
	message.Status = status
	message.DLRStatus = &raw
	message.DLRAt = &now
	if err := model.Save(ctx, message); err != nil {
		return false, err
	}
	return changed, nil
}

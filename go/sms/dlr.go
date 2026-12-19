package sms

import (
	"errors"
	"net/url"
	"strings"
)

// DLR is a normalized delivery report from any provider callback or
// status poll. Status uses the app's message vocabulary: delivered,
// undelivered, failed, sent, queued.
type DLR struct {
	Driver     string
	ProviderID string
	// Status is normalized (see above); RawStatus is what the provider
	// actually sent, kept for logs/audits.
	Status    string
	RawStatus string
	// Recipient is the destination number when the callback carries one.
	Recipient string
}

var ErrDLRUnrecognized = errors.New("sms: unrecognized DLR payload")

// ParseDLR extracts a delivery report from provider callback parameters
// (query string or form body). Field names differ per provider:
//
//   - anbernet: messageid + status/dlr_status (numeric "4" = delivered,
//     matching the PHP cron status_value default)
//   - whiteinfobd: message_id/id + status
//   - sys: MessageId/id + Status ("0" = accepted/sent)
//   - panel: message_id/MessageId + status or errorCode (0 = accepted)
//   - twilio: MessageSid + MessageStatus (delivered/undelivered/failed/…)
//
// An unknown driver still parses with the generic field sets. A payload
// with no provider message ID is an error; an unrecognized status word
// normalizes to "sent" only when it clearly means accepted, otherwise
// the raw value is preserved and Status is "queued" (never silently
// claim delivery).
func ParseDLR(driver string, params url.Values) (DLR, error) {
	get := func(keys ...string) string {
		for _, key := range keys {
			if value := strings.TrimSpace(params.Get(key)); value != "" {
				return value
			}
		}
		// Providers are inconsistent about casing; fall back to a
		// case-insensitive scan.
		for _, key := range keys {
			for name, values := range params {
				if strings.EqualFold(name, key) && len(values) > 0 {
					if value := strings.TrimSpace(values[0]); value != "" {
						return value
					}
				}
			}
		}
		return ""
	}

	dlr := DLR{Driver: strings.ToLower(strings.TrimSpace(driver))}
	dlr.ProviderID = get("messageid", "message_id", "MessageId", "MessageSid",
		"sid", "campaign_id", "id")
	if dlr.ProviderID == "" {
		return DLR{}, ErrDLRUnrecognized
	}
	dlr.Recipient = get("msisdn", "number", "mobile", "To", "to", "recipient", "destaddr")
	dlr.RawStatus = get("MessageStatus", "dlr_status", "status", "Status",
		"delivery_status", "errorCode", "ErrorCode")
	dlr.Status = normalizeDLRStatus(dlr.Driver, dlr.RawStatus)
	return dlr, nil
}

func normalizeDLRStatus(driver, raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "delivered", "delivery_success", "success", "delivrd":
		return "delivered"
	case "undelivered", "undeliv", "not_delivered":
		return "undelivered"
	case "failed", "failure", "error", "rejected", "expired", "deleted":
		return "failed"
	case "sent", "accepted", "processing", "submitted":
		return "sent"
	case "queued", "queue", "pending", "sending", "scheduled", "":
		return "queued"
	case "4":
		// PHP cron DLR polling: status_value "4" means success.
		return "delivered"
	case "0":
		// Sys Status "0" and Panel errorCode 0 mean accepted.
		if driver == "sys" || driver == "panel" || driver == "panelsms" {
			return "sent"
		}
		return "queued"
	default:
		return "queued"
	}
}

// Package sms holds the pure, testable SMS domain logic: message segment
// counting, Bangladeshi mobile number handling, pricing, balance ledger
// arithmetic, and the gateway boundary. It performs no I/O of its own; the
// default gateway is a mock that never touches the network.
package sms

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
)

// Encoding is the wire encoding an SMS body needs.
type Encoding string

const (
	EncodingGSM7 Encoding = "gsm7"
	EncodingUCS2 Encoding = "ucs2"
)

// Analysis describes how a message body segments on the wire.
type Analysis struct {
	Encoding Encoding `json:"encoding"`
	// Units is septets for GSM-7 (extension characters count double) and
	// UTF-16 code units for UCS-2 (so Bangla combining marks each count).
	Units    int `json:"units"`
	Segments int `json:"segments"`
}

// gsm7Basic is the GSM 03.38 default alphabet (excluding the escape septet).
const gsm7Basic = "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà"

// gsm7Extension characters are sent as escape + character, so each costs two septets.
const gsm7Extension = "\f^{}\\[~]|€"

var (
	gsm7BasicSet     = runeSet(gsm7Basic)
	gsm7ExtensionSet = runeSet(gsm7Extension)
)

func runeSet(s string) map[rune]bool {
	set := make(map[rune]bool, len(s))
	for _, r := range s {
		set[r] = true
	}
	return set
}

// Analyze counts segments for body. A single GSM-7 SMS holds 160 septets and
// concatenated parts hold 153; UCS-2 (e.g. Bangla) holds 70, then 67.
func Analyze(body string) Analysis {
	if body == "" {
		return Analysis{Encoding: EncodingGSM7, Units: 0, Segments: 0}
	}

	septets := 0
	for _, r := range body {
		switch {
		case gsm7BasicSet[r]:
			septets++
		case gsm7ExtensionSet[r]:
			septets += 2
		default:
			units := 0
			for _, r := range body {
				if r > 0xFFFF {
					units += 2
				} else {
					units++
				}
			}
			return Analysis{Encoding: EncodingUCS2, Units: units, Segments: segments(units, 70, 67)}
		}
	}

	return Analysis{Encoding: EncodingGSM7, Units: septets, Segments: segments(septets, 160, 153)}
}

func segments(units, single, concatenated int) int {
	if units <= single {
		return 1
	}
	return (units + concatenated - 1) / concatenated
}

var ErrInvalidNumber = errors.New("sms: invalid Bangladeshi mobile number")

// NormalizeNumber validates a Bangladeshi mobile number and returns it in
// international form without a plus, e.g. 8801712345678. It accepts local
// (01712345678), bare (1712345678), +880…, 880… and 00880… spellings, with
// spaces, dashes and parentheses ignored.
func NormalizeNumber(raw string) (string, error) {
	s := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '-', '(', ')', '\t':
			return -1
		}
		return r
	}, strings.TrimSpace(raw))
	s = strings.TrimPrefix(s, "+")
	s = strings.TrimPrefix(s, "00")

	switch {
	case strings.HasPrefix(s, "880"):
		// already international
	case strings.HasPrefix(s, "0"):
		s = "88" + s
	case strings.HasPrefix(s, "1"):
		s = "880" + s
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidNumber, raw)
	}

	// 8801[3-9] followed by eight digits.
	if len(s) != 13 || !strings.HasPrefix(s, "8801") || s[4] < '3' || s[4] > '9' {
		return "", fmt.Errorf("%w: %q", ErrInvalidNumber, raw)
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("%w: %q", ErrInvalidNumber, raw)
		}
	}
	return s, nil
}

// ParseRecipients splits free-form input (commas, semicolons, whitespace or
// newlines), normalizes and de-duplicates numbers, and reports the entries
// that are not valid Bangladeshi mobile numbers.
func ParseRecipients(input string) (valid []string, invalid []string) {
	seen := map[string]bool{}
	fields := strings.FieldsFunc(input, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r' || r == '\t' || r == ' '
	})
	for _, field := range fields {
		number, err := NormalizeNumber(field)
		if err != nil {
			invalid = append(invalid, field)
			continue
		}
		if !seen[number] {
			seen[number] = true
			valid = append(valid, number)
		}
	}
	return valid, invalid
}

// Rates are per-segment prices in paisa (1 taka = 100 paisa), so all money
// arithmetic stays in integers.
type Rates struct {
	MaskingPaisa    int64 `json:"masking_paisa"`
	NonMaskingPaisa int64 `json:"non_masking_paisa"`
}

// Quote is the priced shape of one send.
type Quote struct {
	Analysis   Analysis `json:"analysis"`
	Recipients int      `json:"recipients"`
	Masking    bool     `json:"masking"`
	RatePaisa  int64    `json:"rate_paisa"`
	CostPaisa  int64    `json:"cost_paisa"`
}

// Price quotes a send of body to recipientCount numbers.
func (r Rates) Price(body string, recipientCount int, masking bool) Quote {
	rate := r.NonMaskingPaisa
	if masking {
		rate = r.MaskingPaisa
	}
	analysis := Analyze(body)
	return Quote{
		Analysis:   analysis,
		Recipients: recipientCount,
		Masking:    masking,
		RatePaisa:  rate,
		CostPaisa:  int64(analysis.Segments) * int64(recipientCount) * rate,
	}
}

var ErrInsufficientBalance = errors.New("sms: insufficient balance")

// LedgerEntry is one signed balance movement. AmountPaisa is negative for a
// debit and positive for a credit; BalanceAfterPaisa is the running balance.
type LedgerEntry struct {
	AmountPaisa       int64
	BalanceAfterPaisa int64
}

// Debit checks balance against amount and returns the ledger entry for the
// deduction, or ErrInsufficientBalance without changing anything.
func Debit(balancePaisa, amountPaisa int64) (LedgerEntry, error) {
	if amountPaisa < 0 {
		return LedgerEntry{}, fmt.Errorf("sms: debit amount must not be negative: %d", amountPaisa)
	}
	if balancePaisa < amountPaisa {
		return LedgerEntry{}, ErrInsufficientBalance
	}
	return LedgerEntry{AmountPaisa: -amountPaisa, BalanceAfterPaisa: balancePaisa - amountPaisa}, nil
}

// Credit returns the ledger entry for topping balance up by amount.
func Credit(balancePaisa, amountPaisa int64) (LedgerEntry, error) {
	if amountPaisa < 0 {
		return LedgerEntry{}, fmt.Errorf("sms: credit amount must not be negative: %d", amountPaisa)
	}
	return LedgerEntry{AmountPaisa: amountPaisa, BalanceAfterPaisa: balancePaisa + amountPaisa}, nil
}

// Outbound is one message handed to a gateway.
type Outbound struct {
	To      string
	From    string
	Body    string
	Masking bool
}

// Result is a gateway's acceptance of one message.
type Result struct {
	ProviderID string
	Status     string
}

// Gateway is the boundary to an SMS provider. MockGateway is the default;
// real provider drivers (drivers.go) sit behind this interface and only
// send when explicitly selected, configured, and live-enabled.
type Gateway interface {
	Send(ctx context.Context, msg Outbound) (Result, error)
}

// MockGateway accepts every message locally. It never makes a network call,
// so no real SMS can leave through it and no provider balance is touched.
// The poll fields seed the fake poll behaviour (poll.go) for tests; the
// zero value polls empty/successful.
type MockGateway struct {
	sequence atomic.Int64

	Incoming []IncomingMessage
	Balance  *BalanceResult
	DLRs     []DLR
	PollErr  error
}

func (g *MockGateway) Send(_ context.Context, msg Outbound) (Result, error) {
	sum := sha256.Sum256([]byte(msg.From + "|" + msg.To + "|" + msg.Body))
	id := fmt.Sprintf("mock-%d-%s", g.sequence.Add(1), hex.EncodeToString(sum[:6]))
	return Result{ProviderID: id, Status: "sent"}, nil
}

// DisabledGateway fails closed: it is used when SMS_GATEWAY names a real
// provider that is not live-enabled or not fully configured, so a
// half-configured provider can never silently send.
type DisabledGateway struct{ Name string }

func (g DisabledGateway) Send(_ context.Context, _ Outbound) (Result, error) {
	return Result{}, fmt.Errorf("sms: gateway %q is not live-enabled/configured; sending is disabled", g.Name)
}

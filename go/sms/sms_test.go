package sms

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestAnalyzeGSM7(t *testing.T) {
	cases := []struct {
		body     string
		units    int
		segments int
	}{
		{"", 0, 0},
		{"Hello", 5, 1},
		{strings.Repeat("a", 160), 160, 1},
		{strings.Repeat("a", 161), 161, 2},
		{strings.Repeat("a", 306), 306, 2},
		{strings.Repeat("a", 307), 307, 3},
		{"Price €5 {ok}", 16, 1}, // €, { and } are extension chars: 2 septets each
	}
	for _, tc := range cases {
		got := Analyze(tc.body)
		if got.Encoding != EncodingGSM7 || got.Units != tc.units || got.Segments != tc.segments {
			t.Errorf("Analyze(%q) = %+v, want gsm7 %d units %d segments", tc.body, got, tc.units, tc.segments)
		}
	}
}

func TestAnalyzeBanglaUCS2(t *testing.T) {
	// "আসসালামু আলাইকুম" — every Bangla code point (incl. combining marks) is one UCS-2 unit.
	body := "আসসালামু আলাইকুম"
	got := Analyze(body)
	if got.Encoding != EncodingUCS2 {
		t.Fatalf("Analyze(%q) encoding = %s, want ucs2", body, got.Encoding)
	}
	if got.Units != len([]rune(body)) || got.Segments != 1 {
		t.Errorf("Analyze(%q) = %+v, want %d units 1 segment", body, got, len([]rune(body)))
	}

	if got := Analyze(strings.Repeat("অ", 70)); got.Segments != 1 {
		t.Errorf("70 UCS-2 units = %d segments, want 1", got.Segments)
	}
	if got := Analyze(strings.Repeat("অ", 71)); got.Segments != 2 {
		t.Errorf("71 UCS-2 units = %d segments, want 2", got.Segments)
	}
	if got := Analyze(strings.Repeat("অ", 134)); got.Segments != 2 {
		t.Errorf("134 UCS-2 units = %d segments, want 2", got.Segments)
	}
	if got := Analyze(strings.Repeat("অ", 135)); got.Segments != 3 {
		t.Errorf("135 UCS-2 units = %d segments, want 3", got.Segments)
	}
	// One Bangla character flips an otherwise-English message to UCS-2.
	if got := Analyze("Hello অ"); got.Encoding != EncodingUCS2 || got.Units != 7 {
		t.Errorf("mixed body = %+v, want ucs2 7 units", got)
	}
}

func TestNormalizeNumber(t *testing.T) {
	valid := map[string]string{
		"01712345678":     "8801712345678",
		"+8801712345678":  "8801712345678",
		"8801712345678":   "8801712345678",
		"008801712345678": "8801712345678",
		"1712345678":      "8801712345678",
		"01712-345 678":   "8801712345678",
		"01912345678":     "8801912345678",
		"01312345678":     "8801312345678",
	}
	for raw, want := range valid {
		got, err := NormalizeNumber(raw)
		if err != nil || got != want {
			t.Errorf("NormalizeNumber(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}

	invalid := []string{"", "0171234567", "017123456789", "01212345678", "8801212345678", "0212345678", "abcdefghijk", "+14155552671"}
	for _, raw := range invalid {
		if _, err := NormalizeNumber(raw); !errors.Is(err, ErrInvalidNumber) {
			t.Errorf("NormalizeNumber(%q) error = %v, want ErrInvalidNumber", raw, err)
		}
	}
}

func TestParseRecipientsDedupesAndReportsInvalid(t *testing.T) {
	valid, invalid := ParseRecipients("01712345678, +8801712345678\n01912345678; bad-number 0171234567")
	if len(valid) != 2 || valid[0] != "8801712345678" || valid[1] != "8801912345678" {
		t.Errorf("valid = %v, want two deduped numbers", valid)
	}
	if len(invalid) != 2 {
		t.Errorf("invalid = %v, want two entries", invalid)
	}
}

func TestPriceMaskingAndNonMasking(t *testing.T) {
	rates := Rates{MaskingPaisa: 45, NonMaskingPaisa: 35}
	body := strings.Repeat("a", 161) // 2 segments

	if q := rates.Price(body, 10, false); q.CostPaisa != 2*10*35 || q.RatePaisa != 35 {
		t.Errorf("non-masking quote = %+v, want cost 700", q)
	}
	if q := rates.Price(body, 10, true); q.CostPaisa != 2*10*45 || q.RatePaisa != 45 {
		t.Errorf("masking quote = %+v, want cost 900", q)
	}
	if q := rates.Price("অ", 1, false); q.Analysis.Segments != 1 || q.CostPaisa != 35 {
		t.Errorf("bangla quote = %+v, want 1 segment cost 35", q)
	}
}

func TestDebitAndCreditLedger(t *testing.T) {
	entry, err := Debit(1000, 350)
	if err != nil || entry.AmountPaisa != -350 || entry.BalanceAfterPaisa != 650 {
		t.Errorf("Debit(1000, 350) = %+v, %v", entry, err)
	}
	if _, err := Debit(100, 350); !errors.Is(err, ErrInsufficientBalance) {
		t.Errorf("Debit(100, 350) error = %v, want ErrInsufficientBalance", err)
	}
	entry, err = Credit(650, 5000)
	if err != nil || entry.AmountPaisa != 5000 || entry.BalanceAfterPaisa != 5650 {
		t.Errorf("Credit(650, 5000) = %+v, %v", entry, err)
	}
	if _, err := Debit(1000, -1); err == nil {
		t.Error("negative debit should fail")
	}
}

func TestMockGatewayNeverNeedsNetwork(t *testing.T) {
	gateway := &MockGateway{}
	first, err := gateway.Send(context.Background(), Outbound{To: "8801712345678", From: "SoftCents", Body: "hi"})
	if err != nil || first.Status != "sent" || !strings.HasPrefix(first.ProviderID, "mock-") {
		t.Fatalf("mock send = %+v, %v", first, err)
	}
	second, _ := gateway.Send(context.Background(), Outbound{To: "8801712345678", From: "SoftCents", Body: "hi"})
	if second.ProviderID == first.ProviderID {
		t.Error("mock provider ids should be unique per send")
	}
	if _, err := (DisabledGateway{Name: "real"}).Send(context.Background(), Outbound{}); err == nil {
		t.Error("disabled gateway should fail closed")
	}
}

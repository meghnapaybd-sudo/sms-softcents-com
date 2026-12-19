package currency

import (
	"math"
	"testing"

	"app/models"
)

var (
	bdt = Info{Code: "BDT", Symbol: "৳", Position: "left", Rate: 1, IsDefault: true}
	usd = Info{Code: "USD", Symbol: "$", Position: "left", Rate: 0.0085}
	eur = Info{Code: "EUR", Symbol: "€", Position: "right", Rate: 0.0078}
)

func TestConvertMatchesPHPConvertMoney(t *testing.T) {
	// amount * target.rate / default.rate
	if got := Convert(500, usd, bdt); math.Abs(got-4.25) > 1e-9 {
		t.Fatalf("500 BDT in USD = %v, want 4.25", got)
	}
	// PHP seed convention (USD default rate 1, BDT rate 100) works too.
	usdDefault := Info{Code: "USD", Symbol: "$", Position: "left", Rate: 1, IsDefault: true}
	bdtSeed := Info{Code: "BDT", Symbol: "৳", Position: "right", Rate: 100}
	if got := Convert(5, bdtSeed, usdDefault); got != 500 {
		t.Fatalf("5 USD in BDT = %v, want 500", got)
	}
	// Same code / zero amount: unconverted, rounded to 2 (PHP).
	if got := Convert(10.005, bdt, bdt); got != 10.01 {
		t.Fatalf("same-code = %v, want 10.01", got)
	}
	if got := Convert(0, usd, bdt); got != 0 {
		t.Fatalf("zero = %v, want 0", got)
	}
	// Missing rates fail closed to the unconverted amount.
	noRate := Info{Code: "XXX", Symbol: "x", Position: "left"}
	if got := Convert(42.5, noRate, bdt); got != 42.5 {
		t.Fatalf("no target rate = %v, want 42.5", got)
	}
	if got := Convert(42.5, usd, Info{Code: "BDT"}); got != 42.5 {
		t.Fatalf("no default rate = %v, want 42.5", got)
	}
}

func TestFormatPaisaSymbolAndPosition(t *testing.T) {
	cases := []struct {
		conv  Converter
		paisa int64
		want  string
	}{
		{Converter{Target: bdt, Default: bdt}, 123450, "৳1,234.50"},
		{Converter{Target: bdt, Default: bdt}, 0, "৳0.00"},
		{Converter{Target: bdt, Default: bdt}, -5050, "৳-50.50"},
		{Converter{Target: usd, Default: bdt}, 50000, "$4.25"},
		{Converter{Target: eur, Default: bdt}, 50000, "3.90€"},
		{Converter{Target: Fallback(), Default: Fallback()}, 100000000, "৳1,000,000.00"},
	}
	for _, tc := range cases {
		if got := tc.conv.FormatPaisa(tc.paisa); got != tc.want {
			t.Errorf("FormatPaisa(%d) = %q, want %q", tc.paisa, got, tc.want)
		}
	}
	// No symbol: PHP code style, spaced.
	if got := Format(10.5, Info{Code: "USD", Position: "left"}); got != "USD 10.50" {
		t.Errorf("code left = %q", got)
	}
	if got := Format(10.5, Info{Code: "USD", Position: "right"}); got != "10.50 USD" {
		t.Errorf("code right = %q", got)
	}
}

func TestFromModelNormalizes(t *testing.T) {
	symbol, position := " $ ", "RIGHT"
	info := FromModel(models.Currency{Code: " usd ", Rate: 0.0085, Symbol: &symbol, Position: &position})
	if info.Code != "USD" || info.Symbol != "$" || info.Position != "right" {
		t.Fatalf("info = %+v", info)
	}
	bare := FromModel(models.Currency{Code: "BDT", Rate: 1})
	if bare.Position != "left" || bare.Symbol != "" {
		t.Fatalf("bare = %+v", bare)
	}
}

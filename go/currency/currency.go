// Package currency is display-only currency conversion, mirroring the
// PHP helpers in app/Helpers/Helper.php:
//
//   - default_currency(): the currencies row with is_default=1.
//   - convert_money($amount, $currency):
//     $amount * $currency->rate / default_currency()->rate
//     (same code as default, or a zero amount, returns the amount).
//   - currency_format($amount): number_format 2 decimals with the
//     symbol on the configured side (position left/right).
//
// Stored money never changes: balances, prices and the ledger stay
// BDT paisa integers. A Converter only turns a paisa amount into the
// viewer's display currency (their users.currency_code preference
// when set and active, otherwise the default currency).
//
// One deliberate deviation from PHP: when no default row exists PHP
// falls back to USD, but Go amounts are BDT paisa, so the fallback
// here is BDT (৳, rate 1) to keep existing displays unchanged until
// an admin configures currencies.
package currency

import (
	"context"
	"math"
	"strconv"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

// Info is one display currency (a currencies row, flattened).
type Info struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Symbol    string  `json:"symbol"`
	Position  string  `json:"position"` // left, right
	Rate      float64 `json:"rate"`
	IsDefault bool    `json:"is_default"`
}

// Fallback is used when no default/BDT currency row is configured.
func Fallback() Info {
	return Info{Code: "BDT", Name: "Bangladeshi Taka", Symbol: "৳", Position: "left", Rate: 1, IsDefault: true}
}

func FromModel(row models.Currency) Info {
	info := Info{
		Code:      strings.ToUpper(strings.TrimSpace(row.Code)),
		Name:      row.Name,
		Rate:      row.Rate,
		IsDefault: row.IsDefault,
		Position:  "left",
	}
	if row.Symbol != nil {
		info.Symbol = strings.TrimSpace(*row.Symbol)
	}
	if row.Position != nil && strings.EqualFold(strings.TrimSpace(*row.Position), "right") {
		info.Position = "right"
	}
	return info
}

// Converter converts default-currency amounts into Target for display.
type Converter struct {
	Target  Info `json:"target"`
	Default Info `json:"default"`
}

// Convert is PHP convert_money: amount (in default-currency units)
// expressed in the target currency. A missing/non-positive rate on
// either side fails closed to the unconverted amount rather than
// showing a wrong figure.
func Convert(amount float64, target, def Info) float64 {
	if amount == 0 || target.Code == def.Code {
		return math.Round(amount*100) / 100
	}
	if target.Rate <= 0 || def.Rate <= 0 {
		return math.Round(amount*100) / 100
	}
	return amount * target.Rate / def.Rate
}

// ConvertPaisa converts a stored paisa amount to target-currency units.
func (c Converter) ConvertPaisa(paisa int64) float64 {
	return Convert(float64(paisa)/100, c.Target, c.Default)
}

// FormatPaisa is the display string for a stored paisa amount,
// e.g. "৳1,234.50", "$10.50" or "10.50€" (position right).
func (c Converter) FormatPaisa(paisa int64) string {
	return Format(c.ConvertPaisa(paisa), c.Target)
}

// Format is PHP currency_format icon style: thousands separators,
// 2 decimals, symbol left (default) or right with no space. With no
// symbol it falls back to the PHP code style ("USD 10.50" /
// "10.50 USD").
func Format(amount float64, info Info) string {
	text := numberFormat(amount)
	if info.Symbol != "" {
		if info.Position == "right" {
			return text + info.Symbol
		}
		return info.Symbol + text
	}
	if info.Position == "right" {
		return text + " " + info.Code
	}
	return info.Code + " " + text
}

// numberFormat matches PHP number_format($amount, 2): round half
// away from zero, "," thousands separator, "." decimal point.
func numberFormat(amount float64) string {
	rounded := math.Round(amount*100) / 100
	neg := rounded < 0
	text := strconv.FormatFloat(math.Abs(rounded), 'f', 2, 64)
	intPart, fracPart, _ := strings.Cut(text, ".")
	var grouped strings.Builder
	for i, digit := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			grouped.WriteByte(',')
		}
		grouped.WriteRune(digit)
	}
	if neg {
		return "-" + grouped.String() + "." + fracPart
	}
	return grouped.String() + "." + fracPart
}

// Resolve picks the display currency for a viewer: the user's
// currency_code preference when it names an active currency,
// otherwise the default currency (is_default row, then a BDT row,
// then the BDT fallback). user may be nil (guest pricing page).
// One small query over the active catalogue; no caching layer yet
// (PHP cached default_currency — add cache here if profiling asks).
func Resolve(ctx context.Context, user *models.User) (Converter, error) {
	rows, err := model.Query[models.Currency]().
		WhereEq("status", true).OrderByDesc("is_default").OrderBy("code").Get(ctx)
	if err != nil {
		return Converter{}, err
	}
	def := Fallback()
	hasDefault := false
	for _, row := range rows {
		if row.IsDefault {
			def = FromModel(row)
			hasDefault = true
			break
		}
	}
	// No default row: prefer a configured BDT row over the fallback
	// so an admin-set symbol/position/rate still applies.
	if !hasDefault {
		for _, row := range rows {
			if strings.EqualFold(row.Code, "BDT") {
				def = FromModel(row)
				def.IsDefault = true
				break
			}
		}
	}

	target := def
	if user != nil && user.CurrencyCode != nil {
		want := strings.ToUpper(strings.TrimSpace(*user.CurrencyCode))
		if want != "" && want != def.Code {
			for _, row := range rows {
				if strings.EqualFold(row.Code, want) {
					target = FromModel(row)
					break
				}
			}
		}
	}
	return Converter{Target: target, Default: def}, nil
}

// Active lists active currencies for preference pickers, default first.
func Active(ctx context.Context) ([]Info, error) {
	rows, err := model.Query[models.Currency]().
		WhereEq("status", true).OrderByDesc("is_default").OrderBy("code").Get(ctx)
	if err != nil {
		return nil, err
	}
	infos := make([]Info, 0, len(rows))
	for _, row := range rows {
		infos = append(infos, FromModel(row))
	}
	return infos, nil
}

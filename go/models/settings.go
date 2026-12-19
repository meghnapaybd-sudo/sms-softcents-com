package models

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.laravel.com/model"
)

// Option mirrors the live PHP `options` table (App\Models\Option, value cast
// to JSON). Live has 4 rows; the keys used by the PHP code are:
//
//	general      site title/email/phone/copyright/logos (SettingController)
//	sms-settings char-per-SMS limits (SoftcentsSmsSettingsController)
//	manage-pages public page headings/images (SoftcentsWebSettingController)
//	notice       dashboard notice banner (NoticeController)
//
// PHP system-settings are NOT options: SystemSettingController rewrites the
// .env file. That is deliberately not replicated here — env/secret config
// stays server-side only (see A_TO_Z_CHECKLIST.md).
type Option struct {
	model.Model

	ID        int64     `json:"id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"` // JSON text, same shape as live `value`
	Status    bool      `json:"status" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Option) TableName() string { return "options" }

// Known option keys (live parity). Import accepts other keys too, so a
// future PHP option is not silently lost, but secret-looking keys are
// skipped (see IsSecretSettingKey).
const (
	OptionGeneral     = "general"
	OptionSmsSettings = "sms-settings"
	OptionManagePages = "manage-pages"
	OptionNotice      = "notice"
)

// DefaultOptionValues are the fallbacks used when a row has not been
// imported/created yet. sms-settings defaults are the standard GSM-7/UCS-2
// segment sizes the PHP wordCountDown() helper expects in that row.
var DefaultOptionValues = map[string]map[string]any{
	OptionGeneral: {
		"title": "", "email": "", "phone": "", "copyright": "",
		"develop_by": "", "footer_desc": "",
		"logo": "", "favicon": "", "front_logo": "",
	},
	OptionSmsSettings: {
		"text_char_per_sms":         160,
		"long_text_char_per_sms":    153,
		"unicode_char_per_sms":      70,
		"long_unicode_char_per_sms": 67,
	},
	OptionManagePages: {},
	OptionNotice:      {"title": "", "description": "", "status": 0},
}

// Decode returns the JSON value as a map (empty map when unset/invalid).
func (o Option) Decode() map[string]any {
	out := map[string]any{}
	if strings.TrimSpace(o.Value) != "" {
		_ = json.Unmarshal([]byte(o.Value), &out)
	}
	return out
}

// GetOptionMap is the Go equivalent of PHP get_option($key): the stored
// value merged over the defaults for known keys. Secret-looking fields are
// stripped on the way out as defence in depth (they are also stripped on
// write/import).
func GetOptionMap(ctx context.Context, key string) (map[string]any, error) {
	out := map[string]any{}
	for k, v := range DefaultOptionValues[key] {
		out[k] = v
	}
	row, err := model.Query[Option]().WhereEq("key", key).First(ctx)
	if err != nil {
		// No row yet (pre-import): defaults only, like PHP's `?? []`.
		return out, nil
	}
	for k, v := range row.Decode() {
		out[k] = v
	}
	clean, _ := SanitizeOptionValue(out)
	return clean, nil
}

// SetOptionMap upserts one option row (PHP updateOrCreate(['key' => ...])).
// Secret-looking fields are dropped, never stored; their names are returned
// so callers can warn the admin without ever echoing a value.
func SetOptionMap(ctx context.Context, key string, value map[string]any, status bool) (dropped []string, err error) {
	if IsSecretSettingKey(key) {
		return nil, fmt.Errorf("refusing to store secret-looking setting key %q", key)
	}
	clean, dropped := SanitizeOptionValue(value)
	encoded, err := json.Marshal(clean)
	if err != nil {
		return dropped, err
	}
	row, qerr := model.Query[Option]().WhereEq("key", key).First(ctx)
	if qerr != nil {
		row = Option{Key: key, Value: string(encoded), Status: status}
		return dropped, model.Create(ctx, &row)
	}
	row.Value = string(encoded)
	row.Status = status
	return dropped, model.Save(ctx, &row)
}

// IsSecretSettingKey reports whether a setting/field name looks like it
// holds a credential. Matching is on name segments so e.g. "author" or
// "authority" do not trip the "auth" rule.
func IsSecretSettingKey(name string) bool {
	segments := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return r == '_' || r == '-' || r == '.' || r == ' '
	})
	for _, s := range segments {
		switch s {
		case "password", "passwd", "pwd", "secret", "token", "apikey",
			"private", "credential", "credentials", "auth", "bearer",
			"session", "cookie", "salt", "signature":
			return true
		}
	}
	// Compound names, with or without separators, e.g. "api_key",
	// "apiKey", "clientSecret".
	lower := strings.NewReplacer("_", "", "-", "", ".", "", " ", "").
		Replace(strings.ToLower(name))
	for _, needle := range []string{"apikey", "clientsecret", "accesstoken", "privatekey", "password", "secret"} {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}

// SanitizeOptionValue deep-copies a decoded option value dropping every
// secret-looking field at any depth. Returns the cleaned value and the
// sorted names of dropped fields (names only, never values).
func SanitizeOptionValue(value map[string]any) (map[string]any, []string) {
	dropped := []string{}
	clean := sanitizeMap(value, &dropped)
	sort.Strings(dropped)
	return clean, dropped
}

func sanitizeMap(in map[string]any, dropped *[]string) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		if IsSecretSettingKey(k) {
			*dropped = append(*dropped, k)
			continue
		}
		out[k] = sanitizeAny(v, dropped)
	}
	return out
}

func sanitizeAny(v any, dropped *[]string) any {
	switch t := v.(type) {
	case map[string]any:
		return sanitizeMap(t, dropped)
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = sanitizeAny(item, dropped)
		}
		return out
	default:
		return v
	}
}

// OptionImportRow is one row of a live-copy export:
// [{"key":"general","value":{...},"status":true}, ...]
// `value` may also be the raw JSON string exactly as stored in live
// `options.value`.
type OptionImportRow struct {
	Key    string          `json:"key"`
	Value  json.RawMessage `json:"value"`
	Status *bool           `json:"status"`
}

// ParseOptionImport accepts either the row-array export above or a plain
// object map {"general": {...}, "notice": {...}}.
func ParseOptionImport(data []byte) ([]OptionImportRow, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil, fmt.Errorf("empty import file")
	}
	if strings.HasPrefix(trimmed, "[") {
		var rows []OptionImportRow
		if err := json.Unmarshal(data, &rows); err != nil {
			return nil, fmt.Errorf("parse options export: %w", err)
		}
		return rows, nil
	}
	var byKey map[string]json.RawMessage
	if err := json.Unmarshal(data, &byKey); err != nil {
		return nil, fmt.Errorf("parse options export: %w", err)
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := make([]OptionImportRow, 0, len(keys))
	for _, k := range keys {
		rows = append(rows, OptionImportRow{Key: k, Value: byKey[k]})
	}
	return rows, nil
}

// OptionImportReport summarises a rehearsal import. It contains key/field
// names and counts only — never setting values — so it is safe to log.
type OptionImportReport struct {
	Imported       []string // keys upserted (or that would be, on dry-run)
	SkippedSecret  []string // whole rows skipped: secret-looking key
	SkippedInvalid []string // whole rows skipped: empty key / non-object value
	DroppedFields  []string // "key.field" secret fields dropped from values
	DryRun         bool
}

// ImportOptions upserts rows from a live-copy export into the Go options
// table. It is idempotent (key is unique) and safe to rehearse: with
// dryRun=true nothing is written. Secret rows/fields are skipped/dropped,
// so credentials can never ride along into the Go DB, docs or logs.
func ImportOptions(ctx context.Context, rows []OptionImportRow, dryRun bool) (OptionImportReport, error) {
	report := OptionImportReport{DryRun: dryRun}
	for _, row := range rows {
		key := strings.TrimSpace(row.Key)
		if key == "" {
			report.SkippedInvalid = append(report.SkippedInvalid, "(empty key)")
			continue
		}
		if IsSecretSettingKey(key) {
			report.SkippedSecret = append(report.SkippedSecret, key)
			continue
		}
		value, err := decodeImportValue(row.Value)
		if err != nil {
			report.SkippedInvalid = append(report.SkippedInvalid, key)
			continue
		}
		status := true
		if row.Status != nil {
			status = *row.Status
		}
		if dryRun {
			_, dropped := SanitizeOptionValue(value)
			for _, f := range dropped {
				report.DroppedFields = append(report.DroppedFields, key+"."+f)
			}
			report.Imported = append(report.Imported, key)
			continue
		}
		dropped, err := SetOptionMap(ctx, key, value, status)
		if err != nil {
			return report, fmt.Errorf("import option %q: %w", key, err)
		}
		for _, f := range dropped {
			report.DroppedFields = append(report.DroppedFields, key+"."+f)
		}
		report.Imported = append(report.Imported, key)
	}
	sort.Strings(report.Imported)
	sort.Strings(report.SkippedSecret)
	sort.Strings(report.SkippedInvalid)
	sort.Strings(report.DroppedFields)
	return report, nil
}

func decodeImportValue(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return map[string]any{}, nil
	}
	// Raw JSON string exactly as stored in live options.value.
	var asString string
	if err := json.Unmarshal(raw, &asString); err == nil {
		if strings.TrimSpace(asString) == "" {
			return map[string]any{}, nil
		}
		raw = json.RawMessage(asString)
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	if value == nil {
		value = map[string]any{}
	}
	return value, nil
}

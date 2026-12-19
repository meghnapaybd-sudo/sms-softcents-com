package models

import (
	"encoding/json"
	"strings"

	"go.laravel.com/mail"
)

// MailAddress lets mail.To(user) address email to this user.
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// MailSettings is the decoded PHP users.mail_settings array (SP/SSP SMTP
// config, ResellerMailHelper). Password is a credential: it is stored
// server-side only and Redacted() is the only shape sent to the frontend.
type MailSettings struct {
	Driver      string `json:"driver,omitempty"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username"`
	Password    string `json:"password,omitempty"`
	Encryption  string `json:"encryption,omitempty"` // tls | ssl | none
	FromAddress string `json:"from_address"`
	FromName    string `json:"from_name"`
}

// Configured reports whether the settings can send (PHP checks host+username).
func (s MailSettings) Configured() bool {
	return strings.TrimSpace(s.Host) != "" && strings.TrimSpace(s.Username) != ""
}

// Redacted returns the settings without the password, plus whether one is
// saved, for the mail-settings page.
func (s MailSettings) Redacted() map[string]any {
	return map[string]any{
		"host":         s.Host,
		"port":         s.Port,
		"username":     s.Username,
		"encryption":   s.Encryption,
		"from_address": s.FromAddress,
		"from_name":    s.FromName,
		"has_password": s.Password != "",
		"configured":   s.Configured(),
	}
}

// DecodeMailSettings parses the users.mail_settings JSON text. Port may be a
// JSON string in live rows (PHP form stored the raw request value).
func (u *User) DecodeMailSettings() MailSettings {
	var out MailSettings
	if u == nil || u.MailSettings == nil || strings.TrimSpace(*u.MailSettings) == "" {
		return out
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(*u.MailSettings), &raw); err != nil {
		return out
	}
	str := func(key string) string {
		var v string
		_ = json.Unmarshal(raw[key], &v)
		return v
	}
	out.Driver = str("driver")
	out.Host = str("host")
	out.Username = str("username")
	out.Password = str("password")
	out.Encryption = str("encryption")
	out.FromAddress = str("from_address")
	out.FromName = str("from_name")
	var port int
	if err := json.Unmarshal(raw["port"], &port); err == nil {
		out.Port = port
	} else if p := str("port"); p != "" {
		var n int
		for _, c := range p {
			if c < '0' || c > '9' {
				n = 0
				break
			}
			n = n*10 + int(c-'0')
		}
		out.Port = n
	}
	if out.Port == 0 {
		out.Port = 587
	}
	return out
}

// EncodeMailSettings renders settings back to the PHP JSON shape.
func EncodeMailSettings(s MailSettings) string {
	if s.Driver == "" {
		s.Driver = "smtp"
	}
	data, err := json.Marshal(s)
	if err != nil {
		return ""
	}
	return string(data)
}

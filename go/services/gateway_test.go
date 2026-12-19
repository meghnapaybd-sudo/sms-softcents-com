package services

import "testing"

// ConfigFromParams is pure: params JSON + an env getter. No DB, no
// network, and no real credential values anywhere in these tests.

func fakeEnv(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestConfigFromParamsDBWinsAndEnvFallback(t *testing.T) {
	env := fakeEnv(map[string]string{
		"ANBERNET_API_URL":  "https://env.example",
		"ANBERNET_ACCOUNT":  "env-account",
		"ANBERNET_PASSWORD": "env-password",
		"MY_GATEWAY_TOKEN":  "env-token",
	})
	cfg, err := ConfigFromParams("anbernet",
		`{"api_url":"https://db.example","account":"db-account","token":"env:MY_GATEWAY_TOKEN","transtype":"P","senderid":"8809639189627"}`,
		env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL != "https://db.example" || cfg.Account != "db-account" {
		t.Fatalf("DB params should win: %+v", cfg)
	}
	if cfg.Token != "env-token" {
		t.Fatalf("env: ref not resolved: %+v", cfg)
	}
	if cfg.Password != "env-password" {
		t.Fatalf("missing param should fall back to env: %+v", cfg)
	}
	if cfg.TransType != "P" || cfg.IncomingMSISDN != "8809639189627" {
		t.Fatalf("transtype/senderid mapping: %+v", cfg)
	}
}

func TestConfigFromParamsLiteralSecretsIgnored(t *testing.T) {
	env := fakeEnv(map[string]string{
		"WHITEINFOBD_API_KEY": "env-key",
		"PANEL_API_KEY":       "env-panel-key",
		"PANEL_CLIENT_ID":     "env-client",
	})
	cfg, err := ConfigFromParams("whiteinfobd",
		`{"api_key":"literal-secret-in-db","api_url":"https://db.example/api/v1/messages"}`,
		env)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "env-key" {
		t.Fatalf("literal DB secret must be ignored, env used: %+v", cfg)
	}
	if cfg.BaseURL != "https://db.example/api/v1/messages" {
		t.Fatalf("non-secret DB param should apply: %+v", cfg)
	}

	// PHP casing aliases (ApiKey/ClientId) resolve, still env-ref only.
	panelCfg, err := ConfigFromParams("panel",
		`{"apiurl":"https://panel.example/api/v2/SendSMS","ApiKey":"literal","ClientId":"literal"}`,
		env)
	if err != nil {
		t.Fatal(err)
	}
	if panelCfg.APIKey != "env-panel-key" || panelCfg.ClientID != "env-client" ||
		panelCfg.BaseURL != "https://panel.example/api/v2/SendSMS" {
		t.Fatalf("panel params: %+v", panelCfg)
	}
}

func TestConfigFromParamsEmptyAndInvalid(t *testing.T) {
	env := fakeEnv(map[string]string{"SYS_API_URL": "https://sys.example", "SYS_API_KEY": "k", "SYS_SECRET_KEY": "s"})
	cfg, err := ConfigFromParams("sys", "", env)
	if err != nil || cfg.BaseURL != "https://sys.example" || cfg.APIKey != "k" {
		t.Fatalf("empty params = pure env: %+v, %v", cfg, err)
	}
	// Legacy import marker: params holds only an env: reference to
	// server-side credentials, which means pure env config.
	cfg, err = ConfigFromParams("sys", "env:gateway-29", env)
	if err != nil || cfg.BaseURL != "https://sys.example" || cfg.APIKey != "k" {
		t.Fatalf("legacy env marker = pure env: %+v, %v", cfg, err)
	}
	if _, err := ConfigFromParams("sys", "{not json", env); err == nil {
		t.Fatal("invalid params JSON must error (fail closed)")
	}
	// env: ref to an unset variable falls back to the driver env var.
	cfg, err = ConfigFromParams("sys", `{"apikey":"env:UNSET_VAR"}`, env)
	if err != nil || cfg.APIKey != "k" {
		t.Fatalf("unset env ref fallback: %+v, %v", cfg, err)
	}
}

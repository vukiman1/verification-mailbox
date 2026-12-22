package config

import (
	"errors"
	"testing"
	"time"
)

func TestLoadUsesValidatedEnvironmentAndDefaults(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"MAIL_DOMAIN":               "verify.example.com",
		"API_TOKEN":                 "api-token-long-enough",
		"CLOUDFLARE_WEBHOOK_SECRET": "cloudflare-secret-long-enough",
		"ACCESS_TEAM_DOMAIN":        "team.cloudflareaccess.com",
		"ACCESS_AUDIENCE":           "audience-tag",
		"DASHBOARD_CSRF_TOKEN":      "csrf-token-long-enough",
		"SMTP_USERNAME":             "server@example.com",
		"SMTP_PASSWORD":             "app-password-long-enough",
	}

	loaded, err := Load(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if loaded.ListenAddress != ":8080" {
		t.Fatalf("expected listen address :8080, got %q", loaded.ListenAddress)
	}
	if loaded.RedisAddress != "redis:6379" {
		t.Fatalf("expected Redis address redis:6379, got %q", loaded.RedisAddress)
	}
	if loaded.AliasTTL != 7*24*time.Hour || loaded.WebhookMaxAge != 5*time.Minute {
		t.Fatalf("unexpected durations: alias %s, webhook %s", loaded.AliasTTL, loaded.WebhookMaxAge)
	}
}

func TestLoadRejectsMissingRequiredValue(t *testing.T) {
	t.Parallel()

	_, err := Load(func(string) string { return "" })

	var configError *Error
	if !errors.As(err, &configError) {
		t.Fatalf("expected config Error, got %v", err)
	}
	if configError.Field != "MAIL_DOMAIN" {
		t.Fatalf("expected MAIL_DOMAIN error, got %q", configError.Field)
	}
}

func TestLoadRejectsShortSecrets(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"MAIL_DOMAIN":               "verify.example.com",
		"API_TOKEN":                 "api-token-long-enough",
		"CLOUDFLARE_WEBHOOK_SECRET": "short",
		"ACCESS_TEAM_DOMAIN":        "team.cloudflareaccess.com",
		"ACCESS_AUDIENCE":           "audience-tag",
		"DASHBOARD_CSRF_TOKEN":      "csrf-token-long-enough",
		"SMTP_USERNAME":             "server@example.com",
		"SMTP_PASSWORD":             "app-password-long-enough",
	}

	_, err := Load(func(key string) string { return values[key] })

	var configError *Error
	if !errors.As(err, &configError) || configError.Field != "CLOUDFLARE_WEBHOOK_SECRET" {
		t.Fatalf("expected CLOUDFLARE_WEBHOOK_SECRET config Error, got %v", err)
	}
}

func TestLoadRejectsInvalidDuration(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"MAIL_DOMAIN":               "verify.example.com",
		"API_TOKEN":                 "api-token-long-enough",
		"CLOUDFLARE_WEBHOOK_SECRET": "cloudflare-secret-long-enough",
		"ACCESS_TEAM_DOMAIN":        "team.cloudflareaccess.com",
		"ACCESS_AUDIENCE":           "audience-tag",
		"DASHBOARD_CSRF_TOKEN":      "csrf-token-long-enough",
		"SMTP_USERNAME":             "server@example.com",
		"SMTP_PASSWORD":             "app-password-long-enough",
		"ALIAS_TTL":                 "tomorrow",
	}

	_, err := Load(func(key string) string { return values[key] })

	var configError *Error
	if !errors.As(err, &configError) || configError.Field != "ALIAS_TTL" {
		t.Fatalf("expected ALIAS_TTL config Error, got %v", err)
	}
}

func TestLoadRejectsMissingAccessAudience(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"MAIL_DOMAIN":               "verify.example.com",
		"API_TOKEN":                 "api-token-long-enough",
		"CLOUDFLARE_WEBHOOK_SECRET": "cloudflare-secret-long-enough",
		"ACCESS_TEAM_DOMAIN":        "team.cloudflareaccess.com",
		"DASHBOARD_CSRF_TOKEN":      "csrf-token-long-enough",
		"SMTP_USERNAME":             "server@example.com",
		"SMTP_PASSWORD":             "app-password-long-enough",
	}

	_, err := Load(func(key string) string { return values[key] })

	var configError *Error
	if !errors.As(err, &configError) || configError.Field != "ACCESS_AUDIENCE" {
		t.Fatalf("expected ACCESS_AUDIENCE config Error, got %v", err)
	}
}

func TestLoadRejectsMissingAccessTeamDomain(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"MAIL_DOMAIN":               "verify.example.com",
		"API_TOKEN":                 "api-token-long-enough",
		"CLOUDFLARE_WEBHOOK_SECRET": "cloudflare-secret-long-enough",
		"ACCESS_AUDIENCE":           "audience-tag",
		"DASHBOARD_CSRF_TOKEN":      "csrf-token-long-enough",
		"SMTP_USERNAME":             "server@example.com",
		"SMTP_PASSWORD":             "app-password-long-enough",
	}

	_, err := Load(func(key string) string { return values[key] })

	var configError *Error
	if !errors.As(err, &configError) || configError.Field != "ACCESS_TEAM_DOMAIN" {
		t.Fatalf("expected ACCESS_TEAM_DOMAIN config Error, got %v", err)
	}
}

func TestLoadRejectsMissingSMTPUsername(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"MAIL_DOMAIN":               "verify.example.com",
		"API_TOKEN":                 "api-token-long-enough",
		"CLOUDFLARE_WEBHOOK_SECRET": "cloudflare-secret-long-enough",
		"ACCESS_TEAM_DOMAIN":        "team.cloudflareaccess.com",
		"ACCESS_AUDIENCE":           "audience-tag",
		"DASHBOARD_CSRF_TOKEN":      "csrf-token-long-enough",
		"SMTP_PASSWORD":             "app-password-long-enough",
	}

	_, err := Load(func(key string) string { return values[key] })

	var configError *Error
	if !errors.As(err, &configError) || configError.Field != "SMTP_USERNAME" {
		t.Fatalf("expected SMTP_USERNAME config Error, got %v", err)
	}
}

package config

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	defaultListenAddress = ":8080"
	defaultRedisAddress  = "redis:6379"
	defaultSMTPAddress   = "smtp.gmail.com:587"
	defaultAliasTTL      = 7 * 24 * time.Hour
	defaultWebhookMaxAge = 5 * time.Minute
	minimumSecretLength  = 16
)

var domainPattern = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

type Config struct {
	ListenAddress           string
	RedisAddress            string
	MailDomain              string
	APIToken                string
	CloudflareWebhookSecret string
	AccessTeamDomain        string
	AccessAudience          string
	DashboardCSRFToken      string
	SMTPAddress             string
	SMTPUsername            string
	SMTPPassword            string
	AliasTTL                time.Duration
	WebhookMaxAge           time.Duration
}

type Error struct {
	Field   string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("invalid configuration %s: %s", e.Field, e.Message)
}

func Load(getenv func(string) string) (Config, error) {
	mailDomain := strings.ToLower(strings.TrimSpace(getenv("MAIL_DOMAIN")))
	if !domainPattern.MatchString(mailDomain) {
		return Config{}, &Error{Field: "MAIL_DOMAIN", Message: "must be a valid domain"}
	}

	requiredSecrets := []string{
		"API_TOKEN",
		"CLOUDFLARE_WEBHOOK_SECRET",
		"DASHBOARD_CSRF_TOKEN",
		"SMTP_PASSWORD",
	}
	for _, field := range requiredSecrets {
		if len(getenv(field)) < minimumSecretLength {
			return Config{}, &Error{Field: field, Message: "must contain at least 16 characters"}
		}
	}

	accessTeamDomain := strings.ToLower(strings.TrimSpace(getenv("ACCESS_TEAM_DOMAIN")))
	if !domainPattern.MatchString(accessTeamDomain) {
		return Config{}, &Error{Field: "ACCESS_TEAM_DOMAIN", Message: "must be a valid domain"}
	}
	accessAudience := strings.TrimSpace(getenv("ACCESS_AUDIENCE"))
	if accessAudience == "" {
		return Config{}, &Error{Field: "ACCESS_AUDIENCE", Message: "is required"}
	}

	smtpUsername := strings.TrimSpace(getenv("SMTP_USERNAME"))
	if smtpUsername == "" {
		return Config{}, &Error{Field: "SMTP_USERNAME", Message: "is required"}
	}

	aliasTTL, err := durationValue(getenv("ALIAS_TTL"), defaultAliasTTL)
	if err != nil {
		return Config{}, &Error{Field: "ALIAS_TTL", Message: err.Error()}
	}
	webhookMaxAge, err := durationValue(getenv("WEBHOOK_MAX_AGE"), defaultWebhookMaxAge)
	if err != nil {
		return Config{}, &Error{Field: "WEBHOOK_MAX_AGE", Message: err.Error()}
	}

	return Config{
		ListenAddress:           valueOrDefault(getenv("LISTEN_ADDRESS"), defaultListenAddress),
		RedisAddress:            valueOrDefault(getenv("REDIS_ADDRESS"), defaultRedisAddress),
		MailDomain:              mailDomain,
		APIToken:                getenv("API_TOKEN"),
		CloudflareWebhookSecret: getenv("CLOUDFLARE_WEBHOOK_SECRET"),
		AccessTeamDomain:        accessTeamDomain,
		AccessAudience:          accessAudience,
		DashboardCSRFToken:      getenv("DASHBOARD_CSRF_TOKEN"),
		SMTPAddress:             valueOrDefault(getenv("SMTP_ADDRESS"), defaultSMTPAddress),
		SMTPUsername:            smtpUsername,
		SMTPPassword:            getenv("SMTP_PASSWORD"),
		AliasTTL:                aliasTTL,
		WebhookMaxAge:           webhookMaxAge,
	}, nil
}

func durationValue(value string, fallback time.Duration) (time.Duration, error) {
	if value == "" {
		return fallback, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("must be a positive Go duration")
	}

	return duration, nil
}

func valueOrDefault(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}

	return value
}

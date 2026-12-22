package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"verification-mailbox/internal/access"
	"verification-mailbox/internal/config"
	"verification-mailbox/internal/inbound"
	"verification-mailbox/internal/mailbox"
	"verification-mailbox/internal/mailhealth"
	"verification-mailbox/internal/redisstore"
	"verification-mailbox/internal/web"
)

const (
	redisPingTimeout  = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 15 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
	testEmailCooldown = time.Minute
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	settings, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}

	redisClient := redis.NewClient(&redis.Options{Addr: settings.RedisAddress})
	defer redisClient.Close()
	pingContext, cancelPing := context.WithTimeout(context.Background(), redisPingTimeout)
	defer cancelPing()
	if err := redisClient.Ping(pingContext).Err(); err != nil {
		return &config.Error{Field: "REDIS_ADDRESS", Message: err.Error()}
	}

	store := redisstore.New(redisClient)
	mailboxService := mailbox.NewService(settings.MailDomain, settings.AliasTTL, store)
	healthChecker := mailhealth.NewService(
		settings.MailDomain,
		testEmailCooldown,
		store,
		mailhealth.NewSMTPSender(settings.MailDomain, mailhealth.SMTPRelay{
			Address:  settings.SMTPAddress,
			Username: settings.SMTPUsername,
			Password: settings.SMTPPassword,
		}),
	)
	cloudflareHandler := inbound.NewCloudflareHandler(
		settings.MailDomain,
		settings.CloudflareWebhookSecret,
		settings.WebhookMaxAge,
		settings.AliasTTL,
		store,
	)
	handler := web.NewHandler(
		settings.APIToken,
		access.NewVerifier(context.Background(), "https://"+settings.AccessTeamDomain, settings.AccessAudience),
		settings.DashboardCSRFToken,
		healthChecker,
		mailboxService,
		cloudflareHandler,
	)
	server := &http.Server{
		Addr:         settings.ListenAddress,
		Handler:      handler,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("server listening", "address", settings.ListenAddress)
		serverErrors <- server.ListenAndServe()
	}()

	shutdownContext, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-shutdownContext.Done():
	}

	context, cancelShutdown := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancelShutdown()
	return server.Shutdown(context)
}

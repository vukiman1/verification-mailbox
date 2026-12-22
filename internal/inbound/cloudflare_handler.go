package inbound

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"verification-mailbox/internal/mailbox"
	"verification-mailbox/internal/message"
)

const maxCloudflareWebhookBodyBytes = 4 << 20

type CloudflareInboundStore interface {
	ConsumeWebhookToken(ctx context.Context, token string, ttl time.Duration) (bool, error)
	SaveMessageIfNew(ctx context.Context, message mailbox.Message, ttl time.Duration) (mailbox.SaveOutcome, error)
}

type CloudflarePayload struct {
	MessageID       string `json:"messageId"`
	Recipient       string `json:"recipient"`
	Sender          string `json:"sender"`
	Subject         string `json:"subject"`
	PlainBody       string `json:"plainBody"`
	HTMLBody        string `json:"htmlBody"`
	AttachmentCount int    `json:"attachmentCount"`
}

type CloudflareHandler struct {
	domain     string
	secret     string
	maxAge     time.Duration
	messageTTL time.Duration
	store      CloudflareInboundStore
	now        func() time.Time
	logger     *slog.Logger
}

func NewCloudflareHandler(
	domain string,
	secret string,
	maxAge time.Duration,
	messageTTL time.Duration,
	store CloudflareInboundStore,
) *CloudflareHandler {
	return &CloudflareHandler{
		domain:     strings.ToLower(domain),
		secret:     secret,
		maxAge:     maxAge,
		messageTTL: messageTTL,
		store:      store,
		now:        time.Now,
		logger:     slog.Default(),
	}
}

func (h *CloudflareHandler) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		response.Header().Set("Allow", http.MethodPost)
		http.Error(response, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, maxCloudflareWebhookBodyBytes)
	body, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(response, "invalid webhook body", http.StatusBadRequest)
		return
	}
	timestamp := request.Header.Get("X-Verification-Timestamp")
	signature := request.Header.Get("X-Verification-Signature")
	if !h.isSignatureValid(timestamp, signature, body) {
		http.Error(response, "invalid webhook signature", http.StatusUnauthorized)
		return
	}

	accepted, err := h.store.ConsumeWebhookToken(request.Context(), signature, h.maxAge*2)
	if err != nil {
		http.Error(response, "failed to process webhook", http.StatusInternalServerError)
		return
	}
	if !accepted {
		response.WriteHeader(http.StatusOK)
		return
	}

	var payload CloudflarePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(response, "invalid webhook payload", http.StatusBadRequest)
		return
	}
	recipient, err := h.normalizeRecipient(payload.Recipient)
	if err != nil || strings.TrimSpace(payload.MessageID) == "" {
		http.Error(response, "invalid message metadata", http.StatusNotAcceptable)
		return
	}

	plainBody := strings.TrimSpace(payload.PlainBody)
	if plainBody == "" {
		plainBody = strings.TrimSpace(payload.HTMLBody)
	}
	verification := message.ExtractVerification(payload.Subject, plainBody)
	inboundMessage := mailbox.Message{
		ID:               strings.TrimSpace(payload.MessageID),
		AliasAddress:     recipient,
		Sender:           payload.Sender,
		Subject:          payload.Subject,
		PlainBody:        plainBody,
		HTMLBody:         strings.TrimSpace(payload.HTMLBody),
		VerificationCode: verification.Code,
		VerificationURL:  verification.URL,
		AttachmentCount:  max(payload.AttachmentCount, 0),
		ReceivedAt:       h.now().UTC(),
	}
	outcome, err := h.store.SaveMessageIfNew(request.Context(), inboundMessage, h.messageTTL)
	if err != nil {
		http.Error(response, "failed to store message", http.StatusInternalServerError)
		return
	}
	if outcome == mailbox.SaveOutcomeAliasMissing {
		h.logger.Warn("mail dropped: no such alias", "recipient", recipient, "sender_domain", senderDomain(payload.Sender))
	}

	response.WriteHeader(http.StatusOK)
}

func senderDomain(sender string) string {
	return strings.ToLower(sender[strings.LastIndex(sender, "@")+1:])
}

func (h *CloudflareHandler) isSignatureValid(timestamp string, signature string, body []byte) bool {
	if timestamp == "" || signature == "" {
		return false
	}

	unixSeconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	age := h.now().Sub(time.Unix(unixSeconds, 0))
	if age > h.maxAge || age < -h.maxAge {
		return false
	}

	mac := hmac.New(sha256.New, []byte(h.secret))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(signature))
}

func (h *CloudflareHandler) normalizeRecipient(raw string) (string, error) {
	address, err := mail.ParseAddress(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}

	normalized := strings.ToLower(address.Address)
	parts := strings.Split(normalized, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] != h.domain {
		return "", fmt.Errorf("recipient %q is outside configured domain", raw)
	}

	return normalized, nil
}

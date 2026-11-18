package web

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"verification-mailbox/internal/mailbox"
)

const maxJSONBodyBytes = 64 << 10

type MailboxService interface {
	CreateAlias(ctx context.Context, label string) (mailbox.Alias, error)
	CreateNumberedAliases(ctx context.Context, prefix string, start int, count int) ([]mailbox.Alias, error)
	ListAliases(ctx context.Context) ([]mailbox.Alias, error)
	DeleteAlias(ctx context.Context, address string) error
	LatestMessage(ctx context.Context, address string) (mailbox.Message, bool, error)
	ListMessages(ctx context.Context, address string, limit int) ([]mailbox.Message, error)
	ListMessagePage(ctx context.Context, query mailbox.MessageQuery) (mailbox.MessagePage, error)
	GetMessage(ctx context.Context, address string, messageID string) (mailbox.Message, bool, error)
	Domain() string
}

type EmailHealthChecker interface {
	Check(ctx context.Context, address string) (string, error)
}

type Handler struct {
	apiToken          string
	dashboardUsername string
	dashboardPassword string
	sessions          *sessionManager
	csrfToken         string
	healthChecker     EmailHealthChecker
	service           MailboxService
	webhook           http.Handler
}

func NewHandler(
	apiToken string,
	dashboardUsername string,
	dashboardPassword string,
	dashboardSessionSecret string,
	csrfToken string,
	healthChecker EmailHealthChecker,
	service MailboxService,
	webhook http.Handler,
) http.Handler {
	handler := &Handler{
		apiToken:          apiToken,
		dashboardUsername: dashboardUsername,
		dashboardPassword: dashboardPassword,
		sessions:          newSessionManager(dashboardSessionSecret),
		csrfToken:         csrfToken,
		healthChecker:     healthChecker,
		service:           service,
		webhook:           webhook,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.health)
	mux.Handle("POST /webhooks/cloudflare/inbound", webhook)
	mux.HandleFunc("GET /login", handler.showLogin)
	mux.HandleFunc("POST /login", handler.login)
	mux.Handle("POST /logout", handler.requireDashboardAuth(http.HandlerFunc(handler.logout)))
	mux.Handle("GET /dashboard", handler.requireDashboardAuth(http.HandlerFunc(handler.dashboard)))
	mux.Handle("POST /dashboard/aliases", handler.requireDashboardAuth(http.HandlerFunc(handler.createDashboardAlias)))
	mux.Handle("POST /dashboard/aliases/batch", handler.requireDashboardAuth(http.HandlerFunc(handler.createDashboardAliasBatch)))
	mux.Handle("POST /dashboard/aliases/delete", handler.requireDashboardAuth(http.HandlerFunc(handler.deleteDashboardAlias)))
	mux.Handle("POST /dashboard/aliases/test", handler.requireDashboardAuth(http.HandlerFunc(handler.sendDashboardTestEmail)))
	mux.Handle("GET /dashboard/aliases/test/status", handler.requireDashboardAuth(http.HandlerFunc(handler.dashboardTestEmailStatus)))
	mux.Handle("GET /v1/aliases", handler.requireAPIToken(http.HandlerFunc(handler.listAliases)))
	mux.Handle("POST /v1/aliases", handler.requireAPIToken(http.HandlerFunc(handler.createAlias)))
	mux.Handle("POST /v1/aliases/batch", handler.requireAPIToken(http.HandlerFunc(handler.createAliasBatch)))
	mux.Handle("DELETE /v1/aliases", handler.requireAPIToken(http.HandlerFunc(handler.deleteAlias)))
	mux.Handle("GET /v1/messages/latest", handler.requireAPIToken(http.HandlerFunc(handler.latestMessage)))
	mux.HandleFunc("GET /", func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/" {
			http.NotFound(response, request)
			return
		}
		http.Redirect(response, request, "/dashboard", http.StatusTemporaryRedirect)
	})

	return mux
}

func (h *Handler) health(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) listAliases(response http.ResponseWriter, request *http.Request) {
	aliases, err := h.service.ListAliases(request.Context())
	if err != nil {
		writeError(response, http.StatusInternalServerError, "failed to list aliases")
		return
	}

	writeJSON(response, http.StatusOK, aliases)
}

func (h *Handler) createAlias(response http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(response, request.Body, maxJSONBodyBytes)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	var input struct {
		Label string `json:"label"`
	}
	if err := decoder.Decode(&input); err != nil {
		writeError(response, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(response, http.StatusBadRequest, "JSON body must contain one object")
		return
	}

	alias, err := h.service.CreateAlias(request.Context(), input.Label)
	if err != nil {
		var validationError *mailbox.ValidationError
		if errors.As(err, &validationError) {
			writeError(response, http.StatusBadRequest, validationError.Error())
			return
		}
		writeError(response, http.StatusInternalServerError, "failed to create alias")
		return
	}

	writeJSON(response, http.StatusCreated, alias)
}

func (h *Handler) createAliasBatch(response http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(response, request.Body, maxJSONBodyBytes)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	var input struct {
		Prefix string `json:"prefix"`
		Start  int    `json:"start"`
		Count  int    `json:"count"`
	}
	if err := decoder.Decode(&input); err != nil {
		writeError(response, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(response, http.StatusBadRequest, "JSON body must contain one object")
		return
	}

	aliases, err := h.service.CreateNumberedAliases(request.Context(), input.Prefix, input.Start, input.Count)
	if err != nil {
		var validationError *mailbox.ValidationError
		if errors.As(err, &validationError) {
			writeError(response, http.StatusBadRequest, validationError.Error())
			return
		}
		writeError(response, http.StatusInternalServerError, "failed to create aliases")
		return
	}

	writeJSON(response, http.StatusCreated, aliases)
}

func (h *Handler) deleteAlias(response http.ResponseWriter, request *http.Request) {
	if err := h.service.DeleteAlias(request.Context(), request.URL.Query().Get("address")); err != nil {
		var validationError *mailbox.ValidationError
		if errors.As(err, &validationError) {
			writeError(response, http.StatusBadRequest, validationError.Error())
			return
		}
		writeError(response, http.StatusInternalServerError, "failed to delete alias")
		return
	}

	response.WriteHeader(http.StatusNoContent)
}

func (h *Handler) latestMessage(response http.ResponseWriter, request *http.Request) {
	message, found, err := h.service.LatestMessage(request.Context(), request.URL.Query().Get("address"))
	if err != nil {
		var validationError *mailbox.ValidationError
		if errors.As(err, &validationError) {
			writeError(response, http.StatusBadRequest, validationError.Error())
			return
		}
		writeError(response, http.StatusInternalServerError, "failed to load latest message")
		return
	}
	if !found {
		writeError(response, http.StatusNotFound, "message not found")
		return
	}

	writeJSON(response, http.StatusOK, message)
}

func (h *Handler) requireAPIToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		authorization := request.Header.Get("Authorization")
		if !strings.HasPrefix(authorization, "Bearer ") || !secureEqual(strings.TrimPrefix(authorization, "Bearer "), h.apiToken) {
			writeError(response, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(response, request)
	})
}

func (h *Handler) requireDashboardAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if !h.hasValidSession(request) {
			http.Redirect(response, request, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(response, request)
	})
}

func secureEqual(left string, right string) bool {
	leftHash := sha256.Sum256([]byte(left))
	rightHash := sha256.Sum256([]byte(right))
	return subtle.ConstantTimeCompare(leftHash[:], rightHash[:]) == 1
}

func writeJSON(response http.ResponseWriter, status int, value interface{}) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func writeError(response http.ResponseWriter, status int, message string) {
	writeJSON(response, status, map[string]string{"error": message})
}

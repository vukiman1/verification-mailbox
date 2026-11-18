package web

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"verification-mailbox/internal/mailbox"
	"verification-mailbox/internal/mailhealth"
)

var dashboardPage = template.Must(template.New("dashboard").Parse(dashboardTemplate))

const maxFormBodyBytes = 64 << 10

const (
	testStatusSent    = "sent"
	testStatusLimited = "limited"
	testStatusFailed  = "failed"
)

type dashboardAlias struct {
	Alias    mailbox.Alias
	Messages []mailbox.Message
}

type dashboardData struct {
	CSRFToken  string
	Aliases    []dashboardAlias
	TestStatus string
}

func (h *Handler) dashboard(response http.ResponseWriter, request *http.Request) {
	aliases, err := h.service.ListAliases(request.Context())
	if err != nil {
		http.Error(response, "failed to list aliases", http.StatusInternalServerError)
		return
	}

	items := make([]dashboardAlias, 0, len(aliases))
	for _, alias := range aliases {
		messages, err := h.service.ListMessages(request.Context(), alias.Address, 50)
		if err != nil {
			http.Error(response, "failed to load messages", http.StatusInternalServerError)
			return
		}
		items = append(items, dashboardAlias{Alias: alias, Messages: messages})
	}

	response.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := dashboardPage.Execute(response, dashboardData{
		CSRFToken:  h.csrfToken,
		Aliases:    items,
		TestStatus: dashboardTestStatus(request.URL.Query().Get("test")),
	}); err != nil {
		return
	}
}

func (h *Handler) sendDashboardTestEmail(response http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(response, request.Body, maxFormBodyBytes)
	if err := request.ParseForm(); err != nil {
		http.Error(response, "invalid form", http.StatusBadRequest)
		return
	}
	if !secureEqual(request.FormValue("csrf_token"), h.csrfToken) {
		http.Error(response, "invalid CSRF token", http.StatusForbidden)
		return
	}
	code, err := h.healthChecker.Check(request.Context(), request.FormValue("address"))
	if err != nil {
		status := testStatusFailed
		var rateLimitError *mailhealth.RateLimitError
		if errors.As(err, &rateLimitError) {
			status = testStatusLimited
		}
		writeJSON(response, http.StatusBadGateway, map[string]string{"status": status})
		return
	}

	writeJSON(response, http.StatusAccepted, map[string]string{"code": code})
}

func (h *Handler) dashboardTestEmailStatus(response http.ResponseWriter, request *http.Request) {
	address := request.URL.Query().Get("address")
	code := request.URL.Query().Get("code")
	message, found, err := h.service.LatestMessage(request.Context(), address)
	if err != nil {
		writeError(response, http.StatusBadGateway, "failed to check test email")
		return
	}
	delivered := found && message.VerificationCode == code && strings.HasPrefix(message.Subject, "Verification Mailbox health check ")
	writeJSON(response, http.StatusOK, map[string]bool{"delivered": delivered})
}

func dashboardTestStatus(value string) string {
	switch value {
	case testStatusSent, testStatusLimited, testStatusFailed:
		return value
	default:
		return ""
	}
}

func (h *Handler) createDashboardAlias(response http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(response, request.Body, maxFormBodyBytes)
	if err := request.ParseForm(); err != nil {
		http.Error(response, "invalid form", http.StatusBadRequest)
		return
	}
	if !secureEqual(request.FormValue("csrf_token"), h.csrfToken) {
		http.Error(response, "invalid CSRF token", http.StatusForbidden)
		return
	}
	if _, err := h.service.CreateAlias(request.Context(), request.FormValue("label")); err != nil {
		writeDashboardOperationError(response, err)
		return
	}

	http.Redirect(response, request, "/dashboard", http.StatusSeeOther)
}

func (h *Handler) createDashboardAliasBatch(response http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(response, request.Body, maxFormBodyBytes)
	if err := request.ParseForm(); err != nil {
		http.Error(response, "invalid form", http.StatusBadRequest)
		return
	}
	if !secureEqual(request.FormValue("csrf_token"), h.csrfToken) {
		http.Error(response, "invalid CSRF token", http.StatusForbidden)
		return
	}
	start, err := strconv.Atoi(request.FormValue("start"))
	if err != nil {
		http.Error(response, "invalid start", http.StatusBadRequest)
		return
	}
	count, err := strconv.Atoi(request.FormValue("count"))
	if err != nil {
		http.Error(response, "invalid count", http.StatusBadRequest)
		return
	}
	if _, err := h.service.CreateNumberedAliases(request.Context(), request.FormValue("prefix"), start, count); err != nil {
		writeDashboardOperationError(response, err)
		return
	}

	http.Redirect(response, request, "/dashboard", http.StatusSeeOther)
}

func (h *Handler) deleteDashboardAlias(response http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(response, request.Body, maxFormBodyBytes)
	if err := request.ParseForm(); err != nil {
		http.Error(response, "invalid form", http.StatusBadRequest)
		return
	}
	if !secureEqual(request.FormValue("csrf_token"), h.csrfToken) {
		http.Error(response, "invalid CSRF token", http.StatusForbidden)
		return
	}
	if err := h.service.DeleteAlias(request.Context(), request.FormValue("address")); err != nil {
		writeDashboardOperationError(response, err)
		return
	}

	http.Redirect(response, request, "/dashboard", http.StatusSeeOther)
}

func writeDashboardOperationError(response http.ResponseWriter, err error) {
	var validationError *mailbox.ValidationError
	if errors.As(err, &validationError) {
		http.Error(response, validationError.Error(), http.StatusBadRequest)
		return
	}

	http.Error(response, "operation failed", http.StatusInternalServerError)
}

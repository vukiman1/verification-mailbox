package web

import (
	"context"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"verification-mailbox/internal/mailbox"
	"verification-mailbox/internal/mailhealth"
)

var dashboardPage = template.Must(template.New("dashboard").Funcs(dashboardTemplateFuncs).Parse(dashboardTemplate))

const maxFormBodyBytes = 64 << 10

const dashboardContentSecurityPolicy = "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'"

const (
	testStatusSent    = "sent"
	testStatusLimited = "limited"
	testStatusFailed  = "failed"
)

var testStatusNotices = map[string]string{
	testStatusSent:    "Test email sent.",
	testStatusLimited: "Wait one minute before sending another test email.",
	testStatusFailed:  "Could not send the test email.",
}

const (
	aliasesLoadFailedMessage  = "Could not load aliases. Try Refresh."
	messagesLoadFailedMessage = "Could not load messages. Try Refresh."
	overviewLoadFailedMessage = "Could not load message statistics. Try Refresh."
)

func (h *Handler) dashboard(response http.ResponseWriter, request *http.Request) {
	ctx := request.Context()
	now := time.Now().UTC()
	filters := parseDashboardFilters(request.URL.Query())
	domain := h.service.Domain()

	aliases, err := h.service.ListAliases(ctx)
	aliasesErrorMessage := ""
	if err != nil {
		slog.ErrorContext(ctx, "dashboard: list aliases", "error", err)
		aliasesErrorMessage = aliasesLoadFailedMessage
		aliases = []mailbox.Alias{}
	}
	aliasRows := buildAliasRows(aliases, filters, now)

	data := dashboardData{
		CSRFToken:           h.csrfToken,
		Domain:              domain,
		View:                filters.View,
		AliasOptions:        buildAliasOptions(domain, aliases, filters.Alias),
		ReceivedOptions:     buildReceivedOptions(filters.Received),
		Aliases:             aliasRows,
		AliasesErrorMessage: aliasesErrorMessage,
		Reader:              readerPanel{State: readerStateEmpty},
		Notice:              testStatusNotices[request.URL.Query().Get("test")],
	}
	switch filters.View {
	case dashboardViewOverview:
		data.Overview = h.loadOverview(ctx, aliasRows, filters, now)
	case dashboardViewMail:
		data.Inbox, filters = h.loadInbox(ctx, filters, now)
		data.Reader = h.loadReader(ctx, filters)
	}
	data.Filters = filters
	data.OverviewHref = filters.withView(dashboardViewOverview).href()
	data.AliasesHref = filters.withView(dashboardViewAliases).href()
	data.MailHref = filters.withView(dashboardViewMail).href()
	data.RefreshHref = filters.href()
	data.ClearAliasHref = filters.withAlias("").href()

	response.Header().Set("Content-Security-Policy", dashboardContentSecurityPolicy)
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := dashboardPage.Execute(response, data); err != nil {
		slog.ErrorContext(ctx, "dashboard: render template", "error", err)
	}
}

func (h *Handler) loadInbox(ctx context.Context, filters dashboardFilters, now time.Time) (inboxPanel, dashboardFilters) {
	panel := inboxPanel{Rows: []messageRow{}, HasFilters: filters.hasMessageFilters()}
	page, err := h.listMessagePage(ctx, filters, now)
	if err == nil && len(page.Messages) == 0 && page.Total > 0 && filters.Page > firstPage {
		filters = filters.withPage(pageCount(page.Total))
		page, err = h.listMessagePage(ctx, filters, now)
	}
	if err != nil {
		panel.ErrorMessage = dashboardErrorMessage(ctx, "list messages", err, messagesLoadFailedMessage)
		return panel, filters
	}

	panel.Rows = buildMessageRows(page.Messages, filters)
	panel.Pagination = buildPagination(filters, page.Total)
	return panel, filters
}

func (h *Handler) listMessagePage(ctx context.Context, filters dashboardFilters, now time.Time) (mailbox.MessagePage, error) {
	return h.service.ListMessagePage(ctx, mailbox.MessageQuery{
		AliasAddress:  filters.Alias,
		ReceivedAfter: filters.receivedAfter(now),
		Search:        filters.Search,
		Offset:        (filters.Page - 1) * messagePageSize,
		Limit:         messagePageSize,
	})
}

func (h *Handler) loadReader(ctx context.Context, filters dashboardFilters) readerPanel {
	if !filters.hasOpenMessage() {
		return readerPanel{State: readerStateEmpty}
	}

	closeHref := filters.withoutOpenMessage().href()
	message, found, err := h.service.GetMessage(ctx, filters.OpenAlias, filters.OpenMessageID)
	var validationError *mailbox.ValidationError
	if errors.As(err, &validationError) || (err == nil && !found) {
		return readerPanel{State: readerStateMissing, CloseHref: closeHref}
	}
	if err != nil {
		slog.ErrorContext(ctx, "dashboard: load message", "error", err)
		return readerPanel{State: readerStateFailed, CloseHref: closeHref}
	}

	return buildReader(message, filters)
}

func (h *Handler) loadOverview(ctx context.Context, aliasRows []aliasRow, filters dashboardFilters, now time.Time) overviewPanel {
	panel := overviewPanel{
		ActiveAliases:   len(aliasRows) - countAliasesByStatus(aliasRows, aliasStatusExpired),
		ExpiringAliases: countAliasesByStatus(aliasRows, aliasStatusExpiring),
		Recent:          []messageRow{},
	}
	recent, err := h.service.ListMessagePage(ctx, mailbox.MessageQuery{Limit: overviewRecentLimit})
	if err != nil {
		panel.ErrorMessage = dashboardErrorMessage(ctx, "list recent messages", err, overviewLoadFailedMessage)
		return panel
	}
	lastDay, err := h.service.ListMessagePage(ctx, mailbox.MessageQuery{
		ReceivedAfter: now.Add(-receivedWithinDurations[receivedWithinDay]),
		Limit:         messageCountProbeLimit,
	})
	if err != nil {
		panel.ErrorMessage = dashboardErrorMessage(ctx, "count messages from last day", err, overviewLoadFailedMessage)
		return panel
	}

	panel.Recent = buildMessageRows(recent.Messages, filters)
	panel.IndexedMessages = recent.Total
	panel.MessagesLastDay = lastDay.Total
	return panel
}

func dashboardErrorMessage(ctx context.Context, operation string, err error, fallback string) string {
	var validationError *mailbox.ValidationError
	if errors.As(err, &validationError) {
		return validationError.Error()
	}

	slog.ErrorContext(ctx, "dashboard: "+operation, "error", err)
	return fallback
}

func dashboardRedirectTarget(request *http.Request) string {
	view := parseDashboardView(request.FormValue(queryView))
	return dashboardFilters{View: view, Received: receivedWithinAny, Page: firstPage}.href()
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

	http.Redirect(response, request, dashboardRedirectTarget(request), http.StatusSeeOther)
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

	http.Redirect(response, request, dashboardRedirectTarget(request), http.StatusSeeOther)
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

	http.Redirect(response, request, dashboardRedirectTarget(request), http.StatusSeeOther)
}

func writeDashboardOperationError(response http.ResponseWriter, err error) {
	var validationError *mailbox.ValidationError
	if errors.As(err, &validationError) {
		http.Error(response, validationError.Error(), http.StatusBadRequest)
		return
	}

	http.Error(response, "operation failed", http.StatusInternalServerError)
}

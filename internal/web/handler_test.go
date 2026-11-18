package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"verification-mailbox/internal/mailbox"
	"verification-mailbox/internal/mailhealth"
	"verification-mailbox/internal/redisstore"
)

func TestDashboardRedirectsUnauthenticatedUserToLogin(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	request := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/login" {
		t.Fatalf("expected redirect to login, got status %d and location %q", response.Code, response.Header().Get("Location"))
	}
}

func TestLoginPageShowsCredentialForm(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	request := httptest.NewRequest(http.MethodGet, "/login", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `name="username"`) || !strings.Contains(response.Body.String(), `name="password"`) {
		t.Fatalf("expected login form, got status %d and body %q", response.Code, response.Body.String())
	}
}

func TestLoginCreatesSessionThatGrantsDashboardAccess(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	cookie := loginDashboard(t, handler)
	request := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	request.AddCookie(cookie)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected dashboard status 200, got %d", response.Code)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("expected hardened session cookie, got %#v", cookie)
	}
}

func TestLoginRejectsInvalidCredentialsWithoutCreatingSession(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	form := url.Values{"username": {"admin"}, "password": {"wrong-password"}}
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized || len(response.Result().Cookies()) != 0 {
		t.Fatalf("expected rejected login without cookie, got status %d", response.Code)
	}
}

func TestLogoutClearsSession(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	cookie := loginDashboard(t, handler)
	form := url.Values{"csrf_token": {"csrf-token"}}
	request := httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(cookie)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	cookies := response.Result().Cookies()
	if response.Code != http.StatusSeeOther || len(cookies) != 1 || cookies[0].MaxAge != -1 {
		t.Fatalf("expected logout to clear cookie, got status %d and cookies %#v", response.Code, cookies)
	}
}

func TestCloudflareWebhookRouteIsPublic(t *testing.T) {
	t.Parallel()

	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	store := redisstore.New(client)
	service := mailbox.NewService("kimandev.site", 15*time.Minute, store)
	webhook := http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusAccepted)
	})
	handler := NewHandler("api-token", "admin", "dashboard-password", "session-secret-long-enough", "csrf-token", &recordingHealthChecker{}, service, webhook)
	request := httptest.NewRequest(http.MethodPost, "/webhooks/cloudflare/inbound", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status 202, got %d", response.Code)
	}
}

func TestDashboardShowsAliasesAndLatestCode(t *testing.T) {
	t.Parallel()

	handler, store := newWebHandlerTest(t)
	address := "github-a8f3c2@verify.example.com"
	ctx := context.Background()
	alias := mailbox.Alias{
		Address:   address,
		Label:     "github",
		CreatedAt: time.Date(2026, time.November, 17, 17, 45, 0, 0, time.UTC),
		ExpiresAt: time.Date(2026, time.November, 17, 18, 0, 0, 0, time.UTC),
	}
	if err := store.CreateAlias(ctx, alias, 15*time.Minute); err != nil {
		t.Fatalf("create alias: %v", err)
	}
	if _, err := store.SaveMessageIfNew(ctx, mailbox.Message{
		ID:               "message-1",
		AliasAddress:     address,
		Sender:           "noreply@example.com",
		Subject:          "Verify your account",
		VerificationCode: "847291",
	}, 15*time.Minute); err != nil {
		t.Fatalf("save message: %v", err)
	}
	request := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	request.AddCookie(loginDashboard(t, handler))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", response.Code)
	}
	body := response.Body.String()
	if !strings.Contains(body, address) || !strings.Contains(body, "847291") || !strings.Contains(body, `action="/logout"`) || !strings.Contains(body, `action="/dashboard/aliases/test"`) {
		t.Fatalf("expected dashboard to show alias and code, got %q", body)
	}
}

func TestDashboardSendsTestEmailForAlias(t *testing.T) {
	t.Parallel()

	checker := &recordingHealthChecker{}
	handler, _ := newWebHandlerWithHealthCheckerTest(t, checker)
	form := url.Values{
		"address":    {"test1@verify.example.com"},
		"csrf_token": {"csrf-token"},
	}
	request := httptest.NewRequest(http.MethodPost, "/dashboard/aliases/test", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(loginDashboard(t, handler))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/dashboard?test=sent" {
		t.Fatalf("expected sent redirect, got status %d and location %q", response.Code, response.Header().Get("Location"))
	}
	if checker.address != "test1@verify.example.com" {
		t.Fatalf("expected checker address, got %q", checker.address)
	}
}

func TestDashboardShowsRateLimitStatusForRepeatedTest(t *testing.T) {
	t.Parallel()

	checker := &recordingHealthChecker{err: &mailhealth.RateLimitError{Address: "test1@verify.example.com"}}
	handler, _ := newWebHandlerWithHealthCheckerTest(t, checker)
	form := url.Values{
		"address":    {"test1@verify.example.com"},
		"csrf_token": {"csrf-token"},
	}
	request := httptest.NewRequest(http.MethodPost, "/dashboard/aliases/test", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(loginDashboard(t, handler))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/dashboard?test=limited" {
		t.Fatalf("expected rate-limit redirect, got status %d and location %q", response.Code, response.Header().Get("Location"))
	}
}

func TestDashboardRendersTestEmailFailureNotice(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	request := httptest.NewRequest(http.MethodGet, "/dashboard?test=failed", nil)
	request.AddCookie(loginDashboard(t, handler))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Could not send the test email") {
		t.Fatalf("expected test failure notice, got status %d and body %q", response.Code, response.Body.String())
	}
}

func TestDashboardRejectsFormWithoutCSRFToken(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	form := url.Values{"label": {"github"}}
	request := httptest.NewRequest(http.MethodPost, "/dashboard/aliases", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(loginDashboard(t, handler))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", response.Code)
	}
}

func TestDashboardCreatesAliasWithValidCSRFToken(t *testing.T) {
	t.Parallel()

	handler, store := newWebHandlerTest(t)
	form := url.Values{"label": {"github"}, "csrf_token": {"csrf-token"}}
	request := httptest.NewRequest(http.MethodPost, "/dashboard/aliases", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(loginDashboard(t, handler))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("expected status 303, got %d", response.Code)
	}
	aliases, err := store.ListAliases(context.Background())
	if err != nil {
		t.Fatalf("list aliases: %v", err)
	}
	if len(aliases) != 1 || aliases[0].Label != "github" {
		t.Fatalf("expected one github alias, got %#v", aliases)
	}
}

func TestDashboardDeletesAliasWithValidCSRFToken(t *testing.T) {
	t.Parallel()

	handler, store := newWebHandlerTest(t)
	address := "github-a8f3c2@verify.example.com"
	if err := store.CreateAlias(context.Background(), mailbox.Alias{Address: address}, 15*time.Minute); err != nil {
		t.Fatalf("create alias: %v", err)
	}
	form := url.Values{"address": {address}, "csrf_token": {"csrf-token"}}
	request := httptest.NewRequest(http.MethodPost, "/dashboard/aliases/delete", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(loginDashboard(t, handler))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("expected status 303, got %d", response.Code)
	}
	aliases, err := store.ListAliases(context.Background())
	if err != nil {
		t.Fatalf("list aliases: %v", err)
	}
	if len(aliases) != 0 {
		t.Fatalf("expected alias to be deleted, got %#v", aliases)
	}
}

func TestCreateAliasAPIRequiresBearerTokenAndReturnsAlias(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	unauthorizedRequest := httptest.NewRequest(http.MethodPost, "/v1/aliases", strings.NewReader(`{"label":"github"}`))
	unauthorizedResponse := httptest.NewRecorder()
	handler.ServeHTTP(unauthorizedResponse, unauthorizedRequest)
	if unauthorizedResponse.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthenticated status 401, got %d", unauthorizedResponse.Code)
	}

	request := httptest.NewRequest(http.MethodPost, "/v1/aliases", strings.NewReader(`{"label":"github"}`))
	request.Header.Set("Authorization", "Bearer api-token")
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", response.Code, response.Body.String())
	}

	var alias mailbox.Alias
	if err := json.NewDecoder(response.Body).Decode(&alias); err != nil {
		t.Fatalf("decode alias response: %v", err)
	}
	if alias.Label != "github" || !strings.HasSuffix(alias.Address, "@verify.example.com") {
		t.Fatalf("unexpected alias response %#v", alias)
	}
}

func TestCreateAliasBatchAPIReturnsNumberedAliases(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	request := httptest.NewRequest(http.MethodPost, "/v1/aliases/batch", strings.NewReader(`{"prefix":"test","start":1,"count":2}`))
	request.Header.Set("Authorization", "Bearer api-token")
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", response.Code, response.Body.String())
	}
	var aliases []mailbox.Alias
	if err := json.NewDecoder(response.Body).Decode(&aliases); err != nil {
		t.Fatalf("decode aliases response: %v", err)
	}
	if len(aliases) != 2 || aliases[0].Address != "test1@verify.example.com" || aliases[1].Address != "test2@verify.example.com" {
		t.Fatalf("unexpected aliases response %#v", aliases)
	}
}

func TestDashboardCreatesNumberedAliases(t *testing.T) {
	t.Parallel()

	handler, store := newWebHandlerTest(t)
	form := url.Values{
		"prefix":     {"test"},
		"start":      {"1"},
		"count":      {"2"},
		"csrf_token": {"csrf-token"},
	}
	request := httptest.NewRequest(http.MethodPost, "/dashboard/aliases/batch", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(loginDashboard(t, handler))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusSeeOther {
		t.Fatalf("expected status 303, got %d: %s", response.Code, response.Body.String())
	}
	aliases, err := store.ListAliases(context.Background())
	if err != nil {
		t.Fatalf("list aliases: %v", err)
	}
	if len(aliases) != 2 {
		t.Fatalf("expected two aliases, got %#v", aliases)
	}
}

func TestAPIRejectsTokenWithoutBearerScheme(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	request := httptest.NewRequest(http.MethodGet, "/v1/aliases", nil)
	request.Header.Set("Authorization", "api-token")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", response.Code)
	}
}

func TestCreateAliasAPIRejectsTrailingJSON(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	request := httptest.NewRequest(http.MethodPost, "/v1/aliases", strings.NewReader(`{"label":"github"}{"label":"extra"}`))
	request.Header.Set("Authorization", "Bearer api-token")
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
}

func TestDashboardRejectsOversizedForm(t *testing.T) {
	t.Parallel()

	handler, _ := newWebHandlerTest(t)
	body := "label=github&csrf_token=csrf-token&padding=" + strings.Repeat("x", 64<<10)
	request := httptest.NewRequest(http.MethodPost, "/dashboard/aliases", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(loginDashboard(t, handler))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
}

func TestDashboardDoesNotExposeStorageErrors(t *testing.T) {
	t.Parallel()

	handler := NewHandler(
		"api-token",
		"admin",
		"dashboard-password",
		"session-secret-long-enough",
		"csrf-token",
		&recordingHealthChecker{},
		&failingMailboxService{},
		http.NotFoundHandler(),
	)
	form := url.Values{"label": {"github"}, "csrf_token": {"csrf-token"}}
	request := httptest.NewRequest(http.MethodPost, "/dashboard/aliases", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(loginDashboard(t, handler))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", response.Code)
	}
	if strings.Contains(response.Body.String(), "redis-password") {
		t.Fatal("expected storage error details to be hidden")
	}
}

func newWebHandlerTest(t *testing.T) (http.Handler, *redisstore.Store) {
	return newWebHandlerWithHealthCheckerTest(t, &recordingHealthChecker{})
}

func newWebHandlerWithHealthCheckerTest(t *testing.T, checker EmailHealthChecker) (http.Handler, *redisstore.Store) {
	t.Helper()

	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	store := redisstore.New(client)
	service := mailbox.NewService("verify.example.com", 15*time.Minute, store)
	webhook := http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusOK)
	})

	return NewHandler(
		"api-token",
		"admin",
		"dashboard-password",
		"session-secret-long-enough",
		"csrf-token",
		checker,
		service,
		webhook,
	), store
}

type recordingHealthChecker struct {
	address string
	err     error
}

func (c *recordingHealthChecker) Check(_ context.Context, address string) (string, error) {
	c.address = address
	return "593184", c.err
}

func loginDashboard(t *testing.T, handler http.Handler) *http.Cookie {
	t.Helper()

	form := url.Values{"username": {"admin"}, "password": {"dashboard-password"}}
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("login: expected status 303, got %d: %s", response.Code, response.Body.String())
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("login: expected one session cookie, got %#v", cookies)
	}

	return cookies[0]
}

type failingMailboxService struct{}

func (s *failingMailboxService) CreateAlias(context.Context, string) (mailbox.Alias, error) {
	return mailbox.Alias{}, errors.New("redis-password")
}

func (s *failingMailboxService) CreateNumberedAliases(context.Context, string, int, int) ([]mailbox.Alias, error) {
	return nil, errors.New("redis-password")
}

func (s *failingMailboxService) ListAliases(context.Context) ([]mailbox.Alias, error) {
	return nil, errors.New("redis-password")
}

func (s *failingMailboxService) DeleteAlias(context.Context, string) error {
	return errors.New("redis-password")
}

func (s *failingMailboxService) LatestMessage(context.Context, string) (mailbox.Message, bool, error) {
	return mailbox.Message{}, false, errors.New("redis-password")
}

func (s *failingMailboxService) ListMessages(context.Context, string, int) ([]mailbox.Message, error) {
	return nil, errors.New("redis-password")
}

func (s *failingMailboxService) ListMessagePage(context.Context, mailbox.MessageQuery) (mailbox.MessagePage, error) {
	return mailbox.MessagePage{}, errors.New("redis-password")
}

func (s *failingMailboxService) GetMessage(context.Context, string, string) (mailbox.Message, bool, error) {
	return mailbox.Message{}, false, errors.New("redis-password")
}

func (s *failingMailboxService) Domain() string {
	return "verify.example.com"
}

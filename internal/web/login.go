package web

import (
	"html/template"
	"net/http"
	"time"
)

var loginPage = template.Must(template.New("login").Parse(loginTemplate))

type loginData struct {
	HasError bool
}

func (h *Handler) showLogin(response http.ResponseWriter, request *http.Request) {
	if h.hasValidSession(request) {
		http.Redirect(response, request, "/dashboard", http.StatusSeeOther)
		return
	}

	h.renderLogin(response, http.StatusOK, false)
}

func (h *Handler) login(response http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(response, request.Body, maxFormBodyBytes)
	if err := request.ParseForm(); err != nil {
		h.renderLogin(response, http.StatusBadRequest, true)
		return
	}
	if !secureEqual(request.FormValue("username"), h.dashboardUsername) || !secureEqual(request.FormValue("password"), h.dashboardPassword) {
		h.renderLogin(response, http.StatusUnauthorized, true)
		return
	}

	http.SetCookie(response, &http.Cookie{
		Name:     sessionCookieName,
		Value:    h.sessions.create(h.dashboardUsername),
		Path:     "/",
		MaxAge:   int(sessionDuration.Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(response, request, "/dashboard", http.StatusSeeOther)
}

func (h *Handler) logout(response http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(response, request.Body, maxFormBodyBytes)
	if err := request.ParseForm(); err != nil {
		http.Error(response, "invalid form", http.StatusBadRequest)
		return
	}
	if !secureEqual(request.FormValue("csrf_token"), h.csrfToken) {
		http.Error(response, "invalid CSRF token", http.StatusForbidden)
		return
	}

	http.SetCookie(response, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(1, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(response, request, "/login", http.StatusSeeOther)
}

func (h *Handler) renderLogin(response http.ResponseWriter, status int, hasError bool) {
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.WriteHeader(status)
	_ = loginPage.Execute(response, loginData{HasError: hasError})
}

func (h *Handler) hasValidSession(request *http.Request) bool {
	cookie, err := request.Cookie(sessionCookieName)
	return err == nil && h.sessions.isValid(cookie.Value, h.dashboardUsername)
}

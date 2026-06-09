package handler

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"taskmanager/internal/auth"
	"taskmanager/internal/transport/dto"
)

type AuthHandler struct {
	service *auth.AuthService
	log     *slog.Logger
	tmpl    *template.Template
}

func NewAuthHandler(service *auth.AuthService, log *slog.Logger) (*AuthHandler, error) {
	tmpl, err := template.ParseFiles("templates/login.html")
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}
	return &AuthHandler{service: service, log: log, tmpl: tmpl}, nil
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.jsonError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	user, err := h.service.Register(r.Context(), req.Login, req.Password)
	if err != nil {
		h.jsonError(w, http.StatusBadRequest, "registration_failed")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dto.UserResponse{ID: user.ID, Login: user.Login})
}

func (h *AuthHandler) Authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	clientID, redirectURI, state := q.Get("client_id"), q.Get("redirect_uri"), q.Get("state")

	if clientID == "" || redirectURI == "" || state == "" || q.Get("response_type") != "code" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if _, err := url.Parse(redirectURI); err != nil || len(redirectURI) < 5 || redirectURI[:5] != "https" {
		http.Error(w, "bad redirect_uri", http.StatusBadRequest)
		return
	}

	loginURL := fmt.Sprintf("/v1/auth/login?client_id=%s&redirect_uri=%s&state=%s",
		url.QueryEscape(clientID), url.QueryEscape(redirectURI), url.QueryEscape(state))
	http.Redirect(w, r, loginURL, http.StatusFound)
}

func (h *AuthHandler) ShowLogin(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	data := dto.LoginTemplateData{
		ClientID:      q.Get("client_id"),
		RedirectURI:   q.Get("redirect_uri"),
		State:         q.Get("state"),
		CodeChallenge: q.Get("code_challenge"),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.tmpl.Execute(w, data); err != nil {
		h.log.Error("render template", "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

// обработка формы
func (h *AuthHandler) ProcessLogin(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	username, password := r.FormValue("username"), r.FormValue("password")
	redirectURI, state, clientID := r.FormValue("redirect_uri"), r.FormValue("state"), r.FormValue("client_id")

	user, err := h.service.Authenticate(r.Context(), username, password) // ← ctx
	if err != nil {
		h.redirectError(w, r, redirectURI, "access_denied", state)
		return
	}

	code, err := h.service.CreateCode(r.Context(), user.ID, clientID, redirectURI)
	if err != nil {
		h.log.Error("create code", "error", err)
		h.redirectError(w, r, redirectURI, "server_error", state)
		return
	}

	u, _ := url.Parse(redirectURI)
	q := u.Query()
	q.Set("code", code)
	q.Set("state", state)
	u.RawQuery = q.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

func (h *AuthHandler) Token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.jsonError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	req := dto.TokenRequest{
		GrantType:   r.FormValue("grant_type"),
		Code:        r.FormValue("code"),
		RedirectURI: r.FormValue("redirect_uri"),
		ClientID:    r.FormValue("client_id"),
	}

	userID, err := h.service.ExchangeCode(r.Context(), req.Code, req.RedirectURI, req.ClientID)
	if err != nil {
		h.jsonError(w, http.StatusBadRequest, "invalid_grant")
		return
	}

	accessToken, err := h.service.CreateToken(userID)
	if err != nil {
		h.jsonError(w, http.StatusInternalServerError, "server_error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dto.AuthTokenResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(h.service.GetTokenTTL().Seconds()),
	})
}

func (h *AuthHandler) redirectError(w http.ResponseWriter, r *http.Request, uri, errCode, state string) {
	u, err := url.Parse(uri)
	if err != nil {
		http.Error(w, fmt.Sprintf("OAuth2 error: %s", errCode), http.StatusBadRequest)
		return
	}
	q := u.Query()
	q.Set("error", errCode)
	if state != "" {
		q.Set("state", state)
	}
	u.RawQuery = q.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

func (h *AuthHandler) jsonError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": code})
}

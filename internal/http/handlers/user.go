package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"

	appUser "stealth-lens/internal/application/user"
	mapErrors "stealth-lens/internal/http/http_errors"
	"stealth-lens/internal/http/middlewares"
	"stealth-lens/internal/httpx"
	"stealth-lens/internal/infra/security"
)

type UserHandler struct {
	service *appUser.UserService
}

func NewUserHandler(service *appUser.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) CreateUserHandler(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodPost {
		return httpx.MethodNotAllowed(errors.New("method not allowed"))
	}

	var dto appUser.CreateUserDto
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		return httpx.BadRequest(errors.New("corpo invalido"))
	}

	if err := h.service.CreateUser(r.Context(), dto); err != nil {
		return mapErrors.MapErrorsUser(err)
	}

	w.WriteHeader(http.StatusCreated)
	return json.NewEncoder(w).Encode(map[string]string{
		"message": "user created",
	})
}

func (h *UserHandler) GetAllUsersInSystem(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	users, err := h.service.GetAllUsersInSystem(ctx)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	return json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) MeHandler(w http.ResponseWriter, r *http.Request) error {
	userID, err := middlewares.UserIDFromContext(r.Context())
	if err != nil {
		return httpx.Unauthorized(err)
	}

	loggedUser, err := h.service.GetUserByID(r.Context(), userID)
	if err != nil {
		return mapErrors.MapErrorsUser(err)
	}

	return json.NewEncoder(w).Encode(loggedUser)
}
func (h *UserHandler) LoginHandler(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodPost {
		return httpx.MethodNotAllowed(errors.New("method not allowed"))
	}

	var dto appUser.LoginDto
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		return httpx.BadRequest(errors.New("corpo invalido"))
	}

	loggedUser, err := h.service.Login(r.Context(), dto)
	if err != nil {
		return mapErrors.MapErrorsUser(err)
	}

	token, err := security.GenerateTokenJWT(loggedUser.ID)
	if err != nil {
		return httpx.Internal(err)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    token,
		Path:     "/",
		MaxAge:   60 * 60 * 12,
		HttpOnly: true,
		SameSite: cookieSameSiteMode(r),
		Secure:   shouldUseSecureCookie(r),
	})

	return json.NewEncoder(w).Encode(map[string]any{
		"message":      "login realizado com sucesso",
		"access_token": token,
		"user":         loggedUser,
	})
}

func cookieSameSiteMode(r *http.Request) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("COOKIE_SAMESITE"))) {
	case "none":
		return http.SameSiteNoneMode
	case "strict":
		return http.SameSiteStrictMode
	case "lax":
		return http.SameSiteLaxMode
	default:
		if shouldUseSecureCookie(r) {
			return http.SameSiteNoneMode
		}

		return http.SameSiteLaxMode
	}
}

func shouldUseSecureCookie(r *http.Request) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("COOKIE_SECURE"))) {
	case "true":
		return true
	case "false":
		return false
	default:
		return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	}
}

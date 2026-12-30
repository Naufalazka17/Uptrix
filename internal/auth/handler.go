package auth

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/uptrix/uptrix/internal/middleware"
	"github.com/uptrix/uptrix/internal/platform/httpserver"
)

// Handler exposes HTTP endpoints for authentication.
type Handler struct {
	service *Service
	log     *slog.Logger
}

// NewHandler creates a new auth Handler.
func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, log: log}
}

// Register handles POST /api/v1/auth/register.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var input RegisterInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid request body",
		})
		return
	}

	res, err := h.service.Register(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
		case errors.Is(err, ErrEmailAlreadyExists):
			httpserver.WriteJSON(w, http.StatusConflict, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
		default:
			h.log.ErrorContext(r.Context(), "register failed", slog.String("error", err.Error()))
			httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
				Success: false,
				Message: "internal server error",
			})
		}
		return
	}

	httpserver.WriteJSON(w, http.StatusCreated, httpserver.Response{
		Success: true,
		Message: "User registered successfully",
		Data:    res,
	})
}

// Login handles POST /api/v1/auth/login.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var input LoginInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid request body",
		})
		return
	}

	res, err := h.service.Login(r.Context(), input)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			httpserver.WriteJSON(w, http.StatusUnauthorized, httpserver.Response{
				Success: false,
				Message: ErrInvalidCredentials.Error(),
			})
			return
		}
		h.log.ErrorContext(r.Context(), "login failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Login successful",
		Data:    res,
	})
}

// Me handles GET /api/v1/auth/me.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpserver.WriteJSON(w, http.StatusUnauthorized, httpserver.Response{
			Success: false,
			Message: "unauthorized",
		})
		return
	}

	user, err := h.service.GetUserByID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			httpserver.WriteJSON(w, http.StatusNotFound, httpserver.Response{
				Success: false,
				Message: "user not found",
			})
			return
		}
		h.log.ErrorContext(r.Context(), "get current user failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "User profile retrieved",
		Data:    user,
	})
}

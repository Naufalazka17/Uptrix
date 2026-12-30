package workspace

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/uptrix/uptrix/internal/middleware"
	"github.com/uptrix/uptrix/internal/platform/httpserver"
)

// Handler exposes HTTP endpoints for workspace management.
type Handler struct {
	service *Service
	log     *slog.Logger
}

// NewHandler creates a new workspace Handler.
func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, log: log}
}

// Create handles POST /api/v1/workspaces.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpserver.WriteJSON(w, http.StatusUnauthorized, httpserver.Response{
			Success: false,
			Message: "unauthorized",
		})
		return
	}

	var input CreateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid request body",
		})
		return
	}

	ws, err := h.service.Create(r.Context(), userID, input)
	if err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
		case errors.Is(err, ErrSlugAlreadyExists):
			httpserver.WriteJSON(w, http.StatusConflict, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
		default:
			h.log.ErrorContext(r.Context(), "create workspace failed", slog.String("error", err.Error()))
			httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
				Success: false,
				Message: "internal server error",
			})
		}
		return
	}

	httpserver.WriteJSON(w, http.StatusCreated, httpserver.Response{
		Success: true,
		Message: "Workspace created successfully",
		Data:    ws,
	})
}

// List handles GET /api/v1/workspaces.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httpserver.WriteJSON(w, http.StatusUnauthorized, httpserver.Response{
			Success: false,
			Message: "unauthorized",
		})
		return
	}

	list, err := h.service.ListForUser(r.Context(), userID)
	if err != nil {
		h.log.ErrorContext(r.Context(), "list workspaces failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Workspaces retrieved successfully",
		Data:    list,
	})
}

// Get handles GET /api/v1/workspaces/{workspaceID}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid workspace ID",
		})
		return
	}

	ws, err := h.service.GetByID(r.Context(), workspaceID)
	if err != nil {
		if errors.Is(err, ErrWorkspaceNotFound) {
			httpserver.WriteJSON(w, http.StatusNotFound, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
			return
		}
		h.log.ErrorContext(r.Context(), "get workspace failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	if role, ok := middleware.WorkspaceRoleFromContext(r.Context()); ok {
		ws.Role = role
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Workspace retrieved successfully",
		Data:    ws,
	})
}

// AddMember handles POST /api/v1/workspaces/{workspaceID}/members.
func (h *Handler) AddMember(w http.ResponseWriter, r *http.Request) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid workspace ID",
		})
		return
	}

	var input AddMemberInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid request body",
		})
		return
	}

	if err := h.service.AddMember(r.Context(), workspaceID, input); err != nil {
		if errors.Is(err, ErrValidation) {
			httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
			return
		}
		h.log.ErrorContext(r.Context(), "add workspace member failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Workspace member added successfully",
	})
}

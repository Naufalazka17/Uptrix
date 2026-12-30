package monitor

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/uptrix/uptrix/internal/platform/httpserver"
)

// Handler exposes HTTP endpoints for monitor CRUD and check history.
type Handler struct {
	service *Service
	log     *slog.Logger
}

// NewHandler creates a new monitor Handler.
func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, log: log}
}

// Create handles POST /api/v1/workspaces/{workspaceID}/monitors.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := parseUUIDParam(w, r, "workspaceID")
	if !ok {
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

	m, err := h.service.Create(r.Context(), workspaceID, input)
	if err != nil {
		if errors.Is(err, ErrValidation) {
			httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
			return
		}
		h.log.ErrorContext(r.Context(), "create monitor failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusCreated, httpserver.Response{
		Success: true,
		Message: "Monitor created successfully",
		Data:    m,
	})
}

// List handles GET /api/v1/workspaces/{workspaceID}/monitors.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := parseUUIDParam(w, r, "workspaceID")
	if !ok {
		return
	}

	monitors, err := h.service.ListByWorkspace(r.Context(), workspaceID)
	if err != nil {
		h.log.ErrorContext(r.Context(), "list monitors failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Monitors retrieved successfully",
		Data:    monitors,
	})
}

// Get handles GET /api/v1/workspaces/{workspaceID}/monitors/{monitorID}.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := parseUUIDParam(w, r, "workspaceID")
	if !ok {
		return
	}
	monitorID, ok := parseUUIDParam(w, r, "monitorID")
	if !ok {
		return
	}

	m, err := h.service.GetByID(r.Context(), workspaceID, monitorID)
	if err != nil {
		if errors.Is(err, ErrMonitorNotFound) {
			httpserver.WriteJSON(w, http.StatusNotFound, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
			return
		}
		h.log.ErrorContext(r.Context(), "get monitor failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Monitor retrieved successfully",
		Data:    m,
	})
}

// Update handles PATCH /api/v1/workspaces/{workspaceID}/monitors/{monitorID}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := parseUUIDParam(w, r, "workspaceID")
	if !ok {
		return
	}
	monitorID, ok := parseUUIDParam(w, r, "monitorID")
	if !ok {
		return
	}

	var input UpdateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid request body",
		})
		return
	}

	m, err := h.service.Update(r.Context(), workspaceID, monitorID, input)
	if err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
		case errors.Is(err, ErrMonitorNotFound):
			httpserver.WriteJSON(w, http.StatusNotFound, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
		default:
			h.log.ErrorContext(r.Context(), "update monitor failed", slog.String("error", err.Error()))
			httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
				Success: false,
				Message: "internal server error",
			})
		}
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Monitor updated successfully",
		Data:    m,
	})
}

// Delete handles DELETE /api/v1/workspaces/{workspaceID}/monitors/{monitorID}.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := parseUUIDParam(w, r, "workspaceID")
	if !ok {
		return
	}
	monitorID, ok := parseUUIDParam(w, r, "monitorID")
	if !ok {
		return
	}

	if err := h.service.Delete(r.Context(), workspaceID, monitorID); err != nil {
		if errors.Is(err, ErrMonitorNotFound) {
			httpserver.WriteJSON(w, http.StatusNotFound, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
			return
		}
		h.log.ErrorContext(r.Context(), "delete monitor failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Monitor deleted successfully",
	})
}

// ListChecks handles GET /api/v1/workspaces/{workspaceID}/monitors/{monitorID}/checks.
func (h *Handler) ListChecks(w http.ResponseWriter, r *http.Request) {
	workspaceID, ok := parseUUIDParam(w, r, "workspaceID")
	if !ok {
		return
	}
	monitorID, ok := parseUUIDParam(w, r, "monitorID")
	if !ok {
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	checks, err := h.service.ListChecks(r.Context(), workspaceID, monitorID, limit)
	if err != nil {
		h.log.ErrorContext(r.Context(), "list health checks failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Health checks retrieved successfully",
		Data:    checks,
	})
}

func parseUUIDParam(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid " + name,
		})
		return uuid.Nil, false
	}
	return id, true
}

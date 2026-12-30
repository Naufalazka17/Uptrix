package incident

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/uptrix/uptrix/internal/platform/httpserver"
)

// Handler exposes HTTP endpoints for incident management.
type Handler struct {
	service *Service
	log     *slog.Logger
}

// NewHandler creates a new incident Handler.
func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, log: log}
}

// List handles GET /api/v1/workspaces/{workspaceID}/incidents.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid workspace ID",
		})
		return
	}

	status := r.URL.Query().Get("status")
	incidents, err := h.service.ListByWorkspace(r.Context(), workspaceID, status)
	if err != nil {
		h.log.ErrorContext(r.Context(), "list incidents failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Incidents retrieved successfully",
		Data:    incidents,
	})
}

// Acknowledge handles POST /api/v1/workspaces/{workspaceID}/incidents/{incidentID}/acknowledge.
func (h *Handler) Acknowledge(w http.ResponseWriter, r *http.Request) {
	h.transition(w, r, h.service.Acknowledge, "Incident acknowledged")
}

// Resolve handles POST /api/v1/workspaces/{workspaceID}/incidents/{incidentID}/resolve.
func (h *Handler) Resolve(w http.ResponseWriter, r *http.Request) {
	h.transition(w, r, h.service.Resolve, "Incident resolved")
}

func (h *Handler) transition(
	w http.ResponseWriter,
	r *http.Request,
	fn func(ctx context.Context, workspaceID, incidentID uuid.UUID) (Incident, error),
	successMsg string,
) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid workspace ID",
		})
		return
	}
	incidentID, err := uuid.Parse(chi.URLParam(r, "incidentID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid incident ID",
		})
		return
	}

	inc, err := fn(r.Context(), workspaceID, incidentID)
	if err != nil {
		switch {
		case errors.Is(err, ErrIncidentNotFound):
			httpserver.WriteJSON(w, http.StatusNotFound, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
		case errors.Is(err, ErrInvalidState):
			httpserver.WriteJSON(w, http.StatusConflict, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
		default:
			h.log.ErrorContext(r.Context(), "incident transition failed", slog.String("error", err.Error()))
			httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
				Success: false,
				Message: "internal server error",
			})
		}
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: successMsg,
		Data:    inc,
	})
}

package analytics

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/uptrix/uptrix/internal/platform/httpserver"
)

// Handler exposes HTTP endpoints for monitor analytics.
type Handler struct {
	service *Service
	log     *slog.Logger
}

// NewHandler creates a new analytics Handler.
func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, log: log}
}

// GetMonitorSummary handles GET /api/v1/workspaces/{workspaceID}/monitors/{monitorID}/analytics.
func (h *Handler) GetMonitorSummary(w http.ResponseWriter, r *http.Request) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid workspace ID",
		})
		return
	}
	monitorID, err := uuid.Parse(chi.URLParam(r, "monitorID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid monitor ID",
		})
		return
	}

	window := r.URL.Query().Get("window")
	summary, err := h.service.GetMonitorSummary(r.Context(), workspaceID, monitorID, window)
	if err != nil {
		h.log.ErrorContext(r.Context(), "get monitor analytics failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Monitor analytics retrieved successfully",
		Data:    summary,
	})
}

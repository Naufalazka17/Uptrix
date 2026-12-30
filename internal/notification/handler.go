package notification

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/uptrix/uptrix/internal/platform/httpserver"
)

// Handler exposes HTTP endpoints for workspace notification channels.
type Handler struct {
	service *Service
	log     *slog.Logger
}

// NewHandler creates a new notification Handler.
func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, log: log}
}

// CreateChannel handles POST /api/v1/workspaces/{workspaceID}/notifications/channels.
func (h *Handler) CreateChannel(w http.ResponseWriter, r *http.Request) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid workspace ID",
		})
		return
	}

	var input CreateChannelInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid request body",
		})
		return
	}

	ch, err := h.service.CreateChannel(r.Context(), workspaceID, input)
	if err != nil {
		if errors.Is(err, ErrValidation) {
			httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
			return
		}
		h.log.ErrorContext(r.Context(), "create notification channel failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusCreated, httpserver.Response{
		Success: true,
		Message: "Notification channel created successfully",
		Data:    ch,
	})
}

// ListChannels handles GET /api/v1/workspaces/{workspaceID}/notifications/channels.
func (h *Handler) ListChannels(w http.ResponseWriter, r *http.Request) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid workspace ID",
		})
		return
	}

	channels, err := h.service.ListByWorkspace(r.Context(), workspaceID)
	if err != nil {
		h.log.ErrorContext(r.Context(), "list notification channels failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Notification channels retrieved successfully",
		Data:    channels,
	})
}

// DeleteChannel handles DELETE /api/v1/workspaces/{workspaceID}/notifications/channels/{channelID}.
func (h *Handler) DeleteChannel(w http.ResponseWriter, r *http.Request) {
	workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid workspace ID",
		})
		return
	}
	channelID, err := uuid.Parse(chi.URLParam(r, "channelID"))
	if err != nil {
		httpserver.WriteJSON(w, http.StatusBadRequest, httpserver.Response{
			Success: false,
			Message: "invalid channel ID",
		})
		return
	}

	if err := h.service.DeleteChannel(r.Context(), workspaceID, channelID); err != nil {
		if errors.Is(err, ErrChannelNotFound) {
			httpserver.WriteJSON(w, http.StatusNotFound, httpserver.Response{
				Success: false,
				Message: err.Error(),
			})
			return
		}
		h.log.ErrorContext(r.Context(), "delete notification channel failed", slog.String("error", err.Error()))
		httpserver.WriteJSON(w, http.StatusInternalServerError, httpserver.Response{
			Success: false,
			Message: "internal server error",
		})
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, httpserver.Response{
		Success: true,
		Message: "Notification channel deleted successfully",
	})
}

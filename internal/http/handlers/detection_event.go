package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	appDetection "stealth-lens/internal/application/detection"
	domainDetection "stealth-lens/internal/domain/detection"
	mapErrors "stealth-lens/internal/http/http_errors"
	"stealth-lens/internal/http/middlewares"
	"stealth-lens/internal/httpx"
)

type DetectionEventHandler struct {
	service *appDetection.DetectionEventService
}

func NewDetectionEventHandler(service *appDetection.DetectionEventService) *DetectionEventHandler {
	return &DetectionEventHandler{service: service}
}

func (h *DetectionEventHandler) CreateAgentDetectionEventHandler(w http.ResponseWriter, r *http.Request) error {
	userID, err := middlewares.UserIDFromContext(r.Context())
	if err != nil {
		return httpx.Unauthorized(err)
	}

	var dto appDetection.AgentDetectionEventDto
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		return httpx.BadRequest(err)
	}

	event, err := h.service.CreateFromAgent(r.Context(), userID, dto)
	if err != nil {
		return mapErrors.MapErrorsDetectionEvent(err)
	}
	attachSnapshotURL(event)

	w.WriteHeader(http.StatusCreated)
	return json.NewEncoder(w).Encode(event)
}

func (h *DetectionEventHandler) ListDetectionEventsHandler(w http.ResponseWriter, r *http.Request) error {
	userID, err := middlewares.UserIDFromContext(r.Context())
	if err != nil {
		return httpx.Unauthorized(err)
	}

	limit := 100
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsedLimit, parseErr := strconv.Atoi(rawLimit)
		if parseErr == nil {
			limit = parsedLimit
		}
	}

	events, err := h.service.ListByUser(r.Context(), userID, limit)
	if err != nil {
		return mapErrors.MapErrorsDetectionEvent(err)
	}

	for index := range events {
		attachSnapshotURL(&events[index])
	}

	return json.NewEncoder(w).Encode(events)
}

func (h *DetectionEventHandler) GetDetectionEventSnapshotHandler(w http.ResponseWriter, r *http.Request) error {
	userID, err := middlewares.UserIDFromContext(r.Context())
	if err != nil {
		return httpx.Unauthorized(err)
	}

	eventID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httpx.BadRequest(err)
	}

	event, err := h.service.GetSnapshotByID(r.Context(), userID, eventID)
	if err != nil {
		return mapErrors.MapErrorsDetectionEvent(err)
	}

	return writeDetectionEventSnapshot(w, event)
}

func (h *DetectionEventHandler) GetPublicDetectionEventSnapshotHandler(w http.ResponseWriter, r *http.Request) error {
	eventID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httpx.BadRequest(err)
	}

	token := strings.TrimSpace(r.URL.Query().Get("token"))
	event, err := h.service.GetSnapshotByPublicToken(r.Context(), eventID, token)
	if err != nil {
		return mapErrors.MapErrorsDetectionEvent(err)
	}

	return writeDetectionEventSnapshot(w, event)
}

func writeDetectionEventSnapshot(w http.ResponseWriter, event *domainDetection.DetectionEvent) error {
	contentType := strings.TrimSpace(event.SnapshotMimeType)
	if contentType == "" {
		contentType = http.DetectContentType(event.SnapshotData)
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "private, max-age=300")
	if event.SnapshotFilename != "" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", event.SnapshotFilename))
	}
	w.WriteHeader(http.StatusOK)
	_, writeErr := w.Write(event.SnapshotData)
	return writeErr
}

func attachSnapshotURL(event *domainDetection.DetectionEvent) {
	if event == nil || event.ID == uuid.Nil || event.SnapshotSize <= 0 {
		return
	}

	event.SnapshotURL = fmt.Sprintf("/events/%s/snapshot", event.ID)
}

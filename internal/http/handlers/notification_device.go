package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	appNotification "stealth-lens/internal/application/notification"
	mapErrors "stealth-lens/internal/http/http_errors"
	"stealth-lens/internal/http/middlewares"
	"stealth-lens/internal/httpx"
)

type NotificationDeviceHandler struct {
	service *appNotification.NotificationDeviceService
}

func NewNotificationDeviceHandler(service *appNotification.NotificationDeviceService) *NotificationDeviceHandler {
	return &NotificationDeviceHandler{service: service}
}

func (h *NotificationDeviceHandler) RegisterNotificationDeviceHandler(w http.ResponseWriter, r *http.Request) error {
	userID, err := middlewares.UserIDFromContext(r.Context())
	if err != nil {
		return httpx.Unauthorized(err)
	}

	var dto appNotification.RegisterNotificationDeviceDto
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		return httpx.BadRequest(err)
	}

	device, err := h.service.RegisterDevice(r.Context(), userID, dto)
	if err != nil {
		return mapErrors.MapErrorsNotificationDevice(err)
	}

	w.WriteHeader(http.StatusCreated)
	return json.NewEncoder(w).Encode(device)
}

func (h *NotificationDeviceHandler) ListNotificationDevicesHandler(w http.ResponseWriter, r *http.Request) error {
	userID, err := middlewares.UserIDFromContext(r.Context())
	if err != nil {
		return httpx.Unauthorized(err)
	}

	devices, err := h.service.ListDevices(r.Context(), userID)
	if err != nil {
		return mapErrors.MapErrorsNotificationDevice(err)
	}

	return json.NewEncoder(w).Encode(devices)
}

func (h *NotificationDeviceHandler) DisableNotificationDeviceHandler(w http.ResponseWriter, r *http.Request) error {
	userID, err := middlewares.UserIDFromContext(r.Context())
	if err != nil {
		return httpx.Unauthorized(err)
	}

	deviceID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return httpx.BadRequest(err)
	}

	if err := h.service.DisableDevice(r.Context(), userID, deviceID); err != nil {
		return mapErrors.MapErrorsNotificationDevice(err)
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

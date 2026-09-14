package notification

import (
	"strings"

	"github.com/google/uuid"

	domainNotification "stealth-lens/internal/domain/notification"
)

type RegisterNotificationDeviceDto struct {
	ExpoPushToken string `json:"expo_push_token"`
	Platform      string `json:"platform"`
	DeviceName    string `json:"device_name"`
}

func ValidateRegisterNotificationDeviceDto(userID uuid.UUID, dto RegisterNotificationDeviceDto) (*domainNotification.NotificationDevice, error) {
	token := strings.TrimSpace(dto.ExpoPushToken)
	if userID == uuid.Nil || !isValidExpoPushToken(token) {
		return nil, domainNotification.ErrNotificationDeviceInvalidData
	}

	platform := normalizePlatform(dto.Platform)
	deviceName := strings.TrimSpace(dto.DeviceName)
	if len(deviceName) > 180 {
		deviceName = deviceName[:180]
	}

	return &domainNotification.NotificationDevice{
		UserID:        userID,
		ExpoPushToken: token,
		Platform:      platform,
		DeviceName:    deviceName,
		Enabled:       true,
	}, nil
}

func isValidExpoPushToken(token string) bool {
	return strings.HasPrefix(token, "ExpoPushToken[") || strings.HasPrefix(token, "ExponentPushToken[")
}

func normalizePlatform(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "ios":
		return "ios"
	case "android":
		return "android"
	case "web":
		return "web"
	default:
		return "unknown"
	}
}

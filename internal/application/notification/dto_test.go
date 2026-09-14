package notification

import (
	"testing"

	"github.com/google/uuid"
)

func TestValidateRegisterNotificationDeviceDtoAcceptsExpoToken(t *testing.T) {
	device, err := ValidateRegisterNotificationDeviceDto(uuid.New(), RegisterNotificationDeviceDto{
		ExpoPushToken: "ExpoPushToken[abc123]",
		Platform:      "ios",
		DeviceName:    "iPhone",
	})
	if err != nil {
		t.Fatalf("esperava token expo valido: %v", err)
	}

	if device.Platform != "ios" || device.DeviceName != "iPhone" {
		t.Fatalf("dispositivo normalizado incorretamente: %+v", device)
	}
}

func TestValidateRegisterNotificationDeviceDtoRejectsInvalidToken(t *testing.T) {
	_, err := ValidateRegisterNotificationDeviceDto(uuid.New(), RegisterNotificationDeviceDto{
		ExpoPushToken: "token-invalido",
	})
	if err == nil {
		t.Fatal("esperava rejeitar token invalido")
	}
}

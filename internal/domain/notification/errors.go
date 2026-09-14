package notification

import "errors"

var (
	ErrNotificationDeviceInvalidData = errors.New("dados do dispositivo de notificacao invalidos")
	ErrNotificationDeviceNotFound    = errors.New("dispositivo de notificacao nao encontrado")
)

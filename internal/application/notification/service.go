package notification

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	shared "stealth-lens/internal/application"
	domainDetection "stealth-lens/internal/domain/detection"
	domainNotification "stealth-lens/internal/domain/notification"
	repo "stealth-lens/internal/repository"
)

type NotificationDeviceService struct {
	repo   *repo.NotificationDeviceRepository
	sender PushSender
}

func NewNotificationDeviceService(repo *repo.NotificationDeviceRepository, sender PushSender) *NotificationDeviceService {
	return &NotificationDeviceService{repo: repo, sender: sender}
}

func (s *NotificationDeviceService) RegisterDevice(ctx context.Context, userID uuid.UUID, dto RegisterNotificationDeviceDto) (*domainNotification.NotificationDevice, error) {
	device, err := ValidateRegisterNotificationDeviceDto(userID, dto)
	if err != nil {
		return nil, err
	}

	saved, err := s.repo.UpsertNotificationDevice(ctx, userID, device)
	if err != nil {
		return nil, shared.ErrInDataBase
	}

	return saved, nil
}

func (s *NotificationDeviceService) ListDevices(ctx context.Context, userID uuid.UUID) ([]domainNotification.NotificationDevice, error) {
	devices, err := s.repo.GetNotificationDevicesByUser(ctx, userID)
	if err != nil {
		return nil, shared.ErrInDataBase
	}

	return devices, nil
}

func (s *NotificationDeviceService) DisableDevice(ctx context.Context, userID, deviceID uuid.UUID) error {
	if err := s.repo.DisableNotificationDevice(ctx, userID, deviceID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainNotification.ErrNotificationDeviceNotFound
		}
		return shared.ErrInDataBase
	}
	return nil
}

func (s *NotificationDeviceService) NotifyDetectionEvent(ctx context.Context, userID uuid.UUID, event *domainDetection.DetectionEvent) {
	if s == nil || s.sender == nil || event == nil || userID == uuid.Nil {
		return
	}

	devices, err := s.repo.GetActiveNotificationDevicesByUser(ctx, userID)
	if err != nil || len(devices) == 0 {
		return
	}

	tokens := make([]string, 0, len(devices))
	for _, device := range devices {
		tokens = append(tokens, device.ExpoPushToken)
	}

	go func() {
		_ = s.sender.SendDetectionAlert(context.Background(), tokens, event)
	}()
}

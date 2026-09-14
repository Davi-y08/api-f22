package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"stealth-lens/internal/domain/notification"
)

type NotificationDeviceRepository struct {
	db *gorm.DB
}

func NewNotificationDeviceRepository(db *gorm.DB) *NotificationDeviceRepository {
	return &NotificationDeviceRepository{db: db}
}

func (r *NotificationDeviceRepository) UpsertNotificationDevice(ctx context.Context, userID uuid.UUID, device *notification.NotificationDevice) (*notification.NotificationDevice, error) {
	now := time.Now().UTC()
	var existing notification.NotificationDevice
	err := r.db.WithContext(ctx).Model(&notification.NotificationDevice{}).
		Where("user_id = ? AND expo_push_token = ?", userID, device.ExpoPushToken).
		First(&existing).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		device.UserID = userID
		device.Enabled = true
		device.LastSeenAt = now
		if err := r.db.WithContext(ctx).Model(&notification.NotificationDevice{}).Create(device).Error; err != nil {
			return nil, err
		}
		return device, nil
	}

	updates := map[string]any{
		"platform":     device.Platform,
		"device_name":  device.DeviceName,
		"enabled":      true,
		"last_seen_at": now,
	}
	if err := r.db.WithContext(ctx).Model(&existing).Updates(updates).Error; err != nil {
		return nil, err
	}

	existing.Platform = device.Platform
	existing.DeviceName = device.DeviceName
	existing.Enabled = true
	existing.LastSeenAt = now
	return &existing, nil
}

func (r *NotificationDeviceRepository) GetNotificationDevicesByUser(ctx context.Context, userID uuid.UUID) ([]notification.NotificationDevice, error) {
	var devices []notification.NotificationDevice
	if err := r.db.WithContext(ctx).Model(&notification.NotificationDevice{}).
		Where("user_id = ?", userID).
		Order("last_seen_at DESC").
		Find(&devices).Error; err != nil {
		return nil, err
	}

	return devices, nil
}

func (r *NotificationDeviceRepository) GetActiveNotificationDevicesByUser(ctx context.Context, userID uuid.UUID) ([]notification.NotificationDevice, error) {
	var devices []notification.NotificationDevice
	if err := r.db.WithContext(ctx).Model(&notification.NotificationDevice{}).
		Where("user_id = ? AND enabled = ?", userID, true).
		Order("last_seen_at DESC").
		Find(&devices).Error; err != nil {
		return nil, err
	}

	return devices, nil
}

func (r *NotificationDeviceRepository) DisableNotificationDevice(ctx context.Context, userID, deviceID uuid.UUID) error {
	result := r.db.WithContext(ctx).Model(&notification.NotificationDevice{}).
		Where("id = ? AND user_id = ?", deviceID, userID).
		Update("enabled", false)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

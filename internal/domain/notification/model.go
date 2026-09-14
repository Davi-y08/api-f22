package notification

import (
	"time"

	"github.com/google/uuid"

	"stealth-lens/internal/domain/user"
)

type NotificationDevice struct {
	ID            uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID        uuid.UUID `json:"-" gorm:"type:uuid;not null;index;uniqueIndex:idx_notification_device_user_token"`
	User          user.User `json:"-" gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	ExpoPushToken string    `json:"expo_push_token" gorm:"size:255;not null;uniqueIndex:idx_notification_device_user_token"`
	Platform      string    `json:"platform" gorm:"size:32;not null;default:unknown"`
	DeviceName    string    `json:"device_name,omitempty" gorm:"size:180"`
	Enabled       bool      `json:"enabled" gorm:"not null;default:true"`
	LastSeenAt    time.Time `json:"last_seen_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

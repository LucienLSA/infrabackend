package notify

import (
    "aidoc-backend/internal/pkg/migrator"
    "time"
)

type NotificationRecipientModel struct {
    ID        int       `gorm:"column:id;primaryKey"`
    Channel   string    `gorm:"column:channel;size:64;index:idx_notify_channel_addr"`
    Address   string    `gorm:"column:address;size:191;index:idx_notify_channel_addr"`
    Enabled   bool      `gorm:"column:enabled;index:idx_notify_enabled"`
    CreatedAt time.Time `gorm:"column:created_at"`
    UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (NotificationRecipientModel) TableName() string { return "notification_recipients" }

func init() { migrator.RegisterAutoMigrate("notify", &NotificationRecipientModel{}) }


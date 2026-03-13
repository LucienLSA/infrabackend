package notify

import (
    "context"
    "gorm.io/gorm"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) List(channel string) ([]NotificationRecipientModel, error) {
    var list []NotificationRecipientModel
    q := r.db.Model(&NotificationRecipientModel{})
    if channel != "" { q = q.Where("channel = ?", channel) }
    if err := q.Where("enabled = ?", true).Order("id ASC").Find(&list).Error; err != nil { return nil, err }
    return list, nil
}

func (r *Repository) Upsert(ctx context.Context, channel, address string, enabled bool) error {
    var m NotificationRecipientModel
    tx := r.db.WithContext(ctx)
    if err := tx.Where("channel = ? AND address = ?", channel, address).First(&m).Error; err == nil {
        m.Enabled = enabled
        return tx.Save(&m).Error
    }
    m = NotificationRecipientModel{Channel: channel, Address: address, Enabled: enabled}
    return tx.Create(&m).Error
}

func (r *Repository) Remove(ctx context.Context, channel, address string) error {
    return r.db.WithContext(ctx).Where("channel = ? AND address = ?", channel, address).Delete(&NotificationRecipientModel{}).Error
}


package auth

import (
	"time"

	"aidoc-backend/internal/pkg/migrator"
	"gorm.io/gorm"
)

type AuthSession struct {
	ID              int64          `gorm:"column:id;primaryKey;autoIncrement"`
	AccountID       int64          `gorm:"column:account_id;index"`
	JTI             string         `gorm:"column:jti;size:128;uniqueIndex:uk_jti"`
	TokenHash       string         `gorm:"column:token_hash;size:191"`
	IssuedAt        time.Time      `gorm:"column:issued_at;precision:3"`
	ExpiresAt       time.Time      `gorm:"column:expires_at;precision:3;index"`
	RotatedFromJTI  *string        `gorm:"column:rotated_from_jti;size:128"`
	UA              *string        `gorm:"column:ua;size:255"`
	IP              *string        `gorm:"column:ip;size:64"`
	DeviceID        *string        `gorm:"column:device_id;size:128"`
	RolesSnapshot   *string        `gorm:"column:roles_snapshot;size:512"`
	Revoked         bool           `gorm:"column:revoked;type:tinyint(1);default:0;index"`
	CreatedAt       time.Time      `gorm:"column:created_at;precision:3"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;precision:3"`
	DeletedAt       gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (AuthSession) TableName() string { return "auth_sessions" }

type AuthRevokedToken struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement"`
	JTI        string    `gorm:"column:jti;size:128;uniqueIndex:uk_jti_type"`
	TokenType  string    `gorm:"column:token_type;size:16;uniqueIndex:uk_jti_type"`
	AccountID  *int64    `gorm:"column:account_id"`
	ExpiresAt  time.Time `gorm:"column:expires_at;precision:3;index"`
	Reason     *string   `gorm:"column:reason;size:128"`
	CreatedAt  time.Time `gorm:"column:created_at;precision:3"`
}

func (AuthRevokedToken) TableName() string { return "auth_revoked_tokens" }

func init() {
	migrator.RegisterAutoMigrate("auth", &AuthSession{}, &AuthRevokedToken{})
}

func CreateSession(db *gorm.DB, s *AuthSession, maxPerUser int) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(s).Error; err != nil {
			return err
		}
		if maxPerUser > 0 {
			var activeCount int64
			if err := tx.Model(&AuthSession{}).
				Where("account_id = ? AND revoked = 0 AND expires_at > ?", s.AccountID, time.Now()).
				Count(&activeCount).Error; err != nil {
				return err
			}
			if int(activeCount) > maxPerUser {
				extra := int(activeCount) - maxPerUser
				var olds []AuthSession
				if err := tx.
					Where("account_id = ? AND revoked = 0 AND expires_at > ?", s.AccountID, time.Now()).
					Order("issued_at ASC").
					Limit(extra).
					Find(&olds).Error; err != nil {
					return err
				}
				for _, o := range olds {
					_ = tx.Model(&AuthSession{}).Where("id = ?", o.ID).Update("revoked", true).Error
					_ = tx.Create(&AuthRevokedToken{
						JTI:       o.JTI,
						TokenType: "refresh",
						AccountID: &s.AccountID,
						ExpiresAt: o.ExpiresAt,
					}).Error
				}
			}
		}
		return nil
	})
}

func FindSessionByJTI(db *gorm.DB, jti string) (AuthSession, bool) {
	var s AuthSession
	if err := db.Where("jti = ?", jti).First(&s).Error; err != nil {
		return AuthSession{}, false
	}
	return s, true
}

func RotateSession(db *gorm.DB, old AuthSession, next *AuthSession) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(next).Error; err != nil {
			return err
		}
		if err := tx.Model(&AuthSession{}).Where("id = ?", old.ID).Update("revoked", true).Error; err != nil {
			return err
		}
		if err := tx.Create(&AuthRevokedToken{
			JTI:       old.JTI,
			TokenType: "refresh",
			AccountID: &old.AccountID,
			ExpiresAt: old.ExpiresAt,
			Reason:    strPtr("rotated"),
		}).Error; err != nil {
			return err
		}
		return nil
	})
}

func MarkAccessRevoked(db *gorm.DB, jti string, accountID *int64, expiresAt time.Time, reason string) error {
	rec := &AuthRevokedToken{JTI: jti, TokenType: "access", AccountID: accountID, ExpiresAt: expiresAt, Reason: strPtr(reason)}
	return db.Create(rec).Error
}

func IsTokenRevoked(db *gorm.DB, jti string, tokenType string) bool {
	var cnt int64
	_ = db.Model(&AuthRevokedToken{}).
		Where("jti = ? AND token_type = ? AND expires_at > ?", jti, tokenType, time.Now()).
		Count(&cnt).Error
	return cnt > 0
}

func CleanupExpired(db *gorm.DB) {
	now := time.Now()
	_ = db.Where("expires_at <= ?", now).Delete(&AuthRevokedToken{}).Error
	_ = db.Where("expires_at <= ?", now).Delete(&AuthSession{}).Error
}

func strPtr(s string) *string { if s == "" { return nil }; v := s; return &v }

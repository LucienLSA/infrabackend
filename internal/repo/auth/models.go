package auth

import (
	"aidoc-backend/internal/pkg/migrator"
	"gorm.io/gorm"
	"time"
)

type AuthInfo struct {
	ID           int64          `gorm:"column:id;primaryKey;autoIncrement"`
	Username     string         `gorm:"column:username;size:64;uniqueIndex"`
	PasswordHash string         `gorm:"column:password_hash;size:128"`
	Nickname     string         `gorm:"column:nickname;size:64"`
	Remark       string         `gorm:"column:remark;size:255"`
	Status       int            `gorm:"column:status"`
	CreatedAt    time.Time      `gorm:"column:created_at;precision:3"`
	UpdatedAt    time.Time      `gorm:"column:updated_at;precision:3"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (AuthInfo) TableName() string { return "auth_info" }

type AuthGroup struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	Code      string    `gorm:"column:code;size:64;uniqueIndex"`
	Name      string    `gorm:"column:name;size:64"`
	Remark    string    `gorm:"column:remark;size:255"`
	CreatedAt time.Time `gorm:"column:created_at;precision:3"`
	UpdatedAt time.Time `gorm:"column:updated_at;precision:3"`
}

func (AuthGroup) TableName() string { return "auth_groups" }

type AuthAccountGroup struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"`
	AccountID int64     `gorm:"column:account_id;index"`
	GroupID   int64     `gorm:"column:group_id;index"`
	CreatedAt time.Time `gorm:"column:created_at;precision:3"`
}

func (AuthAccountGroup) TableName() string { return "auth_account_groups" }

func init() {
	migrator.RegisterAutoMigrate("auth", &AuthInfo{}, &AuthGroup{}, &AuthAccountGroup{})
}

package schedulerlogs

import (
    "aidoc-backend/internal/pkg/migrator"
    "time"
)

type SchedulerEventModel struct {
    ID        int       `gorm:"column:id;primaryKey"`
    Time      time.Time `gorm:"column:time;index"`
    Type      string    `gorm:"column:type;size:64;index"`
    ServerID  int       `gorm:"column:server_id;index"`
    Status    string    `gorm:"column:status;size:64;index"`
    Message   string    `gorm:"column:message;type:text"`
    ExtraJSON string    `gorm:"column:extra_json;type:text"`
}

func (SchedulerEventModel) TableName() string { return "scheduler_events" }

func init() {
    migrator.RegisterAutoMigrate("scheduler_events", &SchedulerEventModel{})
}


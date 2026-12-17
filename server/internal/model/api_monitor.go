package model

import (
	"time"
)

type ApiMonitor struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	UserID          uint       `gorm:"index;not null" json:"userId"`
	Name            string     `gorm:"size:100;not null" json:"name"`
	URL             string     `gorm:"size:1024;not null" json:"url"`
	Method          string     `gorm:"size:10;default:'GET'" json:"method"`
	Headers         string     `gorm:"type:text" json:"headers"`
	Body            string     `gorm:"type:text" json:"body"`
	TimeoutSeconds  int        `gorm:"default:10" json:"timeoutSeconds"`
	ExpectedStatus  int        `gorm:"default:200" json:"expectedStatus"`
	AssertType      string     `gorm:"size:30;default:'contains'" json:"assertType"` // contains | not_contains | json_path | regex
	AssertTarget    string     `gorm:"size:500" json:"assertTarget"`
	IntervalMinutes int        `gorm:"default:10" json:"intervalMinutes"`
	CronSpec        string     `gorm:"size:64" json:"cronSpec"`                      // Cron 表达式 (例如: */5 * * * *)
	UseCron         bool       `gorm:"default:false;index" json:"useCron"`           // 是否启用 Cron 调度
	Enabled         bool       `gorm:"default:true;index" json:"enabled"`
	LastCheckAt     *time.Time `gorm:"index" json:"lastCheckAt"`
	NextCheckAt     *time.Time `gorm:"index" json:"nextCheckAt"`                     // 下次预计执行时间
	LastStatus      string     `gorm:"size:20;default:'pending';index" json:"lastStatus"` // pending | healthy | failed
	LastLatencyMs   int64      `json:"lastLatencyMs"`
	LastResponse    string     `gorm:"type:text" json:"lastResponse"`
	LastError       string     `gorm:"size:500" json:"lastError"`
	FailCount       int        `gorm:"default:0" json:"failCount"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`

	User User `gorm:"foreignKey:UserID" json:"-"`
}

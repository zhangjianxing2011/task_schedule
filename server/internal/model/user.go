package model

import (
	"time"
)

type User struct {
	ID                    uint      `gorm:"primaryKey" json:"id"`
	Username              string    `gorm:"uniqueIndex;size:50;not null" json:"username"`
	PasswordHash          string    `gorm:"not null" json:"-"`
	TelegramBotToken      string    `gorm:"size:200" json:"telegramBotToken"`
	TelegramChatID        string    `gorm:"size:100;index" json:"telegramChatId"`
	TelegramWebhookURL    string    `gorm:"size:255" json:"telegramWebhookUrl"`
	TelegramWebhookSecret string    `gorm:"size:100" json:"telegramWebhookSecret"`
	DefaultReminderDays   int       `gorm:"default:7" json:"defaultReminderDays"`
	DomainCheckCron       string    `gorm:"size:64;default:'0 10 * * *'" json:"domainCheckCron"`
	ReminderCheckCron     string    `gorm:"size:64;default:'0 8 * * *'" json:"reminderCheckCron"`
	CreatedAt             time.Time `json:"createdAt"`
	UpdatedAt             time.Time `json:"updatedAt"`

	Domains          []Domain          `gorm:"foreignKey:UserID" json:"-"`
	Todos            []Todo            `gorm:"foreignKey:UserID" json:"-"`
	TotpAccounts     []TotpAccount     `gorm:"foreignKey:UserID" json:"-"`
	NotificationLogs []NotificationLog `gorm:"foreignKey:UserID" json:"-"`
	ApiMonitors      []ApiMonitor      `gorm:"foreignKey:UserID" json:"-"`
}

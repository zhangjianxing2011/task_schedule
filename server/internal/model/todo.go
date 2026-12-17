package model

import (
	"time"
)

type TodoCategory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"userId"`
	Name      string    `gorm:"size:50;not null" json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	User User `gorm:"foreignKey:UserID" json:"-"`
}

type Todo struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	UserID       uint       `gorm:"index;not null" json:"userId"`
	Title        string     `gorm:"size:200;not null" json:"title"`
	Description  string     `gorm:"size:1000" json:"description"`
	Category     string     `gorm:"size:50" json:"category"`
	ExpireAt     time.Time  `gorm:"not null" json:"expireAt"`
	ReminderDays int        `gorm:"default:3" json:"reminderDays"`
	RemindAt     *time.Time `gorm:"index" json:"remindAt"` // 精准提醒时间 (年月日时分)
	Status       string     `gorm:"size:20;default:pending" json:"status"` // pending | done | expired
	RemindedAt   *time.Time `json:"remindedAt"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`

	User User `gorm:"foreignKey:UserID" json:"-"`
}

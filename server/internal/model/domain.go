package model

import (
	"time"
)

type Domain struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	UserID         uint       `gorm:"index;not null" json:"userId"`
	Domain         string     `gorm:"size:255;not null" json:"domain"`
	Remark         string     `gorm:"size:500;not null;default:''" json:"remark"`
	SSLExpireAt    *time.Time `json:"sslExpireAt"`
	DomainExpireAt *time.Time `json:"domainExpireAt"`
	ReminderDays   int        `gorm:"default:7" json:"reminderDays"`
	Enabled        bool       `gorm:"default:true" json:"enabled"`
	LastCheckedAt  *time.Time `json:"lastCheckedAt"`
	CheckError     string     `gorm:"size:500" json:"checkError"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`

	User User `gorm:"foreignKey:UserID" json:"-"`
}

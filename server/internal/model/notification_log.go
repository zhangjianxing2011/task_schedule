package model

import (
	"time"
)

type NotificationLog struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	UserID     uint       `gorm:"index;not null" json:"userId"`
	Type       string     `gorm:"size:30;not null" json:"type"` // domain_ssl | domain_whois | todo
	TargetID   uint       `json:"targetId"`
	TargetName string     `gorm:"size:255" json:"targetName"`
	Message    string     `gorm:"type:text" json:"message"`
	Success    bool       `json:"success"`
	ErrorMsg   string     `gorm:"size:500" json:"errorMsg"`
	SentAt     time.Time  `gorm:"index" json:"sentAt"`
	HiddenAt   *time.Time `json:"-"`

	User User `gorm:"foreignKey:UserID" json:"-"`
}

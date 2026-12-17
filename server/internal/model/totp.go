package model

import (
	"time"
)

type TotpAccount struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index;not null" json:"userId"`
	Name         string    `gorm:"size:200;not null" json:"name"`
	Issuer       string    `gorm:"size:200" json:"issuer"`
	Remark       string    `gorm:"size:500" json:"remark"`                // 备注
	Secret       string    `gorm:"size:500;not null" json:"-"`            // AES-256 encrypted
	Algorithm    string    `gorm:"size:10;default:SHA1" json:"algorithm"` // SHA1 / SHA256 / SHA512
	Digits       int       `gorm:"default:6" json:"digits"`               // 6 or 8
	Period       int       `gorm:"default:60" json:"period"`              // seconds (default 60)
	ShareToken   string    `gorm:"uniqueIndex;size:64" json:"shareToken"` // Public share token (UUID)
	ShareEnabled bool      `gorm:"default:false" json:"shareEnabled"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`

	User User `gorm:"foreignKey:UserID" json:"-"`
}

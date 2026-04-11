package models

import (
	"time"

	"gorm.io/plugin/soft_delete"
)

type ShortURL struct {
	ID        uint                  `gorm:"primarykey" json:"id"`
	CreatedAt time.Time             `json:"created_at"`
	UpdatedAt time.Time             `json:"updated_at"`
	DeletedAt soft_delete.DeletedAt `gorm:"index" json:"-"`

	Origin  string `gorm:"type:varchar(500);unique" json:"origin"`
	Encoded string `gorm:"type:varchar(200);unique" json:"encoded"`
	Enabled bool   `gorm:"default:true" json:"enabled"`

	UserID string `gorm:"type:varchar(200)" json:"user_id"`
}

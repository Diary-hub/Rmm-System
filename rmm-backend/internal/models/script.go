package models

import (
	"time"
)

type Script struct {
	ID          uint   `gorm:"primaryKey"`
	SiteID      uint   `gorm:"not null;index"`
	Name        string `gorm:"type:varchar(100);not null"`
	Description string `gorm:"type:text"`
	Language    string `gorm:"type:enum('powershell', 'bash', 'cmd');not null"`
	Content     string `gorm:"type:text;not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

package models

import (
	"time"
)

type User struct {
	ID           uint   `gorm:"primaryKey"`
	SiteID       uint   `gorm:"not null;index"` // Updated: This links the user to a specific Site
	Name         string `gorm:"type:varchar(100);not null"`
	Email        string `gorm:"type:varchar(100);uniqueIndex;not null"`
	PasswordHash string `gorm:"type:varchar(255);not null"`
	Role         string `gorm:"type:enum('super_admin', 'site_admin', 'technician');default:'technician'"` // Note: updated 'tenant_admin' to 'site_admin'
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

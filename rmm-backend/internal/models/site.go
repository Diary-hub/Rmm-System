package models

import "time"

type Site struct {
	ID                uint   `gorm:"primaryKey"`
	Name              string `gorm:"type:varchar(100);not null"`
	RegistrationToken string `gorm:"type:varchar(64);uniqueIndex;not null"` // Agents use this to install
	CreatedAt         time.Time
	UpdatedAt         time.Time

	Users   []User   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Devices []Device `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

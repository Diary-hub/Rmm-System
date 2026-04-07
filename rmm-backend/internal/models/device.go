package models

import (
	"time"
)

type Device struct {
	ID         uint   `gorm:"primaryKey"`
	SiteID     uint   `gorm:"not null;index"`
	UUID       string `gorm:"type:varchar(100);uniqueIndex;not null"`
	Hostname   string `gorm:"type:varchar(100);not null"`
	AgentToken string `gorm:"type:varchar(64);uniqueIndex"`

	// OS Information
	OSType       string `gorm:"type:enum('windows', 'linux', 'darwin');not null"`
	OSVersion    string `gorm:"type:varchar(100)"`
	Platform     string `gorm:"type:varchar(50)"`
	Architecture string `gorm:"type:varchar(50)"`
	LastBootTime time.Time

	// Hardware Information
	CPUName  string `gorm:"type:varchar(150)"`
	CPUCores string `gorm:"type:varchar(50)"`
	RAM      string `gorm:"type:varchar(50)"`
	Disk     string `gorm:"type:varchar(50)"`

	// Add these under the Hardware Information block
	AdminUser string `gorm:"type:varchar(100)"` // For 1-Click RDP
	AdminPass string `gorm:"type:varchar(255)"` // For 1-Click RDP (In production, this would be AES encrypted)

	// Network
	IPAddress  string `gorm:"type:text"`
	MACAddress string `gorm:"type:text"`
	AgentVer   string `gorm:"type:varchar(20)"`
	Status     string `gorm:"type:enum('online', 'offline', 'pending');default:'pending'"`
	LastSeenAt time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

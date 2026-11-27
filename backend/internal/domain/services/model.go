package services

import "time"

type Location struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	Name      string    `gorm:"type:varchar(255);not null" json:"name"`
	ParentID  *string   `gorm:"type:uuid;index" json:"parent_id,omitempty"`
	Type      string    `gorm:"type:varchar(64);not null;index" json:"type"`
	Latitude  *float64  `json:"latitude,omitempty"`
	Longitude *float64  `json:"longitude,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Service struct {
	ID               string    `gorm:"type:uuid;primaryKey" json:"id"`
	PartnerID        string    `gorm:"type:uuid;not null;index" json:"partner_id"`
	Category         string    `gorm:"type:varchar(64);not null;index" json:"category"`
	Title            string    `gorm:"type:varchar(255);not null" json:"title"`
	Description      string    `gorm:"type:text" json:"description,omitempty"`
	LocationID       *string   `gorm:"type:uuid;index" json:"location_id,omitempty"`
	IsZeroFee        bool      `gorm:"default:true" json:"is_zero_fee"`
	IsVerified       bool      `gorm:"default:false;index" json:"is_verified"`
	Availability     string    `gorm:"type:varchar(255)" json:"availability,omitempty"`
	Contact          string    `gorm:"type:text" json:"contact,omitempty"`
	OfflineCacheable bool      `gorm:"default:true" json:"offline_cacheable"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

package applications

import "time"

type Application struct {
	ID          string     `gorm:"type:uuid;primaryKey" json:"id"`
	UserID      string     `gorm:"type:uuid;not null;index" json:"user_id"`
	ListingType string     `gorm:"type:varchar(64);not null;index" json:"listing_type"`
	ListingID   string     `gorm:"type:uuid;not null;index" json:"listing_id"`
	Status      string     `gorm:"type:varchar(32);not null;default:'submitted';index" json:"status"`
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
	Notes       string     `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type SavedItem struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	UserID      string    `gorm:"type:uuid;not null;index" json:"user_id"`
	ListingType string    `gorm:"type:varchar(64);not null;index" json:"listing_type"`
	ListingID   string    `gorm:"type:uuid;not null;index" json:"listing_id"`
	CreatedAt   time.Time `json:"created_at"`
}

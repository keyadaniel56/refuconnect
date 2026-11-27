package community

import "time"

type Report struct {
	ID             string    `gorm:"type:uuid;primaryKey" json:"id"`
	ReporterUserID *string   `gorm:"type:uuid;index" json:"reporter_user_id,omitempty"`
	ListingType    string    `gorm:"type:varchar(64);index" json:"listing_type,omitempty"`
	ListingID      *string   `gorm:"type:uuid;index" json:"listing_id,omitempty"`
	Category       string    `gorm:"type:varchar(64);not null;index" json:"category"`
	Message        string    `gorm:"type:text;not null" json:"message"`
	Status         string    `gorm:"type:varchar(32);not null;default:'open';index" json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

package opportunities

import "time"

type Opportunity struct {
	ID           string     `gorm:"type:uuid;primaryKey" json:"id"`
	PartnerID    string     `gorm:"type:uuid;not null;index" json:"partner_id"`
	Type         string     `gorm:"type:varchar(64);not null;index" json:"type"`
	Title        string     `gorm:"type:varchar(255);not null" json:"title"`
	Description  string     `gorm:"type:text" json:"description,omitempty"`
	LocationID   *string    `gorm:"type:uuid;index" json:"location_id,omitempty"`
	Remote       bool       `gorm:"default:false" json:"remote"`
	Compensation string     `gorm:"type:varchar(255)" json:"compensation,omitempty"`
	DeadlineAt   *time.Time `json:"deadline_at,omitempty"`
	IsVerified   bool       `gorm:"default:false;index" json:"is_verified"`
	ApplyMode    string     `gorm:"type:varchar(64)" json:"apply_mode,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

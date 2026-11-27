package partners

import "time"

type Partner struct {
	ID                 string     `gorm:"type:uuid;primaryKey" json:"id"`
	Name               string     `gorm:"type:varchar(255);not null;index" json:"name"`
	Type               string     `gorm:"type:varchar(64);not null;index" json:"type"`
	LogoURL            string     `gorm:"type:text" json:"logo_url,omitempty"`
	Description        string     `gorm:"type:text" json:"description,omitempty"`
	VerificationStatus string     `gorm:"type:varchar(32);not null;default:'pending';index" json:"verification_status"`
	VerifiedAt         *time.Time `json:"verified_at,omitempty"`
	ContactInfo        string     `gorm:"type:text" json:"contact_info,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

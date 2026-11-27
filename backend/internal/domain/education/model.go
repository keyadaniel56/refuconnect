package education

import "time"

type EducationProgram struct {
	ID          string     `gorm:"type:uuid;primaryKey" json:"id"`
	PartnerID   string     `gorm:"type:uuid;not null;index" json:"partner_id"`
	Category    string     `gorm:"type:varchar(64);not null;index" json:"category"`
	Title       string     `gorm:"type:varchar(255);not null" json:"title"`
	Description string     `gorm:"type:text" json:"description,omitempty"`
	Eligibility string     `gorm:"type:text" json:"eligibility,omitempty"`
	DeadlineAt  *time.Time `json:"deadline_at,omitempty"`
	Mode        string     `gorm:"type:varchar(64)" json:"mode,omitempty"`
	IsVerified  bool       `gorm:"default:false;index" json:"is_verified"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

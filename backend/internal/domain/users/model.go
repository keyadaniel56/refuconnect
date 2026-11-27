package users

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID                string         `gorm:"type:uuid;primaryKey" json:"id"`
	Role              string         `gorm:"type:varchar(32);not null;index" json:"role"`
	Phone             string         `gorm:"type:varchar(32);index" json:"phone,omitempty"`
	Email             string         `gorm:"type:varchar(255);index" json:"email,omitempty"`
	PasswordHash      string         `gorm:"type:text" json:"-"`
	DisplayName       string         `gorm:"type:varchar(255)" json:"display_name,omitempty"`
	PreferredLanguage string         `gorm:"type:varchar(8);default:'en'" json:"preferred_language"`
	LocationZoneID    *string        `gorm:"type:uuid;index" json:"location_zone_id,omitempty"`
	Anonymous         bool           `gorm:"default:false" json:"anonymous"`
	Status            string         `gorm:"type:varchar(32);default:'active';index" json:"status"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return nil
}

type UserProfile struct {
	ID             string    `gorm:"type:uuid;primaryKey" json:"id"`
	UserID         string    `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	Skills         string    `gorm:"type:text" json:"skills,omitempty"`
	EducationLevel string    `gorm:"type:varchar(128)" json:"education_level,omitempty"`
	Interests      string    `gorm:"type:text" json:"interests,omitempty"`
	DocumentStatus string    `gorm:"type:varchar(64)" json:"document_status,omitempty"`
	ConsentFlags   string    `gorm:"type:text" json:"consent_flags,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (p *UserProfile) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	return nil
}
